#!/usr/bin/env python3
"""ZSB-H09 — Web props-flow navigation bundle (exact identity join).

Joins the two accepted navigation bundles

  * ZSB-F12  zcode_docs/artifacts/ZSB-F12/props_index.json
             (component prop definitions + JSX attribute assignment sites)
  * ZSB-G07  zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json
             (component / module / export / route identities)

into ONE props-flow navigation bundle (web_props.json + unmatched.json +
summary.json). Navigation data only: no requiredness, correctness, coverage,
ownership or architecture conclusion is drawn; nothing is inferred that the
producers did not already state.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. Both frozen inputs are extracted from the pinned mailbox commit's blobs
     (never from a mutable working tree) into a task-private mktemp scratch
     dir (removed on exit) and their SHA-256 must equal the frozen pins.
  3. Both inputs parse as JSON and pass structural integrity checks
     (section presence, key rebuild from identity, position uniqueness,
     declared-count reconciliation, F12 reconciliation checks all equal).

Join rules (mechanical; exact identities only, no name-only joins):

  * F12 component  <->  G07 module component record on the exact shared
    component_key (web-relative "<module>::<name>"); the joined record must
    agree on module, name, kind, line, column, exported, returns_jsx,
    used_as_jsx_tag and the JSX use counts, else hard stop.
  * F12 component  <->  G07 ZSB-C03 local export record on the same
    component_key; kind/line/module/name must agree. A component recorded
    non-exported by BOTH producers has no export identity: keyed standalone
    and listed under unmatched (never a fallback).
  * F12 assignment site  <->  G07 JSX element record on the exact element
    position (file, element_line, element_column); bucket, tag and every
    shared field must agree, else hard stop.
  * F12 local site import  <->  G07 ZSB-B22 resolved local binding on the
    exact (consumer module, canonical module, name); the binding's
    canonical_export must equal "web/" + component_key, else hard stop.
    same_file bindings have no import statement by construction.
  * route linkage: every G07 route declaration's linked_component_key must
    normalize to "web/" + a joined component_key (hard stop otherwise);
    sites and components carry the exact route keys of their component.
  * Spread, dynamic and unresolved assignments are preserved verbatim
    (current frozen facts: 0 records each); shorthand and every other
    assignment_kind is preserved verbatim; prop_field_match
    "no_matching_field" sites are preserved verbatim under unmatched.

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh runs are byte-identical.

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

TASK_ID = "ZSB-H09"
GENERATOR = "zcode_docs/tools/ZSB-H09"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H09 source-checks (issue #531 frozen "
    "contract); the ZSB-F12 producer source base 147231777d3e84e2519df8f27f"
    "4166bd506cc8be is an ancestor of this commit and their diff touches no "
    "production Go or Web files, so every recorded position resolves "
    "identically here"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"
F12_SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"

INPUT_PROPS = "zcode_docs/artifacts/ZSB-F12/props_index.json"
INPUT_NAV = "zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json"
INPUT_PINS = [
    (INPUT_PROPS, "f2e46f985591a434048d3c37eecf90508e9b954085abf9393883ec9d579308d2", "ZSB-F12"),
    (INPUT_NAV, "9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1", "ZSB-G07"),
]

WEB_PREFIX = "web/"

SITE_SECTIONS = (
    "local_assignment_sites",
    "intrinsic_sites",
    "external_sites",
    "unresolved_tag_sites",
    "dynamic_tag_sites",
)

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
    scratch = tempfile.mkdtemp(prefix="zsb-h09-inputs-")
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
# Gate step 3: structural integrity of both inputs (from frozen bytes only)
# ---------------------------------------------------------------------------

def check_f12(doc):
    for section in SITE_SECTIONS:
        if not isinstance(doc.get(section), list):
            fail("ZSB-F12 malformed: missing/invalid section %r" % section)
    if not isinstance(doc.get("meta"), dict) or not isinstance(
        doc.get("reconciliation"), dict
    ):
        fail("ZSB-F12 malformed: missing meta/reconciliation")
    if doc["meta"].get("task_id") != "ZSB-F12":
        fail("ZSB-F12 malformed: meta.task_id != ZSB-F12")

    components = {}
    for rec in doc["components"]:
        for f in ("component_key", "module", "name", "kind"):
            if not isinstance(rec.get(f), str) or not rec[f]:
                fail("ZSB-F12 component %r: bad %s" % (rec.get("component_key"), f))
        if rec["component_key"] != "%s::%s" % (rec["module"], rec["name"]):
            fail(
                "ZSB-F12 component_key %r does not rebuild from module::name"
                % rec["component_key"]
            )
        for f in ("line", "column"):
            if not is_int(rec.get(f)) or rec[f] < 1:
                fail("ZSB-F12 component %r: bad %s" % (rec["component_key"], f))
        for f in ("exported", "returns_jsx", "used_as_jsx_tag"):
            if not isinstance(rec.get(f), bool):
                fail("ZSB-F12 component %r: bad %s" % (rec["component_key"], f))
        props = rec.get("props")
        if not isinstance(props, dict):
            fail("ZSB-F12 component %r: missing props" % rec["component_key"])
        if not isinstance(props.get("fields"), list):
            fail("ZSB-F12 component %r: bad props.fields" % rec["component_key"])
        for fld in props["fields"]:
            if not isinstance(fld.get("name"), str) or not fld["name"]:
                fail("ZSB-F12 component %r: bad field name" % rec["component_key"])
            if not isinstance(fld.get("optional"), bool):
                fail("ZSB-F12 component %r: field %s bad optional"
                     % (rec["component_key"], fld["name"]))
            da = fld.get("declared_at")
            if not isinstance(da, dict) or not isinstance(da.get("file"), str):
                fail("ZSB-F12 component %r: field %s bad declared_at"
                     % (rec["component_key"], fld["name"]))
            for f in ("line", "column"):
                if not is_int(da.get(f)) or da[f] < 1:
                    fail("ZSB-F12 component %r: field %s bad declared_at.%s"
                         % (rec["component_key"], fld["name"], f))
        da = props.get("props_type_declared_at")
        if da is not None and (
            not isinstance(da, dict) or not isinstance(da.get("file"), str)
            or not is_int(da.get("line")) or not is_int(da.get("column"))
        ):
            fail("ZSB-F12 component %r: bad props_type_declared_at"
                 % rec["component_key"])
        ident = (rec["module"], rec["name"], rec["line"], rec["column"])
        if ident in components:
            fail("ZSB-F12 duplicate component identity: %r" % (ident,))
        components[rec["component_key"]] = rec

    site_keys = {}
    for section in SITE_SECTIONS:
        for s in doc[section]:
            for f in ("file", "bucket"):
                if not isinstance(s.get(f), str) or not s[f]:
                    fail("ZSB-F12 %s %r: bad %s" % (section, s.get("file"), f))
            for f in ("line", "column", "element_line", "element_column"):
                if not is_int(s.get(f)) or s[f] < 1:
                    fail("ZSB-F12 %s %s:%s:%s: bad %s"
                         % (section, s["file"], s.get("line"), s.get("column"), f))
            if s["bucket"] != section.replace("_sites", "").replace(
                "local_assignment", "local"
            ).replace("unresolved_tag", "unresolved").replace("dynamic_tag", "dynamic"):
                fail("ZSB-F12 %s %s:%s:%s: bucket %r disagrees with section"
                     % (section, s["file"], s["line"], s["column"], s["bucket"]))
            k = (s["file"], s["line"], s["column"])
            if k in site_keys:
                fail("ZSB-F12 duplicate site position %r (%s and %s)"
                     % (k, site_keys[k], section))
            site_keys[k] = section

    for s in doc["local_assignment_sites"]:
        ck = s.get("component_key")
        if ck not in components:
            fail("ZSB-F12 local site %s:%s:%s: unknown component_key %r"
                 % (s["file"], s["line"], s["column"], ck))
        comp = components[ck]
        if (s.get("canonical_module"), s.get("canonical_name")) != (
            comp["module"], comp["name"]
        ):
            fail("ZSB-F12 local site %s:%s:%s: canonical identity disagrees "
                 "with component record" % (s["file"], s["line"], s["column"]))
        if s.get("binding") not in ("direct_import", "reexport_import", "same_file"):
            fail("ZSB-F12 local site %s:%s:%s: bad binding %r"
                 % (s["file"], s["line"], s["column"], s.get("binding")))
        if s["binding"] != "same_file" and not (
            isinstance(s.get("import_module_specifier"), str)
            and isinstance(s.get("import_resolved_module"), str)
        ):
            fail("ZSB-F12 local site %s:%s:%s: import fields required for %s"
                 % (s["file"], s["line"], s["column"], s["binding"]))

    counts = doc["meta"].get("counts") or {}
    by_bucket = counts.get("assignment_sites_by_bucket") or {}
    expect = {
        "local": len(doc["local_assignment_sites"]),
        "intrinsic": len(doc["intrinsic_sites"]),
        "external": len(doc["external_sites"]),
        "unresolved_tag": len(doc["unresolved_tag_sites"]),
        "dynamic_tag": len(doc["dynamic_tag_sites"]),
    }
    for bucket, n in expect.items():
        got = (by_bucket.get(bucket) or {}).get("count")
        if got != n:
            fail("ZSB-F12 counts.assignment_sites_by_bucket.%s.count is %r, "
                 "section holds %d" % (bucket, got, n))
    if counts.get("assignment_sites_total") != sum(expect.values()):
        fail("ZSB-F12 counts.assignment_sites_total does not reconcile")
    if counts.get("local_components") != len(doc["components"]):
        fail("ZSB-F12 counts.local_components does not reconcile")
    if counts.get("components_exported") != sum(
        1 for c in doc["components"] if c["exported"]
    ):
        fail("ZSB-F12 counts.components_exported does not reconcile")
    if counts.get("components_file_local") != sum(
        1 for c in doc["components"] if not c["exported"]
    ):
        fail("ZSB-F12 counts.components_file_local does not reconcile")
    fields = [f for c in doc["components"] for f in c["props"]["fields"]]
    if counts.get("prop_fields_total") != len(fields):
        fail("ZSB-F12 counts.prop_fields_total does not reconcile")
    if counts.get("prop_fields_optional") != sum(
        1 for f in fields if f["optional"]
    ):
        fail("ZSB-F12 counts.prop_fields_optional does not reconcile")
    if counts.get("local_assignment_sites_matching_prop_field") != sum(
        1 for s in doc["local_assignment_sites"]
        if s.get("prop_field_match") == "field"
    ):
        fail("ZSB-F12 counts.local_assignment_sites_matching_prop_field does "
             "not reconcile")
    if counts.get("local_assignment_sites_without_matching_field") != sum(
        1 for s in doc["local_assignment_sites"]
        if s.get("prop_field_match") == "no_matching_field"
    ):
        fail("ZSB-F12 counts.local_assignment_sites_without_matching_field "
             "does not reconcile")
    for chk in doc["reconciliation"].get("checks") or []:
        if chk.get("equal") is not True:
            fail("ZSB-F12 reconciliation check %r not equal" % chk.get("check"))


def check_g07(doc):
    for section in ("external_packages", "meta", "modules", "unmatched"):
        if not isinstance(doc.get(section), (dict, list)):
            fail("ZSB-G07 malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-G07":
        fail("ZSB-G07 malformed: meta.task_id != ZSB-G07")
    if not isinstance(doc["modules"], list):
        fail("ZSB-G07 malformed: modules is not a list")

    paths = set()
    component_keys = {}
    element_ids = {}
    route_keys = {}
    export_keys = {}
    b22_binding_keys = {}
    for m in doc["modules"]:
        path = m.get("path")
        if not isinstance(path, str) or not path.startswith(WEB_PREFIX):
            fail("ZSB-G07 module with bad path %r" % path)
        if path in paths:
            fail("ZSB-G07 duplicate module path %r" % path)
        paths.add(path)
        for c in m.get("components") or []:
            ck = c.get("component_key")
            if ck != "%s::%s" % (c.get("module"), c.get("name")):
                fail("ZSB-G07 component_key %r does not rebuild" % ck)
            if ck in component_keys:
                fail("ZSB-G07 duplicate component_key %r" % ck)
            component_keys[ck] = c
        jsx = m.get("jsx_sites") or {}
        for bucket in ("local", "intrinsic", "external"):
            for r in jsx.get(bucket) or []:
                eid = (r.get("file"), r.get("line"), r.get("column"))
                if eid in element_ids:
                    fail("ZSB-G07 duplicate JSX element position %r" % (eid,))
                element_ids[eid] = (bucket, r)
        for r in (m.get("router") or {}).get("route_declarations") or []:
            rk = r.get("route_key")
            if not isinstance(rk, str) or not rk:
                fail("ZSB-G07 route with bad route_key %r" % rk)
            if rk in route_keys:
                fail("ZSB-G07 duplicate route_key %r" % rk)
            route_keys[rk] = r
        exports = (m.get("exports") or {})
        for section in ("local", "reexports"):
            for e in exports.get(section) or []:
                ek = e.get("export_key")
                if not isinstance(ek, str) or not ek:
                    fail("ZSB-G07 export with bad export_key %r" % ek)
                if ek in export_keys:
                    fail("ZSB-G07 duplicate export_key %r" % ek)
                export_keys[ek] = e
        for imp in (m.get("imports") or {}).get("local") or []:
            for b in imp.get("bindings") or []:
                bk = (imp.get("file"), b.get("canonical_module"),
                      b.get("canonical_name"))
                if bk in b22_binding_keys:
                    fail("ZSB-G07 duplicate B22 binding identity %r" % (bk,))
                b22_binding_keys[bk] = b


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def site_key(s):
    return "%s:%d:%d" % (s["file"], s["line"], s["column"])


def element_key(s):
    return "%s:%d:%d" % (s["file"], s["element_line"], s["element_column"])


def norm(web_relative):
    return WEB_PREFIX + web_relative


def build(f12, g07):
    # --- indexes over G07 ---------------------------------------------------
    g07_components = {}
    for m in g07["modules"]:
        for c in m["components"]:
            g07_components[c["component_key"]] = c
    g07_not_exported = {
        u["component_key"]: u
        for u in g07["unmatched"].get("e13_components_not_exported") or []
    }
    g07_elements = {}
    for m in g07["modules"]:
        for bucket in ("local", "intrinsic", "external"):
            for r in (m.get("jsx_sites") or {}).get(bucket) or []:
                g07_elements[(r["file"], r["line"], r["column"])] = (bucket, r)
    g07_exports_local = {}
    for m in g07["modules"]:
        for e in (m.get("exports") or {}).get("local") or []:
            g07_exports_local[e["canonical_key"]] = e
    g07_routes_by_component = {}
    for m in g07["modules"]:
        for r in (m.get("router") or {}).get("route_declarations") or []:
            g07_routes_by_component.setdefault(
                r["linked_component_key"], []
            ).append(r)
    b22_bindings = {}
    for m in g07["modules"]:
        for imp in (m.get("imports") or {}).get("local") or []:
            for b in imp.get("bindings") or []:
                b22_bindings[
                    (imp["file"], b["canonical_module"], b["canonical_name"])
                ] = b
    c03_external_names = {}
    for r in (g07.get("external_packages") or {}).get(
        "c03_external_imports"
    ) or []:
        names = c03_external_names.setdefault(r["module"], {})
        names.setdefault(r["specifier"], set()).update(r["names"])

    f12_components = {c["component_key"]: c for c in f12["components"]}

    agreements = {}

    def agree(check, ok, detail):
        agreements.setdefault(check, {"agreements": 0, "disagreements": 0})
        if ok:
            agreements[check]["agreements"] += 1
        else:
            agreements[check]["disagreements"] += 1
            fail("identity disagreement at %s: %s" % (check, detail))

    def route_ref(r):
        return {
            "route_key": r["route_key"],
            "module": r["module"],
            "line": r["line"],
            "column": r["column"],
            "path": r["path"],
            "path_kind": r["path_kind"],
            "index": r["index"],
            "parent_route_key": r["parent_route_key"],
            "route_table": r["route_table"],
            "element_component_key": r["element"]["component_module"]
            + "::" + r["element"]["component"],
            "element_component_declaration": r["element"][
                "component_declaration"
            ],
        }

    routes_by_ck = {}
    for linked, routes in sorted(g07_routes_by_component.items()):
        for r in routes:
            if not linked.startswith(WEB_PREFIX):
                fail("route %s linked_component_key %r is not web/-normalized"
                     % (r["route_key"], linked))
            ck = linked[len(WEB_PREFIX):]
            if ck not in f12_components or ck not in g07_components:
                fail("route %s links unknown component identity %r"
                     % (r["route_key"], linked))
            routes_by_ck.setdefault(ck, []).append(route_ref(r))
    for ck in routes_by_ck:
        routes_by_ck[ck].sort(key=lambda r: r["route_key"])

    # --- component join -----------------------------------------------------
    unmatched_f12_comp = []
    unmatched_g07_comp = []
    unmatched_export = []
    components_out = {}
    for ck in sorted(f12_components):
        c = f12_components[ck]
        g = g07_components.get(ck)
        if g is None:
            unmatched_f12_comp.append(
                {
                    "component_key": ck,
                    "sources": ["ZSB-F12"],
                    "evidence": (
                        "no ZSB-G07 module component record at component_key "
                        "%s (exact identity join failed; never a name "
                        "fallback)" % ck
                    ),
                }
            )
            continue
        agree(
            "component_identity",
            (c["module"], c["name"], c["kind"], c["line"], c["column"],
             c["exported"], c["returns_jsx"], c["used_as_jsx_tag"],
             c["jsx_element_use_count"], g["jsx_tag_use_count"])
            == (g["module"], g["name"], g["kind"], g["line"], g["column"],
                g["exported"], g["returns_jsx"], g["used_as_jsx_tag"],
                c["jsx_element_use_count"], g["jsx_tag_use_count"]),
            "F12 %s vs G07 %s" % (ck, ck),
        )
        e = g07_exports_local.get(ck)
        export_identity = None
        if e is not None:
            agree(
                "export_identity",
                (e["kind"], e["line"], e["module"], e["name"])
                == (c["kind"], c["line"], c["module"], c["name"]),
                "F12 %s vs C03 export %s" % (ck, e["export_key"]),
            )
            jb = e.get("joined_b23_named_declaration") or {}
            agree(
                "export_b23_declaration",
                jb.get("line") == c["line"] and jb.get("kind") == c["kind"],
                "F12 %s vs B23 %s" % (ck, jb),
            )
            export_identity = {
                "status": "joined_c03_local_export",
                "export_key": e["export_key"],
                "declaration": e["declaration"],
                "kind": e["kind"],
                "line": e["line"],
                "joined_b23_named_declaration": jb,
            }
        else:
            if c["exported"] or g["exported"]:
                fail("component %s has no C03 local export record but is "
                     "exported in an input" % ck)
            export_identity = {
                "status": "no_c03_local_export_record",
                "exported": False,
                "evidence": (
                    "recorded non-exported by both producers (ZSB-F12 "
                    "exported=false, ZSB-G07 joined_c03_local_export=false); "
                    "also listed under ZSB-G07 "
                    "unmatched.e13_components_not_exported=%s and preserved "
                    "in ZSB-H09 unmatched; never a name fallback"
                    % (ck in g07_not_exported)
                ),
            }
            unmatched_export.append(
                {
                    "component_key": ck,
                    "normalized_key": g["normalized_key"],
                    "sources": ["ZSB-F12", "ZSB-G07"],
                    "record_keys": {
                        "zsb_f12": ck,
                        "zsb_g07_component": ck,
                        "zsb_g07_export": None,
                    },
                    "classification": {
                        "zsb_f12_exported": c["exported"],
                        "zsb_g07_exported": g["exported"],
                        "zsb_g07_joined_c03_local_export": g[
                            "joined_c03_local_export"
                        ],
                        "zsb_g07_e13_components_not_exported": ck
                        in g07_not_exported,
                    },
                    "evidence": (
                        "no ZSB-C03 local export record: both producers "
                        "record the component as file-local (never exported); "
                        "keyed standalone with component+module identity only"
                    ),
                }
            )
        components_out[ck] = {
            "canonical": {
                "module": c["module"],
                "name": c["name"],
                "kind": c["kind"],
                "position": {"line": c["line"], "column": c["column"]},
                "exported": c["exported"],
                "normalized_module": norm(c["module"]),
                "normalized_key": norm(ck),
            },
            "sources": ["ZSB-F12", "ZSB-G07"],
            "record_keys": {
                "zsb_f12": ck,
                "zsb_g07_component": ck,
                "zsb_g07_export": (
                    export_identity["export_key"]
                    if export_identity["status"] == "joined_c03_local_export"
                    else None
                ),
            },
            "identity_agreement": {
                "module": True, "name": True, "kind": True,
                "position": True, "exported": True, "returns_jsx": True,
                "used_as_jsx_tag": True,
                "jsx_use_count": (
                    c["jsx_element_use_count"] == g["jsx_tag_use_count"]
                ),
            },
            "props": c["props"],
            "g07_navigation": {
                "joined_c03_local_export": g["joined_c03_local_export"],
                "jsx_tag_use_count": g["jsx_tag_use_count"],
                "consumer_count": len(g.get("consumers") or []),
            },
            "export_identity": export_identity,
            "routes": routes_by_ck.get(ck, []),
        }

    for ck in sorted(g07_components):
        if ck not in f12_components:
            unmatched_g07_comp.append(
                {
                    "component_key": ck,
                    "normalized_key": g07_components[ck]["normalized_key"],
                    "sources": ["ZSB-G07"],
                    "evidence": (
                        "no ZSB-F12 component record at component_key %s "
                        "(exact identity join failed; never a name fallback)"
                        % ck
                    ),
                }
            )

    # --- assignment site joins ---------------------------------------------
    local_fields = {
        "tag": None, "tag_kind": None, "self_closing": None, "scope": None,
        "consumer_component": None, "binding": None, "canonical_module": None,
        "canonical_name": None, "import_module_specifier": None,
        "import_resolved_module": None,
    }
    intrinsic_fields = {
        "tag": None, "tag_kind": None, "self_closing": None, "scope": None,
        "consumer_component": None,
    }
    external_fields = dict(intrinsic_fields)
    external_fields["external_module"] = None
    external_fields["external_declaration"] = None
    field_matrix = {
        "local": local_fields,
        "intrinsic": intrinsic_fields,
        "external": external_fields,
    }
    bucket_of_section = {
        "local_assignment_sites": "local",
        "intrinsic_sites": "intrinsic",
        "external_sites": "external",
    }

    sites_out = {"local": {}, "intrinsic": {}, "external": {}}
    unmatched_sites = []
    unmatched_no_field = []
    unmatched_external_base = []
    sites_by_component = {ck: [] for ck in components_out}

    def join_element(section, s):
        bucket = bucket_of_section[section]
        eid = (s["file"], s["element_line"], s["element_column"])
        hit = g07_elements.get(eid)
        if hit is None:
            unmatched_sites.append(
                {
                    "site_key": site_key(s),
                    "bucket": s["bucket"],
                    "element_key": element_key(s),
                    "evidence": (
                        "no ZSB-G07 JSX element record at element position "
                        "%s (exact join failed; never a position fallback)"
                        % element_key(s)
                    ),
                }
            )
            return None
        ebucket, r = hit
        agree(
            "element_bucket",
            ebucket == s["bucket"],
            "site %s in bucket %s, element record in %s"
            % (site_key(s), s["bucket"], ebucket),
        )
        agree(
            "element_tag",
            r["tag"] == s["tag"],
            "site %s tag %r vs element record tag %r"
            % (site_key(s), s["tag"], r["tag"]),
        )
        for f in field_matrix[bucket]:
            agree(
                "element_field_%s" % f,
                r.get(f) == s.get(f),
                "site %s field %s: %r vs %r" % (site_key(s), f, s.get(f), r.get(f)),
            )
        return {
            "element_key": element_key(s),
            "bucket": ebucket,
            "producer": "ZSB-E13",
            "alias_chain": r.get("alias_chain"),
        }

    def consumer_join(s):
        if s.get("consumer_component") is None:
            return None
        ck = "%s::%s" % (
            s["consumer_component_module"], s["consumer_component"]
        )
        if ck not in components_out:
            fail("site %s consumer %r is not a joined component identity"
                 % (site_key(s), ck))
        return {"component_key": ck, "normalized_key": norm(ck)}

    for s in sorted(f12["local_assignment_sites"], key=site_key):
        ck = s["component_key"]
        comp = components_out.get(ck)
        if comp is None:
            fail("local site %s targets non-joined component %r"
                 % (site_key(s), ck))
        el = join_element("local_assignment_sites", s)
        import_binding = None
        if s["binding"] == "same_file":
            import_binding = {
                "binding": "same_file",
                "canonical_export": norm(ck),
                "evidence": (
                    "same-file usage has no import statement by construction; "
                    "canonical_export derived from the joined component_key, "
                    "not from a B22 record"
                ),
            }
        else:
            bk = (norm(s["file"]), norm(s["canonical_module"]),
                  s["canonical_name"])
            b = b22_bindings.get(bk)
            if b is None:
                fail("local site %s has no exact B22 binding at %r"
                     % (site_key(s), bk))
            agree(
                "b22_canonical_export",
                b["canonical_export"] == norm(ck),
                "site %s binding canonical_export %r vs %r"
                % (site_key(s), b["canonical_export"], norm(ck)),
            )
            import_binding = {
                "binding": s["binding"],
                "canonical_export": b["canonical_export"],
                "import_module_specifier": s["import_module_specifier"],
                "import_resolved_module": s["import_resolved_module"],
            }
        entry = {
            "site_key": site_key(s),
            "bucket": s["bucket"],
            "f12_site": s,
            "joins": {
                "element": el,
                "component": {
                    "component_key": ck,
                    "normalized_key": norm(ck),
                    "canonical_module": s["canonical_module"],
                    "canonical_name": s["canonical_name"],
                },
                "export": comp["export_identity"],
                "import_binding": import_binding,
                "routes": comp["routes"],
                "consumer": consumer_join(s),
            },
        }
        sites_out["local"][site_key(s)] = entry
        sites_by_component[ck].append(site_key(s))
        if s.get("prop_field_match") == "no_matching_field":
            unmatched_no_field.append(
                {
                    "site_key": site_key(s),
                    "component_key": ck,
                    "attribute": s["attribute"],
                    "prop_field": s.get("prop_field"),
                    "prop_field_match": s["prop_field_match"],
                    "evidence": (
                        "ZSB-F12 prop_field_match=no_matching_field preserved "
                        "verbatim: the attribute has no matching prop field in "
                        "the target component's recorded props; no inference "
                        "is made about its runtime semantics"
                    ),
                }
            )

    for s in sorted(f12["intrinsic_sites"], key=site_key):
        el = join_element("intrinsic_sites", s)
        sites_out["intrinsic"][site_key(s)] = {
            "site_key": site_key(s),
            "bucket": s["bucket"],
            "f12_site": s,
            "joins": {
                "element": el,
                "component": None,
                "export": None,
                "import_binding": None,
                "routes": [],
                "consumer": consumer_join(s),
                "classification": (
                    "intrinsic element: no component/export identity by "
                    "ZSB-F12 bucket definition; preserved verbatim"
                ),
            },
        }

    for s in sorted(f12["external_sites"], key=site_key):
        el = join_element("external_sites", s)
        base = s["tag"].split(".")[0]
        imports = []
        for specifier, names in sorted(
            (c03_external_names.get(s["file"]) or {}).items()
        ):
            if base in names:
                imports.append({"specifier": specifier, "name": base})
        external_identity = {
            "external_module": s["external_module"],
            "external_declaration": s["external_declaration"],
            "tag_base_name": base,
            "c03_external_imports": imports,
        }
        if not imports:
            unmatched_external_base.append(
                {
                    "site_key": site_key(s),
                    "tag": s["tag"],
                    "tag_base_name": base,
                    "external_module": s["external_module"],
                    "evidence": (
                        "tag base name %r has no ZSB-C03 external import "
                        "record in %s: the joined element record and the "
                        "ZSB-F12 external identity stand alone; no inference "
                        "is made about the symbol's origin" % (base, s["file"])
                    ),
                }
            )
        sites_out["external"][site_key(s)] = {
            "site_key": site_key(s),
            "bucket": s["bucket"],
            "f12_site": s,
            "joins": {
                "element": el,
                "component": None,
                "export": None,
                "import_binding": None,
                "routes": [],
                "consumer": consumer_join(s),
                "external_identity": external_identity,
                "classification": (
                    "external element: no local component/export identity by "
                    "ZSB-F12 bucket definition; preserved verbatim"
                ),
            },
        }

    for ck in components_out:
        components_out[ck]["assignment_site_keys"] = sorted(
            sites_by_component[ck]
        )

    unmatched = {
        "components_without_g07_component_record": {
            "count": len(unmatched_f12_comp), "items": unmatched_f12_comp},
        "g07_components_without_f12_component_record": {
            "count": len(unmatched_g07_comp), "items": unmatched_g07_comp},
        "assignment_sites_without_g07_element_record": {
            "count": len(unmatched_sites), "items": unmatched_sites},
        "components_without_c03_local_export_record": {
            "count": len(unmatched_export), "items": unmatched_export},
        "local_assignment_sites_without_matching_prop_field": {
            "count": len(unmatched_no_field), "items": unmatched_no_field},
        "external_tag_base_names_without_c03_external_import": {
            "count": len(unmatched_external_base),
            "items": unmatched_external_base},
        "spread_attribute_sites": {
            "count": sum(
                1 for sec in SITE_SECTIONS for s in f12[sec]
                if s.get("assignment_kind") == "spread"
            ),
            "items": [
                {"site_key": site_key(s), "f12_site": s}
                for sec in SITE_SECTIONS
                for s in sorted(f12[sec], key=site_key)
                if s.get("assignment_kind") == "spread"
            ],
            "evidence": (
                "spread attribute assignments are preserved verbatim from "
                "ZSB-F12 assignment_kind; the frozen input records 0 "
                "(reconciliation check spread_sites=0); no requiredness or "
                "correctness is inferred for any preserved class"
            ),
        },
        "unresolved_tag_sites": {
            "count": len(f12["unresolved_tag_sites"]),
            "items": f12["unresolved_tag_sites"],
            "evidence": (
                "unresolved JSX tag sites preserved verbatim from ZSB-F12; "
                "the frozen input records 0"
            ),
        },
        "dynamic_tag_sites": {
            "count": len(f12["dynamic_tag_sites"]),
            "items": f12["dynamic_tag_sites"],
            "evidence": (
                "dynamic JSX tag sites preserved verbatim from ZSB-F12; the "
                "frozen input records 0"
            ),
        },
    }

    return components_out, sites_out, unmatched, agreements


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(f12, g07):
    f12m = f12["meta"]
    g07m = g07["meta"]
    return [
        {
            "task_id": "ZSB-F12",
            "artifact_path": INPUT_PROPS,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": f12m.get("generator"),
            "producer_declared_source_base": f12m["source_base_commit"],
            "producer_mailbox_base": f12m["mailbox_base_commit"],
            "producer_facts": {
                "typescript_version": f12m["typescript_version"],
                "tsconfig_used": f12m["tsconfig_used"],
                "jsx_option": f12m["jsx_option"],
                "path_convention": f12m["path_convention"],
            },
        },
        {
            "task_id": "ZSB-G07",
            "artifact_path": INPUT_NAV,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer_generator": g07m["generator"],
            "producer_declared_source_base": g07m[
                "declared_source_base_commit"
            ],
            "producer_mailbox_base": g07m["mailbox_base_commit"],
        },
    ]


def common_meta(f12, g07):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "runtime": "python3 stdlib only (pure join; no JS build or compilation)",
        "determinism": (
            "output depends only on the frozen input bytes: JSON with all "
            "object keys sorted, arrays sorted by stable site/component/route "
            "keys, indent 2, trailing newline; no timestamps, host paths, "
            "environment data or runtime versions; two fresh runs are "
            "byte-identical"
        ),
        "scope_note": (
            "navigation lookup only; this bundle adds no requiredness, "
            "correctness, completion, coverage, ownership or architecture "
            "conclusion"
        ),
        "inputs": input_meta(f12, g07),
        "identity_model": (
            "site paths are web-relative (web/ is the root) exactly as "
            "declared by ZSB-F12 and the ZSB-G07 web-relative fields "
            "(component_key, canonical_key, module); repo-relative identities "
            "are the ZSB-G07 normalized forms (web/<path>, "
            "web/<module>::<name>); positions are 1-based line and UTF-8 "
            "character column"
        ),
        "join_model": {
            "component_join": (
                "F12 component <-> G07 module component on exact shared "
                "component_key <module>::<name> with full identity agreement "
                "(module, name, kind, line, column, exported, returns_jsx, "
                "used_as_jsx_tag, JSX use counts); any disagreement is a hard "
                "stop"
            ),
            "export_join": (
                "F12 component <-> G07 ZSB-C03 local export record on the "
                "same component_key with kind/line/module/name and "
                "joined_b23_named_declaration agreement; components recorded "
                "non-exported by both producers stay standalone and are "
                "listed under unmatched"
            ),
            "element_join": (
                "F12 assignment site <-> G07 JSX element record on exact "
                "element position (file, element_line, element_column) with "
                "bucket, tag and shared-field agreement; any disagreement is "
                "a hard stop"
            ),
            "import_binding_join": (
                "F12 local site import <-> G07 ZSB-B22 resolved local "
                "binding on exact (consumer module, canonical module, name); "
                "canonical_export must equal web/+component_key; same_file "
                "bindings have no import statement by construction"
            ),
            "route_join": (
                "G07 route declarations join components on exact "
                "linked_component_key == web/+component_key; every route "
                "must link a joined component identity (hard stop otherwise)"
            ),
            "preserved_classes": (
                "spread, dynamic, unresolved, shorthand and "
                "no_matching_field assignments are preserved verbatim; "
                "requiredness/correctness is never inferred"
            ),
            "guessed_joins": "none",
        },
    }


def emit(out_dir, components, sites, unmatched, agreements, f12, g07):
    os.makedirs(out_dir, exist_ok=True)
    meta = common_meta(f12, g07)

    route_total = sum(len(c["routes"]) for c in components.values())
    by_kind = {}
    for s in (
        list(sites["local"].values()) + list(sites["intrinsic"].values())
        + list(sites["external"].values())
    ):
        k = s["f12_site"].get("assignment_kind")
        by_kind[k] = by_kind.get(k, 0) + 1

    doc = dict(meta)
    doc["counts"] = {
        "components_joined": len(components),
        "assignment_sites_joined": (
            len(sites["local"]) + len(sites["intrinsic"])
            + len(sites["external"])
        ),
        "assignment_sites_by_bucket": {
            "local": len(sites["local"]),
            "intrinsic": len(sites["intrinsic"]),
            "external": len(sites["external"]),
        },
        "assignment_sites_by_kind": dict(sorted(by_kind.items())),
        "components_with_export_identity": sum(
            1 for c in components.values()
            if c["export_identity"]["status"] == "joined_c03_local_export"
        ),
        "components_file_local": sum(
            1 for c in components.values()
            if c["export_identity"]["status"] == "no_c03_local_export_record"
        ),
        "components_route_linked": sum(
            1 for c in components.values() if c["routes"]
        ),
        "route_declarations_linked": route_total,
        "identity_agreements": {
            k: v["agreements"] for k, v in sorted(agreements.items())
        },
        "identity_disagreements": {
            k: v["disagreements"] for k, v in sorted(agreements.items())
        },
    }
    doc["components"] = components
    doc["assignment_sites"] = sites["local"]
    doc["intrinsic_sites"] = sites["intrinsic"]
    doc["external_sites"] = sites["external"]
    doc["unresolved_tag_sites"] = f12["unresolved_tag_sites"]
    doc["dynamic_tag_sites"] = f12["dynamic_tag_sites"]
    doc["classifications"] = {
        "spread_attribute_sites": unmatched["spread_attribute_sites"],
        "shorthand_attribute_sites": {
            "count": sum(
                1 for sec in SITE_SECTIONS for s in f12[sec]
                if s.get("assignment_kind") == "shorthand"
            ),
            "site_keys": sorted(
                site_key(s) for sec in SITE_SECTIONS for s in f12[sec]
                if s.get("assignment_kind") == "shorthand"
            ),
            "note": (
                "shorthand attribute assignments preserved verbatim inside "
                "the site records; no value semantics inferred"
            ),
        },
        "f12_diagnostics": {
            "count": len(f12.get("diagnostics") or []),
            "note": "ZSB-F12 diagnostics section preserved as count only",
        },
        "f12_reconciliation_checks_equal": {
            c["check"]: c["equal"] for c in f12["reconciliation"]["checks"]
        },
    }

    um = dict(meta)
    um["counts"] = {
        "unmatched_items_total": sum(
            v["count"] for v in unmatched.values()
        ),
        "by_section": {
            k: v["count"] for k, v in sorted(unmatched.items())
        },
    }
    um["unmatched"] = unmatched

    g07_components_total = sum(
        len(m["components"]) for m in g07["modules"]
    )
    g07_elements_total = sum(
        len(r) for m in g07["modules"]
        for r in [
            (m.get("jsx_sites") or {}).get("local") or [],
            (m.get("jsx_sites") or {}).get("intrinsic") or [],
            (m.get("jsx_sites") or {}).get("external") or [],
        ]
    )
    summary = {
        "meta": meta,
        "input_reconciliation": {
            "zsb_f12": {
                "component_records": len(f12["components"]),
                "component_records_joined": len(components),
                "local_assignment_site_records": len(
                    f12["local_assignment_sites"]
                ),
                "intrinsic_site_records": len(f12["intrinsic_sites"]),
                "external_site_records": len(f12["external_sites"]),
                "unresolved_tag_site_records": len(
                    f12["unresolved_tag_sites"]
                ),
                "dynamic_tag_site_records": len(f12["dynamic_tag_sites"]),
                "prop_field_records": sum(
                    len(c["props"]["fields"]) for c in f12["components"]
                ),
                "dropped_records": 0,
            },
            "zsb_g07": {
                "module_records": len(g07["modules"]),
                "component_records": g07_components_total,
                "component_records_joined": len(components),
                "jsx_element_records": g07_elements_total,
                "jsx_element_records_matched_by_sites": len(
                    set(
                        (s["file"], s["element_line"], s["element_column"])
                        for sec in (
                            "local_assignment_sites", "intrinsic_sites",
                            "external_sites",
                        )
                        for s in f12[sec]
                    )
                ),
                "route_declarations_linked_to_joined_components": sum(
                    len(c["routes"]) for c in components.values()
                ),
                "dropped_records": 0,
            },
            "cross_bundle": {
                "components_joined_exact_identity": len(components),
                "components_with_c03_export_identity": sum(
                    1 for c in components.values()
                    if c["export_identity"]["status"]
                    == "joined_c03_local_export"
                ),
                "components_file_local_no_export_record": sum(
                    1 for c in components.values()
                    if c["export_identity"]["status"]
                    == "no_c03_local_export_record"
                ),
                "local_sites_with_b22_binding": sum(
                    1 for s in sites["local"].values()
                    if s["joins"]["import_binding"]["binding"] != "same_file"
                ),
                "local_sites_same_file": sum(
                    1 for s in sites["local"].values()
                    if s["joins"]["import_binding"]["binding"] == "same_file"
                ),
                "identity_agreements": {
                    k: v["agreements"] for k, v in sorted(agreements.items())
                },
                "identity_disagreements": {
                    k: v["disagreements"]
                    for k, v in sorted(agreements.items())
                },
            },
        },
        "output_counts": doc["counts"],
        "unmatched_counts": um["counts"],
    }

    for name, payload in (
        ("web_props.json", doc),
        ("unmatched.json", um),
        ("summary.json", summary),
    ):
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h09"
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
        for path, pin, _task in INPUT_PINS:
            wt = os.path.join(args.repo, path)
            if not os.path.isfile(wt):
                fail("working tree at mailbox commit is missing input %s" % path)
            got = sha256_file(wt)
            if got != pin:
                fail(
                    "working-tree input %s hashes to %s, pinned %s"
                    % (path, got, pin)
                )

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    with open(extracted[INPUT_PROPS], "r", encoding="utf-8") as fh:
        try:
            f12 = json.load(fh)
        except json.JSONDecodeError as exc:
            fail("ZSB-F12 input is not valid JSON: %s" % exc)
    with open(extracted[INPUT_NAV], "r", encoding="utf-8") as fh:
        try:
            g07 = json.load(fh)
        except json.JSONDecodeError as exc:
            fail("ZSB-G07 input is not valid JSON: %s" % exc)

    check_f12(f12)
    check_g07(g07)

    components, sites, unmatched, agreements = build(f12, g07)
    emit(args.out_dir, components, sites, unmatched, agreements, f12, g07)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h09: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
