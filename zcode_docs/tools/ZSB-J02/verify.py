#!/usr/bin/env python3
"""ZSB-J02 independent verification: key/count rebuild and one-to-one
accounting, written as a deliberately separate code path from build.py.

It re-reads the five frozen input blobs straight from the mailbox commit,
re-derives every join set with independent logic (set algebra over rebuilt
canonical keys, not by reusing build.py functions), and checks the four
built artifacts against the rebuild:

  * the type_neighborhoods spine == the ZSB-I02 dossier key set, every key
    rebuilt from its own canonical block;
  * the E02 node key universe is rebuilt independently from nodes.json and
    every node joins a spine key with exact identity agreement;
  * named-type attachment set == E02 nodes of the producer-recorded
    named-type kinds; function-signature nodes joined but never attached;
  * the forward view (type_to_referenced) and reverse view
    (referenced_to_type) independently rebuild to the IDENTICAL
    (source, target, role, site) edge set (inversion proof);
  * attached outgoing lists == the named-type-source edges verbatim;
    incoming lists == the full frozen edge set verbatim;
  * nodes.json outgoing_site_count == the forward-view site sum per node;
  * non-XUI items are unique, all sourced at E02 nodes, grouped verbatim
    under exactly their joined source declaration keys, and every group
    count equals the neighborhood count;
  * unmatched sections rebuilt independently (counts and key sets);
  * summary join_reconciliation equals the independent rebuild.

Exit 0 only if every check passes; any failure prints CHECK FAIL and exits 1.

Usage: verify.py --repo <root> --mailbox <commit> --artifacts <dir>
"""

import argparse
import json
import subprocess
import sys

I02_PATH = "zcode_docs/artifacts/ZSB-I02/type_dossiers.json"
E02_NODES_PATH = "zcode_docs/artifacts/ZSB-E02/nodes.json"
E02_FWD_PATH = "zcode_docs/artifacts/ZSB-E02/type_to_referenced.json"
E02_REV_PATH = "zcode_docs/artifacts/ZSB-E02/referenced_to_type.json"
E02_NX_PATH = "zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json"

NAMED_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct",
                    "map", "slice", "array", "pointer", "chan")

failures = []


def check(name, ok, detail=""):
    print("%-76s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def blob(repo, commit, path):
    return json.loads(subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)]))


def load_artifacts(d):
    out = {}
    for name in ("type_neighborhoods", "non_xui_references", "unmatched",
                 "summary"):
        with open("%s/%s.json" % (d, name), "rb") as fh:
            out[name] = json.loads(fh.read().decode("utf-8"))
    return out


def nkey(b):
    return "%s|%s|%s|%s|%s:%d:%d" % (b["package_path"], b["receiver"],
                                     b["name"], b["kind"], b["file"],
                                     b["line"], b["column"])


def skey(s):
    return "%s:%d:%d" % (s["file"], s["line"], s["column"])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", required=True)
    ap.add_argument("--artifacts", required=True)
    args = ap.parse_args()

    i02 = blob(args.repo, args.mailbox, I02_PATH)
    e_nodes = blob(args.repo, args.mailbox, E02_NODES_PATH)
    e_fwd = blob(args.repo, args.mailbox, E02_FWD_PATH)
    e_rev = blob(args.repo, args.mailbox, E02_REV_PATH)
    e_nx = blob(args.repo, args.mailbox, E02_NX_PATH)
    art = load_artifacts(args.artifacts)
    hoods = art["type_neighborhoods"]["neighborhoods"]
    nx_doc = art["non_xui_references"]["references_by_source_declaration"]
    unmatched = art["unmatched"]["unmatched"]
    jr = art["summary"]["join_reconciliation"]

    dossiers = i02["dossiers"]

    # ---- independent key rebuild: spine + E02 node universe ----
    rebuilt_spine = set()
    for key, rec in dossiers.items():
        c = rec["canonical"]
        p = c["position"]
        rebuilt_spine.add("|".join([c["package_path"], c["receiver"],
                                    c["name"], c["kind"],
                                    "%s:%s:%s" % (p["file"], p["line"],
                                                  p["column"])]))
    check("spine: %d ZSB-I02 keys all rebuild byte-exactly" % len(dossiers),
          rebuilt_spine == set(dossiers) and len(rebuilt_spine) == len(dossiers))
    check("neighborhoods keyed exactly by the ZSB-I02 dossier key set",
          set(hoods) == set(dossiers) and len(hoods) == len(dossiers))

    node_universe = {}
    for entry in e_nodes["nodes"]:
        k = nkey(entry["node"])
        node_universe[k] = entry["node"]
    check("E02 node universe rebuilt independently (%d keys, unique)"
          % len(node_universe),
          len(node_universe) == len(e_nodes["nodes"])
          and set(node_universe) == {nkey(e["node"]) for e in e_nodes["nodes"]})

    # ---- join: every E02 node joins a spine key with exact agreement ----
    exp_named, exp_funcsig = set(), set()
    agree_ok = True
    for k, block in node_universe.items():
        if k in dossiers:
            c = dossiers[k]["canonical"]
            if (c["kind"], c["name"], c["package_path"], c["receiver"],
                    (c["position"]["file"], c["position"]["line"],
                     c["position"]["column"])) != \
                    (block["kind"], block["name"], block["package_path"],
                     block["receiver"],
                     (block["file"], block["line"], block["column"])):
                agree_ok = False
            if block["kind"] in NAMED_TYPE_KINDS:
                exp_named.add(k)
            else:
                exp_funcsig.add(k)
    check("every joined E02 node agrees exactly with its spine canonical",
          agree_ok)
    exp_spineless = set(node_universe) - set(dossiers)
    exp_absent = set(dossiers) - set(node_universe)
    got_named = {k for k, v in hoods.items()
                 if v["e02_join"]["status"] == "named_type_attached"}
    got_funcsig = {k for k, v in hoods.items()
                   if v["e02_join"]["status"] ==
                   "function_signature_node_joined_not_attached"}
    got_absent = {k for k, v in hoods.items()
                  if v["e02_join"]["status"] == "no_e02_node"}
    check("named-type attachment set == independent rebuild (%d)" % len(exp_named),
          got_named == exp_named)
    check("function-signature join set == independent rebuild (%d)"
          % len(exp_funcsig), got_funcsig == exp_funcsig)
    check("absent counterparts == independent rebuild (%d)" % len(exp_absent),
          got_absent == exp_absent)

    # ---- independent forward/reverse edge rebuild + inversion proof ----
    fwd = set()
    for ent in e_fwd["nodes"]:
        s = nkey(ent["node"])
        for r in ent["referenced"]:
            t = nkey(r["type"])
            for site in r["sites"]:
                fwd.add((s, t, r["role"], skey(site)))
    rev = set()
    for ent in e_rev["types"]:
        t = nkey(ent["type"])
        for r in ent["referenced_by"]:
            s = nkey(r["source"])
            for site in r["sites"]:
                rev.add((s, t, r["role"], skey(site)))
    check("forward view rebuilds %d (source, target, role, site) edges"
          % len(fwd), len(fwd) == sum(len(r["sites"]) for ent in
                                      e_fwd["nodes"] for r in ent["referenced"]))
    check("reverse view rebuilds %d edges" % len(rev),
          len(rev) == sum(len(r["sites"]) for ent in e_rev["types"]
                          for r in ent["referenced_by"]))
    check("inversion: every forward edge has the identical reverse edge",
          fwd == rev)

    # ---- attached lists equal the independently rebuilt edge sets ----
    out_out = set()
    out_in = set()
    shape_ok = True
    for k, v in hoods.items():
        if v["e02_join"]["status"] != "named_type_attached":
            if "outgoing_type_references" in v or \
                    "incoming_type_references" in v:
                shape_ok = False
            continue
        for ref in v["outgoing_type_references"]:
            if ref["site_count"] != len(ref["sites"]):
                shape_ok = False
            for s in ref["sites"]:
                out_out.add((k, ref["referenced_declaration_key"], ref["role"],
                             skey(s)))
        for ref in v["incoming_type_references"]:
            if ref["site_count"] != len(ref["sites"]):
                shape_ok = False
            for s in ref["sites"]:
                out_in.add((ref["source_declaration_key"], k, ref["role"],
                            skey(s)))
    exp_named_source = {e for e in fwd
                        if node_universe[e[0]]["kind"] in NAMED_TYPE_KINDS}
    check("attached outgoing lists == named-type-source edges, verbatim (%d)"
          % len(exp_named_source), out_out == exp_named_source)
    check("attached incoming lists == the full frozen edge set, verbatim (%d)"
          % len(fwd), out_in == fwd)
    check("edge records carry site_count == len(sites) everywhere", shape_ok)

    # roles/sites byte-preservation: every (role, sites) record in the output
    # exists identically in the corresponding frozen view
    def fwd_records():
        recs = set()
        for ent in e_fwd["nodes"]:
            for r in ent["referenced"]:
                recs.add((r["role"], json.dumps(r["sites"], sort_keys=True)))
        return recs
    out_roles_sites = set()
    for v in hoods.values():
        for ref in v.get("outgoing_type_references", []) + \
                v.get("incoming_type_references", []):
            out_roles_sites.add((ref["role"],
                                 json.dumps(ref["sites"], sort_keys=True)))
    check("every output (role, sites) record is byte-identical to a frozen "
          "view record", out_roles_sites <= fwd_records())

    # ---- nodes.json outgoing_site_count vs forward sums ----
    fwd_sum = {}
    for ent in e_fwd["nodes"]:
        fwd_sum[nkey(ent["node"])] = sum(r["site_count"]
                                         for r in ent["referenced"])
    osc_ok = all(fwd_sum.get(k, 0) == e["outgoing_site_count"]
                 for k, e in ((nkey(x["node"]), x) for x in e_nodes["nodes"]))
    check("nodes.json outgoing_site_count == forward-view site sum per node",
          osc_ok)

    # ---- non-XUI independent rebuild ----
    exp_nx = {}
    nx_dupes = len(e_nx["items"]) - len({json.dumps(i, sort_keys=True)
                                         for i in e_nx["items"]})
    for item in e_nx["items"]:
        exp_nx.setdefault(nkey(item["source"]), []).append(item)
    check("non-XUI items unique (%d items, %d duplicates)"
          % (len(e_nx["items"]), nx_dupes), nx_dupes == 0)
    check("non-XUI sources all resolve to E02 nodes",
          set(exp_nx) <= set(node_universe))
    check("non_xui_references.json groups == independent rebuild "
          "(%d sources)" % len(exp_nx),
          set(nx_doc) == set(exp_nx)
          and all(sorted(json.dumps(i, sort_keys=True) for i in nx_doc[k])
                  == sorted(json.dumps(i, sort_keys=True) for i in exp_nx[k])
                  for k in exp_nx))
    nx_counts_ok = all(v.get("non_xui_reference_count", 0)
                       == len(exp_nx.get(k, [])) for k, v in hoods.items())
    check("neighborhood non_xui_reference_count == independent group sizes",
          nx_counts_ok)

    # ---- unmatched sections rebuilt independently ----
    got_fs = sorted(i["declaration_key"] for i in
                    unmatched["function_signature_nodes_not_attached"])
    check("function-signature unmatched == independent rebuild (%d)"
          % len(exp_funcsig), got_fs == sorted(exp_funcsig))
    got_abs = sorted(i["declaration_key"] for i in
                     unmatched["spine_declarations_without_e02_node"])
    check("absent counterparts == independent rebuild (%d)" % len(exp_absent),
          got_abs == sorted(exp_absent))
    exp_named_spineless = sorted(k for k in exp_spineless
                                 if node_universe[k]["kind"] in NAMED_TYPE_KINDS)
    got_ns = sorted(i["declaration_key"] for i in
                    unmatched["e02_named_type_nodes_without_spine_declaration"])
    check("E02 named-type nodes without a spine declaration == rebuild (%d)"
          % len(exp_named_spineless), got_ns == exp_named_spineless)
    exp_nx_spineless = sorted(k for k in exp_nx if k not in dossiers)
    got_nxs = sorted(i["source_declaration_key"] for i in
                     unmatched["non_xui_reference_sources_without_spine_declaration"])
    check("non-XUI sources without a spine declaration == rebuild (%d)"
          % len(exp_nx_spineless), got_nxs == exp_nx_spineless)

    # ---- summary numbers equal the independent rebuild ----
    exp = {
        ("spine", "zsb_i02_dossiers"): len(dossiers),
        ("e02_nodes", "zsb_e02_nodes"): len(node_universe),
        ("e02_nodes", "joined_to_spine"): len(node_universe) - len(exp_spineless),
        ("e02_nodes", "named_type_attached"): len(exp_named),
        ("e02_nodes", "function_signature_joined_not_attached"): len(exp_funcsig),
        ("e02_nodes", "without_spine_declaration"): len(exp_spineless),
        ("edges", "site_edge_count"): len(fwd),
        ("edges", "distinct_node_pair_count"): len({(s, t) for s, t, _r, _x in fwd}),
        ("edges", "from_named_type_sources"): len(exp_named_source),
        ("edges", "from_function_signature_sources"):
            len(fwd) - len(exp_named_source),
        ("edges", "distinct_named_type_targets"): len({t for _s, t, _r, _x in fwd}),
        ("attached_neighborhoods", "count"): len(exp_named),
        ("attached_neighborhoods", "outgoing_site_edges_carried"): len(exp_named_source),
        ("attached_neighborhoods", "incoming_site_edges_carried"): len(fwd),
        ("non_xui", "reference_items"): len(e_nx["items"]),
        ("non_xui", "distinct_sources"): len(exp_nx),
        ("non_xui", "sources_without_spine_declaration"): len(exp_nx_spineless),
        ("absent_counterparts", "spine_declarations_without_e02_node"):
            len(exp_absent),
    }
    bad = [k for k, v in exp.items() if jr[k[0]][k[1]] != v]
    check("summary join_reconciliation equals the independent rebuild",
          not bad, str(bad))

    oc = art["unmatched"]["counts"]
    exp_oc = {
        "function_signature_nodes_not_attached": len(exp_funcsig),
        "spine_declarations_without_e02_node": len(exp_absent),
        "e02_named_type_nodes_without_spine_declaration":
            len(exp_named_spineless),
        "non_xui_reference_sources_without_spine_declaration":
            len(exp_nx_spineless),
    }
    check("unmatched.json counts equal the independent rebuild",
          all(oc[k] == v for k, v in exp_oc.items()))
    tc = art["type_neighborhoods"]["counts"]
    exp_tc = {
        "spine_declarations": len(dossiers),
        "named_type_neighborhoods_attached": len(exp_named),
        "function_signature_nodes_joined_not_attached": len(exp_funcsig),
        "spine_declarations_without_e02_node": len(exp_absent),
        "outgoing_site_edges_carried": len(exp_named_source),
        "incoming_site_edges_carried": len(fwd),
        "non_xui_reference_facts": len(e_nx["items"]),
    }
    check("type_neighborhoods.json counts equal the independent rebuild",
          all(tc[k] == v for k, v in exp_tc.items()))

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent key/count rebuild, inversion and "
          "one-to-one accounting checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
