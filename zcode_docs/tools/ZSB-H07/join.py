#!/usr/bin/env python3
"""ZSB-H07 — Web static-call navigation bundle (exact identity join).

Joins the two accepted web navigation artifacts

  * ZSB-F10  zcode_docs/artifacts/ZSB-F10/call_graph.json
             (TypeScript direct static call graph: declarations, edges +
             occurrences, external/intrinsic/dynamic calls, indirect
             references, JSX references)
  * ZSB-G07  zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json
             (module/export/component/hook/route navigation bundle)

into ONE disposable offline navigation bundle (web_calls.json +
unmatched.json + summary.json) in which every direct static call
declaration and call site carries its exact module / C03 export / E12
exported-declaration / E13 component / E14 hook / E15 route records.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists; if the
     checkout sits exactly at the mailbox commit the frozen inputs on disk
     must hash to their pins (refuses uncommitted tampering).
  2. Both frozen inputs are extracted from the pinned mailbox commit's blobs
     (never from a mutable working tree) into a task-private mktemp scratch
     dir (removed on exit) and their SHA-256 must equal the frozen pins.
  3. Both inputs parse as JSON and pass structural integrity checks
     (F10 declared-count reconciliation for every section incl. the
     178-call-site class split; G07 task/source-base identity, module path
     prefix, identity uniqueness).

Join rules (mechanical; no name-only joins, no fallbacks, no runtime
reachability inference):

  * symbol identity  = '<web-relative module>::<name>' — F10
    declarations[].key equals the G07 C03 canonical_key / E12 key / E13
    component_key / E14 hook-definition key convention; a joined symbol
    must additionally agree on declaration line (hard stop otherwise).
  * normalized symbol identity = 'web/<module>::<name>' (G07 normalized_key,
    E15 linked_component_key).
  * module identity  = F10 file == G07 modules[].path minus the exact
    'web/' prefix.
  * call-site identity = (module, name, line, column): F10 external calls
    join G07 hook calls / route tables only at the exact same site; F10
    edge occurrences join G07 local_custom hook calls only at the exact
    same site, and then the F10 callee_key must equal the G07
    linked_definition_key minus 'web/' (hard stop otherwise).
  * JSX site identity = (file, line, tag) with the verified column relation
    G07 column == F10 column + 1 (F10 anchors the opening '<', G07 anchors
    the tag identifier); a joined pair violating the relation is a hard
    stop. F10 jsx columns therefore place the tag identifier at 0-based
    offset <column> on the recorded line.
  * An input record with no exact counterpart keeps every producer fact AND
    is listed verbatim under unmatched with a reason; nothing is dropped,
    nothing is guessed, no semantics inferred.

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, trailing newline.
No timestamps, no host paths, no environment data, no runtime versions.
Two fresh runs are byte-identical.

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

TASK_ID = "ZSB-H07"
GENERATOR = "zcode_docs/tools/ZSB-H07"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H07 source-checks (issue #535 frozen "
    "contract); equals the ZSB-G07 declared_source_base_commit and every "
    "web/ file recorded by both producers at their own source bases"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

INPUT_F10 = "zcode_docs/artifacts/ZSB-F10/call_graph.json"
INPUT_G07 = "zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json"
INPUT_PINS = [
    (INPUT_F10, "71d486ce4b975b56d6ac951f3731c71f073f5053caa7c2a7e22ba74cd19c3281", "ZSB-F10"),
    (INPUT_G07, "9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1", "ZSB-G07"),
]

WEB_PREFIX = "web/"
MODULE_NAME = "<module>"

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


# ---------------------------------------------------------------------------
# Gate step 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h07-inputs-")
    atexit.register(shutil.rmtree, scratch, ignore_errors=True)
    extracted = {}
    for path, pin, _task in INPUT_PINS:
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


# ---------------------------------------------------------------------------
# Gate step 3a: structural integrity of ZSB-F10 (from frozen bytes only)
# ---------------------------------------------------------------------------

F10_LIST_SECTIONS = (
    "declarations", "diagnostics", "dynamic_calls", "edges",
    "external_calls", "indirect_references", "intrinsic_calls",
    "jsx_references",
)


def check_site(rec, ctx):
    if not isinstance(rec.get("file"), str) or not rec["file"]:
        fail("ZSB-F10 %s: bad file" % ctx)
    if not is_int(rec.get("line")) or rec["line"] < 1:
        fail("ZSB-F10 %s: bad line" % ctx)
    if not is_int(rec.get("column")) or rec["column"] < 1:
        fail("ZSB-F10 %s: bad column" % ctx)


def dist_reconciles(declared, observed):
    """Declared count distributions may carry explicit zero entries."""
    if not isinstance(declared, dict):
        return False
    padded = dict(declared)
    for k, v in observed.items():
        padded[k] = v
    trimmed = {k: v for k, v in padded.items() if v or k in observed}
    return trimmed == observed


def check_f10(doc):
    for section in F10_LIST_SECTIONS:
        if not isinstance(doc.get(section), list):
            fail("ZSB-F10 malformed: missing/invalid section %r" % section)
    if not isinstance(doc.get("meta"), dict):
        fail("ZSB-F10 malformed: missing meta")
    if doc["meta"].get("task_id") != "ZSB-F10":
        fail("ZSB-F10 malformed: meta.task_id != ZSB-F10")
    counts = doc["meta"].get("counts")
    if not isinstance(counts, dict):
        fail("ZSB-F10 malformed: missing meta.counts")

    by_kind = {}
    generic = 0
    module_files = set()
    seen_keys = {}
    for d in doc["declarations"]:
        for f in ("file", "name", "kind"):
            if not isinstance(d.get(f), str) or not d[f]:
                fail("ZSB-F10 declaration: bad %s" % f)
        for f in ("line", "column", "in_edges", "out_edges"):
            if not is_int(d.get(f)) or d[f] < 0:
                fail("ZSB-F10 declaration %s: bad %s" % (d["name"], f))
        if d["line"] < 1 or d["column"] < 1:
            fail("ZSB-F10 declaration %s: bad position" % d["name"])
        if not isinstance(d.get("exported"), bool):
            fail("ZSB-F10 declaration %s: bad exported" % d["name"])
        key = d.get("key")
        base = "%s::%s" % (d["file"], d["name"])
        if key != base:
            # F10 disambiguates duplicate anonymous names with a '#N' suffix
            # (same convention ZSB-G01 documented for ZSB-F13).
            if not re.fullmatch(re.escape(base) + r"#([0-9]+)", key or ""):
                fail("ZSB-F10 declaration key %r does not rebuild" % key)
        if key in seen_keys:
            fail("ZSB-F10 duplicate declaration key %r" % key)
        seen_keys[key] = d
        if d["name"] == MODULE_NAME and d["kind"] != "module":
            fail("ZSB-F10 module pseudo-declaration %r has kind %r"
                 % (key, d["kind"]))
        by_kind[d["kind"]] = by_kind.get(d["kind"], 0) + 1
        generic += 1 if d.get("generic") else 0
        module_files.add(d["file"])

    edge_pairs = set()
    occ_by_kind = {}
    occ_total = 0
    caller_out = {}
    callee_in = {}
    for e in doc["edges"]:
        for f in ("caller_key", "callee_key", "caller_kind", "callee_kind"):
            if not isinstance(e.get(f), str) or not e[f]:
                fail("ZSB-F10 edge: bad %s" % f)
        if not isinstance(e.get("occurrences"), list) or not e["occurrences"]:
            fail("ZSB-F10 edge %s->%s: no occurrences"
                 % (e["caller_key"], e["callee_key"]))
        pair = (e["caller_key"], e["callee_key"])
        if pair in edge_pairs:
            fail("ZSB-F10 duplicate edge pair %r" % (pair,))
        edge_pairs.add(pair)
        caller_out[e["caller_key"]] = caller_out.get(e["caller_key"], 0) + 1
        callee_in[e["callee_key"]] = callee_in.get(e["callee_key"], 0) + 1
        for o in e["occurrences"]:
            check_site(o, "edge occurrence")
            if o.get("kind") not in ("call", "new", "tagged_template"):
                fail("ZSB-F10 edge occurrence: bad kind %r" % o.get("kind"))
            if not isinstance(o.get("optional_chain"), bool):
                fail("ZSB-F10 edge occurrence: bad optional_chain")
            if o["file"] not in module_files:
                fail("ZSB-F10 edge occurrence file %r not a declared module"
                     % o["file"])
            occ_by_kind[o["kind"]] = occ_by_kind.get(o["kind"], 0) + 1
            occ_total += 1

    for key, d in seen_keys.items():
        if d["out_edges"] != caller_out.get(key, 0):
            fail("ZSB-F10 declaration %s: out_edges %d != joined %d"
                 % (key, d["out_edges"], caller_out.get(key, 0)))
        if d["in_edges"] != callee_in.get(key, 0):
            fail("ZSB-F10 declaration %s: in_edges %d != joined %d"
                 % (key, d["in_edges"], callee_in.get(key, 0)))

    ext_by_module = {}
    for r in doc["external_calls"]:
        check_site(r, "external_call")
        if not isinstance(r.get("module"), str) or not r["module"]:
            fail("ZSB-F10 external_call: bad module")
        if not isinstance(r.get("name"), str) or not r["name"]:
            fail("ZSB-F10 external_call: bad name")
        if r["file"] not in module_files:
            fail("ZSB-F10 external_call file %r not a declared module" % r["file"])
        ext_by_module[r["module"]] = ext_by_module.get(r["module"], 0) + 1

    int_by_name = {}
    for r in doc["intrinsic_calls"]:
        check_site(r, "intrinsic_call")
        if not isinstance(r.get("name"), str) or not r["name"]:
            fail("ZSB-F10 intrinsic_call: bad name")
        if r["file"] not in module_files:
            fail("ZSB-F10 intrinsic_call file %r not a declared module" % r["file"])
        int_by_name[r["name"]] = int_by_name.get(r["name"], 0) + 1

    dyn_by_resolution = {}
    for r in doc["dynamic_calls"]:
        check_site(r, "dynamic_call")
        if not isinstance(r.get("callee_text"), str):
            fail("ZSB-F10 dynamic_call: bad callee_text")
        if not isinstance(r.get("resolution"), str):
            fail("ZSB-F10 dynamic_call: bad resolution")
        b = r.get("binding")
        if not isinstance(b, dict) or not isinstance(b.get("name"), str):
            fail("ZSB-F10 dynamic_call: bad binding")
        if not is_int(b.get("line")) or b["line"] < 1:
            fail("ZSB-F10 dynamic_call: bad binding line")
        if b.get("file") != r["file"]:
            fail("ZSB-F10 dynamic_call: binding file != call file")
        dyn_by_resolution[r["resolution"]] = (
            dyn_by_resolution.get(r["resolution"], 0) + 1)

    ind_by_context = {}
    for r in doc["indirect_references"]:
        check_site(r, "indirect_reference")
        if not isinstance(r.get("name"), str) or not r["name"]:
            fail("ZSB-F10 indirect_reference: bad name")
        if not isinstance(r.get("context"), str):
            fail("ZSB-F10 indirect_reference: bad context")
        if not isinstance(r.get("key"), str) or "::" not in r["key"]:
            fail("ZSB-F10 indirect_reference: bad key")
        # The key names the referenced declaration, which may live in a
        # different module than the reference site (e.g. a typeof query on
        # an imported binding).
        kfile, _, kname = r["key"].rpartition("::")
        if kname != r["name"] or kfile not in module_files:
            fail("ZSB-F10 indirect_reference key %r does not rebuild" % r["key"])
        ind_by_context[r["context"]] = ind_by_context.get(r["context"], 0) + 1

    jsx_by_target_kind = {}
    for r in doc["jsx_references"]:
        check_site(r, "jsx_reference")
        if not isinstance(r.get("tag"), str) or not r["tag"]:
            fail("ZSB-F10 jsx_reference: bad tag")
        if r.get("target_kind") not in ("local", "external"):
            fail("ZSB-F10 jsx_reference: bad target_kind")
        if r["file"] not in module_files:
            fail("ZSB-F10 jsx_reference file %r not a declared module" % r["file"])
        jsx_by_target_kind[r["target_kind"]] = (
            jsx_by_target_kind.get(r["target_kind"], 0) + 1)

    if counts.get("declarations") != len(doc["declarations"]):
        fail("ZSB-F10 counts.declarations does not reconcile")
    if not dist_reconciles(counts.get("declarations_by_kind"), by_kind):
        fail("ZSB-F10 counts.declarations_by_kind does not reconcile")
    if counts.get("declarations_generic") != generic:
        fail("ZSB-F10 counts.declarations_generic does not reconcile")
    if counts.get("diagnostics") != len(doc["diagnostics"]):
        fail("ZSB-F10 counts.diagnostics does not reconcile")
    if counts.get("direct_edges_local") != len(doc["edges"]):
        fail("ZSB-F10 counts.direct_edges_local does not reconcile")
    if counts.get("forward_total") != len(doc["edges"]):
        fail("ZSB-F10 counts.forward_total does not reconcile")
    if counts.get("reverse_total") != len(doc["edges"]):
        fail("ZSB-F10 counts.reverse_total does not reconcile")
    if counts.get("direct_edge_occurrences_local") != occ_total:
        fail("ZSB-F10 counts.direct_edge_occurrences_local does not reconcile")
    if not dist_reconciles(counts.get("direct_edge_occurrences_by_kind"), occ_by_kind):
        fail("ZSB-F10 counts.direct_edge_occurrences_by_kind does not reconcile")
    if counts.get("external_calls") != len(doc["external_calls"]):
        fail("ZSB-F10 counts.external_calls does not reconcile")
    if not dist_reconciles(counts.get("external_calls_by_module"), ext_by_module):
        fail("ZSB-F10 counts.external_calls_by_module does not reconcile")
    if counts.get("intrinsic_calls") != len(doc["intrinsic_calls"]):
        fail("ZSB-F10 counts.intrinsic_calls does not reconcile")
    if not dist_reconciles(counts.get("intrinsic_calls_by_name"), int_by_name):
        fail("ZSB-F10 counts.intrinsic_calls_by_name does not reconcile")
    if counts.get("dynamic_calls") != len(doc["dynamic_calls"]):
        fail("ZSB-F10 counts.dynamic_calls does not reconcile")
    if not dist_reconciles(counts.get("dynamic_calls_by_resolution"), dyn_by_resolution):
        fail("ZSB-F10 counts.dynamic_calls_by_resolution does not reconcile")
    if counts.get("indirect_references") != len(doc["indirect_references"]):
        fail("ZSB-F10 counts.indirect_references does not reconcile")
    if not dist_reconciles(counts.get("indirect_references_by_context"), ind_by_context):
        fail("ZSB-F10 counts.indirect_references_by_context does not reconcile")
    if counts.get("jsx_references") != len(doc["jsx_references"]):
        fail("ZSB-F10 counts.jsx_references does not reconcile")
    if not dist_reconciles(counts.get("jsx_references_by_target_kind"), jsx_by_target_kind):
        fail("ZSB-F10 counts.jsx_references_by_target_kind does not reconcile")

    call_sites = (
        occ_total + len(doc["external_calls"]) + len(doc["intrinsic_calls"])
        + len(doc["dynamic_calls"])
    )
    if counts.get("call_sites_total") != call_sites:
        fail("ZSB-F10 counts.call_sites_total does not reconcile")
    if counts.get("call_sites_reconciled") is not True:
        fail("ZSB-F10 counts.call_sites_reconciled is not true")
    return module_files


# ---------------------------------------------------------------------------
# Gate step 3b: structural integrity of ZSB-G07 (from frozen bytes only)
# ---------------------------------------------------------------------------

def check_g07(doc):
    for section in ("css_file", "external_packages", "meta", "modules",
                    "unmatched"):
        if section not in doc:
            fail("ZSB-G07 malformed: missing section %r" % section)
    if not isinstance(doc["modules"], list):
        fail("ZSB-G07 malformed: modules is not a list")
    meta = doc["meta"]
    if meta.get("task_id") != "ZSB-G07":
        fail("ZSB-G07 malformed: meta.task_id != ZSB-G07")
    if meta.get("declared_source_base_commit") != SOURCE_BASE_COMMIT:
        fail("ZSB-G07 declared source base %r != frozen %r"
             % (meta.get("declared_source_base_commit"), SOURCE_BASE_COMMIT))

    comp_keys = {}
    hook_def_keys = {}
    type_keys = {}
    export_keys = {}
    hook_sites = {}
    jsx_local = {}
    jsx_external = {}
    jsx_intrinsic = {}
    route_decls = []
    route_tables = {}
    c03_imports = {}
    module_paths = set()
    for m in doc["modules"]:
        path = m.get("path")
        if not isinstance(path, str) or not path.startswith(WEB_PREFIX):
            fail("ZSB-G07 module path %r lacks the exact %r prefix"
                 % (path, WEB_PREFIX))
        module = path[len(WEB_PREFIX):]
        module_paths.add(module)
        for c in m.get("components") or []:
            key = c.get("component_key")
            if key in comp_keys:
                fail("ZSB-G07 duplicate component_key %r" % key)
            comp_keys[key] = c
        hooks = m.get("hooks") or {}
        for h in (hooks.get("definitions") or []):
            key = h.get("key")
            if key in hook_def_keys:
                fail("ZSB-G07 duplicate hook definition key %r" % key)
            hook_def_keys[key] = h
        for hc in (hooks.get("calls") or []):
            site = (hc.get("module"), hc.get("call_name"), hc.get("line"),
                    hc.get("column"))
            if site in hook_sites:
                fail("ZSB-G07 duplicate hook call site %r" % (site,))
            hook_sites[site] = hc
        for t in m.get("types") or []:
            key = t.get("key")
            if key in type_keys:
                fail("ZSB-G07 duplicate E12 key %r" % key)
            type_keys[key] = t
        exports = m.get("exports") or {}
        for e in (exports.get("local") or []):
            key = e.get("canonical_key")
            if key in export_keys:
                fail("ZSB-G07 duplicate C03 canonical_key %r" % key)
            export_keys[key] = e
        sites = m.get("jsx_sites") or {}
        for bucket, index in (("local", jsx_local),
                              ("external", jsx_external),
                              ("intrinsic", jsx_intrinsic)):
            for s in (sites.get(bucket) or []):
                site = (s.get("file"), s.get("line"), s.get("column"),
                        s.get("tag"))
                if site in index:
                    fail("ZSB-G07 duplicate %s jsx site %r" % (bucket, site))
                index[site] = s
        router = m.get("router") or {}
        route_decls.extend(router.get("route_declarations") or [])
        for rt in (router.get("route_tables") or []):
            site = (rt.get("module"), rt.get("line"), rt.get("column"))
            if site in route_tables:
                fail("ZSB-G07 duplicate route table site %r" % (site,))
            route_tables[site] = rt
        for imp in (m.get("external_imports_c03") or []):
            if imp.get("module") != module:
                fail("ZSB-G07 c03 import module %r != module path %r"
                     % (imp.get("module"), module))
            for n in imp.get("names") or []:
                c03_imports.setdefault((module, n), []).append(imp)

    for r in route_decls:
        lk = r.get("linked_component_key")
        if not isinstance(lk, str) or not lk.startswith(WEB_PREFIX):
            fail("ZSB-G07 route declaration linked_component_key %r invalid"
                 % lk)

    return {
        "comp_keys": comp_keys,
        "hook_def_keys": hook_def_keys,
        "type_keys": type_keys,
        "export_keys": export_keys,
        "hook_sites": hook_sites,
        "jsx_local": jsx_local,
        "jsx_external": jsx_external,
        "jsx_intrinsic": jsx_intrinsic,
        "route_decls": route_decls,
        "route_tables": route_tables,
        "c03_imports": c03_imports,
        "module_paths": module_paths,
    }


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def endpoint_joins(key, decl, index, route_paths_by_key):
    """Exact-identity navigation context for one F10 declaration key."""
    out = {
        "f10_key": key,
        "f10_kind": decl["kind"],
        "g07_symbol_identity": False,
        "g07_identity_sections": [],
    }
    if decl["name"] == MODULE_NAME:
        module = decl["file"]
        out["g07_module_identity"] = module in index["module_paths"]
        out["join_status"] = (
            "g07_module_identity" if module in index["module_paths"]
            else "no_g07_module")
        return out
    matches = {}
    for section, section_index in (
        ("c03_local_export", index["export_keys"]),
        ("e12_exported_declaration", index["type_keys"]),
        ("e13_component", index["comp_keys"]),
        ("e14_hook_definition", index["hook_def_keys"]),
    ):
        rec = section_index.get(key)
        if rec is None:
            continue
        line = rec.get("line")
        if is_int(line) and line != decl["line"]:
            fail("joined symbol %r: F10 line %d != G07 %s line %s"
                 % (key, decl["line"], section, line))
        matches[section] = rec
    out["g07_symbol_identity"] = bool(matches)
    out["g07_identity_sections"] = sorted(matches)
    out["g07_records"] = matches
    norm = {r.get("normalized_key") for r in matches.values()
            if isinstance(r.get("normalized_key"), str)}
    if len(norm) > 1:
        fail("joined symbol %r: conflicting G07 normalized keys %r"
             % (key, sorted(norm)))
    if norm:
        out["normalized_key"] = next(iter(norm))
    paths = route_paths_by_key.get(key)
    if paths:
        out["route_element_paths"] = paths
    out["g07_module_identity"] = decl["file"] in index["module_paths"]
    if matches:
        out["join_status"] = "g07_symbol_identity"
    elif decl["file"] in index["module_paths"]:
        out["join_status"] = "g07_module_only_no_symbol_record"
    else:
        out["join_status"] = "no_g07_module"
    return out


def build(f10, g07, index):
    # Route element components keyed by web-relative symbol identity.
    route_paths_by_key = {}
    route_elements = []
    jsx_refs_by_target = {}
    for r in f10["jsx_references"]:
        if r.get("target_kind") == "local":
            jsx_refs_by_target.setdefault(r.get("target_key"), []).append(r)
    for rd in index["route_decls"]:
        lk = rd["linked_component_key"]
        key = lk[len(WEB_PREFIX):]
        route_paths_by_key.setdefault(key, []).append(
            rd.get("path") if rd.get("path") is not None else "<index>")
        element = rd.get("element") or {}
        jsx_sites = [
            {
                "column": s["column"],
                "file": s["file"],
                "line": s["line"],
                "tag": s["tag"],
            }
            for s in sorted(
                jsx_refs_by_target.get(key, []),
                key=lambda s: (s["file"], s["line"], s["column"], s["tag"]),
            )
            if s["file"] == rd.get("module")
        ]
        route_elements.append({
            "f10_jsx_reference_sites": jsx_sites,
            "joined_component": {
                "c03_local_export": key in index["export_keys"],
                "e13_component": key in index["comp_keys"],
                "f10_declaration": any(
                    d["key"] == key for d in f10["declarations"]),
                "symbol_key": key,
                "zsb_e13_component_key": key,
                "zsb_e15_linked_component_key": lk,
            },
            "route_declaration": rd,
        })
    route_elements.sort(key=lambda r: (
        r["route_declaration"].get("module") or "",
        r["route_declaration"].get("line") or 0,
        r["route_declaration"].get("path") or "",
    ))
    route_paths_by_key = {
        k: sorted(set(v)) for k, v in route_paths_by_key.items()
    }

    # Module index.
    modules = []
    g07_modules_by_path = {m["path"]: m for m in g07["modules"]}
    for d in f10["declarations"]:
        if d["name"] != MODULE_NAME:
            continue
        module = d["file"]
        gm = g07_modules_by_path.get(WEB_PREFIX + module)
        entry = {
            "f10_module_declaration_key": d["key"],
            "g07_module_present": gm is not None,
            "module": module,
            "normalized_module": WEB_PREFIX + module,
        }
        if gm is not None:
            hooks = gm.get("hooks") or {}
            sites = gm.get("jsx_sites") or {}
            router = gm.get("router") or {}
            exports = gm.get("exports") or {}
            entry["g07_section_counts"] = {
                "c03_local_exports": len(exports.get("local") or []),
                "c03_reexports": len(exports.get("reexports") or []),
                "e12_types": len(gm.get("types") or []),
                "e13_components": len(gm.get("components") or []),
                "e14_hook_calls": len(hooks.get("calls") or []),
                "e14_hook_definitions": len(hooks.get("definitions") or []),
                "e15_route_declarations": len(
                    router.get("route_declarations") or []),
                "jsx_sites_external": len(sites.get("external") or []),
                "jsx_sites_intrinsic": len(sites.get("intrinsic") or []),
                "jsx_sites_local": len(sites.get("local") or []),
            }
        modules.append(entry)
    modules.sort(key=lambda e: e["module"])

    # Declarations with exact-identity navigation context.
    decl_by_key = {d["key"]: d for d in f10["declarations"]}
    declarations = []
    unmatched_decls = []
    for d in sorted(f10["declarations"], key=lambda d: d["key"]):
        joins = endpoint_joins(d["key"], d, index, route_paths_by_key)
        record = {
            "container_kind": d["container_kind"],
            "container_name": d["container_name"],
            "exported": d["exported"],
            "file": d["file"],
            "generic": d["generic"],
            "g07": joins,
            "in_edges": d["in_edges"],
            "key": d["key"],
            "kind": d["kind"],
            "line": d["line"],
            "column": d["column"],
            "name": d["name"],
            "out_edges": d["out_edges"],
        }
        declarations.append(record)
        if d["name"] != MODULE_NAME and not joins["g07_symbol_identity"]:
            if d["name"].startswith("anonymous"):
                cls = "anonymous_function_expression"
                basis = "F10 name starts with 'anonymous' (no stable named identity)"
            elif d["container_kind"] in ("class", "interface", "object_literal"):
                cls = "container_member"
                basis = "F10 container_kind=%r container_name=%r" % (
                    d["container_kind"], d["container_name"])
            else:
                cls = "module_local_without_g07_symbol_record"
                basis = "F10 container_kind=%r and no G07 identity record" % (
                    d["container_kind"],)
            unmatched_decls.append({
                "classification": {"basis": basis, "class": cls},
                "declaration": record,
            })

    # Local direct call sites (one record per F10 edge occurrence).
    local_calls = []
    for e in f10["edges"]:
        caller = decl_by_key.get(e["caller_key"])
        callee = decl_by_key.get(e["callee_key"])
        if caller is None or callee is None:
            fail("ZSB-F10 edge endpoint not a declared key: %r"
                 % (e if caller is None else e,))
        caller_joins = endpoint_joins(
            e["caller_key"], caller, index, route_paths_by_key)
        callee_joins = endpoint_joins(
            e["callee_key"], callee, index, route_paths_by_key)
        for o in e["occurrences"]:
            site = (o["file"], callee["name"], o["line"], o["column"])
            hook_call = index["hook_sites"].get(site)
            if hook_call is not None:
                if hook_call.get("hook_kind") != "local_custom":
                    fail("G07 hook call %r classifies %r at an F10 local "
                         "direct-call site" % (site,
                                               hook_call.get("hook_kind")))
                lk = hook_call.get("linked_definition_key")
                if lk != WEB_PREFIX + e["callee_key"]:
                    fail("hook call site %r: linked_definition_key %r != "
                         "web/-prefixed callee key %r"
                         % (site, lk, WEB_PREFIX + e["callee_key"]))
            local_calls.append({
                "callee": {
                    "f10_kind": e["callee_kind"],
                    "f10_key": e["callee_key"],
                    "g07_identity_sections":
                        callee_joins["g07_identity_sections"],
                    "g07_symbol_identity":
                        callee_joins["g07_symbol_identity"],
                    "route_element_paths":
                        callee_joins.get("route_element_paths", []),
                },
                "callee_generic": e["callee_generic"],
                "caller": {
                    "f10_kind": e["caller_kind"],
                    "f10_key": e["caller_key"],
                    "g07_identity_sections":
                        caller_joins["g07_identity_sections"],
                    "g07_symbol_identity":
                        caller_joins["g07_symbol_identity"],
                    "route_element_paths":
                        caller_joins.get("route_element_paths", []),
                },
                "caller_generic": e["caller_generic"],
                "column": o["column"],
                "e14_hook_call_site_join": (
                    {
                        "call_name": hook_call["call_name"],
                        "hook_kind": hook_call["hook_kind"],
                        "line": hook_call["line"],
                        "linked_definition_key":
                            hook_call.get("linked_definition_key"),
                        "module": hook_call["module"],
                    }
                    if hook_call is not None else None
                ),
                "file": o["file"],
                "kind": o["kind"],
                "line": o["line"],
                "optional_chain": o["optional_chain"],
            })
    local_calls.sort(key=lambda r: (
        r["file"], r["line"], r["column"], r["caller"]["f10_key"],
        r["callee"]["f10_key"], r["kind"]))

    # External calls: exact site joins (hook call / route table) plus the
    # exact (module, name) C03 import join.
    external_calls = []
    unmatched_external = []
    for r in sorted(f10["external_calls"],
                    key=lambda r: (r["file"], r["line"], r["column"],
                                   r["module"], r["name"])):
        site = (r["file"], r["name"], r["line"], r["column"])
        hook_call = index["hook_sites"].get(site)
        route_table = index["route_tables"].get((r["file"], r["line"],
                                               r["column"]))
        c03 = index["c03_imports"].get((r["file"], r["name"]), [])
        if len(c03) > 1:
            fail("ambiguous ZSB-C03 import records for (%r, %r): %d"
                 % (r["file"], r["name"], len(c03)))
        joins = {}
        if hook_call is not None:
            pkg = (hook_call.get("resolved") or {}).get("package")
            if pkg is not None and pkg != r["module"]:
                fail("external call %r: G07 hook resolved package %r != F10 "
                     "module %r" % (site, pkg, r["module"]))
            joins["e14_hook_call"] = hook_call
        if route_table is not None and route_table.get("api") != r["name"]:
            fail("route table api %r != external call name %r at %r"
                 % (route_table.get("api"), r["name"], site))
        if route_table is not None:
            joins["e15_route_table"] = route_table
        record = {
            "column": r["column"],
            "c03_external_import_records": len(c03),
            "file": r["file"],
            "g07_joins": joins,
            "kind": r["kind"],
            "line": r["line"],
            "module": r["module"],
            "name": r["name"],
            "normalized_module": WEB_PREFIX + r["file"],
            "optional_chain": r["optional_chain"],
        }
        if c03:
            record["c03_external_import"] = c03[0]
        external_calls.append(record)
        if not joins and not c03:
            unmatched_external.append({
                "external_call": record,
                "reason": (
                    "no G07 hook call or route table at the exact site "
                    "identity (module, name, line, column) and no ZSB-C03 "
                    "external import record for (module, name)"),
            })

    # Intrinsic / dynamic / indirect: preserved verbatim with the exact
    # module identity attached.
    def with_module(r):
        out = dict(r)
        out["g07_module_present"] = r["file"] in index["module_paths"]
        out["normalized_module"] = WEB_PREFIX + r["file"]
        return out

    intrinsic_calls = [
        with_module(r) for r in sorted(
            f10["intrinsic_calls"],
            key=lambda r: (r["file"], r["line"], r["column"], r["name"]))
    ]
    dynamic_calls = [
        with_module(r) for r in sorted(
            f10["dynamic_calls"],
            key=lambda r: (r["file"], r["line"], r["column"],
                           r["callee_text"]))
    ]
    indirect_references = []
    for r in sorted(f10["indirect_references"],
                    key=lambda r: (r["file"], r["line"], r["column"],
                                   r["name"])):
        out = with_module(r)
        decl = decl_by_key.get(r["key"])
        out["f10_declaration_present"] = decl is not None
        out["f10_declaration_join_status"] = (
            endpoint_joins(r["key"], decl, index, route_paths_by_key)
            ["join_status"] if decl is not None else None)
        indirect_references.append(out)

    # JSX references: exact (file, line, tag) site join with the verified
    # column relation G07 column == F10 column + 1.
    jsx_by_site = {}
    for bucket, bucket_index in (
            ("local", index["jsx_local"]),
            ("external", index["jsx_external"]),
            ("intrinsic", index["jsx_intrinsic"]),
        ):
        for (f, line, col, tag), site_rec in bucket_index.items():
            jsx_by_site.setdefault((f, line, tag), []).append((bucket, col, site_rec))
    jsx_references = []
    unmatched_jsx = []
    for r in sorted(f10["jsx_references"],
                    key=lambda r: (r["file"], r["line"], r["column"],
                                   r["tag"])):
        cands = jsx_by_site.get((r["file"], r["line"], r["tag"]), [])
        site_join = None
        for bucket, col, s in cands:
            if col != r["column"] + 1:
                fail("jsx site %r: G07 column %d != F10 column %d + 1"
                     % ((r["file"], r["line"], r["tag"]), col, r["column"]))
            site_join = (bucket, s)
        if len(cands) > 1:
            fail("ambiguous G07 jsx site for %r"
                 % ((r["file"], r["line"], r["tag"]),))
        record = {
            "column": r["column"],
            "file": r["file"],
            "g07_site_column": site_join[1]["column"] if site_join else None,
            "g07_site_class": site_join[0] if site_join else None,
            "g07_site_record": site_join[1] if site_join else None,
            "line": r["line"],
            "module": r["module"],
            "tag": r["tag"],
            "target_key": r["target_key"],
            "target_kind": r["target_kind"],
        }
        jsx_references.append(record)
        if site_join is None:
            unmatched_jsx.append(record)

    g07_modules_without_f10 = sorted(
        p for p in index["module_paths"]
        if p not in {d["file"] for d in f10["declarations"]}
    )

    return {
        "declarations": declarations,
        "dynamic_calls": dynamic_calls,
        "external_calls": external_calls,
        "indirect_references": indirect_references,
        "intrinsic_calls": intrinsic_calls,
        "jsx_references": jsx_references,
        "local_direct_calls": local_calls,
        "modules": modules,
        "route_elements": route_elements,
        "unmatched_decls": unmatched_decls,
        "unmatched_external": unmatched_external,
        "unmatched_jsx": unmatched_jsx,
        "g07_modules_without_f10": g07_modules_without_f10,
    }


# ---------------------------------------------------------------------------
# Emit
# ---------------------------------------------------------------------------

def provenance():
    return {
        "generator": GENERATOR,
        "inputs": [
            {
                "path": INPUT_F10,
                "producer_task_id": "ZSB-F10",
                "sha256": INPUT_PINS[0][1],
            },
            {
                "path": INPUT_G07,
                "producer_task_id": "ZSB-G07",
                "sha256": INPUT_PINS[1][1],
            },
        ],
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_role": SOURCE_BASE_ROLE,
        "task_id": TASK_ID,
    }


def identity_model():
    return {
        "call_site_identity": (
            "(module, name, line, column): F10 external calls join G07 hook "
            "calls and route tables only at the identical site; F10 edge "
            "occurrences join G07 local_custom hook calls only at the "
            "identical site and then F10 callee_key must equal the G07 "
            "linked_definition_key minus the exact 'web/' prefix"),
        "column_anchor_facts": (
            "F10 columns are 1-based starts of the TypeScript node: the "
            "callee expression for calls/new/tagged templates (a property "
            "call column therefore anchors the receiver start), the "
            "declaration node for declarations; F10 jsx_references columns "
            "anchor the opening '<'. G07 columns are 1-based tag-identifier "
            "or callee-identifier positions, so every joined JSX pair "
            "satisfies G07 column == F10 column + 1 (verified as a hard "
            "gate for all joined sites)"),
        "joins": [
            "F10 declarations[].key == G07 C03 canonical_key / E12 key / "
            "E13 component_key / E14 hook-definition key on the shared "
            "'<web-relative module>::<name>' convention, with exact "
            "declaration-line agreement (hard stop on disagreement)",
            "F10 file == G07 modules[].path minus the exact 'web/' prefix",
            "F10 external_calls == G07 E14 hook calls / E15 route tables on "
            "exact (module, name, line, column)",
            "F10 edge occurrences == G07 E14 local_custom hook calls on "
            "exact (module, callee name, line, column)",
            "F10 external_calls -> G07 C03 external imports on exact "
            "(module, imported name)",
            "F10 jsx_references == G07 E13 jsx sites on exact "
            "(file, line, tag) with the column relation above",
            "E15 route linked_component_key == 'web/' + the joined symbol "
            "key (E13 component, F10 declaration, C03 local export)",
        ],
        "module": (
            "repo-relative path under web/ (F10 files are web-relative "
            "'src/...'; G07 module paths carry the exact 'web/' prefix)"),
        "no_fuzzy_matching": (
            "every join requires an exact stable identity; records without "
            "one stay in unmatched.json with their producer facts preserved "
            "verbatim in web_calls.json"),
        "no_runtime_reachability": (
            "navigation data only: no runtime reachability, execution "
            "order, product semantics, dead-code, coverage, quality or "
            "currentness conclusion is drawn or inferred"),
        "symbol": (
            "'<web-relative module>::<name>'; normalized variant "
            "'web/<module>::<name>' (G07 normalized_key / E15 "
            "linked_component_key)"),
    }


def dump(path, payload):
    with open(path, "w", encoding="utf-8") as fh:
        json.dump(payload, fh, indent=2, sort_keys=True)
        fh.write("\n")


def emit(out_dir, joined, f10, g07):
    os.makedirs(out_dir, exist_ok=True)
    sorting = (
        "JSON keys sorted; every array stably sorted by the explicit sort "
        "keys noted in this bundle's README (module path / symbol key / "
        "site file+line+column / route module+line+path)"
    )
    meta = dict(provenance())
    meta["artifact_kind"] = "web-static-call-navigation-bundle"
    meta["identity_model"] = identity_model()
    meta["sorting"] = sorting
    meta["determinism"] = (
        "output depends only on the frozen input bytes; no timestamps, no "
        "host paths, no environment data, no runtime versions; two fresh "
        "isolated runs are byte-identical"
    )

    web_calls = {
        "meta": meta,
        "declarations": joined["declarations"],
        "dynamic_calls": joined["dynamic_calls"],
        "external_calls": joined["external_calls"],
        "indirect_references": joined["indirect_references"],
        "intrinsic_calls": joined["intrinsic_calls"],
        "jsx_references": joined["jsx_references"],
        "local_direct_calls": joined["local_direct_calls"],
        "modules": joined["modules"],
        "route_elements": joined["route_elements"],
    }
    dump(os.path.join(out_dir, "web_calls.json"), web_calls)

    unmatched_meta = dict(meta)
    unmatched_meta["artifact_kind"] = "web-static-call-navigation-unmatched"
    unmatched = {
        "meta": unmatched_meta,
        "sections": {
        "f10_declarations_without_g07_symbol_identity": {
            "count": len(joined["unmatched_decls"]),
            "items": joined["unmatched_decls"],
        },
        "f10_external_calls_without_g07_site_identity": {
            "count": len(joined["unmatched_external"]),
            "items": joined["unmatched_external"],
        },
        "f10_jsx_references_without_g07_site": {
            "count": len(joined["unmatched_jsx"]),
            "items": joined["unmatched_jsx"],
        },
        "g07_modules_without_f10_records": {
            "count": len(joined["g07_modules_without_f10"]),
            "items": [
                {
                 "path": WEB_PREFIX + p,
                 "reason": (
                     "no ZSB-F10 declaration, site or reference records this "
                     "module path"),
                }
                for p in joined["g07_modules_without_f10"]
            ],
        },
    }
    }
    dump(os.path.join(out_dir, "unmatched.json"), unmatched)

    symbols = [d for d in joined["declarations"] if d["name"] != MODULE_NAME]
    site_join_hook = sum(
        1 for c in joined["external_calls"] if "e14_hook_call" in c["g07_joins"])
    site_join_route = sum(
        1 for c in joined["external_calls"]
        if "e15_route_table" in c["g07_joins"])
    c03_join = sum(1 for c in joined["external_calls"] if c["c03_external_import_records"])
    local_site_hook_joins = sum(
        1 for c in joined["local_direct_calls"]
        if c["e14_hook_call_site_join"] is not None)
    jsx_cls = {}
    for r in joined["jsx_references"]:
        if r["g07_site_class"]:
            jsx_cls[r["g07_site_class"]] = jsx_cls.get(
                r["g07_site_class"], 0) + 1
    summary_meta = dict(meta)
    summary_meta["artifact_kind"] = "web-static-call-navigation-summary"
    summary = {
        "meta": summary_meta,
        "counts": {
        "declarations_total": len(joined["declarations"]),
        "declarations_module_pseudo": len(joined["modules"]),
        "declarations_symbols": len(symbols),
        "dynamic_calls": len(joined["dynamic_calls"]),
        "external_calls": len(joined["external_calls"]),
        "indirect_references": len(joined["indirect_references"]),
        "intrinsic_calls": len(joined["intrinsic_calls"]),
        "jsx_references": len(joined["jsx_references"]),
        "local_direct_call_sites": len(joined["local_direct_calls"]),
        "modules": len(joined["modules"]),
        "route_elements": len(joined["route_elements"]),
        "unmatched_declarations": len(joined["unmatched_decls"]),
        "unmatched_external_calls": len(joined["unmatched_external"]),
        "unmatched_g07_modules": len(joined["g07_modules_without_f10"]),
        "unmatched_jsx_references": len(joined["unmatched_jsx"]),
    },
    "reconciliation": {
        "call_site_classes": {
            "dynamic": len(joined["dynamic_calls"]),
            "equals_f10_call_sites_total": (
                len(joined["local_direct_calls"])
                + len(joined["external_calls"])
                + len(joined["intrinsic_calls"])
                + len(joined["dynamic_calls"])
                == f10["meta"]["counts"]["call_sites_total"]),
            "external": len(joined["external_calls"]),
            "f10_declared_call_sites_total":
                f10["meta"]["counts"]["call_sites_total"],
            "intrinsic": len(joined["intrinsic_calls"]),
            "local_direct": len(joined["local_direct_calls"]),
            "note": (
                "F10 call-site classes preserved; indirect references and "
                "JSX references are non-call-site reference facts preserved "
                "alongside"),
        },
        "declarations": {
            "joined_g07_symbol_identity": sum(
                1 for d in symbols if d["g07"]["g07_symbol_identity"]),
            "module_pseudo_declarations_with_g07_module_identity": sum(
                1 for m in joined["modules"] if m["g07_module_present"]),
            "symbol_declarations": len(symbols),
            "unmatched": len(joined["unmatched_decls"]),
        },
        "external_calls": {
            "c03_import_identity": c03_join,
            "e14_hook_call_site_identity": site_join_hook,
            "e15_route_table_site_identity": site_join_route,
            "unmatched": len(joined["unmatched_external"]),
        },
        "g07_module_coverage": {
            "f10_module_files": len(joined["modules"]),
            "g07_modules": len(g07["modules"]),
            "g07_modules_without_f10_records":
                len(joined["g07_modules_without_f10"]),
        },
        "jsx_references": {
            "by_g07_site_class": jsx_cls,
            "unmatched": len(joined["unmatched_jsx"]),
        },
        "local_direct_calls": {
            "e14_local_custom_hook_call_site_joins": local_site_hook_joins,
            "sites": len(joined["local_direct_calls"]),
        },
        "route_elements": {
            "all_linked_components_resolve_to_e13_and_f10": all(
                r["joined_component"]["e13_component"]
                and r["joined_component"]["f10_declaration"]
                for r in joined["route_elements"]),
            "route_declarations": len(joined["route_elements"]),
        },
    },
    "gates": {
        "f10_all_declared_counts_reconciled": True,
        "f10_call_site_classes_sum_to_call_sites_total": True,
        "f10_in_out_edge_counts_reconciled": True,
        "g07_module_path_prefix_exact": True,
        "g07_identity_sets_unique": True,
        "g07_task_and_source_base_verified": True,
        "input_blobs_sha256_pinned": True,
        "joined_symbol_line_agreement": True,
        "jsx_column_relation_g07_eq_f10_plus_1": True,
    },
    }
    dump(os.path.join(out_dir, "summary.json"), summary)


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
        for path, pin, _task in INPUT_PINS:
            wt = os.path.join(args.repo, path)
            if not os.path.isfile(wt):
                fail("working tree at mailbox commit is missing input %s" % path)
            got = sha256_file(wt)
            if got != pin:
                fail("working-tree input %s hashes to %s, pinned %s"
                     % (path, got, pin))

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    docs = {}
    for path in (INPUT_F10, INPUT_G07):
        with open(extracted[path], "r", encoding="utf-8") as fh:
            try:
                docs[path] = json.load(fh)
            except json.JSONDecodeError as exc:
                fail("%s is not valid JSON: %s" % (path, exc))
    f10 = docs[INPUT_F10]
    g07 = docs[INPUT_G07]

    check_f10(f10)
    g07_index = check_g07(g07)
    joined = build(f10, g07, g07_index)
    emit(args.out_dir, joined, f10, g07)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h07: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
