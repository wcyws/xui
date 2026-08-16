#!/usr/bin/env python3
"""ZSB-J02 build: exact type-dependency evidence neighborhood join.

Attaches the accepted exact Go named-type dependency graph (ZSB-E02) to the
ZSB-I02 declaration dossier spine, so each declaration can be navigated with
its direct incoming/outgoing type-reference facts:

  * the spine is the ZSB-I02 type_dossiers.json key universe (ZSB-G01
    canonical declaration keys, rebuilt from each dossier's own canonical
    block and byte-compared before any join);
  * every ZSB-E02 node key is rebuilt from its own identity block with the
    same convention and joins the spine by exact key equality only;
  * ONLY E02 named-type nodes (kind in the E02 recorded named-type kind set:
    alias, basic, interface, signature, struct, map, slice, array, pointer,
    chan) are attached as neighborhoods with their outgoing/incoming
    type-reference facts (roles and sites verbatim, never rewritten);
  * function-signature nodes (kind func/method) join the spine but are never
    attached as neighborhoods; each stays explicit in unmatched.json and its
    outgoing references are carried verbatim exactly once, as source
    endpoints under the referenced named types' incoming lists;
  * non-XUI type-reference facts are never edges: they are carried verbatim
    in non_xui_references.json grouped under their joined source
    declaration key;
  * spine declarations with no E02 node (const/var dossiers, the test-file
    interface) and any E02 node with no spine declaration stay explicit as
    absent counterparts in unmatched.json.

Navigation lookup only. No transitive closure, no interface-satisfaction
inference, no layering/ownership/compatibility/cycle/API judgment; edges are
copied verbatim from the two E02 views after proving them identical.

Gates (each exits 1 and writes no output on failure):
  * input drift      -- every input blob must hash to its frozen pin;
  * scope compat     -- the E02 producer source base must be an ancestor of
                        the frozen read-only source base with a docs-only
                        intervening diff (recomputed from the repository,
                        never trusted from the Issue text);
  * producer counts  -- every recorded count field must equal the parsed
                        content size (scope drift otherwise);
  * duplicate key    -- inputs parse with a duplicate-key-rejecting hook and
                        no E02 list may carry one identity key twice;
  * key reconstruction-- every spine key must equal the key rebuilt from its
                        own canonical block;
  * identity agreement-- a spine key and the E02 node joining it must agree
                        on kind/name/package_path/receiver/position
                        (canonical-position conflict);
  * missing endpoint -- every edge endpoint (source or referenced type)
                        must rebuild to a key in the E02 node universe;
  * site/role sanity -- site_count must equal len(sites) and every role must
                        be in the E02 recorded role vocabulary;
  * inversion        -- the forward view (type_to_referenced) and the
                        reverse view (referenced_to_type) must yield the
                        identical (source, target, role, site) edge set;
  * node accounting  -- nodes.json outgoing_site_count must equal the
                        forward-view site sum per node;
  * non-XUI accounting-- items must be unique, count-checked and sourced at
                        E02 nodes;
  * accounting       -- every spine key, node, edge and non-XUI fact is
                        attached or explicitly unmatched exactly once.

Determinism: outputs depend only on the frozen input bytes (plus the frozen
commit pair history read by the scope gate); all object keys sorted, arrays
sorted by exact identity keys, indent 2, trailing newline; no timestamps,
host paths, environment data or runtime versions; two fresh runs are
byte-identical.

Usage:
  build.py --repo <repo-root> --mailbox <commit> --out-dir <dir>
Inputs are read as git blobs of <commit>; never from a mutable working tree.
"""

import argparse
import copy
import hashlib
import json
import subprocess
import sys

TASK_ID = "ZSB-J02"
GENERATOR = "zcode_docs/tools/ZSB-J02"
MAILBOX_BASE = "f1bb635d31e3da06173821511014686e59c4bbea"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
PRODUCER_SOURCE_BASE = "772d0bb93401e62d52b9eaa272c89b810f413de6"

I02_PATH = "zcode_docs/artifacts/ZSB-I02/type_dossiers.json"
E02_NODES_PATH = "zcode_docs/artifacts/ZSB-E02/nodes.json"
E02_FWD_PATH = "zcode_docs/artifacts/ZSB-E02/type_to_referenced.json"
E02_REV_PATH = "zcode_docs/artifacts/ZSB-E02/referenced_to_type.json"
E02_NX_PATH = "zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json"

INPUT_PINS = [
    # (task_id, artifact_path, sha256) -- issue #567 frozen pins
    ("ZSB-I02", I02_PATH,
     "4bf941b11ba52aeffd850c431d2a059741e9138aa8bd36da1a7deee612ef9622"),
    ("ZSB-E02", E02_NODES_PATH,
     "c4686ad0dcabc9816b66f76709421a68adedc50074e6253f0b233281edc51720"),
    ("ZSB-E02", E02_FWD_PATH,
     "3b3ba95fe7b60ea235818ab32dc5f4f655445349f4b3431fd5881832533116a3"),
    ("ZSB-E02", E02_REV_PATH,
     "e1c4f7a0fde684e8af3f5d0c204c284bc6accbe664f5e92c1acad894f2b401e0"),
    ("ZSB-E02", E02_NX_PATH,
     "5076cfa3c0b5045c0a69455878949e6ca671f0c1da5c0c3f7e6eb1d447e9fe09"),
]

# E02 producer-recorded node model (zcode_docs/artifacts/ZSB-E02
# summary.json#meta.node_model/node_key, frozen vocabulary; the builder
# never reads that file, the constants are pinned here):
NAMED_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct",
                    "map", "slice", "array", "pointer", "chan")
FUNCTION_SIGNATURE_KINDS = ("func", "method")
# E02 producer-recorded role vocabulary (summary.json#meta.role_model)
ROLE_VOCABULARY = ("constraint", "element", "embedded", "field", "key",
                   "parameter", "receiver", "result", "underlying")

DETERMINISM = ("output depends only on the frozen input bytes: JSON with all "
               "object keys sorted, arrays sorted by exact identity keys "
               "(canonical declaration key, edge counterpart key + role, "
               "site key), indent 2, trailing newline; no timestamps, host "
               "paths, environment data or runtime versions; two fresh runs "
               "are byte-identical")
RUNTIME = "python3 stdlib only (pure join; no Go compilation)"
SCOPE_NOTE = ("navigation lookup only: which direct incoming/outgoing "
              "type-reference facts the frozen ZSB-E02 graph records for "
              "each ZSB-I02 declaration key, with roles and sites verbatim; "
              "no transitive closure, no interface-satisfaction inference, "
              "no layering, ownership, compatibility, cycle or API judgment "
              "is drawn")
SOURCE_BASE_ROLE = ("read-only source base for ZSB-J02 source checks "
                    "(issue #567 frozen contract); the ZSB-E02 producer "
                    "pinned source base " + PRODUCER_SOURCE_BASE + " is "
                    "recomputed at build time to be an ancestor of this "
                    "commit with a docs-only intervening diff, so every "
                    "production Go source byte E02 walked is identical at "
                    "both commits and every recorded position resolves here")

IDENTITY_MODEL = {
    "declaration_key": ("ZSB-G01 canonical convention "
                        "package_path|receiver|name|kind|file:line:column; "
                        "every ZSB-I02 spine key is rebuilt from its own "
                        "canonical block and every ZSB-E02 node key is "
                        "rebuilt from its own identity block with the same "
                        "convention before any join"),
    "join_rule": ("exact rebuilt-key equality only, plus exact agreement of "
                  "kind, name, package_path, receiver and position between "
                  "the spine canonical block and the joining E02 node; "
                  "name-only, package-only or fuzzy joins never happen"),
    "spine": ("every ZSB-I02 dossier key is a neighborhood entry (836 "
              "keys); no kind subset is selected and no product semantics "
              "are guessed"),
    "attachment_rule": ("only E02 named-type nodes (kind in the E02 "
                        "recorded named-type kind set) are attached as "
                        "neighborhoods carrying outgoing and incoming "
                        "type-reference facts; E02 function-signature nodes "
                        "(kind func/method) join the spine but are never "
                        "attached as neighborhoods"),
    "edge_placement": ("each edge is the verbatim (role, site_count, sites) "
                       "record from the frozen E02 views: named-type-source "
                       "edges are carried in both views (outgoing under the "
                       "source neighborhood and incoming under the target "
                       "neighborhood, proven byte-equal), function-"
                       "signature-source edges are carried exactly once, as "
                       "incoming records under the target neighborhood, "
                       "with the source side explicit in unmatched.json"),
    "non_xui_placement": ("non-XUI type references are facts, never edges; "
                          "each item is carried verbatim exactly once, "
                          "grouped under its joined source declaration key "
                          "in non_xui_references.json"),
    "guessed_joins": "none",
    "duplicate_key": ("hard stop: a duplicate key inside any input object "
                      "namespace (JSON parse rejects it), a duplicate "
                      "identity key across E02 node-list entries, or a "
                      "duplicate verbatim item in the non-XUI list; exit 1, "
                      "no output"),
    "identity_disagreement": ("hard stop: a spine key and the E02 node "
                              "joining it disagree on kind, name, "
                              "package_path, receiver or position "
                              "(canonical-position conflict); exit 1, no "
                              "output"),
    "missing_endpoint": ("hard stop: an edge endpoint (source or referenced "
                         "type) whose rebuilt key is not in the E02 node "
                         "universe, or a non-XUI item whose source is not "
                         "an E02 node; exit 1, no output"),
    "explicit_non_joins": ("function-signature nodes (never attached as "
                           "neighborhoods), spine declarations with no E02 "
                           "node, E02 nodes with no spine declaration and "
                           "non-XUI sources with no spine declaration are "
                           "preserved explicitly with verbatim evidence; "
                           "never guessed, never dropped"),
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


def node_key(block, label):
    """Rebuild the canonical declaration key from an E02 identity block."""
    if not isinstance(block, dict):
        raise GateError("GATE FAIL: %s identity block is not an object: %r"
                        % (label, block))
    for field in ("package_path", "receiver", "name", "kind",
                  "file", "line", "column"):
        if field not in block:
            raise GateError("GATE FAIL: %s identity block lacks field %r: %r"
                            % (label, field, sorted(block)))
    for field in ("line", "column"):
        v = block[field]
        if not isinstance(v, int) or isinstance(v, bool):
            raise GateError("GATE FAIL: %s identity block field %r is not an "
                            "integer: %r" % (label, field, v))
    return "%s|%s|%s|%s|%s:%d:%d" % (block["package_path"], block["receiver"],
                                     block["name"], block["kind"],
                                     block["file"], block["line"],
                                     block["column"])


def spine_key(canonical, label):
    """Rebuild the spine key from a ZSB-I02 canonical block."""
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
                                     pos["file"], pos["line"], pos["column"])


def site_key(site):
    return "%s:%d:%d" % (site["file"], site["line"], site["column"])


def check_site(site, label):
    if not (isinstance(site, dict) and set(site) == {"file", "line", "column"}
            and isinstance(site["file"], str)
            and isinstance(site["line"], int)
            and not isinstance(site["line"], bool)
            and isinstance(site["column"], int)
            and not isinstance(site["column"], bool)):
        raise GateError("GATE FAIL: %s site is malformed: %r" % (label, site))


# --------------------------------------------------------------- loading ----

def git(repo, *args):
    try:
        return subprocess.check_output(["git", "-C", repo] + list(args),
                                       stderr=subprocess.STDOUT)
    except subprocess.CalledProcessError as exc:
        raise GateError("GATE FAIL: git %s failed in %s: %s"
                        % (" ".join(args[:2]), repo,
                           exc.output.decode(errors="replace").strip()))


def read_blob(repo, mailbox, path):
    return git(repo, "cat-file", "blob", "%s:%s" % (mailbox, path))


def scope_compat_gate(repo, producer_base=PRODUCER_SOURCE_BASE,
                      source_base=SOURCE_BASE):
    """Recompute the producer-base ancestor + docs-only intervening diff.

    The Issue text claims this; the gate recomputes it from the repository
    so the claim is proven, not trusted. Any product-code, schema, tooling
    or artifact path in the intervening diff is scope drift.
    """
    rc = subprocess.call(["git", "-C", repo, "merge-base", "--is-ancestor",
                          producer_base, source_base],
                         stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    if rc != 0:
        raise GateError("GATE FAIL: scope drift: producer source base %s is "
                        "not an ancestor of the frozen source base %s"
                        % (producer_base, source_base))
    out = git(repo, "diff", "--name-only", producer_base, source_base)
    paths = sorted(p for p in out.decode("utf-8").split("\n") if p)
    stray = [p for p in paths
             if not (p.startswith("docs/") or p == "docs")]
    if stray:
        raise GateError("GATE FAIL: scope drift: intervening diff %s..%s is "
                        "not docs-only (offending paths: %s)"
                        % (producer_base, source_base, stray[:5]))
    return paths


def load_pinned_inputs(repo, mailbox):
    """Read the five frozen inputs as mailbox-commit blobs and pin sha256."""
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


def _pos_tuple(block):
    return (block["file"], block["line"], block["column"])


# ----------------------------------------------------------------- build ----

def validate_and_build(parsed, intervening_paths):
    """Validate every gate and build the four output documents."""
    i02 = parsed[I02_PATH]
    e_nodes = parsed[E02_NODES_PATH]
    e_fwd = parsed[E02_FWD_PATH]
    e_rev = parsed[E02_REV_PATH]
    e_nx = parsed[E02_NX_PATH]

    dossiers = i02["dossiers"]

    # ---- gate: E02 producer self-consistency (identical provenance) ------
    provenances = [e_nodes["provenance"], e_fwd["provenance"],
                   e_rev["provenance"], e_nx["provenance"]]
    if not all(p == provenances[0] for p in provenances[1:]):
        raise GateError("GATE FAIL: scope drift: the ZSB-E02 inputs disagree "
                        "on their own provenance blocks")
    prov = provenances[0]
    if prov.get("task_id") != "ZSB-E02" or \
            prov.get("source_base_commit") != PRODUCER_SOURCE_BASE:
        raise GateError("GATE FAIL: scope drift: ZSB-E02 provenance is %r"
                        % {"task_id": prov.get("task_id"),
                           "source_base_commit": prov.get("source_base_commit")})

    # ---- gate: producer-recorded counts equal parsed sizes (scope drift) --
    count_checks = [
        (E02_NODES_PATH, e_nodes.get("node_count"), len(e_nodes["nodes"]),
         "node_count"),
        (E02_FWD_PATH, e_fwd.get("node_count"), len(e_fwd["nodes"]),
         "node_count"),
        (E02_REV_PATH, e_rev.get("referenced_type_count"),
         len(e_rev["types"]), "referenced_type_count"),
        (E02_NX_PATH, e_nx.get("reference_count"), len(e_nx["items"]),
         "reference_count"),
    ]
    for path, recorded, actual, field in count_checks:
        if recorded != actual:
            raise GateError("GATE FAIL: scope drift: %s records %s=%r but "
                            "parses to %d entries" % (path, field, recorded,
                                                      actual))

    # ---- gate: spine keys rebuild exactly from their canonical blocks ----
    spine_keys = set()
    for key, rec in dossiers.items():
        rebuilt = spine_key(rec["canonical"], "ZSB-I02 dossier %r" % key)
        if rebuilt != key:
            raise GateError("GATE FAIL: key reconstruction mismatch for "
                            "ZSB-I02 dossier: recorded %r, rebuilt from "
                            "canonical %r" % (key, rebuilt))
        spine_keys.add(key)
    if len(spine_keys) != len(dossiers):
        raise GateError("GATE FAIL: ZSB-I02 dossier keys are not unique "
                        "(duplicate spine key)")

    # ---- gate: E02 node universe rebuilds; no duplicate identity key -----
    node_blocks = {}          # node key -> identity block (for agreement)
    node_outgoing = {}        # node key -> nodes.json outgoing_site_count
    for idx, entry in enumerate(e_nodes["nodes"]):
        block = entry["node"]
        k = node_key(block, "ZSB-E02 nodes[%d]" % idx)
        if k in node_blocks:
            raise GateError("GATE FAIL: duplicate node key %r across ZSB-E02 "
                            "nodes entries" % k)
        if not isinstance(entry.get("outgoing_site_count"), int) or \
                isinstance(entry.get("outgoing_site_count"), bool):
            raise GateError("GATE FAIL: ZSB-E02 node %r has a malformed "
                            "outgoing_site_count" % k)
        node_blocks[k] = block
        node_outgoing[k] = entry["outgoing_site_count"]
    node_universe = set(node_blocks)

    # ---- build the forward edge view (type_to_referenced) ----------------
    fwd_edges = set()                     # (src, dst, role, site)
    fwd_outgoing = {}                     # node key -> [(dst key, role, rec)]
    fwd_seen_nodes = set()
    for idx, entry in enumerate(e_fwd["nodes"]):
        sk = node_key(entry["node"], "ZSB-E02 type_to_referenced[%d]" % idx)
        if sk in fwd_seen_nodes:
            raise GateError("GATE FAIL: duplicate node key %r across ZSB-E02 "
                            "type_to_referenced entries" % sk)
        fwd_seen_nodes.add(sk)
        if sk not in node_universe:
            raise GateError("GATE FAIL: missing endpoint: forward-view node "
                            "%r is not in the ZSB-E02 node universe" % sk)
        rows = []
        for ridx, ref in enumerate(entry["referenced"]):
            tk = node_key(ref["type"], "ZSB-E02 type_to_referenced[%d]."
                          "referenced[%d]" % (idx, ridx))
            if tk not in node_universe:
                raise GateError("GATE FAIL: missing endpoint: referenced "
                                "type %r (from %r) is not in the ZSB-E02 "
                                "node universe" % (tk, sk))
            if ref["role"] not in ROLE_VOCABULARY:
                raise GateError("GATE FAIL: role drift: forward-view edge "
                                "%r -> %r carries role %r outside the E02 "
                                "recorded vocabulary" % (sk, tk, ref["role"]))
            if ref["site_count"] != len(ref["sites"]):
                raise GateError("GATE FAIL: site accounting: forward-view "
                                "edge %r -> %r records site_count=%r but %d "
                                "sites" % (sk, tk, ref["site_count"],
                                           len(ref["sites"])))
            for site in ref["sites"]:
                check_site(site, "forward-view edge %r -> %r" % (sk, tk))
                edge = (sk, tk, ref["role"], site_key(site))
                if edge in fwd_edges:
                    raise GateError("GATE FAIL: duplicate edge %r in the "
                                    "forward view" % (edge,))
                fwd_edges.add(edge)
            rows.append((tk, ref["role"], site_key(ref["sites"][0]),
                         copy.deepcopy(ref)))
        rows.sort(key=lambda row: (row[0], row[1], row[2]))
        fwd_outgoing[sk] = rows
    if fwd_seen_nodes != set(fwd_outgoing):
        raise GateError("GATE FAIL: forward-view node indexing mismatch")

    # ---- build the reverse edge view (referenced_to_type) ----------------
    rev_edges = set()
    rev_incoming = {}                     # type key -> [(src key, role, rec)]
    rev_seen_types = set()
    for idx, entry in enumerate(e_rev["types"]):
        tk = node_key(entry["type"], "ZSB-E02 referenced_to_type[%d]" % idx)
        if tk in rev_seen_types:
            raise GateError("GATE FAIL: duplicate type key %r across ZSB-E02 "
                            "referenced_to_type entries" % tk)
        rev_seen_types.add(tk)
        if tk not in node_universe:
            raise GateError("GATE FAIL: missing endpoint: reverse-view type "
                            "%r is not in the ZSB-E02 node universe" % tk)
        rows = []
        for ridx, src in enumerate(entry["referenced_by"]):
            sk = node_key(src["source"], "ZSB-E02 referenced_to_type[%d]."
                          "referenced_by[%d]" % (idx, ridx))
            if sk not in node_universe:
                raise GateError("GATE FAIL: missing endpoint: referencing "
                                "source %r (into %r) is not in the ZSB-E02 "
                                "node universe" % (sk, tk))
            if src["role"] not in ROLE_VOCABULARY:
                raise GateError("GATE FAIL: role drift: reverse-view edge "
                                "%r -> %r carries role %r outside the E02 "
                                "recorded vocabulary" % (sk, tk, src["role"]))
            if src["site_count"] != len(src["sites"]):
                raise GateError("GATE FAIL: site accounting: reverse-view "
                                "edge %r -> %r records site_count=%r but %d "
                                "sites" % (sk, tk, src["site_count"],
                                           len(src["sites"])))
            for site in src["sites"]:
                check_site(site, "reverse-view edge %r -> %r" % (sk, tk))
                edge = (sk, tk, src["role"], site_key(site))
                if edge in rev_edges:
                    raise GateError("GATE FAIL: duplicate edge %r in the "
                                    "reverse view" % (edge,))
                rev_edges.add(edge)
            rows.append((sk, src["role"], site_key(src["sites"][0]),
                         copy.deepcopy(src)))
        rows.sort(key=lambda row: (row[0], row[1], row[2]))
        rev_incoming[tk] = rows

    # ---- gate: forward and reverse views are the identical edge set ------
    if fwd_edges != rev_edges:
        fwd_only = sorted(fwd_edges - rev_edges)[:3]
        rev_only = sorted(rev_edges - fwd_edges)[:3]
        raise GateError("GATE FAIL: edge inversion disagreement: forward "
                        "view has %d edges, reverse view %d; forward-only "
                        "%s, reverse-only %s"
                        % (len(fwd_edges), len(rev_edges), fwd_only, rev_only))

    # ---- gate: nodes.json outgoing_site_count equals the forward sum -----
    fwd_site_sum = {}
    for sk, rows in fwd_outgoing.items():
        fwd_site_sum[sk] = sum(row[3]["site_count"] for row in rows)
    for k, recorded in node_outgoing.items():
        if fwd_site_sum.get(k, 0) != recorded:
            raise GateError("GATE FAIL: node accounting: nodes.json records "
                            "outgoing_site_count=%r for %r but the forward "
                            "view sums to %d"
                            % (recorded, k, fwd_site_sum.get(k, 0)))
    for k in fwd_site_sum:
        if k not in node_outgoing:
            raise GateError("GATE FAIL: node accounting: forward-view node "
                            "%r is absent from nodes.json" % k)

    # ---- non-XUI facts: uniqueness, source endpoints, counting -----------
    nx_seen = set()
    nx_by_source = {}
    for idx, item in enumerate(e_nx["items"]):
        src_key = node_key(item["source"], "ZSB-E02 non_xui[%d].source" % idx)
        if src_key not in node_universe:
            raise GateError("GATE FAIL: missing endpoint: non-XUI item %d "
                            "source %r is not in the ZSB-E02 node universe"
                            % (idx, src_key))
        check_site(item["site"], "non-XUI item %d site" % idx)
        if item.get("category") not in ("predeclared", "external",
                                        "type_param"):
            raise GateError("GATE FAIL: scope drift: non-XUI item %d carries "
                            "unknown category %r" % (idx, item.get("category")))
        fingerprint = json.dumps(item, sort_keys=True)
        if fingerprint in nx_seen:
            raise GateError("GATE FAIL: duplicate non-XUI fact %r" % fingerprint)
        nx_seen.add(fingerprint)
        nx_by_source.setdefault(src_key, []).append(copy.deepcopy(item))
    if sum(len(v) for v in nx_by_source.values()) != len(e_nx["items"]):
        raise GateError("GATE FAIL: non-XUI accounting does not close")

    # ---- join: node universe -> spine, with identity agreement ------------
    joined = {}                            # node key -> spine canonical
    nodes_without_spine = sorted(node_universe - spine_keys)
    for k in sorted(node_universe & spine_keys):
        canonical = dossiers[k]["canonical"]
        block = node_blocks[k]
        if (canonical["kind"], canonical["name"], canonical["package_path"],
                canonical["receiver"],
                _pos_tuple(canonical["position"])) != \
                (block["kind"], block["name"], block["package_path"],
                 block["receiver"], _pos_tuple(block)):
            raise GateError("GATE FAIL: canonical-position conflict for key "
                            "%r: spine canonical %r vs E02 node %r"
                            % (k, canonical, block))
        joined[k] = canonical
    if set(joined) != node_universe - set(nodes_without_spine):
        raise GateError("GATE FAIL: join index mismatch")

    # ---- build the neighborhoods on the spine ----------------------------
    neighborhoods = {}
    attached_named = []
    funcsig_nodes = []
    for key in dossiers:
        canonical = dossiers[key]["canonical"]
        entry = {
            "canonical": copy.deepcopy(canonical),
            "i02_dossier_facts": ("zcode_docs/artifacts/ZSB-I02/"
                                  "type_dossiers.json#dossiers[%s]" % key),
        }
        if key not in node_universe:
            entry["e02_join"] = {
                "status": "no_e02_node",
                "node_kind": None,
                "note": ("no ZSB-E02 node rebuilds to this declaration key; "
                         "absent counterpart, carried explicitly in "
                         "unmatched.spine_declarations_without_e02_node and "
                         "never guessed"),
            }
            neighborhoods[key] = entry
            continue
        kind = node_blocks[key]["kind"]
        if kind in NAMED_TYPE_KINDS:
            entry["e02_join"] = {
                "status": "named_type_attached",
                "node_kind": kind,
                "outgoing_site_count": node_outgoing[key],
                "incoming_site_count": sum(row[3]["site_count"]
                                           for row in rev_incoming.get(key, [])),
            }
            entry["outgoing_type_references"] = [
                {"referenced_declaration_key": row[0], "role": row[3]["role"],
                 "site_count": row[3]["site_count"], "sites": row[3]["sites"]}
                for row in fwd_outgoing.get(key, [])]
            entry["incoming_type_references"] = [
                {"source_declaration_key": row[0], "role": row[3]["role"],
                 "site_count": row[3]["site_count"], "sites": row[3]["sites"]}
                for row in rev_incoming.get(key, [])]
            entry["non_xui_reference_count"] = len(nx_by_source.get(key, []))
            neighborhoods[key] = entry
            attached_named.append(key)
        elif kind in FUNCTION_SIGNATURE_KINDS:
            entry["non_xui_reference_count"] = len(nx_by_source.get(key, []))
            entry["e02_join"] = {
                "status": "function_signature_node_joined_not_attached",
                "node_kind": kind,
                "outgoing_site_count": node_outgoing[key],
                "note": ("E02 records this declaration as a function-"
                         "signature node; it is never attached as a named-"
                         "type neighborhood. Its outgoing references are "
                         "carried verbatim exactly once as source endpoints "
                         "under the referenced named types' "
                         "incoming_type_references; the node itself stays "
                         "explicit in unmatched."
                         "function_signature_nodes_not_attached"),
            }
            neighborhoods[key] = entry
            funcsig_nodes.append(key)
        else:
            raise GateError("GATE FAIL: scope drift: E02 node %r carries "
                            "kind %r outside the producer-recorded node "
                            "model" % (key, kind))

    # ---- explicit non-joins ------------------------------------------------
    funcsig_unmatched = []
    for key in funcsig_nodes:
        c = dossiers[key]["canonical"]
        funcsig_unmatched.append({
            "declaration_key": key,
            "package_path": c["package_path"],
            "receiver": c["receiver"],
            "name": c["name"],
            "kind": c["kind"],
            "outgoing_site_count": node_outgoing[key],
            "non_xui_reference_count": len(nx_by_source.get(key, [])),
            "carried_under": key,
            "note": ("E02 function-signature node joined to the spine by "
                     "exact identity but never attached as a named-type "
                     "neighborhood; its outgoing references are verbatim "
                     "source endpoints under the referenced types' "
                     "incoming_type_references"),
        })
    spine_without_node = []
    for key in dossiers:
        if key in node_universe:
            continue
        c = dossiers[key]["canonical"]
        spine_without_node.append({
            "declaration_key": key,
            "package_path": c["package_path"],
            "receiver": c["receiver"],
            "name": c["name"],
            "kind": c["kind"],
            "declaration_file_is_go_test":
                c["position"]["file"].endswith("_test.go"),
            "carried_under": key,
            "note": ("no ZSB-E02 node rebuilds to this declaration key "
                     "(absent counterpart); the dossier and all its "
                     "ZSB-I02 facts stay keyed under this spine key and "
                     "nothing is inferred"),
        })
    named_nodes_without_spine = [
        {"declaration_key": key,
         "node": copy.deepcopy(node_blocks[key]),
         "note": ("ZSB-E02 named-type node with no ZSB-I02 declaration "
                  "dossier; preserved verbatim, never joined by name")}
        for key in nodes_without_spine
        if node_blocks[key]["kind"] in NAMED_TYPE_KINDS]
    funcsig_without_spine = [
        {"declaration_key": key,
         "node": copy.deepcopy(node_blocks[key]),
         "note": ("ZSB-E02 function-signature node with no ZSB-I02 "
                  "declaration dossier; preserved verbatim, never joined "
                  "by name")}
        for key in nodes_without_spine
        if node_blocks[key]["kind"] in FUNCTION_SIGNATURE_KINDS]
    nx_sources_without_spine = [
        {"source_declaration_key": key,
         "reference_count": len(nx_by_source[key]),
         "note": ("non-XUI reference facts whose source has no ZSB-I02 "
                  "declaration dossier; carried verbatim under this "
                  "source key in non_xui_references.json, never joined by "
                  "name")}
        for key in sorted(nx_by_source) if key not in spine_keys]

    non_xui_by_source = {}
    for key in sorted(nx_by_source):
        items = sorted(nx_by_source[key],
                       key=lambda it: (site_key(it["site"]), it["category"],
                                       it["type_text"],
                                       it.get("referenced_pkg") or ""))
        non_xui_by_source[key] = items

    # ------------------------------------------------ accounting gates ----
    n_spine = len(dossiers)
    if len(attached_named) + len(funcsig_nodes) + len(spine_without_node) \
            != n_spine:
        raise GateError("GATE FAIL: spine accounting does not close: %d + "
                        "%d + %d != %d" % (len(attached_named),
                                           len(funcsig_nodes),
                                           len(spine_without_node), n_spine))
    # every E02 node accounted exactly once
    if set(attached_named) | set(funcsig_nodes) != node_universe & spine_keys:
        raise GateError("GATE FAIL: node accounting: attached+funcsig sets "
                        "do not partition the joined nodes")
    if len(set(attached_named) & set(funcsig_nodes)):
        raise GateError("GATE FAIL: node accounting: a key is both attached "
                        "and function-signature")
    # edge accounting: incoming view carries every edge exactly once
    incoming_total = sum(n["e02_join"].get("incoming_site_count", 0)
                         for n in neighborhoods.values())
    if incoming_total != len(fwd_edges):
        raise GateError("GATE FAIL: edge accounting: incoming view carries "
                        "%d site edges, the frozen graph has %d"
                        % (incoming_total, len(fwd_edges)))
    # every incoming record's source resolves to a spine key
    for key, n in neighborhoods.items():
        if n["e02_join"]["status"] != "named_type_attached":
            if "incoming_type_references" in n or \
                    "outgoing_type_references" in n:
                raise GateError("GATE FAIL: neighborhood %r carries edge "
                                "facts without a named-type attachment" % key)
            continue
        for ref in n["outgoing_type_references"]:
            tk = ref["referenced_declaration_key"]
            if tk not in neighborhoods or \
                    neighborhoods[tk]["e02_join"]["status"] != \
                    "named_type_attached":
                raise GateError("GATE FAIL: missing endpoint: outgoing "
                                "reference %r -> %r has no attached "
                                "named-type target" % (key, tk))
            if ref["site_count"] != len(ref["sites"]):
                raise GateError("GATE FAIL: site accounting drift in output")
        for ref in n["incoming_type_references"]:
            sk = ref["source_declaration_key"]
            if sk not in spine_keys:
                raise GateError("GATE FAIL: missing endpoint: incoming "
                                "reference %r <- %r has no spine declaration"
                                % (key, sk))
            if ref["site_count"] != len(ref["sites"]):
                raise GateError("GATE FAIL: site accounting drift in output")
    # output edges byte-equal the frozen views (nothing rewritten/dropped)
    out_outgoing = set()
    out_incoming = set()
    for key, n in neighborhoods.items():
        if n["e02_join"]["status"] != "named_type_attached":
            continue
        for ref in n["outgoing_type_references"]:
            for s in ref["sites"]:
                out_outgoing.add((key, ref["referenced_declaration_key"],
                                  ref["role"], site_key(s)))
        for ref in n["incoming_type_references"]:
            for s in ref["sites"]:
                out_incoming.add((ref["source_declaration_key"], key,
                                  ref["role"], site_key(s)))
    named_source_edges = set(e for e in fwd_edges
                             if node_blocks[e[0]]["kind"] in NAMED_TYPE_KINDS)
    funcsig_source_edges = set(e for e in fwd_edges
                               if node_blocks[e[0]]["kind"]
                               in FUNCTION_SIGNATURE_KINDS)
    if out_outgoing != named_source_edges:
        raise GateError("GATE FAIL: silent drop: attached outgoing view != "
                        "the named-type-source edge set of the frozen graph")
    if out_incoming != fwd_edges:
        raise GateError("GATE FAIL: silent drop: incoming view != the "
                        "frozen edge set")
    # non-XUI accounting
    nx_carried = sum(len(v) for v in non_xui_by_source.values())
    if nx_carried != len(e_nx["items"]):
        raise GateError("GATE FAIL: non-XUI accounting: carried %d of %d "
                        "facts" % (nx_carried, len(e_nx["items"])))
    nx_from_spineless = sum(len(v) for k, v in non_xui_by_source.items()
                            if k not in spine_keys)
    nx_counted = sum(n.get("non_xui_reference_count", 0)
                     for n in neighborhoods.values())
    if nx_counted + nx_from_spineless != nx_carried:
        raise GateError("GATE FAIL: non-XUI accounting: neighborhood counts "
                        "sum to %d (+%d spine-less) but groups carry %d"
                        % (nx_counted, nx_from_spineless, nx_carried))
    # target side of every edge is an attached named type on the spine
    for _s, t, _r, _site in fwd_edges:
        if t not in neighborhoods:
            raise GateError("GATE FAIL: missing endpoint: edge target %r "
                            "has no ZSB-I02 spine declaration (the frozen "
                            "producer contracts join every E02 named-type "
                            "node to the spine; anything else is input "
                            "scope drift)" % t)
        if neighborhoods[t]["e02_join"]["status"] != "named_type_attached":
            raise GateError("GATE FAIL: missing endpoint: edge target %r is "
                            "not an attached named type" % t)

    # ------------------------------------------------------ summary data ----
    from collections import Counter
    spine_by_kind = Counter(d["canonical"]["kind"]
                            for d in dossiers.values())
    edge_roles = Counter(e[2] for e in fwd_edges)
    absent_by_kind = Counter(i["kind"] for i in spine_without_node)
    nx_categories = Counter(it["category"] for it in e_nx["items"])
    named_with_outgoing = sum(1 for k in attached_named if k in fwd_outgoing)
    named_with_incoming = sum(1 for k in attached_named if k in rev_incoming)

    return {
        "neighborhoods": neighborhoods,
        "non_xui_by_source": non_xui_by_source,
        "unmatched": {
            "function_signature_nodes_not_attached": funcsig_unmatched,
            "spine_declarations_without_e02_node": spine_without_node,
            "e02_named_type_nodes_without_spine_declaration":
                named_nodes_without_spine,
            "e02_function_signature_nodes_without_spine_declaration":
                funcsig_without_spine,
            "non_xui_reference_sources_without_spine_declaration":
                nx_sources_without_spine,
        },
        "join_reconciliation": {
            "spine": {
                "zsb_i02_dossiers": n_spine,
                "by_kind": dict(sorted(spine_by_kind.items())),
            },
            "e02_nodes": {
                "zsb_e02_nodes": len(node_universe),
                "joined_to_spine": len(joined),
                "named_type_attached": len(attached_named),
                "function_signature_joined_not_attached": len(funcsig_nodes),
                "without_spine_declaration": len(nodes_without_spine),
                "named_type_without_spine_declaration":
                    len(named_nodes_without_spine),
                "function_signature_without_spine_declaration":
                    len(funcsig_without_spine),
            },
            "edges": {
                "site_edge_count": len(fwd_edges),
                "distinct_node_pair_count":
                    len(set((s, t) for s, t, _r, _site in fwd_edges)),
                "from_named_type_sources": len(named_source_edges),
                "from_function_signature_sources": len(funcsig_source_edges),
                "forward_view_equals_reverse_view": True,
                "roles": dict(sorted(edge_roles.items())),
                "distinct_named_type_targets":
                    len(set(t for _s, t, _r, _site in fwd_edges)),
            },
            "attached_neighborhoods": {
                "count": len(attached_named),
                "with_outgoing_references": named_with_outgoing,
                "with_incoming_references": named_with_incoming,
                "outgoing_site_edges_carried": len(out_outgoing),
                "incoming_site_edges_carried": len(out_incoming),
            },
            "non_xui": {
                "reference_items": len(e_nx["items"]),
                "carried_under_joined_source_declarations":
                    nx_carried - nx_from_spineless,
                "carried_under_spine_less_sources": nx_from_spineless,
                "distinct_sources": len(nx_by_source),
                "by_category": dict(sorted(nx_categories.items())),
                "sources_without_spine_declaration":
                    len(nx_sources_without_spine),
            },
            "absent_counterparts": {
                "spine_declarations_without_e02_node":
                    len(spine_without_node),
                "by_kind": dict(sorted(absent_by_kind.items())),
            },
            "scope": {
                "producer_source_base": PRODUCER_SOURCE_BASE,
                "source_base": SOURCE_BASE,
                "intervening_diff_paths": intervening_paths,
                "intervening_diff_is_docs_only": True,
            },
            "gates": {
                "input_sha256_pins": "verified (load-time)",
                "scope_compat_recomputed": True,
                "producer_count_fields": "verified",
                "duplicate_keys": 0,
                "key_reconstruction_failures": 0,
                "identity_disagreements": 0,
                "missing_endpoints": 0,
                "role_vocabulary_violations": 0,
                "edge_inversion_disagreements": 0,
                "guessed_joins": 0,
                "silent_drops": 0,
            },
        },
    }


# -------------------------------------------------------------- emitting ----

def base_meta(intervening_paths):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "mailbox_base_commit": MAILBOX_BASE,
        "source_base_commit": SOURCE_BASE,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "producer_source_base_commit": PRODUCER_SOURCE_BASE,
        "producer_source_base_relation": (
            "ancestor of the source base with a docs-only intervening diff "
            "(recomputed at build time from the repository; intervening "
            "paths: %s)" % ", ".join(intervening_paths)),
        "runtime": RUNTIME,
        "determinism": DETERMINISM,
        "scope_note": SCOPE_NOTE,
    }


def _input_meta_entries(parsed):
    """Producer-declared meta for each consumed input, copied verbatim."""
    entries = []
    for task_id, path, pin in INPUT_PINS:
        meta = parsed[path].get("provenance", parsed[path])
        entries.append({
            "task_id": task_id,
            "artifact_path": path,
            "artifact_sha256": pin,
            "producer_generator": meta.get("generator"),
            "producer_source_base_commit": meta.get("source_base_commit"),
            "producer_mailbox_base_commit": meta.get("mailbox_base_commit"),
        })
    return entries


def dump(obj):
    return json.dumps(obj, indent=2, sort_keys=True,
                      ensure_ascii=True, separators=(",", ": ")) + "\n"


def write_outputs(out_dir, parsed, built):
    import os
    os.makedirs(out_dir, exist_ok=True)
    intervening = built["join_reconciliation"]["scope"]["intervening_diff_paths"]
    meta = base_meta(intervening)
    inputs = _input_meta_entries(parsed)
    jr = built["join_reconciliation"]
    um = built["unmatched"]

    type_neighborhoods = dict(meta)
    type_neighborhoods["identity_model"] = IDENTITY_MODEL
    type_neighborhoods["inputs"] = inputs
    type_neighborhoods["neighborhoods"] = built["neighborhoods"]
    type_neighborhoods["counts"] = {
        "spine_declarations": jr["spine"]["zsb_i02_dossiers"],
        "named_type_neighborhoods_attached":
            jr["e02_nodes"]["named_type_attached"],
        "function_signature_nodes_joined_not_attached":
            jr["e02_nodes"]["function_signature_joined_not_attached"],
        "spine_declarations_without_e02_node":
            jr["absent_counterparts"]["spine_declarations_without_e02_node"],
        "outgoing_site_edges_carried":
            jr["attached_neighborhoods"]["outgoing_site_edges_carried"],
        "incoming_site_edges_carried":
            jr["attached_neighborhoods"]["incoming_site_edges_carried"],
        "non_xui_reference_facts": jr["non_xui"]["reference_items"],
    }

    non_xui_doc = dict(meta)
    non_xui_doc["identity_model"] = IDENTITY_MODEL
    non_xui_doc["inputs"] = inputs
    non_xui_doc["references_by_source_declaration"] = \
        built["non_xui_by_source"]
    non_xui_doc["counts"] = {
        "reference_items": jr["non_xui"]["reference_items"],
        "distinct_source_declarations": jr["non_xui"]["distinct_sources"],
        "by_category": jr["non_xui"]["by_category"],
        "sources_without_spine_declaration":
            jr["non_xui"]["sources_without_spine_declaration"],
    }

    unmatched_doc = dict(meta)
    unmatched_doc["identity_model"] = IDENTITY_MODEL
    unmatched_doc["inputs"] = inputs
    unmatched_doc["unmatched"] = um
    unmatched_doc["counts"] = {
        "function_signature_nodes_not_attached":
            len(um["function_signature_nodes_not_attached"]),
        "spine_declarations_without_e02_node":
            len(um["spine_declarations_without_e02_node"]),
        "e02_named_type_nodes_without_spine_declaration":
            len(um["e02_named_type_nodes_without_spine_declaration"]),
        "e02_function_signature_nodes_without_spine_declaration":
            len(um["e02_function_signature_nodes_without_spine_declaration"]),
        "non_xui_reference_sources_without_spine_declaration":
            len(um["non_xui_reference_sources_without_spine_declaration"]),
        "unmatched_items_total": sum(len(v) for v in um.values()),
    }

    summary_doc = dict(meta)
    summary_doc["identity_model"] = IDENTITY_MODEL
    summary_doc["inputs"] = inputs
    summary_doc["join_reconciliation"] = jr
    summary_doc["output_counts"] = {
        "type_neighborhoods.json": type_neighborhoods["counts"],
        "non_xui_references.json": non_xui_doc["counts"],
        "unmatched.json": unmatched_doc["counts"],
    }

    for name, doc in (("type_neighborhoods.json", type_neighborhoods),
                      ("non_xui_references.json", non_xui_doc),
                      ("unmatched.json", unmatched_doc),
                      ("summary.json", summary_doc)):
        with open(os.path.join(out_dir, name), "wb") as fh:
            fh.write(dump(doc).encode("utf-8"))


def main(argv=None):
    ap = argparse.ArgumentParser(description="ZSB-J02 declaration-spine "
                                             "type-dependency neighborhood "
                                             "join")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE)
    ap.add_argument("--out-dir", required=True)
    args = ap.parse_args(argv)
    try:
        intervening = scope_compat_gate(args.repo)
        raw = load_pinned_inputs(args.repo, args.mailbox)
        parsed = parse_inputs(raw)
        built = validate_and_build(parsed, intervening)
    except GateError as exc:
        sys.stderr.write(str(exc) + "\n")
        return 1
    write_outputs(args.out_dir, parsed, built)
    return 0


if __name__ == "__main__":
    sys.exit(main())
