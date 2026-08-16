#!/usr/bin/env python3
"""ZSB-J01 build: one exact-identity callable neighborhood per accepted
production callable (issue #566).

Combines five frozen sidecar inputs, keyed ONLY by the exact canonical
callable identity already present in the inputs:

  ZSB-I01  callable_dossiers.json      (accepted callable universe + dossier;
                                        the spine, key format
                                        package_path|receiver|name|kind|file:line:column)
  ZSB-E01  caller_to_callee.json       (forward static call edges + sites)
           callee_to_caller.json       (reverse static call edges + sites;
                                        forward/reverse inversion is gate-proved)
           unresolved_dynamic.json     (unresolved call facts, producer-attributed)
  ZSB-E03  test_references.json        (test-file reference sites per declaration)
  ZSB-G05  callable_facets.json        (accepted runtime-facet records per callable)
           non_callable_sites.json     (non-callable facet sites; stay separate)

Navigation only. No reachability, coverage, correctness, ownership or
architecture conclusion. Producer records are preserved verbatim; every
non-join goes to unmatched.json; never a name-only or nearest-node join.
Synthetic package-init callers and non-callable sites stay separate;
unresolved calls remain unresolved. Any gate failure -> exit 1, no output.
"""

import argparse
import hashlib
import json
import sys
from collections import Counter

SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"   # frozen read-only source base
PRODUCER_BASE = "772d0bb93401e62d52b9eaa272c89b810f413de6"  # ZSB-E01/E03 declared base
MAILBOX_BASE = "f1bb635d31e3da06173821511014686e59c4bbea"   # accepted mailbox/input base

INPUTS = [
    ("ZSB-I01", "zcode_docs/artifacts/ZSB-I01/callable_dossiers.json",
     "d26aae3a1c60c3bf871e0749208eac5307287c3fea443c0e225eb0879ff2088c"),
    ("ZSB-E01", "zcode_docs/artifacts/ZSB-E01/caller_to_callee.json",
     "85c614f0c1100d2de5f2f9c4cd370494aaac419c87b0c52f5b834d9ac9c88cad"),
    ("ZSB-E01", "zcode_docs/artifacts/ZSB-E01/callee_to_caller.json",
     "c474a68be37700708844eee9b288f64c02fc62976b15a20d36bac5b7547feb49"),
    ("ZSB-E01", "zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json",
     "0616b555116b0cb5fb2d87f8c0cccb6302c2ff88e86a71c28c4d7792d210a5a5"),
    ("ZSB-E03", "zcode_docs/artifacts/ZSB-E03/test_references.json",
     "efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b"),
    ("ZSB-G05", "zcode_docs/artifacts/ZSB-G05/callable_facets.json",
     "a9637b0edd24ad4701425576d36f15392ac1e936f2326bfe43bee20d2c00405d"),
    ("ZSB-G05", "zcode_docs/artifacts/ZSB-G05/non_callable_sites.json",
     "7ff658f76458ce37c3be0a5c167940d3622178e5da9169198f0ded9543ae6bf2"),
]

DETERMINISM = ("output depends only on the frozen input bytes: JSON with all "
               "object keys sorted, arrays sorted by exact identity keys, indent 2, "
               "trailing newline; no timestamps, host paths, environment data or "
               "runtime versions; two fresh runs are byte-identical")

EDGE_KIND_BY_CALLEE_KIND = {"func": ("function", "generic_instantiation"),
                            "method": ("method",)}
UNRESOLVED_CATEGORIES = ("external", "builtin", "interface_dispatch", "func_value")
E03_KINDS = ("func", "method", "const", "type", "var")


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
    """ZSB-I01 spine key, rebuilt from the canonical record fields."""
    p = c["position"]
    return "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"], c["name"],
                                     c["kind"], p["file"], p["line"], p["column"])


def ident(c):
    """7-field exact identity of an E01-style endpoint record
    (package path, receiver, name, kind, declaration file/line/column)."""
    return (c["package_path"], c["receiver"], c["name"], c["kind"],
            c["file"], c["line"], c["column"])


def ident4(c7):
    return c7[:4]


def pos7(c7):
    return c7[4:]


def e3_ident(d):
    return (d["package_path"], d["receiver"], d["name"], d["kind"],
            d["declaration_file"], d["declaration_line"], d["declaration_column"])


def g05_record_key(c):
    """ZSB-G05 callables dict key, rebuilt from the canonical record."""
    if c["receiver"]:
        return "%s:%s:%s:%s" % (c["package_path"], c["receiver"], c["name"], c["kind"])
    return "%s::%s:%s" % (c["package_path"], c["name"], c["kind"])


def site_tuple(s):
    return (s["file"], s["line"], s["column"])


def endpoint_sort_key(c7):
    return c7


def edge_sort_key(edge):
    return (edge["endpoint"]["package_path"], edge["endpoint"]["receiver"],
            edge["endpoint"]["name"], edge["endpoint"]["kind"],
            edge["endpoint"]["file"], edge["endpoint"]["line"],
            edge["endpoint"]["column"])


# ------------------------------------------------------------- I01 spine

def rebuild_i01(doc):
    dossiers = doc["callable_dossiers"]
    for k, v in dossiers.items():
        check(canon_key(v["canonical"]) == k,
              "ZSB-I01 canonical key rebuild mismatch at %s" % k)
    kinds = Counter(v["canonical"]["kind"] for v in dossiers.values())
    attached_h03 = sum(1 for v in dossiers.values() if v["error_observation_sites"])
    attached_h04_record = sum(1 for v in dossiers.values()
                              if v["constant_use_facts"]["callable_record"] is not None)
    attached_h04_local = sum(1 for v in dossiers.values()
                             if v["constant_use_facts"]["local_constant_declarations"])
    attached_h04_unres = sum(1 for v in dossiers.values()
                             if v["constant_use_facts"]["unresolved_dynamic_sites"])
    attached_h10 = sum(1 for v in dossiers.values()
                       if v["provenance_facts"] is not None)
    h03_sites = sum(len(v["error_observation_sites"]) for v in dossiers.values())
    recomputed_counts = {
        "by_kind": dict(kinds),
        "callables_with_zsb_h03_error_observation_sites": attached_h03,
        "callables_with_zsb_h04_callable_record": attached_h04_record,
        "callables_with_zsb_h04_local_constant_declarations": attached_h04_local,
        "callables_with_zsb_h04_unresolved_dynamic_sites": attached_h04_unres,
        "callables_with_zsb_h10_provenance": attached_h10,
        "dossiers_keyed": len(dossiers),
    }
    declared = doc["counts"]
    for k, v in recomputed_counts.items():
        check(k in declared, "ZSB-I01 counts block is missing declared key %s" % k)
        check(declared[k] == v,
              "ZSB-I01 counts: %s declared %r disagrees with the independent "
              "rebuild %r" % (k, declared[k], v))
    att = declared["attachments"]
    rebuilt_att = {
        "zsb_h01_signature_facts": len(dossiers),
        "zsb_h03_error_observation_sites_attached": h03_sites,
        "zsb_h04_callable_records_attached": attached_h04_record,
        "zsb_h04_constant_declarations_attached_via_enclosing_callable":
            sum(len(v["constant_use_facts"]["local_constant_declarations"])
                for v in dossiers.values()),
        "zsb_h04_unresolved_dynamic_sites_attached":
            sum(len(v["constant_use_facts"]["unresolved_dynamic_sites"])
                for v in dossiers.values()),
        "zsb_h10_provenance_attached": attached_h10,
    }
    for k, v in rebuilt_att.items():
        check(att.get(k) == v,
              "ZSB-I01 attachment count %s declared %r disagrees with the "
              "rebuild %r" % (k, att.get(k), v))
    check(doc["meta"]["source_base_commit"] == SOURCE_BASE,
          "ZSB-I01 meta source_base_commit is not the frozen source base")
    # per-dossier attachment bookkeeping re-check (spine integrity)
    for k, v in dossiers.items():
        ac = v["attachment_counts"]
        rebuilt = {
            "zsb_h03_error_observation_sites": len(v["error_observation_sites"]),
            "zsb_h04_callable_record":
                v["constant_use_facts"]["callable_record"] is not None,
            "zsb_h04_local_constant_declarations":
                len(v["constant_use_facts"]["local_constant_declarations"]),
            "zsb_h04_unresolved_dynamic_sites":
                len(v["constant_use_facts"]["unresolved_dynamic_sites"]),
            "zsb_h10_provenance": v["provenance_facts"] is not None,
        }
        check(ac == rebuilt,
              "ZSB-I01 dossier %s attachment_counts disagree with the rebuild "
              "(%r vs %r)" % (k, ac, rebuilt))
    universe = {ident_of_canonical(v["canonical"]): k for k, v in dossiers.items()}
    check(len(universe) == len(dossiers),
          "ZSB-I01 universe identities are not unique after rebuild")
    return dossiers, universe


def ident_of_canonical(c):
    p = c["position"]
    return (c["package_path"], c["receiver"], c["name"], c["kind"],
            p["file"], p["line"], p["column"])


# ------------------------------------------------------------- ZSB-E01

def rebuild_e01_forward(doc):
    check(doc["provenance"]["task_id"] == "ZSB-E01",
          "ZSB-E01 forward provenance task_id mismatch")
    check(doc["provenance"]["source_base_commit"] == PRODUCER_BASE,
          "ZSB-E01 forward provenance source_base_commit is not the declared "
          "producer base %s" % PRODUCER_BASE)
    callers = doc["callers"]
    records = {}
    fwd_edges = {}
    fwd_sites = 0
    for rec in callers:
        c = rec["caller"]
        cid = ident(c)
        check(cid not in records, "duplicate forward caller identity %r" % (cid,))
        if c["kind"] == "init":
            check(c["name"] == "<package-init>" and c["file"] == ""
                  and c["line"] == 0 and c["column"] == 0,
                  "synthetic package-init caller record is malformed: %r" % (cid,))
        else:
            check(c["kind"] in ("func", "method"),
                  "forward caller kind %r is neither func/method nor init" % c["kind"])
        seen_callees = set()
        edge_sum = 0
        for cc in rec["callees"]:
            eid = ident(cc["callee"])
            check(eid not in seen_callees,
                  "duplicate callee %r inside forward caller %r" % (eid, cid))
            seen_callees.add(eid)
            check(cc["site_count"] == len(cc["sites"]),
                  "forward edge %r->%r site_count disagrees with the sites array"
                  % (cid, eid))
            stuples = [site_tuple(s) for s in cc["sites"]]
            check(len(set(stuples)) == len(stuples),
                  "duplicate call site inside forward edge %r->%r" % (cid, eid))
            check(cc["kind"] in EDGE_KIND_BY_CALLEE_KIND[cc["callee"]["kind"]],
                  "forward edge %r->%r kind %r disagrees with callee kind %r"
                  % (cid, eid, cc["kind"], cc["callee"]["kind"]))
            for s in cc["sites"]:
                check(c["kind"] == "init" or s["file"] == c["file"],
                      "forward call site %r is outside caller file %r"
                      % (site_tuple(s), c["file"]))
            check((cid, eid) not in fwd_edges,
                  "duplicate forward edge %r->%r across caller records" % (cid, eid))
            fwd_edges[(cid, eid)] = (cc["kind"], sorted(stuples))
            edge_sum += cc["site_count"]
            fwd_sites += cc["site_count"]
        check(rec["outgoing_count"] == edge_sum,
              "forward caller %r outgoing_count %d disagrees with the site total %d"
              % (cid, rec["outgoing_count"], edge_sum))
        records[cid] = rec
    return records, fwd_edges, fwd_sites


def rebuild_e01_reverse(doc, fwd_records, fwd_edges):
    check(doc["provenance"]["task_id"] == "ZSB-E01",
          "ZSB-E01 reverse provenance task_id mismatch")
    check(doc["provenance"]["source_base_commit"] == PRODUCER_BASE,
          "ZSB-E01 reverse provenance source_base_commit is not the declared "
          "producer base %s" % PRODUCER_BASE)
    callees = doc["callees"]
    records = {}
    rev_edges = {}
    rev_sites = 0
    for rec in callees:
        e = rec["callee"]
        eid = ident(e)
        check(eid not in records, "duplicate reverse callee identity %r" % (eid,))
        check(e["kind"] in ("func", "method"),
              "reverse callee kind %r is not func/method" % e["kind"])
        check(rec["kind"] in EDGE_KIND_BY_CALLEE_KIND[e["kind"]],
              "reverse record %r kind %r disagrees with callee kind %r"
              % (eid, rec["kind"], e["kind"]))
        seen_callers = set()
        edge_sum = 0
        for cr in rec["callers"]:
            cid = ident(cr["caller"])
            check(cid not in seen_callers,
                  "duplicate caller %r inside reverse callee %r" % (cid, eid))
            seen_callers.add(cid)
            if cr["caller"]["kind"] == "init":
                check(cr["caller"]["name"] == "<package-init>"
                      and cr["caller"]["file"] == ""
                      and cr["caller"]["line"] == 0
                      and cr["caller"]["column"] == 0,
                      "synthetic package-init reverse caller is malformed: %r" % (cid,))
            check(cr["site_count"] == len(cr["sites"]),
                  "reverse edge %r->%r site_count disagrees with the sites array"
                  % (cid, eid))
            stuples = [site_tuple(s) for s in cr["sites"]]
            check(len(set(stuples)) == len(stuples),
                  "duplicate call site inside reverse edge %r->%r" % (cid, eid))
            for s in cr["sites"]:
                check(cr["caller"]["kind"] == "init" or s["file"] == cr["caller"]["file"],
                      "reverse call site %r is outside caller file %r"
                      % (site_tuple(s), cr["caller"]["file"]))
            check((cid, eid) not in rev_edges,
                  "duplicate reverse edge %r->%r across callee records" % (cid, eid))
            rev_edges[(cid, eid)] = sorted(stuples)
            edge_sum += cr["site_count"]
            rev_sites += cr["site_count"]
        check(rec["incoming_count"] == edge_sum,
              "reverse callee %r incoming_count %d disagrees with the site total %d"
              % (eid, rec["incoming_count"], edge_sum))
        records[eid] = rec

    # ------------------------------------------------- inversion proof
    check(set(fwd_edges) == set(rev_edges),
          "forward/reverse edge key sets disagree "
          "(forward-only: %d, reverse-only: %d)"
          % (len(set(fwd_edges) - set(rev_edges)), len(set(rev_edges) - set(fwd_edges))))
    for key in fwd_edges:
        fkind, fsites = fwd_edges[key]
        check(rev_edges[key] == fsites,
              "forward/reverse site lists disagree on edge %r->%r "
              "(forward %r, reverse %r)"
              % (key[0], key[1], fsites, rev_edges[key]))
    fwd_caller_ids = {ident(r["caller"]) for r in fwd_records.values()}
    rev_caller_ids = set()
    for rec in callees:
        for cr in rec["callers"]:
            rev_caller_ids.add(ident(cr["caller"]))
    check(fwd_caller_ids == rev_caller_ids,
          "forward and reverse caller identity sets disagree "
          "(forward-only: %d, reverse-only: %d)"
          % (len(fwd_caller_ids - rev_caller_ids), len(rev_caller_ids - fwd_caller_ids)))
    fwd_callee_ids = set()
    for r in fwd_records.values():
        for cc in r["callees"]:
            fwd_callee_ids.add(ident(cc["callee"]))
    check(fwd_callee_ids == set(records),
          "forward callee identity set disagrees with the reverse callee universe "
          "(forward-only: %d, reverse-only: %d)"
          % (len(fwd_callee_ids - set(records)), len(set(records) - fwd_callee_ids)))
    return records, rev_edges, rev_sites


def rebuild_e01_unresolved(doc, fwd_records):
    check(doc["provenance"]["task_id"] == "ZSB-E01",
          "ZSB-E01 unresolved provenance task_id mismatch")
    check(doc["provenance"]["source_base_commit"] == PRODUCER_BASE,
          "ZSB-E01 unresolved provenance source_base_commit is not the declared "
          "producer base %s" % PRODUCER_BASE)
    check(doc["unresolved_count"] == len(doc["items"]),
          "ZSB-E01 unresolved_count %d disagrees with the items array %d"
          % (doc["unresolved_count"], len(doc["items"])))
    items = []
    seen = set()
    for it in doc["items"]:
        cid = ident(it["caller"])
        check(it["category"] in UNRESOLVED_CATEGORIES,
              "ZSB-E01 unresolved category %r is unknown" % it["category"])
        key = (cid, site_tuple(it["site"]))
        check(key not in seen, "duplicate ZSB-E01 unresolved item %r" % (key,))
        seen.add(key)
        items.append(it)
    return items


# ------------------------------------------------------------- ZSB-E03

def rebuild_e03(doc):
    check(doc["meta"]["task_id"] == "ZSB-E03", "ZSB-E03 meta task_id mismatch")
    check(doc["meta"]["source_base_commit"] == PRODUCER_BASE,
          "ZSB-E03 meta source_base_commit is not the declared producer base %s"
          % PRODUCER_BASE)
    decls = doc["declarations"]
    seen = set()
    total_refs = 0
    for d in decls:
        i = e3_ident(d)
        check(i not in seen, "duplicate ZSB-E03 declaration identity %r" % (i,))
        seen.add(i)
        check(d["kind"] in E03_KINDS,
              "ZSB-E03 declaration kind %r is unknown" % d["kind"])
        check(d["test_reference_count"] == len(d["references"]),
              "ZSB-E03 test_reference_count %d disagrees with the references "
              "array %d at %r" % (d["test_reference_count"], len(d["references"]), i))
        rseen = set()
        for r in d["references"]:
            rk = (r["file"], r["line"], r["column"], r["role"],
                  r["enclosing_function"])
            check(rk not in rseen,
                  "duplicate ZSB-E03 reference %r inside declaration %r" % (rk, i))
            rseen.add(rk)
        total_refs += d["test_reference_count"]
    return decls, total_refs


# ------------------------------------------------------------- ZSB-G05

def g05_facet_record_count(rec):
    n = 0
    for task_groups in rec["facets"].values():
        for arr in task_groups.values():
            check(isinstance(arr, list),
                  "ZSB-G05 facet group is not a list at %r" % rec)
            n += len(arr)
    return n


def rebuild_g05(doc, noncall):
    check(doc["meta"]["source_base_commit"] == SOURCE_BASE,
          "ZSB-G05 facets meta source_base_commit is not the frozen source base")
    check(doc["callable_universe"] == len(doc["callables"]),
          "ZSB-G05 callable_universe %d disagrees with the callables dict %d"
          % (doc["callable_universe"], len(doc["callables"])))
    records = {}
    seen = set()
    facet_records = 0
    for k, v in doc["callables"].items():
        check(g05_record_key(v["canonical"]) == k,
              "ZSB-G05 record key rebuild mismatch at %s" % k)
        c = v["canonical"]
        gid = (c["package_path"], c["receiver"], c["name"], c["kind"],
               v["declaration"]["file"], v["declaration"]["line"],
               v["declaration"]["column"])
        check(gid not in seen, "duplicate ZSB-G05 callable identity %r" % (gid,))
        seen.add(gid)
        n = g05_facet_record_count(v)
        check(v["facet_record_count"] == n,
              "ZSB-G05 facet_record_count %d disagrees with the computed %d at %s"
              % (v["facet_record_count"], n, k))
        facet_records += n
        records[gid] = v
    check(doc["callables_with_facets"]
          == sum(1 for v in records.values() if v["facet_record_count"] > 0),
          "ZSB-G05 callables_with_facets disagrees with the rebuild")
    check(noncall["meta"]["source_base_commit"] == SOURCE_BASE,
          "ZSB-G05 non_callable meta source_base_commit is not the frozen source base")
    check(noncall["site_count"] == len(noncall["sites"]),
          "ZSB-G05 non_callable site_count disagrees with the sites array")
    for s in noncall["sites"]:
        check("identity" in s and "classification" in s,
              "ZSB-G05 non-callable site is missing identity/classification")
    return records, facet_records


# ------------------------------------------------ canonical-position conflict

def check_position_conflicts(idents, universe4, label):
    """Same 4-field callable identity with a different declaration position is a
    canonical-position conflict (hard stop), never a silent non-join."""
    for i in idents:
        if ident4(i) in universe4 and i not in universe4[ident4(i)]:
            fail("canonical-position conflict: %s identity %r shares "
                 "package/receiver/name/kind with the ZSB-I01 callable %r but "
                 "disagrees on the declaration position"
                 % (label, i, universe4[ident4(i)]))


# ------------------------------------------------------------------- output

def dump(obj):
    return (json.dumps(obj, sort_keys=True, indent=2, ensure_ascii=False)
            + "\n").encode("utf-8")


def build(data):
    i01 = data[("ZSB-I01", "callable_dossiers.json")]
    fwd = data[("ZSB-E01", "caller_to_callee.json")]
    rev = data[("ZSB-E01", "callee_to_caller.json")]
    unres = data[("ZSB-E01", "unresolved_dynamic.json")]
    e03 = data[("ZSB-E03", "test_references.json")]
    g05 = data[("ZSB-G05", "callable_facets.json")]
    g05nc = data[("ZSB-G05", "non_callable_sites.json")]

    # rebuild every input key + spine counts first
    dossiers, universe = rebuild_i01(i01)
    universe4 = {}
    for i, k in universe.items():
        universe4.setdefault(ident4(i), {})[i] = k
    fwd_records, fwd_edges, fwd_sites_total = rebuild_e01_forward(fwd)
    rev_records, rev_edges, rev_sites_total = rebuild_e01_reverse(
        rev, fwd_records, fwd_edges)
    check(fwd_sites_total == rev_sites_total,
          "forward/reverse total site counts disagree (%d vs %d)"
          % (fwd_sites_total, rev_sites_total))
    unresolved_items = rebuild_e01_unresolved(unres, fwd_records)
    for it in unresolved_items:
        cid = ident(it["caller"])
        check(cid in fwd_records or cid in universe or it["caller"]["kind"] == "init",
              "ZSB-E01 unresolved caller %r is attributable to no known callable "
              "universe or forward caller record" % (cid,))
    e03_decls, e03_refs_total = rebuild_e03(e03)
    g05_records, g05_facet_records_total = rebuild_g05(g05, g05nc)

    # canonical-position conflicts (near-identity is a hard stop, never a non-join)
    fwd_caller_ids = set(fwd_records)
    rev_callee_ids = set(rev_records)
    fwd_callee_ids = {e for (c, e) in fwd_edges}
    rev_caller_ids = {c for (c, e) in rev_edges}
    unres_caller_ids = {ident(it["caller"]) for it in unresolved_items}
    for idset, label in ((fwd_caller_ids, "ZSB-E01 forward caller"),
                         (rev_callee_ids, "ZSB-E01 reverse callee"),
                         (fwd_callee_ids, "ZSB-E01 forward callee"),
                         (rev_caller_ids, "ZSB-E01 reverse caller"),
                         (unres_caller_ids, "ZSB-E01 unresolved caller")):
        check_position_conflicts(idset, universe4, label)
    e03_callable_ids = [e3_ident(d) for d in e03_decls
                        if d["kind"] in ("func", "method")]
    check_position_conflicts(e03_callable_ids, universe4, "ZSB-E03 declaration")
    check_position_conflicts(set(g05_records), universe4, "ZSB-G05 callable")

    # ------------------------------------------------------------ joins
    neighborhoods = {}
    for key in sorted(set(universe.values())):
        d = dossiers[key]
        neighborhoods[key] = {
            "canonical": d["canonical"],
            "i01_dossier": d,
            "call_neighborhood": {
                "outgoing_edges": [],
                "incoming_edges": [],
                "outgoing_site_count": 0,
                "incoming_site_count": 0,
            },
            "unresolved_call_facts": [],
            "test_references": None,
            "runtime_facets": None,
            "attached_inputs": ["ZSB-I01"],
        }

    # ZSB-E01 forward: outgoing edges attach under the exact caller identity
    init_caller_records = {}
    init_caller_edges = []
    fwd_unmatched_other = {}
    for cid in sorted(fwd_records):
        rec = fwd_records[cid]
        if cid in universe:
            nb = neighborhoods[universe[cid]]
            for cc in sorted(rec["callees"],
                             key=lambda x: edge_sort_key({"endpoint": x["callee"]})):
                nb["call_neighborhood"]["outgoing_edges"].append(cc)
                nb["call_neighborhood"]["outgoing_site_count"] += cc["site_count"]
            nb["attached_inputs"].append("ZSB-E01")
        elif rec["caller"]["kind"] == "init":
            init_caller_records[cid] = rec
            for cc in sorted(rec["callees"],
                             key=lambda x: edge_sort_key({"endpoint": x["callee"]})):
                init_caller_edges.append({"caller": rec["caller"], "edge": cc})
        else:
            fwd_unmatched_other[cid] = rec

    # ZSB-E01 reverse: incoming edges attach under the exact callee identity
    rev_unmatched = {}
    for eid in sorted(rev_records):
        rec = rev_records[eid]
        if eid in universe:
            nb = neighborhoods[universe[eid]]
            for cr in sorted(rec["callers"],
                             key=lambda x: edge_sort_key({"endpoint": x["caller"]})):
                nb["call_neighborhood"]["incoming_edges"].append(cr)
                nb["call_neighborhood"]["incoming_site_count"] += cr["site_count"]
            if "ZSB-E01" not in nb["attached_inputs"]:
                nb["attached_inputs"].append("ZSB-E01")
        else:
            rev_unmatched[eid] = rec

    # ZSB-E01 unresolved: attributed by the producer caller identity only
    unres_attached = 0
    unres_init = []
    unres_unmatched_other = []
    for it in unresolved_items:
        cid = ident(it["caller"])
        if cid in universe:
            neighborhoods[universe[cid]]["unresolved_call_facts"].append(it)
            unres_attached += 1
        elif it["caller"]["kind"] == "init":
            unres_init.append(it)
        else:
            unres_unmatched_other.append(it)
    for nb in neighborhoods.values():
        nb["unresolved_call_facts"].sort(
            key=lambda x: (x["site"]["file"], x["site"]["line"], x["site"]["column"],
                           x["caller"]["package_path"], x["caller"]["receiver"],
                           x["caller"]["name"], x["fun_text"]))
        if nb["unresolved_call_facts"] and "ZSB-E01" not in nb["attached_inputs"]:
            nb["attached_inputs"].append("ZSB-E01")

    # ZSB-E03: test references attach under the exact declaration identity
    e03_attached = {}
    e03_unmatched = []
    e03_refs_attached = 0
    for d in e03_decls:
        i = e3_ident(d)
        if i in universe:
            check(universe[i] not in e03_attached,
                  "ZSB-E03 declaration joins the same callable twice (%r)" % (i,))
            e03_attached[universe[i]] = d
            neighborhoods[universe[i]]["test_references"] = {
                "declaration_record_key": universe[i],
                "package_path": d["package_path"],
                "receiver": d["receiver"],
                "name": d["name"],
                "kind": d["kind"],
                "declaration_file": d["declaration_file"],
                "declaration_line": d["declaration_line"],
                "declaration_column": d["declaration_column"],
                "test_reference_count": d["test_reference_count"],
                "references": d["references"],
            }
            e03_refs_attached += d["test_reference_count"]
            if "ZSB-E03" not in neighborhoods[universe[i]]["attached_inputs"]:
                neighborhoods[universe[i]]["attached_inputs"].append("ZSB-E03")
        else:
            e03_unmatched.append(d)

    # ZSB-G05: runtime facets attach under the exact callable identity
    g05_attached = {}
    g05_unmatched = []
    for gid in sorted(g05_records):
        rec = g05_records[gid]
        if gid in universe:
            key = universe[gid]
            check(key not in g05_attached,
                  "ZSB-G05 callable joins the same neighborhood twice (%r)" % (gid,))
            g05_attached[key] = rec
            neighborhoods[key]["runtime_facets"] = {
                "record_key_g05": g05_record_key(rec["canonical"]),
                "canonical": rec["canonical"],
                "declaration": rec["declaration"],
                "facet_record_count": rec["facet_record_count"],
                "facets": rec["facets"],
            }
            if "ZSB-G05" not in neighborhoods[key]["attached_inputs"]:
                neighborhoods[key]["attached_inputs"].append("ZSB-G05")
        else:
            g05_unmatched.append(rec)

    for nb in neighborhoods.values():
        nb["attached_inputs"] = sorted(set(nb["attached_inputs"]))

    # ---------------------------------------------------- accounting gates
    check(len(neighborhoods) == len(dossiers),
          "neighborhood universe must equal the ZSB-I01 spine exactly")
    out_edges_attached = sum(len(nb["call_neighborhood"]["outgoing_edges"])
                             for nb in neighborhoods.values())
    out_sites_attached = sum(nb["call_neighborhood"]["outgoing_site_count"]
                             for nb in neighborhoods.values())
    in_edges_attached = sum(len(nb["call_neighborhood"]["incoming_edges"])
                            for nb in neighborhoods.values())
    in_sites_attached = sum(nb["call_neighborhood"]["incoming_site_count"]
                            for nb in neighborhoods.values())
    check(out_edges_attached + len(init_caller_edges) == len(fwd_edges),
          "ZSB-E01 forward edge accounting mismatch (attached %d + init %d != %d)"
          % (out_edges_attached, len(init_caller_edges), len(fwd_edges)))
    check(out_sites_attached + sum(e["edge"]["site_count"] for e in init_caller_edges)
          == fwd_sites_total,
          "ZSB-E01 forward site accounting mismatch")
    check(in_edges_attached == len(rev_edges),
          "ZSB-E01 reverse edge accounting mismatch (attached %d != %d)"
          % (in_edges_attached, len(rev_edges)))
    check(in_sites_attached == rev_sites_total,
          "ZSB-E01 reverse site accounting mismatch (%d != %d)"
          % (in_sites_attached, rev_sites_total))
    fwd_callers_attached = sum(1 for cid in fwd_records if cid in universe)
    check(len(fwd_records) == fwd_callers_attached + len(init_caller_records)
          + len(fwd_unmatched_other),
          "ZSB-E01 forward caller-record accounting mismatch")
    rev_callees_attached = sum(1 for eid in rev_records if eid in universe)
    check(len(rev_records) == rev_callees_attached + len(rev_unmatched),
          "ZSB-E01 reverse callee-record accounting mismatch")
    check(unres_attached + len(unres_init) + len(unres_unmatched_other)
          == len(unresolved_items),
          "ZSB-E01 unresolved item accounting mismatch")
    check(len(e03_attached) + len(e03_unmatched) == len(e03_decls),
          "ZSB-E03 declaration accounting mismatch")
    e03_refs_unmatched = sum(d["test_reference_count"] for d in e03_unmatched)
    check(e03_refs_attached + e03_refs_unmatched == e03_refs_total,
          "ZSB-E03 reference accounting mismatch")
    check(len(g05_attached) + len(g05_unmatched) == len(g05_records),
          "ZSB-G05 callable accounting mismatch")
    facet_records_attached = sum(v["facet_record_count"] for v in g05_attached.values())
    check(facet_records_attached == g05_facet_records_total,
          "ZSB-G05 facet record accounting mismatch")
    g05_site_count = g05nc["site_count"]

    # ------------------------------------------------------------ unmatched
    unmatched = {
        "zsb_e01": {
            "synthetic_package_init_callers": {
                "count": len(init_caller_records),
                "rule": ("ZSB-E01 synthetic package-init caller records carry no "
                         "declaration position (file \"\", line 0, column 0) and "
                         "therefore never join a callable identity; their forward "
                         "records are preserved verbatim here, and their call edges "
                         "stay visible only as producer-recorded reverse records in "
                         "the callee neighborhoods; they never become a neighborhood"),
                "records": [init_caller_records[cid] for cid in sorted(init_caller_records)],
            },
            "synthetic_package_init_unresolved_sites": {
                "count": len(unres_init),
                "rule": ("ZSB-E01 unresolved call facts attributed by the producer to "
                         "a synthetic package-init caller stay unresolved and "
                         "separate; preserved verbatim, never attached to a callable"),
                "records": unres_init,
            },
            "forward_callers_without_callable_identity_other": {
                "count": len(fwd_unmatched_other),
                "rule": ("any non-init ZSB-E01 forward caller whose exact identity "
                         "has no ZSB-I01 counterpart (none expected at the frozen "
                         "bases); preserved verbatim, never a name-only join"),
                "records": [fwd_unmatched_other[cid]
                            for cid in sorted(fwd_unmatched_other)],
            },
            "forward_edges_from_synthetic_init_callers": {
                "count": len(init_caller_edges),
                "rule": ("the forward form of each edge whose caller is a synthetic "
                         "package-init caller; the reverse form of the same edges is "
                         "attached (verbatim) to the callee neighborhoods, so every "
                         "E01 edge record is accounted exactly once per direction"),
                "records": init_caller_edges,
            },
            "reverse_callees_without_callable_identity": {
                "count": len(rev_unmatched),
                "rule": ("any ZSB-E01 reverse callee record whose exact identity has "
                         "no ZSB-I01 counterpart (none expected at the frozen bases)"),
                "records": [rev_unmatched[eid] for eid in sorted(rev_unmatched)],
            },
            "unresolved_sites_without_callable_other": {
                "count": len(unres_unmatched_other),
                "rule": ("ZSB-E01 unresolved call facts whose caller is neither a "
                         "ZSB-I01 callable nor a synthetic package-init caller "
                         "(none expected at the frozen bases)"),
                "records": unres_unmatched_other,
            },
        },
        "zsb_e03": {
            "non_callable_declarations": {
                "count": len(e03_unmatched),
                "rule": ("ZSB-E03 declarations whose kind is not func/method (const, "
                         "type, var) are outside the callable universe by "
                         "construction; preserved verbatim with their reference "
                         "sites, never attached to a callable, never judged"),
                "records": sorted(e03_unmatched, key=e3_ident),
            },
        },
        "zsb_g05": {
            "non_callable_sites": {
                "count": g05_site_count,
                "rule": ("ZSB-G05 non-callable sites (interface method declarations, "
                         "type declaration sites, package-scope value declaration "
                         "sites) are not callables by construction; preserved "
                         "verbatim, separate from every neighborhood"),
                "records": g05nc["sites"],
            },
        },
    }

    # -------------------------------------------------------------- summary
    kinds = Counter(nb["canonical"]["kind"] for nb in neighborhoods.values())
    summary = {
        "task_id": "ZSB-J01",
        "counts": {
            "neighborhoods_keyed": len(neighborhoods),
            "neighborhood_universe": ("ZSB-I01 accepted production callables "
                                      "(exact canonical identity; every key rebuilt "
                                      "from the record fields before any join)"),
            "by_kind": dict(kinds),
            "neighborhoods_with_outgoing_edges":
                sum(1 for nb in neighborhoods.values()
                    if nb["call_neighborhood"]["outgoing_edges"]),
            "neighborhoods_with_incoming_edges":
                sum(1 for nb in neighborhoods.values()
                    if nb["call_neighborhood"]["incoming_edges"]),
            "neighborhoods_with_unresolved_call_facts":
                sum(1 for nb in neighborhoods.values()
                    if nb["unresolved_call_facts"]),
            "neighborhoods_with_test_references":
                sum(1 for nb in neighborhoods.values() if nb["test_references"]),
            "neighborhoods_with_runtime_facets":
                sum(1 for nb in neighborhoods.values()
                    if nb["runtime_facets"] is not None),
            "attachments": {
                "zsb_i01_dossiers_verbatim": len(dossiers),
                "zsb_e01_outgoing_edges_attached": out_edges_attached,
                "zsb_e01_outgoing_sites_attached": out_sites_attached,
                "zsb_e01_incoming_edges_attached": in_edges_attached,
                "zsb_e01_incoming_sites_attached": in_sites_attached,
                "zsb_e01_unresolved_call_facts_attached": unres_attached,
                "zsb_e03_declarations_attached": len(e03_attached),
                "zsb_e03_references_attached": e03_refs_attached,
                "zsb_g05_callable_facet_records_attached": len(g05_attached),
                "zsb_g05_facet_records_attached": facet_records_attached,
            },
            "unmatched": {
                "zsb_e01_synthetic_package_init_callers": len(init_caller_records),
                "zsb_e01_synthetic_package_init_unresolved_sites": len(unres_init),
                "zsb_e01_forward_edges_from_synthetic_init_callers":
                    len(init_caller_edges),
                "zsb_e01_forward_callers_without_callable_other":
                    len(fwd_unmatched_other),
                "zsb_e01_reverse_callees_without_callable": len(rev_unmatched),
                "zsb_e01_unresolved_sites_without_callable_other":
                    len(unres_unmatched_other),
                "zsb_e03_non_callable_declarations": len(e03_unmatched),
                "zsb_e03_references_in_non_callable_declarations": e03_refs_unmatched,
                "zsb_g05_non_callable_sites": g05_site_count,
                "zsb_g05_callables_without_callable_identity": len(g05_unmatched),
            },
            "input_accounting": {
                "zsb_i01_callable_dossiers": {
                    "total": len(dossiers), "keyed_once": len(neighborhoods),
                    "unmatched": 0},
                "zsb_e01": {
                    "forward_caller_records": {
                        "total": len(fwd_records),
                        "attached": len(fwd_records) - len(init_caller_records)
                        - len(fwd_unmatched_other),
                        "synthetic_init_separate": len(init_caller_records),
                        "unmatched_other": len(fwd_unmatched_other)},
                    "forward_edges": {
                        "total": len(fwd_edges),
                        "attached_outgoing": out_edges_attached,
                        "synthetic_init_outgoing_separate": len(init_caller_edges)},
                    "forward_sites": {
                        "total": fwd_sites_total,
                        "attached_outgoing": out_sites_attached,
                        "synthetic_init_outgoing_separate":
                            fwd_sites_total - out_sites_attached},
                    "reverse_callee_records": {
                        "total": len(rev_records),
                        "attached": rev_callees_attached,
                        "unmatched": len(rev_unmatched)},
                    "reverse_edges": {
                        "total": len(rev_edges),
                        "attached_incoming": in_edges_attached},
                    "reverse_sites": {
                        "total": rev_sites_total,
                        "attached_incoming": in_sites_attached},
                    "unresolved_items": {
                        "total": len(unresolved_items),
                        "attached": unres_attached,
                        "synthetic_init_separate": len(unres_init),
                        "unmatched_other": len(unres_unmatched_other)},
                },
                "zsb_e03_declarations": {
                    "total": len(e03_decls),
                    "attached": len(e03_attached),
                    "unmatched_non_callable": len(e03_unmatched),
                    "references_total": e03_refs_total,
                    "references_attached": e03_refs_attached,
                    "references_unmatched": e03_refs_unmatched},
                "zsb_g05": {
                    "callable_records": {
                        "total": len(g05_records),
                        "attached": len(g05_attached),
                        "unmatched": len(g05_unmatched)},
                    "facet_records": {
                        "total": g05_facet_records_total,
                        "attached": facet_records_attached},
                    "non_callable_sites": {
                        "total": g05_site_count, "separate": g05_site_count},
                },
            },
        },
        "meta": {
            "task_id": "ZSB-J01",
            "generator": "zcode_docs/tools/ZSB-J01",
            "canonical_key_model": (
                "package_path|receiver|name|kind|file:line:column — the exact "
                "ZSB-I01 canonical callable identity; every spine key is rebuilt "
                "from the record fields and compared before any join; ZSB-E01 "
                "endpoints join by the same 7-field identity, ZSB-E03 by "
                "package/receiver/name/kind + declaration file:line:column, ZSB-G05 "
                "by canonical fields + declaration position"),
            "join_model": {
                "guessed_joins": "none",
                "join_rule": (
                    "exact identity only: package path, receiver, name, kind and "
                    "declaration position must all agree; ZSB-E01 forward/reverse "
                    "must invert exactly (same edge set, same site lists); name-only "
                    "or nearest-node matching is never performed"),
                "identity_disagreement": (
                    "same 4-field identity with a different declaration position "
                    "(canonical-position conflict), a forward/reverse disagreement, "
                    "or a producer count that the rebuild cannot reproduce is a hard "
                    "stop: exit 1, no output"),
                "non_joins": (
                    "synthetic package-init callers and their unresolved facts, "
                    "ZSB-E03 non-callable declarations (const/type/var), and ZSB-G05 "
                    "non-callable sites stay separate in unmatched.json, preserved "
                    "verbatim; unresolved calls remain unresolved"),
                "duplicate_canonical_key": "hard stop (parse-time duplicate-key "
                                           "detection)",
            },
            "inputs": [
                {"task_id": "ZSB-I01",
                 "artifact_path": "zcode_docs/artifacts/ZSB-I01/callable_dossiers.json",
                 "artifact_sha256": INPUTS[0][2],
                 "producer_generator": i01["meta"]["generator"],
                 "producer_inputs_verbatim": i01["meta"]["inputs"]},
                {"task_id": "ZSB-E01",
                 "artifact_path": "zcode_docs/artifacts/ZSB-E01/caller_to_callee.json",
                 "artifact_sha256": INPUTS[1][2],
                 "producer_generator": fwd["provenance"]["generator"],
                 "producer_source_base_commit":
                     fwd["provenance"]["source_base_commit"],
                 "producer_meta_ref_verbatim": fwd["meta_ref"]},
                {"task_id": "ZSB-E01",
                 "artifact_path": "zcode_docs/artifacts/ZSB-E01/callee_to_caller.json",
                 "artifact_sha256": INPUTS[2][2],
                 "producer_generator": rev["provenance"]["generator"],
                 "producer_source_base_commit":
                     rev["provenance"]["source_base_commit"],
                 "producer_meta_ref_verbatim": rev["meta_ref"]},
                {"task_id": "ZSB-E01",
                 "artifact_path": "zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json",
                 "artifact_sha256": INPUTS[3][2],
                 "producer_generator": unres["provenance"]["generator"],
                 "producer_source_base_commit":
                     unres["provenance"]["source_base_commit"],
                 "producer_meta_ref_verbatim": unres["meta_ref"]},
                {"task_id": "ZSB-E03",
                 "artifact_path": "zcode_docs/artifacts/ZSB-E03/test_references.json",
                 "artifact_sha256": INPUTS[4][2],
                 "producer_generator": e03["meta"]["generator"],
                 "producer_source_base_commit": e03["meta"]["source_base_commit"]},
                {"task_id": "ZSB-G05",
                 "artifact_path": "zcode_docs/artifacts/ZSB-G05/callable_facets.json",
                 "artifact_sha256": INPUTS[5][2],
                 "producer_generator": g05["meta"]["generator"],
                 "producer_source_base_commit": g05["meta"]["source_base_commit"]},
                {"task_id": "ZSB-G05",
                 "artifact_path": "zcode_docs/artifacts/ZSB-G05/non_callable_sites.json",
                 "artifact_sha256": INPUTS[6][2],
                 "producer_generator": g05nc["meta"]["generator"],
                 "producer_source_base_commit": g05nc["meta"]["source_base_commit"]},
            ],
            "mailbox_base_commit": MAILBOX_BASE,
            "source_base_commit": SOURCE_BASE,
            "source_base_commit_role": (
                "read-only source base for the ZSB-J01 frozen-source position "
                "checks (source-check.sh); ZSB-I01 and ZSB-G05 declare this exact "
                "base; ZSB-E01 and ZSB-E03 declare the earlier producer base "
                + PRODUCER_BASE + ", which scope-check.sh recomputes as an "
                "ancestor of " + SOURCE_BASE[:7] + " with a docs-only intervening "
                "diff, so every production .go file the producers read is "
                "byte-identical at both bases"),
            "runtime": "python3 stdlib only (pure join; no Go compilation)",
            "scope_note": (
                "navigation only; one exact-identity neighborhood per accepted "
                "production callable with its frozen ZSB-I01 dossier, direct static "
                "callers/callees, producer-attributed unresolved call facts, test "
                "reference sites and accepted runtime-facet records; adds no "
                "reachability, coverage, correctness, ownership or architecture "
                "conclusion"),
            "determinism": DETERMINISM,
        },
    }

    artifacts = {
        "callable_neighborhoods.json": dump({
            "callable_neighborhoods": neighborhoods,
            "counts": summary["counts"],
            "meta": summary["meta"],
        }),
        "unmatched.json": dump(unmatched),
        "summary.json": dump(summary),
    }
    return artifacts, summary


def main():
    ap = argparse.ArgumentParser(
        description="ZSB-J01 callable call/test/facet neighborhood join")
    ap.add_argument("--repo", default=".", help="repository root holding zcode_docs/")
    ap.add_argument("--out", default=None,
                    help="output directory (default <repo>/zcode_docs/artifacts/ZSB-J01)")
    ap.add_argument("--unsafe-skip-hash-pins", action="store_true",
                    help="TEST ONLY (gate-test.sh): skip the pinned-sha256 comparison "
                         "so the deeper identity/key/inversion/accounting gates can "
                         "be exercised on tampered copies; every real run pins the "
                         "frozen digests")
    args = ap.parse_args()
    repo = args.repo.rstrip("/")
    out = args.out if args.out else repo + "/zcode_docs/artifacts/ZSB-J01"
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
