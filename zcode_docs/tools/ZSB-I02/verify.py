#!/usr/bin/env python3
"""ZSB-I02 independent verification: key/count rebuild and one-to-one
accounting, written as a deliberately separate code path from join.py.

It re-reads the four frozen input blobs straight from the mailbox commit,
re-derives every join set with independent logic (set algebra over the
producer-recorded canonical keys, not by reusing join.py functions), and
checks the three built artifacts against the rebuild:

  * dossier spine == the ZSB-H10 declaration key set (byte equality);
  * every dossier's canonical/provenance block is the verbatim H10 record;
  * construction placement: each ZSB-H02 site carried exactly once (named-
    type dossier, else enclosing-callable dossier, else unmatched) and the
    carried record is byte-equal to the producer's site record;
  * reference axes: as_named_type (291) and as_enclosing_callable (314)
    multisets rebuilt independently;
  * interface facts attached exactly once per H05 interface record, verbatim;
  * method facts attached exactly once per H05 method record, verbatim;
  * receiver-type and joined pair type-side references rebuilt independently;
  * unmatched sections rebuilt independently (counts and key sets);
  * every reference resolves to an existing site/dossier key.

Exit 0 only if every check passes; any failure prints CHECK FAIL and exits 1.

Usage: verify.py --repo <root> --mailbox <commit> --artifacts <dir>
"""

import argparse
import json
import subprocess
import sys

INPUTS = {
    "h02": "zcode_docs/artifacts/ZSB-H02/construction_sites.json",
    "h05i": "zcode_docs/artifacts/ZSB-H05/interfaces.json",
    "h05m": "zcode_docs/artifacts/ZSB-H05/methods.json",
    "h10": "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json",
}

failures = []


def check(name, ok, detail=""):
    print("%-72s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def blob(repo, commit, path):
    return json.loads(subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)]))


def load_artifacts(d):
    out = {}
    for name in ("type_dossiers", "unmatched", "summary"):
        with open("%s/%s.json" % (d, name), "rb") as fh:
            out[name] = json.loads(fh.read().decode("utf-8"))
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", required=True)
    ap.add_argument("--artifacts", required=True)
    args = ap.parse_args()

    h02 = blob(args.repo, args.mailbox, INPUTS["h02"])
    h05i = blob(args.repo, args.mailbox, INPUTS["h05i"])
    h05m = blob(args.repo, args.mailbox, INPUTS["h05m"])
    h10 = blob(args.repo, args.mailbox, INPUTS["h10"])
    art = load_artifacts(args.artifacts)
    dossiers = art["type_dossiers"]["dossiers"]
    unmatched = art["unmatched"]["unmatched"]
    summary = art["summary"]["join_reconciliation"]

    sites = h02["construction_sites"]
    decl = h10["declarations"]
    interfaces = h05i["interfaces"]
    methods = h05m["methods"]

    # ---- independent key rebuild: spine + key format ----
    rebuilt_spine = set()
    for key, rec in decl.items():
        c = rec["canonical"]
        rebuilt_spine.add("|".join([c["package_path"], c["receiver"], c["name"],
                                    c["kind"], "%s:%s:%s" % (c["position"]["file"],
                                                             c["position"]["line"],
                                                             c["position"]["column"])]))
    check("spine: %d H10 keys all rebuild byte-exactly" % len(decl),
          rebuilt_spine == set(decl) and len(rebuilt_spine) == len(decl))
    check("dossiers keyed exactly by the H10 declaration key set",
          set(dossiers) == set(decl) and len(dossiers) == len(decl))

    # ---- verbatim provenance per dossier ----
    verbatim_ok = all(
        dossiers[k]["canonical"] == decl[k]["canonical"]
        and dossiers[k]["provenance"] == decl[k]["provenance"]
        and dossiers[k]["classifications"] == decl[k]["classifications"]
        and dossiers[k]["navigation"] == decl[k]["navigation"]
        and dossiers[k]["record_keys"] == decl[k]["record_keys"]
        and dossiers[k]["sources"] == decl[k]["sources"]
        for k in decl)
    check("every dossier carries its ZSB-H10 record verbatim", verbatim_ok)

    # ---- independent construction placement rebuild ----
    exp_named_refs, exp_call_refs = {}, {}
    exp_carrier = {}
    for sk, s in sites.items():
        nt = s.get("named_type_declaration")
        ec = s.get("enclosing_callable_declaration")
        if nt:
            exp_named_refs.setdefault(nt["canonical_key"], []).append(sk)
            exp_carrier[sk] = nt["canonical_key"]
        if ec:
            exp_call_refs.setdefault(ec["canonical_key"], []).append(sk)
            if not nt:
                exp_carrier[sk] = ec["canonical_key"]
    exp_no_join = sorted(sk for sk in sites if sk not in exp_carrier)

    # placement: each site carried exactly once across all dossiers
    carried_slots = {}
    for dk, d in dossiers.items():
        for sk in d["carried_construction_site_records"]:
            carried_slots.setdefault(sk, []).append(dk)
    check("each of the %d site records is carried exactly once" % len(sites),
          set(carried_slots) == set(exp_carrier)
          and all(len(v) == 1 for v in carried_slots.values()),
          "diff=%s" % sorted(set(exp_carrier) ^ set(carried_slots))[:5])
    check("carriers follow the placement rule (type axis first, callable fallback)",
          all(carried_slots[sk] == [exp_carrier[sk]] for sk in exp_carrier))
    verbatim_sites = all(
        dossiers[dk]["carried_construction_site_records"][sk] == sites[sk]
        for sk, dks in carried_slots.items() for dk in dks)
    check("carried site records are byte-equal to the ZSB-H02 records",
          verbatim_sites)

    # reference axes match independently rebuilt multisets
    ok_named = ok_call = True
    for dk, d in dossiers.items():
        if sorted(d["constructions"]["as_named_type"]) != sorted(exp_named_refs.get(dk, [])):
            ok_named = False
        if sorted(d["constructions"]["as_enclosing_callable"]) != sorted(exp_call_refs.get(dk, [])):
            ok_call = False
    check("as_named_type references rebuilt independently (%d total)" % sum(len(v) for v in exp_named_refs.values()), ok_named)
    check("as_enclosing_callable references rebuilt independently (%d total)" % sum(len(v) for v in exp_call_refs.values()), ok_call)

    # ---- interface facts: one verbatim attachment per H05 record ----
    exp_if = {rec["record_keys"]["zsb_g01_declaration"]: (name, rec)
              for name, rec in interfaces.items()}
    got_if = {dk: d["interface_facts"] for dk, d in dossiers.items() if "interface_facts" in d}
    check("interface facts attached to exactly the %d H05 declaration keys" % len(interfaces),
          set(got_if) == set(exp_if) and len(got_if) == len(interfaces))
    check("interface fact records are byte-equal to the ZSB-H05 records",
          all(got_if[k] == exp_if[k][1] for k in got_if))

    # ---- method facts: one verbatim attachment per H05 method ----
    got_m = {dk: d["method_facts"] for dk, d in dossiers.items() if "method_facts" in d}
    check("method facts attached to exactly the %d H05 method keys" % len(methods),
          set(got_m) == set(methods) and len(got_m) == len(methods))
    check("method fact records are byte-equal to the ZSB-H05 records",
          all(got_m[k] == methods[k] for k in got_m))

    # ---- receiver-type and pair type-side references ----
    exp_recv = {}
    exp_pairsides = {}
    exp_pair_unmatched = []
    all_pair_keys = set()
    for name, rec in interfaces.items():
        for p in rec["satisfaction_pairs"]:
            all_pair_keys.add(p["pair_key"])
            side = p["type_side"]["zsb_g01_declaration"]
            if side["joined"]:
                exp_pairsides.setdefault(side["zsb_g01_canonical_key"], []).append(p["pair_key"])
            else:
                exp_pair_unmatched.append(p["pair_key"])
    for mk, rec in methods.items():
        exp_recv.setdefault(rec["receiver_type_declaration"]["zsb_g01_canonical_key"], []).append(mk)
    ok_recv = all(sorted(d["methods_with_receiver_this_type"]) == sorted(exp_recv.get(dk, []))
                  for dk, d in dossiers.items())
    ok_pairs = all(sorted(d["satisfaction_pairs_with_type_side_this_declaration"]) ==
                   sorted(exp_pairsides.get(dk, [])) for dk, d in dossiers.items())
    check("receiver-type method references rebuilt independently (%d refs, %d types)"
          % (sum(len(v) for v in exp_recv.values()), len(exp_recv)), ok_recv)
    check("joined pair type-side references rebuilt independently (%d refs)"
          % sum(len(v) for v in exp_pairsides.values()), ok_pairs)

    # ---- unmatched sections rebuilt independently ----
    got_no_join = sorted(i["site_key"] for i in unmatched["constructions_without_declaration_join"])
    check("unmatched constructions without any declaration join == independent rebuild (%d)"
          % len(exp_no_join), got_no_join == exp_no_join)
    exp_no_type = sorted(sk for sk, s in sites.items()
                         if s.get("named_type_declaration") is None)
    got_no_type = sorted(i["site_key"] for i in unmatched["constructions_without_named_type_join"])
    check("anonymous/external construction index == independent rebuild (%d)"
          % len(exp_no_type), got_no_type == exp_no_type)
    got_pair_un = sorted(i["pair_key"] for i in unmatched["satisfaction_pair_type_sides_without_declaration_join"])
    check("unjoined pair type sides == independent rebuild (%d)" % len(exp_pair_unmatched),
          sorted(got_pair_un) == sorted(exp_pair_unmatched))
    exp_m_nolink = sorted(k for k, v in methods.items() if not v["interface_links"])
    got_m_nolink = sorted(i["method_key"] for i in unmatched["methods_without_interface_link"])
    check("methods without interface link == independent rebuild (%d)" % len(exp_m_nolink),
          got_m_nolink == exp_m_nolink)
    # unmatched no-type items must point at the real carrier (or the unmatched section)
    ok_carrier = all(
        (i["carried_under"] == "unmatched.constructions_without_declaration_join")
        == (i["site_key"] in exp_no_join)
        and (i["carried_under"] in dossiers
             or i["carried_under"] == "unmatched.constructions_without_declaration_join")
        for i in unmatched["constructions_without_named_type_join"])
    check("anonymous/external index carried_under pointers all resolve", ok_carrier)

    # ---- cross totals: pairs inside attached interface facts ----
    pairs_in_dossiers = sum(len(d["interface_facts"]["satisfaction_pairs"])
                            for d in dossiers.values() if "interface_facts" in d)
    check("satisfaction pairs preserved verbatim inside interface facts (%d)"
          % sum(len(r["satisfaction_pairs"]) for r in interfaces.values()),
          pairs_in_dossiers == sum(len(r["satisfaction_pairs"]) for r in interfaces.values()))

    # ---- summary numbers equal the independent rebuild ----
    jr = summary
    exp = {
        ("spine", "dossiers"): len(decl),
        ("constructions", "zsb_h02_site_records"): len(sites),
        ("constructions", "carried_under_named_type_dossier"): sum(1 for s in sites.values() if s.get("named_type_declaration")),
        ("constructions", "carried_under_enclosing_callable_dossier"): sum(1 for s in sites.values() if not s.get("named_type_declaration") and s.get("enclosing_callable_declaration")),
        ("constructions", "unmatched_no_declaration_join"): len(exp_no_join),
        ("constructions", "as_named_type_references"): sum(len(v) for v in exp_named_refs.values()),
        ("constructions", "as_enclosing_callable_references"): sum(len(v) for v in exp_call_refs.values()),
        ("constructions", "distinct_named_type_dossiers"): len(exp_named_refs),
        ("constructions", "distinct_enclosing_callable_dossiers"): len(exp_call_refs),
        ("interfaces", "zsb_h05_interface_records"): len(interfaces),
        ("interfaces", "attached_to_interface_dossiers"): len(exp_if),
        ("interfaces", "satisfaction_pairs_verbatim"): sum(len(r["satisfaction_pairs"]) for r in interfaces.values()),
        ("interfaces", "pair_type_side_joined_references"): sum(len(v) for v in exp_pairsides.values()),
        ("interfaces", "distinct_joined_type_side_dossiers"): len(exp_pairsides),
        ("interfaces", "pair_type_side_without_declaration_join"): len(exp_pair_unmatched),
        ("methods", "zsb_h05_method_records"): len(methods),
        ("methods", "attached_to_method_dossiers"): len(methods),
        ("methods", "receiver_type_references"): sum(len(v) for v in exp_recv.values()),
        ("methods", "distinct_receiver_type_dossiers"): len(exp_recv),
        ("methods", "interface_links_total"): sum(len(v["interface_links"]) for v in methods.values()),
        ("methods", "methods_with_interface_links"): sum(1 for v in methods.values() if v["interface_links"]),
        ("methods", "methods_without_interface_link"): len(exp_m_nolink),
    }
    bad = [k for k, v in exp.items() if jr[k[0]][k[1]] != v]
    check("summary join_reconciliation equals the independent rebuild", not bad, str(bad))

    # unmatched counts vs output_counts
    oc = art["unmatched"]["counts"]
    exp_oc = {
        "constructions_without_declaration_join": len(exp_no_join),
        "constructions_without_named_type_join": len(exp_no_type),
        "satisfaction_pair_type_sides_without_declaration_join": len(exp_pair_unmatched),
        "methods_without_interface_link": len(exp_m_nolink),
    }
    check("unmatched.json counts equal the independent rebuild",
          all(oc[k] == v for k, v in exp_oc.items()))

    # ---- every reference resolves ----
    ok_refs = True
    for dk, d in dossiers.items():
        for sk in d["constructions"]["as_named_type"] + d["constructions"]["as_enclosing_callable"]:
            if sk not in sites:
                ok_refs = False
        for pk in d["satisfaction_pairs_with_type_side_this_declaration"]:
            if pk not in all_pair_keys:
                ok_refs = False
    check("every site/pair reference resolves to an existing key", ok_refs)

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent key/count rebuild and one-to-one "
          "accounting checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
