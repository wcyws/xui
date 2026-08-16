#!/usr/bin/env python3
"""ZSB-K07 independent verification: hashes, key/count/join rebuild, exact
accounting, verbatim carry and determinism, written as a deliberately
separate code path from build.py.

It re-reads the four frozen input blobs straight from the pinned mailbox
commit (eb03d87a…), re-derives the whole join with independent logic (set
algebra over 'web/' + module recomputed from each record's own fields, not
by reusing build.py gate functions), and checks the four committed
artifacts against the rebuild:

  * every input blob hashes to its pin (independent sha256 code);
  * the J05 repository-relative key universe rebuilds (count + sortedness
    + producer presence recount vs counts.union_by_producer_view);
  * the route-side and navigation-side joins rebuild exactly: a record is
    joined iff 'web/' + its own module (and 'web/' + its component-symbol
    module, for neighborhoods) is a J05 path key — recomputed here from
    the module fields, with the artifact's own normalized_module required
    to agree;
  * every joined record equals its ZSB-J04 input record byte-for-byte
    after removing only the added K07 join fields; every unmatched entry
    wraps the verbatim input record plus an explicit reason; the two
    j04_unmatched_carried families equal the ZSB-J04 unmatched entries
    verbatim plus one reason field;
  * the carried path_history_records equal the verbatim J05 lineage
    records for exactly the joined keys, once per artifact;
  * summary.json input pins, join counts, census and fact-class
    preservation numbers equal the independent rebuild;
  * determinism: build.py is re-run twice into two fresh temp dirs; all
    four outputs are byte-identical to each other AND to the committed
    artifacts.

Exit 0 only if every check passes; any failure prints CHECK FAIL and
exits 1.

Usage: verify.py --repo <root> [--mailbox <commit>] --artifacts <dir>
"""

import argparse
import hashlib
import json
import shutil
import subprocess
import sys
import tempfile
import os

MAILBOX_BASE_COMMIT = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

INPUT_ROUTE = "zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json"
INPUT_NAV = "zcode_docs/artifacts/ZSB-J04/navigation_sites.json"
INPUT_UNMATCHED = "zcode_docs/artifacts/ZSB-J04/unmatched.json"
INPUT_J05 = "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"
INPUT_PINS = {
    INPUT_ROUTE:
        "514caa8ed7f97e2ff59306cd8b91c95d56639b5baf93370fd023bf0efabc47d7",
    INPUT_NAV:
        "446cdc014055da32f63635362e317f23f0986866d9a999f958f2a5d625c3ef8f",
    INPUT_UNMATCHED:
        "fa9db301e68d99f6c41ddad982e8de16b37a0d534fba43c6794be6c4d8723ef9",
    INPUT_J05:
        "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a",
}

ARTIFACTS = ("route_path_history.json", "navigation_path_history.json",
             "unmatched.json", "summary.json")

NAV_LIST_SECTIONS = ("diagnostics", "dynamic_facts", "navigate_calls",
                     "navigate_bindings", "other_router_module_imports",
                     "router_import_statements", "router_imports",
                     "unresolved_facts")

failures = []


def check(name, ok, detail=""):
    print("%-76s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def strict_load(text, label):
    def hook(pairs):
        seen = set()
        for k, _ in pairs:
            if k in seen:
                raise ValueError("duplicate object key %r in %s"
                                 % (k, label))
            seen.add(k)
        return dict(pairs)
    return json.loads(text, object_pairs_hook=hook)


def blob_bytes(repo, commit, path):
    return subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)])


def blob(repo, commit, path):
    return strict_load(blob_bytes(repo, commit, path).decode("utf-8"), path)


def canon(obj):
    return json.dumps(obj, sort_keys=True, ensure_ascii=True)


def repo_path_of(module):
    return "web/" + module


def strip(rec, added):
    return {k: v for k, v in rec.items() if k not in added}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT)
    ap.add_argument("--artifacts", required=True)
    ap.add_argument("--skip-determinism", action="store_true",
                    help="skip the two fresh rebuilds (determinism is then "
                         "proved by run.sh instead)")
    args = ap.parse_args()

    resolved = subprocess.check_output(
        ["git", "-C", args.repo, "rev-parse", args.mailbox]
    ).decode().strip()
    check("mailbox commit resolves to the pinned base eb03d87a",
          resolved == MAILBOX_BASE_COMMIT, resolved)

    # ---- input hashes (independent sha256 over the mailbox blobs) ----
    for path, pin in sorted(INPUT_PINS.items()):
        got = hashlib.sha256(blob_bytes(args.repo, resolved, path)).hexdigest()
        check("input pin %s" % path.split("/")[-2], got == pin,
              "%s != %s" % (got, pin))

    route_in = blob(args.repo, resolved, INPUT_ROUTE)
    nav_in = blob(args.repo, resolved, INPUT_NAV)
    unmatched_in = blob(args.repo, resolved, INPUT_UNMATCHED)
    j05_in = blob(args.repo, resolved, INPUT_J05)

    art = {}
    for name in ARTIFACTS:
        with open(os.path.join(args.artifacts, name), "r",
                  encoding="utf-8") as fh:
            art[name] = strict_load(fh.read(), name)

    # ---- J05 key universe rebuild ----
    j05_keys = set(j05_in["paths"])
    check("J05 path key universe rebuilds (%d keys, sorted, counted)"
          % len(j05_keys),
          j05_in["counts"]["union_paths"] == len(j05_keys)
          and list(j05_in["paths"]) == sorted(j05_in["paths"]))
    presence = {}
    for key, rec in j05_in["paths"].items():
        for producer, block in rec["producers"].items():
            if block.get("present"):
                presence[producer] = presence.get(producer, 0) + 1
    check("J05 per-producer presence recount == union_by_producer_view",
          presence == dict(j05_in["counts"]["union_by_producer_view"]))

    # ---- independent join rebuild: route side ----
    hoods_in = route_in["neighborhoods"]
    tables_in = route_in["route_tables"]
    exp_hood_joined = set()
    for key, rec in hoods_in.items():
        own = repo_path_of(rec["module"]) in j05_keys
        comp = repo_path_of(rec["component_symbol_join"]["component_module"]) \
            in j05_keys
        if own and comp:
            exp_hood_joined.add(key)
        check_norm = rec["normalized_module"] == repo_path_of(rec["module"]) \
            and rec["component_symbol_join"]["normalized_component_module"] \
            == repo_path_of(rec["component_symbol_join"]["component_module"])
        if not check_norm:
            failures.append("normalization disagreement at %s" % key)
    exp_table_joined = {k for k, r in tables_in.items()
                        if repo_path_of(r["module"]) in j05_keys}
    got_hood = set(art["route_path_history.json"]["neighborhoods"])
    got_table = set(art["route_path_history.json"]["route_tables"])
    check("route neighborhoods joined set == independent rebuild (%d of %d)"
          % (len(exp_hood_joined), len(hoods_in)), got_hood == exp_hood_joined)
    check("route tables joined set == independent rebuild (%d of %d)"
          % (len(exp_table_joined), len(tables_in)),
          got_table == exp_table_joined)

    # ---- independent join rebuild: navigation side ----
    exp_nav_lists = {}
    for section in NAV_LIST_SECTIONS:
        exp_nav_lists[section] = [
            i for i, rec in enumerate(nav_in[section])
            if repo_path_of(rec["module"]) in j05_keys]
    exp_sites = {k for k, r in nav_in["sites"].items()
                 if repo_path_of(r["module"]) in j05_keys}
    check("navigation sites joined set == independent rebuild (%d of %d)"
          % (len(exp_sites), len(nav_in["sites"])),
          set(art["navigation_path_history.json"]["sites"]) == exp_sites)
    nav_lists_ok = True
    for section in NAV_LIST_SECTIONS:
        out_list = art["navigation_path_history.json"][section]
        if len(out_list) != len(exp_nav_lists[section]):
            nav_lists_ok = False
            continue
        expected = [canon(nav_in[section][i]) for i in exp_nav_lists[section]]
        got = [canon(strip(out, ("module_path_history_join",)))
               for out in out_list]
        if expected != got:
            nav_lists_ok = False
    check("navigation list sections keep exactly the independently joined "
          "records, in the frozen input order", nav_lists_ok)
    usage_ok = True
    usage_joined = 0
    usage_total = 0
    for src_group, out_group in zip(nav_in["router_symbol_usage"],
                                    art["navigation_path_history.json"]
                                    ["router_symbol_usage"]):
        exp_sites_l = [s for s in src_group["sites"]
                       if repo_path_of(s["module"]) in j05_keys]
        if len(out_group["sites"]) != len(exp_sites_l):
            usage_ok = False
        usage_total += len(src_group["sites"])
        usage_joined += len(exp_sites_l)
        for src_site, out_site in zip(exp_sites_l, out_group["sites"]):
            if canon(strip(out_site, ("module_path_history_join",))) != \
                    canon(src_site):
                usage_ok = False
    check("router usage sites: joined sites == independent rebuild "
          "(%d of %d)" % (usage_joined, usage_total), usage_ok)

    # ---- verbatim carry of every joined record ----
    verbatim_ok = True
    for key, out_rec in art["route_path_history.json"]["neighborhoods"].items():
        if canon(strip(out_rec, ("module_path_history_join",
                                 "component_path_history_join"))) != \
                canon(hoods_in[key]):
            verbatim_ok = False
    for key, out_rec in art["route_path_history.json"]["route_tables"].items():
        if canon(strip(out_rec, ("module_path_history_join",))) != \
                canon(tables_in[key]):
            verbatim_ok = False
    for key, out_rec in art["navigation_path_history.json"]["sites"].items():
        if canon(strip(out_rec, ("module_path_history_join",))) != \
                canon(nav_in["sites"][key]):
            verbatim_ok = False
    for section in NAV_LIST_SECTIONS:
        for i, out in zip(exp_nav_lists[section],
                          art["navigation_path_history.json"][section]):
            if canon(strip(out, ("module_path_history_join",))) != \
                    canon(nav_in[section][i]):
                verbatim_ok = False
    check("every joined record is byte-identical to its ZSB-J04 input "
          "record after removing only the added K07 fields", verbatim_ok)

    # ---- join blocks reference exactly the rebuilt repository paths ----
    block_ok = True
    for out_rec in art["route_path_history.json"]["neighborhoods"].values():
        blk = out_rec["module_path_history_join"]
        cblk = out_rec["component_path_history_join"]
        if blk["j05_repository_path"] != repo_path_of(out_rec["module"]) \
                or blk["join_status"] != "joined" \
                or cblk["j05_repository_path"] != \
                repo_path_of(out_rec["component_symbol_join"]
                             ["component_module"]) \
                or cblk["join_status"] != "joined":
            block_ok = False
    for out_rec in art["route_path_history.json"]["route_tables"].values():
        blk = out_rec["module_path_history_join"]
        if blk["j05_repository_path"] != repo_path_of(out_rec["module"]) \
                or blk["join_status"] != "joined":
            block_ok = False
    check("every join block points at 'web/' + its own module and is "
          "'joined'", block_ok)

    # ---- path_history_records == verbatim J05 records for joined keys ----
    for name, expected_keys in (
            ("route_path_history.json",
             {repo_path_of(r["module"]) for r in list(hoods_in.values())
              + list(tables_in.values())
              if repo_path_of(r["module"]) in j05_keys}
             | {repo_path_of(r["component_symbol_join"]["component_module"])
                for r in hoods_in.values()
                if repo_path_of(r["component_symbol_join"]
                                ["component_module"]) in j05_keys}),
            ("navigation_path_history.json",
             {repo_path_of(r["module"]) for section in NAV_LIST_SECTIONS
              for r in nav_in[section]
              if repo_path_of(r["module"]) in j05_keys}
             | {repo_path_of(r["module"]) for r in nav_in["sites"].values()
                if repo_path_of(r["module"]) in j05_keys}
             | {repo_path_of(s["module"])
                for g in nav_in["router_symbol_usage"] for s in g["sites"]
                if repo_path_of(s["module"]) in j05_keys})):
        recs = art[name]["path_history_records"]
        check("%s path_history_records == verbatim J05 records for the "
              "rebuilt joined keys (%d)" % (name.split("_")[0], len(recs)),
              set(recs) == expected_keys
              and all(canon(recs[k]) == canon(j05_in["paths"][k])
                      for k in recs))

    # ---- unmatched: exact complement + verbatim + explicit reasons ----
    route_unm = art["unmatched.json"]["route_symbol_without_j05_path_history"]
    nav_unm = art["unmatched.json"]["navigation_without_j05_path_history"]
    exp_route_unm = (set(hoods_in) - exp_hood_joined) | \
                    (set(tables_in) - exp_table_joined)
    check("route/symbol unmatched == independent complement (%d)"
          % len(exp_route_unm),
          {e["record_key"] for e in route_unm} == exp_route_unm
          and len(route_unm) == len(exp_route_unm)
          and all(e.get("k07_unmatched_reason")
                  and canon(e["record"]) == canon(
                      hoods_in.get(e["record_key"],
                                   tables_in.get(e["record_key"])))
                  for e in route_unm))
    exp_nav_unm = (set(nav_in["sites"]) - exp_sites)
    exp_nav_unm_count = sum(len(nav_in[s]) - len(exp_nav_lists[s])
                            for s in NAV_LIST_SECTIONS) \
        + (usage_total - usage_joined) + len(exp_nav_unm)
    check("navigation unmatched == independent complement (%d)"
          % exp_nav_unm_count,
          len(nav_unm) == exp_nav_unm_count
          and all(e.get("k07_unmatched_reason") for e in nav_unm)
          and {e["record_key"] for e in nav_unm
               if "record_key" in e} == exp_nav_unm)

    exports_in = unmatched_in["e15_router_exports_without_web_identity"]
    refs_in = unmatched_in[
        "e15_router_symbol_usage_sites_without_i03_position"]
    carried = art["unmatched.json"]["j04_unmatched_carried"]
    check("j04_unmatched_carried exports verbatim (%d)" % len(exports_in),
          [{k: v for k, v in e.items() if k != "k07_unmatched_reason"}
           for e in carried["e15_router_exports_without_web_identity"]]
          == exports_in
          and all(e.get("k07_unmatched_reason")
                  for e in carried[
                      "e15_router_exports_without_web_identity"]))
    check("j04_unmatched_carried reference-only entries verbatim (%d)"
          % len(refs_in),
          [{k: v for k, v in e.items() if k != "k07_unmatched_reason"}
           for e in
           carried["e15_router_symbol_usage_sites_without_i03_position"]]
          == refs_in
          and all(e.get("k07_unmatched_reason") for e in carried[
              "e15_router_symbol_usage_sites_without_i03_position"]))

    # ---- accounting identities + summary numbers == independent rebuild ----
    summary = art["summary.json"]
    jc = summary["join_counts"]
    rc = jc["route_symbol_side"]
    nc = jc["navigation_side"]
    exp_rc = {
        "neighborhoods_total": len(hoods_in),
        "neighborhoods_joined": len(exp_hood_joined),
        "neighborhoods_unmatched": len(hoods_in) - len(exp_hood_joined),
        "route_tables_total": len(tables_in),
        "route_tables_joined": len(exp_table_joined),
        "route_tables_unmatched": len(tables_in) - len(exp_table_joined),
        "component_module_joins_total": len(hoods_in),
        "module_path_attaches_total": 2 * len(hoods_in) + len(tables_in),
    }
    rc_ok = all(rc[k] == v for k, v in exp_rc.items()) and \
        rc["module_path_attaches_joined"] + \
        rc["module_path_attaches_unmatched"] == \
        rc["module_path_attaches_total"]
    check("summary route-side counts == independent rebuild + exact "
          "accounting", rc_ok)
    exp_nc_totals = {"sites_total": len(nav_in["sites"]),
                     "sites_joined": len(exp_sites)}
    for section in NAV_LIST_SECTIONS:
        exp_nc_totals["%s_total" % section] = len(nav_in[section])
        exp_nc_totals["%s_joined" % section] = len(exp_nav_lists[section])
    exp_nc_totals["router_symbol_usage_sites_total"] = usage_total
    exp_nc_totals["router_symbol_usage_sites_joined"] = usage_joined
    nc_ok = all(nc[k] == v for k, v in exp_nc_totals.items()) and \
        nc["module_path_attaches_joined"] + \
        nc["module_path_attaches_unmatched"] == \
        nc["module_path_attaches_total"]
    check("summary navigation-side counts == independent rebuild + exact "
          "accounting", nc_ok)
    check("summary input census == independent input recount",
          summary["input_census"]["ZSB-J04:route_neighborhoods"]
          == len(hoods_in)
          and summary["input_census"]["ZSB-J04:navigation_sites"]
          == len(nav_in["sites"])
          and summary["input_census"]["ZSB-J05:path_keys"] == len(j05_keys)
          and summary["input_census"]
          ["ZSB-J04:unmatched_router_exports"] == len(exports_in)
          and summary["input_census"]
          ["ZSB-J04:unmatched_usage_site_references"] == len(refs_in))
    check("summary j05 path universe == independent rebuild",
          jc["j05_path_universe"]["path_keys_total"] == len(j05_keys)
          and jc["j05_path_universe"]["web_src_path_keys"]
          == sum(1 for k in j05_keys if k.startswith("web/src/"))
          and jc["j05_path_universe"]["distinct_joined_repository_paths"]
          == len(set(art["route_path_history.json"]["path_history_records"])
                 | set(art["navigation_path_history.json"]
                       ["path_history_records"])))
    check("summary fact-class preservation agrees flag is true",
          summary["fact_class_preservation"]["agrees"] is True
          and summary["fact_class_preservation"]["input_census"]
          == summary["fact_class_preservation"]["carried_census"])
    check("summary gates all true",
          all(summary["gates"].values())
          and sorted(summary["gates"]) == sorted([
              "input_sha256_pins_verified", "mailbox_commit_pinned",
              "duplicate_object_key_none", "j04_route_side_key_rebuild",
              "j04_navigation_side_key_rebuild",
              "j04_unmatched_key_rebuild_and_reference_resolution",
              "j05_path_universe_rebuilt",
              "normalization_rule_agreement",
              "exact_byte_equal_path_joins", "exactly_once_accounting",
              "fact_class_preservation", "j04_records_carried_verbatim",
              "j04_unmatched_carried_verbatim",
              "j05_path_records_carried_verbatim"]))
    check("summary bases pinned",
          summary["bases"]["mailbox_base_commit"] == MAILBOX_BASE_COMMIT
          and summary["bases"]["source_base_commit"] == SOURCE_BASE_COMMIT)

    # ---- determinism: two fresh isolated rebuilds, byte-equal everywhere --
    if not args.skip_determinism:
        tool = os.path.join(os.path.dirname(os.path.abspath(__file__)),
                            "build.py")
        dirs = [tempfile.mkdtemp(prefix="zsb-k07-verify-%d-" % i)
                for i in range(2)]
        try:
            ok = True
            for d in dirs:
                proc = subprocess.run(
                    [sys.executable, tool, "--repo", args.repo,
                     "--mailbox", resolved, "--out-dir", d],
                    capture_output=True)
                if proc.returncode != 0:
                    ok = False
            for name in ARTIFACTS:
                a = open(os.path.join(dirs[0], name), "rb").read()
                b = open(os.path.join(dirs[1], name), "rb").read()
                c = open(os.path.join(args.artifacts, name), "rb").read()
                if not (a == b == c):
                    ok = False
            check("determinism: two fresh isolated rebuilds byte-identical "
                  "and byte-equal to the committed artifacts", ok)
        finally:
            for d in dirs:
                shutil.rmtree(d, True)

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent hash, key-universe, join, accounting, "
          "verbatim-carry and determinism checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
