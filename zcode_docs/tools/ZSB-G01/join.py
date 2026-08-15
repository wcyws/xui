#!/usr/bin/env python3
"""ZSB-G01 — Go declaration lookup (exact canonical-identity join).

Joins the two accepted navigation bundles

  * ZSB-F13  zcode_docs/artifacts/ZSB-F13/callables.json  (callable + non-callable declarations)
  * ZSB-F14  zcode_docs/artifacts/ZSB-F14/types.json      (named type dossiers)

into ONE declaration lookup keyed by canonical

    package_path | receiver | name | kind | file:line:column

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. Both frozen inputs are extracted from the pinned mailbox commit's blobs
     (never from a mutable working tree) into a task-private mktemp scratch
     dir (removed on exit) and their SHA-256 must equal the frozen pins.
  3. Both inputs parse as JSON and pass structural integrity checks
     (canonical/declaration field agreement, record-key format rebuild,
     full-identity uniqueness inside every keyed section, declared-count
     reconciliation for ZSB-F14).

Join rules (mechanical; no name-only joins, no fallbacks):

  * ZSB-F13 kind=type records join ZSB-F14 type dossiers only on EXACT
    canonical identity: package_path + receiver('') + name AND exact
    position agreement (file, line, column).
  * Same package_path + name with a position disagreement is a hard stop
    (inconsistent frozen inputs -> exit 1, no output).
  * An input record with no exact counterpart on the other side is keyed
    standalone from its own single source AND listed verbatim under
    `unmatched` with evidence; nothing is dropped and nothing is guessed.
  * Canonical kind of a joined type declaration is the ZSB-F14 fine-grained
    kind (alias/basic/interface/signature/struct); the ZSB-F13 coarse
    classification kind=type is preserved inside the entry. func/method and
    const/var records keep their ZSB-F13 kind.
  * ZSB-F13 synthetic <package-init> pseudo-records are NOT declarations:
    they are never keyed and are accounted verbatim under `classifications`.

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, no timestamps, no host paths,
no environment data, no runtime versions. Two fresh runs are byte-identical.

Usage: join.py --repo <repo> [--mailbox <sha>] [--out-dir <dir>]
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

TASK_ID = "ZSB-G01"
GENERATOR = "zcode_docs/tools/ZSB-G01"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-G01 source-checks (issue #504 frozen contract); "
    "all production and test .go files at this commit are byte-identical to the "
    "ZSB-F13/ZSB-F14 producer source bases"
)
MAILBOX_BASE_COMMIT = "ca797b86661a501ec52a2206d69280186d3ec42c"

INPUT_CALLABLES = "zcode_docs/artifacts/ZSB-F13/callables.json"
INPUT_TYPES = "zcode_docs/artifacts/ZSB-F14/types.json"
INPUT_PINS = [
    (INPUT_CALLABLES, "0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4", "ZSB-F13"),
    (INPUT_TYPES, "7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2", "ZSB-F14"),
]

CALLABLE_KINDS = ("func", "method")
NON_CALLABLE_KINDS = ("const", "type", "var")
TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct")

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


# ---------------------------------------------------------------------------
# Gate step 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-g01-inputs-")
    atexit.register(shutil.rmtree, scratch, ignore_errors=True)
    extracted = {}
    for path, pin, task in INPUT_PINS:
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
            fail(
                "hash mismatch for %s: got %s, pinned %s" % (path, got, pin)
            )
        extracted[path] = target
    return extracted


# ---------------------------------------------------------------------------
# Gate step 3: structural integrity of both inputs (from frozen bytes only)
# ---------------------------------------------------------------------------

def f13_record_key(can, occurrence=None):
    if can["receiver"]:
        key = "%s:%s:%s:%s" % (
            can["package_path"], can["receiver"], can["name"], can["kind"],
        )
    else:
        key = "%s::%s:%s" % (can["package_path"], can["name"], can["kind"])
    if occurrence is not None:
        key = "%s#%d" % (key, occurrence)
    return key


def check_f13(doc):
    for section in ("callables", "init_callers", "meta", "non_callable_declarations"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-F13 malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-F13":
        fail("ZSB-F13 malformed: meta.task_id != ZSB-F13")

    seen = {}
    for key, rec in doc["callables"].items():
        can = rec.get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-F13 callable %r: missing canonical" % key)
        if can.get("kind") not in CALLABLE_KINDS:
            fail("ZSB-F13 callable %r: bad kind %r" % (key, can.get("kind")))
        for f in ("package_path", "receiver", "name"):
            if not isinstance(can.get(f), str):
                fail("ZSB-F13 callable %r: canonical.%s not a string" % (key, f))
        decl = rec.get("declaration")
        if not isinstance(decl, dict):
            fail("ZSB-F13 callable %r: missing declaration" % key)
        if not isinstance(decl.get("file"), str) or not decl["file"]:
            fail("ZSB-F13 callable %r: bad declaration.file" % key)
        for f in ("line", "column"):
            if not is_int(decl.get(f)) or decl[f] < 1:
                fail("ZSB-F13 callable %r: bad declaration.%s" % (key, f))
        for f in ("package_path", "receiver", "name", "kind"):
            if decl.get(f) != can[f]:
                fail(
                    "ZSB-F13 callable %r: declaration.%s disagrees with canonical"
                    % (key, f)
                )
        if key != f13_record_key(can):
            fail("ZSB-F13 callable key %r does not rebuild from canonical" % key)
        ident = (
            can["package_path"], can["receiver"], can["name"], can["kind"],
            decl["file"], decl["line"], decl["column"],
        )
        if ident in seen:
            fail("ZSB-F13 duplicate full identity: %r vs %r" % (key, seen[ident]))
        seen[ident] = key

    for key, rec in doc["non_callable_declarations"].items():
        can = rec.get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-F13 non-callable %r: missing canonical" % key)
        if can.get("kind") not in NON_CALLABLE_KINDS:
            fail("ZSB-F13 non-callable %r: bad kind %r" % (key, can.get("kind")))
        for f in ("package_path", "receiver", "name"):
            if not isinstance(can.get(f), str):
                fail("ZSB-F13 non-callable %r: canonical.%s not a string" % (key, f))
        if can["kind"] == "type" and can["receiver"] != "":
            fail("ZSB-F13 type record %r with non-empty receiver" % key)
        decl = rec.get("declaration")
        if not isinstance(decl, dict):
            fail("ZSB-F13 non-callable %r: missing declaration" % key)
        if not isinstance(decl.get("file"), str) or not decl["file"]:
            fail("ZSB-F13 non-callable %r: bad declaration.file" % key)
        for f in ("line", "column"):
            if not is_int(decl.get(f)) or decl[f] < 1:
                fail("ZSB-F13 non-callable %r: bad declaration.%s" % (key, f))
        base = f13_record_key(can)
        if key != base:
            m = re.fullmatch(re.escape(base) + r"#([0-9]+)", key)
            if not m or not rec.get("duplicate_canonical_key"):
                fail("ZSB-F13 non-callable key %r does not rebuild from canonical" % key)
        ident = (
            can["package_path"], can["receiver"], can["name"], can["kind"],
            decl["file"], decl["line"], decl["column"],
        )
        if ident in seen:
            fail("ZSB-F13 duplicate full identity: %r vs %r" % (key, seen[ident]))
        seen[ident] = key

    for key, rec in doc["init_callers"].items():
        if rec.get("synthetic") is not True or rec.get("kind") != "init":
            fail("ZSB-F13 init_caller %r: not a synthetic init record" % key)


def check_f14(doc):
    for section in ("classifications", "counts", "meta", "types", "unmatched"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-F14 malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-F14":
        fail("ZSB-F14 malformed: meta.task_id != ZSB-F14")

    by_kind = {}
    seen = {}
    for key, rec in doc["types"].items():
        for f in ("package_path", "name", "file"):
            if not isinstance(rec.get(f), str) or not rec[f]:
                fail("ZSB-F14 type %r: bad %s" % (key, f))
        if rec.get("kind") not in TYPE_KINDS:
            fail("ZSB-F14 type %r: bad kind %r" % (key, rec.get("kind")))
        for f in ("line", "column"):
            if not is_int(rec.get(f)) or rec[f] < 1:
                fail("ZSB-F14 type %r: bad %s" % (key, f))
        if key != "%s.%s" % (rec["package_path"], rec["name"]):
            fail("ZSB-F14 canonical_key %r does not rebuild from identity" % key)
        by_kind[rec["kind"]] = by_kind.get(rec["kind"], 0) + 1
        ident = (
            rec["package_path"], "", rec["name"], rec["kind"],
            rec["file"], rec["line"], rec["column"],
        )
        if ident in seen:
            fail("ZSB-F14 duplicate full identity: %r vs %r" % (key, seen[ident]))
        seen[ident] = key

    counts = doc["counts"]
    if counts.get("canonical_type_count") != len(doc["types"]):
        fail("ZSB-F14 counts.canonical_type_count does not reconcile")
    if dict(counts.get("by_kind") or {}) != by_kind:
        fail("ZSB-F14 counts.by_kind does not reconcile with type records")

    sig = doc["classifications"].get("zsb_e02_signature_nodes")
    if not isinstance(sig, dict):
        fail("ZSB-F14 malformed: missing zsb_e02_signature_nodes classification")
    recon = (doc["counts"].get("reconciliation") or {}).get(
        "zsb_e02_signature_nodes"
    )
    if not isinstance(recon, dict):
        fail("ZSB-F14 malformed: missing signature-node reconciliation counts")
    if sig.get("func_count") + sig.get("method_count") != recon.get("total"):
        fail("ZSB-F14 signature-node classification counts do not reconcile")
    if recon.get("keyed") != 0 or recon.get("total") != recon.get(
        "classified_not_a_named_type"
    ):
        fail("ZSB-F14 signature-node reconciliation counts do not reconcile")
    anon = doc["classifications"].get("zsb_e04_anonymous_structs")
    if not isinstance(anon, dict):
        fail("ZSB-F14 malformed: missing zsb_e04_anonymous_structs classification")


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def canonical_key(package_path, receiver, name, kind, pos):
    return "%s|%s|%s|%s|%s:%d:%d" % (
        package_path, receiver, name, kind, pos["file"], pos["line"], pos["column"],
    )


def f13_navigation(rec, is_callable):
    nav = {
        "production_reference_count": rec["production_references"]["count"],
        "test_reference_count": rec["test_references"]["count"],
    }
    if is_callable:
        nav["caller_count"] = rec["callers"]["caller_count"]
        nav["distinct_callee_count"] = rec["callees"]["distinct_callee_count"]
        nav["unresolved_call_count"] = rec["unresolved_calls"]["count"]
    return nav


def f14_navigation(rec):
    deps = rec.get("dependencies") or {}
    nav = {}
    for edge in ("incoming", "outgoing"):
        block = deps.get(edge)
        if isinstance(block, dict) and isinstance(block.get("items"), list):
            nav["%s_edge_count" % edge] = len(block["items"])
    nx = deps.get("non_xui_references")
    if isinstance(nx, dict) and isinstance(nx.get("items"), list):
        nav["non_xui_reference_count"] = len(nx["items"])
    sf = rec.get("struct_fields")
    if isinstance(sf, dict) and is_int(sf.get("field_count")):
        nav["field_count"] = sf["field_count"]
    decl = rec.get("declaration") or {}
    e05 = decl.get("zsb_e05")
    if isinstance(e05, dict):
        erec = e05.get("record") or {}
        if is_int(erec.get("expanded_method_count")):
            nav["expanded_interface_method_count"] = erec["expanded_method_count"]
    sat = rec.get("satisfaction") or {}
    for side in ("implemented_by", "implements"):
        block = sat.get(side)
        if isinstance(block, dict) and isinstance(block.get("items"), list):
            nav["%s_item_count" % side] = len(block["items"])
    return nav


def build(f13, f14):
    declarations = {}
    unmatched_f13 = []
    unmatched_f14 = []
    dup = []

    def put(entry, origin):
        key = entry["canonical_key_for_insert"]
        del entry["canonical_key_for_insert"]
        if key in declarations:
            dup.append((key, origin))
            return
        declarations[key] = entry

    # --- ZSB-F13 callables (func/method) -----------------------------------
    for key, rec in sorted(f13["callables"].items()):
        can = rec["canonical"]
        decl = rec["declaration"]
        pos = {"file": decl["file"], "line": decl["line"], "column": decl["column"]}
        entry = {
            "canonical": {
                "package_path": can["package_path"],
                "receiver": can["receiver"],
                "name": can["name"],
                "kind": can["kind"],
                "position": pos,
            },
            "sources": ["ZSB-F13"],
            "record_keys": {"zsb_f13": key, "zsb_f14": None},
            "classifications": {"zsb_f13_kind": can["kind"], "zsb_f14_kind": None},
            "navigation": {
                "zsb_f13": f13_navigation(rec, is_callable=True),
            },
            "canonical_key_for_insert": canonical_key(
                can["package_path"], can["receiver"], can["name"], can["kind"], pos
            ),
        }
        put(entry, "ZSB-F13 callables %r" % key)

    # --- ZSB-F13 non-callables; kind=type attempts the exact F14 join ------
    joined_type_keys = {}
    for key, rec in sorted(f13["non_callable_declarations"].items()):
        can = rec["canonical"]
        decl = rec["declaration"]
        pos = {"file": decl["file"], "line": decl["line"], "column": decl["column"]}
        ident = (can["package_path"], can["name"])
        f14_rec = None
        if can["kind"] == "type":
            f14_rec = f14["types"].get("%s.%s" % ident)
            if f14_rec is not None:
                f14_pos = {
                    "file": f14_rec["file"],
                    "line": f14_rec["line"],
                    "column": f14_rec["column"],
                }
                if f14_pos != pos:
                    fail(
                        "position disagreement at %s.%s: ZSB-F13 %s vs ZSB-F14 %s"
                        % (can["package_path"], can["name"], pos, f14_pos)
                    )
                joined_type_keys["%s.%s" % ident] = key
        kind = f14_rec["kind"] if f14_rec is not None else can["kind"]
        entry = {
            "canonical": {
                "package_path": can["package_path"],
                "receiver": can["receiver"],
                "name": can["name"],
                "kind": kind,
                "position": pos,
            },
            "sources": ["ZSB-F13", "ZSB-F14"] if f14_rec is not None else ["ZSB-F13"],
            "record_keys": {
                "zsb_f13": key,
                "zsb_f14": ("%s.%s" % ident) if f14_rec is not None else None,
            },
            "classifications": {
                "zsb_f13_kind": can["kind"],
                "zsb_f14_kind": f14_rec["kind"] if f14_rec is not None else None,
            },
            "navigation": {"zsb_f13": f13_navigation(rec, is_callable=False)},
        }
        if f14_rec is not None:
            entry["navigation"]["zsb_f14"] = f14_navigation(f14_rec)
        if can["kind"] == "type" and f14_rec is None:
            unmatched_f13.append(
                {
                    "canonical": {
                        "package_path": can["package_path"],
                        "receiver": can["receiver"],
                        "name": can["name"],
                        "kind": can["kind"],
                        "position": pos,
                    },
                    "canonical_key": canonical_key(
                        can["package_path"], can["receiver"], can["name"],
                        can["kind"], pos,
                    ),
                    "sources": ["ZSB-F13"],
                    "record_keys": {"zsb_f13": key, "zsb_f14": None},
                    "evidence": (
                        "no ZSB-F14 type dossier at package %s name %s "
                        "(exact identity join failed; keyed standalone from "
                        "ZSB-F13 only, never joined by name fallback)"
                        % (can["package_path"], can["name"])
                    ),
                }
            )
        entry["canonical_key_for_insert"] = canonical_key(
            can["package_path"], can["receiver"], can["name"], kind, pos
        )
        put(entry, "ZSB-F13 non_callable_declarations %r" % key)

    # --- ZSB-F14 types not consumed by a join ------------------------------
    for key, rec in sorted(f14["types"].items()):
        if key in joined_type_keys:
            continue
        pos = {"file": rec["file"], "line": rec["line"], "column": rec["column"]}
        ckey = canonical_key(
            rec["package_path"], "", rec["name"], rec["kind"], pos
        )
        entry = {
            "canonical": {
                "package_path": rec["package_path"],
                "receiver": "",
                "name": rec["name"],
                "kind": rec["kind"],
                "position": pos,
            },
            "sources": ["ZSB-F14"],
            "record_keys": {"zsb_f13": None, "zsb_f14": key},
            "classifications": {"zsb_f13_kind": None, "zsb_f14_kind": rec["kind"]},
            "navigation": {"zsb_f14": f14_navigation(rec)},
            "canonical_key_for_insert": ckey,
        }
        put(entry, "ZSB-F14 types %r" % key)
        unmatched_f14.append(
            {
                "canonical": dict(entry["canonical"]),
                "canonical_key": ckey,
                "sources": ["ZSB-F14"],
                "record_keys": {"zsb_f13": None, "zsb_f14": key},
                "evidence": (
                    "no ZSB-F13 kind=type record at package %s name %s "
                    "(exact identity join failed; keyed standalone from "
                    "ZSB-F14 only, never joined by name fallback)"
                    % (rec["package_path"], rec["name"])
                ),
            }
        )

    if dup:
        fail("duplicate canonical declaration key: %r" % dup[0][0])

    unmatched_f13.sort(key=lambda i: i["canonical_key"])
    unmatched_f14.sort(key=lambda i: i["canonical_key"])

    classifications = {
        "zsb_f13_init_callers": {
            "classification": (
                "ZSB-F13 synthetic <package-init> pseudo-records are package "
                "initialization call-graph nodes, not Go declarations: they carry "
                "no declaration position, are never keyed by ZSB-G01, and are "
                "accounted here verbatim so no input record is silently dropped"
            ),
            "count": len(f13["init_callers"]),
            "items": [
                {
                    "record_key": key,
                    "package_path": rec["package_path"],
                    "name": rec["name"],
                    "kind": rec["kind"],
                    "synthetic": rec["synthetic"],
                    "synthetic_note": rec.get("synthetic_note"),
                    "distinct_callee_count": rec["callees"]["distinct_callee_count"],
                    "unresolved_call_count": rec["unresolved_calls"]["count"],
                }
                for key, rec in sorted(f13["init_callers"].items())
            ],
        },
        "zsb_f14_signature_nodes": {
            "classification": f14["classifications"]["zsb_e02_signature_nodes"][
                "classification"
            ],
            "func_count": f14["classifications"]["zsb_e02_signature_nodes"][
                "func_count"
            ],
            "method_count": f14["classifications"]["zsb_e02_signature_nodes"][
                "method_count"
            ],
            "note": (
                "preserved verbatim from ZSB-F14: these func/method nodes are "
                "classified as not named types; ZSB-G01 keys them as "
                "declarations from ZSB-F13 (identity is count-reconciled, not "
                "record-joined: ZSB-F14 emits no per-node list)"
            ),
        },
        "zsb_f14_anonymous_structs": {
            "classification": f14["classifications"]["zsb_e04_anonymous_structs"][
                "classification"
            ],
            "count": len(
                f14["classifications"]["zsb_e04_anonymous_structs"]["items"]
            ),
            "note": (
                "preserved verbatim from ZSB-F14: anonymous structs carry no "
                "package-level name and no canonical declaration identity; "
                "never keyed by ZSB-F14 or ZSB-G01"
            ),
        },
    }
    return declarations, unmatched_f13, unmatched_f14, classifications


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(f13, f14):
    f13m = f13["meta"]
    f14m = f14["meta"]
    return [
        {
            "task_id": "ZSB-F13",
            "artifact_path": INPUT_CALLABLES,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": f13m["generator"],
            "producer_declared_source_base": f13m["source_base_commit"],
            "producer_mailbox_base": f13m["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-F14",
            "artifact_path": INPUT_TYPES,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer_generator": f14m["generator"],
            "producer_declared_batch_source_base": f14m["declared_batch_source_base"],
            "producer_mailbox_base": f14m["mailbox_base"],
        },
    ]


def emit(out_dir, declarations, unmatched_f13, unmatched_f14, classifications,
         f13, f14):
    os.makedirs(out_dir, exist_ok=True)

    by_kind = {}
    by_source = {"ZSB-F13 only": 0, "ZSB-F14 only": 0, "ZSB-F13+ZSB-F14": 0}
    for entry in declarations.values():
        k = entry["canonical"]["kind"]
        by_kind[k] = by_kind.get(k, 0) + 1
        srcs = entry["sources"]
        if len(srcs) == 2:
            by_source["ZSB-F13+ZSB-F14"] += 1
        elif srcs == ["ZSB-F13"]:
            by_source["ZSB-F13 only"] += 1
        else:
            by_source["ZSB-F14 only"] += 1

    doc = {
        "meta": {
            "task_id": TASK_ID,
            "generator": GENERATOR,
            "source_base_commit": SOURCE_BASE_COMMIT,
            "source_base_commit_role": SOURCE_BASE_ROLE,
            "mailbox_base_commit": MAILBOX_BASE_COMMIT,
            "runtime": "python3 stdlib only (pure join; no Go compilation)",
            "determinism": (
                "output depends only on the frozen input bytes: JSON with all "
                "object keys sorted, arrays sorted by canonical key or site "
                "position, indent 2, trailing newline; no timestamps, host "
                "paths, environment data or runtime versions; two fresh runs "
                "are byte-identical"
            ),
            "scope_note": (
                "navigation lookup only; this bundle adds no correctness, "
                "completion, coverage, ownership or architecture conclusion"
            ),
            "inputs": input_meta(f13, f14),
            "canonical_key_model": (
                "package_path|receiver|name|kind|file:line:column; the kind of "
                "a type declaration joined across bundles is the ZSB-F14 "
                "fine-grained kind (alias/basic/interface/signature/struct) "
                "with the ZSB-F13 coarse classification preserved inside the "
                "entry; func/method and const/var keep their ZSB-F13 kind"
            ),
            "join_model": {
                "join_rule": (
                    "exact canonical identity only: package_path + receiver('') "
                    "+ name AND exact position agreement (file, line, column); "
                    "name-only matching is never performed"
                ),
                "joined_sections": (
                    "ZSB-F13 non_callable_declarations kind=type <-> ZSB-F14 types"
                ),
                "single_source_sections": (
                    "ZSB-F13 callables (func/method) and ZSB-F13 "
                    "non_callable_declarations kind=const/var are keyed from "
                    "ZSB-F13 alone: ZSB-F14 contains no callable or const/var "
                    "declaration records by construction"
                ),
                "position_disagreement": (
                    "hard stop: same package_path+name with a differing "
                    "file/line/column means inconsistent frozen inputs; exit 1, "
                    "no output"
                ),
                "duplicate_canonical_key": (
                    "hard stop: two input records mapping to the same canonical "
                    "package/receiver/name/kind/position; exit 1, no output"
                ),
                "synthetic_init_callers": (
                    "ZSB-F13 <package-init> pseudo-records are not "
                    "declarations; never keyed; accounted verbatim under "
                    "classifications"
                ),
                "guessed_joins": "none",
            },
        },
        "counts": {
            "declarations_keyed": len(declarations),
            "by_kind": dict(sorted(by_kind.items())),
            "by_source": dict(sorted(by_source.items())),
            "joined_f13_type_to_f14_type": by_source["ZSB-F13+ZSB-F14"],
            "unmatched": {
                "zsb_f13_type_records_without_f14_type": len(unmatched_f13),
                "zsb_f14_types_without_f13_type_record": len(unmatched_f14),
            },
        },
        "declarations": dict(sorted(declarations.items())),
        "unmatched": {
            "zsb_f13_type_records_without_f14_type": {
                "count": len(unmatched_f13),
                "items": unmatched_f13,
            },
            "zsb_f14_types_without_f13_type_record": {
                "count": len(unmatched_f14),
                "items": unmatched_f14,
            },
        },
        "classifications": classifications,
    }

    summary = {
        "meta": {
            "task_id": TASK_ID,
            "generator": GENERATOR,
            "source_base_commit": SOURCE_BASE_COMMIT,
            "mailbox_base_commit": MAILBOX_BASE_COMMIT,
            "inputs": input_meta(f13, f14),
            "runtime": "python3 stdlib only (pure join; no Go compilation)",
            "determinism": (
                "byte-identical across fresh isolated runs; see "
                "declarations.json meta.determinism"
            ),
        },
        "input_reconciliation": {
            "zsb_f13": {
                "callable_records": len(f13["callables"]),
                "callable_records_keyed": sum(
                    1 for e in declarations.values()
                    if e["record_keys"]["zsb_f13"] in f13["callables"]
                ),
                "non_callable_records": len(f13["non_callable_declarations"]),
                "non_callable_records_keyed": sum(
                    1 for e in declarations.values()
                    if e["record_keys"]["zsb_f13"]
                    in f13["non_callable_declarations"]
                ),
                "non_callable_by_kind": dict(sorted(
                    (k, sum(
                        1 for r in f13["non_callable_declarations"].values()
                        if r["canonical"]["kind"] == k
                    ))
                    for k in NON_CALLABLE_KINDS
                )),
                "synthetic_init_callers": len(f13["init_callers"]),
                "synthetic_init_callers_keyed": 0,
                "dropped_records": 0,
            },
            "zsb_f14": {
                "type_records": len(f14["types"]),
                "type_records_keyed": sum(
                    1 for e in declarations.values()
                    if e["record_keys"]["zsb_f14"] in f14["types"]
                ),
                "types_by_kind": dict(sorted(
                    (k, sum(
                        1 for r in f14["types"].values() if r["kind"] == k
                    ))
                    for k in TYPE_KINDS
                )),
                "preserved_source_unmatched_counts": dict(sorted(
                    (k, v.get("count",
                              len(v["items"]) if isinstance(v.get("items"), list)
                              else None))
                    for k, v in f14["unmatched"].items()
                )),
                "dropped_records": 0,
            },
            "cross_bundle": {
                "f13_kind_type_records": sum(
                    1 for r in f13["non_callable_declarations"].values()
                    if r["canonical"]["kind"] == "type"
                ),
                "f14_type_dossiers": len(f14["types"]),
                "joined_exact_identity": by_source["ZSB-F13+ZSB-F14"],
                "f13_signature_node_count_reconciliation": {
                    "zsb_f13_callable_records": len(f13["callables"]),
                    "zsb_f14_classified_signature_nodes": (
                        f14["classifications"]["zsb_e02_signature_nodes"][
                            "func_count"
                        ]
                        + f14["classifications"]["zsb_e02_signature_nodes"][
                            "method_count"
                        ]
                    ),
                    "note": (
                        "count-level identity check only (ZSB-F14 emits no "
                        "per-node signature list); never a record join"
                    ),
                },
            },
        },
        "output_counts": {
            "declarations_keyed": len(declarations),
            "by_kind": dict(sorted(by_kind.items())),
            "by_source": dict(sorted(by_source.items())),
            "duplicate_canonical_keys": 0,
            "unmatched_zsb_f13_type_records_without_f14_type": len(unmatched_f13),
            "unmatched_zsb_f14_types_without_f13_type_record": len(unmatched_f14),
            "unmatched_items_total": len(unmatched_f13) + len(unmatched_f14),
        },
    }

    for name, payload in (("declarations.json", doc), ("summary.json", summary)):
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-g01"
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
        fail("mailbox commit resolved to %s, pinned %s" % (resolved, MAILBOX_BASE_COMMIT))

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
    with open(extracted[INPUT_CALLABLES], "r", encoding="utf-8") as fh:
        try:
            f13 = json.load(fh)
        except json.JSONDecodeError as exc:
            fail("ZSB-F13 input is not valid JSON: %s" % exc)
    with open(extracted[INPUT_TYPES], "r", encoding="utf-8") as fh:
        try:
            f14 = json.load(fh)
        except json.JSONDecodeError as exc:
            fail("ZSB-F14 input is not valid JSON: %s" % exc)

    check_f13(f13)
    check_f14(f14)

    declarations, unmatched_f13, unmatched_f14, classifications = build(f13, f14)
    emit(args.out_dir, declarations, unmatched_f13, unmatched_f14,
         classifications, f13, f14)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-g01: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
