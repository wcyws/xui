#!/usr/bin/env python3
"""ZSB-H01 — Go callable signature navigation (exact canonical-identity join).

Joins the two accepted navigation bundles

  * ZSB-F06  zcode_docs/artifacts/ZSB-F06/callables.json   (callable signature catalog)
  * ZSB-G01  zcode_docs/artifacts/ZSB-G01/declarations.json (declaration lookup)

into ONE callable-signature lookup keyed by the ZSB-G01 canonical key

    package_path | receiver | name | kind | file:line:column

Each joined entry carries the callable identity + declaration position +
structured signature (ZSB-F06) together with the ZSB-G01 declaration facts
(classifications, navigation, upstream record keys).

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. Both frozen inputs are extracted from the pinned mailbox commit's blobs
     (never from a mutable working tree) into a task-private mktemp scratch
     dir (removed on exit) and their SHA-256 must equal the frozen pins.
  3. Both inputs parse as JSON and pass structural integrity checks
     (identity field validation, record-key rebuild from canonical identity,
     full-identity uniqueness, declared-count reconciliation).

Join rules (mechanical; no name-only joins, no fallbacks):

  * A ZSB-F06 callable joins a ZSB-G01 declaration only on EXACT canonical
    identity: package_path + receiver + name + kind AND exact position
    agreement (file, line, column). Name-only matching is never performed.
  * The join universe is the callable universe: ZSB-F06 callables (func/method)
    <-> the ZSB-G01 declarations subset with canonical kind func/method.
  * Same package_path + receiver + name + kind with a position disagreement
    is a hard stop (inconsistent frozen inputs -> exit 1, no output).
  * A ZSB-F06 callable with no exact ZSB-G01 counterpart is keyed standalone
    from ZSB-F06 only AND listed verbatim under `unmatched` with evidence.
  * A ZSB-G01 callable declaration with no exact ZSB-F06 counterpart is keyed
    standalone from ZSB-G01 only AND listed verbatim under `unmatched` with
    evidence (no signature facts are invented for it).
  * ZSB-G01 non-callable declarations (const/var and the fine-grained type
    kinds) are outside the callable universe by construction (ZSB-F06 indexes
    callable declarations only): they are never keyed here, never called
    "unmatched", and are accounted explicitly under
    `out_of_scope_by_construction` in unmatched.json so no input record is
    silently dropped.
  * No API quality, compatibility, ownership or coverage conclusion is drawn;
    nothing is inferred that the producers did not already state.

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, no timestamps, no host paths,
no environment data, no runtime versions. Two fresh runs are byte-identical.

Usage: join.py --repo <repo> [--mailbox <sha>] --out-dir <dir>
"""

import argparse
import atexit
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

TASK_ID = "ZSB-H01"
GENERATOR = "zcode_docs/tools/ZSB-H01"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H01 source-checks (issue #525 frozen "
    "contract); all production and test .go files at this commit are "
    "byte-identical to the ZSB-F06 and ZSB-G01 producer source bases"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

INPUT_F06 = "zcode_docs/artifacts/ZSB-F06/callables.json"
INPUT_G01 = "zcode_docs/artifacts/ZSB-G01/declarations.json"
INPUT_PINS = [
    (
        INPUT_F06,
        "d9654ca40e3ab62e4edc3c75bd5e590b071b54668b21016c56520a2a236c8987",
        "ZSB-F06",
    ),
    (
        INPUT_G01,
        "68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2",
        "ZSB-G01",
    ),
]

CALLABLE_KINDS = ("func", "method")
DIE_EXIT_TAMPER = 1  # provenance/integrity failure: no output written


class GateError(Exception):
    pass


def fail(msg):
    raise GateError(msg)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 16), b""):
            h.update(chunk)
    return h.hexdigest()


def git(repo, *args, ok_fail=False):
    proc = subprocess.run(
        ["git", "-C", repo, *args], capture_output=True, text=True
    )
    if proc.returncode != 0 and not ok_fail:
        fail("git %s failed: %s" % (" ".join(args), proc.stderr.strip()))
    return proc


def is_int(v):
    return isinstance(v, int) and not isinstance(v, bool)


def is_str(v, nonempty=False):
    if not isinstance(v, str):
        return False
    return bool(v) if nonempty else True


# ---------------------------------------------------------------------------
# Gate step 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h01-inputs-")
    atexit.register(shutil.rmtree, scratch, ignore_errors=True)
    extracted = {}
    for path, pin, _task in INPUT_PINS:
        target = os.path.join(scratch, path.replace("/", os.sep))
        os.makedirs(os.path.dirname(target), exist_ok=True)
        proc = subprocess.run(
            ["git", "-C", repo, "show", "%s:%s" % (mailbox, path)],
            capture_output=True,
        )
        if proc.returncode != 0:
            fail("input missing at mailbox commit %s: %s" % (mailbox, path))
        with open(target, "wb") as fh:
            fh.write(proc.stdout)
        got = sha256_file(target)
        if got != pin:
            fail("hash mismatch for %s: got %s, pinned %s" % (path, got, pin))
        extracted[path] = target
    return extracted


# ---------------------------------------------------------------------------
# Gate step 3: structural integrity of both inputs (from frozen bytes only)
# ---------------------------------------------------------------------------

def f06_record_key(rec):
    if rec["kind"] == "func":
        return "%s.%s" % (rec["package_path"], rec["name"])
    if rec["receiver_form"] == "pointer":
        return "%s.(*%s).%s" % (rec["package_path"], rec["receiver"], rec["name"])
    return "%s.(%s).%s" % (rec["package_path"], rec["receiver"], rec["name"])


def check_field_item(item, key, what):
    if not isinstance(item, dict):
        fail("%s %r: %s entry is not an object" % (what, key, item))
    if not is_str(item.get("name")):
        fail("%s %r: field name not a string" % (what, key))
    if not is_str(item.get("type"), nonempty=True):
        fail("%s %r: field type not a non-empty string" % (what, key))


def check_f06(doc):
    for section in ("callable_count", "callables", "meta_ref", "provenance"):
        if section not in doc:
            fail("ZSB-F06 malformed: missing section %r" % section)
    if not isinstance(doc["callables"], list):
        fail("ZSB-F06 malformed: callables is not a list")
    if not is_int(doc["callable_count"]):
        fail("ZSB-F06 malformed: callable_count is not an int")
    prov = doc["provenance"]
    if not isinstance(prov, dict) or prov.get("task_id") != "ZSB-F06":
        fail("ZSB-F06 malformed: provenance.task_id != ZSB-F06")

    seen = {}
    for rec in doc["callables"]:
        key = rec.get("key")
        if not is_str(key, nonempty=True):
            fail("ZSB-F06 callable record with missing key")
        for f in ("package_path", "name", "file", "signature"):
            if not is_str(rec.get(f), nonempty=True):
                fail("ZSB-F06 callable %r: bad %s" % (key, f))
        for f in ("line", "column"):
            if not is_int(rec.get(f)) or rec[f] < 1:
                fail("ZSB-F06 callable %r: bad %s" % (key, f))
        if rec.get("kind") not in CALLABLE_KINDS:
            fail("ZSB-F06 callable %r: bad kind %r" % (key, rec.get("kind")))
        if rec.get("receiver_form") not in ("none", "pointer", "value"):
            fail("ZSB-F06 callable %r: bad receiver_form" % key)
        if not isinstance(rec.get("receiver"), str):
            fail("ZSB-F06 callable %r: receiver not a string" % key)
        # receiver form <-> kind consistency
        if rec["kind"] == "func" and (
            rec["receiver_form"] != "none" or rec["receiver"] != ""
        ):
            fail("ZSB-F06 callable %r: func with a receiver" % key)
        if rec["kind"] == "method" and (
            rec["receiver_form"] == "none" or rec["receiver"] == ""
        ):
            fail("ZSB-F06 callable %r: method without a receiver" % key)
        for f in ("params", "results", "type_params", "receiver_type_params"):
            if not isinstance(rec.get(f), list):
                fail("ZSB-F06 callable %r: %s is not a list" % (key, f))
        for item in rec["params"] + rec["results"]:
            check_field_item(item, key, "ZSB-F06 callable")
        for item in rec["type_params"]:
            if not isinstance(item, dict):
                fail("ZSB-F06 callable %r: type_param not an object" % key)
            if not is_str(item.get("name"), nonempty=True) or not is_str(
                item.get("constraint"), nonempty=True
            ):
                fail("ZSB-F06 callable %r: bad type_param" % key)
        for item in rec["receiver_type_params"]:
            if not is_str(item, nonempty=True):
                fail("ZSB-F06 callable %r: bad receiver_type_param" % key)
        for f in ("exported", "variadic"):
            if not isinstance(rec.get(f), bool):
                fail("ZSB-F06 callable %r: %s not a bool" % (key, f))
        for f in ("receiver_name", "receiver_type"):
            if not is_str(rec.get(f)):
                fail("ZSB-F06 callable %r: %s not a string" % (key, f))
        if key != f06_record_key(rec):
            fail("ZSB-F06 key %r does not rebuild from identity" % key)
        if not rec["signature"].startswith("func ") or rec["name"] not in rec[
            "signature"
        ]:
            fail("ZSB-F06 callable %r: signature not self-consistent" % key)
        if ("..." in rec["signature"]) != rec["variadic"]:
            fail("ZSB-F06 callable %r: signature/variadic disagree" % key)
        ident = (
            rec["package_path"], rec["receiver"], rec["name"], rec["kind"],
            rec["file"], rec["line"], rec["column"],
        )
        if ident in seen:
            fail("ZSB-F06 duplicate full identity: %r vs %r" % (key, seen[ident]))
        seen[ident] = key

    if doc["callable_count"] != len(doc["callables"]):
        fail("ZSB-F06 callable_count does not reconcile with callables")


def canonical_key(package_path, receiver, name, kind, pos):
    return "%s|%s|%s|%s|%s:%d:%d" % (
        package_path, receiver, name, kind, pos["file"], pos["line"], pos["column"],
    )


def g01_entry_position(entry):
    pos = entry["canonical"]["position"]
    return {"file": pos["file"], "line": pos["line"], "column": pos["column"]}


def check_g01(doc):
    for section in ("classifications", "counts", "declarations", "meta",
                    "unmatched"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G01 malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-G01":
        fail("ZSB-G01 malformed: meta.task_id != ZSB-G01")

    seen = {}
    by_kind = {}
    by_source = {}
    for key, entry in doc["declarations"].items():
        can = entry.get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-G01 declaration %r: missing canonical" % key)
        for f in ("package_path", "receiver", "name", "kind"):
            if not is_str(can.get(f)):
                fail("ZSB-G01 declaration %r: canonical.%s not a string"
                     % (key, f))
        pos = can.get("position")
        if not isinstance(pos, dict) or not is_str(pos.get("file"),
                                                   nonempty=True):
            fail("ZSB-G01 declaration %r: bad canonical.position.file" % key)
        for f in ("line", "column"):
            if not is_int(pos.get(f)) or pos[f] < 1:
                fail("ZSB-G01 declaration %r: bad canonical.position.%s"
                     % (key, f))
        if key != canonical_key(can["package_path"], can["receiver"],
                                can["name"], can["kind"], pos):
            fail("ZSB-G01 key %r does not rebuild from canonical" % key)
        by_kind[can["kind"]] = by_kind.get(can["kind"], 0) + 1
        srcs = entry.get("sources")
        if not isinstance(srcs, list) or not srcs:
            fail("ZSB-G01 declaration %r: missing sources" % key)
        src_key = (("%s only" % srcs[0]) if len(set(srcs)) == 1
                   else "+".join(sorted(set(srcs))))
        by_source[src_key] = by_source.get(src_key, 0) + 1
        ident = (
            can["package_path"], can["receiver"], can["name"], can["kind"],
            pos["file"], pos["line"], pos["column"],
        )
        if ident in seen:
            fail("ZSB-G01 duplicate full identity: %r vs %r" % (key, seen[ident]))
        seen[ident] = key

    counts = doc["counts"]
    if counts.get("declarations_keyed") != len(doc["declarations"]):
        fail("ZSB-G01 counts.declarations_keyed does not reconcile")
    if dict(counts.get("by_kind") or {}) != by_kind:
        fail("ZSB-G01 counts.by_kind does not reconcile with declarations")
    if dict(counts.get("by_source") or {}) != by_source:
        fail("ZSB-G01 counts.by_source does not reconcile with declarations")
    um = counts.get("unmatched")
    if not isinstance(um, dict):
        fail("ZSB-G01 malformed: missing counts.unmatched")
    for section, block in doc["unmatched"].items():
        if not isinstance(block, dict) or not isinstance(block.get("items"),
                                                         list):
            fail("ZSB-G01 malformed: unmatched section %r" % section)
        if block.get("count") != len(block["items"]):
            fail("ZSB-G01 unmatched count mismatch in section %r" % section)
        if um.get(section) != len(block["items"]):
            fail("ZSB-G01 counts.unmatched.%s does not reconcile" % section)


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def f06_signature(rec):
    return {
        "signature": rec["signature"],
        "params": [dict(p) for p in rec["params"]],
        "results": [dict(r) for r in rec["results"]],
        "type_params": [dict(t) for t in rec["type_params"]],
        "receiver": {
            "form": rec["receiver_form"],
            "name": rec["receiver_name"],
            "type": rec["receiver_type"],
            "type_params": list(rec["receiver_type_params"]),
        },
        "variadic": rec["variadic"],
        "exported": rec["exported"],
    }


def g01_facts(entry):
    return {
        "classifications": entry["classifications"],
        "navigation": entry["navigation"],
        "record_keys": entry["record_keys"],
        "sources": entry["sources"],
    }


def build(f06, g01):
    g01_callables = {
        k: v for k, v in g01["declarations"].items()
        if v["canonical"]["kind"] in CALLABLE_KINDS
    }
    g01_non_callables = {
        k: v for k, v in g01["declarations"].items()
        if v["canonical"]["kind"] not in CALLABLE_KINDS
    }
    if len(g01_callables) + len(g01_non_callables) != len(g01["declarations"]):
        fail("ZSB-G01 callable/non-callable split does not reconcile")

    # (package_path, receiver, name, kind) -> canonical key, for the
    # position-disagreement hard stop on both sides.
    g01_by_identity = {}
    for key in g01_callables:
        can = g01["declarations"][key]["canonical"]
        idn = (can["package_path"], can["receiver"], can["name"], can["kind"])
        g01_by_identity[idn] = key
    f06_by_identity = {}
    for rec in f06["callables"]:
        idn = (rec["package_path"], rec["receiver"], rec["name"], rec["kind"])
        if idn in f06_by_identity:
            fail("ZSB-F06 duplicate identity tuple for %r" % rec["key"])
        f06_by_identity[idn] = rec

    entries = {}
    unmatched_f06 = []
    unmatched_g01 = []
    dup = []

    def put(entry):
        key = entry.pop("canonical_key_for_insert")
        if key in entries:
            dup.append(key)
            return
        entries[key] = entry

    # --- ZSB-F06 callables: exact canonical join onto ZSB-G01 -------------
    matched_g01_keys = set()
    for rec in sorted(f06["callables"], key=lambda r: canonical_key(
            r["package_path"], r["receiver"], r["name"], r["kind"],
            {"file": r["file"], "line": r["line"], "column": r["column"]})
    ):
        can = {
            "package_path": rec["package_path"],
            "receiver": rec["receiver"],
            "name": rec["name"],
            "kind": rec["kind"],
            "position": {
                "file": rec["file"], "line": rec["line"], "column": rec["column"],
            },
        }
        ckey = canonical_key(
            can["package_path"], can["receiver"], can["name"], can["kind"],
            can["position"],
        )
        idn = (can["package_path"], can["receiver"], can["name"], can["kind"])
        g01_key = g01_by_identity.get(idn)
        if g01_key is not None and g01_key != ckey:
            fail(
                "position disagreement at %s: ZSB-F06 %s vs ZSB-G01 %s"
                % ("|".join(idn), ckey, g01_key)
            )
        g01_entry = g01_callables.get(ckey)
        if g01_entry is not None:
            matched_g01_keys.add(ckey)
            entry = {
                "canonical": can,
                "sources": ["ZSB-F06", "ZSB-G01"],
                "record_keys": {"zsb_f06": rec["key"], "zsb_g01": ckey},
                "signature": f06_signature(rec),
                "zsb_g01_facts": g01_facts(g01_entry),
                "canonical_key_for_insert": ckey,
            }
        else:
            entry = {
                "canonical": can,
                "sources": ["ZSB-F06"],
                "record_keys": {"zsb_f06": rec["key"], "zsb_g01": None},
                "signature": f06_signature(rec),
                "zsb_g01_facts": None,
                "canonical_key_for_insert": ckey,
            }
            unmatched_f06.append(
                {
                    "canonical": can,
                    "canonical_key": ckey,
                    "sources": ["ZSB-F06"],
                    "record_keys": {"zsb_f06": rec["key"], "zsb_g01": None},
                    "evidence": (
                        "no ZSB-G01 declaration with canonical kind "
                        "func/method at this exact identity (package_path + "
                        "receiver + name + kind AND file/line/column); keyed "
                        "standalone from ZSB-F06 only, never joined by name "
                        "fallback"
                    ),
                }
            )
        put(entry)

    # --- ZSB-G01 callable declarations not consumed by a join -------------
    for ckey, g01_entry in sorted(g01_callables.items()):
        if ckey in matched_g01_keys:
            continue
        can = dict(g01_entry["canonical"])
        idn = (can["package_path"], can["receiver"], can["name"], can["kind"])
        f06_rec = f06_by_identity.get(idn)
        if f06_rec is not None:
            f06_ckey = canonical_key(
                f06_rec["package_path"], f06_rec["receiver"], f06_rec["name"],
                f06_rec["kind"],
                {"file": f06_rec["file"], "line": f06_rec["line"],
                 "column": f06_rec["column"]},
            )
            if f06_ckey != ckey:
                fail(
                    "position disagreement at %s: ZSB-G01 %s vs ZSB-F06 %s"
                    % ("|".join(idn), ckey, f06_ckey)
                )
        entry = {
            "canonical": can,
            "sources": ["ZSB-G01"],
            "record_keys": {"zsb_f06": None, "zsb_g01": ckey},
            "signature": None,
            "zsb_g01_facts": g01_facts(g01_entry),
            "canonical_key_for_insert": ckey,
        }
        put(entry)
        unmatched_g01.append(
            {
                "canonical": can,
                "canonical_key": ckey,
                "sources": ["ZSB-G01"],
                "record_keys": {"zsb_f06": None, "zsb_g01": ckey},
                "evidence": (
                    "no ZSB-F06 callable record at this exact identity "
                    "(package_path + receiver + name + kind AND "
                    "file/line/column); keyed standalone from ZSB-G01 only; "
                    "no signature facts are invented for it"
                ),
            }
        )

    if dup:
        fail("duplicate canonical key: %r" % dup[0])

    unmatched_f06.sort(key=lambda i: i["canonical_key"])
    unmatched_g01.sort(key=lambda i: i["canonical_key"])

    # --- ZSB-G01 non-callable declarations: outside the callable universe --
    out_of_scope = []
    for ckey, g01_entry in sorted(g01_non_callables.items()):
        can = dict(g01_entry["canonical"])
        out_of_scope.append(
            {
                "canonical": can,
                "canonical_key": ckey,
                "evidence": (
                    "kind=%s is not a callable declaration; ZSB-F06 indexes "
                    "production func/method declarations only by construction, "
                    "so this ZSB-G01 declaration is outside the "
                    "callable-signature join universe: not keyed in "
                    "callable_signatures.json, not an unmatched callable, and "
                    "preserved verbatim here so no input record is silently "
                    "dropped" % can["kind"]
                ),
            }
        )

    return entries, unmatched_f06, unmatched_g01, out_of_scope


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(f06, g01):
    f06p = f06["provenance"]
    g01m = g01["meta"]
    return [
        {
            "task_id": "ZSB-F06",
            "artifact_path": INPUT_F06,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": f06p["generator"],
            "producer_declared_source_base": f06p["source_base_commit"],
            "producer_mailbox_base": f06p["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-G01",
            "artifact_path": INPUT_G01,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer_generator": g01m["generator"],
            "producer_declared_source_base": g01m["source_base_commit"],
            "producer_mailbox_base": g01m["mailbox_base_commit"],
        },
    ]


def base_meta(f06, g01):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "runtime": "python3 stdlib only (pure join; no Go compilation)",
        "determinism": (
            "output depends only on the frozen input bytes: JSON with all "
            "object keys sorted, arrays sorted by canonical key, indent 2, "
            "trailing newline; no timestamps, host paths, environment data "
            "or runtime versions; two fresh runs are byte-identical"
        ),
        "scope_note": (
            "navigation data only; this bundle adds no API quality, "
            "compatibility, ownership, correctness, coverage or architecture "
            "conclusion"
        ),
        "inputs": input_meta(f06, g01),
        "canonical_key_model": (
            "package_path|receiver|name|kind|file:line:column (the ZSB-G01 "
            "canonical key style); the join universe is the callable universe: "
            "ZSB-F06 callable records <-> ZSB-G01 declarations with canonical "
            "kind func/method"
        ),
        "join_model": {
            "join_rule": (
                "exact canonical identity only: package_path + receiver + name "
                "+ kind AND exact position agreement (file, line, column); "
                "name-only matching is never performed"
            ),
            "position_disagreement": (
                "hard stop: same package_path+receiver+name+kind with a "
                "differing file/line/column means inconsistent frozen inputs; "
                "exit 1, no output"
            ),
            "duplicate_canonical_key": (
                "hard stop: two input records mapping to the same canonical "
                "key; exit 1, no output"
            ),
            "signature_source": (
                "structured signature facts (params/results/type_params/"
                "receiver/variadic/exported and the stable signature string) "
                "come from ZSB-F06 verbatim; entries joined from ZSB-G01 "
                "alone carry signature=null (never invented)"
            ),
            "out_of_scope_by_construction": (
                "ZSB-G01 non-callable declarations (const/var and the "
                "fine-grained type kinds) are outside the callable universe: "
                "never keyed, never called unmatched, accounted verbatim in "
                "unmatched.json"
            ),
            "guessed_joins": "none",
        },
    }


def g01_preserved_counts(g01):
    um = dict(sorted(
        (k, v.get("count", len(v["items"])))
        for k, v in g01["unmatched"].items()
    ))
    cls = g01["classifications"]
    sig = cls.get("zsb_f14_signature_nodes") or {}
    init = cls.get("zsb_f13_init_callers") or {}
    anon = cls.get("zsb_f14_anonymous_structs") or {}
    return {
        "unmatched_counts": um,
        "classifications": {
            "zsb_f13_init_callers": {
                "count": init.get("count"),
                "note": (
                    "preserved verbatim from ZSB-G01 classifications; full "
                    "detail remains in %s (sha256 %s)"
                    % (INPUT_G01, INPUT_PINS[1][1])
                ),
            },
            "zsb_f14_signature_nodes": {
                "func_count": sig.get("func_count"),
                "method_count": sig.get("method_count"),
                "note": (
                    "preserved verbatim from ZSB-G01 classifications; full "
                    "detail remains in %s (sha256 %s)"
                    % (INPUT_G01, INPUT_PINS[1][1])
                ),
            },
            "zsb_f14_anonymous_structs": {
                "count": anon.get(
                    "count", len(anon.get("items", [])) if isinstance(
                        anon.get("items"), list) else None
                ),
                "note": (
                    "preserved verbatim from ZSB-G01 classifications; full "
                    "detail remains in %s (sha256 %s)"
                    % (INPUT_G01, INPUT_PINS[1][1])
                ),
            },
        },
    }


def emit(out_dir, entries, unmatched_f06, unmatched_g01, out_of_scope,
         f06, g01):
    os.makedirs(out_dir, exist_ok=True)

    by_kind = {}
    by_source = {"ZSB-F06": 0, "ZSB-G01": 0, "ZSB-F06+ZSB-G01": 0}
    for entry in entries.values():
        k = entry["canonical"]["kind"]
        by_kind[k] = by_kind.get(k, 0) + 1
        by_source["+".join(entry["sources"])] += 1
    oos_by_kind = {}
    for item in out_of_scope:
        k = item["canonical"]["kind"]
        oos_by_kind[k] = oos_by_kind.get(k, 0) + 1

    joined = by_source["ZSB-F06+ZSB-G01"]

    doc = {
        "meta": base_meta(f06, g01),
        "counts": {
            "callable_signatures_keyed": len(entries),
            "by_kind": dict(sorted(by_kind.items())),
            "by_source": dict(sorted(by_source.items())),
            "joined_f06_callable_to_g01_declaration": joined,
            "unmatched": {
                "zsb_f06_callables_without_g01_declaration": len(unmatched_f06),
                "zsb_g01_callable_declarations_without_f06_record": (
                    len(unmatched_g01)
                ),
            },
        },
        "callable_signatures": dict(sorted(entries.items())),
    }

    unmatched_doc = {
        "meta": base_meta(f06, g01),
        "counts": {
            "unmatched_items_total": len(unmatched_f06) + len(unmatched_g01),
            "by_section": {
                "zsb_f06_callables_without_g01_declaration": len(unmatched_f06),
                "zsb_g01_callable_declarations_without_f06_record": (
                    len(unmatched_g01)
                ),
            },
            "out_of_scope_by_construction": {
                "zsb_g01_non_callable_declarations": len(out_of_scope),
            },
        },
        "unmatched": {
            "zsb_f06_callables_without_g01_declaration": {
                "classification": (
                    "ZSB-F06 callable records with no exact-identity ZSB-G01 "
                    "func/method declaration (position included in the key); "
                    "keyed standalone from ZSB-F06 in "
                    "callable_signatures.json AND listed verbatim here; "
                    "never joined by name fallback"
                ),
                "count": len(unmatched_f06),
                "items": unmatched_f06,
            },
            "zsb_g01_callable_declarations_without_f06_record": {
                "classification": (
                    "ZSB-G01 func/method declarations with no exact-identity "
                    "ZSB-F06 callable record (position included in the key); "
                    "keyed standalone from ZSB-G01 in "
                    "callable_signatures.json AND listed verbatim here; "
                    "signature=null (never invented)"
                ),
                "count": len(unmatched_g01),
                "items": unmatched_g01,
            },
        },
        "out_of_scope_by_construction": {
            "zsb_g01_non_callable_declarations": {
                "classification": (
                    "ZSB-G01 declarations whose canonical kind is not "
                    "func/method; ZSB-F06 indexes callable declarations only "
                    "by construction, so they are outside the "
                    "callable-signature join universe: not keyed, not "
                    "unmatched callables, preserved verbatim here so no "
                    "input record is silently dropped"
                ),
                "count": len(out_of_scope),
                "by_kind": dict(sorted(oos_by_kind.items())),
                "items": out_of_scope,
            },
        },
    }

    f06_counts = {
        "callable_records": len(f06["callables"]),
        "callable_records_keyed": sum(
            1 for e in entries.values() if e["record_keys"]["zsb_f06"]
        ),
        "by_kind": dict(sorted(
            (k, sum(1 for r in f06["callables"] if r["kind"] == k))
            for k in CALLABLE_KINDS
        )),
        "receiver_form_counts": dict(sorted(
            (form, sum(1 for r in f06["callables"]
                       if r["receiver_form"] == form))
            for form in ("none", "pointer", "value")
        )),
        "variadic_count": sum(1 for r in f06["callables"] if r["variadic"]),
        "generic_callable_count": sum(
            1 for r in f06["callables"]
            if r["type_params"] or r["receiver_type_params"]
        ),
        "generic_callable_own_type_params_count": sum(
            1 for r in f06["callables"] if r["type_params"]
        ),
        "generic_receiver_callable_count": sum(
            1 for r in f06["callables"] if r["receiver_type_params"]
        ),
        "exported_count": sum(1 for r in f06["callables"] if r["exported"]),
        "unnamed_param_fields": sum(
            len([p for p in r["params"] if p["name"] == ""])
            for r in f06["callables"]
        ),
        "unnamed_result_fields": sum(
            len([p for p in r["results"] if p["name"] == ""])
            for r in f06["callables"]
        ),
        "dropped_records": 0,
    }

    summary = {
        "meta": base_meta(f06, g01),
        "input_reconciliation": {
            "zsb_f06": f06_counts,
            "zsb_g01": {
                "declarations_keyed": len(g01["declarations"]),
                "callable_declarations": (
                    len(g01["declarations"]) - len(out_of_scope)
                ),
                "callable_declarations_joined": joined,
                "non_callable_declarations": len(out_of_scope),
                "non_callable_by_kind": dict(sorted(oos_by_kind.items())),
                "preserved_source_facts": g01_preserved_counts(g01),
                "dropped_records": 0,
            },
            "cross_input": {
                "f06_callable_records": len(f06["callables"]),
                "g01_callable_declarations": (
                    len(g01["declarations"]) - len(out_of_scope)
                ),
                "joined_exact_identity": joined,
                "name_only_joins": 0,
                "position_disagreements": 0,
                "identity_reconciliation": (
                    "every ZSB-F06 callable record and every ZSB-G01 "
                    "func/method declaration maps 1:1 onto the same canonical "
                    "key set when counts and keys agree; any residual is "
                    "listed verbatim in unmatched.json (currently %d + %d)"
                    % (len(unmatched_f06), len(unmatched_g01))
                ),
            },
        },
        "output_counts": {
            "callable_signatures_keyed": len(entries),
            "by_kind": dict(sorted(by_kind.items())),
            "by_source": dict(sorted(by_source.items())),
            "duplicate_canonical_keys": 0,
            "unmatched_zsb_f06_callables_without_g01_declaration": (
                len(unmatched_f06)
            ),
            "unmatched_zsb_g01_callable_declarations_without_f06_record": (
                len(unmatched_g01)
            ),
            "unmatched_items_total": len(unmatched_f06) + len(unmatched_g01),
            "out_of_scope_zsb_g01_non_callable_declarations": len(out_of_scope),
        },
    }

    payloads = (
        ("callable_signatures.json", doc),
        ("unmatched.json", unmatched_doc),
        ("summary.json", summary),
    )
    for name, payload in payloads:
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h01"
        with open(tmp_target, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=2, sort_keys=True)
            fh.write("\n")
        os.replace(tmp_target, target)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--repo", required=True, help="git work tree / clone of the repo")
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT,
                    help="mailbox commit holding the frozen inputs")
    ap.add_argument("--out-dir", required=True, help="output directory")
    args = ap.parse_args(argv)

    if git(args.repo, "rev-parse", "--is-inside-work-tree",
           ok_fail=True).stdout.strip() != "true":
        fail("%s is not a git work tree" % args.repo)
    proc = git(args.repo, "rev-parse", "--verify", "--quiet",
               "%s^{commit}" % args.mailbox, ok_fail=True)
    if proc.returncode != 0:
        fail("mailbox commit %s not found in %s" % (args.mailbox, args.repo))
    resolved = git(args.repo, "rev-parse", args.mailbox).stdout.strip()
    if args.mailbox == MAILBOX_BASE_COMMIT and resolved != MAILBOX_BASE_COMMIT:
        fail("mailbox commit resolved to %s, pinned %s"
             % (resolved, MAILBOX_BASE_COMMIT))

    # If the checkout sits exactly at the mailbox commit, the frozen inputs
    # on disk must be the frozen bytes too (refuses uncommitted tampering of
    # a plain checkout; a checkout at any other commit is judged solely by
    # the pinned mailbox blobs extracted below).
    head_now = git(args.repo, "rev-parse", "HEAD").stdout.strip()
    if head_now == resolved:
        for path, pin, _task in INPUT_PINS:
            wt = os.path.join(args.repo, path)
            if not os.path.isfile(wt):
                fail("working tree at mailbox commit is missing input %s" % path)
            got = sha256_file(wt)
            if got != pin:
                fail(
                    "working-tree input %s hashes to %s, pinned %s"
                    % (path, got, pin)
                )

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    docs = {}
    for path, _pin, task in INPUT_PINS:
        with open(extracted[path], "r", encoding="utf-8") as fh:
            try:
                docs[task] = json.load(fh)
            except json.JSONDecodeError as exc:
                fail("%s input is not valid JSON: %s" % (task, exc))

    check_f06(docs["ZSB-F06"])
    check_g01(docs["ZSB-G01"])

    entries, unmatched_f06, unmatched_g01, out_of_scope = build(
        docs["ZSB-F06"], docs["ZSB-G01"]
    )
    emit(args.out_dir, entries, unmatched_f06, unmatched_g01, out_of_scope,
         docs["ZSB-F06"], docs["ZSB-G01"])
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h01: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
