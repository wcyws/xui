#!/usr/bin/env python3
"""ZSB-K03 independent verification: input rebuild, exact-identity join
re-derivation and full accounting, written as a deliberately separate code
path from build.py.

It re-reads the three frozen input blobs straight from the mailbox commit,
re-derives the whole join with independent logic (set algebra over rebuilt
identities, not by reusing build.py functions), and checks the four
committed artifacts against the rebuild:

  * serialization: every artifact re-dumps byte-identically under the
    frozen convention (object keys sorted, indent 2, trailing newline);
  * pins: the artifact meta inputs table equals the actual mailbox-blob
    sha256 values of the three frozen inputs;
  * enclosures: both neighborhood files preserve every ZSB-J03 enclosure
    verbatim (entrypoint/helper, package_identity,
    enclosure_identity_proof, run_fuzz_sites, H06 facts blocks deep-equal
    the frozen input records), in the input's own stable order;
  * joins: every attached type reference is the verbatim input record of a
    declared-type reference whose exact identity matches exactly one J02
    named-type record; the attached key, canonical block and e02_join
    status equal that J02 record;
  * unmatched: every non-joined reference (callable/constant/value kinds,
    plus any declared-type reference with no exact J02 counterpart) is
    carried verbatim exactly once with the independently rebuilt reason;
  * accounting: joined + unmatched == per-side and total reference totals,
    no duplicate attach, partition flags true;
  * summary: every count equals the independent rebuild.

Exit 0 only if every check passes; any failure prints CHECK FAIL and
exits 1.

Usage: verify.py --repo <root> --mailbox <commit> --artifacts <dir>
"""

import argparse
import hashlib
import json
import subprocess
import sys

JT_PATH = "zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json"
JH_PATH = "zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json"
J2_PATH = "zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"

MAILBOX_DEFAULT = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
EARLIER_PRODUCER_BASE = "772d0bb93401e62d52b9eaa272c89b810f413de6"
MODULE_PATH = "github.com/wcyws/xui"

NAMED_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct",
                    "map", "slice", "array", "pointer", "chan")
NON_TYPE_REASONS = {
    "func": "callable_reference_not_a_type",
    "method": "callable_reference_not_a_type",
    "const": "constant_reference_not_a_type",
    "var": "value_reference_not_a_type",
}
TYPE_NO_RECORD_REASON = "type_reference_without_exact_j02_type_record"

ARTIFACT_NAMES = ("test_type_neighborhoods", "helper_type_neighborhoods",
                  "unmatched", "summary")

failures = []


def check(name, ok, detail=""):
    print("%-78s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def blob_bytes(repo, commit, path):
    return subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)])


def load_blob(repo, commit, path):
    return json.loads(blob_bytes(repo, commit, path).decode("utf-8"))


def load_artifacts(d):
    out = {}
    for name in ARTIFACT_NAMES:
        with open("%s/%s.json" % (d, name), "rb") as fh:
            out[name] = fh.read()
    return out


def parse(raw):
    def hook(pairs):
        seen = set()
        for key, _ in pairs:
            if key in seen:
                raise ValueError("duplicate JSON object key %r" % key)
            seen.add(key)
        return dict(pairs)
    return json.loads(raw.decode("utf-8"), object_pairs_hook=hook)


def canonical_key(rec):
    c = rec["canonical"]
    p = c["position"]
    return "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"],
                                     c["name"], c["kind"], p["file"],
                                     p["line"], p["column"])


def decl_identity(pd):
    return (pd["package_path"], pd["name"], pd["declaration_file"],
            pd["declaration_line"], pd["declaration_column"])


def site_key(r):
    return (r["file"], r["line"], r["column"])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_DEFAULT)
    ap.add_argument("--artifacts", required=True)
    args = ap.parse_args()

    jt = load_blob(args.repo, args.mailbox, JT_PATH)
    jh = load_blob(args.repo, args.mailbox, JH_PATH)
    j2 = load_blob(args.repo, args.mailbox, J2_PATH)
    raw_art = load_artifacts(args.artifacts)
    art = {name: parse(raw) for name, raw in raw_art.items()}

    # ---- serialization convention ----
    conv_ok = all(
        json.dumps(art[n], indent=2, sort_keys=True,
                   ensure_ascii=True).encode("utf-8") + b"\n" == raw_art[n]
        for n in ARTIFACT_NAMES)
    check("all four artifacts follow the frozen serialization convention "
          "(sorted keys, indent 2, trailing newline)", conv_ok)

    # ---- meta + pins ----
    metas = [art[n]["meta"] for n in ARTIFACT_NAMES]
    check("all four artifacts carry one identical meta block",
          all(m == metas[0] for m in metas))
    m = metas[0]
    check("meta provenance fields (task/generator/bases)",
          m["task_id"] == "ZSB-K03"
          and m["generator"] == "zcode_docs/tools/ZSB-K03"
          and m["mailbox_base_commit"] == args.mailbox
          and m["source_base_commit"] == SOURCE_BASE
          and m["earlier_producer_base_commit"] == EARLIER_PRODUCER_BASE
          and m["module_path"] == MODULE_PATH)
    pin_ok = True
    for ent in m["inputs"]:
        got = hashlib.sha256(
            blob_bytes(args.repo, args.mailbox,
                       ent["artifact_path"])).hexdigest()
        if got != ent["artifact_sha256"]:
            pin_ok = False
    check("meta inputs table pins equal the actual mailbox-blob sha256 "
          "values (3 inputs)", pin_ok and len(m["inputs"]) == 3)

    # ---- independent input universe rebuild ----
    def universe(doc, side):
        enc_field = "entrypoint" if side == "test" else "helper"
        encs = {}
        refs = []
        for nb in doc["neighborhoods"]:
            e = nb[enc_field]
            key = (e["file"], e["name"], e["line"], e["column"])
            encs[key] = nb
            for pr in nb["production_references"]:
                refs.append((key, pr))
        return encs, refs

    t_encs, t_refs = universe(jt, "test")
    h_encs, h_refs = universe(jh, "helper")
    check("ZSB-J03 enclosure universes rebuilt independently "
          "(418 test + 145 helper, unique identities)",
          len(t_encs) == 418 and len(h_encs) == 145
          and jt["neighborhood_count"] == len(jt["neighborhoods"]) == 418
          and jh["neighborhood_count"] == len(jh["neighborhoods"]) == 145
          and not (set(t_encs) & set(h_encs)))

    named_universe = {}
    ident_index = {}
    spine_keys = set()
    key_rebuild_ok = True
    for key, rec in j2["neighborhoods"].items():
        if canonical_key(rec) != key:
            key_rebuild_ok = False
        spine_keys.add(key)
        if rec["canonical"]["kind"] in NAMED_TYPE_KINDS:
            named_universe[key] = rec
            c = rec["canonical"]
            p = c["position"]
            ident_index.setdefault((c["package_path"], c["name"], p["file"],
                                    p["line"], p["column"]),
                                   []).append(key)
    check("ZSB-J02 spine keys all rebuild byte-exactly (836)",
          key_rebuild_ok and len(spine_keys) == len(j2["neighborhoods"])
          == 836)
    check("ZSB-J02 named-type universe rebuilt independently (163 records, "
          "identities unambiguous)",
          len(named_universe) == 163
          and all(len(v) == 1 for v in ident_index.values())
          and len(ident_index) == 163)

    # ---- independent join rebuild ----
    exp_joined = {"test": [], "helper": []}
    exp_unmatched = {"test": [], "helper": []}
    stop_reasons = []
    for side, refs in (("test", t_refs), ("helper", h_refs)):
        for enc_key, pr in refs:
            pd = pr["production_declaration"]
            if pd["kind"] != "type":
                exp_unmatched[side].append((site_key(pr["reference"]),
                                            pd["kind"]))
                continue
            cands = ident_index.get(decl_identity(pd), [])
            if len(cands) > 1:
                stop_reasons.append(("ambiguous", decl_identity(pd)))
            elif cands:
                exp_joined[side].append((site_key(pr["reference"]), cands[0]))
            else:
                exp_unmatched[side].append((site_key(pr["reference"]),
                                            "type"))
    check("no ambiguous exact-identity named-type candidate exists "
          "(hard-stop condition)", not stop_reasons,
          str(stop_reasons[:3]))

    # ---- enclosure verbatim preservation ----
    def enclosure_checks(side_name, doc, artdoc, encs):
        field = "entrypoint" if side_name == "test" else "helper"
        ok = True
        if artdoc["neighborhood_count"] != len(artdoc["neighborhoods"]) \
                or len(artdoc["neighborhoods"]) != len(doc["neighborhoods"]):
            ok = False
        for in_nb, out_nb in zip(doc["neighborhoods"],
                                 artdoc["neighborhoods"]):
            e = in_nb[field]
            enc_key = (e["file"], e["name"], e["line"], e["column"])
            if out_nb[field] != in_nb[field]:
                ok = False
            if out_nb["package_identity"] != in_nb["package_identity"]:
                ok = False
            if out_nb["enclosure_identity_proof"] != \
                    in_nb["enclosure_identity_proof"]:
                ok = False
            if out_nb["production_reference_count"] != \
                    in_nb["production_reference_count"]:
                ok = False
            if side_name == "test":
                if out_nb["run_fuzz_sites"] != in_nb["run_fuzz_sites"] or \
                        out_nb["run_fuzz_site_count"] != \
                        in_nb["run_fuzz_site_count"] or \
                        out_nb["h06_lifecycle_facts"] != \
                        in_nb["h06_lifecycle_facts"]:
                    ok = False
            else:
                if out_nb["h06_helper_facts"] != in_nb["h06_helper_facts"]:
                    ok = False
            # per-enclosure production reference accounting
            if in_nb["production_reference_count"] != \
                    len(in_nb["production_references"]):
                ok = False
        return ok

    check("test artifact preserves all 418 ZSB-J03 enclosures verbatim",
          enclosure_checks("test", jt, art["test_type_neighborhoods"],
                           t_encs))
    check("helper artifact preserves all 145 ZSB-J03 enclosures verbatim",
          enclosure_checks("helper", jh, art["helper_type_neighborhoods"],
                           h_encs))

    # ---- joined lists equal the independent rebuild ----
    def joined_scan(side_name, artdoc, field):
        got = []
        shape_ok = True
        for out_nb in artdoc["neighborhoods"]:
            e = out_nb[field]
            enc_key = (e["file"], e["name"], e["line"], e["column"])
            if out_nb["type_reference_count"] != \
                    len(out_nb["type_references"]):
                shape_ok = False
            for tr in out_nb["type_references"]:
                join = tr["j02_type_join"]
                key = join["type_declaration_key"]
                got.append((site_key(tr["reference"]), key, tr, enc_key,
                            join))
        return got, shape_ok

    for side_name, art_name, doc in (
            ("test", "test_type_neighborhoods", jt),
            ("helper", "helper_type_neighborhoods", jh)):
        field = "entrypoint" if side_name == "test" else "helper"
        got, shape_ok = joined_scan(side_name, art[art_name], field)
        exp = {(s, k) for s, k in exp_joined[side_name]}
        got_pairs = [(g[0], g[1]) for g in got]
        check("%s joined list == independent rebuild (%d refs, unique)"
              % (side_name, len(exp)),
              shape_ok and set(got_pairs) == exp
              and len(got_pairs) == len(set(got_pairs)) == len(exp))
        # verbatim record equality against the frozen inputs
        in_refs = {}
        for nb in doc["neighborhoods"]:
            for pr in nb["production_references"]:
                in_refs[site_key(pr["reference"])] = pr
        verbatim_ok = True
        j02_ok = True
        for site, key, tr, enc_key, join in got:
            pr = in_refs.get(site)
            if pr is None or \
                    tr["production_declaration"] != pr["production_declaration"] \
                    or tr["reference"] != pr["reference"] or \
                    tr["source_position_check"] != pr["source_position_check"]:
                verbatim_ok = False
            rec = named_universe.get(key)
            if rec is None or join["j02_canonical"] != rec["canonical"] or \
                    join["j02_e02_join_status"] != rec["e02_join"]["status"] \
                    or join["status"] != "joined_exact_identity" or \
                    join["j02_record"] != "%s#neighborhoods[%s]" % (J2_PATH,
                                                                    key):
                j02_ok = False
            pd = tr["production_declaration"]
            if pd["kind"] != "type" or pd["receiver"] != "":
                j02_ok = False
        check("%s joined records are verbatim ZSB-J03 reference records"
              % side_name, verbatim_ok)
        check("%s attached J02 keys/canonical/status agree with the frozen "
              "ZSB-J02 records" % side_name, j02_ok)

    # ---- unmatched == independent rebuild ----
    um = art["unmatched"]
    got_um = []
    in_refs = {}
    for doc in (jt, jh):
        for nb in doc["neighborhoods"]:
            for pr in nb["production_references"]:
                in_refs[site_key(pr["reference"])] = pr
    for u in um["unmatched"]:
        got_um.append((u["side"], site_key(u["reference"]), u["reason"], u))
    exp_um = set()
    for side in ("test", "helper"):
        for site, kindish in exp_unmatched[side]:
            reason = (TYPE_NO_RECORD_REASON if kindish == "type"
                      else NON_TYPE_REASONS[kindish])
            exp_um.add((side, site, reason))
    check("unmatched set == independent rebuild (%d records, unique)"
          % len(exp_um),
          len(got_um) == len(exp_um)
          and {(s, st, r) for s, st, r, _ in got_um} == exp_um
          and um["unmatched_count"] == len(got_um))
    um_verbatim = all(
        u[3]["production_declaration"] == in_refs[u[1]]["production_declaration"]
        and u[3]["reference"] == in_refs[u[1]]["reference"]
        and u[3]["source_position_check"] ==
        in_refs[u[1]]["source_position_check"]
        for u in got_um)
    check("unmatched records carry the frozen ZSB-J03 records verbatim",
          um_verbatim)
    reason_counts = {}
    for _s, _st, r, _u in got_um:
        reason_counts[r] = reason_counts.get(r, 0) + 1
    check("unmatched counts block == independent rebuild",
          um["counts"]["by_reason"] == dict(sorted(reason_counts.items()))
          and um["counts"]["by_side"] == {
              "test": len(exp_unmatched["test"]),
              "helper": len(exp_unmatched["helper"])})

    # ---- accounting + summary numbers ----
    s = art["summary"]
    exp_summary = {
        ("input_rebuild", "j03_test_neighborhoods"): 418,
        ("input_rebuild", "j03_helper_neighborhoods"): 145,
        ("input_rebuild", "j03_test_references"): len(t_refs),
        ("input_rebuild", "j03_helper_references"): len(h_refs),
        ("input_rebuild", "j02_spine_keys"): 836,
        ("join_accounting", "test_side"): {
            "reference_total": len(t_refs),
            "joined_type_references": len(exp_joined["test"]),
            "unmatched": len(exp_unmatched["test"]),
            "partition_exact": True,
        },
        ("join_accounting", "helper_side"): {
            "reference_total": len(h_refs),
            "joined_type_references": len(exp_joined["helper"]),
            "unmatched": len(exp_unmatched["helper"]),
            "partition_exact": True,
        },
        ("join_accounting", "both_sides"): {
            "reference_total": len(t_refs) + len(h_refs),
            "joined_type_references": len(exp_joined["test"]) +
            len(exp_joined["helper"]),
            "unmatched": len(exp_unmatched["test"]) +
            len(exp_unmatched["helper"]),
            "partition_exact": True,
        },
        ("j02_type_record_universe", "spine_declarations"): 836,
        ("j02_type_record_universe", "named_type_records"): 163,
        ("j02_type_record_universe",
         "distinct_named_types_referenced"): len(
             {k for _s, k in exp_joined["test"]} |
             {k for _s, k in exp_joined["helper"]}),
        ("j02_type_record_universe",
         "named_type_records_not_referenced_by_either_side"):
            163 - len({k for _s, k in exp_joined["test"]} |
                      {k for _s, k in exp_joined["helper"]}),
        ("source_checks", "named_type_declaration_positions_checked"): 163,
        ("source_checks", "enclosure_positions_checked"): 563,
        ("source_checks", "joined_reference_site_positions_checked"):
            len(exp_joined["test"]) + len(exp_joined["helper"]),
        ("source_checks", "failures"): 0,
    }
    bad = []
    for (sec, field_path), want in exp_summary.items():
        node = s[sec]
        if isinstance(want, dict):
            for k, v in want.items():
                if node[field_path][k] != v:
                    bad.append("%s.%s.%s" % (sec, field_path, k))
        elif node[field_path] != want:
            bad.append("%s.%s" % (sec, field_path))
    check("summary counts equal the independent rebuild", not bad, str(bad))
    check("summary base_compatibility facts",
          s["base_compatibility"]["intervening_diff_is_docs_only"] is True
          and s["base_compatibility"][
              "earlier_producer_base_is_ancestor_of_source_base"] is True)

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: all independent rebuild, join, verbatim-preservation "
          "and accounting checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
