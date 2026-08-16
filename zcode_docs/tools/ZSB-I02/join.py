#!/usr/bin/env python3
"""ZSB-I02 join: exact declaration-keyed type/construction evidence dossier.

Builds one navigation dossier keyed by the canonical declaration keys
carried by the accepted ZSB-H10 provenance lookup, attaching:

  * composite-literal construction sites (ZSB-H02) via the producer-recorded
    exact canonical keys (named-type axis and enclosing-callable axis),
  * interface facts (ZSB-H05 interfaces.json) via each interface record's
    record_keys.zsb_g01_declaration,
  * method facts (ZSB-H05 methods.json) via each method record's own
    canonical key (receiver-type dossiers receive method-key references only),
  * repository provenance (ZSB-H10) verbatim for every keyed declaration.

Lookup data only. Joins are exact canonical declaration key equality with
exact canonical position agreement across inputs; anonymous/external
constructions, satisfaction-pair type sides without a declaration join and
methods without interface links are preserved explicitly in unmatched.json.
No interface satisfaction or type ownership is ever inferred here; the
interface facts are copied verbatim from the frozen ZSB-H05 bytes.

Gates (each exits 1 and writes no output on failure):
  * input drift      -- every input blob must hash to its frozen pin;
  * duplicate key    -- inputs parse with a duplicate-key-rejecting hook;
  * key reconstruction-- every producer-recorded canonical key must equal the
                        key rebuilt from its own canonical block;
  * canonical-position conflict -- the same canonical key must carry the same
                        kind/name/package_path/receiver/position in every
                        input that records it;
  * accounting       -- every construction, interface and method record is
                        attached exactly once or explicitly unmatched.

Determinism: outputs depend only on the frozen input bytes; all object keys
sorted, arrays sorted by exact identity keys, indent 2, trailing newline; no
timestamps, host paths, environment data or runtime versions.

Usage:
  join.py --repo <repo-root> --mailbox <commit> --out-dir <dir>
Inputs are read as git blobs of <commit>; never from a mutable working tree.
"""

import argparse
import copy
import hashlib
import json
import subprocess
import sys

TASK_ID = "ZSB-I02"
GENERATOR = "zcode_docs/tools/ZSB-I02"
MAILBOX_BASE = "4c1132bbde7e53c1d1a878986e899f23442e7c33"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

INPUT_PINS = [
    # (task_id, artifact_path, sha256)
    ("ZSB-H02", "zcode_docs/artifacts/ZSB-H02/construction_sites.json",
     "911f2a9283878b64b4cd5295bb509427df92c95c01d53015a67f5584432d5741"),
    ("ZSB-H05", "zcode_docs/artifacts/ZSB-H05/interfaces.json",
     "1de85218d15bdd62d5910f08f4c3edfb1c3e146830c0ff28ad5f99a43df1f64a"),
    ("ZSB-H05", "zcode_docs/artifacts/ZSB-H05/methods.json",
     "db95e4ecb52c61bfb74037b76fe028f63a17b5701e2892d2c5eb527c9eba0e41"),
    ("ZSB-H10", "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json",
     "d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d"),
]

DETERMINISM = ("output depends only on the frozen input bytes: JSON with all "
               "object keys sorted, arrays sorted by exact identity keys "
               "(canonical declaration key, site key or pair key), indent 2, "
               "trailing newline; no timestamps, host paths, environment data "
               "or runtime versions; two fresh runs are byte-identical")
RUNTIME = "python3 stdlib only (pure join; no Go compilation)"
SCOPE_NOTE = ("navigation lookup only: which declaration each composite "
              "literal constructs and sits in, which interface and method "
              "facts the frozen inputs record for each declaration key, and "
              "the repository provenance ZSB-H10 carries for it; no "
              "ownership, contract, provider, consumer, satisfaction, "
              "completeness, coverage or architecture conclusion is drawn")
SOURCE_BASE_ROLE = ("read-only source base for ZSB-I02 source-checks (issue "
                    "#553 frozen contract); identical to the producer-declared "
                    "source base of every consumed ZSB-H task "
                    "(ZSB-H02/H05/H10 all pin 64499df), so every recorded "
                    "position resolves at this commit")

IDENTITY_MODEL = {
    "declaration_key": ("ZSB-G01 canonical convention "
                        "package_path|receiver|name|kind|file:line:column; "
                        "every producer-recorded key is rebuilt from its own "
                        "canonical block and byte-compared before any join"),
    "join_rule": ("exact canonical declaration key equality only, plus exact "
                  "agreement of kind, name, package_path, receiver and "
                  "position (file, line, column) in every input recording the "
                  "key; name-only, package-only or fuzzy joins never happen"),
    "spine": ("every ZSB-H10 declarations key is a dossier (836 keys); no "
              "kind subset is selected and no product semantics are guessed"),
    "construction_placement": ("each ZSB-H02 site record is carried verbatim "
                               "exactly once: under its named-type dossier "
                               "when ZSB-H02 joined a named type, else under "
                               "its enclosing-callable dossier when ZSB-H02 "
                               "joined a callable, else in "
                               "unmatched.constructions_without_declaration_join; "
                               "the other axis appears as a site-key reference "
                               "only, never as a record copy"),
    "interface_placement": ("each ZSB-H05 interface record is carried verbatim "
                            "exactly once under the dossier keyed by its "
                            "record_keys.zsb_g01_declaration; satisfaction "
                            "pairs stay verbatim inside it (never re-derived, "
                            "never re-interpreted)"),
    "method_placement": ("each ZSB-H05 method record is carried verbatim "
                         "exactly once under the dossier keyed by its own "
                         "method canonical key; receiver-type dossiers and "
                         "joined satisfaction-pair type sides receive "
                         "method/pair key references only"),
    "guessed_joins": "none",
    "duplicate_key": ("hard stop: a duplicate key inside any input object "
                      "namespace (JSON parse rejects it); exit 1, no output"),
    "identity_disagreement": ("hard stop: the same canonical key with a "
                              "differing kind, name, package_path, receiver "
                              "or position across inputs "
                              "(canonical-position conflict); exit 1, no "
                              "output"),
    "explicit_non_joins": ("anonymous and named-external constructions "
                           "(no declaration identity in the frozen inputs), "
                           "package_init and func_lit enclosures (not Go "
                           "declarations), satisfaction-pair type sides "
                           "without a ZSB-G01 declaration join and methods "
                           "without interface links are preserved explicitly "
                           "with verbatim evidence; never guessed"),
}


class GateError(Exception):
    """Any frozen-input gate failure: exit 1, write no output."""


# ---------------------------------------------------------------- gates ----

def strict_json_loads(raw, label):
    """Parse JSON rejecting duplicate object keys (duplicate-key gate)."""
    def hook(pairs):
        seen = set()
        for k, _ in pairs:
            if k in seen:
                raise GateError(
                    "GATE FAIL: duplicate key %r in %s" % (k, label))
            seen.add(k)
        return dict(pairs)
    try:
        return json.loads(raw.decode("utf-8"), object_pairs_hook=hook)
    except GateError:
        raise
    except Exception as exc:  # malformed JSON is input drift too
        raise GateError("GATE FAIL: %s does not parse as JSON: %s"
                        % (label, exc))


def canonical_key(pkg, recv, name, kind, pos):
    return "%s|%s|%s|%s|%s:%s:%s" % (pkg, recv, name, kind, pos["file"],
                                     pos["line"], pos["column"])


def _pos_fields_ok(pos):
    return (isinstance(pos, dict)
            and set(pos) == {"file", "line", "column"}
            and isinstance(pos["file"], str)
            and isinstance(pos["line"], int) and not isinstance(pos["line"], bool)
            and isinstance(pos["column"], int) and not isinstance(pos["column"], bool))


def check_key_rebuild(key, canonical, label, receiver=None):
    """Key must rebuild byte-exactly from its own canonical block.

    `receiver=None` means the canonical block must carry the field itself.
    ZSB-H05 interface canonical blocks record no receiver field; for those
    the empty receiver segment is read from the recorded key convention and
    proven by byte-equality of the rebuilt key (pass receiver="").
    """
    if receiver is None:
        if "receiver" not in canonical:
            raise GateError("GATE FAIL: %s canonical for %r lacks field %r"
                            % (label, key, "receiver"))
        receiver = canonical["receiver"]
    for field in ("kind", "name", "package_path", "position"):
        if field not in canonical:
            raise GateError("GATE FAIL: %s canonical for %r lacks field %r"
                            % (label, key, field))
    pos = canonical["position"]
    if not _pos_fields_ok(pos):
        raise GateError("GATE FAIL: %s canonical position for %r is malformed: %r"
                        % (label, key, pos))
    rebuilt = canonical_key(canonical["package_path"], receiver,
                            canonical["name"], canonical["kind"], pos)
    if rebuilt != key:
        raise GateError("GATE FAIL: key reconstruction mismatch for %s: "
                        "recorded %r, rebuilt from canonical %r" % (label, key, rebuilt))


def agree(canonical_a, canonical_b, label, key, fields):
    """Both canonical blocks must agree exactly on the given fields."""
    for field in fields:
        if canonical_a.get(field) != canonical_b.get(field):
            raise GateError(
                "GATE FAIL: canonical-position conflict for %s key %r: field "
                "%r is %r in one input and %r in another"
                % (label, key, field, canonical_a.get(field),
                   canonical_b.get(field)))
    pa, pb = canonical_a.get("position"), canonical_b.get("position")
    if (pa is None) != (pb is None):
        raise GateError("GATE FAIL: canonical-position conflict for %s key %r: "
                        "position present in only one input" % (label, key))
    if pa is not None and pa != pb:
        raise GateError("GATE FAIL: canonical-position conflict for %s key %r: "
                        "position %r vs %r" % (label, key, pa, pb))


# --------------------------------------------------------------- loading ----

def read_blob(repo, mailbox, path):
    try:
        return subprocess.check_output(["git", "-C", repo, "cat-file", "blob",
                                        "%s:%s" % (mailbox, path)],
                                       stderr=subprocess.STDOUT)
    except subprocess.CalledProcessError as exc:
        raise GateError("GATE FAIL: cannot read %s at commit %s in %s: %s"
                        % (path, mailbox, repo, exc.output.decode(errors="replace").strip()))


def load_pinned_inputs(repo, mailbox):
    """Read the four frozen inputs as mailbox-commit blobs and pin their sha256."""
    raw = {}
    for task_id, path, pin in INPUT_PINS:
        blob = read_blob(repo, mailbox, path)
        digest = hashlib.sha256(blob).hexdigest()
        if digest != pin:
            raise GateError("GATE FAIL: input drift for %s (%s): blob at %s "
                            "hashes to %s, pinned %s"
                            % (task_id, path, mailbox, digest, pin))
        raw[path] = blob
    return raw


def parse_inputs(raw):
    """Duplicate-key-safe parse of the raw input bytes (post hash-pin stage)."""
    return {path: strict_json_loads(blob, path) for path, blob in raw.items()}


# ----------------------------------------------------------------- build ----

def _input_meta_entries(parsed):
    """Producer-declared meta for each consumed input, copied verbatim."""
    docs = {
        "zcode_docs/artifacts/ZSB-H02/construction_sites.json":
            parsed["zcode_docs/artifacts/ZSB-H02/construction_sites.json"],
        "zcode_docs/artifacts/ZSB-H05/interfaces.json":
            parsed["zcode_docs/artifacts/ZSB-H05/interfaces.json"],
        "zcode_docs/artifacts/ZSB-H05/methods.json":
            parsed["zcode_docs/artifacts/ZSB-H05/methods.json"],
        "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json":
            parsed["zcode_docs/artifacts/ZSB-H10/declarations_provenance.json"],
    }
    entries = []
    for task_id, path, pin in INPUT_PINS:
        # ZSB-H02 keeps its meta at the top level; the H05/H10 files nest it
        # under "meta". Both shapes are read verbatim, never re-derived.
        meta = docs[path].get("meta", docs[path])
        entries.append({
            "task_id": task_id,
            "artifact_path": path,
            "artifact_sha256": pin,
            "producer_generator": meta.get("generator"),
            "producer_source_base_commit": meta.get("source_base_commit"),
            "producer_mailbox_base_commit": meta.get("mailbox_base_commit"),
        })
    return entries


def validate_and_build(parsed):
    """Validate every gate and build the three output documents."""
    h02 = parsed["zcode_docs/artifacts/ZSB-H02/construction_sites.json"]
    h05i = parsed["zcode_docs/artifacts/ZSB-H05/interfaces.json"]
    h05m = parsed["zcode_docs/artifacts/ZSB-H05/methods.json"]
    h10 = parsed["zcode_docs/artifacts/ZSB-H10/declarations_provenance.json"]

    declarations = h10["declarations"]
    sites = h02["construction_sites"]
    interfaces = h05i["interfaces"]
    methods = h05m["methods"]

    # ---- gate: spine keys rebuild exactly from their canonical blocks ----
    for key, rec in declarations.items():
        check_key_rebuild(key, rec["canonical"], "ZSB-H10 declaration")

    # ---- gate: H02 joined references hit spine keys with exact agreement --
    for sk, site in sites.items():
        for axis, block in (("named_type", site.get("named_type_declaration")),
                            ("enclosing_callable", site.get("enclosing_callable_declaration"))):
            if block is None:
                continue
            key = block.get("canonical_key")
            check_key_rebuild(key, block, "ZSB-H02 %s reference" % axis)
            if key not in declarations:
                raise GateError("GATE FAIL: ZSB-H02 %s reference %r (site %s) "
                                "has no ZSB-H10 declaration" % (axis, key, sk))
            agree(block, declarations[key]["canonical"],
                  "ZSB-H02 %s vs ZSB-H10" % axis, key,
                  ("kind", "name", "package_path", "receiver"))
        # H02 internal consistency: reference presence must match its own
        # recorded join_status (producer self-agreement, no re-derivation).
        if (site["named_type_declaration"] is not None) != \
                (site["join_status"]["named_type"] == "joined_exact_identity"):
            raise GateError("GATE FAIL: ZSB-H02 site %s named_type reference/"
                            "join_status disagree" % sk)
        if (site["enclosing_callable_declaration"] is not None) != \
                (site["join_status"]["enclosing_callable"] == "joined_exact_identity"):
            raise GateError("GATE FAIL: ZSB-H02 site %s enclosing_callable "
                            "reference/join_status disagree" % sk)
        if site.get("record_keys", {}).get("zsb_f07_site") != sk:
            raise GateError("GATE FAIL: ZSB-H02 site %s record_keys.zsb_f07_site "
                            "disagrees with its own key" % sk)

    # ---- gate: H05 interface records join the spine exactly ----
    interface_by_decl_key = {}
    for g03_name, rec in interfaces.items():
        key = rec["record_keys"]["zsb_g01_declaration"]
        if key is None:
            raise GateError("GATE FAIL: ZSB-H05 interface %r carries no "
                            "zsb_g01_declaration key (not expected in the "
                            "frozen bytes)" % g03_name)
        check_key_rebuild(key, rec["canonical"], "ZSB-H05 interface", receiver="")
        if key in interface_by_decl_key:
            raise GateError("GATE FAIL: two ZSB-H05 interface records (%r, %r) "
                            "claim declaration %r" % (interface_by_decl_key[key],
                                                      g03_name, key))
        interface_by_decl_key[key] = (g03_name, rec)
        if key not in declarations:
            raise GateError("GATE FAIL: ZSB-H05 interface %r key %r has no "
                            "ZSB-H10 declaration" % (g03_name, key))
        # ZSB-H05 interface canonical blocks carry no receiver field (interfaces
        # are keyed without one there); compare the fields they do record.
        agree(rec["canonical"], declarations[key]["canonical"],
              "ZSB-H05 interface vs ZSB-H10", key,
              ("kind", "name", "package_path"))

    # ---- gate: H05 method records join the spine exactly ----
    for key, rec in methods.items():
        check_key_rebuild(key, rec["canonical"], "ZSB-H05 method")
        if rec.get("record_keys", {}).get("zsb_g01_declaration") != key:
            raise GateError("GATE FAIL: ZSB-H05 method %r record_keys."
                            "zsb_g01_declaration disagrees with its own key" % key)
        if key not in declarations:
            raise GateError("GATE FAIL: ZSB-H05 method key %r has no ZSB-H10 "
                            "declaration" % key)
        agree(rec["canonical"], declarations[key]["canonical"],
              "ZSB-H05 method vs ZSB-H10", key,
              ("kind", "name", "package_path", "receiver"))
        rtd = rec.get("receiver_type_declaration", {})
        rkey = rtd.get("zsb_g01_canonical_key")
        if rkey is None:
            raise GateError("GATE FAIL: ZSB-H05 method %r carries no receiver "
                            "type declaration key" % key)
        if rkey not in declarations:
            raise GateError("GATE FAIL: ZSB-H05 method %r receiver type %r "
                            "has no ZSB-H10 declaration" % (key, rkey))
        spine_canonical = declarations[rkey]["canonical"]
        if rtd.get("kind") != spine_canonical["kind"] or \
                rtd.get("position") != spine_canonical["position"]:
            raise GateError("GATE FAIL: canonical-position conflict for "
                            "ZSB-H05 method %r receiver type %r: %r vs %r"
                            % (key, rkey, rtd, spine_canonical["position"]))

    # ---- gate: H05 satisfaction-pair joined type sides hit the spine ----
    for g03_name, rec in interfaces.items():
        for pair in rec["satisfaction_pairs"]:
            side = pair["type_side"]["zsb_g01_declaration"]
            if not side.get("joined"):
                continue
            key = side.get("zsb_g01_canonical_key")
            if not key or key not in declarations:
                raise GateError("GATE FAIL: ZSB-H05 pair %r claims a joined "
                                "type side with no ZSB-H10 declaration"
                                % pair.get("pair_key"))
            spine_canonical = declarations[key]["canonical"]
            if side.get("kind") != spine_canonical["kind"] or \
                    side.get("position") != spine_canonical["position"]:
                raise GateError("GATE FAIL: canonical-position conflict for "
                                "ZSB-H05 pair %r type side %r: %r vs %r"
                                % (pair.get("pair_key"), key, side.get("position"),
                                   spine_canonical["position"]))
            if pair["type_side"].get("name") != spine_canonical["name"] or \
                    pair["type_side"].get("package_path") != spine_canonical["package_path"]:
                raise GateError("GATE FAIL: canonical-position conflict for "
                                "ZSB-H05 pair %r type side %r: identity fields "
                                "disagree with ZSB-H10" % (pair.get("pair_key"), key))

    # ------------------------------------------------ build the dossiers ----
    dossiers = {}
    for key, rec in declarations.items():
        dossiers[key] = {
            "canonical": copy.deepcopy(rec["canonical"]),
            "classifications": copy.deepcopy(rec["classifications"]),
            "navigation": copy.deepcopy(rec["navigation"]),
            "provenance": copy.deepcopy(rec["provenance"]),
            "record_keys": copy.deepcopy(rec["record_keys"]),
            "sources": list(rec["sources"]),
            "constructions": {"as_named_type": [], "as_enclosing_callable": []},
            "carried_construction_site_records": {},
            "methods_with_receiver_this_type": [],
            "satisfaction_pairs_with_type_side_this_declaration": [],
        }

    carried_by = {}       # site key -> dossier key carrying the verbatim record
    unmatched_no_join = []
    unmatched_no_type = []
    for sk in sorted(sites):
        site = sites[sk]
        nt = site["named_type_declaration"]
        ec = site["enclosing_callable_declaration"]
        if nt is not None:
            carrier = nt["canonical_key"]
        elif ec is not None:
            carrier = ec["canonical_key"]
        else:
            carrier = None
        if carrier is not None:
            dossiers[carrier]["carried_construction_site_records"][sk] = \
                copy.deepcopy(site)
            carried_by[sk] = carrier
        else:
            unmatched_no_join.append({
                "site_key": sk,
                "site_record": copy.deepcopy(site),
                "evidence": {
                    "named_type_join": site["join_status"]["named_type"],
                    "enclosing_callable_join": site["join_status"]["enclosing_callable"],
                    "note": ("ZSB-H02 records no declaration identity on either "
                             "axis for this composite literal; preserved "
                             "verbatim, never guessed"),
                },
            })
        if nt is not None:
            dossiers[nt["canonical_key"]]["constructions"]["as_named_type"].append(sk)
        if ec is not None:
            dossiers[ec["canonical_key"]]["constructions"]["as_enclosing_callable"].append(sk)
        if nt is None:
            unmatched_no_type.append({
                "site_key": sk,
                "literal_class": site["literal"]["class"],
                "type_class": site["literal"]["type_class"],
                "static_type": site["literal"].get("static_type"),
                "named_type_join": site["join_status"]["named_type"],
                "enclosing_callable_join": site["join_status"]["enclosing_callable"],
                "enclosing_callable_canonical_key":
                    (ec or {}).get("canonical_key") if ec else None,
                "carried_under": carried_by.get(sk) if carrier is not None
                    else "unmatched.constructions_without_declaration_join",
                "note": ("no declaration identity for the constructed type in "
                         "the frozen inputs (anonymous or external); the "
                         "verbatim site record is carried exactly once at "
                         "carried_under and never joined by name"),
            })

    # interface facts: exactly one verbatim attachment per interface record
    for key in sorted(interface_by_decl_key):
        g03_name, rec = interface_by_decl_key[key]
        dossiers[key]["interface_facts"] = copy.deepcopy(rec)

    # method facts: exactly one verbatim attachment per method record
    for key in sorted(methods):
        dossiers[key]["method_facts"] = copy.deepcopy(methods[key])

    # reference-only axes: receiver types and joined pair type sides
    for key in sorted(methods):
        rkey = methods[key]["receiver_type_declaration"]["zsb_g01_canonical_key"]
        dossiers[rkey]["methods_with_receiver_this_type"].append(key)
    for g03_name in sorted(interfaces):
        for pair in interfaces[g03_name]["satisfaction_pairs"]:
            side = pair["type_side"]["zsb_g01_declaration"]
            if side.get("joined"):
                dossiers[side["zsb_g01_canonical_key"]][
                    "satisfaction_pairs_with_type_side_this_declaration"].append(
                        pair["pair_key"])

    # unmatched interface/method facts (explicit non-joins)
    pair_sides_unmatched = []
    for g03_name in sorted(interfaces):
        for pair in interfaces[g03_name]["satisfaction_pairs"]:
            side = pair["type_side"]["zsb_g01_declaration"]
            if not side.get("joined"):
                pair_sides_unmatched.append({
                    "pair_key": pair["pair_key"],
                    "interface": pair["interface"],
                    "context": pair["context"],
                    "form": pair["form"],
                    "type_side": copy.deepcopy(pair["type_side"]),
                    "zsb_g03_test_only": copy.deepcopy(pair.get("zsb_g03_test_only")),
                    "note": ("ZSB-H05 records no ZSB-G01 declaration for this "
                             "type side; preserved verbatim, never joined by "
                             "name"),
                })
    methods_no_link = []
    for key in sorted(methods):
        rec = methods[key]
        if not rec["interface_links"]:
            methods_no_link.append({
                "method_key": key,
                "package_path": rec["canonical"]["package_path"],
                "receiver": rec["canonical"]["receiver"],
                "name": rec["canonical"]["name"],
                "carried_under": key,
                "note": ("ZSB-H05 links this method to no satisfaction pair; "
                         "the verbatim method record (interface_links: []) is "
                         "carried exactly once under its own declaration "
                         "dossier"),
            })

    # ------------------------------------------------- accounting gates ----
    n_sites = len(sites)
    n_type_carried = sum(1 for sk in sites if sites[sk]["named_type_declaration"] is not None)
    n_call_carried = sum(1 for sk in sites
                         if sites[sk]["named_type_declaration"] is None
                         and sites[sk]["enclosing_callable_declaration"] is not None)
    n_unmatched_sites = len(unmatched_no_join)
    if n_type_carried + n_call_carried + n_unmatched_sites != n_sites:
        raise GateError("GATE FAIL: construction accounting does not close: "
                        "%d + %d + %d != %d" % (n_type_carried, n_call_carried,
                                                n_unmatched_sites, n_sites))
    n_carried = sum(len(d["carried_construction_site_records"]) for d in dossiers.values())
    if n_carried + n_unmatched_sites != n_sites:
        raise GateError("GATE FAIL: carried site records %d + unmatched %d != "
                        "%d total sites" % (n_carried, n_unmatched_sites, n_sites))
    n_named_refs = sum(len(d["constructions"]["as_named_type"]) for d in dossiers.values())
    n_call_refs = sum(len(d["constructions"]["as_enclosing_callable"]) for d in dossiers.values())
    if n_named_refs != sum(1 for s in sites.values() if s["named_type_declaration"] is not None):
        raise GateError("GATE FAIL: as_named_type reference accounting mismatch")
    if n_call_refs != sum(1 for s in sites.values() if s["enclosing_callable_declaration"] is not None):
        raise GateError("GATE FAIL: as_enclosing_callable reference accounting mismatch")
    n_if_attached = sum(1 for d in dossiers.values() if "interface_facts" in d)
    n_m_attached = sum(1 for d in dossiers.values() if "method_facts" in d)
    if n_if_attached != len(interfaces):
        raise GateError("GATE FAIL: interface attachment accounting mismatch")
    if n_m_attached != len(methods):
        raise GateError("GATE FAIL: method attachment accounting mismatch")
    n_pairs = sum(len(d["interface_facts"]["satisfaction_pairs"])
                  for d in dossiers.values() if "interface_facts" in d)
    n_pair_refs = sum(len(d["satisfaction_pairs_with_type_side_this_declaration"])
                      for d in dossiers.values())
    n_pair_unmatched = len(pair_sides_unmatched)
    if n_pair_refs + n_pair_unmatched != n_pairs:
        raise GateError("GATE FAIL: satisfaction-pair type-side accounting "
                        "mismatch: %d + %d != %d" % (n_pair_refs, n_pair_unmatched, n_pairs))
    n_recv_refs = sum(len(d["methods_with_receiver_this_type"]) for d in dossiers.values())
    if n_recv_refs != len(methods):
        raise GateError("GATE FAIL: receiver-type reference accounting mismatch")
    if n_m_attached != n_recv_refs:
        raise GateError("GATE FAIL: method records attached (%d) differ from "
                        "receiver references (%d)" % (n_m_attached, n_recv_refs))
    # every reference points at an existing key (self-check before writing)
    for dkey, d in dossiers.items():
        for axis in ("as_named_type", "as_enclosing_callable"):
            for sk in d["constructions"][axis]:
                if sk not in sites:
                    raise GateError("GATE FAIL: dossier %r references unknown "
                                    "site %r" % (dkey, sk))
        for mk in d["methods_with_receiver_this_type"]:
            if mk not in methods:
                raise GateError("GATE FAIL: dossier %r references unknown "
                                "method %r" % (dkey, mk))
        for pk in d["satisfaction_pairs_with_type_side_this_declaration"]:
            if not any(pk == p["pair_key"]
                       for rec in interfaces.values() for p in rec["satisfaction_pairs"]):
                raise GateError("GATE FAIL: dossier %r references unknown "
                                "pair %r" % (dkey, pk))
    for item in unmatched_no_type:
        cu = item["carried_under"]
        if cu != "unmatched.constructions_without_declaration_join" and cu not in dossiers:
            raise GateError("GATE FAIL: unmatched index references unknown "
                            "carrier %r" % cu)

    # ------------------------------------------------------ summary data ----
    from collections import Counter
    by_kind = Counter(d["canonical"]["kind"] for d in dossiers.values())
    distinct_named = sum(1 for d in dossiers.values() if d["constructions"]["as_named_type"])
    distinct_callable = sum(1 for d in dossiers.values() if d["constructions"]["as_enclosing_callable"])
    distinct_pair_side = sum(1 for d in dossiers.values()
                             if d["satisfaction_pairs_with_type_side_this_declaration"])
    distinct_recv = sum(1 for d in dossiers.values() if d["methods_with_receiver_this_type"])
    interface_links_total = sum(len(m["interface_links"]) for m in methods.values())
    methods_with_links = sum(1 for m in methods.values() if m["interface_links"])

    return {
        "dossiers": dossiers,
        "unmatched": {
            "constructions_without_declaration_join": unmatched_no_join,
            "constructions_without_named_type_join": unmatched_no_type,
            "satisfaction_pair_type_sides_without_declaration_join": pair_sides_unmatched,
            "methods_without_interface_link": methods_no_link,
        },
        "summary_join": {
            "spine": {
                "dossiers": len(dossiers),
                "by_kind": dict(sorted(by_kind.items())),
            },
            "constructions": {
                "zsb_h02_site_records": n_sites,
                "carried_under_named_type_dossier": n_type_carried,
                "carried_under_enclosing_callable_dossier": n_call_carried,
                "carried_total": n_carried,
                "unmatched_no_declaration_join": n_unmatched_sites,
                "as_named_type_references": n_named_refs,
                "as_enclosing_callable_references": n_call_refs,
                "distinct_named_type_dossiers": distinct_named,
                "distinct_enclosing_callable_dossiers": distinct_callable,
            },
            "interfaces": {
                "zsb_h05_interface_records": len(interfaces),
                "attached_to_interface_dossiers": n_if_attached,
                "satisfaction_pairs_verbatim": n_pairs,
                "pair_type_side_joined_references": n_pair_refs,
                "distinct_joined_type_side_dossiers": distinct_pair_side,
                "pair_type_side_without_declaration_join": n_pair_unmatched,
            },
            "methods": {
                "zsb_h05_method_records": len(methods),
                "attached_to_method_dossiers": n_m_attached,
                "receiver_type_references": n_recv_refs,
                "distinct_receiver_type_dossiers": distinct_recv,
                "interface_links_total": interface_links_total,
                "methods_with_interface_links": methods_with_links,
                "methods_without_interface_link": len(methods_no_link),
            },
            "zsb_h10": {
                "declaration_records": len(declarations),
                "declaration_records_keyed_as_dossiers": len(dossiers),
                "producer_unmatched_g01_cross_references":
                    h10.get("unmatched_g01_cross_references", {}).get("count", 0),
                "note": ("the ZSB-H10 producer's unmatched cross-reference "
                         "items point at declarations already keyed here "
                         "(producer-verified); they stay verbatim in the "
                         "ZSB-H10 input and are neither re-keyed nor "
                         "double-counted"),
            },
            "gates": {
                "input_sha256_pins": "verified (load-time)",
                "duplicate_keys": 0,
                "key_reconstruction_failures": 0,
                "canonical_position_conflicts": 0,
                "guessed_joins": 0,
                "identity_disagreements": 0,
            },
        },
    }


# -------------------------------------------------------------- emitting ----

def base_meta():
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "mailbox_base_commit": MAILBOX_BASE,
        "source_base_commit": SOURCE_BASE,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "runtime": RUNTIME,
        "determinism": DETERMINISM,
        "scope_note": SCOPE_NOTE,
    }


def dump(obj):
    return json.dumps(obj, indent=2, sort_keys=True,
                      ensure_ascii=True, separators=(",", ": ")) + "\n"


def write_outputs(out_dir, parsed, built):
    import os
    os.makedirs(out_dir, exist_ok=True)
    inputs = _input_meta_entries(parsed)
    sj = built["summary_join"]

    type_dossiers = dict(base_meta())
    type_dossiers["identity_model"] = IDENTITY_MODEL
    type_dossiers["inputs"] = inputs
    type_dossiers["dossiers"] = built["dossiers"]
    type_dossiers["counts"] = {
        "dossiers": sj["spine"]["dossiers"],
        "dossiers_by_kind": sj["spine"]["by_kind"],
        "carried_construction_site_records": sj["constructions"]["carried_total"],
        "interface_facts_attached": sj["interfaces"]["attached_to_interface_dossiers"],
        "method_facts_attached": sj["methods"]["attached_to_method_dossiers"],
    }

    unmatched = dict(base_meta())
    unmatched["identity_model"] = IDENTITY_MODEL
    unmatched["inputs"] = inputs
    unmatched["unmatched"] = built["unmatched"]
    unmatched["counts"] = {
        "constructions_without_declaration_join":
            len(built["unmatched"]["constructions_without_declaration_join"]),
        "constructions_without_named_type_join":
            len(built["unmatched"]["constructions_without_named_type_join"]),
        "satisfaction_pair_type_sides_without_declaration_join":
            len(built["unmatched"]["satisfaction_pair_type_sides_without_declaration_join"]),
        "methods_without_interface_link":
            len(built["unmatched"]["methods_without_interface_link"]),
        "unmatched_items_total":
            len(built["unmatched"]["constructions_without_declaration_join"])
            + len(built["unmatched"]["constructions_without_named_type_join"])
            + len(built["unmatched"]["satisfaction_pair_type_sides_without_declaration_join"])
            + len(built["unmatched"]["methods_without_interface_link"]),
    }

    summary = dict(base_meta())
    summary["identity_model"] = IDENTITY_MODEL
    summary["inputs"] = inputs
    summary["join_reconciliation"] = sj
    summary["output_counts"] = unmatched["counts"]

    paths = {}
    for name, doc in (("type_dossiers.json", type_dossiers),
                      ("unmatched.json", unmatched),
                      ("summary.json", summary)):
        path = os.path.join(out_dir, name)
        paths[name] = path
        with open(path, "wb") as fh:
            fh.write(dump(doc).encode("utf-8"))
    return paths


def main(argv=None):
    ap = argparse.ArgumentParser(description="ZSB-I02 declaration-keyed "
                                             "type/construction dossier join")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE)
    ap.add_argument("--out-dir", required=True)
    args = ap.parse_args(argv)
    try:
        raw = load_pinned_inputs(args.repo, args.mailbox)
        parsed = parse_inputs(raw)
        built = validate_and_build(parsed)
    except GateError as exc:
        sys.stderr.write(str(exc) + "\n")
        return 1
    write_outputs(args.out_dir, parsed, built)
    return 0


if __name__ == "__main__":
    sys.exit(main())
