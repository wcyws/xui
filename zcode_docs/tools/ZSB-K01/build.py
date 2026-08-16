#!/usr/bin/env python3
"""ZSB-K01 build: Go callable <-> type-signature cross-neighborhood join
(issue #578, batch K; mailbox base eb03d87a).

Cross-navigates the two accepted J neighborhoods on the ONE identity both
sides share: the exact canonical callable declaration key
`package_path|receiver|name|kind|file:line:column`.

  * side A (callable side)  = ZSB-J01 callable_neighborhoods.json
    -- the 422 accepted production callables (kinds func/method only),
       every key rebuilt from its own canonical block before any join;
  * side B (type/signature side) = ZSB-J02 type_neighborhoods.json
    -- the 836-key declaration spine: 422 function-signature records
       (kind func/method, joined to E02 but never attached as type
       neighborhoods by J02), 162 named-type records carrying verbatim
       outgoing/incoming type-reference facts, 252 non-callable records
       with no E02 node;
  * ZSB-J02 unmatched.json -- J02's own explicit non-join ledger; its
    function-signature and absent-counterpart key sets must agree exactly
    with the type_neighborhoods spine statuses (cross-file identity
    agreement gate) before anything joins.

Join rule: exact rebuilt-key equality ONLY, plus exact agreement of kind,
name, package_path, receiver and declaration position between the J01
canonical block and the J02 canonical block. A J02 record attaches to a
J01 callable only at that identical identity; a same-4-field identity with
a different declaration position (canonical-position conflict) is a hard
stop, never a silent non-join. Name-only, package-only, kind-loose or
fuzzy joins never happen; no transitive closure, no interface/
compatibility inference.

Cross edges: the only place the frozen J02 file records a callable->type
reference verbatim is an incoming_type_references entry under the
referenced named type whose source_declaration_key is the callable. Every
such entry whose source rebuilds to an exactly-joined J01 callable is
carried verbatim (role, site_count, sites byte-preserved) into BOTH views:

  * callable_to_types.json  -- under the joined callable key, in the exact
    record shape of a J02 outgoing reference (referenced_declaration_key,
    role, site_count, sites);
  * type_to_callables.json  -- under the named-type key, as the verbatim
    incoming record itself (source_declaration_key, role, site_count,
    sites).

The two views are inversion-proven to rebuild to the identical
(callable, type, role, site) edge set. Named-type-to-named-type edges
(type->type, out of the callable cross-join by kind) stay explicit and
verbatim in unmatched.json; nothing is dropped silently.

Gates (each exits 1 and writes no output on failure):
  * input drift      -- every input blob must hash to its frozen pin;
  * duplicate key    -- inputs parse with a duplicate-key-rejecting hook;
  * provenance       -- task ids, generators and the frozen source base
                        64499dfa must be declared by every input;
  * key reconstruction-- every J01/J02 key must equal the key rebuilt from
                        its own canonical block, and every
                        source/referenced edge key must parse and resolve
                        to a spine record (missing endpoint);
  * counts drift     -- every input-declared count block must equal the
                        independent rebuild (J01 spine counts; J02 spine,
                        attachment, site-edge and non-XUI counts; J02
                        unmatched counts and cross-file key-set equality);
  * status/kind model-- e02_join statuses must agree with kinds, list
                        presence, node_kind and per-record site counts
                        (including the recovered outgoing sums for
                        function-signature records and the dual-view
                        byte-equality of type->type edges);
  * role/site sanity -- site_count == len(sites), roles in the frozen
                        vocabulary, well-formed site objects;
  * target kind      -- a referenced_declaration_key of kind func/method
                        (a callable where only a type may appear) is an
                        ambiguous identity and a hard stop;
  * position conflict-- same 4-field identity with a different declaration
                        position across the two sides is a hard stop;
  * accounting       -- joined + unmatched == totals on BOTH sides; every
                        callable-sourced edge record carried exactly once
                        per view (inversion proof); type->type edges
                        preserved verbatim exactly once.

Determinism: outputs depend only on the frozen input bytes; all object
keys sorted, arrays sorted by exact identity keys, indent 2, trailing
newline (the ZSB-J01 serialization convention, UTF-8, non-escaped); no
timestamps, host paths, environment data or runtime versions; two fresh
runs are byte-identical.

Usage:
  build.py --repo <repo-root> --mailbox <commit> --out-dir <dir>
Inputs are read as git blobs of <commit>; never from a mutable working
tree. python3 stdlib only.
"""

import argparse
import hashlib
import json
import subprocess
import sys

TASK_ID = "ZSB-K01"
GENERATOR = "zcode_docs/tools/ZSB-K01"
MAILBOX_BASE = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
# both J producers declare this mailbox base in their own meta (recorded
# verbatim in the output inputs block; K01 reads their artifacts as blobs
# of the K01 mailbox base above):
J_PRODUCER_MAILBOX = "f1bb635d31e3da06173821511014686e59c4bbea"

J01_PATH = "zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json"
J02_PATH = "zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"
J02_UNMATCHED_PATH = "zcode_docs/artifacts/ZSB-J02/unmatched.json"

INPUT_PINS = [
    # (task_id, artifact_path, sha256) -- issue #578 frozen pins
    ("ZSB-J01", J01_PATH,
     "8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133"),
    ("ZSB-J02", J02_PATH,
     "7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847"),
    ("ZSB-J02", J02_UNMATCHED_PATH,
     "4e641357eb351242163e6facb2554b1780d61755703445d76af9c285ace35585"),
]

# frozen vocabularies, pinned from the accepted ZSB-E02/J02 producer model
# (the builder never re-derives them):
NAMED_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct",
                    "map", "slice", "array", "pointer", "chan")
FUNCTION_SIGNATURE_KINDS = ("func", "method")
CALLABLE_KINDS = ("func", "method")
ROLE_VOCABULARY = ("constraint", "element", "embedded", "field", "key",
                   "parameter", "receiver", "result", "underlying")

DETERMINISM = ("output depends only on the frozen input bytes: JSON with all "
               "object keys sorted, arrays sorted by exact identity keys "
               "(declaration key, edge counterpart key + role, site key), "
               "indent 2, trailing newline, UTF-8 with non-ASCII unescaped "
               "(the ZSB-J01 artifact serialization convention); no "
               "timestamps, host paths, environment data or runtime "
               "versions; two fresh runs are byte-identical")
RUNTIME = "python3 stdlib only (pure join; no Go compilation)"
SCOPE_NOTE = ("navigation lookup only: which frozen ZSB-J02 type-reference "
              "facts are recorded for each exactly-joined ZSB-J01 callable "
              "identity, and which joined callables reference each named "
              "type, with roles and sites verbatim; no transitive closure, "
              "no interface-satisfaction or compatibility inference, no "
              "layering, ownership, coverage or architecture judgment is "
              "drawn")
SOURCE_BASE_ROLE = ("read-only source base for the ZSB-K01 frozen-source "
                    "position checks (source-check.sh); both inputs declare "
                    "exactly this base in their own meta, so every recorded "
                    "declaration and site position is checkable here")

IDENTITY_MODEL = {
    "declaration_key": ("ZSB-G01 canonical convention "
                        "package_path|receiver|name|kind|file:line:column; "
                        "every ZSB-J01 spine key and every ZSB-J02 spine "
                        "key is rebuilt from its own canonical block, and "
                        "every edge source/referenced key is parsed and "
                        "resolved to a spine record, before any join"),
    "join_rule": ("exact rebuilt-key equality only, plus exact agreement "
                  "of kind, name, package_path, receiver and declaration "
                  "position between the ZSB-J01 canonical block and the "
                  "ZSB-J02 canonical block; a ZSB-J02 type or "
                  "function-signature record attaches to a ZSB-J01 "
                  "callable only at that identical identity; name-only, "
                  "package-only, kind-loose or fuzzy joins never happen"),
    "callable_side": ("the ZSB-J01 callable_neighborhoods key universe "
                      "(accepted production callables, kinds func/method); "
                      "its declared counts must equal the independent "
                      "rebuild before any join"),
    "type_side": ("the ZSB-J02 type_neighborhoods spine (836 declaration "
                  "keys: 422 function-signature records, 162 named-type "
                  "records, 252 non-callable records without an E02 node); "
                  "statuses, kinds, per-record site counts and the J02 "
                  "declared counts must equal the independent rebuild, and "
                  "the ZSB-J02 unmatched ledger must agree exactly with "
                  "the spine statuses (cross-file identity agreement)"),
    "cross_edges": ("the only verbatim callable-to-type evidence in the "
                    "frozen inputs is an incoming_type_references entry "
                    "under a named type whose source_declaration_key is "
                    "the callable; each such entry with an exactly-joined "
                    "source is carried verbatim (role, site_count, sites) "
                    "into BOTH output views and the views are "
                    "inversion-proven identical"),
    "out_of_scope_edges": ("named-type-to-named-type edges are outside the "
                           "callable cross-join by kind; they are "
                           "preserved verbatim exactly once in "
                           "unmatched.json, never dropped, never guessed"),
    "guessed_joins": "none",
    "duplicate_key": ("hard stop: a duplicate key inside any input object "
                      "namespace (JSON parse rejects it) or a duplicate "
                      "(source, target, role) edge record inside one "
                      "incoming list; exit 1, no output"),
    "identity_disagreement": ("hard stop: a J01/J02 canonical block that "
                              "does not rebuild to its own key, an input "
                              "declared count the rebuild cannot "
                              "reproduce, a cross-file key-set "
                              "disagreement between the J02 spine and the "
                              "J02 unmatched ledger, a referenced key of "
                              "kind func/method, or a same-4-field "
                              "identity with a different declaration "
                              "position (canonical-position conflict); "
                              "exit 1, no output"),
    "explicit_non_joins": ("callables without a J02 record, J02 records "
                           "without a callable counterpart (with "
                           "machine-readable per-record reasons) and "
                           "type-to-type edges out of the callable join "
                           "are preserved explicitly with verbatim "
                           "evidence; never guessed, never dropped"),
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


def spine_key(canonical, label):
    """Rebuild the canonical declaration key from a canonical block."""
    if not isinstance(canonical, dict):
        raise GateError("GATE FAIL: %s canonical block is not an object"
                        % label)
    for field in ("kind", "name", "package_path", "receiver", "position"):
        if field not in canonical:
            raise GateError("GATE FAIL: %s canonical block lacks field %r"
                            % (label, field))
    pos = canonical["position"]
    if not (isinstance(pos, dict) and set(pos) == {"file", "line", "column"}
            and isinstance(pos["file"], str)
            and isinstance(pos["line"], int)
            and not isinstance(pos["line"], bool)
            and isinstance(pos["column"], int)
            and not isinstance(pos["column"], bool)):
        raise GateError("GATE FAIL: %s canonical position is malformed: %r"
                        % (label, pos))
    return "%s|%s|%s|%s|%s:%d:%d" % (canonical["package_path"],
                                     canonical["receiver"],
                                     canonical["name"], canonical["kind"],
                                     pos["file"], pos["line"],
                                     pos["column"])


def split_decl_key(key, label):
    """Parse a 5-field canonical declaration key back into its parts.

    Returns (package_path, receiver, name, kind, file, line, column).
    """
    if not isinstance(key, str):
        raise GateError("GATE FAIL: %s key is not a string: %r"
                        % (label, key))
    parts = key.split("|")
    if len(parts) != 5:
        raise GateError("GATE FAIL: %s key does not have 5 pipe-separated "
                        "fields: %r" % (label, key))
    package_path, receiver, name, kind, pos = parts
    pos_bits = pos.rsplit(":", 2)
    if len(pos_bits) != 3:
        raise GateError("GATE FAIL: %s key position is not "
                        "file:line:column: %r" % (label, key))
    f, line, column = pos_bits
    try:
        return (package_path, receiver, name, kind, f, int(line),
                int(column))
    except ValueError:
        raise GateError("GATE FAIL: %s key position line/column are not "
                        "integers: %r" % (label, key))


def check_sites(edge, label):
    """site_count == len(sites), well-formed unique site objects."""
    if not isinstance(edge, dict) or "role" not in edge \
            or "sites" not in edge or "site_count" not in edge:
        raise GateError("GATE FAIL: %s is not a well-formed edge record "
                        "(role/site_count/sites): %r" % (label, edge))
    if edge["site_count"] != len(edge["sites"]):
        raise GateError("GATE FAIL: site_count drift: %s declares "
                        "site_count %r but carries %d sites"
                        % (label, edge.get("site_count"),
                           len(edge.get("sites", []))))
    seen = set()
    for s in edge["sites"]:
        if not (isinstance(s, dict) and set(s) == {"file", "line", "column"}
                and isinstance(s["file"], str)
                and isinstance(s["line"], int)
                and not isinstance(s["line"], bool)
                and isinstance(s["column"], int)
                and not isinstance(s["column"], bool)):
            raise GateError("GATE FAIL: %s carries a malformed site %r"
                            % (label, s))
        tup = (s["file"], s["line"], s["column"])
        if tup in seen:
            raise GateError("GATE FAIL: %s carries a duplicate site %r"
                            % (label, (tup,)))
        seen.add(tup)
    if edge["role"] not in ROLE_VOCABULARY:
        raise GateError("GATE FAIL: role drift: %s carries role %r outside "
                        "the frozen vocabulary %s"
                        % (label, edge["role"], ROLE_VOCABULARY))


def site_sort_key(sites):
    return [(s["file"], s["line"], s["column"]) for s in sites]


# ------------------------------------------------------------- loading -----

def load_pinned_inputs(repo, mailbox):
    """Read every frozen input as a git blob of <mailbox> and verify its
    pinned sha256 before anything is parsed."""
    raw = {}
    for _task, path, pin in INPUT_PINS:
        try:
            blob = subprocess.check_output(
                ["git", "-C", repo, "cat-file", "blob", "%s:%s"
                 % (mailbox, path)],
                stderr=subprocess.DEVNULL)
        except subprocess.CalledProcessError:
            raise GateError(
                "GATE FAIL: input drift for %s: '%s' does not exist in "
                "mailbox commit %s of repository %s"
                % (_task, path, mailbox, repo))
        got = hashlib.sha256(blob).hexdigest()
        if got != pin:
            raise GateError("GATE FAIL: input drift for %s (%s): sha256 "
                            "%s does not match the frozen pin %s"
                            % (_task, path, got, pin))
        raw[path] = blob
    return raw


def parse_inputs(raw):
    return {path: strict_json_loads(blob, path)
            for path, blob in raw.items()}


# ------------------------------------------------------- side A: ZSB-J01 ---

def rebuild_j01(doc):
    """Rebuild the callable-side key universe and verify its declared
    counts; returns (neighborhoods, universe_keys)."""
    if set(doc) != {"callable_neighborhoods", "counts", "meta"}:
        raise GateError("GATE FAIL: provenance drift: ZSB-J01 "
                        "callable_neighborhoods.json top-level keys are "
                        "%s, expected {callable_neighborhoods, counts, "
                        "meta}" % sorted(doc))
    meta = doc["meta"]
    if meta.get("task_id") != "ZSB-J01" \
            or meta.get("generator") != "zcode_docs/tools/ZSB-J01":
        raise GateError("GATE FAIL: provenance drift: ZSB-J01 meta "
                        "task_id/generator mismatch (%r / %r)"
                        % (meta.get("task_id"), meta.get("generator")))
    if meta.get("source_base_commit") != SOURCE_BASE:
        raise GateError("GATE FAIL: provenance drift: ZSB-J01 meta "
                        "source_base_commit %r is not the frozen source "
                        "base %s" % (meta.get("source_base_commit"),
                                     SOURCE_BASE))
    if meta.get("mailbox_base_commit") != J_PRODUCER_MAILBOX:
        raise GateError("GATE FAIL: provenance drift: ZSB-J01 meta "
                        "mailbox_base_commit %r is not the declared "
                        "producer mailbox %s"
                        % (meta.get("mailbox_base_commit"),
                           J_PRODUCER_MAILBOX))
    hoods = doc["callable_neighborhoods"]
    if not isinstance(hoods, dict) or not hoods:
        raise GateError("GATE FAIL: ZSB-J01 callable_neighborhoods is not "
                        "a non-empty object")
    universe = {}
    for key, rec in hoods.items():
        label = "ZSB-J01 callable_neighborhoods[%s]" % key
        if not isinstance(rec, dict) or "canonical" not in rec:
            raise GateError("GATE FAIL: %s is not a record with a "
                            "canonical block" % label)
        rebuilt = spine_key(rec["canonical"], label)
        if rebuilt != key:
            raise GateError("GATE FAIL: key reconstruction mismatch: %s "
                            "canonical block rebuilds to %s"
                            % (label, rebuilt))
        kind = rec["canonical"]["kind"]
        if kind not in CALLABLE_KINDS:
            raise GateError("GATE FAIL: %s has kind %r outside the "
                            "callable kinds %s"
                            % (label, kind, CALLABLE_KINDS))
        universe[key] = rec
    kinds = {}
    for rec in hoods.values():
        kinds[rec["canonical"]["kind"]] = \
            kinds.get(rec["canonical"]["kind"], 0) + 1
    declared = doc["counts"]
    if declared.get("neighborhoods_keyed") != len(hoods):
        raise GateError("GATE FAIL: counts drift: ZSB-J01 "
                        "neighborhoods_keyed %r != rebuilt %d "
                        "(dropped or duplicated records)"
                        % (declared.get("neighborhoods_keyed"),
                           len(hoods)))
    if declared.get("by_kind") != kinds:
        raise GateError("GATE FAIL: counts drift: ZSB-J01 by_kind %r != "
                        "rebuilt %r" % (declared.get("by_kind"), kinds))
    return hoods, set(universe)


# ------------------------------------------- side B: ZSB-J02 (both files) ---

def rebuild_j02(doc):
    """Rebuild the type/signature-side spine, verify statuses, kinds,
    per-record site counts, the declared counts block and the edge
    endpoint universe; returns (spine, named_types, funcsig, absent,
    inc_records, out_records).

    inc_records: list of (target_key, edge_record) for every incoming
    type-reference record under a named type (the ONLY verbatim carrier of
    callable->type evidence in the frozen inputs).
    out_records: list of (source_key, edge_record) for every outgoing
    type-reference record under a named type.
    """
    expected_top = {"counts", "determinism", "generator", "identity_model",
                    "inputs", "mailbox_base_commit", "neighborhoods",
                    "producer_source_base_commit",
                    "producer_source_base_relation", "runtime", "scope_note",
                    "source_base_commit", "source_base_commit_role",
                    "task_id"}
    if set(doc) != expected_top:
        raise GateError("GATE FAIL: provenance drift: ZSB-J02 "
                        "type_neighborhoods.json top-level keys are %s, "
                        "expected %s" % (sorted(doc), sorted(expected_top)))
    if doc["task_id"] != "ZSB-J02" \
            or doc["generator"] != "zcode_docs/tools/ZSB-J02":
        raise GateError("GATE FAIL: provenance drift: ZSB-J02 "
                        "task_id/generator mismatch")
    if doc["source_base_commit"] != SOURCE_BASE:
        raise GateError("GATE FAIL: provenance drift: ZSB-J02 "
                        "source_base_commit %r is not the frozen source "
                        "base %s" % (doc["source_base_commit"], SOURCE_BASE))
    if doc["mailbox_base_commit"] != J_PRODUCER_MAILBOX:
        raise GateError("GATE FAIL: provenance drift: ZSB-J02 "
                        "mailbox_base_commit %r is not the declared "
                        "producer mailbox %s"
                        % (doc["mailbox_base_commit"], J_PRODUCER_MAILBOX))

    spine = doc["neighborhoods"]
    if not isinstance(spine, dict) or not spine:
        raise GateError("GATE FAIL: ZSB-J02 neighborhoods is not a "
                        "non-empty object")
    named_types, funcsig, absent = set(), set(), set()
    inc_records, out_records = [], []
    seen_inc_edges = set()           # (source, target, role)
    recovered_outgoing = {}          # key -> site tuples sourced at key
    recovered_incoming = {}          # key -> site tuples targeting key
    for key, rec in spine.items():
        label = "ZSB-J02 neighborhoods[%s]" % key
        if not isinstance(rec, dict) or "canonical" not in rec \
                or "e02_join" not in rec:
            raise GateError("GATE FAIL: %s lacks canonical/e02_join" % label)
        rebuilt = spine_key(rec["canonical"], label)
        if rebuilt != key:
            raise GateError("GATE FAIL: key reconstruction mismatch: %s "
                            "canonical block rebuilds to %s"
                            % (label, rebuilt))
        kind = rec["canonical"]["kind"]
        status = rec["e02_join"].get("status")
        node_kind = rec["e02_join"].get("node_kind")
        has_in = "incoming_type_references" in rec
        has_out = "outgoing_type_references" in rec
        if status == "named_type_attached":
            if kind not in NAMED_TYPE_KINDS:
                raise GateError("GATE FAIL: status/kind drift: %s has "
                                "status named_type_attached but kind %r"
                                % (label, kind))
            if node_kind != kind or not has_in or not has_out:
                raise GateError("GATE FAIL: status shape drift: %s is "
                                "named_type_attached but node_kind/lists "
                                "disagree (%r, in=%s, out=%s)"
                                % (label, node_kind, has_in, has_out))
            for field in ("incoming_site_count", "outgoing_site_count"):
                if not isinstance(rec["e02_join"].get(field), int):
                    raise GateError("GATE FAIL: status shape drift: %s "
                                    "lacks integer %s"
                                    % (label, field))
            named_types.add(key)
        elif status == "function_signature_node_joined_not_attached":
            if kind not in FUNCTION_SIGNATURE_KINDS:
                raise GateError("GATE FAIL: status/kind drift: %s has "
                                "function-signature status but kind %r"
                                % (label, kind))
            if node_kind != kind or has_in or has_out:
                raise GateError("GATE FAIL: status shape drift: %s is a "
                                "function-signature record but carries "
                                "type-reference lists (%r, in=%s, out=%s)"
                                % (label, node_kind, has_in, has_out))
            if not isinstance(rec["e02_join"].get("outgoing_site_count"),
                              int):
                raise GateError("GATE FAIL: status shape drift: %s lacks "
                                "integer outgoing_site_count" % label)
            funcsig.add(key)
        elif status == "no_e02_node":
            if node_kind is not None or has_in or has_out:
                raise GateError("GATE FAIL: status shape drift: %s is "
                                "no_e02_node but carries node_kind/lists "
                                "(%r, in=%s, out=%s)"
                                % (label, node_kind, has_in, has_out))
            absent.add(key)
        else:
            raise GateError("GATE FAIL: status drift: %s carries unknown "
                            "e02_join status %r" % (label, status))
        for field in ("incoming_type_references",):
            if field in rec and not isinstance(rec[field], list):
                raise GateError("GATE FAIL: %s %s is not a list"
                                % (label, field))

    # edge records: endpoints, roles, sites; per-record and global counts
    for key, rec in spine.items():
        label = "ZSB-J02 neighborhoods[%s]" % key
        for e in rec.get("outgoing_type_references", []):
            elabel = "%s outgoing reference %r" % (label, e.get("role"))
            check_sites(e, elabel)
            tkey = e.get("referenced_declaration_key")
            _pk, _rv, _nm, tkind, _f, _l, _c = split_decl_key(
                tkey, elabel + " referenced key")
            if tkey not in spine:
                raise GateError("GATE FAIL: missing endpoint: outgoing "
                                "referenced type %r is not a ZSB-J02 "
                                "spine record" % tkey)
            if tkind not in NAMED_TYPE_KINDS:
                raise GateError("GATE FAIL: ambiguous identity: outgoing "
                                "referenced key %r has kind %r where only "
                                "a named type may appear" % (tkey, tkind))
            out_records.append((key, e))
            recovered_outgoing[key] = recovered_outgoing.get(key, 0) \
                + len(e["sites"])
        for e in rec.get("incoming_type_references", []):
            elabel = "%s incoming reference %r" % (label, e.get("role"))
            check_sites(e, elabel)
            skey = e.get("source_declaration_key")
            _pk, _rv, _nm, skind, _f, _l, _c = split_decl_key(
                skey, elabel + " source key")
            if skey not in spine:
                raise GateError("GATE FAIL: missing endpoint: incoming "
                                "source declaration %r is not a ZSB-J02 "
                                "spine record" % skey)
            if skind not in NAMED_TYPE_KINDS + FUNCTION_SIGNATURE_KINDS:
                raise GateError("GATE FAIL: ambiguous identity: incoming "
                                "source key %r has kind %r outside the "
                                "named-type/function-signature kinds"
                                % (skey, skind))
            if (skey, key, e["role"]) in seen_inc_edges:
                raise GateError("GATE FAIL: duplicate edge record: "
                                "incoming (%s -> %s, role %s) appears more "
                                "than once" % (skey, key, e["role"]))
            seen_inc_edges.add((skey, key, e["role"]))
            inc_records.append((key, e))
            recovered_incoming[key] = recovered_incoming.get(key, 0) \
                + len(e["sites"])
            # named-type sources carry their outgoing facts in BOTH views
            # (dual view of the same edges); only function-signature
            # sources are carried exactly once, as incoming records, so
            # only those tally into the recovered outgoing sums
            if skind in FUNCTION_SIGNATURE_KINDS:
                recovered_outgoing[skey] = recovered_outgoing.get(skey, 0) \
                    + len(e["sites"])

    # per-record site-count reconciliation (status-aware)
    for key, rec in spine.items():
        status = rec["e02_join"]["status"]
        label = "ZSB-J02 neighborhoods[%s]" % key
        if status == "named_type_attached":
            if rec["e02_join"]["outgoing_site_count"] != \
                    recovered_outgoing.get(key, 0):
                raise GateError("GATE FAIL: per-record count drift: %s "
                                "declares outgoing_site_count %d but its "
                                "own outgoing lists carry %d site records"
                                % (label,
                                   rec["e02_join"]["outgoing_site_count"],
                                   recovered_outgoing.get(key, 0)))
            if rec["e02_join"]["incoming_site_count"] != \
                    recovered_incoming.get(key, 0):
                raise GateError("GATE FAIL: per-record count drift: %s "
                                "declares incoming_site_count %d but its "
                                "incoming lists carry %d site records"
                                % (label,
                                   rec["e02_join"]["incoming_site_count"],
                                   recovered_incoming.get(key, 0)))
        elif status == "function_signature_node_joined_not_attached":
            if rec["e02_join"]["outgoing_site_count"] != \
                    recovered_outgoing.get(key, 0):
                raise GateError("GATE FAIL: per-record count drift: "
                                "function-signature record %s declares "
                                "outgoing_site_count %d but %d site "
                                "records are sourced at it under "
                                "referenced types"
                                % (label,
                                   rec["e02_join"]["outgoing_site_count"],
                                   recovered_outgoing.get(key, 0)))
        else:
            if recovered_outgoing.get(key, 0) or \
                    recovered_incoming.get(key, 0):
                raise GateError("GATE FAIL: per-record count drift: "
                                "no_e02_node record %s carries edge site "
                                "records" % label)

    # dual-view byte-equality: every type->type outgoing record must have
    # its identical incoming twin under the referenced type
    inc_index = {(e["source_declaration_key"], tkey, e["role"]): e
                 for tkey, e in inc_records}
    for skey, e in out_records:
        twin = inc_index.get((skey, e["referenced_declaration_key"],
                              e["role"]))
        if twin is None or twin["site_count"] != e["site_count"] \
                or twin["sites"] != e["sites"]:
            raise GateError("GATE FAIL: dual-view drift: outgoing record "
                            "%s -> %s (role %s) has no byte-equal incoming "
                            "twin" % (skey, e["referenced_declaration_key"],
                                      e["role"]))

    # declared counts block == independent rebuild
    total_inc_tuples = sum(len(e["sites"]) for _t, e in inc_records)
    total_out_tuples = sum(len(e["sites"]) for _s, e in out_records)
    total_nx = sum(rec.get("non_xui_reference_count", 0)
                   for rec in spine.values())
    rebuilt_counts = {
        "function_signature_nodes_joined_not_attached": len(funcsig),
        "incoming_site_edges_carried": total_inc_tuples,
        "named_type_neighborhoods_attached": len(named_types),
        "non_xui_reference_facts": total_nx,
        "outgoing_site_edges_carried": total_out_tuples,
        "spine_declarations": len(spine),
        "spine_declarations_without_e02_node": len(absent),
    }
    for k, v in rebuilt_counts.items():
        if doc["counts"].get(k) != v:
            raise GateError("GATE FAIL: counts drift: ZSB-J02 declared "
                            "%s %r != rebuilt %d (silent drop or "
                            "duplication)" % (k, doc["counts"].get(k), v))
    # non_xui_reference_count presence model: func-sig records always
    # carry it; no_e02_node records never do
    for key, rec in spine.items():
        status = rec["e02_join"]["status"]
        if status == "function_signature_node_joined_not_attached" \
                and not isinstance(rec.get("non_xui_reference_count"), int):
            raise GateError("GATE FAIL: shape drift: function-signature "
                            "record %s lacks non_xui_reference_count" % key)
        if status == "no_e02_node" \
                and "non_xui_reference_count" in rec:
            raise GateError("GATE FAIL: shape drift: no_e02_node record "
                            "%s carries non_xui_reference_count" % key)
    return {"spine": spine, "named_types": named_types, "funcsig": funcsig,
            "absent": absent, "inc_records": inc_records,
            "out_records": out_records, "total_inc_tuples": total_inc_tuples,
            "total_out_tuples": total_out_tuples}


def rebuild_j02_unmatched(doc, j02):
    """Cross-file identity agreement: the J02 unmatched ledger must key
    exactly the function-signature and absent-counterpart spine sets, with
    agreeing per-record facts."""
    if doc.get("task_id") != "ZSB-J02" \
            or doc.get("generator") != "zcode_docs/tools/ZSB-J02":
        raise GateError("GATE FAIL: provenance drift: ZSB-J02 unmatched.json "
                        "task_id/generator mismatch")
    if doc.get("source_base_commit") != SOURCE_BASE:
        raise GateError("GATE FAIL: provenance drift: ZSB-J02 unmatched.json "
                        "source_base_commit %r is not the frozen source "
                        "base %s" % (doc.get("source_base_commit"),
                                     SOURCE_BASE))
    un = doc["unmatched"]
    fs_list = un["function_signature_nodes_not_attached"]
    ab_list = un["spine_declarations_without_e02_node"]
    fs_keys, ab_keys = set(), set()
    for item in fs_list:
        key = item.get("declaration_key")
        split_decl_key(key, "ZSB-J02 unmatched function-signature entry")
        if key in fs_keys:
            raise GateError("GATE FAIL: duplicate key in ZSB-J02 unmatched "
                            "function-signature ledger: %s" % key)
        fs_keys.add(key)
    for item in ab_list:
        key = item.get("declaration_key")
        split_decl_key(key, "ZSB-J02 unmatched absent-counterpart entry")
        if key in ab_keys:
            raise GateError("GATE FAIL: duplicate key in ZSB-J02 unmatched "
                            "absent-counterpart ledger: %s" % key)
        ab_keys.add(key)
    if fs_keys != j02["funcsig"]:
        raise GateError("GATE FAIL: cross-file identity drift: ZSB-J02 "
                        "unmatched function-signature keys disagree with "
                        "the type_neighborhoods spine statuses "
                        "(ledger-only: %d, spine-only: %d)"
                        % (len(fs_keys - j02["funcsig"]),
                           len(j02["funcsig"] - fs_keys)))
    if ab_keys != j02["absent"]:
        raise GateError("GATE FAIL: cross-file identity drift: ZSB-J02 "
                        "unmatched absent-counterpart keys disagree with "
                        "the type_neighborhoods spine statuses "
                        "(ledger-only: %d, spine-only: %d)"
                        % (len(ab_keys - j02["absent"]),
                           len(j02["absent"] - ab_keys)))
    for item in fs_list:
        key = item["declaration_key"]
        rec = j02["spine"][key]
        if item.get("outgoing_site_count") != \
                rec["e02_join"]["outgoing_site_count"] \
                or item.get("non_xui_reference_count") \
                != rec.get("non_xui_reference_count") \
                or item.get("carried_under") != key:
            raise GateError("GATE FAIL: cross-file fact drift: ledger entry "
                            "%s disagrees with its type_neighborhoods "
                            "record" % key)
    c = doc["counts"]
    rebuilt = {
        "e02_function_signature_nodes_without_spine_declaration":
            len(un["e02_function_signature_nodes_without_spine_declaration"]),
        "e02_named_type_nodes_without_spine_declaration":
            len(un["e02_named_type_nodes_without_spine_declaration"]),
        "function_signature_nodes_not_attached": len(fs_list),
        "non_xui_reference_sources_without_spine_declaration":
            len(un["non_xui_reference_sources_without_spine_declaration"]),
        "spine_declarations_without_e02_node": len(ab_list),
        "unmatched_items_total": len(fs_list) + len(ab_list)
        + len(un["e02_function_signature_nodes_without_spine_declaration"])
        + len(un["e02_named_type_nodes_without_spine_declaration"])
        + len(un["non_xui_reference_sources_without_spine_declaration"]),
    }
    for k, v in rebuilt.items():
        if c.get(k) != v:
            raise GateError("GATE FAIL: counts drift: ZSB-J02 unmatched "
                            "declared %s %r != rebuilt %d"
                            % (k, c.get(k), v))
    return fs_keys, ab_keys


# -------------------------------------------------------- the cross join ---

def validate_and_build(parsed):
    j01 = parsed[J01_PATH]
    j02doc = parsed[J02_PATH]
    j02un = parsed[J02_UNMATCHED_PATH]

    j01_hoods, j01_keys = rebuild_j01(j01)
    j02 = rebuild_j02(j02doc)
    rebuild_j02_unmatched(j02un, j02)

    j02_keys = set(j02["spine"])

    # canonical-position conflict scan: a same-4-field identity with a
    # different declaration position across the sides is a hard stop,
    # never a silent non-join
    j01_by4 = {}
    for key in j01_keys:
        pk, rv, nm, kd = split_decl_key(key, "J01 key")[:4]
        j01_by4.setdefault((pk, rv, nm, kd), []).append(key)
    j02_by4 = {}
    for key in j02_keys:
        pk, rv, nm, kd = split_decl_key(key, "J02 key")[:4]
        j02_by4.setdefault((pk, rv, nm, kd), []).append(key)
    for four, keys in j01_by4.items():
        if four in j02_by4 and set(keys) != set(j02_by4[four]):
            raise GateError("GATE FAIL: canonical-position conflict: "
                            "identity %r exists on both sides with "
                            "different declaration positions "
                            "(callable %r vs type-side %r)"
                            % (four, keys, j02_by4[four]))
    for four, keys in j02_by4.items():
        if four in j01_by4 and set(keys) != set(j01_by4[four]):
            raise GateError("GATE FAIL: canonical-position conflict: "
                            "identity %r exists on both sides with "
                            "different declaration positions "
                            "(callable %r vs type-side %r)"
                            % (four, j01_by4[four], keys))

    # exact-key join with full field agreement
    joined = j01_keys & j02_keys
    for key in sorted(joined):
        c1 = j01_hoods[key]["canonical"]
        c2 = j02["spine"][key]["canonical"]
        p1, p2 = c1["position"], c2["position"]
        if (c1["kind"], c1["name"], c1["package_path"], c1["receiver"],
                p1["file"], p1["line"], p1["column"]) != \
           (c2["kind"], c2["name"], c2["package_path"], c2["receiver"],
                p2["file"], p2["line"], p2["column"]):
            raise GateError("GATE FAIL: identity disagreement: joined key "
                            "%s has disagreeing canonical blocks" % key)
        if c2["kind"] not in FUNCTION_SIGNATURE_KINDS:
            raise GateError("GATE FAIL: join-kind drift: key %s joined a "
                            "callable to a non-function-signature record "
                            "(kind %r)" % (key, c2["kind"]))
    j01_only = j01_keys - joined
    j02_only = j02_keys - joined
    if len(joined) + len(j01_only) != len(j01_keys) \
            or len(joined) + len(j02_only) != len(j02_keys):
        raise GateError("GATE FAIL: accounting drift: joined + unmatched "
                        "!= totals")

    # cross edges: incoming records under named types whose source is an
    # exactly-joined callable are carried verbatim into BOTH views
    callable_to_types = {key: [] for key in joined}
    type_to_callables = {key: [] for key in j02["named_types"]}
    type_type_edges = []
    edge_tuples_c2t = set()
    edge_tuples_t2c = set()
    carried_records = 0
    carried_site_tuples = 0
    for tkey, e in j02["inc_records"]:
        skey = e["source_declaration_key"]
        skind = split_decl_key(skey, "incoming source key")[3]
        if skey in joined:
            c2t_entry = {
                "referenced_declaration_key": tkey,
                "role": e["role"],
                "site_count": e["site_count"],
                "sites": e["sites"],
            }
            t2c_entry = {
                "source_declaration_key": skey,
                "role": e["role"],
                "site_count": e["site_count"],
                "sites": e["sites"],
            }
            callable_to_types[skey].append(c2t_entry)
            type_to_callables[tkey].append(t2c_entry)
            carried_records += 1
            carried_site_tuples += e["site_count"]
            for s in e["sites"]:
                edge_tuples_c2t.add((skey, tkey, e["role"],
                                     s["file"], s["line"], s["column"]))
                edge_tuples_t2c.add((skey, tkey, e["role"],
                                     s["file"], s["line"], s["column"]))
        else:
            if skind not in NAMED_TYPE_KINDS:
                raise GateError("GATE FAIL: ambiguous identity: incoming "
                                "source %s (kind %r) is neither an "
                                "exactly-joined callable nor a named type"
                                % (skey, skind))
            type_type_edges.append({
                "source_declaration_key": skey,
                "referenced_declaration_key": tkey,
                "role": e["role"],
                "site_count": e["site_count"],
                "sites": e["sites"],
            })
    if edge_tuples_c2t != edge_tuples_t2c:
        raise GateError("GATE FAIL: inversion drift: the callable_to_types "
                        "and type_to_callables views rebuild to different "
                        "edge sets")

    for key in callable_to_types:
        callable_to_types[key].sort(
            key=lambda x: (x["referenced_declaration_key"], x["role"],
                           site_sort_key(x["sites"])))
    for key in type_to_callables:
        type_to_callables[key].sort(
            key=lambda x: (x["source_declaration_key"], x["role"],
                           site_sort_key(x["sites"])))
    type_type_edges.sort(
        key=lambda x: (x["source_declaration_key"],
                       x["referenced_declaration_key"], x["role"],
                       site_sort_key(x["sites"])))

    callables_with_type_references = \
        sum(1 for v in callable_to_types.values() if v)
    types_with_callable_references = \
        sum(1 for v in type_to_callables.values() if v)

    # accounting: every callable-sourced record carried exactly once/view
    if carried_records != sum(len(v) for v in callable_to_types.values()) \
            or carried_records != sum(len(v)
                                      for v in type_to_callables.values()):
        raise GateError("GATE FAIL: accounting drift: carried record counts "
                        "disagree between the two views")
    if carried_site_tuples != sum(x["site_count"] for v in
                                  callable_to_types.values() for x in v) \
            or carried_site_tuples != sum(x["site_count"] for v in
                                          type_to_callables.values()
                                          for x in v):
        raise GateError("GATE FAIL: accounting drift: carried site counts "
                        "disagree between the two views")
    expected_callable_sourced = [1 for tkey, e in j02["inc_records"]
                                 if e["source_declaration_key"] in joined]
    if carried_records != len(expected_callable_sourced):
        raise GateError("GATE FAIL: accounting drift: carried records != "
                        "callable-sourced incoming records")
    if len(type_type_edges) + carried_records != len(j02["inc_records"]):
        raise GateError("GATE FAIL: accounting drift: type-to-type + "
                        "carried != total incoming records")
    tt_site_tuples = sum(x["site_count"] for x in type_type_edges)
    if tt_site_tuples + carried_site_tuples != j02["total_inc_tuples"]:
        raise GateError("GATE FAIL: accounting drift: type-to-type + "
                        "carried site tuples != total incoming tuples")

    # ------------------------------------------------ unmatched assembly
    reason_named = "named_type_kind_never_a_callable_kind"
    reason_absent = "non_callable_declaration_without_e02_node"
    reason_funcsig = "function_signature_without_callable_counterpart"
    j02_only_records = []
    for key in sorted(j02_only):
        rec = j02["spine"][key]
        c = rec["canonical"]
        status = rec["e02_join"]["status"]
        if status == "named_type_attached":
            reason = reason_named
        elif status == "no_e02_node":
            reason = reason_absent
        else:
            reason = reason_funcsig
        j02_only_records.append({
            "declaration_key": key,
            "package_path": c["package_path"],
            "receiver": c["receiver"],
            "name": c["name"],
            "kind": c["kind"],
            "declaration_file": c["position"]["file"],
            "declaration_line": c["position"]["line"],
            "declaration_column": c["position"]["column"],
            "j02_e02_join_status": status,
            "j02_non_xui_reference_count":
                rec.get("non_xui_reference_count", 0),
            "reason": reason,
        })
    j01_only_records = []
    for key in sorted(j01_only):
        c = j01_hoods[key]["canonical"]
        j01_only_records.append({
            "declaration_key": key,
            "package_path": c["package_path"],
            "receiver": c["receiver"],
            "name": c["name"],
            "kind": c["kind"],
            "declaration_file": c["position"]["file"],
            "declaration_line": c["position"]["line"],
            "declaration_column": c["position"]["column"],
            "reason": "no_j02_record_at_this_exact_identity",
        })
    unmatched_by_reason = {
        reason_named: sum(1 for r in j02_only_records
                          if r["reason"] == reason_named),
        reason_absent: sum(1 for r in j02_only_records
                           if r["reason"] == reason_absent),
        reason_funcsig: sum(1 for r in j02_only_records
                            if r["reason"] == reason_funcsig),
        "no_j02_record_at_this_exact_identity": len(j01_only_records),
        "type_to_type_edge_out_of_callable_join_by_kind":
            len(type_type_edges),
    }

    unmatched = {
        "unmatched": {
            "callables_without_j02_record": {
                "count": len(j01_only_records),
                "rule": ("any ZSB-J01 callable identity with no ZSB-J02 "
                         "record at the exact same "
                         "package|receiver|name|kind|position key; a "
                         "same-4-field identity with a different position "
                         "is a hard canonical-position-conflict stop, "
                         "never a silent non-join; preserved verbatim with "
                         "the callable identity, never a name-only join"),
                "records": j01_only_records,
            },
            "j02_records_without_callable_counterpart": {
                "count": len(j02_only_records),
                "rule": ("every ZSB-J02 spine record that is not the exact "
                         "identity of a ZSB-J01 callable, each with an "
                         "explicit machine-readable reason; named types "
                         "can never join a callable because kind is part "
                         "of the join identity, and non-callable "
                         "declarations (const/var, no E02 node) are "
                         "outside the callable universe by construction"),
                "records": j02_only_records,
            },
            "type_to_type_edges_out_of_callable_join": {
                "count": len(type_type_edges),
                "rule": ("incoming type-reference records under named "
                         "types whose source is another named type: "
                         "outside the callable cross-join by kind, "
                         "preserved verbatim exactly once with both "
                         "endpoint keys; never dropped, never guessed, "
                         "and NOT re-attached transitively"),
                "records": type_type_edges,
            },
        },
        "counts": dict(unmatched_by_reason,
                       unmatched_identity_items_total=len(j01_only_records)
                       + len(j02_only_records),
                       unmatched_edge_records_total=len(type_type_edges)),
        "identity_model": IDENTITY_MODEL,
        "inputs": input_meta_entries(parsed),
        "mailbox_base_commit": MAILBOX_BASE,
        "source_base_commit": SOURCE_BASE,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "runtime": RUNTIME,
        "scope_note": SCOPE_NOTE,
        "determinism": DETERMINISM,
    }

    # ------------------------------------------------ view artifacts
    callable_to_types_doc = {}
    for key in sorted(joined):
        rec_j02 = j02["spine"][key]
        entries = callable_to_types[key]
        callable_to_types_doc[key] = {
            "canonical": j01_hoods[key]["canonical"],
            "j01_neighborhood_facts": (
                "zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json"
                "#callable_neighborhoods[%s]" % key),
            "j02_function_signature_node": {
                "e02_join": rec_j02["e02_join"],
                "i02_dossier_facts": rec_j02["i02_dossier_facts"],
                "non_xui_reference_count":
                    rec_j02["non_xui_reference_count"],
            },
            "outgoing_type_references": entries,
            "outgoing_site_count": sum(x["site_count"] for x in entries),
        }
    type_to_callables_doc = {}
    for key in sorted(j02["named_types"]):
        rec_j02 = j02["spine"][key]
        entries = type_to_callables[key]
        type_to_callables_doc[key] = {
            "canonical": rec_j02["canonical"],
            "j02_neighborhood_facts": (
                "zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"
                "#neighborhoods[%s]" % key),
            "callable_references": entries,
            "callable_site_count": sum(x["site_count"] for x in entries),
        }

    c2t_counts = {
        "joined_callables_keyed": len(joined),
        "callables_with_outgoing_type_references":
            callables_with_type_references,
        "outgoing_type_reference_records": carried_records,
        "outgoing_type_site_records": carried_site_tuples,
        "roles_carried": sorted({x["role"] for v in
                                 callable_to_types.values()
                                 for x in v}),
    }
    t2c_counts = {
        "named_types_keyed": len(j02["named_types"]),
        "named_types_with_callable_references":
            types_with_callable_references,
        "callable_reference_records": carried_records,
        "callable_site_records": carried_site_tuples,
        "roles_carried": sorted({x["role"] for v in
                                 type_to_callables.values() for x in v}),
    }

    join_reconciliation = {
        "callable_side": {
            "zsb_j01_callables": len(j01_keys),
            "joined_to_j02_record": len(joined),
            "without_j02_record": len(j01_only),
        },
        "type_side": {
            "zsb_j02_spine_records": len(j02_keys),
            "joined_to_callable": len(joined),
            "without_callable_counterpart": len(j02_only),
            "by_reason": {
                reason_named: unmatched_by_reason[reason_named],
                reason_absent: unmatched_by_reason[reason_absent],
                reason_funcsig: unmatched_by_reason[reason_funcsig],
            },
        },
        "cross_edges": {
            "callable_sourced_incoming_records_carried": carried_records,
            "callable_sourced_site_tuples_carried": carried_site_tuples,
            "distinct_callables_with_references":
                callables_with_type_references,
            "distinct_named_types_referenced_by_callables":
                types_with_callable_references,
            "roles_carried": c2t_counts["roles_carried"],
            "inversion_proof": ("callable_to_types and type_to_callables "
                                "rebuild to the identical (callable, type, "
                                "role, site) edge set; every record carried "
                                "exactly once per view"),
        },
        "out_of_scope_edges": {
            "type_to_type_incoming_records": len(type_type_edges),
            "type_to_type_site_tuples": tt_site_tuples,
            "rule": ("named-type sources are outside the callable "
                     "cross-join by kind; preserved verbatim in "
                     "unmatched.json, never dropped"),
        },
        "j02_edge_totals": {
            "incoming_site_tuples_total": j02["total_inc_tuples"],
            "outgoing_site_tuples_total": j02["total_out_tuples"],
            "incoming_records_total": len(j02["inc_records"]),
        },
    }

    return {
        "callable_to_types": callable_to_types_doc,
        "type_to_callables": type_to_callables_doc,
        "unmatched": unmatched,
        "join_reconciliation": join_reconciliation,
        "c2t_counts": c2t_counts,
        "t2c_counts": t2c_counts,
    }


def input_meta_entries(parsed=None):
    entries = []
    producers = {
        J01_PATH: "zcode_docs/tools/ZSB-J01",
        J02_PATH: "zcode_docs/tools/ZSB-J02",
        J02_UNMATCHED_PATH: "zcode_docs/tools/ZSB-J02",
    }
    for task, path, pin in INPUT_PINS:
        entry = {
            "task_id": task,
            "artifact_path": path,
            "artifact_sha256": pin,
            "producer_generator": producers[path],
        }
        if parsed is not None:
            doc = parsed[path]
            if path == J01_PATH:
                entry["producer_source_base_commit"] = \
                    doc["meta"]["source_base_commit"]
                entry["producer_mailbox_base_commit"] = \
                    doc["meta"]["mailbox_base_commit"]
            else:
                entry["producer_source_base_commit"] = \
                    doc["source_base_commit"]
                entry["producer_mailbox_base_commit"] = \
                    doc["mailbox_base_commit"]
        entries.append(entry)
    return entries


def dump(obj):
    return (json.dumps(obj, sort_keys=True, indent=2, ensure_ascii=False)
            + "\n").encode("utf-8")


def write_outputs(out_dir, parsed, built):
    import os
    os.makedirs(out_dir, exist_ok=True)
    common = {
        "identity_model": IDENTITY_MODEL,
        "inputs": input_meta_entries(parsed),
        "mailbox_base_commit": MAILBOX_BASE,
        "source_base_commit": SOURCE_BASE,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "runtime": RUNTIME,
        "scope_note": SCOPE_NOTE,
        "determinism": DETERMINISM,
    }
    c2t = dict(common)
    c2t["callable_to_types"] = built["callable_to_types"]
    c2t["counts"] = built["c2t_counts"]
    t2c = dict(common)
    t2c["type_to_callables"] = built["type_to_callables"]
    t2c["counts"] = built["t2c_counts"]
    summary = dict(common)
    summary["join_reconciliation"] = built["join_reconciliation"]
    with open(out_dir + "/callable_to_types.json", "wb") as f:
        f.write(dump(c2t))
    with open(out_dir + "/type_to_callables.json", "wb") as f:
        f.write(dump(t2c))
    with open(out_dir + "/unmatched.json", "wb") as f:
        f.write(dump(built["unmatched"]))
    with open(out_dir + "/summary.json", "wb") as f:
        f.write(dump(summary))


def main(argv=None):
    ap = argparse.ArgumentParser(
        description="ZSB-K01 callable<->type-signature cross-neighborhood "
                    "join over accepted ZSB-J01/ZSB-J02 evidence")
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
