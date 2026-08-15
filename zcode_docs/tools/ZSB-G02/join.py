#!/usr/bin/env python3
"""ZSB-G02 — Go constant navigation bundle (join).

Pure deterministic join of four accepted frozen artifacts into one constant
navigation bundle. No Go compilation, no source re-analysis for facts, no
name-only matching, no correctness/completion conclusion: a join with full
provenance only.

Inputs (pinned blobs of the frozen mailbox base; extracted and hash-checked by
run.sh, re-verified here):
  * ZSB-F05/constants.json          constant declarations + resolved uses
  * ZSB-F05/unresolved_dynamic.json unresolved/dynamic constant reference sites
  * ZSB-F13/callables.json          callable + non-callable navigation identities
  * ZSB-F14/types.json              canonical type navigation identities

Every join uses an exact stable identifier:
  * constant declaration -> ZSB-F13 non_callable_declarations const record by
    the exact tuple (package_path, name, file, line, column);
  * enclosing/use-site function -> ZSB-F13 callables by the canonical identity
    (package_path, receiver, name, kind) AND exact declaration position
    agreement (file, line, column);
  * typed constant type text -> ZSB-F14 canonical type key
    (package_path + "." + name) after an exact qualifier resolution against
    the frozen source base (the declaring package's own declared package name,
    or a package imported by the declaring file matched by declared package
    name; a unique ZSB-F14 hit is required);
  * F05 use sites of a joined constant must equal the ZSB-F13
    production_references site set of that declaration (bidirectional gate);
  * unresolved referenced constants (external / universe) have no XUI
    identity by scope and stay explicitly unmatched.

Anything without an exact identity match is recorded in unmatched.json with a
machine-readable reason; it is never joined by name. On any gate failure the
tool exits nonzero and writes no artifact byte.
"""

import hashlib
import json
import os
import re
import subprocess
import sys

TASK_ID = "ZSB-G02"
MAILBOX_BASE = "ca797b86661a501ec52a2206d69280186d3ec42c"
BATCH_SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

INPUT_PINS = [
    ("zcode_docs/artifacts/ZSB-F05/constants.json",
     "3365bea69a51b38561cbb1717c1f2fbff5bce043fa4f511746d4b9b3c1fb6071", "ZSB-F05"),
    ("zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json",
     "6105022d96e03c086c39bc4e64e03f1b67d2a0405fb8dc7de4f9f4509f4db66f", "ZSB-F05"),
    ("zcode_docs/artifacts/ZSB-F13/callables.json",
     "0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4", "ZSB-F13"),
    ("zcode_docs/artifacts/ZSB-F14/types.json",
     "7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2", "ZSB-F14"),
]

GENERATED_RE = re.compile(r"^// Code generated .* DO NOT EDIT\.$")
PACKAGE_RE = re.compile(r"^\s*package\s+([A-Za-z_][A-Za-z0-9_]*)", re.M)
IMPORT_SINGLE_RE = re.compile(r"^\s*import\s+\"([^\"]+)\"", re.M)
IMPORT_GROUP_RE = re.compile(r"\bimport\s*\(")
IMPORT_SPEC_RE = re.compile(r"^\s*(?:[A-Za-z_][A-Za-z0-9_.]*\s+)?\"([^\"]+)\"")

DETERMINISM_NOTE = (
    "output depends only on the frozen input bytes and the frozen git object "
    "store: JSON with sorted object keys, explicit stable sort rules for every "
    "array, indent 2, trailing newline; no timestamps, no host paths, no "
    "environment data; two runs are byte-identical"
)


def fail(msg):
    print(f"zsb-g02: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


# --------------------------------------------------------------------------
# Git helpers (read-only against the frozen repo object store).
# --------------------------------------------------------------------------

def git(repo, *args) -> str:
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True, text=True)
    if p.returncode != 0:
        fail(f"git {' '.join(args)} failed: {p.stderr.strip()}")
    return p.stdout


def commit_exists(repo, commit) -> bool:
    p = subprocess.run(["git", "-C", repo, "rev-parse", "--verify", "--quiet",
                        f"{commit}^{{commit}}"], capture_output=True, text=True)
    return p.returncode == 0


def blob_at(repo, commit, path) -> bytes:
    p = subprocess.run(["git", "-C", repo, "show", f"{commit}:{path}"],
                       capture_output=True)
    if p.returncode != 0:
        fail(f"blob missing at {commit}: {path}")
    return p.stdout


def go_files_at(repo, commit):
    out = git(repo, "ls-tree", "-r", "--name-only", commit)
    return sorted(ln.strip() for ln in out.split("\n")
                  if ln.strip().endswith(".go"))


def is_generated(content: bytes) -> bool:
    for raw in content.split(b"\n"):
        line = raw.decode("utf-8", "replace").strip()
        if line == "":
            continue
        if line.startswith("package "):
            return False
        if GENERATED_RE.match(line):
            return True
    return False


def scoped_prod_files(repo, commit):
    files = [p for p in go_files_at(repo, commit)
             if not p.endswith("_test.go")
             and not p.startswith("vendor/")
             and not p.startswith("zcode_docs/")
             and not is_generated(blob_at(repo, commit, p))]
    return sorted(files)


def scoped_hash(repo, commit, files):
    """sha256 over 'relpath\\n<content-sha256>\\n' records (files pre-sorted)."""
    buf = "".join(p + "\n" + sha256_hex(blob_at(repo, commit, p)) + "\n"
                  for p in files)
    return sha256_hex(buf.encode("utf-8")), len(files)


# --------------------------------------------------------------------------
# Canonical identity helpers (ZSB-F13 key formats).
# --------------------------------------------------------------------------

def callable_key(package_path, receiver, name, kind):
    if receiver:
        return f"{package_path}:{receiver}:{name}:{kind}"
    return f"{package_path}::{name}:{kind}"


def const_decl_key(package_path, name):
    return f"{package_path}::{name}:const"


def func_tuple(f):
    return (f["package_path"], f["receiver"], f["name"], f["kind"])


def func_pos(f):
    return (f["file"], f["line"], f["column"])


# --------------------------------------------------------------------------
# Frozen-source package/import model (qualifier-resolution evidence only; no
# navigation fact is taken from source — every fact comes from the artifacts).
# --------------------------------------------------------------------------

def parse_imports(src: str):
    paths = set()
    for m in IMPORT_SINGLE_RE.finditer(src):
        paths.add(m.group(1))
    for m in IMPORT_GROUP_RE.finditer(src):
        start = m.end()
        depth = 1
        i = start
        end = len(src)
        while i < len(src) and depth > 0:
            if src[i] == "(":
                depth += 1
            elif src[i] == ")":
                depth -= 1
                if depth == 0:
                    end = i
            i += 1
        for line in src[start:end].split("\n"):
            line = line.strip()
            if not line or line.startswith("//"):
                continue
            spec = IMPORT_SPEC_RE.match(line)
            if spec:
                paths.add(spec.group(1))
    return sorted(paths)


def package_path_of(module_path, relpath):
    if "/" not in relpath:
        return module_path
    return module_path + "/" + "/".join(relpath.split("/")[:-1])


def line_of(blob: bytes, line_no):
    lines = blob.decode("utf-8", "replace").split("\n")
    if not 1 <= line_no <= len(lines):
        return None
    return lines[line_no - 1]


# --------------------------------------------------------------------------
# Main join.
# --------------------------------------------------------------------------

def main():
    if len(sys.argv) != 5:
        print("usage: join.py <repo-checkout> <mailbox-commit> <input-dir> "
              "<out-dir>", file=sys.stderr)
        sys.exit(2)
    repo, mailbox, input_dir, out_dir = (sys.argv[1], sys.argv[2],
                                         sys.argv[3], sys.argv[4])

    if mailbox != MAILBOX_BASE:
        fail(f"mailbox commit {mailbox} != frozen pin {MAILBOX_BASE}")

    # ---- Gate 1: inputs parse and re-verify against the frozen pins -------
    inputs = {}
    input_meta = []
    for rel, pin, task in INPUT_PINS:
        disk = os.path.join(input_dir, rel)
        try:
            raw = open(disk, "rb").read()
        except OSError as e:
            fail(f"cannot read extracted input {rel}: {e}")
        got = sha256_hex(raw)
        if got != pin:
            fail(f"input {rel} hash {got} != pinned {pin}")
        try:
            doc = json.loads(raw)
        except json.JSONDecodeError as e:
            fail(f"malformed JSON input {rel}: {e}")
        inputs[rel] = doc
        base = (doc.get("provenance", {}).get("source_base_commit")
                or doc.get("meta", {}).get("source_base_commit")
                or doc.get("meta", {}).get("declared_batch_source_base"))
        if not base:
            fail(f"input {rel} declares no source_base_commit")
        input_meta.append({
            "artifact_path": rel,
            "artifact_sha256": pin,
            "producer_task_id": task,
            "producer_source_base_commit": base,
        })

    f05c = inputs["zcode_docs/artifacts/ZSB-F05/constants.json"]
    f05u = inputs["zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json"]
    f13 = inputs["zcode_docs/artifacts/ZSB-F13/callables.json"]
    f14 = inputs["zcode_docs/artifacts/ZSB-F14/types.json"]

    f05_base = f05c["provenance"]["source_base_commit"]
    if f05u["provenance"]["source_base_commit"] != f05_base:
        fail("ZSB-F05 side artifact source_base_commit disagrees with constants.json")

    # ---- Gate 2: cross-producer scope compatibility -----------------------
    p5 = f05c["provenance"]
    m13 = f13["meta"]
    m14 = f14["meta"]
    module_path = p5["module_path"]
    prod_hash = p5["prod_go_files_sha256"]
    prod_count = p5["prod_go_file_count"]

    if m14.get("module_path") not in (None, module_path):
        fail("ZSB-F14 module_path disagrees with ZSB-F05")
    if m14.get("go_directive") not in (None, p5["go_directive"]):
        fail("ZSB-F14 go_directive disagrees with ZSB-F05")

    f14_scope = m14.get("input_compatibility", {}).get("equal_scope_checks", [])
    f14_prod_hash = next((c["value"] for c in f14_scope
                          if c["field"] == "prod_go_files_sha256"), None)
    f14_prod_count = next((c["value"] for c in f14_scope
                           if c["field"] == "prod_go_file_count"), None)
    if f14_prod_hash != prod_hash or f14_prod_count != prod_count:
        fail("ZSB-F14 declared production-Go scope disagrees with ZSB-F05 "
             f"({f14_prod_hash}/{f14_prod_count} vs {prod_hash}/{prod_count})")

    f13_compat = m13.get("source_base_compatibility", {})
    f13_hashes = {e.get("recomputed_prod_go_files_sha256")
                  for e in f13_compat.get("recomputed_scoped_hash_evidence", [])}
    if f13_hashes and f13_hashes != {prod_hash}:
        fail("ZSB-F13 recomputed scoped-hash evidence disagrees with the "
             f"ZSB-F05 declared hash {prod_hash}: {sorted(f13_hashes)}")

    # Declared producer bases (from every input's own provenance, including
    # the upstream producers named by ZSB-F13/ZSB-F14) + the batch base.
    declared_bases = {}
    for m in input_meta:
        declared_bases.setdefault(m["producer_source_base_commit"], set()).add(
            m["producer_task_id"])
    for entry in m13.get("inputs", []):
        declared_bases.setdefault(entry["source_base_commit"], set()).add(
            entry["producer_task_id"])
    for entry in m14.get("inputs", []):
        declared_bases.setdefault(entry["producer_source_base_commit"], set()).add(
            entry["task_id"])
    bases = sorted(set(declared_bases) | {BATCH_SOURCE_BASE})

    base_evidence = []
    for b in bases:
        if not commit_exists(repo, b):
            fail(f"declared source base {b} is not present in the repo object store")
        files = scoped_prod_files(repo, b)
        h, n = scoped_hash(repo, b, files)
        if h != prod_hash or n != prod_count:
            fail(f"scoped production Go inputs at {b} do not reproduce the "
                 f"declared hash {prod_hash}/{prod_count} (got {h}/{n})")
        base_evidence.append({
            "commit": b,
            "producer_tasks_declaring_it": sorted(
                declared_bases.get(b, set())) or ["(batch declared source base)"],
            "recomputed_prod_go_file_count": n,
            "recomputed_prod_go_files_sha256": h,
            "matches_shared_declared_hash": True,
        })

    # ---- Frozen-source package/import model at the batch source base ------
    prod_files = scoped_prod_files(repo, BATCH_SOURCE_BASE)
    file_imports = {}
    pkg_declared_name = {}
    for p in prod_files:
        src = blob_at(repo, BATCH_SOURCE_BASE, p).decode("utf-8", "replace")
        m = PACKAGE_RE.search(src)
        if not m:
            fail(f"no package clause in frozen source {p}")
        file_imports[p] = parse_imports(src)
        pp = package_path_of(module_path, p)
        if pp in pkg_declared_name and pkg_declared_name[pp] != m.group(1):
            fail(f"package {pp} declares inconsistent package names in frozen source")
        pkg_declared_name[pp] = m.group(1)
    if len(pkg_declared_name) != p5["package_count"]:
        fail(f"frozen source base declares {len(pkg_declared_name)} packages, "
             f"ZSB-F05 declared {p5['package_count']}")

    # ---- Gate 3: ZSB-F05 internal reconciliation --------------------------
    constants = f05c["constants"]
    if f05c["constant_count"] != len(constants):
        fail(f"constant_count {f05c['constant_count']} != {len(constants)} records")
    for c in constants:
        if c["use_count"] != len(c["uses"]):
            fail(f"use_count {c['use_count']} != {len(c['uses'])} uses for "
                 f"{c['package_path']}.{c['name']}")
        if c["scope"] not in ("package_level", "local"):
            fail(f"unknown scope {c['scope']!r} on {c['package_path']}.{c['name']}")
        if c["scope"] == "local" and not c.get("enclosing_function"):
            fail(f"local constant {c['package_path']}.{c['name']} has no "
                 f"enclosing_function")
        if c["scope"] == "package_level" and c.get("enclosing_function"):
            fail(f"package_level constant {c['package_path']}.{c['name']} carries "
                 f"an enclosing_function")

    items = f05u["items"]
    n_ext = sum(1 for i in items if i["category"] == "external")
    n_uni = sum(1 for i in items if i["category"] == "universe")
    if (f05u["external_count"], f05u["universe_count"]) != (n_ext, n_uni) \
            or len(items) != n_ext + n_uni:
        fail("ZSB-F05 unresolved_dynamic counts disagree with its items")
    for i in items:
        if i["category"] == "external" and not i.get("const_pkg"):
            fail("external unresolved item without const_pkg")
        if i["category"] == "universe" and i.get("const_pkg"):
            fail("universe unresolved item carries const_pkg")

    # ---- Build the identity universes ------------------------------------
    f13_callables = f13["callables"]
    f13_ncd = f13["non_callable_declarations"]
    f13_init_pkgs = {v["package_path"] for v in f13.get("init_callers", {}).values()}

    f13_const_by_tuple = {}
    f13_const_keys = set()
    for k, rec in f13_ncd.items():
        if rec["canonical"]["kind"] != "const":
            continue
        if rec.get("duplicate_canonical_key"):
            fail(f"duplicate canonical const key in ZSB-F13: {k}")
        can = rec["canonical"]
        d = rec["declaration"]
        tup = (can["package_path"], can["name"], d["file"], d["line"], d["column"])
        if tup in f13_const_by_tuple:
            fail(f"colliding ZSB-F13 const declaration tuples: {tup}")
        f13_const_by_tuple[tup] = rec
        f13_const_keys.add((can["package_path"], can["name"]))

    f14_types = f14["types"]

    def callable_join(fn):
        key = callable_key(*func_tuple(fn))
        rec = f13_callables.get(key)
        if rec is None:
            return None, "no_f13_callable_with_canonical_identity"
        d = rec["declaration"]
        if func_pos(fn) != (d["file"], d["line"], d["column"]):
            return None, "canonical_identity_position_disagreement"
        return key, None

    prov = {
        "f05c": next(m for m in input_meta
                     if m["artifact_path"].endswith("ZSB-F05/constants.json")),
        "f05u": next(m for m in input_meta
                     if m["artifact_path"].endswith("ZSB-F05/unresolved_dynamic.json")),
        "f13": next(m for m in input_meta
                    if m["artifact_path"].endswith("ZSB-F13/callables.json")),
        "f14": next(m for m in input_meta
                    if m["artifact_path"].endswith("ZSB-F14/types.json")),
    }

    def resolve_type(c):
        """Exact ZSB-F14 type-identity resolution for a typed constant."""
        text = c["type"]
        if "." not in text:
            return None, "predeclared_basic_type", None, []
        qual, tname = text.rsplit(".", 1)
        own_name = pkg_declared_name.get(c["package_path"])
        candidates = set()
        rules = []
        if qual == own_name:
            candidates.add(c["package_path"])
            rules.append("declaring_package_own_declared_name")
        xui_imported = [ip for ip in file_imports.get(c["file"], [])
                        if ip.startswith(module_path + "/")
                        and pkg_declared_name.get(ip) == qual]
        if xui_imported:
            candidates.update(xui_imported)
            rules.append("file_import_declared_package_name")
        if not candidates:
            external = [ip for ip in file_imports.get(c["file"], [])
                        if not ip.startswith(module_path + "/")
                        and ip.split("/")[-1] == qual]
            reason = ("external_package_type" if external
                      else "unresolvable_qualifier")
            return None, reason, qual, sorted(external)
        hits = sorted(p for p in candidates if f"{p}.{tname}" in f14_types)
        if len(hits) == 1:
            return (f"{hits[0]}.{tname}", None, qual,
                    {"rule": "+".join(sorted(rules)),
                     "candidate_packages": sorted(candidates)})
        if not hits:
            return None, "no_f14_type_with_resolved_identity", qual, {
                "rule": "+".join(sorted(rules)),
                "candidate_packages": sorted(candidates)}
        return None, "ambiguous_resolved_identity", qual, {
            "rule": "+".join(sorted(rules)), "candidate_packages": hits}

    # ---- Join: constants --------------------------------------------------
    un_decl = []        # constants without an F13 const-declaration identity
    un_enclosing = []   # local constants whose enclosing function has no F13 identity
    un_type = []        # typed constants without an F14 type identity
    un_use_site = []    # use sites without an F13 callable identity
    un_unres_site = []  # unresolved sites without an F13 callable identity
    un_unres_ref = []   # referenced constants with no XUI identity (all items)
    n_joined_decl = 0
    n_joined_type = 0
    n_local_enclosing = 0
    n_uses = 0
    n_uses_with_fn = 0
    n_uses_joined = 0
    use_site_set_match = 0

    ordered = sorted(constants, key=lambda c: (c["package_path"], c["file"],
                                               c["line"], c["column"], c["name"]))
    out_records = []

    for c in ordered:
        ckey = f"{c['package_path']}::{c['name']}@{c['file']}:{c['line']}:{c['column']}"
        tup = (c["package_path"], c["name"], c["file"], c["line"], c["column"])
        rec13 = f13_const_by_tuple.get(tup)

        # Bidirectional use-site reconciliation against the joined declaration.
        if rec13 is not None:
            f13_sites = sorted((s["file"], s["line"], s["column"])
                               for s in rec13["production_references"]["sites"])
            f05_sites = sorted((u["file"], u["line"], u["column"])
                               for u in c["uses"])
            if f05_sites != f13_sites:
                fail(f"use-site reconciliation failed for {tup}: ZSB-F05 "
                     f"{f05_sites} != ZSB-F13 {f13_sites}")
            use_site_set_match += 1
            n_joined_decl += 1
        else:
            un_decl.append({
                "constant_key": ckey,
                "package_path": c["package_path"],
                "name": c["name"],
                "file": c["file"],
                "line": c["line"],
                "column": c["column"],
                "scope": c["scope"],
                "reason": "function_local_constant_outside_f13_package_level_universe",
                "detail": ("ZSB-F13 non_callable_declarations enumerates "
                           "package-level const declarations only; this "
                           "ZSB-F05 constant is function-local"),
            })

        # Enclosing callable (function-local constants).
        enc = None
        enc_unmatched = None
        if c.get("enclosing_function"):
            key, why = callable_join(c["enclosing_function"])
            if key is None:
                enc_unmatched = why
                un_enclosing.append({
                    "constant_key": ckey,
                    "package_path": c["package_path"],
                    "name": c["name"],
                    "file": c["file"],
                    "line": c["line"],
                    "column": c["column"],
                    "scope": c["scope"],
                    "enclosing_function": f"{c['enclosing_function']['package_path']}"
                                           f":{c['enclosing_function']['receiver']}:"
                                           f"{c['enclosing_function']['name']}:"
                                           f"{c['enclosing_function']['kind']}",
                    "reason": why,
                })
            else:
                enc = key
                n_local_enclosing += 1

        # Type identity.
        full = reason = qual = evidence = None
        f14_decl = None
        if c["typed"]:
            full, reason, qual, evidence = resolve_type(c)
            if full is None:
                un_type.append({
                    "constant_key": ckey,
                    "package_path": c["package_path"],
                    "name": c["name"],
                    "file": c["file"],
                    "line": c["line"],
                    "column": c["column"],
                    "type_text": c["type"],
                    "qualifier": qual,
                    "reason": reason,
                    "resolution_evidence": evidence,
                })
            else:
                t = f14_types[full]
                f14_decl = {"file": t["file"], "line": t["line"],
                            "column": t["column"], "kind": t["kind"]}
                n_joined_type += 1
        elif not c["basic_kind"].startswith("untyped "):
            fail(f"untyped constant {c['package_path']}.{c['name']} has "
                 f"non-untyped basic_kind {c['basic_kind']!r}")

        # Uses.
        uses_out = []
        for u in sorted(c["uses"], key=lambda u: (u["file"], u["line"],
                                                  u["column"])):
            n_uses += 1
            site = {"file": u["file"], "line": u["line"],
                    "column": u["column"], "context": u["context"]}
            entry = {"site": site, "f13_callable": None, "unmatched_reason": None}
            if u.get("function"):
                n_uses_with_fn += 1
                key, why = callable_join(u["function"])
                if key is None:
                    entry["unmatched_reason"] = why
                    un_use_site.append({
                        "constant_key": ckey, "site": site, "reason": why})
                else:
                    entry["f13_callable"] = {
                        "canonical_key": key,
                        "identity_rule": "package_path+receiver+name+kind with "
                                         "exact declaration position agreement",
                        "declaration": {
                            "file": u["function"]["file"],
                            "line": u["function"]["line"],
                            "column": u["function"]["column"],
                        },
                    }
                    n_uses_joined += 1
            else:
                entry["unmatched_reason"] = "site_outside_top_level_function"
                un_use_site.append({
                    "constant_key": ckey,
                    "site": site,
                    "reason": "site_outside_top_level_function",
                    "f13_package_init_caller_present":
                        c["package_path"] in f13_init_pkgs,
                })
            uses_out.append(entry)

        out_records.append({
            "constant_key": ckey,
            "declaration": {
                "kind": "const",
                "package_path": c["package_path"],
                "name": c["name"],
                "file": c["file"],
                "line": c["line"],
                "column": c["column"],
                "scope": c["scope"],
            },
            "facts": {
                "typed": c["typed"],
                "type": c["type"],
                "basic_kind": c["basic_kind"],
                "value_kind": c["value_kind"],
                "value_exact": c["value_exact"],
                "expr_kind": c["expr_kind"],
                "expr_text": c["expr_text"],
                "uses_iota": c["uses_iota"],
                "iota_value": c["iota_value"],
                "block": c["block"],
                "enclosing_function": c.get("enclosing_function"),
                "use_count": c["use_count"],
            },
            "provenance": {
                "artifact_path": prov["f05c"]["artifact_path"],
                "artifact_sha256": prov["f05c"]["artifact_sha256"],
                "producer_task_id": prov["f05c"]["producer_task_id"],
                "producer_source_base_commit":
                    prov["f05c"]["producer_source_base_commit"],
            },
            "navigation": {
                "f13_declaration_identity": {
                    "target": "ZSB-F13 callables.json#non_callable_declarations",
                    "joined": rec13 is not None,
                    "canonical_key": (const_decl_key(c["package_path"], c["name"])
                                      if rec13 is not None else None),
                    "identity_rule": "package_path+name+file+line+column",
                    "f13_declaration": (None if rec13 is None else {
                        "file": rec13["declaration"]["file"],
                        "line": rec13["declaration"]["line"],
                        "column": rec13["declaration"]["column"],
                    }),
                    "unmatched_reason": (None if rec13 is not None else
                                         "function_local_constant_outside_"
                                         "f13_package_level_universe"),
                },
                "f14_type_identity": {
                    "target": "ZSB-F14 types.json#types",
                    "applicable": c["typed"],
                    "joined": full is not None,
                    "canonical_key": full,
                    "type_text": c["type"],
                    "identity_rule": ("resolved package_path+name; the qualifier "
                                      "resolves against the frozen source base "
                                      "to the declaring package's own declared "
                                      "name or an imported package's declared "
                                      "name, and a unique ZSB-F14 hit is "
                                      "required"),
                    "qualifier": qual,
                    "resolution_evidence": evidence,
                    "f14_declaration": f14_decl,
                    "unmatched_reason": reason,
                    "not_applicable_reason": (
                        None if c["typed"] else
                        f"untyped constant (basic_kind {c['basic_kind']!r} has "
                        f"no named type identity)"),
                },
                "f13_enclosing_callable": (None if not c.get("enclosing_function") else {
                    "target": "ZSB-F13 callables.json#callables",
                    "joined": enc is not None,
                    "canonical_key": enc,
                    "identity_rule": "package_path+receiver+name+kind with exact "
                                     "declaration position agreement",
                    "declaration": {
                        "file": c["enclosing_function"]["file"],
                        "line": c["enclosing_function"]["line"],
                        "column": c["enclosing_function"]["column"],
                    },
                    "unmatched_reason": enc_unmatched,
                }),
                "uses": uses_out,
            },
        })

    # Gate: the joined package-level constants must be exactly the ZSB-F13
    # const universe (bidirectional reconciliation of the declaration universe).
    f05_pkg_level_keys = {(c["package_path"], c["name"]) for c in constants
                          if c["scope"] == "package_level"}
    if f05_pkg_level_keys != f13_const_keys:
        missing = sorted(f13_const_keys - f05_pkg_level_keys)
        extra = sorted(f05_pkg_level_keys - f13_const_keys)
        fail(f"declaration universe mismatch: f13-only={missing[:5]} "
             f"f05-only={extra[:5]}")
    if n_joined_decl != len(f13_const_keys):
        fail("joined declaration identities do not cover the whole F13 const universe")

    # ---- Join: unresolved-dynamic entries (preserved verbatim) ------------
    unresolved_out = []
    n_unres_site_joined = 0
    for idx, it in enumerate(items):
        site = it["site"]
        site_out = {"file": site["file"], "line": site["line"],
                    "column": site["column"], "context": site["context"]}
        ref_reason = ("external_package_constant_outside_xui_scope"
                      if it["category"] == "external"
                      else "predeclared_universe_constant_outside_xui_scope")
        entry = {
            "index": idx,
            "site": site_out,
            "category": it["category"],
            "name_text": it["name_text"],
            "const_pkg": it.get("const_pkg"),
            "const_name": it["const_name"],
            "navigation": {
                "f13_callable": None,
                "site_unmatched_reason": None,
                "referenced_constant_identity": {
                    "target": "ZSB-F13/ZSB-F14 identity universes",
                    "joined": False,
                    "unmatched_reason": ref_reason,
                },
            },
            "provenance": {
                "artifact_path": prov["f05u"]["artifact_path"],
                "artifact_sha256": prov["f05u"]["artifact_sha256"],
                "producer_task_id": prov["f05u"]["producer_task_id"],
                "producer_source_base_commit":
                    prov["f05u"]["producer_source_base_commit"],
            },
        }
        site_pkg = package_path_of(module_path, site["file"])
        if site.get("function"):
            key, why = callable_join(site["function"])
            if key is None:
                entry["navigation"]["site_unmatched_reason"] = why
                un_unres_site.append({
                    "item_index": idx, "site": site_out,
                    "category": it["category"], "name_text": it["name_text"],
                    "reason": why,
                })
            else:
                entry["navigation"]["f13_callable"] = {
                    "canonical_key": key,
                    "identity_rule": "package_path+receiver+name+kind with exact "
                                     "declaration position agreement",
                    "declaration": {
                        "file": site["function"]["file"],
                        "line": site["function"]["line"],
                        "column": site["function"]["column"],
                    },
                }
                n_unres_site_joined += 1
        else:
            entry["navigation"]["site_unmatched_reason"] = \
                "site_outside_top_level_function"
            un_unres_site.append({
                "item_index": idx, "site": site_out,
                "category": it["category"], "name_text": it["name_text"],
                "reason": "site_outside_top_level_function",
                "f13_package_init_caller_present": site_pkg in f13_init_pkgs,
            })
        un_unres_ref.append({
            "item_index": idx,
            "category": it["category"],
            "const_pkg": it.get("const_pkg"),
            "const_name": it["const_name"],
            "name_text": it["name_text"],
            "site": site_out,
            "reason": ref_reason,
        })
        unresolved_out.append(entry)

    # ---- Source checks at the frozen batch source base --------------------
    def pick(pred, what):
        for c in ordered:
            if pred(c):
                return c
        fail(f"source-check sample not found: {what}")

    pkg_ex = pick(lambda c: c["scope"] == "package_level" and not c["typed"]
                  and c["value_kind"] == "String", "package-level untyped string")
    typed_ex = pick(lambda c: c["typed"] and "." in c["type"], "typed constant")
    untyped_ex = pick(lambda c: c["scope"] == "package_level" and not c["typed"]
                      and c["value_kind"] == "Int", "untyped int constant")
    local_ex = pick(lambda c: c["scope"] == "local", "local constant")
    use_ex = pick(lambda c: c["uses"] and c["uses"][0].get("function")
                  and c["scope"] == "package_level", "constant with a use site")
    ext_item = next((it for it in items if it["category"] == "external"
                     and it["site"].get("function")), None)
    uni_item = next((it for it in items if it["category"] == "universe"
                     and it["site"].get("function")), None)
    if ext_item is None or uni_item is None:
        fail("unresolved source-check samples not found")

    checks = []

    def add_check(name, file, line, column, expect_fragment, record):
        blob = blob_at(repo, BATCH_SOURCE_BASE, file)
        text = line_of(blob, line)
        passed = text is not None and expect_fragment in text
        checks.append({
            "check": name,
            "file": file,
            "line": line,
            "column": column,
            "expected_fragment": expect_fragment,
            "observed_line": text,
            "record": record,
            "passed": passed,
        })
        if not passed:
            fail(f"source check failed: {name} at {file}:{line} "
                 f"(expected {expect_fragment!r}, got {text!r})")

    add_check("package_level_untyped_string_declaration",
              pkg_ex["file"], pkg_ex["line"], pkg_ex["column"], pkg_ex["name"], {
                  "constant": f"{pkg_ex['package_path']}.{pkg_ex['name']}",
                  "value_exact": pkg_ex["value_exact"],
                  "scope": pkg_ex["scope"], "typed": pkg_ex["typed"]})
    add_check("typed_constant_declaration",
              typed_ex["file"], typed_ex["line"], typed_ex["column"],
              typed_ex["name"], {
                  "constant": f"{typed_ex['package_path']}.{typed_ex['name']}",
                  "type": typed_ex["type"], "typed": True})
    add_check("untyped_int_constant_declaration",
              untyped_ex["file"], untyped_ex["line"], untyped_ex["column"],
              untyped_ex["name"], {
                  "constant": f"{untyped_ex['package_path']}.{untyped_ex['name']}",
                  "basic_kind": untyped_ex["basic_kind"],
                  "value_exact": untyped_ex["value_exact"]})
    add_check("function_local_constant_declaration",
              local_ex["file"], local_ex["line"], local_ex["column"],
              local_ex["name"], {
                  "constant": f"{local_ex['package_path']}.{local_ex['name']}",
                  "scope": "local",
                  "enclosing_function":
                      f"{local_ex['enclosing_function']['package_path']}"
                      f".{local_ex['enclosing_function']['name']}"})
    u0 = use_ex["uses"][0]
    add_check("resolved_use_site",
              u0["file"], u0["line"], u0["column"], use_ex["name"], {
                  "constant": f"{use_ex['package_path']}.{use_ex['name']}",
                  "enclosing_callable": callable_key(*func_tuple(u0["function"]))})
    fn = u0["function"]
    fn_frag = f"func {fn['name']}" if not fn["receiver"] else f") {fn['name']}("
    add_check("joined_f13_callable_declaration_position",
              fn["file"], fn["line"], fn["column"], fn_frag, {
                  "callable": callable_key(*func_tuple(fn))})
    add_check("unresolved_external_constant_site",
              ext_item["site"]["file"], ext_item["site"]["line"],
              ext_item["site"]["column"], ext_item["name_text"], {
                  "category": "external",
                  "const_pkg": ext_item["const_pkg"],
                  "const_name": ext_item["const_name"]})
    add_check("unresolved_universe_constant_site",
              uni_item["site"]["file"], uni_item["site"]["line"],
              uni_item["site"]["column"], uni_item["name_text"], {
                  "category": "universe",
                  "const_name": uni_item["const_name"]})
    t_full, t_reason, _q, _e = resolve_type(typed_ex)
    if t_full is None:
        fail("typed source-check sample did not resolve to a ZSB-F14 type")
    t = f14_types[t_full]
    add_check("joined_f14_type_declaration_position",
              t["file"], t["line"], t["column"], f"type {t['name']}", {
                  "canonical_key": t_full, "kind": t["kind"]})

    # ---- Assemble outputs -------------------------------------------------
    meta = {
        "task_id": TASK_ID,
        "batch_issue": 505,
        "batch_source_base_commit": BATCH_SOURCE_BASE,
        "mailbox_base_commit": MAILBOX_BASE,
        "generator": "zcode_docs/tools/ZSB-G02",
        "runtime": "python3 stdlib only; git used read-only for frozen blobs",
        "inputs": input_meta,
        "source_base_compatibility": {
            "status": "compatible",
            "shared_scope": {
                "module_path": module_path,
                "go_directive": p5["go_directive"],
                "prod_go_file_count": prod_count,
                "prod_go_files_sha256": prod_hash,
                "package_count": p5["package_count"],
            },
            "compatibility_rule": (
                "the four inputs declare distinct producer source base commits; "
                "the join is permitted only because every producer (and the "
                "ZSB-F13/ZSB-F14 upstream producers) declares the identical "
                "scoped production-Go inputs, and this tool independently "
                "recomputes that scoped hash (sha256 over 'relpath\\n<file-"
                "sha256>\\n' records of the 83 non-test/non-vendor/non-sidecar/"
                "non-generated .go files) from the frozen git object store at "
                "every declared base and at the batch source base; any mismatch "
                "is a hard stop with no output"),
            "recomputed_scoped_hash_evidence": base_evidence,
        },
        "join_model": {
            "declaration_identity": (
                "ZSB-F05 constant declaration -> ZSB-F13 "
                "non_callable_declarations const record by the exact tuple "
                "package_path+name+file+line+column"),
            "callable_identity": (
                "ZSB-F05 enclosing/use-site function -> ZSB-F13 callables by "
                "canonical identity package_path+receiver+name+kind AND exact "
                "declaration position agreement file+line+column"),
            "type_identity": (
                "typed ZSB-F05 constant type text -> ZSB-F14 canonical type key "
                "package_path+name; the qualifier resolves exactly against the "
                "frozen batch source base (the declaring package's own declared "
                "package name, or a package imported by the declaring file "
                "matched by declared package name) and a unique ZSB-F14 hit is "
                "required; anything else stays explicitly unmatched"),
            "use_site_reconciliation": (
                "for every constant with a joined declaration identity, the "
                "ZSB-F05 use-site set must equal the ZSB-F13 "
                "production_references site set of that declaration exactly "
                "(bidirectional, gate-enforced)"),
            "unmatched_rule": (
                "no join is ever made by name alone; every record without an "
                "exact identity match is emitted in unmatched.json with a "
                "machine-readable reason"),
            "synthetic_init_callers": (
                "never joined; constant sites outside every top-level function "
                "have no callable identity and stay explicitly unmatched (the "
                "presence of a ZSB-F13 <package-init> caller is recorded as "
                "evidence only)"),
        },
        "canonical_key_formats": {
            "f13_callable_func": "package_path::name:func",
            "f13_callable_method": "package_path:receiver:name:method",
            "f13_const_declaration": "package_path::name:const",
            "f14_type": "package_path.Name",
        },
        "determinism": DETERMINISM_NOTE,
        "outputs": ["constants.json", "unmatched.json", "summary.json"],
    }

    counts = {
        "f05_constants": len(constants),
        "f05_package_level_constants": sum(1 for c in constants
                                           if c["scope"] == "package_level"),
        "f05_local_constants": sum(1 for c in constants
                                   if c["scope"] == "local"),
        "f05_typed_constants": sum(1 for c in constants if c["typed"]),
        "f05_untyped_constants": sum(1 for c in constants if not c["typed"]),
        "f05_use_sites": n_uses,
        "f05_use_sites_with_function": n_uses_with_fn,
        "f05_use_sites_without_function": n_uses - n_uses_with_fn,
        "f05_unresolved_items": len(items),
        "f05_unresolved_external": n_ext,
        "f05_unresolved_universe": n_uni,
        "f13_const_declaration_universe": len(f13_const_keys),
        "joined_f13_constant_declarations": n_joined_decl,
        "joined_f14_type_identities": n_joined_type,
        "joined_f13_enclosing_callables_of_local_constants": n_local_enclosing,
        "joined_f13_callables_at_use_sites": n_uses_joined,
        "joined_f13_callables_at_unresolved_sites": n_unres_site_joined,
        "reconciled_use_site_sets": use_site_set_match,
        "unmatched": {
            "f13_constant_declaration_identity": len(un_decl),
            "f13_enclosing_callable_identity": len(un_enclosing),
            "f14_type_identity": len(un_type),
            "f13_callable_identity_of_use_site": len(un_use_site),
            "f13_callable_identity_of_unresolved_site": len(un_unres_site),
            "unresolved_referenced_constant_identity": len(un_unres_ref),
        },
    }

    constants_doc = {
        "meta": meta,
        "counts": counts,
        "constants": out_records,
        "unresolved_dynamic": unresolved_out,
    }

    unmatched_doc = {
        "meta": {
            "task_id": TASK_ID,
            "batch_source_base_commit": BATCH_SOURCE_BASE,
            "mailbox_base_commit": MAILBOX_BASE,
            "generator": "zcode_docs/tools/ZSB-G02",
            "inputs": input_meta,
            "rule": ("explicit disposition of every record without an exact "
                     "identity match; never joined by name"),
            "determinism": DETERMINISM_NOTE,
        },
        "counts": counts["unmatched"],
        "unmatched": {
            "f13_constant_declaration_identity": sorted(
                un_decl, key=lambda r: (r["package_path"], r["file"], r["line"],
                                        r["column"], r["name"])),
            "f13_enclosing_callable_identity": sorted(
                un_enclosing, key=lambda r: (r["package_path"], r["file"],
                                             r["line"], r["column"], r["name"])),
            "f14_type_identity": sorted(
                un_type, key=lambda r: (r["package_path"], r["file"], r["line"],
                                        r["column"], r["name"])),
            "f13_callable_identity_of_use_site": sorted(
                un_use_site, key=lambda r: (r["constant_key"], r["site"]["file"],
                                            r["site"]["line"], r["site"]["column"])),
            "f13_callable_identity_of_unresolved_site": sorted(
                un_unres_site, key=lambda r: r["item_index"]),
            "unresolved_referenced_constant_identity": sorted(
                un_unres_ref, key=lambda r: r["item_index"]),
        },
    }

    n_typed = counts["f05_typed_constants"]
    n_local = counts["f05_local_constants"]
    summary_doc = {
        "meta": meta,
        "counts": counts,
        "reconciliation": {
            "f05_constants_json": {
                "declared_constant_count": f05c["constant_count"],
                "observed_constant_records": len(constants),
                "equal": f05c["constant_count"] == len(constants),
            },
            "f05_unresolved_dynamic_json": {
                "declared_external_count": f05u["external_count"],
                "declared_universe_count": f05u["universe_count"],
                "observed_external": n_ext,
                "observed_universe": n_uni,
                "equal": (f05u["external_count"] == n_ext
                          and f05u["universe_count"] == n_uni),
            },
            "f13_const_declaration_universe": {
                "f13_const_records": len(f13_const_keys),
                "f05_package_level_constants": len(f05_pkg_level_keys),
                "joined_by_exact_tuple": n_joined_decl,
                "sets_identical": f05_pkg_level_keys == f13_const_keys,
            },
            "f14_type_identity": {
                "typed_constants": n_typed,
                "joined": n_joined_type,
                "explicitly_unmatched": len(un_type),
                "unmatched_reasons": sorted({r["reason"] for r in un_type}),
            },
            "enclosing_callables": {
                "local_constants": n_local,
                "joined": n_local_enclosing,
                "explicitly_unmatched": len(un_enclosing),
            },
            "use_sites": {
                "total": n_uses,
                "joined_to_f13_callable": n_uses_joined,
                "explicitly_unmatched": len(un_use_site),
                "use_site_set_equal_to_f13_production_references":
                    use_site_set_match,
            },
            "unresolved_sites": {
                "total": len(items),
                "joined_to_f13_callable": n_unres_site_joined,
                "explicitly_unmatched": len(un_unres_site),
                "referenced_constant_identity_unmatched": len(un_unres_ref),
            },
            "every_record_disposition": {
                "rule": ("every ZSB-F05 constant, use and unresolved record is "
                         "either joined to a present ZSB-F13/ZSB-F14 identity or "
                         "recorded explicitly in unmatched.json"),
                "constant_declarations": {
                    "records": len(constants),
                    "joined": n_joined_decl,
                    "explicitly_unmatched": len(un_decl)},
                "enclosing_callables": {
                    "records": n_local, "joined": n_local_enclosing,
                    "explicitly_unmatched": len(un_enclosing)},
                "type_identities": {
                    "records": n_typed, "joined": n_joined_type,
                    "explicitly_unmatched": len(un_type)},
                "use_sites": {
                    "records": n_uses, "joined": n_uses_joined,
                    "explicitly_unmatched": len(un_use_site)},
                "unresolved_sites": {
                    "records": len(items), "joined": n_unres_site_joined,
                    "explicitly_unmatched": len(un_unres_site)},
                "unresolved_referenced_constant_identities": {
                    "records": len(items), "joined": 0,
                    "explicitly_unmatched": len(un_unres_ref)},
                "records_without_disposition": 0,
            },
        },
        "source_checks": {
            "base_commit": BATCH_SOURCE_BASE,
            "rule": ("each sampled record is re-verified against the frozen git "
                     "blob at the batch source base; any mismatch is a hard stop"),
            "checks": checks,
            "all_passed": all(ch["passed"] for ch in checks),
        },
    }

    def dump_json(path, doc):
        with open(path, "w", encoding="utf-8", newline="\n") as fh:
            fh.write(json.dumps(doc, sort_keys=True, indent=2,
                                ensure_ascii=False) + "\n")

    os.makedirs(out_dir, exist_ok=True)
    dump_json(os.path.join(out_dir, "constants.json"), constants_doc)
    dump_json(os.path.join(out_dir, "unmatched.json"), unmatched_doc)
    dump_json(os.path.join(out_dir, "summary.json"), summary_doc)

    print(f"zsb-g02: constants.json: {len(out_records)} constants, {n_uses} use "
          f"sites; unmatched.json: {sum(counts['unmatched'].values())} explicit "
          f"records; summary.json: {len(checks)} source checks passed")


if __name__ == "__main__":
    main()
