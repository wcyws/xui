#!/usr/bin/env python3
"""ZSB-K05 independent verification: re-check the COMMITTED artifacts
against the frozen inputs with a deliberately separate code path from
build.py (set algebra over the raw input records, no reuse of build.py
functions).

Checks:
  * both inputs still present and sha256-equal to the frozen pins, strict
    parse (duplicate object keys rejected);
  * the J02 key universe is rebuilt from each record's canonical block and
    the committed type_path_history types object is keyed exactly by the
    named-type subset (kind not func/method); function-signature records
    are never joined and appear exactly once each in unmatched.json;
  * the join is re-derived independently by byte-equality of
    canonical.position.file against the J05 paths keys; joined set, unjoined
    set and the path -> types index all equal the independent rebuild;
  * every joined record's embedded path_history is value-identical to the
    frozen J05 record for that path (verbatim retention), and every
    attached record's outgoing/incoming role/site lists are value-identical
    to the frozen J02 record (verbatim retention);
  * every non_xui_reference_count fact is carried verbatim on exactly the
    records that have one and the totals close (== the input's own count);
  * the J05 side closes: paths with joined named types + function-
    signature-only paths + paths without a J02 record == 585 paths, each
    J05 path accounted exactly once;
  * summary.json join_reconciliation equals the independent rebuild;
  * each committed artifact re-serializes byte-identically (indent 2,
    sorted keys, trailing newline) -- determinism of the committed bytes.

Exit 0 only if every check passes; any failure prints CHECK FAIL and exits 1.

Usage: verify.py --repo <root> [--artifacts <dir>]
"""

import argparse
import hashlib
import json
import os
import sys

J02_PATH = "zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"
J05_PATH = "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"
J02_SHA = "7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847"
J05_SHA = "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a"
ARTIFACTS = ("type_path_history.json", "path_types.json", "unmatched.json",
             "summary.json")
FUNC_KINDS = ("func", "method")

failures = []


def check(name, ok, detail=""):
    print("%-78s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def load_pinned(repo, rel, pin):
    with open(os.path.join(repo, rel), "rb") as fh:
        raw = fh.read()
    got = hashlib.sha256(raw).hexdigest()
    if got != pin:
        raise SystemExit("CHECK FAIL: sha256 drift for %s: %s != %s"
                         % (rel, got, pin))
    seen = []

    def hook(pairs):
        counts = {}
        for k, _ in pairs:
            counts[k] = counts.get(k, 0) + 1
        seen.extend(k for k, n in counts.items() if n > 1)
        return dict(pairs)

    doc = json.loads(raw.decode("utf-8"), object_pairs_hook=hook)
    if seen:
        raise SystemExit("CHECK FAIL: duplicate object keys in %s: %s"
                         % (rel, sorted(set(seen))[:3]))
    return doc


def canon(canonical):
    p = canonical["position"]
    return "|".join([canonical["package_path"], canonical["receiver"],
                     canonical["name"], canonical["kind"],
                     "%s:%s:%s" % (p["file"], p["line"], p["column"])])


def vdump(obj):
    return json.dumps(obj, indent=2, sort_keys=True, ensure_ascii=True,
                      separators=(",", ": ")) + "\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--artifacts",
                    default=None,
                    help="artifact dir (default: <repo>/zcode_docs/artifacts/"
                         "ZSB-K05)")
    args = ap.parse_args()
    art_dir = args.artifacts or os.path.join(
        args.repo, "zcode_docs", "artifacts", "ZSB-K05")

    j02 = load_pinned(args.repo, J02_PATH, J02_SHA)
    j05 = load_pinned(args.repo, J05_PATH, J05_SHA)
    art = {}
    for name in ARTIFACTS:
        with open(os.path.join(art_dir, name), "rb") as fh:
            raw = fh.read()
        art[name] = {"raw": raw, "doc": json.loads(raw.decode("utf-8"))}

    nb = j02["neighborhoods"]
    paths = j05["paths"]

    # ---- independent universe rebuild ----
    rebuilt_named, rebuilt_fs = {}, {}
    for key, rec in nb.items():
        check_key = canon(rec["canonical"])
        if check_key != key:
            raise SystemExit("CHECK FAIL: J02 key rebuild mismatch %r" % key)
        (rebuilt_fs if rec["canonical"]["kind"] in FUNC_KINDS
         else rebuilt_named)[key] = rec
    check("J02 universe rebuilt: %d named-type + %d function-signature == %d"
          % (len(rebuilt_named), len(rebuilt_fs), len(nb)),
          len(rebuilt_named) + len(rebuilt_fs) == len(nb))

    types = art["type_path_history.json"]["doc"]["types"]
    check("type_path_history keyed exactly by the named-type subset (%d)"
          % len(rebuilt_named),
          set(types) == set(rebuilt_named) and len(types) == len(rebuilt_named))

    # ---- independent join rebuild (byte-equality only) ----
    exp_joined = {k: rec["canonical"]["position"]["file"]
                  for k, rec in rebuilt_named.items()
                  if rec["canonical"]["position"]["file"] in paths}
    exp_unjoined = {k: rec["canonical"]["position"]["file"]
                    for k, rec in rebuilt_named.items()
                    if rec["canonical"]["position"]["file"] not in paths}
    got_joined = {k: v["path_join"]["path_key"] for k, v in types.items()
                  if v["path_join"]["status"] == "joined"}
    got_unjoined = {k: v["path_join"]["declaration_file"]
                    for k, v in types.items()
                    if v["path_join"]["status"]
                    == "declaration_path_absent_from_j05"}
    check("joined set == independent byte-equality rebuild (%d)"
          % len(exp_joined), got_joined == exp_joined)
    check("unjoined set == independent rebuild (%d)" % len(exp_unjoined),
          got_unjoined == exp_unjoined)
    check("no function-signature record was joined",
          set(got_joined).isdisjoint(rebuilt_fs))

    # near-miss scan (independent): unjoined paths must not normalize onto
    # a J05 key, and J05 keys must not normalize together
    def norm(p):
        q = p.lower()
        while q.startswith("./"):
            q = q[2:]
        return q.replace("//", "/").rstrip("/") or "/"

    norm_keys = {}
    amb = []
    for p in paths:
        norm_keys.setdefault(norm(p), []).append(p)
    amb = [v for v in norm_keys.values() if len(v) > 1]
    near = [f for f in exp_unjoined.values() if norm(f) in norm_keys]
    check("no ambiguous (normalize-together) J05 path keys", not amb)
    check("no near-miss unjoined declaration path", not near)

    # ---- verbatim retention ----
    ph_ok = all(art_val["path_history"] == paths[path]
                for k, art_val in types.items()
                for path in [got_joined[k]] if k in got_joined)
    check("every joined record's path_history is value-identical to the "
          "frozen J05 record (verbatim)", ph_ok)
    edges_ok = True
    for k, art_val in types.items():
        rec = rebuilt_named[k]
        if rec["e02_join"]["status"] == "named_type_attached":
            if art_val.get("outgoing_type_references") != \
                    rec.get("outgoing_type_references") or \
                    art_val.get("incoming_type_references") != \
                    rec.get("incoming_type_references"):
                edges_ok = False
        else:
            if "outgoing_type_references" in art_val or \
                    "incoming_type_references" in art_val:
                edges_ok = False
    check("attached records carry the J02 role/site lists verbatim; "
          "non-attached carry none", edges_ok)
    canon_ok = all(types[k]["canonical"] == rec["canonical"]
                   and types[k]["e02_join"] == rec["e02_join"]
                   and types[k]["i02_dossier_facts"] == rec["i02_dossier_facts"]
                   for k, rec in rebuilt_named.items())
    check("canonical/e02_join/dossier pointer carried verbatim", canon_ok)
    nx_ok = all(
        ("non_xui_reference_count" in types[k])
        == ("non_xui_reference_count" in rec)
        and types[k].get("non_xui_reference_count")
        == rec.get("non_xui_reference_count")
        for k, rec in rebuilt_named.items())
    nx_named = sum(rec.get("non_xui_reference_count", 0)
                   for rec in rebuilt_named.values())
    nx_fs = sum(rec.get("non_xui_reference_count", 0)
                for rec in rebuilt_fs.values())
    check("non-XUI counts carried verbatim on exactly the records that "
          "have one; total %d == input counts" % (nx_named + nx_fs),
          nx_ok and nx_named + nx_fs
          == j02["counts"]["non_xui_reference_facts"])

    # ---- path index rebuild ----
    exp_index = {}
    for k, path in exp_joined.items():
        exp_index.setdefault(path, []).append(k)
    fs_by_file = {}
    for k, rec in rebuilt_fs.items():
        fs_by_file.setdefault(rec["canonical"]["position"]["file"],
                              []).append(k)
    pt = art["path_types.json"]["doc"]["paths"]
    check("path_types keyed exactly by the paths carrying joined named "
          "types (%d)" % len(exp_index), set(pt) == set(exp_index))
    idx_ok = all(sorted(pt[p]["named_type_declaration_keys"])
                 == sorted(exp_index[p])
                 and pt[p]["counts"]["named_type_declarations"]
                 == len(exp_index[p])
                 and pt[p]["counts"]["excluded_function_signature_records"]
                 == len(fs_by_file.get(p, []))
                 for p in exp_index)
    check("path_types lists/counts == independent rebuild", idx_ok)

    # ---- unmatched sections rebuild ----
    um = art["unmatched.json"]["doc"]["unmatched"]
    got_fs = sorted(i["declaration_key"]
                    for i in um["function_signature_records_excluded"])
    check("function-signature exclusion list == independent rebuild (%d), "
          "each exactly once" % len(rebuilt_fs),
          got_fs == sorted(rebuilt_fs)
          and len(got_fs) == len(set(got_fs)))
    fs_entries_ok = all(
        i["declaration_file"]
        == rebuilt_fs[i["declaration_key"]]["canonical"]["position"]["file"]
        and i["kind"] == rebuilt_fs[i["declaration_key"]]["canonical"]["kind"]
        and i.get("non_xui_reference_count")
        == rebuilt_fs[i["declaration_key"]].get("non_xui_reference_count")
        for i in um["function_signature_records_excluded"])
    check("exclusion entries carry the frozen declaration path, kind and "
          "non-XUI count verbatim", fs_entries_ok)
    got_unm_paths = sorted(i["path"] for i in
                           um["j05_paths_without_joined_named_type_declaration"])
    exp_fs_only = sorted(p for p in paths if p not in exp_index
                         and p in fs_by_file)
    exp_no_rec = sorted(p for p in paths if p not in exp_index
                        and p not in fs_by_file)
    cats = {i["path"]: i["category"] for i in
            um["j05_paths_without_joined_named_type_declaration"]}
    fs_counts = {i["path"]: i.get("excluded_function_signature_records")
                 for i in um["j05_paths_without_joined_named_type_declaration"]}
    check("unmatched J05 paths == independent rebuild (%d = %d fs-only + "
          "%d no-record)" % (len(exp_fs_only) + len(exp_no_rec),
                             len(exp_fs_only), len(exp_no_rec)),
          got_unm_paths == sorted(exp_fs_only + exp_no_rec)
          and all(cats[p] == "function_signature_records_only"
                  for p in exp_fs_only)
          and all(cats[p] == "no_j02_declaration_record"
                  for p in exp_no_rec))
    check("fs-only unmatched paths carry the exact excluded-record count",
          all(fs_counts.get(p) == len(fs_by_file[p]) for p in exp_fs_only))
    check("function-signature per-path accounting closes: matched %d + "
          "fs-only %d + without-j05-path %d == %d"
          % (sum(len(fs_by_file.get(p, [])) for p in exp_index),
             sum(len(fs_by_file[p]) for p in exp_fs_only),
             sum(len(v) for f, v in fs_by_file.items() if f not in paths),
             len(rebuilt_fs)),
          sum(len(fs_by_file.get(p, [])) for p in exp_index)
          + sum(len(fs_by_file[p]) for p in exp_fs_only)
          + sum(len(v) for f, v in fs_by_file.items() if f not in paths)
          == len(rebuilt_fs))
    got_named_unm = sorted(i["declaration_key"] for i in
                           um["named_type_declarations_without_j05_path"])
    check("named-type unjoined list == independent rebuild (%d)"
          % len(exp_unjoined), got_named_unm == sorted(exp_unjoined))
    nxa = um["non_xui_reference_count_facts_separately_accounted"]
    check("separately-accounted non-XUI block closes",
          nxa["total"] == nx_named + nx_fs
          and nxa["on_named_type_records"] == nx_named
          and nxa["on_excluded_function_signature_records"] == nx_fs)

    # ---- J05 full accounting ----
    check("J05 accounting: %d joined + %d unmatched == %d paths"
          % (len(exp_index), len(got_unm_paths), len(paths)),
          len(exp_index) + len(got_unm_paths) == len(paths)
          and len(exp_index) + len(exp_fs_only) + len(exp_no_rec)
          == j05["counts"]["union_paths"])

    # ---- summary numbers equal the independent rebuild ----
    jr = art["summary.json"]["doc"]["join_reconciliation"]
    exp_jr = {
        ("j02_side", "spine_records"): len(nb),
        ("j02_side", "named_type_records"): len(rebuilt_named),
        ("j02_side", "function_signature_records"): len(rebuilt_fs),
        ("j02_side", "distinct_named_type_declaration_files"):
            len({r["canonical"]["position"]["file"]
                 for r in rebuilt_named.values()}),
        ("j02_side", "distinct_function_signature_declaration_files"):
            len({r["canonical"]["position"]["file"]
                 for r in rebuilt_fs.values()}),
        ("join", "named_type_records_joined"): len(exp_joined),
        ("join", "named_type_records_unjoined"): len(exp_unjoined),
        ("join", "distinct_paths_joined"): len(set(exp_joined.values())),
        ("j05_side", "paths_total"): len(paths),
        ("j05_side", "paths_with_joined_named_type_declarations"):
            len(exp_index),
        ("j05_side", "paths_with_function_signature_records_only"):
            len(exp_fs_only),
        ("j05_side", "paths_without_j02_declaration_records"):
            len(exp_no_rec),
        ("separately_accounted", "function_signature_records"):
            len(rebuilt_fs),
        ("separately_accounted", "j05_paths_unmatched"):
            len(got_unm_paths),
        ("separately_accounted", "named_type_declarations_unmatched"):
            len(exp_unjoined),
        ("separately_accounted", "non_xui_reference_count_total"):
            nx_named + nx_fs,
    }
    bad = [k for k, v in exp_jr.items() if jr[k[0]][k[1]] != v]
    check("summary join_reconciliation equals the independent rebuild",
          not bad, str(bad))

    # ---- counts blocks of every artifact ----
    tph_c = art["type_path_history.json"]["doc"]["counts"]
    exp_tph = {
        "named_type_records": len(rebuilt_named),
        "named_type_records_joined": len(exp_joined),
        "named_type_records_unjoined": len(exp_unjoined),
        "excluded_function_signature_records": len(rebuilt_fs),
        "non_xui_reference_count_total": nx_named + nx_fs,
    }
    check("type_path_history counts equal the independent rebuild",
          all(tph_c[k] == v for k, v in exp_tph.items()))
    pt_c = art["path_types.json"]["doc"]["counts"]
    exp_pt = {
        "paths_total": len(paths),
        "paths_with_joined_named_type_declarations": len(exp_index),
        "paths_without_joined_named_type_declaration": len(got_unm_paths),
        "excluded_function_signature_records_assigned_per_path":
            sum(len(fs_by_file.get(p, [])) for p in exp_index),
    }
    check("path_types counts equal the independent rebuild",
          all(pt_c[k] == v for k, v in exp_pt.items()))
    um_c = art["unmatched.json"]["doc"]["counts"]
    exp_um = {
        "function_signature_records_excluded": len(rebuilt_fs),
        "j05_paths_without_joined_named_type_declaration":
            len(got_unm_paths),
        "named_type_declarations_without_j05_path": len(exp_unjoined),
    }
    check("unmatched counts equal the independent rebuild",
          all(um_c[k] == v for k, v in exp_um.items())
          and um_c["unmatched_items_total"] == sum(
              exp_um.values()))

    # ---- committed bytes re-serialize byte-identically ----
    for name in ARTIFACTS:
        again = vdump(art[name]["doc"]).encode("utf-8")
        check("committed %s re-serializes byte-identically "
              "(indent 2, sorted keys, trailing newline)" % name,
              again == art[name]["raw"])

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent join rebuild, verbatim-retention, "
          "accounting and byte-determinism checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
