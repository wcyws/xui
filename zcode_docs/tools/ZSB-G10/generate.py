#!/usr/bin/env python3
"""ZSB-G10 -- executable / npm script / CLI navigation bundle generator.

Mechanical navigator over six accepted frozen artifacts:

  producer  facts navigated
  --------  -----------------------------------------------------------
  ZSB-B03   repo-relative executable files (TSV) and shebang files (TSV)
  ZSB-B17   cmd/xnode CLI dispatch commands, aliases, flagsets, flags
  ZSB-B25   npm scripts (exact command text) and lockfile bin index
  ZSB-R05   vendored xnode binary runtime manifest (invocations)

Joins are made ONLY on exact repo-relative file paths and exact declared
script / bin / command-name identities. Nothing is inferred by similarity,
nothing is executed, no repository re-scan is performed: every fact comes
from the frozen inputs; the git object store is read only to verify that
the mailbox base ca797b8 carries the frozen input bytes and that
producer-declared blob identities still resolve at that commit.

Provenance gate (runs before any output byte; any failure => exit 1 and no
artifact is written):
  1. <repo> is a git work tree and MAILBOX_BASE is an ancestor of HEAD;
  2. every frozen input exists on disk, parses (TSV: frozen header and
     column count; JSON: parses and has the required shape) and its
     sha256 equals the frozen value;
  3. every frozen input's blob at MAILBOX_BASE hashes to the same frozen
     value (the accepted mailbox-base content itself);
  4. every producer artifact is internally consistent (declared views
     reconcile: B17 commands vs dispatch/flagsets/flags, B25 scripts vs
     programs vs bin index, R05 invocation argv shape, B03 TSV
     cross-agreement on shared paths; duplicates => stop).

Determinism: output depends only on the frozen input bytes and git tree
facts at the frozen mailbox base. JSON keys are sorted, every array has an
explicit stable sort, no timestamps, no host paths, no environment or
locale data. Two runs produce byte-identical files.
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import json
import subprocess
import sys
from pathlib import Path

TASK_ID = "ZSB-G10"
ISSUE = "wcyws/xui#513"
READ_ONLY_SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
MAILBOX_BASE = "ca797b86661a501ec52a2206d69280186d3ec42c"

# Frozen inputs (producer task, repo-relative path, frozen sha256).
INPUTS: list[tuple[str, str, str]] = [
    ("ZSB-B03", "zcode_docs/artifacts/ZSB-B03/executable-files.tsv",
     "5a883f9beef007e0cb7922c344ff8fbbb21d3e625fb62ed1d856550f2f3c6493"),
    ("ZSB-B03", "zcode_docs/artifacts/ZSB-B03/shebang-files.tsv",
     "006e23c36955bdfb3045691af39a0178fc848a79fb1ea5ea4add65165afaab19"),
    ("ZSB-B17", "zcode_docs/artifacts/ZSB-B17/index.json",
     "db6431fa72e9f55b3df669b773e3c12e5331d3e96cc63a4447df31b1ae0aa499"),
    ("ZSB-B25", "zcode_docs/artifacts/ZSB-B25/bin_index.json",
     "8266d44b58f1cff7b9ac6fdaf2ad66adfa598e979f0fcad85a364a0a4cb52ad4"),
    ("ZSB-B25", "zcode_docs/artifacts/ZSB-B25/scripts.json",
     "223470c2904cba86a34d2b333a6edcb965560a78713e89f8a440a0a1cea315ed"),
    ("ZSB-R05", "zcode_docs/artifacts/ZSB-R05/xnode/manifest.json",
     "34a3fa8bb2ada53f24f7544b98ca7eb90a28b18507eb42ccdea2dbac3887372a"),
]

B03_EXEC_HEADER = ["path", "mode", "object_sha", "size"]
B03_SHEBANG_HEADER = ["path", "mode", "object_sha", "shebang"]

OUTPUT_FILES = ["commands.json", "scripts.json", "unmatched.json", "summary.json"]


class GateError(Exception):
    """Provenance-gate or consistency failure; no output may be written."""


def fail(msg: str) -> None:
    raise GateError(msg)


# --------------------------------------------------------------------------
# small helpers
# --------------------------------------------------------------------------

def run_git(repo: Path, *args: str, ok_fail: bool = False) -> str | None:
    proc = subprocess.run(
        ["git", "-C", str(repo), *args],
        capture_output=True, text=True, check=False,
    )
    if proc.returncode != 0:
        if ok_fail:
            return None
        fail(f"git {' '.join(args)} failed: {proc.stderr.strip()}")
    return proc.stdout


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    return sha256_bytes(path.read_bytes())


def dumps_json(obj: object) -> str:
    return json.dumps(obj, indent=2, sort_keys=True, ensure_ascii=True) + "\n"


# --------------------------------------------------------------------------
# provenance gate
# --------------------------------------------------------------------------

def gate_git_state(repo: Path) -> None:
    if run_git(repo, "rev-parse", "--is-inside-work-tree", ok_fail=True) is None:
        fail(f"{repo} is not a git work tree")
    proc = subprocess.run(
        ["git", "-C", str(repo), "merge-base", "--is-ancestor", MAILBOX_BASE, "HEAD"],
        capture_output=True, text=True, check=False,
    )
    if proc.returncode != 0:
        fail(f"mailbox base {MAILBOX_BASE} is not an ancestor of HEAD")


def read_tsv(path: Path, header: list[str], label: str) -> list[dict[str, str]]:
    with path.open(encoding="utf-8", newline="") as fh:
        rows = list(csv.reader(fh, delimiter="\t"))
    if not rows:
        fail(f"{label}: empty file")
    if rows[0] != header:
        fail(f"{label}: header {rows[0]!r} != frozen header {header!r}")
    out: list[dict[str, str]] = []
    for i, row in enumerate(rows[1:], start=2):
        if not row:
            fail(f"{label}: blank row at line {i}")
        if len(row) != len(header):
            fail(f"{label}: row {i} has {len(row)} columns, expected {len(header)}")
        out.append(dict(zip(header, row)))
    return out


def load_json(path: Path, label: str) -> object:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as exc:
        fail(f"{label}: malformed JSON: {exc}")
    raise AssertionError  # pragma: no cover


def gate_inputs(repo: Path) -> dict[str, object]:
    """Hash + parse gate for all six frozen inputs, on disk AND at the
    mailbox-base blob. Returns the parsed raw inputs keyed by path."""
    raw: dict[str, object] = {}
    for producer, rel, frozen in INPUTS:
        disk = repo / rel
        if not disk.is_file():
            fail(f"missing input: {rel}")
        got = sha256_file(disk)
        if got != frozen:
            fail(f"input sha256 mismatch for {rel}: {got} != {frozen}")
        blob = run_git(repo, "cat-file", "blob", f"{MAILBOX_BASE}:{rel}", ok_fail=True)
        if blob is None:
            fail(f"input absent from mailbox base {MAILBOX_BASE}: {rel}")
        blob_bytes = blob.encode("utf-8")
        got_blob = sha256_bytes(blob_bytes)
        if got_blob != frozen:
            fail(f"mailbox-base blob sha256 mismatch for {rel}: {got_blob} != {frozen}")
        if rel.endswith(".tsv"):
            header = B03_EXEC_HEADER if rel.endswith("executable-files.tsv") \
                else B03_SHEBANG_HEADER
            raw[rel] = read_tsv(disk, header, rel)
        else:
            raw[rel] = load_json(disk, rel)
        _ = producer
    return raw


# --------------------------------------------------------------------------
# producer consistency checks (stop conditions)
# --------------------------------------------------------------------------

def require(cond: bool, msg: str) -> None:
    if not cond:
        fail(msg)


def check_b03(raw: dict[str, object]) -> None:
    exec_rows = raw["zcode_docs/artifacts/ZSB-B03/executable-files.tsv"]
    sh_rows = raw["zcode_docs/artifacts/ZSB-B03/shebang-files.tsv"]
    require(isinstance(exec_rows, list) and isinstance(sh_rows, list),
            "B03: TSV inputs must decode to row lists")
    for rows, label in ((exec_rows, "executable-files.tsv"), (sh_rows, "shebang-files.tsv")):
        seen: set[str] = set()
        for row in rows:
            require(row["path"] not in seen, f"B03 {label}: duplicate path {row['path']}")
            seen.add(row["path"])
    sh_by_path = {r["path"]: r for r in sh_rows}
    for row in exec_rows:
        other = sh_by_path.get(row["path"])
        if other is not None:
            require(row["mode"] == other["mode"],
                    f"B03: mode disagreement for {row['path']}")
            require(row["object_sha"] == other["object_sha"],
                    f"B03: object_sha disagreement for {row['path']}")


def check_b17(raw: dict[str, object]) -> None:
    doc = raw["zcode_docs/artifacts/ZSB-B17/index.json"]
    require(isinstance(doc, dict), "B17: index.json must be an object")
    for key in ("meta", "dispatch", "commands", "flagsets", "flags", "help", "version"):
        require(key in doc, f"B17: missing section {key!r}")
    commands = doc["commands"]
    dispatch = doc["dispatch"]
    require(isinstance(commands, list) and isinstance(dispatch, list),
            "B17: commands/dispatch must be arrays")
    names = [c["name"] for c in commands]
    require(len(set(names)) == len(names), "B17: duplicate command name")
    by_key: dict[tuple[str, str, int], dict] = {}
    for row in dispatch:
        key = (row["canonical"], row["file"], int(row["line"]))
        require(key not in by_key, f"B17: duplicate dispatch key {key}")
        by_key[key] = row
    for cmd in commands:
        key = (cmd["name"], cmd["dispatch_file"], int(cmd["dispatch_line"]))
        require(key in by_key, f"B17: command {cmd['name']} has no dispatch case at {key}")
    require(len(by_key) == len(commands),
            "B17: dispatch case count != command count")
    fs_names = [f["name"] for f in doc["flagsets"]]
    require(len(set(fs_names)) == len(fs_names), "B17: duplicate flagset name")
    for flag in doc["flags"]:
        require("flagset" in flag and "name" in flag and "file" in flag,
                "B17: flag row missing identity fields")


def check_b25(raw: dict[str, object]) -> None:
    bins = raw["zcode_docs/artifacts/ZSB-B25/bin_index.json"]
    scripts = raw["zcode_docs/artifacts/ZSB-B25/scripts.json"]
    require(isinstance(bins, list), "B25: bin_index.json must be an array")
    require(isinstance(scripts, list), "B25: scripts.json must be an array")
    seen: set[str] = set()
    for entry in bins:
        require("binary" in entry and "package" in entry,
                "B25: bin entry missing binary/package")
        require(entry["binary"] not in seen,
                f"B25: duplicate bin {entry['binary']}")
        seen.add(entry["binary"])
    names = [s["name"] for s in scripts]
    require(len(set(names)) == len(names), "B25: duplicate script name")
    bin_names = {b["binary"] for b in bins}
    for script in scripts:
        for key in ("name", "command", "binaries", "programs", "all_resolved"):
            require(key in script, f"B25: script {script.get('name')!r} missing {key!r}")
        declared = list(script["binaries"])
        for program in script["programs"]:
            require("binary" in program and "kind" in program,
                    f"B25: program row in {script['name']} missing binary/kind")
            require(program["binary"] in declared,
                    f"B25: program binary {program['binary']} not in script binaries")
            if program["kind"] == "binary":
                require(program["binary"] in bin_names,
                        f"B25: program binary {program['binary']} absent from bin index")


def check_r05(raw: dict[str, object]) -> None:
    doc = raw["zcode_docs/artifacts/ZSB-R05/xnode/manifest.json"]
    require(isinstance(doc, dict), "R05: manifest.json must be an object")
    for key in ("binary_sha256", "source_commit", "invocations", "all_deterministic"):
        require(key in doc, f"R05: missing section {key!r}")
    invocations = doc["invocations"]
    require(isinstance(invocations, list) and invocations,
            "R05: invocations must be a non-empty array")
    labels: set[str] = set()
    argv0: set[str] = set()
    for inv in invocations:
        require("label" in inv and "argv" in inv and "exit_code" in inv,
                "R05: invocation missing label/argv/exit_code")
        require(inv["label"] not in labels, f"R05: duplicate label {inv['label']}")
        labels.add(inv["label"])
        argv = inv["argv"]
        require(isinstance(argv, list) and len(argv) >= 2,
                f"R05: invocation {inv['label']} argv must have >= 2 tokens")
        argv0.add(argv[0])
    require(len(argv0) == 1, f"R05: inconsistent argv[0] programs {sorted(argv0)}")


# --------------------------------------------------------------------------
# builders
# --------------------------------------------------------------------------

def blob_at_mailbox(repo: Path, rel_path: str) -> str | None:
    """git object sha1 of <rel_path> at MAILBOX_BASE, or None if the path is
    absent at that commit."""
    out = run_git(repo, "rev-parse", "--verify",
                  MAILBOX_BASE + ":" + rel_path, ok_fail=True)
    return None if out is None else out.strip()


def git_path_exists_at_mailbox(repo: Path, rel_path: str) -> bool:
    return run_git(repo, "cat-file", "-e", MAILBOX_BASE + ":" + rel_path,
                   ok_fail=True) is not None


def flagset_commands(flagset: dict, command_names: list[str]) -> list[str]:
    """Commands bound to a flagset by exact declared identity only."""
    if flagset.get("name_kind") == "literal":
        return [n for n in command_names if n == flagset.get("name")]
    if flagset.get("name_kind") == "dynamic" and "runtime_names" in flagset:
        runtime = [p for p in str(flagset["runtime_names"]).split("|") if p]
        return sorted(n for n in command_names if n in runtime)
    return []


def build_commands_doc(repo: Path, raw: dict[str, object],
                       unmatched: dict[str, list]) -> tuple[dict, dict]:
    b17 = raw["zcode_docs/artifacts/ZSB-B17/index.json"]
    r05 = raw["zcode_docs/artifacts/ZSB-R05/xnode/manifest.json"]

    meta = b17["meta"]
    commands = sorted(b17["commands"], key=lambda c: c["name"])
    command_names = [c["name"] for c in commands]
    dispatch_by_key = {(d["canonical"], d["file"], int(d["line"])): d
                       for d in b17["dispatch"]}
    flagsets = sorted(b17["flagsets"], key=lambda f: (f.get("file", ""), int(f.get("line", 0))))
    top_flags = b17["flags"]

    # --- R05 invocation -> command identity join (exact argv token) -------
    binary = r05["invocations"][0]["argv"][0]
    name_index: dict[str, str] = {}
    alias_index_pairs: list[dict] = []
    for cmd in commands:
        name_index[cmd["name"]] = cmd["name"]
        for alias in cmd.get("aliases", []):
            name_index[alias] = cmd["name"]
            alias_index_pairs.append({"alias": alias, "canonical": cmd["name"]})

    matched_invocations: list[dict] = []
    for inv in sorted(r05["invocations"], key=lambda i: i["label"]):
        token = inv["argv"][1]
        canonical = name_index.get(token)
        if canonical is None:
            unmatched["r05_invocations_unmatched"].append({
                "label": inv["label"],
                "argv": inv["argv"],
                "reason": f"argv[1] {token!r} is not any B17 command name or alias",
            })
            continue
        matched_invocations.append({
            "label": inv["label"],
            "argv": inv["argv"],
            "exit_code": inv["exit_code"],
            "stdout_sha256": inv["stdout_sha256"],
            "stdout_bytes": inv["stdout_bytes"],
            "stderr_sha256": inv["stderr_sha256"],
            "stderr_bytes": inv["stderr_bytes"],
            "deterministic": inv["deterministic"],
            "matched_to_command": canonical,
            "matched_via": "name" if token == canonical else "alias",
            "source": "ZSB-R05",
        })
    inv_by_command: dict[str, list[dict]] = {n: [] for n in command_names}
    for m in matched_invocations:
        inv_by_command[m["matched_to_command"]].append(m)

    # --- per-command dossiers (forward path bindings) ---------------------
    forward_pairs: set[tuple[str, str]] = set()
    command_records: list[dict] = []
    for cmd in commands:
        key = (cmd["name"], cmd["dispatch_file"], int(cmd["dispatch_line"]))
        dispatch = dispatch_by_key.get(key)
        require(dispatch is not None, f"B17: no dispatch for {cmd['name']}")
        paths: set[str] = {cmd["dispatch_file"]}
        forward_pairs.add((cmd["dispatch_file"], cmd["name"]))
        for flag in cmd.get("flags", []):
            paths.add(flag["file"])
            forward_pairs.add((flag["file"], cmd["name"]))
        fs = cmd.get("flagset")
        if fs:
            paths.add(fs["file"])
            forward_pairs.add((fs["file"], cmd["name"]))
        record = {
            "name": cmd["name"],
            "sources": ["ZSB-B17"],
            "b17": {
                "name": cmd["name"],
                "aliases": list(cmd.get("aliases", [])),
                "handler": cmd.get("handler", ""),
                "source": cmd.get("source", ""),
                "dispatch": {
                    "file": dispatch["file"],
                    "line": int(dispatch["line"]),
                    "case_literals": list(dispatch["case_literals"]),
                    "canonical": dispatch["canonical"],
                    "aliases": list(dispatch["aliases"]),
                    "handler_expr": dispatch["handler_expr"],
                    "handler_kind": dispatch["handler_kind"],
                },
                "flagset": cmd.get("flagset"),
                "flags": [dict(f) for f in cmd.get("flags", [])],
            },
            "r05_invocations": inv_by_command[cmd["name"]],
            "r05_observed": bool(inv_by_command[cmd["name"]]),
            "paths": sorted(paths),
        }
        if not inv_by_command[cmd["name"]]:
            unmatched["b17_commands_without_r05_invocation"].append({
                "command": cmd["name"],
                "dispatch_file": cmd["dispatch_file"],
                "dispatch_line": int(cmd["dispatch_line"]),
                "reason": "ZSB-R05 manifest records no invocation whose argv[1] "
                          "equals this command name or one of its aliases",
            })
        if cmd.get("handler", "") == "" and dispatch["handler_kind"] == "expr":
            unmatched["inline_handler_commands"].append({
                "command": cmd["name"],
                "dispatch_file": dispatch["file"],
                "dispatch_line": int(dispatch["line"]),
                "handler_expr": dispatch["handler_expr"],
                "reason": "dispatch handles the case with an inline expression; "
                          "no named handler function identity is declared",
            })
        command_records.append(record)

    # --- reverse path index built independently from the producer's own
    #     dispatch / flagset / flag rows (not from the command dossiers) ----
    reverse: dict[str, dict[str, set[str]]] = {}
    reverse_pairs: set[tuple[str, str]] = set()

    def bind(path: str, cmd: str, role: str) -> None:
        roles = reverse.setdefault(path, {"dispatch": set(), "flagset": set(),
                                          "flag": set()})
        roles[role].add(cmd)
        reverse_pairs.add((path, cmd))

    for d in b17["dispatch"]:
        bind(d["file"], d["canonical"], "dispatch")
    for fs in flagsets:
        for name in flagset_commands(fs, command_names):
            bind(fs["file"], name, "flagset")
    for flag in top_flags:
        fs_id = flag["flagset"]
        bound: list[str] = []
        if fs_id.startswith("shared:"):
            members = [p for p in fs_id[len("shared:"):].split("|") if p]
            bound = sorted(n for n in command_names if n in members)
        else:
            bound = [n for n in command_names if n == fs_id]
        if not bound:
            unmatched["b17_flags_without_command"].append({
                "flag": flag["name"],
                "flagset": fs_id,
                "file": flag["file"],
                "line": int(flag["line"]),
                "reason": "flagset identity binds to no B17 command name",
            })
            continue
        for name in bound:
            bind(flag["file"], name, "flag")

    require(forward_pairs == reverse_pairs,
            f"B17: forward/reverse path bindings disagree "
            f"(forward-only={sorted(forward_pairs - reverse_pairs)}, "
            f"reverse-only={sorted(reverse_pairs - forward_pairs)})")

    path_index = []
    for path, roles in sorted(reverse.items()):
        cmds = sorted(roles["dispatch"] | roles["flagset"] | roles["flag"])
        path_index.append({
            "path": path,
            "commands": cmds,
            "roles": {
                "dispatch": sorted(roles["dispatch"]),
                "flagset_declaration": sorted(roles["flagset"]),
                "flag_declaration": sorted(roles["flag"]),
            },
            "command_count": len(cmds),
        })

    # --- source-file blob verification at the mailbox base ---------------
    source_files = []
    for sf in sorted(meta.get("source_files", []), key=lambda s: s["path"]):
        blob = blob_at_mailbox(repo, sf["path"])
        source_files.append({
            "path": sf["path"],
            "blob_sha1_declared": sf["blob_sha1"],
            "lines_declared": int(sf["lines"]),
            "blob_sha1_at_mailbox_base": blob,
            "blob_agrees": blob == sf["blob_sha1"],
        })
        if blob != sf["blob_sha1"]:
            unmatched["blob_disagreements"].append({
                "path": sf["path"],
                "declared_by": "ZSB-B17",
                "declared_blob_sha1": sf["blob_sha1"],
                "mailbox_base_blob_sha1": blob,
            })

    counts = {
        "b17_commands": len(commands),
        "b17_dispatch_cases": len(b17["dispatch"]),
        "b17_dispatch_cases_joined": len(b17["dispatch"]),
        "b17_flagsets": len(flagsets),
        "b17_flagsets_joined_to_commands": sum(
            1 for fs in flagsets if flagset_commands(fs, command_names)),
        "b17_flags_declared": len(top_flags),
        "b17_flag_entries_attached_to_commands": sum(
            len(c.get("flags", [])) for c in commands),
        "b17_shared_flagset_duplication": sum(
            len(c.get("flags", [])) for c in commands) - len(top_flags),
        "b17_source_files": len(source_files),
        "b17_source_files_blob_verified": sum(
            1 for s in source_files if s["blob_agrees"]),
        "b17_alias_bindings": len(alias_index_pairs),
        "r05_invocations": len(r05["invocations"]),
        "r05_invocations_matched": len(matched_invocations),
        "r05_invocations_unmatched": len(r05["invocations"]) - len(matched_invocations),
        "r05_all_deterministic": r05["all_deterministic"],
        "cli_binary": binary,
        "distinct_command_paths": len(path_index),
        "forward_path_command_pairs": len(forward_pairs),
        "reverse_path_command_pairs": len(reverse_pairs),
        "path_binding_counts_agree": len(forward_pairs) == len(reverse_pairs),
    }

    doc = {
        "meta": None,  # filled by caller
        "counts": counts,
        "cli": {
            "binary": binary,
            "binary_identity_source": "ZSB-R05 invocations argv[0] (identical for all "
                                      "recorded invocations)",
            "package": meta.get("package"),
            "package_doc": b17.get("package_doc"),
            "help": b17["help"],
            "version": b17["version"],
            "flagsets": flagsets,
            "source_files": source_files,
            "commands": command_records,
            "alias_index": sorted(alias_index_pairs, key=lambda a: a["alias"]),
            "path_index": path_index,
        },
        "runtime_manifest": {
            "source": "ZSB-R05",
            "artifact": "zcode_docs/artifacts/ZSB-R05/xnode/manifest.json",
            "binary_sha256": r05["binary_sha256"],
            "source_commit": r05["source_commit"],
            "go_version": r05["go_version"],
            "all_deterministic": r05["all_deterministic"],
            "invocation_count": len(r05["invocations"]),
            "invocations": matched_invocations,
        },
    }
    reconciliation = {
        "b17_commands_reconciled": f"{len(commands)}/{len(commands)}",
        "b17_dispatch_cases_joined": f"{len(b17['dispatch'])}/{len(b17['dispatch'])}",
        "r05_invocations_matched": f"{len(matched_invocations)}/{len(r05['invocations'])}",
        "forward_path_command_pairs": len(forward_pairs),
        "reverse_path_command_pairs": len(reverse_pairs),
        "forward_reverse_pairs_identical": forward_pairs == reverse_pairs,
    }
    return doc, reconciliation


def parse_shebang(shebang: str) -> dict | None:
    """Parse a '#!' line into an interpreter identity, verbatim."""
    if not shebang.startswith("#!"):
        return None
    tokens = shebang[2:].strip().split()
    if not tokens:
        return {"shebang": shebang, "program": None, "via_env": False}
    if tokens[0].endswith("/env") and len(tokens) > 1:
        return {"shebang": shebang, "program": tokens[1], "via_env": True,
                "env_prefix": tokens[0]}
    return {"shebang": shebang, "program": tokens[0].split("/")[-1],
            "via_env": False}


def build_scripts_doc(repo: Path, raw: dict[str, object],
                      unmatched: dict[str, list]) -> tuple[dict, dict, dict]:
    exec_rows = raw["zcode_docs/artifacts/ZSB-B03/executable-files.tsv"]
    sh_rows = raw["zcode_docs/artifacts/ZSB-B03/shebang-files.tsv"]
    bins = raw["zcode_docs/artifacts/ZSB-B25/bin_index.json"]
    scripts = raw["zcode_docs/artifacts/ZSB-B25/scripts.json"]

    bin_by_name = {b["binary"]: b for b in bins}

    # --- B03 file scripts (union of both TSVs by exact path) --------------
    exec_by_path = {r["path"]: r for r in exec_rows}
    sh_by_path = {r["path"]: r for r in sh_rows}
    file_scripts: list[dict] = []
    for path in sorted(set(exec_by_path) | set(sh_by_path)):
        ex = exec_by_path.get(path)
        sh = sh_by_path.get(path)
        mode = (ex or sh)["mode"]
        executable = mode == "100755"
        interpreter = parse_shebang(sh["shebang"]) if sh else None
        blob = blob_at_mailbox(repo, path)
        record = {
            "path": path,
            "mode": mode,
            "object_sha": (ex or sh)["object_sha"],
            "size": int(ex["size"]) if ex else None,
            "size_declared": ex is not None,
            "shebang": sh["shebang"] if sh else None,
            "executable": executable,
            "in_executable_index": ex is not None,
            "in_shebang_index": sh is not None,
            "sources": sorted(
                (["ZSB-B03/executable-files.tsv"] if ex else []) +
                (["ZSB-B03/shebang-files.tsv"] if sh else [])),
            "interpreter": interpreter,
            "is_npm_bin": path in bin_by_name,
            "blob_sha1_at_mailbox_base": blob,
            "blob_agrees": blob == (ex or sh)["object_sha"],
        }
        if blob != (ex or sh)["object_sha"]:
            unmatched["blob_disagreements"].append({
                "path": path,
                "declared_by": "ZSB-B03",
                "declared_blob_sha1": (ex or sh)["object_sha"],
                "mailbox_base_blob_sha1": blob,
            })
        if sh and not executable:
            unmatched["shebang_without_exec_bit"].append({
                "path": path,
                "mode": mode,
                "shebang": sh["shebang"],
                "reason": "declared mode is not 100755; the shebang is not "
                          "reachable by direct exec of the file",
            })
        if ex and not sh:
            unmatched["executable_without_shebang"].append({
                "path": path,
                "mode": mode,
                "reason": "file carries the executable bit but no shebang row is "
                          "declared by ZSB-B03",
            })
        if interpreter is None or interpreter.get("program") is None:
            if sh:
                unmatched["interpreters_not_in_bin_index"].append({
                    "path": path,
                    "interpreter": None,
                    "shebang": sh["shebang"],
                    "reason": "shebang declares no interpreter token to join on",
                })
        elif interpreter["program"] not in bin_by_name:
            unmatched["interpreters_not_in_bin_index"].append({
                "path": path,
                "interpreter": interpreter["program"],
                "shebang": interpreter["shebang"],
                "reason": "shebang interpreter is not a ZSB-B25 declared npm bin; "
                          "it is a system interpreter identity outside the "
                          "accepted inputs",
            })
        file_scripts.append(record)

    # --- B25 npm scripts + bin join (exact declared identities) -----------
    script_records: list[dict] = []
    forward_pairs: set[tuple[str, str]] = set()
    reverse_pairs: set[tuple[str, str]] = set()
    unknown_programs_total = 0
    for script in sorted(scripts, key=lambda s: s["name"]):
        programs_out: list[dict] = []
        for program in script["programs"]:
            entry = {
                "token": program["token"],
                "kind": program["kind"],
                "segment": program.get("segment"),
                "binary": program.get("binary"),
                "package": program.get("package"),
                "resolved": program.get("resolved"),
            }
            if program["kind"] == "binary":
                bin_entry = bin_by_name.get(program["binary"])
                entry["bin_index_match"] = (
                    {"binary": bin_entry["binary"], "package": bin_entry["package"]}
                    if bin_entry else None)
                if bin_entry is None:
                    unmatched["b25_programs_without_bin_index_entry"].append({
                        "script": script["name"],
                        "binary": program["binary"],
                        "segment": program.get("segment"),
                        "reason": "binary token has no exact ZSB-B25 bin index entry",
                    })
                elif program.get("package") != bin_entry["package"]:
                    unmatched["b25_program_package_disagreements"].append({
                        "script": script["name"],
                        "binary": program["binary"],
                        "program_package": program.get("package"),
                        "bin_index_package": bin_entry["package"],
                    })
                if bin_entry is not None:
                    # reverse binding built from the program rows
                    reverse_pairs.add((program["binary"], script["name"]))
            else:
                unmatched["b25_programs_non_binary_kind"].append({
                    "script": script["name"],
                    "token": program["token"],
                    "kind": program["kind"],
                    "reason": "program token kind is not 'binary'; no bin identity "
                              "is declared to join on",
                })
            programs_out.append(entry)
        for binary in script["binaries"]:
            # forward binding built from the script's own binaries list
            forward_pairs.add((binary, script["name"]))
        unknown = script.get("unknown_programs", [])
        unknown_programs_total += len(unknown)
        for unk in unknown:
            unmatched["b25_unknown_programs"].append({
                "script": script["name"],
                "unknown_program": unk,
            })
        for ref in script.get("cross_script_refs", []):
            if ref not in {s["name"] for s in scripts}:
                unmatched["b25_cross_script_refs_unresolved"].append({
                    "script": script["name"],
                    "ref": ref,
                    "reason": "cross-script reference is not a declared script name",
                })
        script_records.append({
            "name": script["name"],
            "sources": ["ZSB-B25"],
            "command": script["command"],
            "all_resolved": script["all_resolved"],
            "binaries": list(script["binaries"]),
            "cross_script_refs": list(script.get("cross_script_refs", [])),
            "unknown_programs": list(unknown),
            "programs": sorted(programs_out, key=lambda p: (p["token"], p["segment"] or "")),
        })

    require(forward_pairs == reverse_pairs,
            f"B25: forward/reverse script-bin bindings disagree "
            f"(forward-only={sorted(forward_pairs - reverse_pairs)}, "
            f"reverse-only={sorted(reverse_pairs - forward_pairs)})")

    used_by: dict[str, list[str]] = {b["binary"]: [] for b in bins}
    for binary, script_name in sorted(reverse_pairs):
        used_by[binary].append(script_name)
    bin_records: list[dict] = []
    for entry in sorted(bins, key=lambda b: b["binary"]):
        users = sorted(set(used_by.get(entry["binary"], [])))
        package_in_git = git_path_exists_at_mailbox(repo, entry["package"])
        if not users:
            unmatched["b25_bins_not_used_by_any_script"].append({
                "binary": entry["binary"],
                "package": entry["package"],
                "reason": "declared lockfile bin is not the leading token of any "
                          "declared npm script program",
            })
        bin_records.append({
            "binary": entry["binary"],
            "package": entry["package"],
            "used_by_scripts": users,
            "usage_count": len(users),
            "package_path_is_git_path_at_mailbox_base": package_in_git,
            "sources": ["ZSB-B25/bin_index.json"],
        })
        if not package_in_git:
            unmatched["non_git_path_identities"].append({
                "kind": "npm_bin_package_dir",
                "identity": entry["package"],
                "binary": entry["binary"],
                "reason": "node_modules package directory is not a path in the "
                          "mailbox-base git tree (untracked install target); the "
                          "bin identity is a declared lockfile identity, not a "
                          "repo-relative file",
            })

    counts = {
        "b03_executable_rows": len(exec_rows),
        "b03_shebang_rows": len(sh_rows),
        "b03_distinct_paths": len(file_scripts),
        "b03_paths_in_both_indexes": len(set(exec_by_path) & set(sh_by_path)),
        "b03_paths_executable_and_shebang": sum(
            1 for f in file_scripts if f["executable"] and f["in_shebang_index"]),
        "b03_blob_verified": sum(1 for f in file_scripts if f["blob_agrees"]),
        "b03_distinct_interpreters": len({
            f["interpreter"]["program"] for f in file_scripts
            if f["interpreter"] and f["interpreter"].get("program")}),
        "b25_scripts": len(script_records),
        "b25_script_programs": sum(len(s["programs"]) for s in script_records),
        "b25_programs_resolved": sum(
            1 for s in script_records for p in s["programs"]
            if p["kind"] == "binary" and p["bin_index_match"]),
        "b25_unknown_programs": unknown_programs_total,
        "b25_bins_declared": len(bin_records),
        "b25_bins_used_by_scripts": sum(1 for b in bin_records if b["used_by_scripts"]),
        "b25_bins_not_used": sum(1 for b in bin_records if not b["used_by_scripts"]),
        "b25_bins_on_git_paths": sum(
            1 for b in bin_records if b["package_path_is_git_path_at_mailbox_base"]),
        "forward_script_bin_pairs": len(forward_pairs),
        "reverse_script_bin_pairs": len(reverse_pairs),
        "script_bin_binding_counts_agree": len(forward_pairs) == len(reverse_pairs),
    }

    doc = {
        "meta": None,  # filled by caller
        "counts": counts,
        "file_scripts": {
            "sources": ["ZSB-B03/executable-files.tsv", "ZSB-B03/shebang-files.tsv"],
            "executable_mode": "100755",
            "files": file_scripts,
        },
        "npm_scripts": {
            "sources": ["ZSB-B25/scripts.json", "ZSB-B25/bin_index.json"],
            "scripts": script_records,
            "bin_index": bin_records,
        },
    }
    reconciliation_b03 = {
        "executable_rows_reconciled": f"{len(exec_rows)}/{len(exec_rows)}",
        "shebang_rows_reconciled": f"{len(sh_rows)}/{len(sh_rows)}",
        "union_paths": len(file_scripts),
        "paths_in_both_indexes": counts["b03_paths_in_both_indexes"],
        "executable_and_shebang": counts["b03_paths_executable_and_shebang"],
        "blob_verified_paths": counts["b03_blob_verified"],
    }
    reconciliation_b25 = {
        "scripts_reconciled": f"{len(script_records)}/{len(scripts)}",
        "bins_reconciled": f"{len(bin_records)}/{len(bins)}",
        "program_bin_joins": counts["b25_programs_resolved"],
        "unknown_programs": counts["b25_unknown_programs"],
        "bins_used_by_scripts": counts["b25_bins_used_by_scripts"],
        "bins_not_used": counts["b25_bins_not_used"],
        "forward_script_bin_pairs": len(forward_pairs),
        "reverse_script_bin_pairs": len(reverse_pairs),
        "forward_reverse_pairs_identical": forward_pairs == reverse_pairs,
    }
    return doc, reconciliation_b03, reconciliation_b25


def sort_unmatched(unmatched: dict[str, list]) -> dict[str, list]:
    order = {
        key: {
            "r05_invocations_unmatched": lambda r: r["label"],
            "b17_commands_without_r05_invocation": lambda r: r["command"],
            "inline_handler_commands": lambda r: r["command"],
            "b17_flags_without_command": lambda r: (r["flag"], r["flagset"]),
            "blob_disagreements": lambda r: r["path"],
            "shebang_without_exec_bit": lambda r: r["path"],
            "executable_without_shebang": lambda r: r["path"],
            "interpreters_not_in_bin_index": lambda r: (str(r["interpreter"]), r["path"]),
            "b25_programs_without_bin_index_entry": lambda r: (r["script"], r["binary"]),
            "b25_program_package_disagreements": lambda r: (r["script"], r["binary"]),
            "b25_programs_non_binary_kind": lambda r: (r["script"], r["token"]),
            "b25_unknown_programs": lambda r: (r["script"], str(r["unknown_program"])),
            "b25_cross_script_refs_unresolved": lambda r: (r["script"], str(r["ref"])),
            "b25_bins_not_used_by_any_script": lambda r: r["binary"],
            "non_git_path_identities": lambda r: (r["kind"], r["identity"]),
        }.get(key, str)
        for key in unmatched
    }
    return {key: sorted(unmatched[key], key=order[key]) for key in sorted(unmatched)}


# --------------------------------------------------------------------------
# meta
# --------------------------------------------------------------------------

def build_meta() -> dict:
    return {
        "task": TASK_ID,
        "issue": ISSUE,
        "artifact_family": "executable / npm script / CLI navigation",
        "read_only_source_base": READ_ONLY_SOURCE_BASE,
        "mailbox_base": MAILBOX_BASE,
        "producer_declared_source_bases": {
            "ZSB-B03": "not declared in the accepted inputs",
            "ZSB-B17": None,  # filled from the artifact
            "ZSB-B25": None,  # filled from the artifact (scripts.json has none;
                              # bin_index.json has none -> summary.json is not an
                              # accepted input, so nothing is recorded)
            "ZSB-R05": None,  # filled from the artifact
        },
        "inputs": [
            {"producer": p, "path": rel, "sha256": frozen}
            for p, rel, frozen in INPUTS
        ],
        "gate": "all six inputs parsed, sha256-verified on disk and as blobs at "
                f"mailbox base {MAILBOX_BASE} (which is verified to be an ancestor "
                "of HEAD) before any output byte is written",
        "join_rules": [
            "CLI command identity: exact B17 command/dispatch name, alias or "
            "case literal; R05 invocations join only when argv[1] equals such a "
            "token exactly",
            "npm script identity: exact B25 script name; bin identity: exact B25 "
            "binary name joined to the bin index entry of the same name",
            "file identity: exact repo-relative path strings declared by the "
            "producers; blob identities are compared as git blob sha1 at the "
            "mailbox base, never guessed",
            "no similarity, prefix, basename or case-insensitive matching; "
            "records that fail an exact join stay in unmatched.json",
        ],
        "execution_policy": "read/parse only: no discovered command, script, bin, "
                            "interpreter or executable file was executed",
        "sorting": "JSON keys sorted; command/alias/bin/script/path arrays sorted "
                   "by their exact identity string; unmatched arrays sorted by "
                   "their declared sort key",
        "determinism": "output depends only on the frozen input bytes and git "
                       "tree facts at the frozen mailbox base; no timestamps, "
                       "host paths, environment or locale data",
    }


# --------------------------------------------------------------------------
# main
# --------------------------------------------------------------------------

def main(argv: list[str]) -> int:
    here = Path(__file__).resolve().parent
    default_repo = here.parent.parent.parent
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--repo", default=str(default_repo),
                        help="repository root (default: the repository containing "
                             "this tool)")
    parser.add_argument("--out-dir", default=None,
                        help="output directory (default: "
                             "<repo>/zcode_docs/artifacts/ZSB-G10)")
    args = parser.parse_args(argv)

    repo = Path(args.repo).resolve()
    out_dir = Path(args.out_dir).resolve() if args.out_dir else \
        repo / "zcode_docs/artifacts/ZSB-G10"

    try:
        gate_git_state(repo)
        raw = gate_inputs(repo)
        check_b03(raw)
        check_b17(raw)
        check_b25(raw)
        check_r05(raw)

        unmatched: dict[str, list] = {key: [] for key in (
            "r05_invocations_unmatched",
            "b17_commands_without_r05_invocation",
            "inline_handler_commands",
            "b17_flags_without_command",
            "shebang_without_exec_bit",
            "executable_without_shebang",
            "interpreters_not_in_bin_index",
            "b25_programs_without_bin_index_entry",
            "b25_program_package_disagreements",
            "b25_programs_non_binary_kind",
            "b25_unknown_programs",
            "b25_cross_script_refs_unresolved",
            "b25_bins_not_used_by_any_script",
            "non_git_path_identities",
            "blob_disagreements",
        )}

        commands_doc, cmd_recon = build_commands_doc(repo, raw, unmatched)
        scripts_doc, b03_recon, b25_recon = build_scripts_doc(repo, raw, unmatched)
        unmatched = sort_unmatched(unmatched)

        meta = build_meta()
        b17 = raw["zcode_docs/artifacts/ZSB-B17/index.json"]
        r05 = raw["zcode_docs/artifacts/ZSB-R05/xnode/manifest.json"]
        meta["producer_declared_source_bases"]["ZSB-B17"] = b17["meta"]["source_base"]
        meta["producer_declared_source_bases"]["ZSB-R05"] = r05["source_commit"]
        meta["producer_declared_source_bases"]["ZSB-B25"] = (
            "not declared in the accepted inputs (scripts.json and bin_index.json "
            "carry no source-base field; ZSB-B25 summary.json is not an accepted "
            "ZSB-G10 input)")
        meta["producer_declared_source_bases"]["ZSB-B03"] = (
            "not declared in the accepted inputs (the two TSVs carry no "
            "source-base column)")

        counts = {
            "inputs_verified": len(INPUTS),
            "cli_commands": commands_doc["counts"]["b17_commands"],
            "r05_invocations_matched": commands_doc["counts"]["r05_invocations_matched"],
            "file_scripts": scripts_doc["counts"]["b03_distinct_paths"],
            "npm_scripts": scripts_doc["counts"]["b25_scripts"],
            "npm_bins_declared": scripts_doc["counts"]["b25_bins_declared"],
            "npm_bins_used": scripts_doc["counts"]["b25_bins_used_by_scripts"],
            "unmatched_records_total": sum(len(v) for v in unmatched.values()),
            "unmatched_records_by_section": {
                key: len(unmatched[key]) for key in unmatched
            },
        }

        commands_doc["meta"] = meta
        scripts_doc["meta"] = meta
        unmatched_doc = {
            "meta": meta,
            "counts": counts["unmatched_records_by_section"],
            "unmatched": unmatched,
            "notes": [
                "every section is exhaustive for its rule over the accepted "
                "inputs; an empty list is a positive statement that no record "
                "hit that rule",
                "'non_git_path_identities' records declared identities that are "
                "not repo-relative git paths at the mailbox base; they are kept "
                "as declared lockfile identities and never rewritten to a "
                "guessed path",
                "unmatched records are navigational facts only; no quality, "
                "ownership or currentness conclusion is drawn",
            ],
        }
        summary_doc = {
            "meta": meta,
            "counts": counts,
            "reconciliation": {
                "zsb_b03_executables_and_shebangs": b03_recon,
                "zsb_b17_cli": cmd_recon,
                "zsb_b25_npm_scripts_and_bins": b25_recon,
                "zsb_r05_runtime_manifest": {
                    "invocations_total": commands_doc["counts"]["r05_invocations"],
                    "invocations_matched_to_cli_command":
                        commands_doc["counts"]["r05_invocations_matched"],
                    "all_deterministic": r05["all_deterministic"],
                },
            },
            "reverse_index_proofs": {
                "cli_path_command_pairs": {
                    "forward_from_command_dossiers":
                        commands_doc["counts"]["forward_path_command_pairs"],
                    "reverse_from_producer_rows":
                        commands_doc["counts"]["reverse_path_command_pairs"],
                    "agree": commands_doc["counts"]["path_binding_counts_agree"],
                },
                "npm_script_bin_pairs": {
                    "forward_from_script_binaries_lists":
                        scripts_doc["counts"]["forward_script_bin_pairs"],
                    "reverse_from_program_rows":
                        scripts_doc["counts"]["reverse_script_bin_pairs"],
                    "agree": scripts_doc["counts"]["script_bin_binding_counts_agree"],
                },
            },
            "outputs": [
                {"path": f"zcode_docs/artifacts/ZSB-G10/{name}"}
                for name in OUTPUT_FILES
            ],
        }
    except GateError as exc:
        print(f"{TASK_ID} gate failure (no output written): {exc}", file=sys.stderr)
        return 1

    out_dir.mkdir(parents=True, exist_ok=True)
    for name, doc in (("commands.json", commands_doc),
                      ("scripts.json", scripts_doc),
                      ("unmatched.json", unmatched_doc),
                      ("summary.json", summary_doc)):
        (out_dir / name).write_bytes(dumps_json(doc).encode("utf-8"))
    print(f"{TASK_ID}: wrote {', '.join(OUTPUT_FILES)} into {out_dir}")
    print(f"{TASK_ID}: cli_commands={counts['cli_commands']} "
          f"r05_matched={counts['r05_invocations_matched']} "
          f"file_scripts={counts['file_scripts']} "
          f"npm_scripts={counts['npm_scripts']} "
          f"bins={counts['npm_bins_used']}/{counts['npm_bins_declared']} "
          f"unmatched={counts['unmatched_records_total']}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
