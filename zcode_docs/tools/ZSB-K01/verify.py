#!/usr/bin/env python3
"""ZSB-K01 independent verification: key/count rebuild and one-to-one
accounting over the committed artifacts, written as a deliberately
separate code path from build.py.

It re-reads the three frozen input blobs straight from the mailbox commit
eb03d87a, re-derives every join set with independent logic (set algebra
over rebuilt canonical keys and direct scans of the frozen edge records,
not by reusing build.py functions), and checks the four committed
artifacts against the rebuild:

  * input sha256 pins re-verified against the mailbox blobs;
  * both key universes rebuilt independently from each record's own
    canonical fields (422 ZSB-J01 callable keys; 836 ZSB-J02 spine keys)
    and required to equal the files' own key sets and declared counts;
  * the joined set == J01 keys intersect J02 keys (independent set
    algebra), with exact 7-field canonical agreement;
  * callable_to_types.json keyed exactly by the joined set (422) and
    type_to_callables.json keyed exactly by the named-type rebuild (162);
  * the (callable, type, role, site) edge set rebuilt THREE ways --
    straight from the frozen J02 incoming records with joined sources,
    from the committed callable_to_types view, and from the committed
    type_to_callables view -- must be the identical set (inversion proof);
  * every output (role, site_count, sites) payload exists byte-identical
    in the frozen J02 file (verbatim preservation, no rewriting);
  * unmatched.json rebuilt independently: callables without a J02 record,
    J02 records without a callable counterpart (by reason), and the
    type-to-type edge records out of the callable join;
  * summary join_reconciliation and every artifact counts block equal the
    independent rebuild;
  * canonical serialization: every committed artifact byte-equals its own
    re-dump with sorted keys, indent 2, UTF-8 unescaped, trailing newline.

Exit 0 only if every check passes; any failure prints CHECK FAIL and
exits 1.

Usage: verify.py --repo <root> --mailbox <commit> --artifacts <dir>
"""

import argparse
import hashlib
import json
import subprocess
import sys

J01_PATH = "zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json"
J02_PATH = "zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"
J02_UNMATCHED_PATH = "zcode_docs/artifacts/ZSB-J02/unmatched.json"

INPUT_PINS = {
    J01_PATH: "8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133",
    J02_PATH: "7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847",
    J02_UNMATCHED_PATH: "4e641357eb351242163e6facb2554b1780d61755703445d76af9c285ace35585",
}

NAMED_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct",
                    "map", "slice", "array", "pointer", "chan")
FUNCTION_SIGNATURE_KINDS = ("func", "method")

failures = []


def check(name, ok, detail=""):
    print("%-76s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def blob(repo, commit, path):
    return subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)])


def art_json(artifacts, name):
    with open("%s/%s.json" % (artifacts, name), "rb") as fh:
        return json.loads(fh.read().decode("utf-8"))


def ckey(c):
    p = c["position"]
    return "|".join([c["package_path"], c["receiver"], c["name"],
                     c["kind"], "%s:%s:%s" % (p["file"], p["line"],
                                              p["column"])])


def skey(s):
    return "%s:%d:%d" % (s["file"], s["line"], s["column"])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", required=True)
    ap.add_argument("--artifacts", required=True)
    args = ap.parse_args()

    # ---- inputs: pins re-verified, keys independently rebuilt ----
    j01 = json.loads(blob(args.repo, args.mailbox, J01_PATH).decode("utf-8"))
    j02 = json.loads(blob(args.repo, args.mailbox, J02_PATH).decode("utf-8"))
    j02u = json.loads(blob(args.repo, args.mailbox,
                           J02_UNMATCHED_PATH).decode("utf-8"))
    for path, pin in INPUT_PINS.items():
        got = hashlib.sha256(blob(args.repo, args.mailbox, path)).hexdigest()
        check("input pin re-verified: %s" % path.rsplit("/", 1)[1],
              got == pin, "got %s" % got)

    j01_hoods = j01["callable_neighborhoods"]
    j01_keys = {ckey(v["canonical"]) for v in j01_hoods.values()}
    check("J01 universe rebuilt from canonical fields (%d keys)"
          % len(j01_keys),
          j01_keys == set(j01_hoods) and len(j01_keys) == len(j01_hoods))
    check("J01 declared counts equal the rebuild",
          j01["counts"]["neighborhoods_keyed"] == len(j01_hoods)
          and j01["counts"]["by_kind"] ==
          {"func": sum(1 for v in j01_hoods.values()
                       if v["canonical"]["kind"] == "func"),
           "method": sum(1 for v in j01_hoods.values()
                         if v["canonical"]["kind"] == "method")})

    spine = j02["neighborhoods"]
    j02_keys = {ckey(v["canonical"]) for v in spine.values()}
    check("J02 spine rebuilt from canonical fields (%d keys)" % len(j02_keys),
          j02_keys == set(spine) and len(j02_keys) == len(spine))
    named = {k for k, v in spine.items()
             if v["e02_join"]["status"] == "named_type_attached"}
    funcsig = {k for k, v in spine.items()
               if v["e02_join"]["status"] ==
               "function_signature_node_joined_not_attached"}
    absent = {k for k, v in spine.items()
              if v["e02_join"]["status"] == "no_e02_node"}
    check("J02 status sets rebuilt independently (162/422/252)",
          (len(named), len(funcsig), len(absent)) == (162, 422, 252)
          and named | funcsig | absent == j02_keys)
    check("J02 kinds agree with statuses",
          all(spine[k]["canonical"]["kind"] in NAMED_TYPE_KINDS
              for k in named)
          and all(spine[k]["canonical"]["kind"] in FUNCTION_SIGNATURE_KINDS
                  for k in funcsig))
    check("J02 unmatched ledger agrees with the spine statuses",
          {i["declaration_key"] for i in
           j02u["unmatched"]["function_signature_nodes_not_attached"]}
          == funcsig
          and {i["declaration_key"] for i in
               j02u["unmatched"]["spine_declarations_without_e02_node"]}
          == absent)

    # ---- independent join ----
    joined = j01_keys & j02_keys
    j01_only = j01_keys - j02_keys
    j02_only = j02_keys - j01_keys
    agree = all(
        (lambda c1, c2: (c1["kind"], c1["name"], c1["package_path"],
                         c1["receiver"], c1["position"]["file"],
                         c1["position"]["line"], c1["position"]["column"])
         == (c2["kind"], c2["name"], c2["package_path"], c2["receiver"],
             c2["position"]["file"], c2["position"]["line"],
             c2["position"]["column"]))(j01_hoods[k]["canonical"],
                                        spine[k]["canonical"])
        for k in joined)
    check("independent join: %d joined with exact 7-field agreement"
          % len(joined), agree and len(joined) + len(j01_only) == len(j01_keys)
          and len(joined) + len(j02_only) == len(j02_keys))

    # ---- edge sets rebuilt three ways (inversion proof) ----
    frozen_edges = set()          # (callable, type, role, site) from J02
    frozen_type_type = set()      # (type, type, role, site) from J02
    frozen_payloads = set()       # (role, sites json) verbatim payloads
    for tkey, rec in spine.items():
        for e in rec.get("incoming_type_references", []):
            s = e["source_declaration_key"]
            for site in e["sites"]:
                if s in joined:
                    frozen_edges.add((s, tkey, e["role"], skey(site)))
                else:
                    frozen_type_type.add((s, tkey, e["role"], skey(site)))
            frozen_payloads.add((e["role"],
                                 json.dumps(e["sites"], sort_keys=True)))
    out_c2t_edges = set()
    out_payloads = set()
    for ckey_, rec in art_json(args.artifacts,
                               "callable_to_types")["callable_to_types"].items():
        for e in rec["outgoing_type_references"]:
            for site in e["sites"]:
                out_c2t_edges.add((ckey_, e["referenced_declaration_key"],
                                   e["role"], skey(site)))
            out_payloads.add((e["role"],
                              json.dumps(e["sites"], sort_keys=True)))
    out_t2c_edges = set()
    for tkey_, rec in art_json(args.artifacts,
                               "type_to_callables")["type_to_callables"].items():
        for e in rec["callable_references"]:
            for site in e["sites"]:
                out_t2c_edges.add((e["source_declaration_key"], tkey_,
                                   e["role"], skey(site)))
            out_payloads.add((e["role"],
                              json.dumps(e["sites"], sort_keys=True)))
    check("callable_to_types view == frozen callable-sourced edges (%d)"
          % len(frozen_edges), out_c2t_edges == frozen_edges)
    check("type_to_callables view == frozen callable-sourced edges (%d)"
          % len(frozen_edges), out_t2c_edges == frozen_edges)
    check("every output (role, sites) payload is byte-identical in the "
          "frozen J02 file", out_payloads <= frozen_payloads)

    # ---- view key universes and counts ----
    c2t_doc = art_json(args.artifacts, "callable_to_types")
    t2c_doc = art_json(args.artifacts, "type_to_callables")
    check("callable_to_types keyed exactly by the joined set (%d)"
          % len(joined), set(c2t_doc["callable_to_types"]) == joined)
    check("type_to_callables keyed exactly by the named-type rebuild (%d)"
          % len(named), set(t2c_doc["type_to_callables"]) == named)
    distinct_c = {c for c, _t, _r, _s in frozen_edges}
    distinct_t = {t for _c, t, _r, _s in frozen_edges}
    exp_c2t = {
        "joined_callables_keyed": len(joined),
        "callables_with_outgoing_type_references": len(distinct_c),
        "outgoing_type_reference_records": len(
            {(c, t, r) for c, t, r, _s in frozen_edges}),
        "outgoing_type_site_records": len(frozen_edges),
        "roles_carried": sorted({r for _c, _t, r, _s in frozen_edges}),
    }
    check("callable_to_types counts == independent rebuild",
          all(c2t_doc["counts"][k] == v for k, v in exp_c2t.items()),
          str({k: (c2t_doc["counts"][k], v) for k, v in exp_c2t.items()
               if c2t_doc["counts"][k] != v}))
    exp_t2c = {
        "named_types_keyed": len(named),
        "named_types_with_callable_references": len(distinct_t),
        "callable_reference_records": exp_c2t["outgoing_type_reference_records"],
        "callable_site_records": len(frozen_edges),
        "roles_carried": exp_c2t["roles_carried"],
    }
    check("type_to_callables counts == independent rebuild",
          all(t2c_doc["counts"][k] == v for k, v in exp_t2c.items()))

    # per-record view counts
    per_c = {}
    for c, t, r, s in frozen_edges:
        per_c[(c, t, r)] = per_c.get((c, t, r), 0) + 1
    ok = all(rec["outgoing_site_count"]
             == sum(len(e["sites"]) for e in rec["outgoing_type_references"])
             for rec in c2t_doc["callable_to_types"].values()) \
        and all(rec["callable_site_count"]
                == sum(len(e["sites"]) for e in rec["callable_references"])
                for rec in t2c_doc["type_to_callables"].values())
    check("per-record site counts == their own lists (both views)", ok)
    j02_facts_ok = all(
        c2t_doc["callable_to_types"][k]["j02_function_signature_node"]
        ["e02_join"] == spine[k]["e02_join"]
        and c2t_doc["callable_to_types"][k]["j02_function_signature_node"]
        ["non_xui_reference_count"]
        == spine[k].get("non_xui_reference_count")
        for k in joined)
    check("joined records carry the J02 function-signature facts verbatim",
          j02_facts_ok)

    # ---- unmatched rebuilt independently ----
    um = art_json(args.artifacts, "unmatched")
    un = um["unmatched"]
    exp_reasons = {
        "named_type_kind_never_a_callable_kind": len(named - j01_keys),
        "non_callable_declaration_without_e02_node": len(absent - j01_keys),
        "function_signature_without_callable_counterpart":
            len(funcsig - j01_keys),
        "no_j02_record_at_this_exact_identity": len(j01_only),
        "type_to_type_edge_out_of_callable_join_by_kind":
            len(frozen_type_type),
    }
    got_reasons = dict(um["counts"])
    for extra in ("unmatched_identity_items_total",
                  "unmatched_edge_records_total"):
        got_reasons.pop(extra, None)
    check("unmatched reasons == independent rebuild", got_reasons ==
          {k: v for k, v in exp_reasons.items()},
          str((got_reasons, exp_reasons)))
    check("unmatched identity accounting: joined + unmatched == totals "
          "on both sides",
          len(joined) + len(un["callables_without_j02_record"]["records"])
          == len(j01_keys)
          and len(joined)
          + len(un["j02_records_without_callable_counterpart"]["records"])
          == len(j02_keys)
          and um["counts"]["unmatched_identity_items_total"]
          == len(j01_only) + len(j02_only))
    check("unmatched j02 records carry their own identity fields",
          all(spine[r["declaration_key"]]["canonical"]["kind"] == r["kind"]
              and spine[r["declaration_key"]]["canonical"]["name"]
              == r["name"]
              and spine[r["declaration_key"]]["e02_join"]["status"]
              == r["j02_e02_join_status"]
              for r in
              un["j02_records_without_callable_counterpart"]["records"]))
    tt_records = un["type_to_type_edges_out_of_callable_join"]["records"]
    tt_set = {(r["source_declaration_key"], r["referenced_declaration_key"],
               r["role"]) for r in tt_records}
    check("type-to-type edge records == frozen type-sourced edges (%d)"
          % len(frozen_type_type),
          tt_set == {(s, t, r) for s, t, r, _x in frozen_type_type}
          and all(json.dumps(r["sites"], sort_keys=True) in
                  {json.dumps(e["sites"], sort_keys=True)
                   for rec in spine.values()
                   for e in rec.get("incoming_type_references", [])}
                  for r in tt_records))

    # ---- summary numbers equal the independent rebuild ----
    jr = art_json(args.artifacts, "summary")["join_reconciliation"]
    exp_jr = {
        ("callable_side", "zsb_j01_callables"): len(j01_keys),
        ("callable_side", "joined_to_j02_record"): len(joined),
        ("callable_side", "without_j02_record"): len(j01_only),
        ("type_side", "zsb_j02_spine_records"): len(j02_keys),
        ("type_side", "joined_to_callable"): len(joined),
        ("type_side", "without_callable_counterpart"): len(j02_only),
        ("type_side", "by_reason",
         "named_type_kind_never_a_callable_kind"):
            exp_reasons["named_type_kind_never_a_callable_kind"],
        ("type_side", "by_reason",
         "non_callable_declaration_without_e02_node"):
            exp_reasons["non_callable_declaration_without_e02_node"],
        ("type_side", "by_reason",
         "function_signature_without_callable_counterpart"):
            exp_reasons["function_signature_without_callable_counterpart"],
        ("cross_edges", "callable_sourced_incoming_records_carried"):
            exp_c2t["outgoing_type_reference_records"],
        ("cross_edges", "callable_sourced_site_tuples_carried"):
            len(frozen_edges),
        ("cross_edges", "distinct_callables_with_references"):
            len(distinct_c),
        ("cross_edges", "distinct_named_types_referenced_by_callables"):
            len(distinct_t),
        ("cross_edges", "roles_carried"): exp_c2t["roles_carried"],
        ("out_of_scope_edges", "type_to_type_incoming_records"):
            len({(s, t, r) for s, t, r, _x in frozen_type_type}),
        ("out_of_scope_edges", "type_to_type_site_tuples"):
            len(frozen_type_type),
        ("j02_edge_totals", "incoming_records_total"):
            sum(len(rec.get("incoming_type_references", []))
                for rec in spine.values()),
        ("j02_edge_totals", "incoming_site_tuples_total"):
            sum(len(e["sites"]) for rec in spine.values()
                for e in rec.get("incoming_type_references", [])),
        ("j02_edge_totals", "outgoing_site_tuples_total"):
            sum(len(e["sites"]) for rec in spine.values()
                for e in rec.get("outgoing_type_references", [])),
    }
    bad = []
    for path, val in exp_jr.items():
        node = jr
        for part in path:
            node = node[part]
        if node != val:
            bad.append((path, node, val))
    check("summary join_reconciliation equals the independent rebuild",
          not bad, str(bad[:4]))

    # ---- canonical serialization of the committed bytes ----
    ser_ok = True
    for name in ("callable_to_types", "type_to_callables", "unmatched",
                 "summary"):
        with open("%s/%s.json" % (args.artifacts, name), "rb") as fh:
            raw = fh.read()
        doc = json.loads(raw.decode("utf-8"))
        redump = (json.dumps(doc, sort_keys=True, indent=2,
                             ensure_ascii=False) + "\n").encode("utf-8")
        if redump != raw:
            ser_ok = False
    check("committed bytes are canonical (sorted keys, indent 2, UTF-8, "
          "trailing newline)", ser_ok)

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent key/count rebuild, inversion, "
          "accounting and serialization checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
