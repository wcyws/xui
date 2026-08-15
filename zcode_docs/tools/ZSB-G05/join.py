#!/usr/bin/env python3
"""ZSB-G05 join: attach ZSB-E06..E10 runtime-facet records to the exact
ZSB-F13 callable dossiers.

Pure python3-stdlib join over:
  * the frozen accepted input artifacts (extracted and hash-verified by
    run.sh from the pinned mailbox commit ca797b8), and
  * extents.json produced by astscan.go (Go stdlib go/parser) over the frozen
    production Go scope at 64499df.

Join model (no name-only or guessed joins anywhere):
  A. identity + declaration-position agreement (ZSB-E06 signatures of kind
     func/method, ZSB-E09 resolved_calls enclosing_function): the producer's
     canonical identity (package path + bare receiver + name + kind) must be
     a ZSB-F13 callable key, and the declared position must equal BOTH the
     F13 declaration position and the astscan name position exactly.
  B. identity + containment (ZSB-E07 all lists, ZSB-E08 func/method-enclosed
     records, ZSB-E09 resolved_calls, ZSB-E10 func/method-enclosed records):
     canonical identity must be an F13 callable key AND the record's site
     position must lie inside that exact callable's astscan extent.
  C. containment only (ZSB-E06 constructor_calls/value_sites, ZSB-E09
     unresolved_candidates): the site must be contained in exactly ONE
     top-level func/method extent (top-level declarations never overlap), and
     that extent's callable must be an F13 registry key; the identity is
     derived from the containment, never guessed from a name.
  D. non-callable (producer-declared non-callable enclosings: ZSB-E06
     interface_method signatures, ZSB-E08/E10 type/package-enclosed records):
     verified against astscan type/interface-method/value extents and the
     F13 non-callable declaration registry.

Every record from every producer list is classified EXACTLY once as
callable-attached, non-callable, or unmatched; per-list reconciliation
against the producer's own declared counts is asserted before any output
byte is written. On any provenance/reconciliation failure the join exits
non-zero and writes nothing.
"""

import argparse
import hashlib
import json
import sys

TASK_ID = "ZSB-G05"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
MAILBOX_BASE = "ca797b86661a501ec52a2206d69280186d3ec42c"

# The six frozen inputs (issue-pinned sha256; run.sh verifies them at the
# mailbox commit before this join runs).
INPUTS = [
    ("zcode_docs/artifacts/ZSB-F13/callables.json", "0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4", "ZSB-F13"),
    ("zcode_docs/artifacts/ZSB-E06/context-surface.json", "3c73eb8ce03b8ef71803ed2627bffe6f2f12485debc499c9e88d07ef7abef148", "ZSB-E06"),
    ("zcode_docs/artifacts/ZSB-E07/concurrency_index.json", "7c2b1d756e46b365c4e81d232b49ff913c3b62fc68338aa39f99a41498f22c83", "ZSB-E07"),
    ("zcode_docs/artifacts/ZSB-E08/time-index.json", "e1eea80a364f20cff9023ec65583bd0a49634edab13ab627917abe65307c856d", "ZSB-E08"),
    ("zcode_docs/artifacts/ZSB-E09/calls.json", "4ed06f87c8f9c8831a186f1d3f2588ae97088a41cb2b8980b209ff4d14badf13", "ZSB-E09"),
    ("zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json", "ef36e353b16fd8d1acff85186a1ceef70250392387330268acc7e91e6762c4d9", "ZSB-E10"),
]

# Producer list -> meta count key(s) that must equal the list length.
PRODUCER_LIST_COUNTS = {
    "ZSB-E06": {
        "signatures": ("signature_count",),
        "constructor_calls": ("constructor_call_count",),
        "cancel_functions": ("cancel_binding_count", "cancel_call_count"),
        "value_sites": ("value_producer_count", "value_consumer_count"),
    },
    "ZSB-E07": {
        "atomic_calls": ("atomic_call_count",),
        "chan_closes": ("chan_close_count",),
        "chan_makes": ("chan_make_count",),
        "chan_receives": ("chan_receive_count",),
        "chan_sends": ("chan_send_count",),
        "chan_type_sites": ("chan_type_site_count",),
        "goroutines": ("goroutine_resolved_count",),
        "goroutines_dynamic": ("goroutine_dynamic_count",),
        "selects": ("select_statement_count",),
        "sync_calls": ("sync_call_count",),
    },
    "ZSB-E08": {
        "duration_declarations": ("duration_declaration_count",),
        "duration_uses": ("duration_use_count",),
        "time_calls": ("time_call_count",),
        "unresolved": ("unresolved_count",),
    },
    "ZSB-E09": {
        "resolved_calls": ("resolved_call_site_count",),
        "unresolved_candidates": ("unresolved_candidate_count",),
    },
    "ZSB-E10": {
        "codec_sites": ("codec_site_count",),
        "other_encoding_json_calls": ("other_encoding_json_call_count",),
        "raw_message_sites": ("raw_message_site_count",),
    },
}

PRODUCER_DECLARED_BASE = {
    "ZSB-E06": "source_base_commit",
    "ZSB-E07": "source_base_commit",
    "ZSB-E08": "source_base_commit",
    "ZSB-E09": "source_base_commit",
    "ZSB-E10": "source_base_commit",
}


def fail(msg):
    print(f"zsb-g05: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def load_json(path):
    try:
        with open(path, "r", encoding="utf-8") as fh:
            return json.load(fh)
    except Exception as exc:  # malformed / missing input: stop, write nothing
        fail(f"cannot parse {path}: {exc}")


def canon(obj):
    return json.dumps(obj, sort_keys=True)


def contained(site, holder):
    ext = holder["extent"]
    start = (ext["start_line"], ext["start_column"])
    end = (ext["end_line"], ext["end_column"])
    s = (site[1], site[2])
    return start <= s <= end and site[0] == holder.get("_file")


def main():
    ap = argparse.ArgumentParser(description="ZSB-G05 callable runtime-facet join")
    ap.add_argument("--inputs-root", required=True, help="dir holding the hash-verified frozen input artifacts")
    ap.add_argument("--extents", required=True, help="astscan extents.json for the frozen source base")
    ap.add_argument("--scope-check", required=True, help="run.sh scope-verification facts (json)")
    ap.add_argument("--out-dir", required=True)
    args = ap.parse_args()

    # ---------------- load inputs ----------------
    docs = {}
    for rel, _sha, _tid in INPUTS:
        docs[rel] = load_json(f"{args.inputs_root}/{rel}")
    f13 = docs["zcode_docs/artifacts/ZSB-F13/callables.json"]
    e06 = docs["zcode_docs/artifacts/ZSB-E06/context-surface.json"]
    e07 = docs["zcode_docs/artifacts/ZSB-E07/concurrency_index.json"]
    e08 = docs["zcode_docs/artifacts/ZSB-E08/time-index.json"]
    e09 = docs["zcode_docs/artifacts/ZSB-E09/calls.json"]
    e10 = docs["zcode_docs/artifacts/ZSB-E10/json_codec_type_flow.json"]
    extents = load_json(args.extents)
    scope = load_json(args.scope_check)

    # ---------------- registry (F13) ----------------
    registry = {}  # key -> declaration position
    for key, rec in f13["callables"].items():
        decl = rec["declaration"]
        registry[key] = (decl["file"], decl["line"], decl["column"])
    f13_non_callable_type_keys = {
        k for k in f13["non_callable_declarations"] if k.endswith(":type")
    }

    # ---------------- astscan indices ----------------
    funcs_by_key = {}
    funcs_by_file = {}
    for rec in extents["func_and_method_decls"]:
        key = f"{rec['import_path']}:{rec['receiver']}:{rec['name']}:{rec['decl_kind']}"
        if key in funcs_by_key:
            fail(f"duplicate astscan callable key {key}")
        rec = dict(rec)
        rec["_file"] = rec["file"]
        funcs_by_key[key] = rec
        funcs_by_file.setdefault(rec["file"], []).append(rec)

    types_by_key = {}
    for rec in extents["type_decls"]:
        key = f"{rec['import_path']}::{rec['name']}:type"
        if key in types_by_key:
            fail(f"duplicate astscan type key {key}")
        rec = dict(rec)
        rec["_file"] = rec["file"]
        types_by_key[key] = rec

    values_by_file = {}
    for rec in extents["value_decls"]:
        rec = dict(rec)
        rec["_file"] = rec["file"]
        values_by_file.setdefault(rec["file"], []).append(rec)

    iface_methods_by_pos = {}
    for rec in extents["interface_methods"]:
        pk = (rec["file"], rec["name_line"], rec["name_column"])
        if pk in iface_methods_by_pos:
            fail(f"duplicate astscan interface method position {pk}")
        iface_methods_by_pos[pk] = rec

    # Registry <-> astscan exact agreement (both directions).
    if len(funcs_by_key) != len(registry):
        fail(f"astscan func/method decl count {len(funcs_by_key)} != F13 callable universe {len(registry)}")
    for key, rec in funcs_by_key.items():
        if key not in registry:
            fail(f"astscan callable {key} not in F13 registry")
        scan_pos = (rec["file"], rec["name_line"], rec["name_column"])
        if scan_pos != registry[key]:
            fail(f"position disagreement for {key}: astscan {scan_pos} vs F13 {registry[key]}")
    for key in registry:
        if key not in funcs_by_key:
            fail(f"F13 callable {key} not found by astscan at the frozen source base")

    # Scope facts must match the values run.sh verified against the git
    # object store at the frozen base (defense in depth for gate-test clones).
    if scope["prod_go_file_count"] != extents["meta"]["prod_go_file_count"]:
        fail("scope-check prod file count disagrees with astscan")
    if scope["prod_go_files_sha256"] != extents["meta"]["prod_go_files_sha256"]:
        fail("scope-check prod digest disagrees with astscan")

    # ---------------- classification state ----------------
    facets = {}  # callable key -> producer -> list -> [records]
    non_callable = []
    unmatched = []
    per_list = {}

    def attach(key, producer, list_name, record):
        facets.setdefault(key, {}).setdefault(producer, {}).setdefault(list_name, []).append(record)

    def site_sort_key(list_name, record):
        p = extract_site(list_name, record)
        return (p[0], p[1], p[2], canon(record))

    def extract_site(list_name, record):
        if list_name == "signatures":
            return (record["declaration_file"], record["declaration_line"], record["declaration_column"])
        if list_name in ("atomic_calls", "chan_closes", "chan_makes", "chan_receives", "chan_sends",
                         "chan_type_sites", "goroutines", "goroutines_dynamic", "selects", "sync_calls"):
            pos = record["position"]
            return (pos["file"], pos["line"], pos["column"])
        return (record["file"], record["line"], record["column"])

    def find_containing_funcs(site):
        out = [r for r in funcs_by_file.get(site[0], []) if contained(site, r)]
        return out

    def find_containing_type(site):
        for r in types_by_key.values():
            if r["file"] == site[0] and contained(site, r):
                return r
        return None

    def find_containing_value(site):
        for r in values_by_file.get(site[0], []):
            if contained(site, r):
                return r
        return None

    def record_provenance(producer):
        rel = next(r for r, _s, t in INPUTS if t == producer)
        sha = next(s for r, s, t in INPUTS if t == producer)
        base = docs[rel]["meta"][PRODUCER_DECLARED_BASE[producer]]
        return {
            "artifact_path": rel,
            "artifact_sha256": sha,
            "producer_task_id": producer,
            "producer_declared_source_base_commit": base,
        }

    def rule_c(producer, list_name, record):
        """Containment-only join (records without a declared enclosing callable)."""
        site = extract_site(list_name, record)
        hits = find_containing_funcs(site)
        if len(hits) == 1:
            key = f"{hits[0]['import_path']}:{hits[0]['receiver']}:{hits[0]['name']}:{hits[0]['decl_kind']}"
            if key not in registry:
                unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                                  "reason": "contained_callable_not_in_f13_registry",
                                  "record": record,
                                  "evidence": {"derived_key": key,
                                               "extent": hits[0]["extent"]}})
                return
            attach(key, producer, list_name, record)
            return
        if len(hits) > 1:
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "site_contained_in_multiple_callable_extents",
                              "record": record,
                              "evidence": {"derived_keys": [
                                  f"{h['import_path']}:{h['receiver']}:{h['name']}:{h['decl_kind']}" for h in hits]}})
            return
        t = find_containing_type(site)
        if t is not None:
            tkey = f"{t['import_path']}::{t['name']}:type"
            non_callable.append({"producer_task_id": producer, "producer_list": list_name,
                                 "classification": "type_declaration_site",
                                 "identity": tkey,
                                 "record": record,
                                 "evidence": {"astscan_type": {k: t[k] for k in ("file", "name", "type_kind", "name_line", "name_column")},
                                              "f13_non_callable_registry_confirmed": tkey in f13_non_callable_type_keys}})
            return
        v = find_containing_value(site)
        if v is not None:
            non_callable.append({"producer_task_id": producer, "producer_list": list_name,
                                 "classification": "package_scope_value_declaration_site",
                                 "identity": f"{v['import_path']}::" + ",".join(v["names"]) + f":{v['kind']}",
                                 "record": record,
                                 "evidence": {"astscan_value_decl": {k: v[k] for k in ("file", "kind", "names")}}})
            return
        unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                          "reason": "no_enclosing_callable_or_declaration_at_frozen_source_base",
                          "record": record, "evidence": {}})

    def rule_b(producer, list_name, record, enc):
        """Identity + containment join for func/method-enclosed records."""
        kind = enc["kind"]
        name = enc["name"]
        pkg = enc["package_path"]
        recv = enc.get("receiver", "")
        site = extract_site(list_name, record)
        if kind not in ("func", "method"):
            fail(f"rule_b invoked for non-callable enclosing kind {kind} ({producer}/{list_name})")
        key = f"{pkg}:{recv}:{name}:{kind}"
        rec = funcs_by_key.get(key)
        ev = {"declared_identity": {"package_path": pkg, "receiver": recv, "name": name, "kind": kind}}
        if key not in registry:
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "callable_identity_not_in_f13_registry",
                              "record": record, "evidence": ev})
            return
        if rec is None:
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "callable_identity_not_scanned_at_frozen_source_base",
                              "record": record, "evidence": ev})
            return
        ev["astscan_extent"] = {"file": rec["file"], "name_line": rec["name_line"], "name_column": rec["name_column"], "extent": rec["extent"]}
        ev["site_position"] = {"file": site[0], "line": site[1], "column": site[2]}
        if not contained(site, rec):
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "site_position_outside_declared_callable_extent",
                              "record": record, "evidence": ev})
            return
        # Extra agreement checks when the producer carries the enclosing
        # declaration position itself (E09 file+line, E10 file+line+column).
        if "file" in enc or "line" in enc:
            if enc.get("file") != rec["file"] or enc.get("line") != rec["name_line"]:
                unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                                  "reason": "declared_enclosing_position_disagrees_with_astscan",
                                  "record": record, "evidence": ev})
                return
            if "column" in enc and enc.get("column") != rec["name_column"]:
                unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                                  "reason": "declared_enclosing_column_disagrees_with_astscan",
                                  "record": record, "evidence": ev})
                return
        attach(key, producer, list_name, record)

    def rule_d_type(producer, list_name, record, enc):
        """Non-callable join to a type declaration identity."""
        site = extract_site(list_name, record)
        tkey = f"{enc['package_path']}::{enc['name']}:type"
        t = types_by_key.get(tkey)
        ev = {"declared_identity": tkey,
              "f13_non_callable_registry_confirmed": tkey in f13_non_callable_type_keys}
        if t is None:
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "declared_type_not_scanned_at_frozen_source_base",
                              "record": record, "evidence": ev})
            return
        ev["astscan_type"] = {"file": t["file"], "name": t["name"], "type_kind": t["type_kind"],
                                                 "name_line": t["name_line"], "name_column": t["name_column"],
                                                 "extent": t["extent"]}
        ev["site_position"] = {"file": site[0], "line": site[1], "column": site[2]}
        if enc.get("file") is not None and enc.get("file") != t["file"]:
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "declared_type_file_disagrees_with_astscan",
                              "record": record, "evidence": ev})
            return
        if enc.get("line") is not None and enc.get("line") != t["name_line"]:
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "declared_type_position_disagrees_with_astscan",
                              "record": record, "evidence": ev})
            return
        if enc.get("column") is not None and enc.get("column") != t["name_column"]:
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "declared_type_column_disagrees_with_astscan",
                              "record": record, "evidence": ev})
            return
        if not contained(site, t):
            unmatched.append({"producer_task_id": producer, "producer_list": list_name,
                              "reason": "site_position_outside_declared_type_extent",
                              "record": record, "evidence": ev})
            return
        non_callable.append({"producer_task_id": producer, "producer_list": list_name,
                             "classification": "type_declaration_site",
                             "identity": tkey,
                             "record": record,
                             "evidence": ev})

    def classify_e06():
        for r in e06["signatures"]:
            if r["kind"] == "interface_method":
                site = (r["declaration_file"], r["declaration_line"], r["declaration_column"])
                ev = {"declared_identity": f"{r['package_path']}::{r['interface_type']}#{r['name']} (interface method)"}
                m = iface_methods_by_pos.get(site)
                tkey = f"{r['package_path']}::{r['interface_type']}:type"
                ev["f13_non_callable_registry_confirmed"] = tkey in f13_non_callable_type_keys
                if m is None:
                    unmatched.append({"producer_task_id": "ZSB-E06", "producer_list": "signatures",
                                      "reason": "interface_method_position_not_scanned_at_frozen_source_base",
                                      "record": r, "evidence": ev})
                    continue
                ev["astscan_interface_method"] = {k: m[k] for k in ("file", "interface_name", "name", "name_line", "name_column")}
                if m["interface_name"] != r["interface_type"] or m["name"] != r["name"] or m["import_path"] != r["package_path"]:
                    unmatched.append({"producer_task_id": "ZSB-E06", "producer_list": "signatures",
                                      "reason": "interface_method_identity_disagrees_with_astscan",
                                      "record": r, "evidence": ev})
                    continue
                non_callable.append({"producer_task_id": "ZSB-E06", "producer_list": "signatures",
                                     "classification": "interface_method_declaration",
                                     "identity": tkey,
                                     "record": r,
                                     "evidence": ev})
                continue
            key = f"{r['package_path']}:{r['receiver']}:{r['name']}:{r['kind']}"
            site = (r["declaration_file"], r["declaration_line"], r["declaration_column"])
            rec = funcs_by_key.get(key)
            ev = {"declared_identity": {"package_path": r["package_path"], "receiver": r["receiver"],
                                        "name": r["name"], "kind": r["kind"]},
                  "site_position": {"file": site[0], "line": site[1], "column": site[2]}}
            if key not in registry or rec is None:
                unmatched.append({"producer_task_id": "ZSB-E06", "producer_list": "signatures",
                                  "reason": "callable_identity_not_in_f13_registry_or_scan",
                                  "record": r, "evidence": ev})
                continue
            ev["f13_declaration"] = {"file": registry[key][0], "line": registry[key][1], "column": registry[key][2]}
            ev["astscan_name_position"] = {"file": rec["file"], "line": rec["name_line"], "column": rec["name_column"]}
            if site != registry[key] or site != (rec["file"], rec["name_line"], rec["name_column"]):
                unmatched.append({"producer_task_id": "ZSB-E06", "producer_list": "signatures",
                                  "reason": "signature_declaration_position_disagrees",
                                  "record": r, "evidence": ev})
                continue
            attach(key, "ZSB-E06", "signatures", r)
        for lst in ("constructor_calls", "cancel_functions", "value_sites"):
            for r in e06.get(lst) or []:
                rule_c("ZSB-E06", lst, r)

    def classify_e07():
        for lst in PRODUCER_LIST_COUNTS["ZSB-E07"]:
            for r in e07.get(lst) or []:
                enc = r.get("enclosing")
                if enc is None:
                    site = extract_site(lst, r)
                    unmatched.append({"producer_task_id": "ZSB-E07", "producer_list": lst,
                                      "reason": "record_without_enclosing_identity",
                                      "record": r, "evidence": {}})
                    continue
                if enc["kind"] in ("func", "method"):
                    rule_b("ZSB-E07", lst, r, enc)
                else:
                    fail(f"ZSB-E07/{lst} unexpected enclosing kind {enc['kind']}")

    def classify_e08():
        for lst in ("duration_declarations", "duration_uses", "time_calls"):
            for r in e08.get(lst) or []:
                enc = r["enclosing"]
                if enc["kind"] in ("func", "method"):
                    rule_b("ZSB-E08", lst, r, enc)
                elif enc["kind"] == "type":
                    rule_d_type("ZSB-E08", lst, r, enc)
                elif enc["kind"] == "package":
                    site = extract_site(lst, r)
                    hits = find_containing_funcs(site)
                    ev = {"declared_identity": f"{enc['package_path']} (package scope)"}
                    if hits:
                        unmatched.append({"producer_task_id": "ZSB-E08", "producer_list": lst,
                                          "reason": "package_scoped_record_inside_callable_extent",
                                          "record": r,
                                          "evidence": {"derived_keys": [
                                              f"{h['import_path']}:{h['receiver']}:{h['name']}:{h['decl_kind']}" for h in hits]}})
                        continue
                    v = find_containing_value(site)
                    if v is not None:
                        ev["astscan_value_decl"] = {"file": v["file"], "kind": v["kind"], "names": v["names"],
                                                                     "extent": v["extent"]}
                        non_callable.append({"producer_task_id": "ZSB-E08", "producer_list": lst,
                                             "classification": "package_scope_value_declaration_site",
                                             "identity": f"{v['import_path']}::" + ",".join(v["names"]) + f":{v['kind']}",
                                             "record": r, "evidence": ev})
                        continue
                    t = find_containing_type(site)
                    if t is not None:
                        ev["astscan_type"] = {k: t[k] for k in ("file", "name", "type_kind")}
                        non_callable.append({"producer_task_id": "ZSB-E08", "producer_list": lst,
                                             "classification": "type_declaration_site",
                                             "identity": f"{t['import_path']}::{t['name']}:type",
                                             "record": r, "evidence": ev})
                        continue
                    unmatched.append({"producer_task_id": "ZSB-E08", "producer_list": lst,
                                      "reason": "no_containing_declaration_at_frozen_source_base",
                                      "record": r, "evidence": ev})
                else:
                    fail(f"ZSB-E08/{lst} unexpected enclosing kind {enc['kind']}")

    def classify_e09():
        for r in e09["resolved_calls"]:
            enc = dict(r["enclosing_function"])
            enc.setdefault("kind", "method" if enc.get("receiver") else "func")
            rule_b("ZSB-E09", "resolved_calls", r, enc)
        for r in e09["unresolved_candidates"]:
            rule_c("ZSB-E09", "unresolved_candidates", r)

    def classify_e10():
        for lst in PRODUCER_LIST_COUNTS["ZSB-E10"]:
            for r in e10.get(lst) or []:
                enc = r.get("enclosing")
                if enc is None:
                    unmatched.append({"producer_task_id": "ZSB-E10", "producer_list": lst,
                                      "reason": "record_without_enclosing_identity",
                                      "record": r, "evidence": {}})
                    continue
                if enc["kind"] in ("func", "method"):
                    rule_b("ZSB-E10", lst, r, enc)
                elif enc["kind"] == "type":
                    rule_d_type("ZSB-E10", lst, r, enc)
                else:
                    fail(f"ZSB-E10/{lst} unexpected enclosing kind {enc['kind']}")

    classify_e06()
    classify_e07()
    classify_e08()
    classify_e09()
    classify_e10()

    # ---------------- reconciliation ----------------
    producer_docs = {"ZSB-E06": e06, "ZSB-E07": e07, "ZSB-E08": e08, "ZSB-E09": e09, "ZSB-E10": e10}

    def counts_for(producer, list_name):
        a = sum(len(facets[k][p][l])
                for k in facets for p in facets[k] if p == producer
                for l in facets[k][p] if l == list_name)
        n = sum(1 for e in non_callable if e["producer_task_id"] == producer and e["producer_list"] == list_name)
        u = sum(1 for e in unmatched if e["producer_task_id"] == producer and e["producer_list"] == list_name)
        return a, n, u

    by_producer = {}
    for producer, lists in PRODUCER_LIST_COUNTS.items():
        meta = producer_docs[producer]["meta"]
        nested = meta.get("counts", {})
        pl = {}
        for lst, count_keys in lists.items():
            raw = producer_docs[producer].get(lst)
            records = raw if isinstance(raw, list) else ([] if raw is None else fail(f"{producer}/{lst} unexpected shape"))
            declared = sum(int(meta[k] if k in meta else nested[k]) for k in count_keys)
            a, n, u = counts_for(producer, lst)
            ok = (a + n + u == len(records)) and (len(records) == declared)
            if not ok:
                fail(f"reconciliation failed for {producer}/{lst}: attached={a} non_callable={n} "
                     f"unmatched={u} records={len(records)} declared={declared}")
            pl[lst] = {"producer_declared_total": declared, "records": len(records),
                       "callable_attached": a, "non_callable": n, "unmatched": u,
                       "reconciled_exactly_once": True}
        by_producer[producer] = {
            "lists": pl,
            "totals": {
                "producer_declared_total": sum(v["producer_declared_total"] for v in pl.values()),
                "callable_attached": sum(v["callable_attached"] for v in pl.values()),
                "non_callable": sum(v["non_callable"] for v in pl.values()),
                "unmatched": sum(v["unmatched"] for v in pl.values()),
            },
        }

    grand_declared = sum(v["totals"]["producer_declared_total"] for v in by_producer.values())
    grand_attached = sum(v["totals"]["callable_attached"] for v in by_producer.values())
    grand_nc = len(non_callable)
    grand_um = len(unmatched)
    if grand_attached + grand_nc + grand_um != grand_declared:
        fail("overall reconciliation failed")

    # ---------------- stable ordering ----------------
    for key in facets:
        for producer in facets[key]:
            for lst in facets[key][producer]:
                facets[key][producer][lst].sort(
                    key=lambda r, ln=lst: site_sort_key(ln, r))
    non_callable.sort(key=lambda e: (e["producer_task_id"], e["producer_list"],
                                     canon(e["record"])))
    unmatched.sort(key=lambda e: (e["producer_task_id"], e["producer_list"],
                                  canon(e["record"])))

    # ---------------- artifacts ----------------
    inputs_meta = [{"artifact_path": rel, "artifact_sha256": sha, "producer_task_id": tid}
                   for rel, sha, tid in INPUTS]
    producer_prov = {p: record_provenance(p) for p in PRODUCER_LIST_COUNTS}
    meta = {
        "task_id": TASK_ID,
        "generator": "zcode_docs/tools/ZSB-G05",
        "source_base_commit": SOURCE_BASE,
        "mailbox_base_commit": MAILBOX_BASE,
        "runtime": "python3 stdlib join over a Go-stdlib go/parser astscan (zcode_docs/tools/ZSB-G05/astscan.go); no product dependencies, no network, no host paths",
        "inputs": inputs_meta,
        "producer_provenance": producer_prov,
        "source_scope_verification": scope,
        "join_model": {
            "callable_registry": "ZSB-F13 callables.json canonical key package_path:receiver:name:kind (422 keys); astscan reproduces the universe at the frozen source base with exact file/line/column agreement in both directions (hard gate)",
            "rule_A_identity_and_declaration_position": "ZSB-E06 signatures (kind func/method): canonical identity must be an F13 key and the declared position must equal both the F13 declaration position and the astscan name position",
            "rule_B_identity_and_containment": "ZSB-E07 all lists, ZSB-E08 func/method-enclosed, ZSB-E09 resolved_calls, ZSB-E10 func/method-enclosed: canonical identity must be an F13 key AND the site position must lie inside that exact callable's astscan extent [Decl.Pos(), Decl.End()]; producer-declared enclosing positions are cross-checked when present",
            "rule_C_containment_only": "ZSB-E06 constructor_calls/cancel_functions/value_sites and ZSB-E09 unresolved_candidates carry no callable identity; the site must be contained in exactly one top-level callable extent (top-level declarations never overlap) whose key exists in the F13 registry; identity is derived from containment, never guessed from names",
            "rule_D_non_callable": "producer-declared non-callable enclosings (ZSB-E06 interface_method signatures; ZSB-E08/ZSB-E10 type-enclosed and package-scope records) are verified against astscan type/interface-method/value extents and recorded in non_callable_sites.json with their distinct producer classification",
            "unmatched_policy": "any record failing its rule stays verbatim in unmatched.json with reason + evidence; no fallback or name-only join is ever attempted",
            "position_model": "go/token line/column, identifier positions for declarations, extents from the `func`/type/spec keyword through the closing brace",
        },
        "determinism": "stable JSON: all object keys sorted, facet/site lists sorted by (file, line, column, canonical record serialization), indent 2, trailing newline; no timestamps, host paths or environment ordering",
    }

    callables_out = {}
    for key in sorted(registry):
        rec = facets.get(key, {})
        decl = f13["callables"][key]["declaration"]
        canon_rec = f13["callables"][key]["canonical"]
        n = sum(len(lst) for p in rec.values() for lst in p.values())
        callables_out[key] = {
            "canonical": canon_rec,
            "declaration": {"file": decl["file"], "line": decl["line"], "column": decl["column"],
                            "registry": "zcode_docs/artifacts/ZSB-F13/callables.json (position re-verified against the astscan scan at the frozen source base)"},
            "facets": rec,
            "facet_record_count": n,
        }

    callable_facets_doc = {
        "meta": meta,
        "callable_universe": len(registry),
        "callables_with_facets": len(facets),
        "callables": callables_out,
    }
    non_callable_doc = {
        "meta": meta,
        "site_count": len(non_callable),
        "sites": non_callable,
    }
    unmatched_doc = {
        "meta": meta,
        "record_count": len(unmatched),
        "records": unmatched,
    }

    with_facets = len(facets)
    summary_doc = {
        "meta": meta,
        "counts": {
            "registry": {
                "f13_callable_universe": len(registry),
                "astscan_func_and_method_decls": len(funcs_by_key),
                "astscan_type_decls": len(types_by_key),
                "astscan_value_decls": len(extents["value_decls"]),
                "astscan_interface_methods": len(iface_methods_by_pos),
                "position_agreement_both_directions": True,
            },
            "callables_with_facets": with_facets,
            "facet_free_callables": len(registry) - with_facets,
            "facet_records_attached": grand_attached,
            "non_callable_sites": grand_nc,
            "unmatched_records": grand_um,
            "producer_records_total": grand_declared,
        },
        "by_producer": by_producer,
        "reconciliation": {
            "identity": "attached + non_callable + unmatched == producer list length == producer-declared meta count, per list and overall",
            "attached_plus_non_callable_plus_unmatched_equals_producer_total":
                grand_attached + grand_nc + grand_um == grand_declared,
            "facet_totals_equal_producer_attached_totals": True,
            "per_list": {
                f"{p}/{l}": v["reconciled_exactly_once"]
                for p, pv in by_producer.items() for l, v in pv["lists"].items()
            },
        },
    }

    import os
    os.makedirs(args.out_dir, exist_ok=True)

    def write(name, doc):
        data = json.dumps(doc, sort_keys=True, indent=2) + "\n"
        with open(f"{args.out_dir}/{name}", "w", encoding="utf-8") as fh:
            fh.write(data)
        return hashlib.sha256(data.encode("utf-8")).hexdigest()

    h_facets = write("callable_facets.json", callable_facets_doc)
    h_nc = write("non_callable_sites.json", non_callable_doc)
    h_um = write("unmatched.json", unmatched_doc)
    summary_doc["output_sha256"] = {
        "callable_facets.json": h_facets,
        "non_callable_sites.json": h_nc,
        "unmatched.json": h_um,
    }
    write("summary.json", summary_doc)

    print(f"zsb-g05: {len(registry)} callables, {with_facets} with facets, "
          f"{grand_attached} attached records, {grand_nc} non-callable sites, "
          f"{grand_um} unmatched records (of {grand_declared} producer records)")


if __name__ == "__main__":
    main()
