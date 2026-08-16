#!/usr/bin/env python3
"""ZSB-I01 join: one exact-identity navigation dossier per accepted production callable.

Combines four frozen sidecar inputs, keyed ONLY by the exact canonical callable
identity already present in the inputs:

  ZSB-H01  callable_signatures.json     (accepted callable universe + signatures)
  ZSB-H03  error_sites.json             (mechanical error-call observations)
  ZSB-H04  constant_uses.json           (constant-use / dynamic-reference facts)
  ZSB-H10  declarations_provenance.json (declaration repository provenance)

Navigation only. No API, correctness, coverage, ownership or architecture
conclusion. Producer facts are preserved verbatim or by explicit exact-key
reference; every non-join goes to unmatched.json; never a name-only or
nearest-location join. Any gate failure -> exit 1, no output written.
"""

import argparse
import hashlib
import json
import sys
from collections import Counter

SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
MAILBOX_BASE = "4c1132bbde7e53c1d1a878986e899f23442e7c33"

INPUTS = [
    ("ZSB-H01", "zcode_docs/artifacts/ZSB-H01/callable_signatures.json",
     "6f15e3b79e633611ad2fababfc0d107a9363c137b30ba6438c94eababd0feb61"),
    ("ZSB-H03", "zcode_docs/artifacts/ZSB-H03/error_sites.json",
     "69b5c3c49f85864bdf22ffa09ed715961ed6ac9561d5ca01df15a82de835ad25"),
    ("ZSB-H04", "zcode_docs/artifacts/ZSB-H04/constant_uses.json",
     "9db18f225ce7f65e9d84e30de6ebfeeb2ce4d94659942f4fd49d721cb4eaa193"),
    ("ZSB-H10", "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json",
     "d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d"),
]

DETERMINISM = ("output depends only on the frozen input bytes: JSON with all "
               "object keys sorted, arrays sorted by exact identity keys, indent 2, "
               "trailing newline; no timestamps, host paths, environment data or "
               "runtime versions; two fresh runs are byte-identical")


class GateFail(Exception):
    pass


def fail(msg):
    raise GateFail(msg)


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
        data[task] = doc
    return data


# ------------------------------------------------------- key rebuild helpers

def canon_key(c):
    p = c["position"]
    return "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"], c["name"],
                                     c["kind"], p["file"], p["line"], p["column"])


def const_key(c):
    p = c["position"]
    return "%s::%s@%s:%d:%d" % (c["package_path"], c["name"], p["file"], p["line"],
                                p["column"])


def site_key(o):
    return "%s|%d|%d|%s" % (o["file"], o["line"], o["column"], o["operation"])


def check(cond, msg):
    if not cond:
        fail(msg)


def pmeta(doc):
    """Producer meta block: nested under "meta" (H01/H03/H10) or top-level (H04)."""
    m = doc.get("meta", doc)
    check("generator" in m and "inputs" in m,
          "input producer meta block is missing generator/inputs")
    return m


# --------------------------------------------------------- per-input rebuild

def rebuild_h01(doc):
    recs = doc["callable_signatures"]
    for k, v in recs.items():
        check(canon_key(v["canonical"]) == k,
              "ZSB-H01 canonical key rebuild mismatch at %s" % k)
    kinds = Counter(v["canonical"]["kind"] for v in recs.values())
    by_source = Counter("+".join(v["sources"]) for v in recs.values())
    joined = sum(1 for v in recs.values() if v["sources"] == ["ZSB-F06", "ZSB-G01"])
    recomputed = {
        "by_kind": dict(kinds),
        "by_source": dict(by_source),
        "callable_signatures_keyed": len(recs),
        "joined_f06_callable_to_g01_declaration": joined,
        "unmatched": {
            "zsb_f06_callables_without_g01_declaration":
                sum(1 for v in recs.values() if v["sources"] == ["ZSB-F06"]),
            "zsb_g01_callable_declarations_without_f06_record":
                sum(1 for v in recs.values() if v["sources"] == ["ZSB-G01"]),
        },
    }
    compare_counts("ZSB-H01", doc["counts"], recomputed)
    return recs


def rebuild_h03(doc, h01):
    sites = doc["error_sites"]
    for k, v in sites.items():
        check(site_key(v["observation"]) == k,
              "ZSB-H03 site key rebuild mismatch at %s" % k)
        e = v["enclosing_callable"]
        check(canon_key(e) == e["canonical_key"],
              "ZSB-H03 enclosing canonical key rebuild mismatch at %s" % k)
        tgt = h01.get(e["canonical_key"])
        if tgt is not None:
            check(e["package_path"] == tgt["canonical"]["package_path"]
                  and e["receiver"] == tgt["canonical"]["receiver"]
                  and e["name"] == tgt["canonical"]["name"]
                  and e["kind"] == tgt["canonical"]["kind"]
                  and e["position"] == tgt["canonical"]["position"],
                  "ZSB-H03 enclosing identity disagrees with ZSB-H01 canonical at %s" % k)
    ops = Counter(v["site"]["operation"] for v in sites.values())
    test_cls = doc["classifications"]["zsb_f08_test_scope_observations"]
    unmatched_sites = sum(1 for v in sites.values()
                          if v["enclosing_callable"]["canonical_key"] not in h01)
    recomputed = {
        "distinct_enclosing_callables":
            len({v["enclosing_callable"]["canonical_key"] for v in sites.values()}),
        "error_sites_by_operation": dict(ops),
        "error_sites_keyed": len(sites),
        "observations_total": len(sites) + test_cls["count"],
        "unmatched": {
            "zsb_f08_production_observations_without_exact_identity_counterpart":
                unmatched_sites,
            "zsb_f08_test_file_observations_without_zsb_g01_callable": test_cls["count"],
        },
    }
    compare_counts("ZSB-H03", doc["counts"], recomputed)
    return sites


def rebuild_h04(doc, h01, h10dec):
    calls = doc["callables"]
    consts = doc["constant_uses"]
    unresolved = doc["unresolved_dynamic"]

    for k, v in calls.items():
        check(canon_key(v["canonical"]) == k,
              "ZSB-H04 callable key rebuild mismatch at %s" % k)
        tgt = h01.get(k)
        check(tgt is not None,
              "ZSB-H04 callable %s has no exact ZSB-H01 counterpart" % k)
        check(v["canonical"] == tgt["canonical"],
              "ZSB-H04 canonical disagrees with ZSB-H01 canonical at %s" % k)
        check(v["counts"]["constant_use_sites"] == len(v["constant_use_sites"])
              and v["counts"]["dynamic_reference_sites"] == len(v["dynamic_reference_sites"])
              and v["counts"]["local_constant_declarations"] == len(v["local_constant_declarations"]),
              "ZSB-H04 callable internal counts disagree with arrays at %s" % k)

    use_sites_total = use_joined = use_unmatched = 0
    for k, v in consts.items():
        check(const_key(v["canonical"]) == k and v["record_keys"]["zsb_g02"] == k,
              "ZSB-H04 constant key rebuild mismatch at %s" % k)
        dj = v["declaration_join"]
        if dj["joined"]:
            check(dj["g01_canonical_key"] in h10dec,
                  "ZSB-H04 constant %s joins a declaration absent from ZSB-H10" % k)
        tj = v["type_declaration_join"]
        if tj["joined"]:
            check(tj["g01_canonical_key"] in h10dec,
                  "ZSB-H04 type join for %s absent from ZSB-H10" % k)
        ej = v["enclosing_callable_join"]
        check(ej["applicable"] == (v["canonical"]["scope"] == "local"),
              "ZSB-H04 enclosing join applicability disagrees with scope at %s" % k)
        if ej["joined"]:
            check(ej["g01_canonical_key"] in h01,
                  "ZSB-H04 enclosing join for %s targets a callable absent from ZSB-H01" % k)
        for u in v.get("uses", []):
            use_sites_total += 1
            cj = u["callable_join"]
            if cj["joined"]:
                use_joined += 1
                check(cj["g01_canonical_key"] in h01,
                      "ZSB-H04 use-site join for %s targets a callable absent from ZSB-H01" % k)
            else:
                use_unmatched += 1

    for u in unresolved:
        cj = u["navigation"]["callable_join"]
        if cj["joined"]:
            check(cj["g01_canonical_key"] in h01,
                  "ZSB-H04 unresolved site index %d joins a callable absent from ZSB-H01"
                  % u["index"])
    idxs = [u["index"] for u in unresolved]
    check(len(set(idxs)) == len(idxs), "ZSB-H04 unresolved_dynamic index is not unique")

    typed = sum(1 for v in consts.values() if v["facts"]["typed"])
    recomputed_join_unmatched = {
        "constant_declaration": sum(1 for v in consts.values() if not v["declaration_join"]["joined"]),
        "enclosing_callable": sum(1 for v in consts.values()
                                  if v["enclosing_callable_join"]["applicable"]
                                  and not v["enclosing_callable_join"]["joined"]),
        "type_identity": sum(1 for v in consts.values()
                             if v["type_declaration_join"]["applicable"]
                             and not v["type_declaration_join"]["joined"]),
        "unresolved_site_callable": sum(1 for u in unresolved
                                        if not u["navigation"]["callable_join"]["joined"]),
        "use_site_callable": use_unmatched,
    }
    by_section = doc["counts"]["producer_unmatched_by_section"]
    recomputed = {
        "callables_in_reverse_index": len(calls),
        "constant_declarations_joined_to_g01_const":
            sum(1 for v in consts.values() if v["declaration_join"]["joined"]),
        "constant_declarations_unmatched":
            sum(1 for v in consts.values() if not v["declaration_join"]["joined"]),
        "constants": len(consts),
        "constants_by_scope": dict(Counter(v["canonical"]["scope"] for v in consts.values())),
        "constants_typed": typed,
        "constants_untyped": len(consts) - typed,
        "constants_using_iota": sum(1 for v in consts.values() if v["facts"]["uses_iota"]),
        "enclosing_callables_joined":
            sum(1 for v in consts.values() if v["enclosing_callable_join"]["joined"]),
        "enclosing_callables_unmatched":
            sum(1 for v in consts.values()
                if v["enclosing_callable_join"]["applicable"]
                and not v["enclosing_callable_join"]["joined"]),
        "producer_unmatched_records_preserved": sum(by_section.values()),
        "reverse_constant_use_sites":
            sum(v["counts"]["constant_use_sites"] for v in calls.values()),
        "reverse_dynamic_reference_sites":
            sum(v["counts"]["dynamic_reference_sites"] for v in calls.values()),
        "reverse_local_constant_declarations":
            sum(v["counts"]["local_constant_declarations"] for v in calls.values()),
        "type_identities_joined_to_g01_type":
            sum(1 for v in consts.values() if v["type_declaration_join"]["joined"]),
        "type_identities_not_applicable":
            sum(1 for v in consts.values() if not v["type_declaration_join"]["applicable"]),
        "type_identities_unmatched":
            sum(1 for v in consts.values()
                if v["type_declaration_join"]["applicable"]
                and not v["type_declaration_join"]["joined"]),
        "unresolved_dynamic_sites": len(unresolved),
        "unresolved_dynamic_sites_joined_to_g01_callable":
            sum(1 for u in unresolved if u["navigation"]["callable_join"]["joined"]),
        "unresolved_dynamic_sites_unmatched":
            sum(1 for u in unresolved if not u["navigation"]["callable_join"]["joined"]),
        "use_sites": use_sites_total,
        "use_sites_joined_to_g01_callable": use_joined,
        "use_sites_unmatched": use_unmatched,
        "zsb_h04_join_unmatched": recomputed_join_unmatched,
        "zsb_h04_join_unmatched_total": sum(recomputed_join_unmatched.values()),
    }
    compare_counts("ZSB-H04", doc["counts"], recomputed,
                   skip={"producer_unmatched_by_section", "zsb_h04_new_unmatched_beyond_producer"})
    return calls, consts, unresolved


def rebuild_h10(doc, h01):
    dec = doc["declarations"]
    for k, v in dec.items():
        check(canon_key(v["canonical"]) == k,
              "ZSB-H10 canonical key rebuild mismatch at %s" % k)
        check(v["provenance"]["file"] == v["canonical"]["position"]["file"],
              "ZSB-H10 provenance file disagrees with canonical position at %s" % k)
    callable_keys = {k for k, v in dec.items() if v["canonical"]["kind"] in ("func", "method")}
    check(callable_keys == set(h01.keys()),
          "ZSB-H10 callable-kind key set disagrees with the ZSB-H01 universe "
          "(H10-only: %d, H01-only: %d)"
          % (len(callable_keys - set(h01.keys())), len(set(h01.keys()) - callable_keys)))
    for k in h01:
        d10 = dec[k]
        check(d10["canonical"] == h01[k]["canonical"],
              "ZSB-H10 canonical disagrees with ZSB-H01 canonical at %s" % k)
        g01facts = h01[k].get("zsb_g01_facts", {})
        check(g01facts.get("classifications") == d10["classifications"]
              and g01facts.get("navigation") == d10["navigation"]
              and g01facts.get("record_keys") == d10["record_keys"]
              and g01facts.get("sources") == d10["sources"],
              "ZSB-H10 G01 facts disagree with ZSB-H01 zsb_g01_facts at %s" % k)
    xref = doc["unmatched_g01_cross_references"]
    for item in xref["items"]:
        check(item["canonical_key"] in dec,
              "ZSB-H10 unmatched cross-reference %s is not keyed in declarations"
              % item["canonical_key"])
    xref_counts = dict(doc["counts"]["g01_unmatched_type_cross_references"])
    xref_counts["count"] = len(xref["items"])  # count rebuilt; note preserved verbatim
    recomputed = {
        "declarations_carried": len(dec),
        "by_declaration_file_join":
            dict(Counter(v["provenance"]["g09_file_join"] for v in dec.values())),
        "by_pr_resolution":
            dict(Counter(v["provenance"]["pr_resolution"] for v in dec.values())),
        "distinct_declaration_files":
            len({v["canonical"]["position"]["file"] for v in dec.values()}),
        "g01_unmatched_type_cross_references": xref_counts,
    }
    compare_counts("ZSB-H10", doc["counts"], recomputed,
                   skip={"g01_classifications_preserved_counts"})
    return dec


def cmp_count_val(task, path, decl, rec):
    if isinstance(decl, dict) or isinstance(rec, dict):
        check(isinstance(decl, dict) and isinstance(rec, dict),
              "%s counts: %s shape disagreement (%r vs %r)" % (task, path, decl, rec))
        for k in sorted(set(decl) | set(rec)):
            cmp_count_val(task, path + "." + k, decl.get(k, 0), rec.get(k, 0))
    else:
        check(decl == rec,
              "%s counts: declared %s=%r disagrees with the independent rebuild %r"
              % (task, path, decl, rec))


def compare_counts(task, declared, recomputed, skip=frozenset()):
    # strict: every top-level declared count must be rebuilt (skip = producer-declared)
    for k in declared:
        if k not in recomputed and k not in skip:
            fail("%s counts: declared key %s was not rebuilt" % (task, k))
    for k in recomputed:
        if k not in declared:
            fail("%s counts: recomputed key %s absent from the declared counts block" % (task, k))
    for k in sorted(set(declared) & set(recomputed) - skip):
        cmp_count_val(task, k, declared[k], recomputed[k])


# ------------------------------------------------------------------- output

def dump(obj):
    return (json.dumps(obj, sort_keys=True, indent=2, ensure_ascii=False) + "\n").encode("utf-8")


def build(data):
    h01 = data["ZSB-H01"]["callable_signatures"]
    # rebuild every input key/count + cross-identity gates first
    h01r = rebuild_h01(data["ZSB-H01"])
    h03r = rebuild_h03(data["ZSB-H03"], h01r)
    h10dec = rebuild_h10(data["ZSB-H10"], h01r)
    h04c, h04k, h04u = rebuild_h04(data["ZSB-H04"], h01r, h10dec)

    dossiers = {}
    for key in sorted(h01r):
        rec = h01r[key]
        dossier = {
            "canonical": rec["canonical"],
            "signature_facts": {
                "record_keys": rec["record_keys"],
                "signature": rec["signature"],
                "sources": rec["sources"],
                "zsb_g01_facts": rec.get("zsb_g01_facts"),
            },
            "error_observation_sites": {},
            "constant_use_facts": {
                "callable_record": None,
                "local_constant_declarations": {},
                "unresolved_dynamic_sites": [],
            },
            "provenance_facts": None,
        }
        dossiers[key] = dossier

    # ZSB-H03 attachments (exact enclosing canonical key only)
    h03_unmatched_sites = {}
    for skey in sorted(h03r):
        rec = h03r[skey]
        ckey = rec["enclosing_callable"]["canonical_key"]
        if ckey in dossiers:
            dossiers[ckey]["error_observation_sites"][skey] = rec
        else:
            h03_unmatched_sites[skey] = rec

    # ZSB-H04 attachments
    h04_unmatched_calls = {}
    for ckey in sorted(h04c):
        if ckey in dossiers:
            dossiers[ckey]["constant_use_facts"]["callable_record"] = h04c[ckey]
        else:
            h04_unmatched_calls[ckey] = h04c[ckey]
    consts_attached = {}
    consts_unmatched = {}
    for ckey in sorted(h04k):
        rec = h04k[ckey]
        ej = rec["enclosing_callable_join"]
        if ej["joined"] and ej["g01_canonical_key"] in dossiers:
            consts_attached[ckey] = rec
            dossiers[ej["g01_canonical_key"]]["constant_use_facts"][
                "local_constant_declarations"][ckey] = rec
        else:
            consts_unmatched[ckey] = rec
    unres_attached = []
    unres_unmatched = []
    for item in h04u:
        cj = item["navigation"]["callable_join"]
        if cj["joined"] and cj["g01_canonical_key"] in dossiers:
            unres_attached.append(item)
            dossiers[cj["g01_canonical_key"]]["constant_use_facts"][
                "unresolved_dynamic_sites"].append(item)
        else:
            unres_unmatched.append(item)
    for key in dossiers:
        dossiers[key]["constant_use_facts"]["unresolved_dynamic_sites"].sort(
            key=lambda u: (u["site"]["file"], u["site"]["line"], u["site"]["column"],
                           u["index"]))

    # ZSB-H10 attachments (exact canonical key only)
    h10_unmatched = {}
    for ckey in sorted(h10dec):
        rec = h10dec[ckey]
        if ckey in dossiers:
            dossiers[ckey]["provenance_facts"] = {
                "classifications": rec["classifications"],
                "navigation": rec["navigation"],
                "provenance": rec["provenance"],
                "record_keys": rec["record_keys"],
                "sources": rec["sources"],
            }
        else:
            h10_unmatched[ckey] = rec

    # attachment bookkeeping per dossier
    for key, d in dossiers.items():
        n_sites = len(d["error_observation_sites"])
        n_local = len(d["constant_use_facts"]["local_constant_declarations"])
        n_unres = len(d["constant_use_facts"]["unresolved_dynamic_sites"])
        has_h04 = (d["constant_use_facts"]["callable_record"] is not None
                   or n_local > 0 or n_unres > 0)
        d["attachment_counts"] = {
            "zsb_h03_error_observation_sites": n_sites,
            "zsb_h04_callable_record": d["constant_use_facts"]["callable_record"] is not None,
            "zsb_h04_local_constant_declarations": n_local,
            "zsb_h04_unresolved_dynamic_sites": n_unres,
            "zsb_h10_provenance": d["provenance_facts"] is not None,
        }
        attached = ["ZSB-H01"]
        if n_sites:
            attached.append("ZSB-H03")
        if has_h04:
            attached.append("ZSB-H04")
        if d["provenance_facts"] is not None:
            attached.append("ZSB-H10")
        d["attached_inputs"] = attached

    # ------------------------------------------------------- accounting gates
    check(len(dossiers) == len(h01r) and set(dossiers) == set(h01r),
          "every ZSB-H01 callable must be keyed exactly once in the dossier lookup")
    check(sum(len(d["error_observation_sites"]) for d in dossiers.values())
          + len(h03_unmatched_sites) == len(h03r),
          "ZSB-H03 site accounting mismatch")
    check(len(h04c) == sum(1 for d in dossiers.values()
                           if d["constant_use_facts"]["callable_record"] is not None)
          + len(h04_unmatched_calls),
          "ZSB-H04 callable-record accounting mismatch")
    check(len(consts_attached) + len(consts_unmatched) == len(h04k),
          "ZSB-H04 constant-declaration accounting mismatch")
    check(len(unres_attached) + len(unres_unmatched) == len(h04u),
          "ZSB-H04 unresolved-site accounting mismatch")
    check(sum(1 for d in dossiers.values() if d["provenance_facts"] is not None)
          + len(h10_unmatched) == len(h10dec),
          "ZSB-H10 declaration accounting mismatch")

    # ------------------------------------------------------------- unmatched
    pkg_level = {k: v for k, v in consts_unmatched.items()
                 if v["canonical"]["scope"] == "package_level"}
    other_unmatched_consts = {k: v for k, v in consts_unmatched.items()
                              if v["canonical"]["scope"] != "package_level"}
    # the only non-join constants by construction are package-level declarations;
    # a local constant that failed its enclosing join would be an explicit non-join too
    use_site_unmatched_refs = []
    for ckey in sorted(h04k):
        for u in h04k[ckey].get("uses", []):
            cj = u["callable_join"]
            if not cj["joined"]:
                use_site_unmatched_refs.append({
                    "constant_key": ckey,
                    "site": u["site"],
                    "unmatched_reason": cj["unmatched_reason"],
                })
    type_unmatched_refs = [{
        "constant_key": ckey,
        "unmatched_reason": h04k[ckey]["type_declaration_join"]["unmatched_reason"],
    } for ckey in sorted(h04k)
        if h04k[ckey]["type_declaration_join"]["applicable"]
        and not h04k[ckey]["type_declaration_join"]["joined"]]
    decl_unmatched_refs = [{
        "constant_key": ckey,
        "unmatched_reason": h04k[ckey]["declaration_join"]["unmatched_reason"],
    } for ckey in sorted(h04k) if not h04k[ckey]["declaration_join"]["joined"]]
    unres_unmatched_refs = [{
        "unresolved_dynamic_index": u["index"],
        "site": u["site"],
        "unmatched_reason": u["navigation"]["callable_join"]["unmatched_reason"],
    } for u in sorted(unres_unmatched, key=lambda x: x["index"])]

    unmatched = {
        "zsb_h03": {
            "production_error_sites_without_h01_callable": {
                "count": len(h03_unmatched_sites),
                "rule": ("a ZSB-H03 error site whose enclosing_callable canonical key "
                         "has no exact ZSB-H01 counterpart is preserved verbatim here; "
                         "never a name fallback"),
                "sites": h03_unmatched_sites,
            },
            "test_scope_observations":
                data["ZSB-H03"]["classifications"]["zsb_f08_test_scope_observations"],
            "synthetic_init_callers":
                data["ZSB-H03"]["classifications"]["zsb_g01_synthetic_init_callers"],
        },
        "zsb_h04": {
            "callable_records_without_h01_callable": {
                "count": len(h04_unmatched_calls),
                "rule": ("a ZSB-H04 callable record whose canonical key has no exact "
                         "ZSB-H01 counterpart is preserved verbatim here"),
                "records": h04_unmatched_calls,
            },
            "package_level_constant_declarations": {
                "count": len(pkg_level),
                "rule": ("package-level constant declarations are not enclosed by any "
                         "callable by construction; preserved verbatim, never attached "
                         "to a callable, never dropped"),
                "records": pkg_level,
            },
            "constant_declarations_unmatched_other": {
                "count": len(other_unmatched_consts),
                "rule": ("any other ZSB-H04 constant declaration without an exact "
                         "callable attachment (none expected: enclosing-join "
                         "applicability follows the local scope)"),
                "records": other_unmatched_consts,
            },
            "unresolved_dynamic_sites_without_callable": {
                "count": len(unres_unmatched),
                "rule": ("ZSB-H04 unresolved dynamic-reference sites whose callable "
                         "join failed are preserved verbatim with the producer reason"),
                "records": sorted(unres_unmatched, key=lambda x: x["index"]),
            },
            "producer_join_unmatched_facts": {
                "note": ("nested ZSB-H04 join facts preserved verbatim inside the "
                         "constant records above; listed here by explicit exact-key "
                         "reference so every producer non-join is visible once"),
                "zsb_h04_join_unmatched_verbatim":
                    data["ZSB-H04"]["counts"]["zsb_h04_join_unmatched"],
                "constant_declaration": decl_unmatched_refs,
                "type_identity": type_unmatched_refs,
                "use_site_callable": use_site_unmatched_refs,
                "unresolved_site_callable": unres_unmatched_refs,
            },
        },
        "zsb_h10": {
            "non_callable_declarations": {
                "count": len(h10_unmatched),
                "rule": ("ZSB-H10 declarations whose canonical kind is not func/method "
                         "are outside the callable universe by construction; preserved "
                         "verbatim, never attached, never judged"),
                "records": h10_unmatched,
            },
            "unmatched_g01_cross_references":
                data["ZSB-H10"]["unmatched_g01_cross_references"],
            "g01_classifications_preserved_counts_verbatim":
                data["ZSB-H10"]["counts"]["g01_classifications_preserved_counts"],
        },
    }

    # --------------------------------------------------------------- summary
    attached_h04_callable_records = sum(
        1 for d in dossiers.values() if d["constant_use_facts"]["callable_record"] is not None)
    n_with_error_sites = sum(1 for d in dossiers.values() if d["error_observation_sites"])
    summary = {
        "task_id": "ZSB-I01",
        "counts": {
            "dossiers_keyed": len(dossiers),
            "dossier_universe": "ZSB-H01 accepted production callables (exact canonical identity)",
            "by_kind": dict(Counter(d["canonical"]["kind"] for d in dossiers.values())),
            "callables_with_zsb_h03_error_observation_sites": n_with_error_sites,
            "callables_with_zsb_h04_callable_record": attached_h04_callable_records,
            "callables_with_zsb_h04_local_constant_declarations":
                sum(1 for d in dossiers.values()
                    if d["constant_use_facts"]["local_constant_declarations"]),
            "callables_with_zsb_h04_unresolved_dynamic_sites":
                sum(1 for d in dossiers.values()
                    if d["constant_use_facts"]["unresolved_dynamic_sites"]),
            "callables_with_zsb_h10_provenance":
                sum(1 for d in dossiers.values() if d["provenance_facts"] is not None),
            "attachments": {
                "zsb_h01_signature_facts": len(h01r),
                "zsb_h03_error_observation_sites_attached": len(h03r) - len(h03_unmatched_sites),
                "zsb_h04_callable_records_attached": attached_h04_callable_records,
                "zsb_h04_constant_declarations_attached_via_enclosing_callable": len(consts_attached),
                "zsb_h04_unresolved_dynamic_sites_attached": len(unres_attached),
                "zsb_h10_provenance_attached": sum(1 for d in dossiers.values()
                                                   if d["provenance_facts"] is not None),
            },
            "unmatched": {
                "zsb_h03_production_sites_without_h01_callable": len(h03_unmatched_sites),
                "zsb_h03_test_scope_observations":
                    data["ZSB-H03"]["classifications"]["zsb_f08_test_scope_observations"]["count"],
                "zsb_h03_synthetic_init_callers":
                    data["ZSB-H03"]["classifications"]["zsb_g01_synthetic_init_callers"]["count"],
                "zsb_h04_callable_records_without_h01_callable": len(h04_unmatched_calls),
                "zsb_h04_package_level_constant_declarations": len(pkg_level),
                "zsb_h04_constant_declarations_unmatched_other": len(other_unmatched_consts),
                "zsb_h04_unresolved_dynamic_sites_without_callable": len(unres_unmatched),
                "zsb_h10_non_callable_declarations": len(h10_unmatched),
                "zsb_h10_unmatched_g01_cross_references":
                    len(data["ZSB-H10"]["unmatched_g01_cross_references"]["items"]),
            },
            "input_accounting": {
                "zsb_h01_callable_signatures": {
                    "total": len(h01r), "keyed_once": len(dossiers), "unmatched": 0},
                "zsb_h03_error_sites": {
                    "total": len(h03r),
                    "attached": len(h03r) - len(h03_unmatched_sites),
                    "unmatched_sites": len(h03_unmatched_sites),
                    "classification_entries_preserved_verbatim": 2},
                "zsb_h04": {
                    "callable_records": {"total": len(h04c),
                                         "attached": attached_h04_callable_records,
                                         "unmatched": len(h04_unmatched_calls)},
                    "constant_declarations": {"total": len(h04k),
                                              "attached": len(consts_attached),
                                              "unmatched": len(consts_unmatched)},
                    "unresolved_dynamic_sites": {"total": len(h04u),
                                                 "attached": len(unres_attached),
                                                 "unmatched": len(unres_unmatched)}},
                "zsb_h10_declarations": {
                    "total": len(h10dec),
                    "attached_callable_identity": len(h10dec) - len(h10_unmatched),
                    "unmatched_non_callable": len(h10_unmatched)},
            },
        },
        "meta": {
            "task_id": "ZSB-I01",
            "generator": "zcode_docs/tools/ZSB-I01",
            "canonical_key_model": (
                "package_path|receiver|name|kind|file:line:column — the exact canonical "
                "callable identity already present in the inputs; every key is rebuilt "
                "from the record fields and compared before any join; the dossier "
                "universe is the ZSB-H01 accepted callable universe"),
            "join_model": {
                "guessed_joins": "none",
                "join_rule": (
                    "exact canonical identity only: ZSB-H03 sites attach via their "
                    "enclosing_callable canonical key, ZSB-H04 records via their "
                    "canonical key or their producer-recorded g01_canonical_key joins, "
                    "ZSB-H10 via the canonical declaration key; every joined key is "
                    "gate-checked against the ZSB-H01 universe and the producer "
                    "canonical fields must agree field-by-field; name-only or "
                    "nearest-location matching is never performed"),
                "identity_disagreement": (
                    "same exact identity key with disagreeing producer canonical fields, "
                    "or a producer-recorded join whose target key is absent from the "
                    "ZSB-H01/ZSB-H10 universes, is a hard stop: exit 1, no output"),
                "non_joins": (
                    "every input record that does not attach to a callable is preserved "
                    "verbatim or by explicit exact-key reference in unmatched.json "
                    "(ZSB-H03 test-scope and synthetic-init classifications, ZSB-H04 "
                    "package-level constant declarations and join-failed sites, ZSB-H10 "
                    "non-callable declarations and cross-references)"),
                "duplicate_canonical_key": "hard stop (parse-time duplicate-key detection)",
            },
            "inputs": [{
                "task_id": task,
                "artifact_path": rel,
                "artifact_sha256": pin,
                "producer_generator": pmeta(data[task])["generator"],
                "producer_inputs_verbatim": pmeta(data[task])["inputs"],
            } for task, rel, pin in INPUTS],
            "mailbox_base_commit": MAILBOX_BASE,
            "source_base_commit": SOURCE_BASE,
            "source_base_commit_role": (
                "read-only source base for ZSB-I01 source-position spot checks "
                "(issue #552 frozen contract); every producer source base referenced by "
                "the inputs holds byte-identical production .go files at this commit "
                "(declared by the producers, re-checked position-by-position by "
                "source-check.sh)"),
            "runtime": "python3 stdlib only (pure join; no Go compilation)",
            "scope_note": (
                "navigation dossier only; combines frozen signature, error-observation, "
                "constant-use and provenance facts per exact callable identity; adds no "
                "API, correctness, coverage, ownership or architecture conclusion"),
            "determinism": DETERMINISM,
        },
    }

    artifacts = {
        "callable_dossiers.json": dump({"callable_dossiers": dossiers,
                                        "counts": summary["counts"],
                                        "meta": summary["meta"]}),
        "unmatched.json": dump(unmatched),
        "summary.json": dump(summary),
    }
    return artifacts, summary


def main():
    ap = argparse.ArgumentParser(description="ZSB-I01 callable evidence dossier join")
    ap.add_argument("--repo", default=".", help="repository root holding zcode_docs/")
    ap.add_argument("--out", default=None,
                    help="output directory (default <repo>/zcode_docs/artifacts/ZSB-I01)")
    ap.add_argument("--unsafe-skip-hash-pins", action="store_true",
                    help="TEST ONLY (gate-test.sh): skip the pinned-sha256 comparison so "
                         "the deeper identity/key/accounting gates can be exercised on "
                         "tampered copies; every real run pins the frozen digests")
    args = ap.parse_args()
    repo = args.repo.rstrip("/")
    out = args.out if args.out else repo + "/zcode_docs/artifacts/ZSB-I01"
    try:
        data = load_pinned(repo, skip_pins=args.unsafe_skip_hash_pins)
        artifacts, _summary = build(data)
    except GateFail as e:
        sys.stderr.write("GATE FAIL: %s\n" % e)
        return 1
    import os
    os.makedirs(out, exist_ok=True)
    for name, blob in sorted(artifacts.items()):
        with open(out + "/" + name, "wb") as f:
            f.write(blob)
    return 0


if __name__ == "__main__":
    sys.exit(main())
