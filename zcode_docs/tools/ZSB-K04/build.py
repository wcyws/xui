#!/usr/bin/env python3
"""ZSB-K04 build: Go callable -> repository-path history navigation (issue #581).

Joins the ZSB-J01 accepted production callable universe to the ZSB-J05
repository path-history/accepted-lineage union by ONE rule only: the J01
callable's declaration file (canonical.position.file, a repository-relative
path) joins a J05 repository-relative path key iff the two path strings are
byte-equal.

  ZSB-J01  callable_neighborhoods.json  (422 accepted callables, spine key
                                         package_path|receiver|name|kind|file:line:column,
                                         68 distinct declaration files)
  ZSB-J05  path_history_lineage.json    (585 union repository paths over the
                                         accepted ZSB-G09/ZSB-I04/ZSB-I05
                                         snapshots, keyed by the exact
                                         repository-relative path)

Outputs (frozen contract, deterministic):
  callable_path_history.json  one record per joined callable, carrying the
                              J01 callable evidence verbatim and the joined
                              J05 path record verbatim;
  path_callables.json         one record per matched J05 path, carrying the
                              J05 path record verbatim and the callables
                              declared in it (J01 evidence verbatim);
  unmatched.json              declaration files/callables with no exact J05
                              path and J05 paths carrying no J01 callable
                              declaration, each with an explicit reason;
  summary.json                counts (callables joined/unjoined, paths
                              matched/unmatched), input hashes, check ledger.

Navigation only. No ownership, churn, risk or freshness judgment anywhere;
no basename, prefix, case-fold, similarity or nearest-node join exists. A
mechanical near-miss scan HARD-STOPS (never silently keeps a callable
unjoined) when an unjoined declaration file and a J05 path key differ only
by a trailing slash, letter case, a leading './' or a doubled '/'. Any gate
failure -> exit 1, no output written.
"""

import argparse
import hashlib
import json
import sys
from collections import Counter

SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"   # frozen read-only source base
MAILBOX_BASE = "eb03d87ab816e15115adffad8e271519542c1aab"   # accepted mailbox/input base

INPUTS = [
    ("ZSB-J01", "zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json",
     "8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133"),
    ("ZSB-J05", "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json",
     "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a"),
]

INPUT_ROLES = {
    "zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json":
    "accepted production callable neighborhoods (422 callables, canonical "
    "declaration position per callable; the callable side of the join)",
    "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json":
    "accepted repository path-history/lineage union (585 repository-relative "
    "paths over the ZSB-G09/ZSB-I04/ZSB-I05 snapshots; the path side of the "
    "join)",
}

DETERMINISM = ("output depends only on the frozen input bytes: JSON with all "
               "object keys sorted, arrays sorted by exact identity keys, "
               "indent 2, trailing newline; no timestamps, host paths, "
               "environment data or runtime versions; two fresh runs are "
               "byte-identical")

JOIN_RULE = ("a ZSB-J01 callable's declaration file joins a ZSB-J05 path key "
             "iff the two repository-relative path strings are byte-equal; "
             "no basename, prefix, case-fold, similarity or nearest-node "
             "join exists")

NO_JUDGMENT = ("no ownership, churn, risk or freshness judgment anywhere; "
               "producer records are carried verbatim; navigation only")

J05_PRODUCERS = ("ZSB-G09", "ZSB-I04", "ZSB-I05")

REASON_NO_J05_PATH = ("no ZSB-J05 repository-relative path equals this "
                      "declaration file byte-for-byte")
REASON_NO_CALLABLE = ("no ZSB-J01 callable declaration file equals this "
                      "repository-relative path byte-for-byte")

NEAR_MISS_NORMS = ("trailing slash stripped", "letter case folded",
                   "leading './' stripped", "doubled '/' collapsed")


class GateFail(Exception):
    pass


def fail(msg):
    raise GateFail(msg)


def check(cond, msg):
    if not cond:
        fail(msg)


# ---------------------------------------------------------------- load gates

def load_pinned(repo, skip_pins=False):
    data = {}
    for task, rel, pin in INPUTS:
        path = repo + "/" + rel
        try:
            with open(path, "rb") as f:
                raw = f.read()
        except OSError as e:
            fail("missing input %s (%s)" % (rel, e))
        got = hashlib.sha256(raw).hexdigest()
        if not skip_pins and got != pin:
            fail("hash mismatch for %s: got %s, pinned %s" % (rel, got, pin))
        dups = []

        def hook(pairs, _rel=rel):
            seen = Counter(k for k, _ in pairs)
            for k, n in seen.items():
                if n > 1:
                    dups.append(k)
            return dict(pairs)

        try:
            doc = json.loads(raw.decode("utf-8"), object_pairs_hook=hook)
        except ValueError as e:
            fail("input %s does not parse as JSON: %s" % (rel, e))
        if dups:
            fail("duplicate object key(s) in %s: %s" % (rel, sorted(set(dups))[:3]))
        data[(task, rel.rsplit("/", 1)[1])] = doc
    return data


# ------------------------------------------------------- key rebuild helpers

def canon_key(c):
    """ZSB-J01 spine key, rebuilt from the canonical record fields."""
    p = c["position"]
    return "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"], c["name"],
                                     c["kind"], p["file"], p["line"], p["column"])


def position_tuple(c):
    p = c["position"]
    return (p["file"], p["line"], p["column"])


# ------------------------------------------------------------- input gates

def gate_j01_universe(j01):
    """Rebuild the J01 callable key universe from each record's own fields
    and require exact agreement with the input file's own keys/counts."""
    doc = j01["callable_neighborhoods"]
    declared_total = j01["counts"]["neighborhoods_keyed"]
    check(len(doc) == declared_total,
          "ZSB-J01 callable count drift: %d records vs declared "
          "counts.neighborhoods_keyed %d (dropped or duplicated record?)"
          % (len(doc), declared_total))
    by_kind = Counter()
    for k, rec in doc.items():
        c = rec["canonical"]
        for field in ("package_path", "receiver", "name", "kind", "position"):
            check(field in c, "ZSB-J01 record %r lacks canonical.%s" % (k, field))
        check(canon_key(c) == k,
              "ZSB-J01 key rebuild mismatch: dict key %r vs fields %r"
              % (k, canon_key(c)))
        by_kind[c["kind"]] += 1
        # embedded copies must agree with the record canonical, byte-for-byte
        check(rec["i01_dossier"]["canonical"] == c,
              "ZSB-J01 i01_dossier.canonical disagrees with canonical for %r" % k)
        tr = rec["test_references"]
        check((tr["declaration_file"], tr["declaration_line"],
               tr["declaration_column"]) == position_tuple(c),
              "ZSB-J01 test_references declaration position disagrees for %r" % k)
        check(tr["package_path"] == c["package_path"]
              and tr["receiver"] == c["receiver"]
              and tr["name"] == c["name"] and tr["kind"] == c["kind"],
              "ZSB-J01 test_references identity disagrees for %r" % k)
        g01k = rec["i01_dossier"]["signature_facts"]["record_keys"].get("zsb_g01")
        check(g01k == k,
              "ZSB-J01 signature_facts zsb_g01 record key %r != spine key %r"
              % (g01k, k))
        rf = rec["runtime_facets"]
        check((rf["canonical"]["package_path"], rf["canonical"]["receiver"],
               rf["canonical"]["name"], rf["canonical"]["kind"]) ==
              (c["package_path"], c["receiver"], c["name"], c["kind"]),
              "ZSB-J01 runtime_facets identity disagrees for %r" % k)
        d = rf["declaration"]
        check((d["file"], d["line"], d["column"]) == position_tuple(c),
              "ZSB-J01 runtime_facets declaration position disagrees for %r" % k)
        cn = rec["call_neighborhood"]
        check(cn["incoming_site_count"] ==
              sum(e["site_count"] for e in cn["incoming_edges"]),
              "ZSB-J01 incoming_site_count disagrees with site sum for %r" % k)
        check(cn["outgoing_site_count"] ==
              sum(e["site_count"] for e in cn["outgoing_edges"]),
              "ZSB-J01 outgoing_site_count disagrees with site sum for %r" % k)
        check(isinstance(rec["attached_inputs"], list),
              "ZSB-J01 attached_inputs missing for %r" % k)
    check(dict(by_kind) == dict(j01["counts"]["by_kind"]),
          "ZSB-J01 by_kind drift: recomputed %s vs declared %s"
          % (dict(by_kind), dict(j01["counts"]["by_kind"])))
    return doc


def gate_j05_universe(j05):
    """Rebuild the J05 repository-relative path key universe from the paths
    records' own fields and require exact agreement with the input file's
    own keys/counts."""
    paths = j05["paths"]
    declared_total = j05["counts"]["union_paths"]
    check(len(paths) == declared_total,
          "ZSB-J05 paths count drift: %d path records vs declared "
          "counts.union_paths %d (dropped or duplicated record?)"
          % (len(paths), declared_total))
    present = Counter()
    for p, rec in paths.items():
        check(isinstance(p, str) and p != "" and not p.startswith("/")
              and not p.startswith("./") and "//" not in p and p == p.strip(),
              "ZSB-J05 path key is not a clean repository-relative path: %r" % p)
        check(set(rec["producers"]) == set(J05_PRODUCERS),
              "ZSB-J05 path %r producers != %s" % (p, list(J05_PRODUCERS)))
        for task, pv in rec["producers"].items():
            check(isinstance(pv.get("present"), bool),
                  "ZSB-J05 path %r producer %s lacks a boolean present" % (p, task))
            if pv["present"]:
                if task == "ZSB-G09":
                    for field in ("b01_tree", "b07_last_touch", "b08_commit_join"):
                        check(field in pv.get("record", {}),
                              "ZSB-J05 path %r ZSB-G09 record lacks %s" % (p, field))
                present[task] += 1
    view = dict(j05["counts"]["union_by_producer_view"])
    check(dict(present) == view,
          "ZSB-J05 union_by_producer_view drift: recomputed %s vs declared %s"
          % (dict(present), view))
    return paths


# ------------------------------------------------------------ near-miss scan

def _norm_variants(p):
    return {
        "trailing slash stripped": p.rstrip("/"),
        "letter case folded": p.casefold(),
        "leading './' stripped": p[2:] if p.startswith("./") else p,
        "doubled '/' collapsed": p.replace("//", "/"),
    }


def near_miss_scan(unjoined_decl_files, unmatched_j05_paths):
    """Any unjoined declaration file that differs from a J05 path key only by
    a mechanical normalization is a HARD STOP: the exact-byte join rule
    refuses it, and the ambiguity must be surfaced, never silently kept as
    an unmatched entry."""
    hits = []
    decl_variants = {d: _norm_variants(d) for d in unjoined_decl_files}
    for k in unmatched_j05_paths:
        kv = _norm_variants(k)
        for d, dv in decl_variants.items():
            for rule in NEAR_MISS_NORMS:
                if d != k and dv[rule] == kv[rule]:
                    hits.append("declaration file %r vs ZSB-J05 path %r "
                                "(%s)" % (d, k, rule))
    check(not hits,
          "near-miss path pair(s) refused by the exact-byte join rule "
          "(no join made; resolve the ambiguity in the inputs): %s"
          % "; ".join(hits[:5]))


# ---------------------------------------------------- cross-producer agreement

def gate_cross_producer_provenance(doc, paths):
    """Mechanical identity agreement between the J01-embedded file provenance
    (ZSB-H10 via ZSB-I01) and the J05 ZSB-G09 file record on the joined
    path. Pure byte-equality of declared facts, no judgment."""
    joined_agree = absent_agree = 0
    for k, rec in doc.items():
        c = rec["canonical"]
        f = c["position"]["file"]
        prov = rec["i01_dossier"]["provenance_facts"]["provenance"]
        join_val = prov.get("g09_file_join")
        check(join_val in ("exact_path_match", "no_g09_file_record"),
              "ZSB-J01 provenance g09_file_join has unknown value %r for %r"
              % (join_val, k))
        g09 = paths.get(f, {}).get("producers", {}).get("ZSB-G09", {})
        if join_val == "exact_path_match":
            check(f in paths,
                  "cross-producer G09 join disagreement: %r declares "
                  "g09_file_join=exact_path_match but ZSB-J05 holds no exact "
                  "path %r (record dropped?)" % (k, f))
            check(g09.get("present") is True,
                  "cross-producer G09 join disagreement: %r declares "
                  "g09_file_join=exact_path_match but ZSB-J05 path %r has no "
                  "ZSB-G09 record" % (k, f))
            check(prov["file_last_touch"] == g09["record"]["b07_last_touch"],
                  "cross-producer file_last_touch disagreement for %r on %r"
                  % (k, f))
            joined_agree += 1
        else:
            check(not g09.get("present", False),
                  "cross-producer G09 join disagreement: %r declares "
                  "g09_file_join=no_g09_file_record but ZSB-J05 path %r "
                  "holds a ZSB-G09 record" % (k, f))
            absent_agree += 1
    return joined_agree, absent_agree


# ------------------------------------------------------------------- output

def dump(obj):
    return (json.dumps(obj, sort_keys=True, indent=2, ensure_ascii=False)
            + "\n").encode("utf-8")


def build(data):
    j01 = data[("ZSB-J01", "callable_neighborhoods.json")]
    j05 = data[("ZSB-J05", "path_history_lineage.json")]

    doc = gate_j01_universe(j01)
    paths = gate_j05_universe(j05)

    # ---- join: exact byte-equal repository-relative path strings only ----
    decl_files = {}                       # declaration file -> [callable keys]
    for k, rec in doc.items():
        decl_files.setdefault(rec["canonical"]["position"]["file"], []).append(k)
    for fl in decl_files.values():
        fl.sort()

    j05_keys = set(paths)
    matched_decl = sorted(set(decl_files) & j05_keys)
    unjoined_decl = sorted(set(decl_files) - j05_keys)
    unmatched_paths = sorted(j05_keys - set(decl_files))

    joined_callables = sorted(k for f in matched_decl for k in decl_files[f])
    unjoined_callables = sorted(k for f in unjoined_decl for k in decl_files[f])

    near_miss_scan(unjoined_decl, unmatched_paths)
    g09_agree, g09_absent = gate_cross_producer_provenance(doc, paths)

    # ---- full accounting, no silent drop, no duplicate attach ----
    check(len(joined_callables) + len(unjoined_callables) == len(doc),
          "callable accounting broken: %d joined + %d unjoined != %d total"
          % (len(joined_callables), len(unjoined_callables), len(doc)))
    check(len(set(joined_callables)) == len(joined_callables),
          "callable attached more than once")
    check(len(matched_decl) + len(unjoined_decl) == len(decl_files),
          "declaration-file accounting broken")
    check(len(matched_decl) + len(unmatched_paths) == len(paths),
          "path accounting broken: %d matched + %d unmatched != %d total"
          % (len(matched_decl), len(unmatched_paths), len(paths)))
    path_side_count = sum(len(decl_files[f]) for f in matched_decl)
    check(path_side_count == len(joined_callables),
          "callable count disagrees between the two output views")

    # ---- verbatim evidence blocks ----
    def j01_evidence(k):
        rec = doc[k]
        c = rec["call_neighborhood"]
        return {
            "attached_inputs": rec["attached_inputs"],
            "call_neighborhood_counts": {
                "incoming_edge_count": len(c["incoming_edges"]),
                "incoming_site_count": c["incoming_site_count"],
                "outgoing_edge_count": len(c["outgoing_edges"]),
                "outgoing_site_count": c["outgoing_site_count"],
            },
            "canonical": rec["canonical"],
            "j01_provenance": rec["i01_dossier"]["provenance_facts"]["provenance"],
        }

    cph_records = {}
    for k in joined_callables:
        f = doc[k]["canonical"]["position"]["file"]
        cph_records[k] = dict(
            j01_evidence(k),
            j05_path_record=paths[f],
            path_join={
                "declaration_file": f,
                "join_rule": "exact_byte_equal_path_string",
                "repository_relative_path": f,
            },
        )

    pc_records = {}
    for f in matched_decl:
        pc_records[f] = {
            "callable_count": len(decl_files[f]),
            "callables": [dict(j01_evidence(k), callable_key=k)
                          for k in decl_files[f]],
            "j05_path_record": paths[f],
        }

    unmatched = {
        "counts": {
            "callables_without_exact_j05_path": len(unjoined_callables),
            "declaration_files_without_exact_j05_path": len(unjoined_decl),
            "j05_paths_without_callable_declaration": len(unmatched_paths),
            "j05_paths_total": len(paths),
            "zsb_j01_callables_total": len(doc),
        },
        "meta": {
            "determinism": DETERMINISM,
            "generator": "zcode_docs/tools/ZSB-K04",
            "join_rule": JOIN_RULE,
            "no_judgment": NO_JUDGMENT,
            "task_id": "ZSB-K04",
        },
        "unmatched": {
            "callables_without_exact_j05_path": [
                {
                    "callable_key": k,
                    "declaration_file": doc[k]["canonical"]["position"]["file"],
                    "reason": REASON_NO_J05_PATH,
                }
                for k in unjoined_callables
            ],
            "declaration_files_without_exact_j05_path": [
                {"callable_count": len(decl_files[f]),
                 "declaration_file": f,
                 "reason": REASON_NO_J05_PATH}
                for f in unjoined_decl
            ],
            "j05_paths_without_callable_declaration": [
                {"path": p,
                 "producers_present": [t for t in J05_PRODUCERS
                                       if paths[p]["producers"][t]["present"]],
                 "reason": REASON_NO_CALLABLE}
                for p in unmatched_paths
            ],
        },
    }

    inputs_meta = [
        {"path": rel,
         "read_from": "git blob %s:%s" % (MAILBOX_BASE, rel),
         "role": INPUT_ROLES[rel],
         "sha256": pin,
         "status": "present_hash_verified_strict_parse",
         "task_id": task}
        for task, rel, pin in INPUTS
    ]
    base_meta = {
        "determinism": DETERMINISM,
        "generator": "zcode_docs/tools/ZSB-K04",
        "input_base_commit": MAILBOX_BASE,
        "join_rule": JOIN_RULE,
        "no_judgment": NO_JUDGMENT,
        "source_base": SOURCE_BASE,
        "task_id": "ZSB-K04",
    }

    callable_path_history = {
        "callable_path_history": cph_records,
        "counts": {
            "callables_joined": len(joined_callables),
            "declaration_files_matched": len(matched_decl),
        },
        "meta": dict(base_meta, join_side="callable -> path"),
    }
    path_callables = {
        "counts": {
            "callables_attached": path_side_count,
            "paths_matched": len(matched_decl),
        },
        "meta": dict(base_meta, join_side="path -> callables"),
        "path_callables": pc_records,
    }
    summary = {
        "checks": {
            "accounting_complete_no_silent_drop": "pass",
            "cross_producer_g09_join_agreement": "pass",
            "cross_producer_file_last_touch_agreement": "pass",
            "frozen_inputs_present_hash_verified_strict_parse": "pass",
            "near_miss_scan_clean": "pass",
            "outputs_round_trip_and_accounting_validated": "pass",
            "zsb_j01_key_universe_rebuilt_agrees": "pass",
            "zsb_j05_path_universe_rebuilt_agrees": "pass",
        },
        "counts": {
            "callables": {"joined": len(joined_callables),
                          "total": len(doc),
                          "unjoined": len(unjoined_callables)},
            "cross_producer_checks": {
                "g09_file_join_agree": g09_agree + g09_absent,
                "g09_file_join_checked": len(doc),
                "g09_no_record_agree": g09_absent,
                "file_last_touch_agree": g09_agree,
                "file_last_touch_checked": g09_agree,
            },
            "declaration_files": {"distinct": len(decl_files),
                                  "matched": len(matched_decl),
                                  "unmatched": len(unjoined_decl)},
            "paths": {"matched": len(matched_decl),
                      "total": len(paths),
                      "unmatched": len(unmatched_paths)},
        },
        "inputs": inputs_meta,
        "meta": base_meta,
    }

    artifacts = {
        "callable_path_history.json": dump(callable_path_history),
        "path_callables.json": dump(path_callables),
        "summary.json": dump(summary),
        "unmatched.json": dump(unmatched),
    }
    return artifacts, summary


def main():
    ap = argparse.ArgumentParser(
        description="ZSB-K04 callable -> repository-path history join")
    ap.add_argument("--repo", default=".", help="repository root holding zcode_docs/")
    ap.add_argument("--out", default=None,
                    help="output directory (default <repo>/zcode_docs/artifacts/ZSB-K04)")
    ap.add_argument("--unsafe-skip-hash-pins", action="store_true",
                    help="TEST ONLY (gate-test.sh): skip the pinned-sha256 comparison "
                         "so the deeper key/count/near-miss/accounting gates can be "
                         "exercised on tampered copies; every real run pins the "
                         "frozen digests")
    args = ap.parse_args()
    repo = args.repo.rstrip("/")
    out = args.out if args.out else repo + "/zcode_docs/artifacts/ZSB-K04"
    try:
        data = load_pinned(repo, skip_pins=args.unsafe_skip_hash_pins)
        artifacts, _summary = build(data)
    except GateFail as e:
        sys.stderr.write("GATE FAIL: %s\n" % e)
        return 1
    # round-trip every artifact before touching the filesystem
    for name, blob in artifacts.items():
        check(json.loads(blob.decode("utf-8")) is not None,
              "artifact %s does not round-trip as JSON" % name)
    import os
    os.makedirs(out, exist_ok=True)
    for name, blob in sorted(artifacts.items()):
        with open(out + "/" + name, "wb") as f:
            f.write(blob)
    return 0


if __name__ == "__main__":
    sys.exit(main())
