#!/usr/bin/env python3
"""ZSB-K05 build: Go type -> repository-path history navigation (issue #582).

Joins exactly two frozen accepted artifacts:

  ZSB-J02  zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json
           (the 836-key declaration spine: 414 named-type records carrying
            verbatim dependency roles/sites + non-XUI counts, 422
            function-signature records)
  ZSB-J05  zcode_docs/artifacts/ZSB-J05/path_history_lineage.json
           (585 repository-relative path keys, each with its verbatim
            producer path-history record)

The join is byte-equality ONLY between a J02 named-type record's declaration
path (canonical.position.file, repository-relative) and a J05 repository-
relative path key. No basename, case, prefix, similarity or normalized join
exists; a near-miss (paths that differ only after normalization) is a hard
stop, never a silent join and never a silent non-join.

Function-signature records (kind func/method) and the non-XUI reference
count facts stay SEPARATELY accounted: every function-signature record is
listed exactly once in unmatched.json with its declaration path and the
non-XUI count facts are carried verbatim per record plus reconciled by
total. Nothing is silently dropped.

Navigation only: NO layering, ownership, risk or change-impact inference is
drawn. Any gate failure -> exit 1, no output.

Determinism: outputs depend only on the frozen input bytes; all object keys
sorted, arrays sorted by exact identity keys, indent 2, trailing newline;
no timestamps, host paths, environment data or runtime versions; two fresh
runs are byte-identical.

Usage:
  build.py --repo <repo-root> --out-dir <dir> [--unsafe-skip-hash-pins]
Inputs are read from <repo-root> files pinned by sha256 (the committed
mailbox base eb03d87a bytes); tampered copies are rejected by the pins.
--unsafe-skip-hash-pins exists ONLY so gate-test.sh can drive tampered
copies past the hash gate to exercise the deeper gates; every real run pins.
"""

import argparse
import hashlib
import json
import os
import sys
from collections import Counter

TASK_ID = "ZSB-K05"
GENERATOR = "zcode_docs/tools/ZSB-K05"
MAILBOX_BASE = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

J02_PATH = "zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"
J05_PATH = "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"

INPUT_PINS = [
    # (task_id, artifact_path, sha256, role) -- issue #582 frozen pins
    ("ZSB-J02", J02_PATH,
     "7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847",
     "accepted declaration-spine type neighborhoods (836 keys: named-type "
     "records with verbatim outgoing/incoming dependency roles/sites and "
     "non-XUI counts; function-signature records)"),
    ("ZSB-J05", J05_PATH,
     "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a",
     "accepted repository path-history lineage (585 repository-relative "
     "path keys with verbatim producer records)"),
]

# J02 producer-recorded kind dichotomy (ZSB-J02 identity_model: E02
# function-signature nodes are kind func/method; every other spine kind is a
# named-type record). The constants are pinned here; the builder never reads
# the J02 summary file.
FUNCTION_SIGNATURE_KINDS = ("func", "method")
NAMED_TYPE_STATUS_OK = ("named_type_attached", "no_e02_node")
FUNCSIG_STATUS = "function_signature_node_joined_not_attached"

DETERMINISM = ("output depends only on the frozen input bytes: JSON with all "
               "object keys sorted, arrays sorted by exact identity keys "
               "(canonical declaration key, repository-relative path key), "
               "indent 2, trailing newline; no timestamps, host paths, "
               "environment data or runtime versions; two fresh runs are "
               "byte-identical")
RUNTIME = "python3 stdlib only (pure join; no Go compilation)"
SCOPE_NOTE = ("navigation lookup only: which frozen repository path-history "
              "record each Go named-type declaration joins by exact "
              "declaration path, retaining the J02 dependency roles/sites "
              "verbatim and the J05 path history verbatim; no layering, "
              "ownership, risk or change-impact inference is drawn")
JOIN_MODEL = {
    "join_rule": ("byte-for-byte repository-relative path equality only "
                  "between the J02 record's canonical.position.file and a "
                  "J05 paths key; no basename, case-folding, prefix, "
                  "similarity, normalization or nearest-path join exists"),
    "j02_side_universe": ("every ZSB-J02 spine record whose kind is not "
                          "func/method is a named-type join candidate keyed "
                          "by its canonical declaration key; its dependency "
                          "roles/sites, e02_join status, dossier pointer and "
                          "non-XUI count are carried verbatim"),
    "j05_side_universe": ("every repository-relative key of the J05 paths "
                          "object with its verbatim producer record; the "
                          "union counts and producer-view combinations are "
                          "independently rebuilt from the records before "
                          "any join"),
    "near_miss_rule": ("a join candidate whose declaration path is absent "
                       "from J05 but equals a J05 key after any path "
                       "normalization (case folding, './' stripping, '//' "
                       "collapsing, trailing-slash stripping) is a hard "
                       "stop, never a silent near-miss join; two J05 keys "
                       "that normalize together are equally a hard stop"),
    "excluded_records": ("ZSB-J02 function-signature records (kind "
                         "func/method) never join and are listed exactly "
                         "once each in unmatched.json with declaration path "
                         "and non-XUI count; their declaration files are "
                         "counted per path in path_types.json"),
    "non_xui_accounting": ("the non-XUI reference facts present in the "
                           "frozen input are the per-record "
                           "non_xui_reference_count values; they are "
                           "carried verbatim on every output record that "
                           "has one and reconciled by total against the "
                           "input's own counts block; the itemized facts "
                           "live in the frozen ZSB-J02 "
                           "non_xui_references.json, which is not a K05 "
                           "input and is never guessed here"),
    "guessed_joins": "none",
    "duplicate_attach": ("each declaration key joins at most one path and "
                         "appears exactly once in type_path_history.json "
                         "and, when joined, exactly once in its path's "
                         "path_types list; J05 path keys are unique by "
                         "strict parse"),
}
IDENTITY_NOTE = ("the ZSB-J02 canonical declaration key "
                 "package_path|receiver|name|kind|file:line:column is "
                 "rebuilt from each record's own canonical block and must "
                 "equal the dict key; the J02 status vocabulary and the "
                 "func/method named-type dichotomy are recomputed from the "
                 "records and must agree with the input's own counts block")


class GateError(Exception):
    pass


def fail(msg):
    raise GateError("GATE FAIL: " + msg)


def check(cond, msg):
    if not cond:
        fail(msg)


# ---------------------------------------------------------------- load gates

def strict_json_loads(raw, label):
    dups = []

    def hook(pairs):
        seen = Counter(k for k, _ in pairs)
        for k, n in seen.items():
            if n > 1:
                dups.append(k)
        return dict(pairs)

    try:
        doc = json.loads(raw.decode("utf-8"), object_pairs_hook=hook)
    except ValueError as e:
        fail("%s does not parse as JSON: %s" % (label, e))
    if dups:
        fail("duplicate object key(s) in %s: %s"
             % (label, sorted(set(dups))[:3]))
    return doc


def load_pinned(repo, skip_pins=False):
    loaded = []
    for task, rel, pin, role in INPUT_PINS:
        path = os.path.join(repo, rel)
        try:
            with open(path, "rb") as fh:
                raw = fh.read()
        except OSError as e:
            fail("missing input %s (%s)" % (rel, e))
        got = hashlib.sha256(raw).hexdigest()
        if not skip_pins and got != pin:
            fail("hash mismatch for %s: got %s, pinned %s" % (rel, got, pin))
        loaded.append({"task_id": task, "artifact_path": rel,
                       "artifact_sha256": got, "role": role,
                       "doc": strict_json_loads(raw, rel)})
    return loaded


# ------------------------------------------------------- key/path helpers

def canon_key(canonical, label):
    check(isinstance(canonical, dict), "%s canonical block is not an object"
          % label)
    for field in ("package_path", "receiver", "name", "kind", "position"):
        check(field in canonical, "%s canonical block lacks field %r"
              % (label, field))
    pos = canonical["position"]
    check(isinstance(pos, dict), "%s canonical position is not an object"
          % label)
    for field in ("file", "line", "column"):
        check(field in pos, "%s canonical position lacks field %r"
              % (label, field))
    check(all(isinstance(pos[f], int) for f in ("line", "column")),
          "%s canonical position line/column are not integers" % label)
    return "%s|%s|%s|%s|%s:%d:%d" % (canonical["package_path"],
                                     canonical["receiver"],
                                     canonical["name"], canonical["kind"],
                                     pos["file"], pos["line"], pos["column"])


def repo_rel_ok(p, label):
    """A repository-relative path usable for byte-equality joins."""
    check(isinstance(p, str) and p != "",
          "%s is not a non-empty string: %r" % (label, p))
    check(not p.startswith("/") and not p.startswith("./"),
          "%s is not repository-relative (leading '/' or './'): %r"
          % (label, p))
    check("\\" not in p and "//" not in p and not p.endswith("/"),
          "%s is not a plain repository-relative path: %r" % (label, p))
    return p


def normalize_path(p):
    q = p.lower()
    while q.startswith("./"):
        q = q[2:]
    while "//" in q:
        q = q.replace("//", "/")
    return q.rstrip("/") if q != "/" else "/"


# ---------------------------------------------------------- J02 validation

def validate_j02(doc):
    """Rebuild the J02 record universe from its own fields; return the
    classified records. Drift = hard stop."""
    check(isinstance(doc, dict) and isinstance(doc.get("neighborhoods"), dict)
          and isinstance(doc.get("counts"), dict),
          "ZSB-J02 input lacks the neighborhoods/counts objects")
    nb = doc["neighborhoods"]
    counts = doc["counts"]

    named, funcsig = {}, {}
    for key, rec in nb.items():
        check(isinstance(rec, dict), "ZSB-J02 record %r is not an object" % key)
        for field in ("canonical", "e02_join", "i02_dossier_facts"):
            check(field in rec, "ZSB-J02 record %r lacks field %r"
                  % (key, field))
        rebuilt = canon_key(rec["canonical"], "ZSB-J02 record %r" % key)
        check(rebuilt == key, "key rebuild mismatch for ZSB-J02 record: "
              "dict key %r, canonical fields rebuild %r" % (key, rebuilt))
        repo_rel_ok(rec["canonical"]["position"]["file"],
                    "ZSB-J02 record %r declaration path" % key)
        status = rec["e02_join"].get("status")
        kind = rec["canonical"]["kind"]
        if kind in FUNCTION_SIGNATURE_KINDS:
            check(status == FUNCSIG_STATUS,
                  "status/kind disagreement in ZSB-J02 record %r: kind %r "
                  "with status %r" % (key, kind, status))
            funcsig[key] = rec
        else:
            check(status in NAMED_TYPE_STATUS_OK,
                  "status/kind disagreement in ZSB-J02 record %r: kind %r "
                  "with status %r" % (key, kind, status))
            named[key] = rec

    # attached-record edge shape (verbatim roles/sites, self-consistent)
    for key, rec in nb.items():
        status = rec["e02_join"]["status"]
        if status == "named_type_attached":
            for side in ("outgoing_type_references", "incoming_type_references"):
                check(isinstance(rec.get(side), list),
                      "attached ZSB-J02 record %r lacks the %s list"
                      % (key, side))
                for ref in rec[side]:
                    check(isinstance(ref.get("sites"), list)
                          and ref.get("site_count") == len(ref["sites"]),
                          "site accounting drift in ZSB-J02 record %r (%s)"
                          % (key, side))
                    for site in ref["sites"]:
                        repo_rel_ok(site.get("file"),
                                    "ZSB-J02 record %r site path" % key)
            check(rec["e02_join"].get("outgoing_site_count")
                  == sum(r["site_count"] for r in rec["outgoing_type_references"]),
                  "outgoing_site_count disagrees with the site sum in "
                  "ZSB-J02 record %r" % key)
            check(rec["e02_join"].get("incoming_site_count")
                  == sum(r["site_count"] for r in rec["incoming_type_references"]),
                  "incoming_site_count disagrees with the site sum in "
                  "ZSB-J02 record %r" % key)
        else:
            check("outgoing_type_references" not in rec
                  and "incoming_type_references" not in rec,
                  "ZSB-J02 record %r with status %r unexpectedly carries "
                  "type-reference lists" % (key, status))

    # count agreement with the input's own counts block
    status_counts = Counter(r["e02_join"]["status"] for r in nb.values())
    for status, field in ((FUNCSIG_STATUS,
                           "function_signature_nodes_joined_not_attached"),
                          ("named_type_attached",
                           "named_type_neighborhoods_attached"),
                          ("no_e02_node",
                           "spine_declarations_without_e02_node")):
        check(counts.get(field) == status_counts.get(status, 0),
              "count disagreement: ZSB-J02 counts.%s=%r but the records "
              "carry %d status %r" % (field, counts.get(field),
                                      status_counts.get(status, 0), status))
    check(counts.get("spine_declarations") == len(nb),
          "count disagreement: ZSB-J02 counts.spine_declarations=%r but "
          "the neighborhoods object has %d keys"
          % (counts.get("spine_declarations"), len(nb)))
    check(len(named) + len(funcsig) == len(nb),
          "named/function-signature split does not close for ZSB-J02")
    nx_total = sum(r.get("non_xui_reference_count", 0) for r in nb.values())
    check(nx_total == counts.get("non_xui_reference_facts"),
          "count disagreement: ZSB-J02 non_xui_reference_count values sum "
          "to %d but counts.non_xui_reference_facts=%r"
          % (nx_total, counts.get("non_xui_reference_facts")))
    return named, funcsig, nx_total


# ---------------------------------------------------------- J05 validation

def validate_j05(doc):
    """Rebuild the J05 path universe from its own records and require
    agreement with its own counts block. Drift = hard stop."""
    check(isinstance(doc, dict) and isinstance(doc.get("paths"), dict)
          and isinstance(doc.get("counts"), dict)
          and isinstance(doc.get("meta"), dict),
          "ZSB-J05 input lacks the paths/counts/meta objects")
    paths = doc["paths"]
    counts = doc["counts"]
    meta = doc["meta"]

    for key, rec in paths.items():
        repo_rel_ok(key, "ZSB-J05 path key")
        check(isinstance(rec, dict) and set(rec) == {"producers"}
              and set(rec["producers"]) == {"ZSB-G09", "ZSB-I04", "ZSB-I05"},
              "ZSB-J05 path %r does not carry the three producer blocks" % key)
        for prod, block in rec["producers"].items():
            check(isinstance(block, dict) and "present" in block,
                  "ZSB-J05 path %r producer %r lacks a present flag"
                  % (key, prod))

    check(counts.get("union_paths") == len(paths),
          "count mismatch: ZSB-J05 counts.union_paths=%r but the paths "
          "object has %d keys" % (counts.get("union_paths"), len(paths)))

    by_view = Counter()
    combos = Counter()
    for key, rec in paths.items():
        present = frozenset(p for p, b in rec["producers"].items()
                            if b.get("present"))
        combos[present] += 1
        for p in present:
            by_view[p] += 1
    check(dict(by_view) == counts.get("union_by_producer_view"),
          "count mismatch: rebuilt union_by_producer_view %s != counts %r"
          % (dict(sorted(by_view.items())),
             counts.get("union_by_producer_view")))
    exp_combos = {}
    for label, n in (counts.get("union_by_producer_view_combination") or
                     {}).items():
        exp_combos[frozenset(label.split("|"))] = n
    check(dict(combos) == exp_combos,
          "count mismatch: rebuilt producer-view combinations disagree with "
          "counts.union_by_producer_view_combination")

    # G09 view
    g09 = [(k, r["producers"]["ZSB-G09"]) for k, r in paths.items()
           if r["producers"]["ZSB-G09"].get("present")]
    g09c = counts.get("g09") or {}
    check(g09c.get("file_records") == len(g09),
          "count mismatch: ZSB-G09 present records %d != counts.g09."
          "file_records %r" % (len(g09), g09c.get("file_records")))
    touch = {}
    in_b08 = set()
    for key, block in g09:
        rec = block.get("record") or {}
        lt = rec.get("b07_last_touch") or {}
        sha = lt.get("commit_sha")
        check(isinstance(sha, str) and sha != "",
              "ZSB-G09 record for path %r lacks b07_last_touch.commit_sha"
              % key)
        touch[sha] = key
        if (rec.get("b08_commit_join") or {}).get("resolution") \
                == "exact_sha_match":
            in_b08.add(sha)
    check(g09c.get("distinct_last_touch_commits") == len(touch),
          "count mismatch: rebuilt distinct last-touch commits %d != "
          "counts.g09.distinct_last_touch_commits %r"
          % (len(touch), g09c.get("distinct_last_touch_commits")))
    check(g09c.get("last_touch_commits_in_b08") == len(in_b08)
          and g09c.get("last_touch_commits_absent_from_b08")
          == len(touch) - len(in_b08),
          "count mismatch: rebuilt last-touch commits in/absent from B08 "
          "(%d/%d) disagree with counts.g09"
          % (len(in_b08), len(touch) - len(in_b08)))
    check((counts.get("commit_reverse_paths") or {}).get(
              "last_touch_only_entries") == len(touch) - len(in_b08),
          "count mismatch: counts.commit_reverse_paths.last_touch_only_entries"
          " disagrees with the rebuilt absent-from-B08 distinct commits")

    # I04 view
    i04 = [r["producers"]["ZSB-I04"] for r in paths.values()
           if r["producers"]["ZSB-I04"].get("present")]
    i04c = counts.get("i04") or {}
    check(i04c.get("path_dossiers") == len(i04),
          "count mismatch: ZSB-I04 present paths %d != counts.i04."
          "path_dossiers %r" % (len(i04), i04c.get("path_dossiers")))
    by_presence = Counter()
    for block in i04:
        pres = block.get("producers_present") or {}
        check(set(pres) == {"ZSB-G08", "ZSB-H10", "ZSB-H11"},
              "ZSB-I04 block lacks the producers_presence triple")
        for producer, on in pres.items():
            if on:
                by_presence[producer] += 1
    check(dict(by_presence) == i04c.get("by_producer_presence"),
          "count mismatch: rebuilt i04.by_producer_presence %s != counts %r"
          % (dict(sorted(by_presence.items())),
             i04c.get("by_producer_presence")))

    # I05 view: consumers rebuild the declared-input edges
    i05_paths = [k for k, r in paths.items()
                 if r["producers"]["ZSB-I05"].get("present")]
    i05c = counts.get("i05") or {}
    check(i05c.get("input_paths") == len(i05_paths),
          "count mismatch: ZSB-I05 present paths %d != counts.i05."
          "input_paths %r" % (len(i05_paths), i05c.get("input_paths")))
    seen_consumers = set()
    n_consumers = 0
    earlier = 0
    source_bases = Counter()
    for key in i05_paths:
        block = paths[key]["producers"]["ZSB-I05"]
        consumers = block.get("consumers")
        check(isinstance(consumers, list),
              "ZSB-I05 block for path %r lacks the consumers list" % key)
        check(block.get("consumer_count") == len(consumers),
              "count mismatch: ZSB-I05 consumer_count=%r but %d consumers "
              "at path %r" % (block.get("consumer_count"), len(consumers),
                              key))
        for c in consumers:
            check(isinstance(c, dict), "ZSB-I05 consumer at path %r is not "
                  "an object" % key)
            declared = c.get("declared_path")
            check(declared == key
                  or (isinstance(declared, str)
                      and key.endswith("/" + declared)),
                  "ZSB-I05 consumer at path %r declares unrelated path %r"
                  % (key, declared))
            fp = json.dumps(c, sort_keys=True)
            check(fp not in seen_consumers,
                  "duplicate consumer record at ZSB-J05 path %r: %s"
                  % (key, json.dumps(c, sort_keys=True)[:120]))
            seen_consumers.add(fp)
            n_consumers += 1
            sb = c.get("source_base")
            check(isinstance(sb, str) and sb != "",
                  "ZSB-I05 consumer at path %r lacks source_base" % key)
            source_bases[sb] += 1
            if sb == (meta.get("earlier_producer_base") or {}).get(
                    "earlier_producer_base"):
                earlier += 1
    check(i05c.get("resolved_consumer_edges") == n_consumers,
          "count mismatch: rebuilt I05 consumer edges %d != counts.i05."
          "resolved_consumer_edges %r"
          % (n_consumers, i05c.get("resolved_consumer_edges")))
    check(counts.get("earlier_producer_base_edges") == earlier,
          "count mismatch: rebuilt earlier-producer-base edges %d != "
          "counts.earlier_producer_base_edges %r"
          % (earlier, counts.get("earlier_producer_base_edges")))
    check(sorted(source_bases) == list(counts.get("edge_source_bases") or []),
          "count mismatch: rebuilt I05 source bases disagree with "
          "counts.edge_source_bases")
    return paths


# ------------------------------------------------------------- join + build

def build_join(named, funcsig, j05_paths):
    """Exact byte-equal declaration-path join with full accounting."""
    j05_keys = set(j05_paths)

    # J05 keys must stay unambiguous even after normalization
    norm_map = {}
    for key in j05_keys:
        norm_map.setdefault(normalize_path(key), []).append(key)
    ambiguous = {n: ks for n, ks in norm_map.items() if len(ks) > 1}
    check(not ambiguous,
          "ambiguous J05 path keys (normalize together): %s"
          % sorted(sorted(v) for v in ambiguous.values())[:3])

    joined, unjoined = {}, {}
    for key in sorted(named):
        rec = named[key]
        decl = rec["canonical"]["position"]["file"]
        if decl in j05_keys:
            check(key not in joined, "duplicate attach for %r" % key)
            joined[key] = decl
        else:
            near = norm_map.get(normalize_path(decl))
            check(near is None,
                  "normalized path collision: J02 declaration path %r is "
                  "absent from J05 but normalizes onto J05 key(s) %s; a "
                  "near-miss never joins and never stays silent" %
                  (decl, near))
            unjoined[key] = decl

    named_files = {r["canonical"]["position"]["file"] for r in named.values()}
    func_by_file = {}
    for key, rec in funcsig.items():
        func_by_file.setdefault(rec["canonical"]["position"]["file"],
                                []).append(key)
    func_files = set(func_by_file)

    matched_paths = sorted(j05_keys & named_files)
    unmatched_paths = []
    for path in sorted(j05_keys - named_files):
        if path in func_files:
            unmatched_paths.append({
                "category": "function_signature_records_only",
                "excluded_function_signature_records":
                    len(func_by_file[path]),
                "path": path,
                "reason": ("declaration file of excluded function-signature "
                           "records only; no named-type declaration joins "
                           "this path"),
            })
        else:
            unmatched_paths.append({
                "category": "no_j02_declaration_record",
                "path": path,
                "reason": ("no ZSB-J02 declaration record (named type or "
                           "function signature) declares at this path"),
            })

    check(len(joined) + len(unjoined) == len(named),
          "join accounting does not close on the J02 side")
    check(len(matched_paths) + len(unmatched_paths) == len(j05_keys),
          "join accounting does not close on the J05 side")
    return joined, unjoined, matched_paths, unmatched_paths


def assemble(j02_doc, j05_doc, named, funcsig, nx_total, joined, unjoined,
             path_type_keys, unmatched_paths):
    j05_paths = j05_doc["paths"]
    func_by_file = {}
    for key, rec in funcsig.items():
        func_by_file.setdefault(rec["canonical"]["position"]["file"],
                                []).append(key)

    types = {}
    for key in sorted(named):
        rec = named[key]
        entry = {
            "canonical": rec["canonical"],
            "e02_join": rec["e02_join"],
            "i02_dossier_facts": rec["i02_dossier_facts"],
        }
        if "non_xui_reference_count" in rec:
            entry["non_xui_reference_count"] = rec["non_xui_reference_count"]
        if rec["e02_join"]["status"] == "named_type_attached":
            entry["outgoing_type_references"] = \
                rec["outgoing_type_references"]
            entry["incoming_type_references"] = \
                rec["incoming_type_references"]
        if key in joined:
            entry["path_join"] = {
                "status": "joined",
                "declaration_file": joined[key],
                "path_key": joined[key],
                "path_history_source": J05_PATH + "#paths[" + joined[key] + "]",
            }
            entry["path_history"] = j05_paths[joined[key]]
        else:
            entry["path_join"] = {
                "status": "declaration_path_absent_from_j05",
                "declaration_file": unjoined[key],
                "note": ("the declaration path is not a ZSB-J05 path key; "
                         "listed in unmatched.json and never guessed"),
            }
        types[key] = entry

    path_types = {}
    for path in sorted(path_type_keys):
        keys = [k for k in sorted(named)
                if joined.get(k) == path]
        kinds = Counter(named[k]["canonical"]["kind"] for k in keys)
        path_types[path] = {
            "counts": {
                "named_type_declarations": len(keys),
                "named_type_neighborhoods_attached":
                    sum(1 for k in keys
                        if named[k]["e02_join"]["status"]
                        == "named_type_attached"),
                "named_type_declarations_without_e02_node":
                    sum(1 for k in keys
                        if named[k]["e02_join"]["status"] == "no_e02_node"),
                "excluded_function_signature_records":
                    len(func_by_file.get(path, [])),
                "non_xui_reference_count_on_named_types":
                    sum(named[k].get("non_xui_reference_count", 0)
                        for k in keys),
            },
            "named_type_declaration_keys": keys,
            "named_type_kinds": dict(sorted(kinds.items())),
        }

    funcsig_excluded = []
    nx_on_funcsig = 0
    for key in sorted(funcsig):
        rec = funcsig[key]
        item = {
            "declaration_file": rec["canonical"]["position"]["file"],
            "declaration_key": key,
            "kind": rec["canonical"]["kind"],
            "reason": ("function-signature record (kind func/method): "
                       "excluded from the type -> path-history join by the "
                       "frozen ZSB-K05 contract; listed exactly once, never "
                       "silently dropped"),
            "zsb_j02_e02_join_status": rec["e02_join"]["status"],
        }
        if "non_xui_reference_count" in rec:
            item["non_xui_reference_count"] = rec["non_xui_reference_count"]
            nx_on_funcsig += rec["non_xui_reference_count"]
        funcsig_excluded.append(item)

    named_unjoined = [{
        "declaration_file": unjoined[key],
        "declaration_key": key,
        "reason": ("the declaration path is not a key of the frozen ZSB-J05 "
                   "paths object; byte-equality join impossible, never "
                   "guessed"),
    } for key in sorted(unjoined)]

    nx_on_named = sum(rec.get("non_xui_reference_count", 0)
                      for rec in named.values())
    check(nx_on_named + nx_on_funcsig == nx_total,
          "non-XUI count accounting does not close: %d + %d != %d"
          % (nx_on_named, nx_on_funcsig, nx_total))
    fs_only_paths = sum(1 for u in unmatched_paths
                        if u["category"] == "function_signature_records_only")
    fs_records_on_matched = sum(
        p["counts"]["excluded_function_signature_records"]
        for p in path_types.values())
    fs_records_on_fs_only = sum(
        u["excluded_function_signature_records"] for u in unmatched_paths
        if u["category"] == "function_signature_records_only")
    fs_records_without_j05_path = sum(
        len(keys) for f, keys in func_by_file.items() if f not in j05_paths)
    check(fs_records_on_matched + fs_records_on_fs_only
          + fs_records_without_j05_path == len(funcsig_excluded),
          "function-signature per-path accounting does not close: %d + %d + "
          "%d != %d" % (fs_records_on_matched, fs_records_on_fs_only,
                        fs_records_without_j05_path, len(funcsig_excluded)))

    unmatched = {
        "function_signature_records_excluded": funcsig_excluded,
        "j05_paths_without_joined_named_type_declaration": unmatched_paths,
        "named_type_declarations_without_j05_path": named_unjoined,
        "non_xui_reference_count_facts_separately_accounted": {
            "count_field": "non_xui_reference_count",
            "on_excluded_function_signature_records": nx_on_funcsig,
            "on_named_type_records": nx_on_named,
            "reason": ("the non-XUI facts present in the frozen ZSB-J02 "
                       "input are these per-record counts; they are carried "
                       "verbatim on every output record that has one; the "
                       "itemized facts live in the frozen ZSB-J02 "
                       "non_xui_references.json, which is not a ZSB-K05 "
                       "input and is never guessed here"),
            "total": nx_total,
        },
    }

    jr = {
        "j02_side": {
            "distinct_function_signature_declaration_files":
                len({r["canonical"]["position"]["file"]
                     for r in funcsig.values()}),
            "distinct_named_type_declaration_files":
                len({r["canonical"]["position"]["file"]
                     for r in named.values()}),
            "function_signature_records": len(funcsig),
            "named_type_kinds": dict(sorted(Counter(
                r["canonical"]["kind"] for r in named.values()).items())),
            "named_type_records": len(named),
            "spine_records": len(named) + len(funcsig),
        },
        "j05_side": {
            "paths_total": len(j05_paths),
            "paths_with_function_signature_records_only": fs_only_paths,
            "paths_with_joined_named_type_declarations": len(path_types),
            "paths_without_j02_declaration_records":
                sum(1 for u in unmatched_paths
                    if u["category"] == "no_j02_declaration_record"),
        },
        "join": {
            "distinct_paths_joined": len({v for v in joined.values()}),
            "exact_byte_equality_only": True,
            "named_type_records_joined": len(joined),
            "named_type_records_unjoined": len(unjoined),
            "near_miss_collisions": 0,
        },
        "separately_accounted": {
            "function_signature_records": len(funcsig_excluded),
            "j05_paths_unmatched": len(unmatched_paths),
            "named_type_declarations_unmatched": len(named_unjoined),
            "non_xui_reference_count_total": nx_total,
        },
        "accounting_identities": {
            "j02_records": ("%d named-type records joined/unjoined + %d "
                            "function-signature records excluded == %d "
                            "ZSB-J02 spine records"
                            % (len(named), len(funcsig),
                               len(named) + len(funcsig))),
            "j05_paths": ("%d paths with joined named types + %d function-"
                          "signature-only paths + %d paths without a J02 "
                          "declaration == %d ZSB-J05 paths"
                          % (len(path_types), fs_only_paths,
                             sum(1 for u in unmatched_paths if u["category"]
                                 == "no_j02_declaration_record"),
                             len(j05_paths))),
            "non_xui_counts": ("%d on named-type records + %d on excluded "
                               "function-signature records == %d (== "
                               "ZSB-J02 counts.non_xui_reference_facts)"
                               % (nx_on_named, nx_on_funcsig, nx_total)),
        },
    }
    check(jr["j05_side"]["paths_with_joined_named_type_declarations"]
          + jr["j05_side"]["paths_with_function_signature_records_only"]
          + jr["j05_side"]["paths_without_j02_declaration_records"]
          == len(j05_paths), "path accounting identity does not close")
    return types, path_types, unmatched, jr


# ------------------------------------------------------------------ output

def dump(obj):
    return json.dumps(obj, indent=2, sort_keys=True,
                      ensure_ascii=True, separators=(",", ": ")) + "\n"


def input_meta(loaded):
    entries = []
    for item in loaded:
        doc = item["doc"]
        meta = doc.get("meta") if isinstance(doc.get("meta"), dict) else doc
        entries.append({
            "artifact_path": item["artifact_path"],
            "artifact_sha256": item["artifact_sha256"],
            "producer_generator": (doc.get("generator")
                                   if isinstance(doc.get("generator"), str)
                                   else meta.get("generator")),
            "producer_source_base_commit": meta.get("source_base_commit"),
            "producer_declared_base_commit":
                meta.get("input_base_commit")
                or meta.get("mailbox_base_commit"),
            "role": item["role"],
            "task_id": item["task_id"],
        })
    return entries


def write_outputs(out_dir, loaded, types, path_types, unmatched, jr):
    os.makedirs(out_dir, exist_ok=True)
    base = {
        "determinism": DETERMINISM,
        "generator": GENERATOR,
        "identity_note": IDENTITY_NOTE,
        "inputs": input_meta(loaded),
        "mailbox_base_commit": MAILBOX_BASE,
        "runtime": RUNTIME,
        "scope_note": SCOPE_NOTE,
        "source_base_commit": SOURCE_BASE,
        "source_base_commit_role": ("read-only source base for ZSB-K05 "
                                    "source checks (issue #582 frozen "
                                    "contract); both frozen inputs declare "
                                    "it as their producer source base"),
        "task_id": TASK_ID,
    }

    tph = dict(base)
    tph["join_model"] = JOIN_MODEL
    tph["types"] = types
    tph["counts"] = {
        "excluded_function_signature_records":
            jr["separately_accounted"]["function_signature_records"],
        "named_type_records": jr["j02_side"]["named_type_records"],
        "named_type_records_joined": jr["join"]["named_type_records_joined"],
        "named_type_records_unjoined":
            jr["join"]["named_type_records_unjoined"],
        "non_xui_reference_count_total":
            jr["separately_accounted"]["non_xui_reference_count_total"],
    }

    pt = dict(base)
    pt["join_model"] = JOIN_MODEL
    pt["paths"] = path_types
    pt["counts"] = {
        "excluded_function_signature_records_assigned_per_path":
            sum(p["counts"]["excluded_function_signature_records"]
                for p in path_types.values()),
        "paths_total": jr["j05_side"]["paths_total"],
        "paths_with_joined_named_type_declarations":
            jr["j05_side"]["paths_with_joined_named_type_declarations"],
        "paths_without_joined_named_type_declaration":
            jr["separately_accounted"]["j05_paths_unmatched"],
    }

    um = dict(base)
    um["join_model"] = JOIN_MODEL
    um["unmatched"] = unmatched
    um["counts"] = {
        "function_signature_records_excluded":
            len(unmatched["function_signature_records_excluded"]),
        "j05_paths_without_joined_named_type_declaration":
            len(unmatched["j05_paths_without_joined_named_type_declaration"]),
        "named_type_declarations_without_j05_path":
            len(unmatched["named_type_declarations_without_j05_path"]),
        "unmatched_items_total":
            len(unmatched["function_signature_records_excluded"])
            + len(unmatched["j05_paths_without_joined_named_type_declaration"])
            + len(unmatched["named_type_declarations_without_j05_path"]),
    }

    sm = dict(base)
    sm["join_model"] = JOIN_MODEL
    sm["join_reconciliation"] = jr
    sm["output_counts"] = {
        "path_types.json": pt["counts"],
        "type_path_history.json": tph["counts"],
        "unmatched.json": um["counts"],
    }

    for name, doc in (("type_path_history.json", tph),
                      ("path_types.json", pt),
                      ("unmatched.json", um),
                      ("summary.json", sm)):
        with open(os.path.join(out_dir, name), "wb") as fh:
            fh.write(dump(doc).encode("utf-8"))


def main(argv=None):
    ap = argparse.ArgumentParser(
        description="ZSB-K05 Go type -> repository-path history join")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--unsafe-skip-hash-pins", action="store_true",
                    help="gate-test only: never use for a real build")
    args = ap.parse_args(argv)
    try:
        loaded = load_pinned(args.repo, args.unsafe_skip_hash_pins)
        j02_doc = loaded[0]["doc"]
        j05_doc = loaded[1]["doc"]
        named, funcsig, nx_total = validate_j02(j02_doc)
        validate_j05(j05_doc)
        joined, unjoined, path_type_keys, unmatched_paths = \
            build_join(named, funcsig, j05_doc["paths"])
        types, path_types, unmatched, jr = assemble(
            j02_doc, j05_doc, named, funcsig, nx_total, joined, unjoined,
            path_type_keys, unmatched_paths)
    except GateError as exc:
        sys.stderr.write(str(exc) + "\n")
        return 1
    write_outputs(args.out_dir, loaded, types, path_types, unmatched, jr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
