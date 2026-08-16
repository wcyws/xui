#!/usr/bin/env python3
"""ZSB-K06 independent verification: key/count rebuild, exact-join rebuild
and one-to-one accounting, written as a deliberately separate code path
from build.py.

It re-reads the three frozen input blobs straight from the mailbox commit,
re-derives every join set with independent logic (set algebra over rebuilt
key universes, never reusing build.py functions), and checks the five
committed artifacts against the rebuild:

  * every artifact file is in canonical byte form (byte-stable
    serialization: the exact file bytes equal the canonical re-dump of
    their parsed content);
  * meta.inputs carries the three frozen pins;
  * test_path_history.json: one record per ZSB-J03 test neighborhood; the
    joined set is exactly the neighborhoods whose entrypoint file is a
    ZSB-J05 paths key (independent rebuild); every record carries the
    frozen J03 neighborhood verbatim (canonical-dump equality) and the
    attached ZSB-J05 record is byte-equal to the frozen paths entry;
  * helper_path_history.json: the same for the 145 helper neighborhoods;
  * referenced_production_paths.json: one record per distinct production
    declaration file (independent rebuild from BOTH J03 inputs);
    declaration lists, per-source site counts, referencing entrypoint ids
    and helper identities equal the independent rebuild; the attached
    ZSB-J05 record is byte-equal;
  * unmatched.json: per-category counts and (path, identity) sets equal
    the independent rebuild;
  * summary.json: every count equals the independent rebuild; partitions
    joined + unmatched == totals hold per category;
  * with --rebuild: two fresh isolated builds into throwaway temp dirs are
    byte-identical to each other AND to the committed artifacts.

Exit 0 only if every check passes; any failure prints CHECK FAIL and
exits 1.

Usage: verify.py --repo <root> --mailbox <commit> --artifacts <dir>
                 [--rebuild]
"""

import argparse
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile

TEST_ARTIFACT = "zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json"
HELPER_ARTIFACT = "zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json"
J05_ARTIFACT = "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"

PINS = {
    TEST_ARTIFACT:
        "7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858",
    HELPER_ARTIFACT:
        "32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80",
    J05_ARTIFACT:
        "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a",
}

OUTPUT_NAMES = ("test_path_history.json", "helper_path_history.json",
                "referenced_production_paths.json", "unmatched.json",
                "summary.json")

failures = []


def check(name, ok, detail=""):
    print("%-76s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def canonical(obj):
    return json.dumps(obj, indent=2, sort_keys=True, ensure_ascii=True)


def blob(repo, commit, path):
    raw = subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)])
    return json.loads(raw.decode("utf-8"))


def hkey(hp):
    return "%s:%s:%s:%s" % (hp["file"], hp["line"], hp["column"],
                            hp["name"])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", required=True)
    ap.add_argument("--artifacts", required=True)
    ap.add_argument("--rebuild", action="store_true",
                    help="also prove two fresh isolated builds are "
                         "byte-identical to the committed artifacts")
    args = ap.parse_args()

    test_doc = blob(args.repo, args.mailbox, TEST_ARTIFACT)
    helper_doc = blob(args.repo, args.mailbox, HELPER_ARTIFACT)
    j05 = blob(args.repo, args.mailbox, J05_ARTIFACT)
    j05_keys = set(j05["paths"])

    art = {}
    raw_ok = True
    for name in OUTPUT_NAMES:
        path = os.path.join(args.artifacts, name)
        if not os.path.exists(path):
            check("artifact present: %s" % name, False)
            raw_ok = False
            continue
        with open(path, "rb") as fh:
            raw = fh.read()
        art[name] = json.loads(raw.decode("utf-8"))
        if raw != (canonical(art[name]) + "\n").encode("utf-8"):
            check("canonical byte form: %s" % name, False)
            raw_ok = False
    if not raw_ok:
        print("\nVERIFY FAILED: artifact set incomplete or not canonical")
        return 1
    check("all 5 artifacts present and in canonical byte form", True)

    # ---- meta pins ----
    pins_ok = True
    for doc_name in OUTPUT_NAMES:
        inputs = art[doc_name]["meta"]["inputs"]
        got = {i["artifact_path"]: i["artifact_sha256"] for i in inputs}
        if got != PINS:
            pins_ok = False
    check("meta.inputs of every artifact carries the three frozen pins",
          pins_ok)

    # ---- independent key-universe rebuild ----
    test_hoods = test_doc["neighborhoods"]
    helper_hoods = helper_doc["neighborhoods"]
    test_ids = {n["entrypoint"]["entrypoint_id"] for n in test_hoods}
    check("J03 test key universe rebuilt: %d entrypoint ids, unique"
          % len(test_ids),
          len(test_ids) == len(test_hoods) ==
          test_doc["neighborhood_count"])
    helper_ids = {hkey(n["helper"]) for n in helper_hoods}
    check("J03 helper key universe rebuilt: %d helper identities, unique"
          % len(helper_ids),
          len(helper_ids) == len(helper_hoods) ==
          helper_doc["neighborhood_count"])

    prod = {}
    for n in test_hoods:
        for r in n["production_references"]:
            d = r["production_declaration"]
            e = prod.setdefault(d["declaration_file"], {
                "decl": set(), "t": 0, "h": 0, "eps": set(), "hps": set()})
            e["decl"].add(canonical(d))
            e["t"] += 1
            e["eps"].add(n["entrypoint"]["entrypoint_id"])
    for n in helper_hoods:
        for r in n["production_references"]:
            d = r["production_declaration"]
            e = prod.setdefault(d["declaration_file"], {
                "decl": set(), "t": 0, "h": 0, "eps": set(), "hps": set()})
            e["decl"].add(canonical(d))
            e["h"] += 1
            e["hps"].add(hkey(n["helper"]))
    check("production path universe rebuilt: %d distinct declaration files"
          % len(prod), True)

    # ---- test_path_history.json ----
    t_out = art["test_path_history.json"]
    exp_test_joined = {n["entrypoint"]["entrypoint_id"] for n in test_hoods
                       if n["entrypoint"]["file"] in j05_keys}
    got_test_joined = {r["entrypoint"]["entrypoint_id"]
                       for r in t_out["neighborhoods"]}
    check("test joined set == independent rebuild (%d)" % len(exp_test_joined),
          got_test_joined == exp_test_joined)
    check("test joined_count field agrees",
          t_out["joined_count"] == len(got_test_joined))
    check("test neighborhood_count field == frozen total",
          t_out["neighborhood_count"] == len(test_hoods))

    src_test = {n["entrypoint"]["entrypoint_id"]: n for n in test_hoods}
    verbatim_ok = True
    j05_attach_ok = True
    nav_ok = True
    for rec in t_out["neighborhoods"]:
        eid = rec["entrypoint"]["entrypoint_id"]
        mine = {k: v for k, v in rec.items()
                if k != "path_history_navigation"}
        if canonical(mine) != canonical(src_test[eid]):
            verbatim_ok = False
        nav = rec["path_history_navigation"]
        if nav["join_status"] != "joined_exact_j05_path_key" or \
                nav["path"] != rec["entrypoint"]["file"] or \
                nav["category"] != "test_entrypoint_file":
            nav_ok = False
        if canonical(nav.get("j05_path_record")) != \
                canonical(j05["paths"].get(nav["path"])):
            j05_attach_ok = False
    check("every test record carries its frozen J03 neighborhood verbatim",
          verbatim_ok)
    check("every test record's navigation block is exact-path joined",
          nav_ok)
    check("every attached J05 record is byte-equal to the frozen entry",
          j05_attach_ok)

    # ---- helper_path_history.json ----
    h_out = art["helper_path_history.json"]
    exp_helper_joined = {hkey(n["helper"]) for n in helper_hoods
                         if n["helper"]["file"] in j05_keys}
    got_helper_joined = {hkey(r["helper"]) for r in h_out["neighborhoods"]}
    check("helper joined set == independent rebuild (%d)"
          % len(exp_helper_joined),
          got_helper_joined == exp_helper_joined)
    check("helper joined_count field agrees",
          h_out["joined_count"] == len(got_helper_joined))
    check("helper neighborhood_count field == frozen total",
          h_out["neighborhood_count"] == len(helper_hoods))

    src_helper = {hkey(n["helper"]): n for n in helper_hoods}
    verbatim_ok = True
    j05_attach_ok = True
    nav_ok = True
    for rec in h_out["neighborhoods"]:
        hid = hkey(rec["helper"])
        mine = {k: v for k, v in rec.items()
                if k != "path_history_navigation"}
        if canonical(mine) != canonical(src_helper[hid]):
            verbatim_ok = False
        nav = rec["path_history_navigation"]
        if nav["join_status"] != "joined_exact_j05_path_key" or \
                nav["path"] != rec["helper"]["file"] or \
                nav["category"] != "helper_file":
            nav_ok = False
        if canonical(nav.get("j05_path_record")) != \
                canonical(j05["paths"].get(nav["path"])):
            j05_attach_ok = False
    check("every helper record carries its frozen J03 neighborhood "
          "verbatim", verbatim_ok)
    check("every helper record's navigation block is exact-path joined",
          nav_ok)
    check("every attached J05 record is byte-equal to the frozen entry",
          j05_attach_ok)

    # ---- referenced_production_paths.json ----
    p_out = art["referenced_production_paths.json"]
    exp_prod_joined = {p for p in prod if p in j05_keys}
    got_prod_joined = {r["path"] for r in p_out["paths"]}
    check("production path joined set == independent rebuild (%d)"
          % len(exp_prod_joined), got_prod_joined == exp_prod_joined)
    check("production path records unique and sorted",
          [r["path"] for r in p_out["paths"]] ==
          sorted(r["path"] for r in p_out["paths"]))
    decl_ok = True
    attr_ok = True
    j05_attach_ok = True
    for rec in p_out["paths"]:
        e = prod[rec["path"]]
        if {canonical(d) for d in
                rec["referenced_by"]["production_declarations"]} != e["decl"]:
            decl_ok = False
        rb = rec["referenced_by"]
        if rb["production_declaration_count"] != len(e["decl"]) or \
                rb["reference_site_count"] != e["t"] + e["h"] or \
                rb["reference_sites_by_source"].get(TEST_ARTIFACT, 0) != e["t"] or \
                rb["reference_sites_by_source"].get(HELPER_ARTIFACT, 0) != e["h"] or \
                set(rb["referencing_entrypoint_ids"]) != e["eps"] or \
                set(rb["referencing_helper_identities"]) != e["hps"]:
            attr_ok = False
        nav = rec["path_history_navigation"]
        if nav["join_status"] != "joined_exact_j05_path_key" or \
                nav["path"] != rec["path"] or \
                nav["category"] != "production_reference_path":
            attr_ok = False
        if canonical(nav.get("j05_path_record")) != \
                canonical(j05["paths"].get(rec["path"])):
            j05_attach_ok = False
    check("production declarations verbatim + counts equal the rebuild",
          decl_ok)
    check("production attribution (sites, entrypoints, helpers) == rebuild",
          attr_ok)
    check("every attached J05 record is byte-equal to the frozen entry",
          j05_attach_ok)

    # ---- unmatched.json ----
    u = art["unmatched.json"]
    exp_unmatched = {
        "test_entrypoint_file":
            {(n["entrypoint"]["entrypoint_id"], n["entrypoint"]["file"])
             for n in test_hoods
             if n["entrypoint"]["file"] not in j05_keys},
        "helper_file":
            {(hkey(n["helper"]), n["helper"]["file"]) for n in helper_hoods
             if n["helper"]["file"] not in j05_keys},
        "production_reference_path":
            {(p, p) for p in prod if p not in j05_keys},
    }
    got_unmatched = {"test_entrypoint_file": set(), "helper_file": set(),
                     "production_reference_path": set()}
    reasons_ok = True
    for rec in u["unmatched"]:
        if rec["category"] == "test_entrypoint_file":
            got_unmatched["test_entrypoint_file"].add(
                (rec["evidence"]["entrypoint_id"], rec["path"]))
        elif rec["category"] == "helper_file":
            got_unmatched["helper_file"].add(
                (rec["evidence"]["helper_identity"], rec["path"]))
        else:
            got_unmatched["production_reference_path"].add(
                (rec["path"], rec["path"]))
        if "no ZSB-J05 paths key" not in rec.get("reason", ""):
            reasons_ok = False
    check("unmatched per-category sets == independent rebuild "
          "(test %d, helper %d, production %d)"
          % tuple(len(exp_unmatched[c]) for c in
                  ("test_entrypoint_file", "helper_file",
                   "production_reference_path")),
          got_unmatched == exp_unmatched)
    check("unmatched.json counts block == rebuild",
          u["counts"] == {c: len(exp_unmatched[c]) for c in exp_unmatched}
          and u["unmatched_count"] == len(u["unmatched"]))
    check("every unmatched record carries an explicit no-exact-key reason",
          reasons_ok)

    # ---- summary.json ----
    s = art["summary.json"]
    exp_counts = {
        "j03_test_neighborhoods": {
            "total": len(test_hoods),
            "joined": len(exp_test_joined),
            "unmatched": len(test_hoods) - len(exp_test_joined)},
        "j03_test_entrypoint_files": {
            "distinct": len({n["entrypoint"]["file"] for n in test_hoods}),
            "joined": len({n["entrypoint"]["file"] for n in test_hoods
                           if n["entrypoint"]["file"] in j05_keys}),
            "unmatched": len({n["entrypoint"]["file"] for n in test_hoods
                              if n["entrypoint"]["file"] not in j05_keys})},
        "j03_helper_neighborhoods": {
            "total": len(helper_hoods),
            "joined": len(exp_helper_joined),
            "unmatched": len(helper_hoods) - len(exp_helper_joined)},
        "j03_helper_files": {
            "distinct": len({n["helper"]["file"] for n in helper_hoods}),
            "joined": len({n["helper"]["file"] for n in helper_hoods
                           if n["helper"]["file"] in j05_keys}),
            "unmatched": len({n["helper"]["file"] for n in helper_hoods
                              if n["helper"]["file"] not in j05_keys})},
        "production_reference_paths": {
            "distinct": len(prod),
            "joined": len(exp_prod_joined),
            "unmatched": len(prod) - len(exp_prod_joined)},
        "production_reference_sites": {
            "total": sum(e["t"] + e["h"] for e in prod.values()),
            "from_test_neighborhoods": sum(e["t"] for e in prod.values()),
            "from_helper_neighborhoods": sum(e["h"] for e in prod.values()),
            "on_joined_paths": sum(e["t"] + e["h"] for p, e in prod.items()
                                   if p in j05_keys),
            "on_unmatched_paths": sum(e["t"] + e["h"] for p, e in
                                      prod.items() if p not in j05_keys)},
        "test_file_scope": {
            "distinct_test_go_files":
                len({n["entrypoint"]["file"] for n in test_hoods} |
                    {n["helper"]["file"] for n in helper_hoods})},
        "j05_paths": {
            "total": len(j05_keys),
            "joined_by_any_category":
                len(({n["entrypoint"]["file"] for n in test_hoods} |
                     {n["helper"]["file"] for n in helper_hoods} |
                     set(prod)) & j05_keys),
            "never_joined_by_this_task":
                len(j05_keys -
                    (({n["entrypoint"]["file"] for n in test_hoods} |
                      {n["helper"]["file"] for n in helper_hoods} |
                      set(prod)) & j05_keys))},
    }
    bad = [c for c in exp_counts if s["counts"].get(c) != exp_counts[c]]
    check("summary counts equal the independent rebuild", not bad, str(bad))
    partitions_ok = all(
        s["counts"][c]["joined"] + s["counts"][c]["unmatched"] ==
        s["counts"][c]["total"]
        for c in ("j03_test_neighborhoods", "j03_helper_neighborhoods")
    ) and (
        s["counts"]["production_reference_paths"]["joined"] +
        s["counts"]["production_reference_paths"]["unmatched"] ==
        s["counts"]["production_reference_paths"]["distinct"]
    ) and (
        s["counts"]["production_reference_sites"]["on_joined_paths"] +
        s["counts"]["production_reference_sites"]["on_unmatched_paths"] ==
        s["counts"]["production_reference_sites"]["total"])
    check("partitions joined + unmatched == totals per category",
          partitions_ok)

    # ---- optional: two fresh isolated builds are byte-identical ----
    if args.rebuild:
        tool = os.path.join(os.path.dirname(os.path.abspath(__file__)),
                            "build.py")
        tmp = tempfile.mkdtemp(prefix="zsb-k06-verify.")
        try:
            digests = []
            for run in ("a", "b"):
                out_dir = os.path.join(tmp, "run-" + run)
                subprocess.check_call(
                    [sys.executable, tool, "--repo", args.repo,
                     "--mailbox", args.mailbox, "--out-dir", out_dir],
                    stdout=subprocess.DEVNULL)
                run_digests = {}
                for name in OUTPUT_NAMES:
                    with open(os.path.join(out_dir, name), "rb") as fh:
                        run_digests[name] = \
                            hashlib.sha256(fh.read()).hexdigest()
                digests.append(run_digests)
            identical = digests[0] == digests[1]
            check("two fresh isolated builds are byte-identical", identical)
            committed = {}
            for name in OUTPUT_NAMES:
                with open(os.path.join(args.artifacts, name), "rb") as fh:
                    committed[name] = \
                        hashlib.sha256(fh.read()).hexdigest()
            check("fresh builds are byte-equal to the committed artifacts",
                  identical and digests[0] == committed)
        finally:
            shutil.rmtree(tmp, ignore_errors=True)

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent key-universe, exact-join, verbatim, "
          "accounting and canonical-form checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
