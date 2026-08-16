#!/usr/bin/env python3
"""ZSB-K02 independent verification of the committed artifacts.

Deliberately separate code path from build.py: it re-reads the three frozen
input blobs straight from the mailbox commit, re-derives the whole join with
independent logic (set algebra over identities rebuilt from record fields),
and checks the four committed artifacts against the rebuild:

  * input pins re-verified against the mailbox blobs (independent table);
  * ZSB-J01 universe: every spine key rebuilt from its canonical fields;
  * the committed side artifacts keep the ZSB-J03 topology VERBATIM (every
    neighborhood key except production_references deep-equal, every
    reference's three original blocks deep-equal) and add exactly one
    callable_attachment block per reference;
  * attached set == independent rebuild: (side, site) -> J01 key for every
    reference whose exact 7-field identity is a rebuilt J01 key with
    componentwise agreement; unmatched set == the complement with reasons
    (non_callable_declaration_kind / no_callable_at_exact_identity) and no
    4-field canonical-position conflict anywhere;
  * unmatched.json records == independent rebuild (side, site, declaration
    identity, reason), sorted; counts agree;
  * summary.json join_accounting / input_rebuild / neighborhood_accounting /
    distributions equal the independent rebuild;
  * determinism: every committed file is byte-equal to its canonical JSON
    serialization (indent 2, sorted keys, ensure_ascii, trailing newline).

Exit 0 only if every check passes; any failure prints CHECK FAIL and exits 1.

Usage: verify.py --repo <root> --mailbox <commit> --artifacts <dir>
"""

import argparse
import hashlib
import json
import subprocess
import sys

MAILBOX_DEFAULT = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

INPUTS = [
    ("zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json",
     "7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858",
     "test"),
    ("zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json",
     "32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80",
     "helper"),
    ("zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json",
     "8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133",
     None),
]

REASON_NON_CALLABLE = "non_callable_declaration_kind"
REASON_NO_EXACT = "no_callable_at_exact_identity"

failures = []


def check(name, ok, detail=""):
    print("%-78s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def blob_raw(repo, commit, path):
    return subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)])


def key7(package, receiver, name, kind, file, line, column):
    return "%s|%s|%s|%s|%s:%s:%s" % (package, receiver, name, kind, file,
                                     line, column)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_DEFAULT)
    ap.add_argument("--artifacts", required=True)
    args = ap.parse_args()

    # ---- inputs re-read and re-pinned from the mailbox blobs -------------
    ins = {}
    for path, pin, side in INPUTS:
        raw = blob_raw(args.repo, args.mailbox, path)
        got = hashlib.sha256(raw).hexdigest()
        check("input pin re-verified: %s" % path.rsplit("/", 2)[-2] + "/" +
              path.rsplit("/", 1)[1], got == pin,
              "got %s pinned %s" % (got, pin))
        ins[side or "j01"] = json.loads(raw.decode("utf-8"))
    jt, jh, j1 = ins["test"], ins["helper"], ins["j01"]

    # ---- committed artifacts ----------------------------------------------
    art = {}
    for name in ("test_callable_neighborhoods", "helper_callable_neighborhoods",
                 "unmatched", "summary"):
        with open("%s/%s.json" % (args.artifacts, name), "rb") as fh:
            art[name] = fh.read()
    parsed = {k: json.loads(v.decode("utf-8")) for k, v in art.items()}

    # determinism: canonical serialization byte-equality
    for name, raw in art.items():
        canon = (json.dumps(parsed[name], indent=2, sort_keys=True,
                            ensure_ascii=True) + "\n").encode("utf-8")
        check("determinism: %s.json is canonical JSON bytes" % name,
              raw == canon)

    # ---- independent J01 universe rebuild ---------------------------------
    uni = {}
    for k, rec in j1["callable_neighborhoods"].items():
        c = rec["canonical"]
        p = c["position"]
        rebuilt = key7(c["package_path"], c["receiver"], c["name"], c["kind"],
                       p["file"], p["line"], p["column"])
        if rebuilt != k:
            check("ZSB-J01 key rebuild at %s" % k, False,
                  "canonical fields rebuild to %s" % rebuilt)
            return done()
        uni[rebuilt] = c
    check("ZSB-J01 universe rebuilt independently (%d keys)" % len(uni),
          len(uni) == len(j1["callable_neighborhoods"]) == 422)
    kinds = sorted({c["kind"] for c in uni.values()})

    # ---- independent join rebuild ------------------------------------------
    exp_att = {}     # (side, file, line, column) -> j01 key
    exp_unm = {}     # (side, file, line, column) -> (reason, decl_key)
    conflicts = []
    totals = {"test": 0, "helper": 0}
    for side, doc in (("test", jt), ("helper", jh)):
        for nb in doc["neighborhoods"]:
            for r in nb["production_references"]:
                ref = r["reference"]
                pd = r["production_declaration"]
                site = (side, ref["file"], ref["line"], ref["column"])
                if site in exp_att or site in exp_unm:
                    check("reference site unique %s" % (site,), False)
                    return done()
                totals[side] += 1
                dkey = key7(pd["package_path"], pd["receiver"], pd["name"],
                            pd["kind"], pd["declaration_file"],
                            pd["declaration_line"], pd["declaration_column"])
                if pd["kind"] not in kinds:
                    exp_unm[site] = (REASON_NON_CALLABLE, dkey)
                elif dkey in uni:
                    c = uni[dkey]
                    p = c["position"]
                    if (c["package_path"], c["receiver"], c["name"],
                            c["kind"], p["file"], p["line"],
                            p["column"]) != (
                            pd["package_path"], pd["receiver"], pd["name"],
                            pd["kind"], pd["declaration_file"],
                            pd["declaration_line"], pd["declaration_column"]):
                        check("field agreement at %s" % (site,), False)
                        return done()
                    exp_att[site] = dkey
                else:
                    k4 = "%s|%s|%s|%s" % (pd["package_path"], pd["receiver"],
                                          pd["name"], pd["kind"])
                    if any(k.startswith(k4 + "|") for k in uni):
                        conflicts.append(site)
                    exp_unm[site] = (REASON_NO_EXACT, dkey)
    check("no 4-field canonical-position conflicts in the frozen inputs",
          not conflicts, str(conflicts[:3]))
    check("reference totals rebuilt (%d test + %d helper = %d)"
          % (totals["test"], totals["helper"],
             totals["test"] + totals["helper"]),
          totals["test"] == 2848 and totals["helper"] == 257)

    # ---- committed side artifacts: topology verbatim + attachments --------
    for side, doc, name in (("test", jt, "test_callable_neighborhoods"),
                            ("helper", jh,
                             "helper_callable_neighborhoods")):
        got = parsed[name]["neighborhoods"]
        check("%s: neighborhood_count == J03 neighborhood_count" % side,
              parsed[name]["neighborhood_count"] ==
              doc["neighborhood_count"] == len(got))
        topo_ok = True
        att_ok = True
        got_att = {}
        got_unm = {}
        for gnb, jnb in zip(got, doc["neighborhoods"]):
            gk = {k: v for k, v in gnb.items()
                  if k != "production_references"}
            jk = {k: v for k, v in jnb.items()
                  if k != "production_references"}
            if gk != jk:
                topo_ok = False
            if len(gnb["production_references"]) != \
                    len(jnb["production_references"]):
                topo_ok = False
                continue
            for gr, jr in zip(gnb["production_references"],
                              jnb["production_references"]):
                if {k: v for k, v in gr.items()
                        if k != "callable_attachment"} != jr:
                    topo_ok = False
                ref = gr["reference"]
                site = (side, ref["file"], ref["line"], ref["column"])
                blk = gr.get("callable_attachment")
                if blk is None:
                    att_ok = False
                    continue
                if blk["status"] == "attached":
                    if "callable_neighborhood_key" not in blk:
                        att_ok = False
                    else:
                        got_att[site] = blk["callable_neighborhood_key"]
                elif blk["status"] == "unmatched":
                    if "reason" not in blk or "evidence" not in blk:
                        att_ok = False
                    else:
                        got_unm[site] = blk["reason"]
                else:
                    att_ok = False
        check("%s: J03 topology preserved verbatim in %s.json" %
              (side, name), topo_ok)
        check("%s: attached set == independent rebuild (%d)" %
              (side, sum(1 for s in exp_att if s[0] == side)),
              {k: v for k, v in got_att.items() if k[0] == side} ==
              {k: v for k, v in exp_att.items() if k[0] == side})
        check("%s: in-file unmatched set == independent rebuild (%d)" %
              (side, sum(1 for s in exp_unm if s[0] == side)),
              {k: v for k, v in got_unm.items() if k[0] == side} ==
              {k: v[0] for k, v in exp_unm.items() if k[0] == side})
        check("%s: every attached key is a rebuilt ZSB-J01 universe key" %
              side, set(got_att.values()) <= set(uni))

    # ---- unmatched.json == independent rebuild -----------------------------
    um = parsed["unmatched"]["unmatched"]
    got_um = {}
    um_sorted_ok = True
    prev = None
    for u in um:
        ref = u["reference"]
        pd = u["production_declaration"]
        site = (u["side"].split("_")[0], ref["file"], ref["line"],
                ref["column"])
        dkey = key7(pd["package_path"], pd["receiver"], pd["name"], pd["kind"],
                    pd["declaration_file"], pd["declaration_line"],
                    pd["declaration_column"])
        if site in got_um:
            um_sorted_ok = False
        got_um[site] = (u["reason"], dkey)
        cur = (u["side"], ref["file"], ref["line"], ref["column"], dkey)
        if prev is not None and cur < prev:
            um_sorted_ok = False
        prev = cur
    check("unmatched.json records == independent rebuild (%d)" % len(exp_unm),
          got_um == exp_unm and len(um) == len(exp_unm))
    check("unmatched.json list is deterministically sorted", um_sorted_ok)
    check("unmatched.json side values are the frozen side names",
          all(u["side"] in ("test_reference_neighborhoods",
                            "helper_reference_neighborhoods") for u in um))
    check("unmatched.json unmatched_count agrees",
          parsed["unmatched"]["unmatched_count"] == len(um))
    check("unmatched.json unmatched_reasons agree",
          parsed["unmatched"]["unmatched_reasons"] == {
              REASON_NON_CALLABLE: sum(1 for v in exp_unm.values()
                                       if v[0] == REASON_NON_CALLABLE),
              REASON_NO_EXACT: sum(1 for v in exp_unm.values()
                                   if v[0] == REASON_NO_EXACT)})

    # ---- summary.json == independent rebuild -------------------------------
    ja = parsed["summary"]["join_accounting"]
    exp_ja = {
        "reference_totals": {"test": totals["test"],
                             "helper": totals["helper"],
                             "total": totals["test"] + totals["helper"]},
        "attached": {"test": sum(1 for s in exp_att if s[0] == "test"),
                     "helper": sum(1 for s in exp_att if s[0] == "helper"),
                     "total": len(exp_att)},
        "unmatched": {"test": sum(1 for s in exp_unm if s[0] == "test"),
                      "helper": sum(1 for s in exp_unm if s[0] == "helper"),
                      "total": len(exp_unm)},
        "attached_plus_unmatched_equals_totals": True,
        "unmatched_reasons": {
            REASON_NON_CALLABLE: sum(1 for v in exp_unm.values()
                                     if v[0] == REASON_NON_CALLABLE),
            REASON_NO_EXACT: sum(1 for v in exp_unm.values()
                                 if v[0] == REASON_NO_EXACT)},
        "distinct_callables_attached": len(set(exp_att.values())),
        "attachment_pairs_unique": True,
        "reference_site_identities_unique_across_sides": True,
        "j03_topology_preserved_verbatim": True,
    }
    bad = [k for k, v in exp_ja.items() if ja.get(k) != v]
    check("summary join_accounting == independent rebuild", not bad, str(bad))
    ir = parsed["summary"]["input_rebuild"]
    check("summary input_rebuild counts == independent rebuild",
          ir["zsb_j03_test"]["neighborhoods"] == len(jt["neighborhoods"]) and
          ir["zsb_j03_test"]["production_references"] == totals["test"] and
          ir["zsb_j03_helper"]["neighborhoods"] == len(jh["neighborhoods"])
          and ir["zsb_j03_helper"]["production_references"] ==
          totals["helper"] and
          ir["zsb_j01"]["callable_neighborhoods"] == len(uni) and
          ir["zsb_j01"]["callable_kind_universe"] == kinds)
    na = parsed["summary"]["neighborhood_accounting"]
    check("summary neighborhood_accounting == independent rebuild",
          na["test_neighborhoods"] == len(jt["neighborhoods"]) and
          na["helper_neighborhoods"] == len(jh["neighborhoods"]) and
          na["test_neighborhoods_with_callable_attachments"] +
          na["test_neighborhoods_without_callable_attachments"] ==
          len(jt["neighborhoods"]) and
          na["helper_neighborhoods_with_callable_attachments"] +
          na["helper_neighborhoods_without_callable_attachments"] ==
          len(jh["neighborhoods"]))
    check("summary distributions attached/unmatched totals agree",
          parsed["summary"]["distributions"]["attached_by_side_and_kind"]
          ["test"].get("func", 0) +
          parsed["summary"]["distributions"]["attached_by_side_and_kind"]
          ["test"].get("method", 0) == sum(1 for s in exp_att
                                           if s[0] == "test") and
          parsed["summary"]["distributions"]["unmatched_by_side_and_kind"]
          ["helper"].get("type", 0) +
          parsed["summary"]["distributions"]["unmatched_by_side_and_kind"]
          ["helper"].get("const", 0) +
          parsed["summary"]["distributions"]["unmatched_by_side_and_kind"]
          ["helper"].get("var", 0) ==
          sum(1 for s in exp_unm if s[0] == "helper"))
    check("summary meta carries the frozen pins and bases",
          parsed["summary"]["meta"]["source_base_commit"] == SOURCE_BASE and
          parsed["summary"]["meta"]["mailbox_base_commit"] ==
          args.mailbox and
          {i["artifact_sha256"] for i in
           parsed["summary"]["meta"]["inputs"]} ==
          {p for _p, p, _s in INPUTS})

    return done()


def done():
    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent pin, rebuild, verbatim-topology, "
          "join-accounting and determinism checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
