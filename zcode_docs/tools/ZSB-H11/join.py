#!/usr/bin/env python3
"""ZSB-H11 — Executable repository-provenance navigation (exact-identity join).

Joins the four accepted navigation bundles

  * ZSB-G10  zcode_docs/artifacts/ZSB-G10/commands.json  (xnode CLI commands)
  * ZSB-G10  zcode_docs/artifacts/ZSB-G10/scripts.json   (file scripts, npm scripts, bins)
  * ZSB-G09  zcode_docs/artifacts/ZSB-G09/files.json     (per-path tree/last-touch/PR provenance)
  * ZSB-G09  zcode_docs/artifacts/ZSB-G09/commits.json   (per-commit records with PR mapping)

into ONE provenance lookup that answers, for every CLI command / file script /
npm script / package bin record declared by ZSB-G10, which mechanical file
(tree blob identity), commit (last-touch sha) and PR (producer-declared
mapping, JSON null = explicit unknown) provenance the accepted ZSB-G09 facts
carry for the exact repo-relative source paths the record references.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists (an
     explicit --mailbox argument is checked against the same rules).
  2. If the checkout sits exactly at the mailbox commit, every frozen input
     path in the working tree must hash to its pin (refuses uncommitted
     tampering of a plain checkout).
  3. All four frozen inputs are extracted from the pinned mailbox commit's
     blobs (git show <commit>:<path>, never a mutable working tree) into a
     task-private mktemp scratch dir (removed on exit); each SHA-256 must
     equal its frozen pin and each must parse as JSON.
  4. Structural integrity of all four inputs from the frozen bytes only
     (section presence, unique stable identities, record-field agreement,
     producer count reconciliation, G10 path-index role re-derivation,
     G10 bin usage re-derivation, G09 count agreement between both bundles).
  5. Cross-base fact re-verification (required before any cross-base join):
     147231777d3e84e2519df8f27f4166bd506cc8be must be an ancestor of the
     read-only source base 64499dfa7abd49c73d9ecd6303c161071d4614cb and their
     diff must touch no production Go (*.go) or frozen Web (web/**) path.

Join rules (mechanical; exact stable identities only; nothing executed):

  * File identity: exact repo-relative path string equality between a
    ZSB-G10-declared source path and a ZSB-G09 file record. Where both
    producers declare a git blob sha1 for the same exact path, a disagreement
    is a hard stop (inconsistent frozen inputs -> exit 1, no output).
  * Commit identity: exact 40-hex sha equality between the joined file's
    ZSB-G09 b07_last_touch.commit_sha and a ZSB-G09 commit record. An absent
    sha is recorded explicitly under unmatched (the B08 index covers the
    first-parent chain only); it is never guessed.
  * PR provenance: carried verbatim from the ZSB-G09 records (path-level
    b08_commit_join and the joined commit record). JSON null is the
    producers' explicit unknown; no PR is ever inferred.
  * npm script / package bin records: ZSB-G10 declares no repo source path
    for npm scripts, and every package bin references a node_modules package
    path that is not a tracked git path; the exact-path lookup result is
    recorded per record (no_g09_file_record), never approximated.
  * No similarity, prefix, basename or case-insensitive matching; records
    that fail an exact join are preserved verbatim under unmatched.json.
  * No command, script, bin, interpreter or executable is executed; no
    support, security, ownership or currentness conclusion is drawn.

Determinism: output depends only on the frozen input bytes and the frozen
commit-relationship facts. Sorted JSON keys, explicit stable sorts for every
array, indent 2, trailing newline. No timestamps, host paths, environment
data or runtime versions. Two fresh isolated runs are byte-identical.

Usage: join.py --repo <repo> [--mailbox <sha>] --out-dir <dir>
"""

import argparse
import atexit
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

TASK_ID = "ZSB-H11"
GENERATOR = "zcode_docs/tools/ZSB-H11"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
EARLIER_BASE_COMMIT = "147231777d3e84e2519df8f27f4166bd506cc8be"
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

INPUT_COMMANDS = "zcode_docs/artifacts/ZSB-G10/commands.json"
INPUT_SCRIPTS = "zcode_docs/artifacts/ZSB-G10/scripts.json"
INPUT_G09_FILES = "zcode_docs/artifacts/ZSB-G09/files.json"
INPUT_G09_COMMITS = "zcode_docs/artifacts/ZSB-G09/commits.json"
INPUT_PINS = [
    (INPUT_COMMANDS,
     "15b25e7fe425f50b9bfa864daad3d12fe82c02e40bb792040dee698e8cc55b69",
     "ZSB-G10", "commands"),
    (INPUT_SCRIPTS,
     "edd8ceae044916ed37893ef9a128b82fff80ca52999306ce024f1edaa42f9a98",
     "ZSB-G10", "scripts"),
    (INPUT_G09_FILES,
     "117f172bc75ce4d47676bb301d856f580e30a2ab348241697f84a02a6495794c",
     "ZSB-G09", "files"),
    (INPUT_G09_COMMITS,
     "612a07fc5262248d19e4bfaef925e78d5ee5620b80edfe2b07a8ce5d2b98652c",
     "ZSB-G09", "commits"),
]

HEX40 = re.compile(r"^[0-9a-f]{40}$")

DIE_EXIT_TAMPER = 1  # provenance/integrity failure: no output written


class GateError(Exception):
    pass


def fail(msg):
    raise GateError(msg)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 16), b""):
            h.update(chunk)
    return h.hexdigest()


def git(repo, *args, ok_fail=False):
    proc = subprocess.run(
        ["git", "-C", repo, *args], capture_output=True, text=True
    )
    if proc.returncode != 0 and not ok_fail:
        fail("git %s failed: %s" % (" ".join(args), proc.stderr.strip()))
    return proc


def is_int(v):
    return isinstance(v, int) and not isinstance(v, bool)


def is_hex40(v):
    return isinstance(v, str) and bool(HEX40.fullmatch(v))


# ---------------------------------------------------------------------------
# Gate steps 1-3: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h11-inputs-")
    atexit.register(shutil.rmtree, scratch, ignore_errors=True)
    extracted = {}
    for path, pin, _task, _kind in INPUT_PINS:
        target = os.path.join(scratch, path.replace("/", os.sep))
        os.makedirs(os.path.dirname(target), exist_ok=True)
        proc = subprocess.run(
            ["git", "-C", repo, "show", "%s:%s" % (mailbox, path)],
            capture_output=True,
        )
        if proc.returncode != 0:
            fail("input missing at mailbox commit %s: %s" % (mailbox, path))
        with open(target, "wb") as fh:
            fh.write(proc.stdout)
        got = sha256_file(target)
        if got != pin:
            fail("hash mismatch for %s: got %s, pinned %s" % (path, got, pin))
        extracted[path] = target
    return extracted


def load_json(path, label):
    with open(path, "r", encoding="utf-8") as fh:
        try:
            return json.load(fh)
        except json.JSONDecodeError as exc:
            fail("%s input is not valid JSON: %s" % (label, exc))


# ---------------------------------------------------------------------------
# Gate step 5: cross-base fact (frozen commits only; before any join)
# ---------------------------------------------------------------------------

def check_cross_base_fact(repo):
    proc = git(repo, "merge-base", "--is-ancestor",
               EARLIER_BASE_COMMIT, SOURCE_BASE_COMMIT, ok_fail=True)
    if proc.returncode != 0:
        fail(
            "cross-base fact violated: %s is not an ancestor of %s"
            % (EARLIER_BASE_COMMIT, SOURCE_BASE_COMMIT)
        )
    proc = git(repo, "diff", "--name-only",
               EARLIER_BASE_COMMIT, SOURCE_BASE_COMMIT)
    changed = sorted(l for l in proc.stdout.splitlines() if l)
    production = [
        p for p in changed if p.endswith(".go") or p.startswith("web/")
    ]
    if production:
        fail(
            "cross-base diff touches production Go/Web paths: %r" % production
        )
    return changed


# ---------------------------------------------------------------------------
# Gate step 4: structural integrity of all four inputs (frozen bytes only)
# ---------------------------------------------------------------------------

def check_g10_commands(doc):
    for section in ("cli", "counts", "meta"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G10 commands malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task") != "ZSB-G10":
        fail("ZSB-G10 commands malformed: meta.task != ZSB-G10")
    cli = doc["cli"]
    for key in ("alias_index", "commands", "flagsets", "path_index",
                "source_files"):
        if not isinstance(cli.get(key), list):
            fail("ZSB-G10 commands malformed: cli.%s not a list" % key)
    for key in ("binary", "package"):
        if not isinstance(cli.get(key), str) or not cli[key]:
            fail("ZSB-G10 commands malformed: cli.%s not a string" % key)

    names = set()
    per_command_flags = {}
    forward_pairs = set()
    for cmd in cli["commands"]:
        name = cmd.get("name")
        if not isinstance(name, str) or not name:
            fail("ZSB-G10 command record with missing name")
        if name in names:
            fail("ZSB-G10 duplicate command name %r" % name)
        names.add(name)
        paths = cmd.get("paths")
        if not isinstance(paths, list) or not paths:
            fail("ZSB-G10 command %r: paths missing/empty" % name)
        for p in paths:
            if not isinstance(p, str) or not p:
                fail("ZSB-G10 command %r: bad path entry" % name)
            forward_pairs.add((p, name))
        if sorted(set(paths)) != sorted(paths):
            fail("ZSB-G10 command %r: paths not unique/sorted-stable" % name)
        b17 = cmd.get("b17")
        if not isinstance(b17, dict):
            fail("ZSB-G10 command %r: missing b17 block" % name)
        disp = b17.get("dispatch")
        if not isinstance(disp, dict):
            fail("ZSB-G10 command %r: missing dispatch" % name)
        for f in ("file", "canonical", "handler_kind"):
            if not isinstance(disp.get(f), str) or not disp[f]:
                fail("ZSB-G10 command %r: bad dispatch.%s" % (name, f))
        if not isinstance(b17.get("handler"), str):
            fail("ZSB-G10 command %r: b17.handler not a string" % name)
        if not is_int(disp.get("line")) or disp["line"] < 1:
            fail("ZSB-G10 command %r: bad dispatch.line" % name)
        if not isinstance(disp.get("case_literals"), list):
            fail("ZSB-G10 command %r: dispatch.case_literals not a list" % name)
        for lit in disp["case_literals"]:
            if not isinstance(lit, str) or not lit:
                fail("ZSB-G10 command %r: bad dispatch case literal" % name)
        fs = b17.get("flagset")
        if fs is not None:
            if not isinstance(fs, dict):
                fail("ZSB-G10 command %r: flagset not dict/null" % name)
            for f in ("file",):
                if not isinstance(fs.get(f), str) or not fs[f]:
                    fail("ZSB-G10 command %r: bad flagset.%s" % (name, f))
            if not is_int(fs.get("line")) or fs["line"] < 1:
                fail("ZSB-G10 command %r: bad flagset.line" % name)
        flags = b17.get("flags")
        if not isinstance(flags, list):
            fail("ZSB-G10 command %r: flags not a list" % name)
        for fl in flags:
            for f in ("name", "file"):
                if not isinstance(fl.get(f), str) or not fl[f]:
                    fail("ZSB-G10 command %r: bad flag.%s" % (name, f))
            if not is_int(fl.get("line")) or fl["line"] < 1:
                fail("ZSB-G10 command %r: bad flag.line" % name)
        per_command_flags[name] = flags

    for a in cli["alias_index"]:
        if not isinstance(a.get("alias"), str) or not isinstance(
                a.get("canonical"), str):
            fail("ZSB-G10 alias_index entry with non-string identity")
        if a["canonical"] not in names:
            fail("ZSB-G10 alias %r points at unknown command" % a["alias"])
    if len({a["alias"] for a in cli["alias_index"]}) != len(cli["alias_index"]):
        fail("ZSB-G10 duplicate alias identity")

    fs_keys = set()
    for fs in cli["flagsets"]:
        if not isinstance(fs.get("file"), str) or not is_int(fs.get("line")):
            fail("ZSB-G10 flagset record with bad file/line")
        key = (fs["file"], fs["line"])
        if key in fs_keys:
            fail("ZSB-G10 duplicate flagset position %r" % (key,))
        fs_keys.add(key)

    src_paths = set()
    for s in cli["source_files"]:
        if not isinstance(s.get("path"), str) or not s["path"]:
            fail("ZSB-G10 source_files record with bad path")
        if s["path"] in src_paths:
            fail("ZSB-G10 duplicate source_files path %r" % s["path"])
        src_paths.add(s["path"])
        if not is_hex40(s.get("blob_sha1_at_mailbox_base")):
            fail("ZSB-G10 source_files %r: bad blob sha1" % s["path"])
        if not is_hex40(s.get("blob_sha1_declared")):
            fail("ZSB-G10 source_files %r: bad declared blob sha1" % s["path"])
        if not isinstance(s.get("blob_agrees"), bool):
            fail("ZSB-G10 source_files %r: blob_agrees not bool" % s["path"])

    pi_paths = set()
    reverse_pairs = set()
    roles_by_path = {}
    for pi in cli["path_index"]:
        p = pi.get("path")
        if not isinstance(p, str) or p in pi_paths:
            fail("ZSB-G10 path_index duplicate/missing path")
        pi_paths.add(p)
        cmds = pi.get("commands")
        if not isinstance(cmds, list) or sorted(set(cmds)) != sorted(cmds):
            fail("ZSB-G10 path_index %r: commands not unique/stable" % p)
        if not set(cmds) <= names:
            fail("ZSB-G10 path_index %r: unknown command listed" % p)
        if pi.get("command_count") != len(cmds):
            fail("ZSB-G10 path_index %r: command_count mismatch" % p)
        for c in cmds:
            reverse_pairs.add((p, c))
        roles_by_path[p] = pi.get("roles")

    if src_paths != forward_paths_union(cli) or pi_paths != src_paths:
        fail("ZSB-G10 path sets disagree (source_files / commands / path_index)")
    if forward_pairs != reverse_pairs:
        fail("ZSB-G10 forward/reverse path-command pairs disagree")

    # path_index roles re-derivation (G10-internal consistency)
    for p in pi_paths:
        want = {
            "dispatch": sorted(
                c["name"] for c in cli["commands"]
                if c["b17"]["dispatch"]["file"] == p
            ),
            "flagset_declaration": sorted(
                c["name"] for c in cli["commands"]
                if isinstance(c["b17"].get("flagset"), dict)
                and c["b17"]["flagset"]["file"] == p
            ),
            "flag_declaration": sorted({
                c["name"] for c in cli["commands"]
                if any(fl["file"] == p for fl in c["b17"]["flags"])
            }),
        }
        if roles_by_path[p] != want:
            fail("ZSB-G10 path_index roles for %r do not re-derive" % p)

    for key in ("help", "version"):
        block = cli.get(key)
        if not isinstance(block, dict) or not isinstance(
                block.get("file"), str):
            fail("ZSB-G10 cli.%s malformed" % key)

    # every referenced file must be one of the declared source paths
    referenced = set(src_paths)
    for c in cli["commands"]:
        referenced.add(c["b17"]["dispatch"]["file"])
        if isinstance(c["b17"].get("flagset"), dict):
            referenced.add(c["b17"]["flagset"]["file"])
        for fl in c["b17"]["flags"]:
            referenced.add(fl["file"])
    for fs in cli["flagsets"]:
        referenced.add(fs["file"])
    referenced.add(cli["help"]["file"])
    referenced.add(cli["version"]["file"])
    if referenced != src_paths:
        fail("ZSB-G10 file references outside the declared source path set")

    invocations = [
        inv for c in cli["commands"] for inv in c.get("r05_invocations") or []
    ]
    for inv in invocations:
        if not isinstance(inv.get("argv"), list):
            fail("ZSB-G10 r05 invocation without argv")
        if inv.get("matched_to_command") not in names:
            fail("ZSB-G10 r05 invocation matched to unknown command")
    rm = doc.get("runtime_manifest")
    if not isinstance(rm, dict):
        fail("ZSB-G10 commands malformed: missing runtime_manifest")
    if rm.get("invocation_count") != len(invocations):
        fail("ZSB-G10 runtime_manifest.invocation_count does not reconcile")
    for inv in rm.get("invocations") or []:
        if inv.get("matched_to_command") not in names:
            fail("ZSB-G10 runtime invocation matched to unknown command")

    total_flags = sum(len(v) for v in per_command_flags.values())
    distinct_flag_positions = {
        (fl["file"], fl["line"])
        for v in per_command_flags.values() for fl in v
    }
    c = doc["counts"]
    expect = {
        "b17_commands": len(cli["commands"]),
        "b17_alias_bindings": len(cli["alias_index"]),
        "b17_flagsets": len(cli["flagsets"]),
        "b17_flag_entries_attached_to_commands": total_flags,
        "b17_flags_declared": len(distinct_flag_positions),
        "b17_shared_flagset_duplication":
            total_flags - len(distinct_flag_positions),
        "b17_dispatch_cases": sum(
            1 for x in cli["commands"] if x["b17"].get("dispatch")),
        "b17_dispatch_cases_joined": sum(
            1 for x in cli["commands"] if x["b17"].get("dispatch")),
        "b17_source_files": len(cli["source_files"]),
        "b17_source_files_blob_verified": sum(
            1 for s in cli["source_files"] if s["blob_agrees"]),
        "distinct_command_paths": len(src_paths),
        "forward_path_command_pairs": len(forward_pairs),
        "reverse_path_command_pairs": len(reverse_pairs),
        "r05_invocations": len(invocations),
        "r05_invocations_matched": sum(
            1 for i in invocations if i.get("matched_to_command")),
        "r05_invocations_unmatched": sum(
            1 for i in invocations if not i.get("matched_to_command")),
    }
    for k, v in expect.items():
        if c.get(k) != v:
            fail("ZSB-G10 commands counts.%s = %r, recomputed %r"
                 % (k, c.get(k), v))
    if c.get("path_binding_counts_agree") is not True:
        fail("ZSB-G10 commands counts.path_binding_counts_agree is not true")


def forward_paths_union(cli):
    out = set()
    for c in cli["commands"]:
        out.update(c["paths"])
    return out


def check_g10_scripts(doc):
    for section in ("counts", "file_scripts", "meta", "npm_scripts"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G10 scripts malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task") != "ZSB-G10":
        fail("ZSB-G10 scripts malformed: meta.task != ZSB-G10")

    fs = doc["file_scripts"]
    for key in ("files", "sources"):
        if not isinstance(fs.get(key), list):
            fail("ZSB-G10 file_scripts.%s not a list" % key)
    seen = set()
    for rec in fs["files"]:
        p = rec.get("path")
        if not isinstance(p, str) or not p or p in seen:
            fail("ZSB-G10 file_scripts duplicate/missing path")
        seen.add(p)
        if not is_hex40(rec.get("object_sha")):
            fail("ZSB-G10 file_scripts %r: bad object_sha" % p)
        if not is_hex40(rec.get("blob_sha1_at_mailbox_base")):
            fail("ZSB-G10 file_scripts %r: bad blob sha1" % p)
        if not isinstance(rec.get("blob_agrees"), bool):
            fail("ZSB-G10 file_scripts %r: blob_agrees not bool" % p)
        for f in ("mode", "shebang"):
            if not isinstance(rec.get(f), str):
                fail("ZSB-G10 file_scripts %r: bad %s" % (p, f))
        interp = rec.get("interpreter")
        if not isinstance(interp, dict) or not isinstance(
                interp.get("program"), str):
            fail("ZSB-G10 file_scripts %r: bad interpreter" % p)

    npm = doc["npm_scripts"]
    for key in ("bin_index", "scripts", "sources"):
        if not isinstance(npm.get(key), list):
            fail("ZSB-G10 npm_scripts.%s not a list" % key)
    script_names = set()
    forward_bin_pairs = set()
    programs_total = 0
    programs_resolved = 0
    programs_unknown = 0
    for rec in npm["scripts"]:
        n = rec.get("name")
        if not isinstance(n, str) or not n or n in script_names:
            fail("ZSB-G10 npm script duplicate/missing name")
        script_names.add(n)
        if not isinstance(rec.get("command"), str):
            fail("ZSB-G10 npm script %r: bad command" % n)
        bins = rec.get("binaries")
        if not isinstance(bins, list) or sorted(set(bins)) != sorted(bins):
            fail("ZSB-G10 npm script %r: binaries not unique/stable" % n)
        for pr in rec.get("programs") or []:
            programs_total += 1
            if not isinstance(pr.get("token"), str):
                fail("ZSB-G10 npm script %r: program without token" % n)
            if pr.get("resolved") is True:
                programs_resolved += 1
                m = pr.get("bin_index_match")
                if not isinstance(m, dict) or not isinstance(
                        m.get("binary"), str):
                    fail("ZSB-G10 npm script %r: bad bin_index_match" % n)
                forward_bin_pairs.add((n, m["binary"]))
            else:
                programs_unknown += 1
        derived = sorted(pr["bin_index_match"]["binary"]
                         for pr in rec.get("programs") or []
                         if pr.get("resolved") is True)
        if derived != sorted(bins):
            fail("ZSB-G10 npm script %r: binaries do not re-derive" % n)
        for ref in rec.get("cross_script_refs") or []:
            if ref not in script_names and ref != n:
                if not isinstance(ref, str):
                    fail("ZSB-G10 npm script %r: bad cross ref" % n)

    bins = {}
    for b in npm["bin_index"]:
        name = b.get("binary")
        if not isinstance(name, str) or not name or name in bins:
            fail("ZSB-G10 bin_index duplicate/missing binary")
        bins[name] = b
        if not isinstance(b.get("package"), str) or not b["package"]:
            fail("ZSB-G10 bin %r: bad package" % name)
        if not isinstance(b.get("used_by_scripts"), list):
            fail("ZSB-G10 bin %r: bad used_by_scripts" % name)

    reverse_bin_pairs = set()
    for name, b in bins.items():
        used = sorted(x for x in b["used_by_scripts"])
        if sorted(set(used)) != used:
            fail("ZSB-G10 bin %r: used_by_scripts not unique/stable" % name)
        if not set(used) <= script_names:
            fail("ZSB-G10 bin %r: used_by_scripts names unknown" % name)
        if b.get("usage_count") != len(used):
            fail("ZSB-G10 bin %r: usage_count does not reconcile" % name)
        for s in used:
            reverse_bin_pairs.add((s, name))
    if forward_bin_pairs != reverse_bin_pairs:
        fail("ZSB-G10 forward/reverse script-bin pairs disagree")

    for rec in npm["scripts"]:
        own_unknown = sum(
            1 for pr in rec.get("programs") or []
            if pr.get("resolved") is not True)
        if rec.get("all_resolved") is not (own_unknown == 0):
            fail("ZSB-G10 npm script %r: all_resolved does not re-derive"
                 % rec["name"])

    c = doc["counts"]
    expect = {
        "b25_scripts": len(npm["scripts"]),
        "b25_bins_declared": len(bins),
        "b25_bins_used_by_scripts": sum(
            1 for b in bins.values() if b["used_by_scripts"]),
        "b25_bins_not_used": sum(
            1 for b in bins.values() if not b["used_by_scripts"]),
        "b25_script_programs": programs_total,
        "b25_programs_resolved": programs_resolved,
        "b25_unknown_programs": programs_unknown,
        "b25_bins_on_git_paths": sum(
            1 for b in bins.values()
            if b.get("package_path_is_git_path_at_mailbox_base") is True),
        "forward_script_bin_pairs": len(forward_bin_pairs),
        "reverse_script_bin_pairs": len(reverse_bin_pairs),
        "b03_distinct_paths": len(fs["files"]),
        "b03_executable_rows": sum(
            1 for r in fs["files"] if r.get("in_executable_index")),
        "b03_shebang_rows": sum(
            1 for r in fs["files"] if r.get("in_shebang_index")),
        "b03_paths_in_both_indexes": sum(
            1 for r in fs["files"]
            if r.get("in_executable_index") and r.get("in_shebang_index")),
        "b03_paths_executable_and_shebang": sum(
            1 for r in fs["files"]
            if r.get("in_executable_index") and r.get("in_shebang_index")),
        "b03_blob_verified": sum(
            1 for r in fs["files"] if r.get("blob_agrees")),
        "b03_distinct_interpreters": len({
            r["interpreter"]["program"] for r in fs["files"]}),
    }
    for k, v in expect.items():
        if c.get(k) != v:
            fail("ZSB-G10 scripts counts.%s = %r, recomputed %r"
                 % (k, c.get(k), v))
    if c.get("script_bin_binding_counts_agree") is not True:
        fail("ZSB-G10 scripts counts.script_bin_binding_counts_agree not true")


def check_g09(doc_files, doc_commits):
    if not isinstance(doc_files.get("meta"), dict) or not isinstance(
            doc_files.get("files"), list):
        fail("ZSB-G09 files malformed: missing/invalid meta/files")
    if not isinstance(doc_commits.get("meta"), dict) or not isinstance(
            doc_commits.get("commits"), list):
        fail("ZSB-G09 commits malformed: missing/invalid meta/commits")
    if doc_files["meta"].get("task_id") != "ZSB-G09":
        fail("ZSB-G09 files malformed: meta.task_id != ZSB-G09")
    if doc_commits["meta"].get("task_id") != "ZSB-G09":
        fail("ZSB-G09 commits malformed: meta.task_id != ZSB-G09")
    if not isinstance(doc_files.get("files"), list):
        fail("ZSB-G09 files malformed: files not a list")
    if not isinstance(doc_commits.get("commits"), list):
        fail("ZSB-G09 commits malformed: commits not a list")
    if doc_files["meta"].get("counts") != doc_commits["meta"].get("counts"):
        fail("ZSB-G09 files/commits declared counts disagree")

    seen = set()
    for rec in doc_files["files"]:
        p = rec.get("path")
        if not isinstance(p, str) or not p or p in seen:
            fail("ZSB-G09 files duplicate/missing path")
        seen.add(p)
        b1 = rec.get("b01_tree")
        if not isinstance(b1, dict) or not is_hex40(b1.get("object_sha")):
            fail("ZSB-G09 files %r: bad b01_tree.object_sha" % p)
        lt = rec.get("b07_last_touch")
        if not isinstance(lt, dict) or not is_hex40(lt.get("commit_sha")):
            fail("ZSB-G09 files %r: bad b07_last_touch.commit_sha" % p)
        if not isinstance(lt.get("subject"), str):
            fail("ZSB-G09 files %r: bad subject" % p)
        if not isinstance(rec.get("b08_commit_join"), dict):
            fail("ZSB-G09 files %r: missing b08_commit_join" % p)

    seen_c = set()
    for rec in doc_commits["commits"]:
        s = rec.get("sha")
        if not is_hex40(s) or s in seen_c:
            fail("ZSB-G09 commits duplicate/missing/bad sha")
        seen_c.add(s)
        if rec.get("pr") is not None and not is_int(rec["pr"]):
            fail("ZSB-G09 commit %r: pr neither int nor null" % s[:12])
        if rec.get("pr_source") is not None and not isinstance(
                rec["pr_source"], str):
            fail("ZSB-G09 commit %r: pr_source neither str nor null" % s[:12])
        if not isinstance(rec.get("subject"), str):
            fail("ZSB-G09 commit %r: bad subject" % s[:12])

    counts = doc_files["meta"]["counts"]
    if counts.get("b01_rows") != len(doc_files["files"]):
        fail("ZSB-G09 counts.b01_rows does not reconcile")
    if counts.get("b07_rows") != len(doc_files["files"]):
        fail("ZSB-G09 counts.b07_rows does not reconcile")
    if counts.get("b08_commits") != len(doc_commits["commits"]):
        fail("ZSB-G09 counts.b08_commits does not reconcile")
    if counts.get("files", {}).get("total") != len(doc_files["files"]):
        fail("ZSB-G09 counts.files.total does not reconcile")


# ---------------------------------------------------------------------------
# Join (exact stable identities only)
# ---------------------------------------------------------------------------

def path_reference_kinds(g10_commands, g10_scripts):
    """Map each exact repo-relative path -> sorted list of G10 record kinds
    that reference it (mechanical loci, no inference)."""
    kinds = {}

    def add(path, kind):
        kinds.setdefault(path, set()).add(kind)

    for s in g10_commands["cli"]["source_files"]:
        add(s["path"], "cli.source_files")
    for pi in g10_commands["cli"]["path_index"]:
        add(pi["path"], "cli.path_index")
    for c in g10_commands["cli"]["commands"]:
        for p in c["paths"]:
            add(p, "cli.commands[].paths")
        add(c["b17"]["dispatch"]["file"], "cli.commands[].b17.dispatch.file")
        if isinstance(c["b17"].get("flagset"), dict):
            add(c["b17"]["flagset"]["file"], "cli.commands[].b17.flagset.file")
        for fl in c["b17"]["flags"]:
            add(fl["file"], "cli.commands[].b17.flags[].file")
    for fs in g10_commands["cli"]["flagsets"]:
        add(fs["file"], "cli.flagsets[].file")
    add(g10_commands["cli"]["help"]["file"], "cli.help.file")
    add(g10_commands["cli"]["version"]["file"], "cli.version.file")
    for r in g10_scripts["file_scripts"]["files"]:
        add(r["path"], "file_scripts.files[].path")
    return {p: sorted(v) for p, v in kinds.items()}


def g10_declared_blob_shas(g10_commands, g10_scripts):
    out = {}

    def add(path, sha, locus):
        out.setdefault(path, []).append((sha, locus))

    for s in g10_commands["cli"]["source_files"]:
        add(s["path"], s["blob_sha1_at_mailbox_base"],
            "ZSB-G10 commands.json cli.source_files[].blob_sha1_at_mailbox_base")
    for r in g10_scripts["file_scripts"]["files"]:
        add(r["path"], r["blob_sha1_at_mailbox_base"],
            "ZSB-G10 scripts.json file_scripts.files[].blob_sha1_at_mailbox_base")
    return out


def build(g10_commands, g10_scripts, g09_files, g09_commits, cross_base):
    files_by_path = {r["path"]: r for r in g09_files["files"]}
    commits_by_sha = {r["sha"]: r for r in g09_commits["commits"]}

    ref_kinds = path_reference_kinds(g10_commands, g10_scripts)
    declared_shas = g10_declared_blob_shas(g10_commands, g10_scripts)

    files = {}
    unmatched_paths = []
    for path in sorted(ref_kinds):
        g09 = files_by_path.get(path)
        if g09 is None:
            unmatched_paths.append({
                "path": path,
                "referenced_by": ref_kinds[path],
                "g10_declared_blob_sha1": (
                    declared_shas.get(path, [(None, None)])[0][0]
                    if path in declared_shas else None),
                "join": "no_g09_file_record",
                "evidence": (
                    "no ZSB-G09 file record at this exact repo-relative path "
                    "(exact path-string join failed; no provenance joined, "
                    "never matched by prefix/basename/similarity)"
                ),
            })
            continue
        shas = {sha for sha, _locus in declared_shas.get(path, [])}
        g09_sha = g09["b01_tree"]["object_sha"]
        if shas and shas != {g09_sha}:
            fail(
                "blob sha1 disagreement at exact path %s: ZSB-G09 %s vs "
                "ZSB-G10 %s (inconsistent frozen inputs)"
                % (path, g09_sha, sorted(shas))
            )
        lt = g09["b07_last_touch"]
        commit = commits_by_sha.get(lt["commit_sha"])
        if commit is None:
            commit_join = "absent_from_g09_commit_records"
            pr = None
            pr_source = None
            pr_resolution = (
                "unknown_last_touch_commit_absent_from_g09_commit_records"
            )
            pr_evidence = (
                "last-touch sha %s has no ZSB-G09 commit record (the B08 "
                "index covers the first-parent chain only); PR unknown, "
                "never guessed" % lt["commit_sha"]
            )
        else:
            commit_join = "exact_sha_match"
            pr = commit["pr"]
            pr_source = commit["pr_source"]
            if pr is None:
                pr_resolution = "unknown_commit_record_pr_null"
                pr_evidence = (
                    "joined ZSB-G09 commit record carries pr=null (the "
                    "producers' explicit unknown)"
                )
            else:
                pr_resolution = "resolved_from_g09_commit_record"
                pr_evidence = (
                    "carried verbatim from the joined ZSB-G09 commit record"
                )
        files[path] = {
            "path": path,
            "referenced_by": ref_kinds[path],
            "file_join": "exact_path_match",
            "g10_declared_blob_sha1": sorted(shas)[0] if shas else None,
            "g10_blob_sha1_agrees_with_g09_b01_tree": (
                True if shas else None),
            "g09_b01_tree": g09["b01_tree"],
            "g09_b07_last_touch": lt,
            "g09_b08_commit_join": g09["b08_commit_join"],
            "commit_join": commit_join,
            "g09_commit_record": commit,
            "pr": pr,
            "pr_source": pr_source,
            "pr_resolution": pr_resolution,
            "pr_evidence": pr_evidence,
        }

    def path_nav(path):
        f = files.get(path)
        if f is None:
            return {
                "path": path,
                "file_join": "no_g09_file_record",
                "last_touch_commit_sha": None,
                "commit_join": "not_attempted_no_file_record",
                "pr": None,
                "pr_resolution": "unknown_no_g09_file_record",
            }
        return {
            "path": path,
            "file_join": f["file_join"],
            "blob_sha1": f["g09_b01_tree"]["object_sha"],
            "last_touch_commit_sha": f["g09_b07_last_touch"]["commit_sha"],
            "last_touch_subject": f["g09_b07_last_touch"]["subject"],
            "commit_join": f["commit_join"],
            "pr": f["pr"],
            "pr_source": f["pr_source"],
            "pr_resolution": f["pr_resolution"],
        }

    commands = []
    for c in sorted(g10_commands["cli"]["commands"],
                    key=lambda x: x["name"]):
        b17 = c["b17"]
        commands.append({
            "name": c["name"],
            "sources": c["sources"],
            "paths": c["paths"],
            "dispatch": {
                "file": b17["dispatch"]["file"],
                "line": b17["dispatch"]["line"],
                "canonical": b17["dispatch"]["canonical"],
                "case_literals": b17["dispatch"]["case_literals"],
                "handler": b17["handler"],
                "handler_kind": b17["dispatch"]["handler_kind"],
            },
            "flagset": (
                None if b17.get("flagset") is None else {
                    "file": b17["flagset"]["file"],
                    "line": b17["flagset"]["line"],
                    "name": b17["flagset"].get("name"),
                    "name_kind": b17["flagset"].get("name_kind"),
                }
            ),
            "flags": [
                {"name": fl["name"], "file": fl["file"], "line": fl["line"],
                 "type": fl.get("type"), "flagset": fl.get("flagset")}
                for fl in b17["flags"]
            ],
            "r05_observed": c["r05_observed"],
            "r05_invocation_count": len(c.get("r05_invocations") or []),
            "path_provenance": {p: path_nav(p) for p in c["paths"]},
        })

    file_scripts = []
    for r in sorted(g10_scripts["file_scripts"]["files"],
                    key=lambda x: x["path"]):
        file_scripts.append({
            "path": r["path"],
            "sources": r["sources"],
            "mode": r["mode"],
            "executable": r["executable"],
            "in_executable_index": r["in_executable_index"],
            "in_shebang_index": r["in_shebang_index"],
            "shebang": r["shebang"],
            "interpreter": r["interpreter"],
            "blob_sha1": r["object_sha"],
            "path_provenance": path_nav(r["path"]),
        })

    bins_by_name = {b["binary"]: b
                    for b in g10_scripts["npm_scripts"]["bin_index"]}
    unmatched_bins = []
    npm_bins = []
    for name in sorted(bins_by_name):
        b = bins_by_name[name]
        package = b["package"]
        pkg_join = (
            "exact_path_match" if package in files_by_path
            else "no_g09_file_record"
        )
        rec = {
            "binary": name,
            "package": package,
            "sources": b["sources"],
            "used_by_scripts": b["used_by_scripts"],
            "usage_count": b["usage_count"],
            "g10_declared_package_path_is_git_path_at_mailbox_base": b.get(
                "package_path_is_git_path_at_mailbox_base"),
            "package_path_provenance": {
                "join": pkg_join,
                "g09_file_record": (
                    files_by_path[package] if pkg_join == "exact_path_match"
                    else None),
            },
        }
        npm_bins.append(rec)
        if pkg_join == "no_g09_file_record":
            unmatched_bins.append({
                "binary": name,
                "package": package,
                "used_by_scripts": b["used_by_scripts"],
                "usage_count": b["usage_count"],
                "g10_declared_package_path_is_git_path_at_mailbox_base": b.get(
                    "package_path_is_git_path_at_mailbox_base"),
                "evidence": (
                    "no ZSB-G09 file record at the exact package path %s and "
                    "ZSB-G10 declares the package path is not a git path at "
                    "the mailbox base; no mechanical file/commit/PR "
                    "provenance exists for this bin record" % package
                ),
            })

    unmatched_scripts = []
    npm_scripts = []
    for r in sorted(g10_scripts["npm_scripts"]["scripts"],
                    key=lambda x: x["name"]):
        npm_scripts.append({
            "name": r["name"],
            "command": r["command"],
            "sources": r["sources"],
            "all_resolved": r["all_resolved"],
            "binaries": r["binaries"],
            "programs": [
                {"token": p["token"], "kind": p.get("kind"),
                 "binary": p.get("binary"), "package": p.get("package"),
                 "resolved": p.get("resolved")}
                for p in r["programs"]
            ],
            "repo_path_provenance": {
                "join": "no_declared_repo_path",
                "evidence": (
                    "ZSB-G10 declares no repo-relative source path for npm "
                    "script records (their declarations live in the npm "
                    "package manifest outside the frozen ZSB-G10 input "
                    "fields); no file/commit/PR join is attempted and none "
                    "is guessed"
                ),
            },
            "bin_package_provenance": {
                p.get("binary"): (
                    "exact_path_match" if p.get("package") in files_by_path
                    else "no_g09_file_record")
                for p in r["programs"] if p.get("package")
            },
        })
        unmatched_scripts.append({
            "name": r["name"],
            "command": r["command"],
            "evidence": (
                "npm script record carries no repo-relative source path in "
                "the frozen ZSB-G10 input; preserved unresolved rather than "
                "joined to any guessed path"
            ),
        })

    unmatched_commits = []
    seen_lt = {}
    for path in sorted(files):
        sha = files[path]["g09_b07_last_touch"]["commit_sha"]
        seen_lt.setdefault(sha, []).append(path)
    for sha in sorted(seen_lt):
        if sha not in commits_by_sha:
            unmatched_commits.append({
                "commit_sha": sha,
                "affected_paths": sorted(seen_lt[sha]),
                "evidence": (
                    "last-touch commit sha has no record in the ZSB-G09 "
                    "commit list (%d first-parent B08 records); the "
                    "path-level PR stays the ZSB-G09 explicit unknown and "
                    "no commit/PR provenance is inferred"
                    % len(g09_commits["commits"])
                ),
            })

    unknown_pr_paths = [
        {
            "path": path,
            "last_touch_commit_sha": files[path][
                "g09_b07_last_touch"]["commit_sha"],
            "commit_join": files[path]["commit_join"],
            "pr_resolution": files[path]["pr_resolution"],
            "evidence": files[path]["pr_evidence"],
        }
        for path in sorted(files) if files[path]["pr"] is None
    ]

    invocations = sorted(
        [inv for c in g10_commands["cli"]["commands"]
         for inv in c.get("r05_invocations") or []],
        key=lambda i: (i["label"], tuple(i["argv"])),
    )

    classifications = {
        "zsb_r05_runtime_invocations": {
            "classification": (
                "ZSB-R05 runtime invocation facts preserved verbatim from "
                "ZSB-G10: they are recorded observations of the frozen "
                "binary, carry no repo path, and are never joined to "
                "file/commit/PR provenance by ZSB-H11"
            ),
            "count": len(invocations),
            "items": [
                {
                    "label": i["label"],
                    "argv": i["argv"],
                    "matched_to_command": i["matched_to_command"],
                    "matched_via": i["matched_via"],
                    "exit_code": i["exit_code"],
                    "deterministic": i["deterministic"],
                }
                for i in invocations
            ],
        },
        "g09_file_records_not_referenced_by_g10": {
            "classification": (
                "ZSB-G09 holds 348 file records; only the paths referenced "
                "by exact identity from ZSB-G10 records are joined by "
                "ZSB-H11. The remaining records are out of ZSB-H11 scope "
                "(no ZSB-G10 record references them); no fact about them is "
                "added, changed or judged here"
            ),
            "g09_file_records_total": len(g09_files["files"]),
            "referenced_by_g10": len(files) + len(unmatched_paths),
            "not_referenced_by_g10": (
                len(g09_files["files"]) - len(files) - len(unmatched_paths)),
        },
        "g09_commit_records_not_referenced_by_g10": {
            "classification": (
                "ZSB-G09 holds 220 commit records; only last-touch shas of "
                "joined paths are looked up by exact sha. The remaining "
                "commit records are out of ZSB-H11 scope; no fact about "
                "them is added, changed or judged here"
            ),
            "g09_commit_records_total": len(g09_commits["commits"]),
            "referenced_by_joined_paths": sum(
                1 for sha in seen_lt if sha in commits_by_sha),
            "not_referenced_by_g10": (
                len(g09_commits["commits"])
                - sum(1 for sha in seen_lt if sha in commits_by_sha)),
        },
    }

    return {
        "files": files,
        "commands": commands,
        "file_scripts": file_scripts,
        "npm_scripts": npm_scripts,
        "npm_bins": npm_bins,
        "unmatched": {
            "g10_source_paths_without_g09_file_record": unmatched_paths,
            "npm_bin_package_paths_without_g09_file_record": unmatched_bins,
            "npm_scripts_without_declared_repo_path": unmatched_scripts,
            "last_touch_commits_without_g09_commit_record": unmatched_commits,
            "joined_paths_with_unknown_pr": unknown_pr_paths,
        },
        "classifications": classifications,
        "cross_base": cross_base,
    }


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(g10_commands, g10_scripts, g09_files, g09_commits):
    g10c = g10_commands["meta"]
    g10s = g10_scripts["meta"]
    g09f = g09_files["meta"]
    g09cm = g09_commits["meta"]
    return [
        {
            "task_id": "ZSB-G10",
            "artifact_path": INPUT_COMMANDS,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": "zcode_docs/tools/ZSB-G10 (declared meta.generator absent; issue wcyws/xui#513 artifact family: %s)" % g10c["artifact_family"],
            "producer_task": g10c["task"],
            "producer_mailbox_base": g10c["mailbox_base"],
            "producer_read_only_source_base": g10c["read_only_source_base"],
        },
        {
            "task_id": "ZSB-G10",
            "artifact_path": INPUT_SCRIPTS,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer_generator": "zcode_docs/tools/ZSB-G10 (declared meta.generator absent; issue wcyws/xui#513 artifact family: %s)" % g10s["artifact_family"],
            "producer_task": g10s["task"],
            "producer_mailbox_base": g10s["mailbox_base"],
            "producer_read_only_source_base": g10s["read_only_source_base"],
        },
        {
            "task_id": "ZSB-G09",
            "artifact_path": INPUT_G09_FILES,
            "artifact_sha256": INPUT_PINS[2][1],
            "producer_generator": g09f["generator"],
            "producer_source_base_commit": g09f["source_base_commit"],
            "producer_mailbox_base_commit": g09f["mailbox_base_commit"],
            "producer_role": g09f["role"],
        },
        {
            "task_id": "ZSB-G09",
            "artifact_path": INPUT_G09_COMMITS,
            "artifact_sha256": INPUT_PINS[3][1],
            "producer_generator": g09cm["generator"],
            "producer_source_base_commit": g09cm["source_base_commit"],
            "producer_mailbox_base_commit": g09cm["mailbox_base_commit"],
            "producer_role": g09cm["role"],
        },
    ]


def base_meta(g10_commands, g10_scripts, g09_files, g09_commits, cross_base):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_commit_role": (
            "read-only source base for ZSB-H11 source-checks (issue #534 "
            "frozen contract); referenced paths are verified to exist with "
            "identical blob identities at this commit by source-check.sh"
        ),
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "earlier_f_source_base": EARLIER_BASE_COMMIT,
        "cross_base_fact": {
            "claim": (
                "%s is an ancestor of %s and their diff touches no "
                "production Go (*.go) or frozen Web (web/**) path"
                % (EARLIER_BASE_COMMIT, SOURCE_BASE_COMMIT)
            ),
            "verified_before_joins": True,
            "is_ancestor": True,
            "diff_changed_paths": cross_base,
            "production_go_or_web_paths_touched": [],
        },
        "runtime": "python3 stdlib only (pure join; nothing executed)",
        "determinism": (
            "output depends only on the frozen input bytes and the frozen "
            "commit-relationship facts: JSON with all object keys sorted, "
            "arrays sorted by exact stable identity strings, indent 2, "
            "trailing newline; no timestamps, host paths, environment data "
            "or runtime versions; two fresh isolated runs are byte-identical"
        ),
        "execution_policy": (
            "read/parse only: ZSB-H11 executes no command, script, bin, "
            "interpreter or executable file; it joins already accepted "
            "facts and adds no support, security, ownership or currentness "
            "judgment"
        ),
        "inputs": input_meta(g10_commands, g10_scripts, g09_files,
                             g09_commits),
        "identity_model": {
            "file_join": (
                "exact repo-relative path string equality between a "
                "ZSB-G10-declared source path and a ZSB-G09 file record; "
                "where both producers declare a git blob sha1 for the same "
                "exact path, a disagreement is a hard stop"
            ),
            "commit_join": (
                "exact 40-hex sha equality between the joined file's "
                "ZSB-G09 b07_last_touch.commit_sha and a ZSB-G09 commit "
                "record; an absent sha is recorded explicitly, never guessed"
            ),
            "pr_provenance": (
                "carried verbatim from the joined ZSB-G09 records; JSON "
                "null is the producers' explicit unknown; no PR is ever "
                "inferred from subjects, branches or any other field"
            ),
            "npm_records": (
                "npm script records declare no repo path and package bins "
                "reference node_modules package paths that are not tracked "
                "git paths; each exact-path lookup result is recorded per "
                "record and every failure is preserved under unmatched.json"
            ),
            "guessed_joins": "none",
            "similarity_matching": "none",
        },
    }


def emit(out_dir, built, g10_commands, g10_scripts, g09_files, g09_commits):
    os.makedirs(out_dir, exist_ok=True)
    files = built["files"]
    un = built["unmatched"]

    joined_paths = sorted(files)
    distinct_lt = {
        files[p]["g09_b07_last_touch"]["commit_sha"] for p in joined_paths
    }
    commit_joined = sum(1 for p in joined_paths
                        if files[p]["commit_join"] == "exact_sha_match")
    distinct_commits_joined = sum(
        1 for sha in distinct_lt
        if any(files[p]["g09_b07_last_touch"]["commit_sha"] == sha
               and files[p]["g09_commit_record"] is not None
               for p in joined_paths))
    pr_known = sum(1 for p in joined_paths if files[p]["pr"] is not None)

    doc = {
        "meta": base_meta(g10_commands, g10_scripts, g09_files, g09_commits,
                          built["cross_base"]),
        "counts": {
            "cli_commands": len(built["commands"]),
            "cli_alias_bindings": len(g10_commands["cli"]["alias_index"]),
            "cli_flagsets": len(g10_commands["cli"]["flagsets"]),
            "cli_flag_entries": sum(len(c["flags"]) for c in built["commands"]),
            "cli_source_paths": len(
                g10_commands["cli"]["source_files"]),
            "file_scripts": len(built["file_scripts"]),
            "npm_scripts": len(built["npm_scripts"]),
            "npm_bins": len(built["npm_bins"]),
            "distinct_g10_source_paths": len(joined_paths) + len(
                un["g10_source_paths_without_g09_file_record"]),
            "paths_joined_to_g09_file_records": len(joined_paths),
            "blob_sha1_agreements": len(joined_paths),
            "blob_sha1_disagreements": 0,
            "paths_with_joined_commit_record": commit_joined,
            "paths_with_absent_commit_record": len(joined_paths) - commit_joined,
            "distinct_last_touch_commits": len(distinct_lt),
            "distinct_last_touch_commits_joined": distinct_commits_joined,
            "distinct_last_touch_commits_absent": len(distinct_lt)
            - distinct_commits_joined,
            "paths_with_known_pr": pr_known,
            "paths_with_unknown_pr": len(un["joined_paths_with_unknown_pr"]),
            "r05_runtime_invocations": len(
                built["classifications"]["zsb_r05_runtime_invocations"]
                ["items"]),
        },
        "cli": {
            "binary": g10_commands["cli"]["binary"],
            "package": g10_commands["cli"]["package"],
            "commands": built["commands"],
            "alias_bindings": sorted(
                g10_commands["cli"]["alias_index"],
                key=lambda a: a["alias"]),
            "flagsets": sorted(
                g10_commands["cli"]["flagsets"],
                key=lambda f: (f["file"], f["line"])),
            "source_files": sorted(
                g10_commands["cli"]["source_files"],
                key=lambda s: s["path"]),
        },
        "file_scripts": {
            "executable_mode": g10_scripts["file_scripts"]["executable_mode"],
            "sources": g10_scripts["file_scripts"]["sources"],
            "files": built["file_scripts"],
        },
        "npm_scripts": {
            "sources": g10_scripts["npm_scripts"]["sources"],
            "scripts": built["npm_scripts"],
            "bins": built["npm_bins"],
        },
        "files": {p: files[p] for p in joined_paths},
        "classifications": built["classifications"],
    }

    unmatched = {
        "meta": base_meta(g10_commands, g10_scripts, g09_files, g09_commits,
                          built["cross_base"]),
        "counts": {
            "total_unmatched_records": sum(
                len(v) for v in un.values()),
            "g10_source_paths_without_g09_file_record": len(
                un["g10_source_paths_without_g09_file_record"]),
            "npm_bin_package_paths_without_g09_file_record": len(
                un["npm_bin_package_paths_without_g09_file_record"]),
            "npm_scripts_without_declared_repo_path": len(
                un["npm_scripts_without_declared_repo_path"]),
            "last_touch_commits_without_g09_commit_record": len(
                un["last_touch_commits_without_g09_commit_record"]),
            "joined_paths_with_unknown_pr": len(
                un["joined_paths_with_unknown_pr"]),
        },
        "sections": {
            "g10_source_paths_without_g09_file_record": {
                "count": len(un["g10_source_paths_without_g09_file_record"]),
                "items": sorted(
                    un["g10_source_paths_without_g09_file_record"],
                    key=lambda i: i["path"]),
            },
            "npm_bin_package_paths_without_g09_file_record": {
                "count": len(
                    un["npm_bin_package_paths_without_g09_file_record"]),
                "items": sorted(
                    un["npm_bin_package_paths_without_g09_file_record"],
                    key=lambda i: i["binary"]),
            },
            "npm_scripts_without_declared_repo_path": {
                "count": len(un["npm_scripts_without_declared_repo_path"]),
                "items": sorted(
                    un["npm_scripts_without_declared_repo_path"],
                    key=lambda i: i["name"]),
            },
            "last_touch_commits_without_g09_commit_record": {
                "count": len(
                    un["last_touch_commits_without_g09_commit_record"]),
                "items": sorted(
                    un["last_touch_commits_without_g09_commit_record"],
                    key=lambda i: i["commit_sha"]),
            },
            "joined_paths_with_unknown_pr": {
                "count": len(un["joined_paths_with_unknown_pr"]),
                "items": sorted(
                    un["joined_paths_with_unknown_pr"],
                    key=lambda i: i["path"]),
            },
        },
    }

    summary = {
        "meta": base_meta(g10_commands, g10_scripts, g09_files, g09_commits,
                          built["cross_base"]),
        "input_reconciliation": {
            "zsb_g10_commands": {
                "cli_commands": len(g10_commands["cli"]["commands"]),
                "cli_commands_with_all_paths_joined": sum(
                    1 for c in built["commands"]
                    if all(p in files for p in c["paths"])),
                "cli_alias_bindings": len(
                    g10_commands["cli"]["alias_index"]),
                "cli_flagsets": len(g10_commands["cli"]["flagsets"]),
                "cli_flag_entries": sum(
                    len(c["b17"]["flags"])
                    for c in g10_commands["cli"]["commands"]),
                "cli_source_files": len(
                    g10_commands["cli"]["source_files"]),
                "cli_path_index_entries": len(
                    g10_commands["cli"]["path_index"]),
                "r05_runtime_invocations": len(
                    built["classifications"]["zsb_r05_runtime_invocations"]
                    ["items"]),
                "dropped_records": 0,
            },
            "zsb_g10_scripts": {
                "file_scripts": len(
                    g10_scripts["file_scripts"]["files"]),
                "npm_scripts": len(g10_scripts["npm_scripts"]["scripts"]),
                "npm_script_programs": sum(
                    len(r["programs"])
                    for r in g10_scripts["npm_scripts"]["scripts"]),
                "npm_bins": len(g10_scripts["npm_scripts"]["bin_index"]),
                "npm_bins_used_by_scripts": sum(
                    1 for b in g10_scripts["npm_scripts"]["bin_index"]
                    if b["used_by_scripts"]),
                "npm_bins_not_used": sum(
                    1 for b in g10_scripts["npm_scripts"]["bin_index"]
                    if not b["used_by_scripts"]),
                "dropped_records": 0,
            },
            "zsb_g09": {
                "file_records": len(g09_files["files"]),
                "file_records_referenced_by_g10_exact_path": len(joined_paths),
                "file_records_not_referenced_by_g10": (
                    len(g09_files["files"]) - len(joined_paths)),
                "commit_records": len(g09_commits["commits"]),
                "commit_records_matched_by_exact_last_touch_sha":
                    distinct_commits_joined,
                "distinct_last_touch_shas": len(distinct_lt),
            },
            "cross_bundle": {
                "path_joins_exact_identity": len(joined_paths),
                "path_join_failures": len(
                    un["g10_source_paths_without_g09_file_record"]),
                "blob_sha1_cross_checks": len(joined_paths),
                "blob_sha1_disagreements": 0,
                "paths_with_joined_commit_record": commit_joined,
                "paths_with_absent_commit_record": (
                    len(joined_paths) - commit_joined),
                "distinct_last_touch_commits_joined": distinct_commits_joined,
                "distinct_last_touch_commits_absent": (
                    len(distinct_lt) - distinct_commits_joined),
                "pr_known": pr_known,
                "pr_unknown_explicit": len(
                    un["joined_paths_with_unknown_pr"]),
                "name_only_joins": 0,
            },
        },
        "output_counts": {
            "commands_provenance_records": {
                "cli_commands": len(built["commands"]),
                "file_scripts": len(built["file_scripts"]),
                "npm_scripts": len(built["npm_scripts"]),
                "npm_bins": len(built["npm_bins"]),
                "joined_path_dossiers": len(joined_paths),
            },
            "unmatched_sections": unmatched["counts"],
            "duplicate_identities": 0,
        },
        "gate_summary": (
            "all four frozen inputs sha256-verified on disk and as blobs at "
            "mailbox base %s; structural integrity and producer count "
            "reconciliation recomputed from the frozen bytes; cross-base "
            "fact re-verified before any join" % MAILBOX_BASE_COMMIT
        ),
    }

    for name, payload in (("commands_provenance.json", doc),
                          ("unmatched.json", unmatched),
                          ("summary.json", summary)):
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h11"
        with open(tmp_target, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=2, sort_keys=True)
            fh.write("\n")
        os.replace(tmp_target, target)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--repo", required=True, help="git work tree / clone of the repo")
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT,
                    help="mailbox commit holding the frozen inputs")
    ap.add_argument("--out-dir", required=True, help="output directory")
    args = ap.parse_args(argv)

    if git(args.repo, "rev-parse", "--is-inside-work-tree",
           ok_fail=True).stdout.strip() != "true":
        fail("%s is not a git work tree" % args.repo)
    proc = git(args.repo, "rev-parse", "--verify", "--quiet",
               "%s^{commit}" % args.mailbox, ok_fail=True)
    if proc.returncode != 0:
        fail("mailbox commit %s not found in %s" % (args.mailbox, args.repo))
    resolved = git(args.repo, "rev-parse", args.mailbox).stdout.strip()
    if args.mailbox == MAILBOX_BASE_COMMIT and resolved != MAILBOX_BASE_COMMIT:
        fail("mailbox commit resolved to %s, pinned %s"
             % (resolved, MAILBOX_BASE_COMMIT))

    # If the checkout sits exactly at the mailbox commit, the frozen inputs
    # on disk must be the frozen bytes too (refuses uncommitted tampering of
    # a plain checkout; a checkout at any other commit is judged solely by
    # the pinned mailbox blobs extracted below).
    head_now = git(args.repo, "rev-parse", "HEAD").stdout.strip()
    if head_now == resolved:
        for path, pin, _task, _kind in INPUT_PINS:
            wt = os.path.join(args.repo, path)
            if not os.path.isfile(wt):
                fail("working tree at mailbox commit is missing input %s" % path)
            got = sha256_file(wt)
            if got != pin:
                fail("working-tree input %s hashes to %s, pinned %s"
                     % (path, got, pin))

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    g10_commands = load_json(extracted[INPUT_COMMANDS], "ZSB-G10 commands")
    g10_scripts = load_json(extracted[INPUT_SCRIPTS], "ZSB-G10 scripts")
    g09_files = load_json(extracted[INPUT_G09_FILES], "ZSB-G09 files")
    g09_commits = load_json(extracted[INPUT_G09_COMMITS], "ZSB-G09 commits")

    check_g10_commands(g10_commands)
    check_g10_scripts(g10_scripts)
    check_g09(g09_files, g09_commits)

    cross_base = check_cross_base_fact(args.repo)

    built = build(g10_commands, g10_scripts, g09_files, g09_commits,
                  cross_base)
    emit(args.out_dir, built, g10_commands, g10_scripts, g09_files,
         g09_commits)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h11: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
