#!/usr/bin/env python3
"""ZSB-H04 — Go constant-use callable navigation (exact-identity join).

Joins the accepted frozen artifacts

  * ZSB-G02  zcode_docs/artifacts/ZSB-G02/constants.json   (constant dossiers + unresolved dynamic references)
  * ZSB-G02  zcode_docs/artifacts/ZSB-G02/unmatched.json   (producer unmatched records)
  * ZSB-G01  zcode_docs/artifacts/ZSB-G01/declarations.json (declaration lookup universe)

into ONE constant-use callable navigation bundle: every constant declaration
and every use position mapped to the enclosing callable/type declaration of
the ZSB-G01 canonical universe, with a reverse per-callable index.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. If HEAD is the mailbox commit, every frozen input on disk must hash to
     its pin (refuses uncommitted tampering of a plain checkout).
  3. All three frozen inputs are extracted from the pinned mailbox commit's
     blobs (never from a mutable working tree) into a task-private mktemp
     scratch dir (removed on exit); SHA-256 must equal the frozen pins; all
     must parse as JSON and pass structural integrity checks (record-key
     rebuild, declared-count reconciliation, joined-flag consistency).

Join rules (mechanical; no name-only joins, no fallbacks):

  * constant declaration -> ZSB-G01 const declaration on the exact identity
    package_path + receiver('') + name + kind='const' AND exact position
    agreement (file, line, column).
  * enclosing/use-site/unresolved-site callable -> ZSB-G01 func/method
    declaration on canonical package_path + receiver + name + kind AND exact
    declaration position agreement.
  * typed-constant type identity (ZSB-F14 canonical key package_path.Name)
    -> ZSB-G01 type declaration carrying the same ZSB-F14 record key, with
    package/name and position agreement.
  * A ZSB-G02-joined identity that fails its ZSB-G01 lookup is a hard stop
    (inconsistent frozen inputs -> exit 1, no output).
  * Everything ZSB-G02 left unmatched stays unmatched: producer facts
    (dynamic references, package-scope/local scope classification, the 213
    producer-unmatched records) are preserved verbatim and re-stated as
    ZSB-H04 join dispositions with the producer reason copied verbatim.
  * The joined package-level constants must be exactly the ZSB-G01 const
    universe (set equality in both directions).

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh runs are byte-identical.

Usage: join.py --repo <repo> [--mailbox <sha>] [--out-dir <dir>]
"""

import argparse
import atexit
import copy
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

TASK_ID = "ZSB-H04"
GENERATOR = "zcode_docs/tools/ZSB-H04"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H04 source-checks (issue #528 frozen "
    "contract); the ZSB-G02 batch source base and all producer source bases "
    "hold byte-identical production .go files at this commit"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

INPUT_G02_CONSTANTS = "zcode_docs/artifacts/ZSB-G02/constants.json"
INPUT_G02_UNMATCHED = "zcode_docs/artifacts/ZSB-G02/unmatched.json"
INPUT_G01_DECLARATIONS = "zcode_docs/artifacts/ZSB-G01/declarations.json"
INPUT_PINS = [
    (INPUT_G02_CONSTANTS,
     "f582e07483e34c5a44f15de1fe6c646c2a77303cde7736b2443354f9b3212b5e",
     "ZSB-G02"),
    (INPUT_G02_UNMATCHED,
     "c4c18e0731b06f6ea2bdd3a0f195696573367fe0cbd73874bc3f0aa4e57dcff7",
     "ZSB-G02"),
    (INPUT_G01_DECLARATIONS,
     "68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2",
     "ZSB-G01"),
]

CALLABLE_KINDS = ("func", "method")
PRODUCER_UNMATCHED_SECTIONS = (
    "f13_callable_identity_of_unresolved_site",
    "f13_callable_identity_of_use_site",
    "f13_constant_declaration_identity",
    "f13_enclosing_callable_identity",
    "f14_type_identity",
    "unresolved_referenced_constant_identity",
)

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


def pos_tuple(d):
    return (d["file"], d["line"], d["column"])


# ---------------------------------------------------------------------------
# Gate step 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h04-inputs-")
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
# Gate step 3: structural integrity of all three inputs (frozen bytes only)
# ---------------------------------------------------------------------------

def check_g02_constants(doc):
    for section in ("constants", "counts", "meta", "unresolved_dynamic"):
        if not isinstance(doc.get(section), (list, dict)):
            fail("ZSB-G02 constants.json malformed: missing section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-G02":
        fail("ZSB-G02 constants.json malformed: meta.task_id != ZSB-G02")
    counts = doc["counts"]
    if counts.get("f05_constants") != len(doc["constants"]):
        fail("ZSB-G02 counts.f05_constants does not reconcile")
    if counts.get("f05_use_sites") is not None:
        total = sum(len(r["navigation"]["uses"]) for r in doc["constants"])
        if counts["f05_use_sites"] != total:
            fail("ZSB-G02 counts.f05_use_sites does not reconcile")
    if counts.get("f05_unresolved_items") != len(doc["unresolved_dynamic"]):
        fail("ZSB-G02 counts.f05_unresolved_items does not reconcile")

    seen_keys = set()
    for rec in doc["constants"]:
        decl = rec.get("declaration")
        nav = rec.get("navigation")
        facts = rec.get("facts")
        if not isinstance(decl, dict) or not isinstance(nav, dict) \
                or not isinstance(facts, dict):
            fail("ZSB-G02 constant %r: missing declaration/navigation/facts"
                 % rec.get("constant_key"))
        for f in ("file", "kind", "name", "package_path", "scope"):
            if not isinstance(decl.get(f), str) or not decl[f]:
                fail("ZSB-G02 constant %r: bad declaration.%s"
                     % (rec["constant_key"], f))
        if decl["kind"] != "const":
            fail("ZSB-G02 constant %r: declaration.kind != const"
                 % rec["constant_key"])
        for f in ("line", "column"):
            if not is_int(decl.get(f)) or decl[f] < 1:
                fail("ZSB-G02 constant %r: bad declaration.%s"
                     % (rec["constant_key"], f))
        want = "%s::%s@%s:%d:%d" % (
            decl["package_path"], decl["name"], decl["file"], decl["line"],
            decl["column"],
        )
        if rec["constant_key"] != want:
            fail("ZSB-G02 constant_key %r does not rebuild from declaration"
                 % rec["constant_key"])
        if rec["constant_key"] in seen_keys:
            fail("ZSB-G02 duplicate constant_key %r" % rec["constant_key"])
        seen_keys.add(rec["constant_key"])
        if not is_int(facts.get("use_count")) or facts["use_count"] < 0:
            fail("ZSB-G02 constant %r: bad facts.use_count"
                 % rec["constant_key"])
        if facts["use_count"] != len(nav["uses"]):
            fail("ZSB-G02 constant %r: facts.use_count disagrees with uses"
                 % rec["constant_key"])
        if decl["scope"] == "package_level":
            if facts.get("enclosing_function") is not None:
                fail("ZSB-G02 package-level constant %r carries an "
                     "enclosing_function" % rec["constant_key"])
            if nav.get("f13_enclosing_callable") is not None:
                fail("ZSB-G02 package-level constant %r carries an "
                     "f13_enclosing_callable" % rec["constant_key"])
        elif decl["scope"] == "local":
            if not isinstance(facts.get("enclosing_function"), dict) \
                    or not isinstance(nav.get("f13_enclosing_callable"), dict):
                fail("ZSB-G02 local constant %r missing enclosing callable "
                     "facts" % rec["constant_key"])
        else:
            fail("ZSB-G02 constant %r: unknown scope %r"
                 % (rec["constant_key"], decl["scope"]))
        for use in nav["uses"]:
            site = use.get("site")
            if not isinstance(site, dict):
                fail("ZSB-G02 constant %r: use without site"
                     % rec["constant_key"])
            for f in ("file", "context"):
                if not isinstance(site.get(f), str) or not site[f]:
                    fail("ZSB-G02 constant %r: bad site.%s"
                         % (rec["constant_key"], f))
            for f in ("line", "column"):
                if not is_int(site.get(f)) or site[f] < 1:
                    fail("ZSB-G02 constant %r: bad site.%s"
                         % (rec["constant_key"], f))
            if (use.get("f13_callable") is None) \
                    != (use.get("unmatched_reason") is not None):
                fail("ZSB-G02 constant %r: use callable/unmatched_reason "
                     "inconsistent" % rec["constant_key"])
            if use.get("f13_callable") is not None:
                check_f13_callable_ref(
                    use["f13_callable"],
                    "use of %r" % rec["constant_key"])

    for item in doc["unresolved_dynamic"]:
        site = item.get("site")
        if not isinstance(site, dict):
            fail("ZSB-G02 unresolved_dynamic item %r: missing site"
                 % item.get("index"))
        nav = item.get("navigation")
        if not isinstance(nav, dict):
            fail("ZSB-G02 unresolved_dynamic item %r: missing navigation"
                 % item.get("index"))
        for f in ("file", "context"):
            if not isinstance(site.get(f), str) or not site[f]:
                fail("ZSB-G02 unresolved_dynamic item %r: bad site.%s"
                     % (item.get("index"), f))
        for f in ("line", "column"):
            if not is_int(site.get(f)) or site[f] < 1:
                fail("ZSB-G02 unresolved_dynamic item %r: bad site.%s"
                     % (item.get("index"), f))
        for f in ("category", "const_name", "name_text"):
            if not isinstance(item.get(f), str) or not item[f]:
                fail("ZSB-G02 unresolved_dynamic item %r: bad %s"
                     % (item.get("index"), f))
        if (nav.get("f13_callable") is None) \
                != (nav.get("site_unmatched_reason") is not None):
            fail("ZSB-G02 unresolved_dynamic item %r: callable/reason "
                 "inconsistent" % item.get("index"))
        if nav.get("f13_callable") is not None:
            check_f13_callable_ref(
                nav["f13_callable"],
                "unresolved_dynamic item %r" % item.get("index"))


def check_f13_callable_ref(ref, where):
    if not isinstance(ref, dict):
        fail("ZSB-G02 %s: f13_callable is not an object" % where)
    if not isinstance(ref.get("canonical_key"), str) or not ref["canonical_key"]:
        fail("ZSB-G02 %s: f13_callable.canonical_key missing" % where)
    decl = ref.get("declaration")
    if not isinstance(decl, dict):
        fail("ZSB-G02 %s: f13_callable.declaration missing" % where)
    for f in ("file",):
        if not isinstance(decl.get(f), str) or not decl[f]:
            fail("ZSB-G02 %s: bad f13_callable.declaration.%s" % (where, f))
    for f in ("line", "column"):
        if not is_int(decl.get(f)) or decl[f] < 1:
            fail("ZSB-G02 %s: bad f13_callable.declaration.%s" % (where, f))
    parse_f13_callable_key(ref["canonical_key"], where)


def parse_f13_callable_key(key, where):
    """Parse an F13 callable canonical key `pkg::name:func` /
    `pkg:receiver:name:method` into (package_path, receiver, name, kind),
    round-trip checked."""
    if "::" in key:
        pkg, rest = key.split("::", 1)
        if ":" not in rest:
            fail("ZSB-G02 %s: cannot parse canonical key %r" % (where, key))
        name, kind = rest.rsplit(":", 1)
        receiver = ""
    else:
        parts = key.split(":")
        if len(parts) != 4:
            fail("ZSB-G02 %s: cannot parse canonical key %r" % (where, key))
        pkg, receiver, name, kind = parts
    if kind not in CALLABLE_KINDS:
        fail("ZSB-G02 %s: canonical key %r has non-callable kind" % (where, key))
    if not pkg or not name:
        fail("ZSB-G02 %s: canonical key %r has empty identity parts"
             % (where, key))
    rebuilt = ("%s::%s:%s" % (pkg, name, kind)) if not receiver else \
        ("%s:%s:%s:%s" % (pkg, receiver, name, kind))
    if rebuilt != key:
        fail("ZSB-G02 %s: canonical key %r does not round-trip"
             % (where, key))
    return pkg, receiver, name, kind


def check_g02_unmatched(doc):
    for section in ("counts", "meta", "unmatched"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G02 unmatched.json malformed: missing section %r"
                 % section)
    if doc["meta"].get("task_id") != "ZSB-G02":
        fail("ZSB-G02 unmatched.json malformed: meta.task_id != ZSB-G02")
    unmatched = doc["unmatched"]
    for section in PRODUCER_UNMATCHED_SECTIONS:
        if not isinstance(unmatched.get(section), list):
            fail("ZSB-G02 unmatched.json malformed: missing section %r"
                 % section)
        declared = doc["counts"].get(section)
        if declared is not None and declared != len(unmatched[section]):
            fail("ZSB-G02 unmatched.json counts.%s does not reconcile"
                 % section)


def check_g01(doc):
    for section in ("classifications", "counts", "declarations", "meta",
                    "unmatched"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G01 malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-G01":
        fail("ZSB-G01 malformed: meta.task_id != ZSB-G01")
    if doc["counts"].get("declarations_keyed") != len(doc["declarations"]):
        fail("ZSB-G01 counts.declarations_keyed does not reconcile")

    for key, rec in doc["declarations"].items():
        can = rec.get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-G01 declaration %r: missing canonical" % key)
        for f in ("package_path", "receiver", "name", "kind"):
            if not isinstance(can.get(f), str):
                fail("ZSB-G01 declaration %r: canonical.%s not a string"
                     % (key, f))
        pos = can.get("position")
        if not isinstance(pos, dict):
            fail("ZSB-G01 declaration %r: missing canonical.position" % key)
        if not isinstance(pos.get("file"), str) or not pos["file"]:
            fail("ZSB-G01 declaration %r: bad canonical.position.file" % key)
        for f in ("line", "column"):
            if not is_int(pos.get(f)) or pos[f] < 1:
                fail("ZSB-G01 declaration %r: bad canonical.position.%s"
                     % (key, f))
        want = "%s|%s|%s|%s|%s:%d:%d" % (
            can["package_path"], can["receiver"], can["name"], can["kind"],
            pos["file"], pos["line"], pos["column"],
        )
        if key != want:
            fail("ZSB-G01 declaration key %r does not rebuild from canonical"
                 % key)


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

F13_DUP_SUFFIX = re.compile(r"#([0-9]+)$")


def f13_base_key(record_key):
    if not record_key:
        return record_key
    return F13_DUP_SUFFIX.sub("", record_key)


class G01Index(object):
    """Exact-identity indexes over the ZSB-G01 declaration universe."""

    def __init__(self, g01):
        self.by_identity = {}
        self.by_f13 = {}
        self.by_f14 = {}
        self.const_universe = set()
        self.callable_universe = set()
        for key, rec in g01["declarations"].items():
            can = rec["canonical"]
            pos = can["position"]
            ident = (can["package_path"], can["receiver"], can["name"],
                     can["kind"], pos["file"], pos["line"], pos["column"])
            if ident in self.by_identity:
                fail("ZSB-G01 duplicate full identity: %r" % (ident,))
            self.by_identity[ident] = key
            rk = rec.get("record_keys") or {}
            f13 = rk.get("zsb_f13")
            if f13:
                f13_ident = (f13_base_key(f13), pos["file"], pos["line"],
                             pos["column"])
                if f13_ident in self.by_f13:
                    fail("ZSB-G01 duplicate f13 identity: %r" % (f13_ident,))
                self.by_f13[f13_ident] = key
            f14 = rk.get("zsb_f14")
            if f14:
                if f14 in self.by_f14:
                    fail("ZSB-G01 duplicate f14 record key: %r" % f14)
                self.by_f14[f14] = key
            if can["kind"] == "const":
                self.const_universe.add(key)
            elif can["kind"] in CALLABLE_KINDS:
                self.callable_universe.add(key)

    def lookup_identity(self, package_path, receiver, name, kind, decl_pos,
                        where):
        ident = (package_path, receiver, name, kind, decl_pos["file"],
                 decl_pos["line"], decl_pos["column"])
        return self.by_identity.get(ident)

    def lookup_f13(self, f13_key, decl_pos, where):
        f13_ident = (f13_base_key(f13_key), decl_pos["file"], decl_pos["line"],
                     decl_pos["column"])
        return self.by_f13.get(f13_ident)

    def require_callable(self, f13_ref, where):
        """Join a ZSB-G02 f13_callable reference to a ZSB-G01 callable.

        Returns the ZSB-G01 canonical key. Two independent lookups (parsed
        identity tuple and ZSB-F13 record key + position) must agree, or the
        inputs are inconsistent (hard stop)."""
        pkg, recv, name, kind = parse_f13_callable_key(
            f13_ref["canonical_key"], where)
        by_ident = self.lookup_identity(pkg, recv, name, kind,
                                        f13_ref["declaration"], where)
        by_f13 = self.lookup_f13(f13_ref["canonical_key"],
                                 f13_ref["declaration"], where)
        if by_ident is None or by_f13 is None:
            fail("%s: ZSB-G02 joined callable %r has no ZSB-G01 declaration "
                 "at exact identity (inconsistent frozen inputs)"
                 % (where, f13_ref["canonical_key"]))
        if by_ident != by_f13:
            fail("%s: callable identity lookup disagreement (%r vs %r)"
                 % (where, by_ident, by_f13))
        if by_ident not in self.callable_universe:
            fail("%s: joined ZSB-G01 key %r is not a callable"
                 % (where, by_ident))
        return by_ident


def site_sort_key(site):
    return (site["file"], site["line"], site["column"])


def build(g02c, g02u, g01):
    idx = G01Index(g01)

    constants = {}       # constant_key -> forward dossier
    callables = {}       # g01 canonical key -> reverse index entry
    h04_unmatched = {
        "constant_declaration": [],
        "use_site_callable": [],
        "unresolved_site_callable": [],
        "type_identity": [],
        "enclosing_callable": [],
    }
    # producer-unmatched mirrors for the zero-new-unmatched proof
    producer_unmatched_const = {
        it["constant_key"]
        for it in g02u["unmatched"]["f13_constant_declaration_identity"]
    }
    producer_unmatched_use = {
        (it["constant_key"], it["site"]["file"], it["site"]["line"],
         it["site"]["column"])
        for it in g02u["unmatched"]["f13_callable_identity_of_use_site"]
    }
    producer_unmatched_unresolved = {
        (it["site"]["file"], it["site"]["line"], it["site"]["column"],
         it["name_text"])
        for it in g02u["unmatched"][
            "f13_callable_identity_of_unresolved_site"]
    }
    producer_unmatched_type = {
        it["constant_key"]
        for it in g02u["unmatched"]["f14_type_identity"]
    }

    joined_const_keys = set()

    def reverse_callable(g01_key, g01):
        if g01_key not in callables:
            can = g01["declarations"][g01_key]["canonical"]
            pos = can["position"]
            callables[g01_key] = {
                "canonical": {
                    "package_path": can["package_path"],
                    "receiver": can["receiver"],
                    "name": can["name"],
                    "kind": can["kind"],
                    "position": dict(pos),
                },
                "record_keys": dict(
                    g01["declarations"][g01_key]["record_keys"]),
                "constant_use_sites": [],
                "dynamic_reference_sites": [],
                "local_constant_declarations": [],
            }
        return callables[g01_key]

    for rec in sorted(g02c["constants"], key=lambda r: r["constant_key"]):
        ckey = rec["constant_key"]
        decl = rec["declaration"]
        nav = rec["navigation"]
        facts = rec["facts"]
        where = "constant %r" % ckey

        # --- constant declaration -> ZSB-G01 const declaration ----------
        decl_join = nav["f13_declaration_identity"]
        if decl_join["joined"]:
            g01_key = idx.lookup_identity(
                decl["package_path"], "", decl["name"], "const", decl, where)
            if g01_key is None:
                fail("%s: joined declaration has no ZSB-G01 const record at "
                     "exact identity (inconsistent frozen inputs)" % where)
            if g01_key not in idx.const_universe:
                fail("%s: joined ZSB-G01 key %r is not a const declaration"
                     % (where, g01_key))
            rk = g01["declarations"][g01_key]["record_keys"]["zsb_f13"]
            if f13_base_key(rk) != f13_base_key(decl_join["canonical_key"]):
                fail("%s: ZSB-F13 record key disagreement (%r vs %r)"
                     % (where, rk, decl_join["canonical_key"]))
            joined_const_keys.add(g01_key)
            declaration_join = {
                "joined": True,
                "g01_canonical_key": g01_key,
                "identity_rule": (
                    "package_path + receiver('') + name + kind='const' AND "
                    "exact file/line/column agreement with the ZSB-G01 "
                    "declaration universe"
                ),
                "unmatched_reason": None,
            }
        else:
            if ckey not in producer_unmatched_const:
                fail("%s: declaration unmatched by ZSB-G02 but no producer "
                     "unmatched record mirrors it" % where)
            declaration_join = {
                "joined": False,
                "g01_canonical_key": None,
                "identity_rule": (
                    "package_path + receiver('') + name + kind='const' AND "
                    "exact file/line/column agreement with the ZSB-G01 "
                    "declaration universe"
                ),
                "unmatched_reason": decl_join["unmatched_reason"],
            }
            h04_unmatched["constant_declaration"].append({
                "constant_key": ckey,
                "package_path": decl["package_path"],
                "name": decl["name"],
                "position": {
                    "file": decl["file"], "line": decl["line"],
                    "column": decl["column"],
                },
                "scope": decl["scope"],
                "reason": decl_join["unmatched_reason"],
                "producer_unmatched_section":
                    "f13_constant_declaration_identity",
            })

        # --- typed-constant type identity -> ZSB-G01 type declaration ----
        tjoin = nav["f14_type_identity"]
        if tjoin["joined"]:
            f14_key = tjoin["canonical_key"]
            if "." not in f14_key:
                fail("%s: ZSB-F14 type key %r malformed" % (where, f14_key))
            tpkg, tname = f14_key.rsplit(".", 1)
            g01_key = idx.by_f14.get(f14_key)
            if g01_key is None:
                fail("%s: joined type identity %r has no ZSB-G01 type "
                     "record (inconsistent frozen inputs)" % (where, f14_key))
            tcan = g01["declarations"][g01_key]["canonical"]
            if tcan["package_path"] != tpkg or tcan["name"] != tname \
                    or tcan["receiver"] != "":
                fail("%s: ZSB-F14 type key %r disagrees with ZSB-G01 "
                     "canonical identity %r" % (where, f14_key, g01_key))
            f14_decl = tjoin.get("f14_declaration") or {}
            g01_pos = tcan["position"]
            if f14_decl.get("file") is not None and (
                    f14_decl["file"] != g01_pos["file"]
                    or f14_decl["line"] != g01_pos["line"]
                    or f14_decl["column"] != g01_pos["column"]):
                fail("%s: type declaration position disagreement for %r"
                     % (where, f14_key))
            type_join = {
                "applicable": True,
                "joined": True,
                "g01_canonical_key": g01_key,
                "identity_rule": (
                    "ZSB-F14 canonical type key package_path + '.' + name "
                    "resolved by ZSB-G02, joined to the ZSB-G01 declaration "
                    "carrying the same zsb_f14 record key with exact "
                    "package/name and position agreement"
                ),
                "unmatched_reason": None,
                "not_applicable_reason": None,
            }
        elif tjoin["applicable"]:
            if ckey not in producer_unmatched_type:
                fail("%s: type identity unmatched by ZSB-G02 but no producer "
                     "unmatched record mirrors it" % where)
            type_join = {
                "applicable": True,
                "joined": False,
                "g01_canonical_key": None,
                "identity_rule": (
                    "ZSB-F14 canonical type key package_path + '.' + name "
                    "resolved by ZSB-G02, joined to the ZSB-G01 declaration "
                    "carrying the same zsb_f14 record key with exact "
                    "package/name and position agreement"
                ),
                "unmatched_reason": tjoin["unmatched_reason"],
                "not_applicable_reason": None,
            }
            h04_unmatched["type_identity"].append({
                "constant_key": ckey,
                "type_text": tjoin["type_text"],
                "qualifier": tjoin["qualifier"],
                "reason": tjoin["unmatched_reason"],
                "producer_unmatched_section": "f14_type_identity",
            })
        else:
            type_join = {
                "applicable": False,
                "joined": False,
                "g01_canonical_key": None,
                "identity_rule": (
                    "ZSB-F14 canonical type key package_path + '.' + name "
                    "resolved by ZSB-G02, joined to the ZSB-G01 declaration "
                    "carrying the same zsb_f14 record key with exact "
                    "package/name and position agreement"
                ),
                "unmatched_reason": None,
                "not_applicable_reason": tjoin["not_applicable_reason"],
            }

        # --- local constants: enclosing callable -> ZSB-G01 callable -----
        enclosing_join = {
            "applicable": decl["scope"] == "local",
            "joined": False,
            "g01_canonical_key": None,
            "identity_rule": (
                "canonical package_path + receiver + name + kind AND exact "
                "declaration position agreement with the ZSB-G01 callable "
                "universe"
            ),
            "unmatched_reason": None,
        }
        if enclosing_join["applicable"]:
            eref = nav["f13_enclosing_callable"]
            if eref["joined"]:
                g01_key = idx.require_callable(eref, where)
                enclosing_join["joined"] = True
                enclosing_join["g01_canonical_key"] = g01_key
                reverse_callable(g01_key, g01)[
                    "local_constant_declarations"].append(ckey)
            else:
                enclosing_join["unmatched_reason"] = eref[
                    "unmatched_reason"]
                h04_unmatched["enclosing_callable"].append({
                    "constant_key": ckey,
                    "reason": eref["unmatched_reason"],
                    "producer_unmatched_section":
                        "f13_enclosing_callable_identity",
                })

        # --- use sites -> ZSB-G01 enclosing callables --------------------
        uses = []
        for use in sorted(nav["uses"], key=lambda u: site_sort_key(u["site"])):
            site = use["site"]
            if use["f13_callable"] is not None:
                g01_key = idx.require_callable(use["f13_callable"],
                                               "%s use %s:%d:%d"
                                               % (ckey, site["file"],
                                                  site["line"], site["column"]))
                uses.append({
                    "site": dict(site),
                    "context": site["context"],
                    "callable_join": {
                        "joined": True,
                        "g01_canonical_key": g01_key,
                        "identity_rule": (
                            "canonical package_path + receiver + name + kind "
                            "AND exact declaration position agreement with "
                            "the ZSB-G01 callable universe"
                        ),
                        "unmatched_reason": None,
                    },
                })
                reverse_callable(g01_key, g01)[
                    "constant_use_sites"].append({
                        "constant_key": ckey,
                        "site": dict(site),
                    })
            else:
                mirror = (ckey, site["file"], site["line"], site["column"])
                if mirror not in producer_unmatched_use:
                    fail("%s: use site %r unmatched by ZSB-G02 but no "
                         "producer unmatched record mirrors it"
                         % (where, mirror))
                uses.append({
                    "site": dict(site),
                    "context": site["context"],
                    "callable_join": {
                        "joined": False,
                        "g01_canonical_key": None,
                        "identity_rule": (
                            "canonical package_path + receiver + name + kind "
                            "AND exact declaration position agreement with "
                            "the ZSB-G01 callable universe"
                        ),
                        "unmatched_reason": use["unmatched_reason"],
                    },
                })
                h04_unmatched["use_site_callable"].append({
                    "constant_key": ckey,
                    "site": dict(site),
                    "reason": use["unmatched_reason"],
                    "producer_unmatched_section":
                        "f13_callable_identity_of_use_site",
                })

        constants[ckey] = {
            "canonical": {
                "package_path": decl["package_path"],
                "name": decl["name"],
                "kind": "const",
                "position": {
                    "file": decl["file"], "line": decl["line"],
                    "column": decl["column"],
                },
                "scope": decl["scope"],
            },
            "record_keys": {
                "zsb_g02": ckey,
                "zsb_g01": declaration_join["g01_canonical_key"],
            },
            "facts": copy.deepcopy(facts),
            "declaration_join": declaration_join,
            "type_declaration_join": type_join,
            "enclosing_callable_join": enclosing_join,
            "uses": uses,
        }

    # --- unresolved dynamic references -> ZSB-G01 enclosing callables ----
    unresolved_dynamic = []
    for item in g02c["unresolved_dynamic"]:
        nav = item["navigation"]
        out = copy.deepcopy(item)
        if nav["f13_callable"] is not None:
            g01_key = idx.require_callable(
                nav["f13_callable"],
                "unresolved_dynamic item %r" % item.get("index"))
            out["navigation"] = dict(nav)
            out["navigation"]["callable_join"] = {
                "joined": True,
                "g01_canonical_key": g01_key,
                "identity_rule": (
                    "canonical package_path + receiver + name + kind AND "
                    "exact declaration position agreement with the ZSB-G01 "
                    "callable universe"
                ),
                "unmatched_reason": None,
            }
            reverse_callable(g01_key, g01)["dynamic_reference_sites"].append({
                "category": item["category"],
                "const_name": item["const_name"],
                "const_pkg": item["const_pkg"],
                "name_text": item["name_text"],
                "site": dict(item["site"]),
            })
        else:
            mirror = (item["site"]["file"], item["site"]["line"],
                      item["site"]["column"], item["name_text"])
            if mirror not in producer_unmatched_unresolved:
                fail("unresolved_dynamic item %r unmatched by ZSB-G02 but "
                     "no producer unmatched record mirrors it"
                     % item.get("index"))
            out["navigation"] = dict(nav)
            out["navigation"]["callable_join"] = {
                "joined": False,
                "g01_canonical_key": None,
                "identity_rule": (
                    "canonical package_path + receiver + name + kind AND "
                    "exact declaration position agreement with the ZSB-G01 "
                    "callable universe"
                ),
                "unmatched_reason": nav["site_unmatched_reason"],
            }
            h04_unmatched["unresolved_site_callable"].append({
                "name_text": item["name_text"],
                "category": item["category"],
                "site": dict(item["site"]),
                "reason": nav["site_unmatched_reason"],
                "producer_unmatched_section":
                    "f13_callable_identity_of_unresolved_site",
            })
        unresolved_dynamic.append(out)

    # --- hard reconciliation gates ---------------------------------------
    if joined_const_keys != idx.const_universe:
        missing = sorted(idx.const_universe - joined_const_keys)
        extra = sorted(joined_const_keys - idx.const_universe)
        fail("joined package-level constants are not exactly the ZSB-G01 "
             "const universe (missing %d, extra %d)" % (len(missing),
                                                        len(extra)))

    for key in callables:
        entry = callables[key]
        entry["constant_use_sites"].sort(
            key=lambda s: (s["site"]["file"], s["site"]["line"],
                           s["site"]["column"], s["constant_key"]))
        entry["dynamic_reference_sites"].sort(
            key=lambda s: (s["site"]["file"], s["site"]["line"],
                           s["site"]["column"], s["name_text"]))
        entry["local_constant_declarations"].sort()
        entry["counts"] = {
            "constant_use_sites": len(entry["constant_use_sites"]),
            "dynamic_reference_sites": len(entry["dynamic_reference_sites"]),
            "local_constant_declarations": len(
                entry["local_constant_declarations"]),
        }

    for section in h04_unmatched.values():
        section.sort(key=lambda i: json.dumps(i, sort_keys=True))

    return constants, unresolved_dynamic, callables, h04_unmatched


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(g02c, g02u, g01):
    g02cm = g02c["meta"]
    g02um = g02u["meta"]
    g01m = g01["meta"]
    return [
        {
            "task_id": "ZSB-G02",
            "artifact_path": INPUT_G02_CONSTANTS,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": g02cm["generator"],
            "producer_declared_batch_source_base":
                g02cm["batch_source_base_commit"],
            "producer_mailbox_base": g02cm["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-G02",
            "artifact_path": INPUT_G02_UNMATCHED,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer_generator": g02um["generator"],
            "producer_declared_batch_source_base":
                g02um["batch_source_base_commit"],
            "producer_mailbox_base": g02um["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-G01",
            "artifact_path": INPUT_G01_DECLARATIONS,
            "artifact_sha256": INPUT_PINS[2][1],
            "producer_generator": g01m["generator"],
            "producer_declared_source_base": g01m["source_base_commit"],
            "producer_mailbox_base": g01m["mailbox_base_commit"],
        },
    ]


def base_meta(g02c, g02u, g01):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "runtime": "python3 stdlib only (pure join; no Go compilation)",
        "determinism": (
            "output depends only on the frozen input bytes: JSON with all "
            "object keys sorted, arrays sorted by canonical key or site "
            "position (producer arrays preserved in producer order), "
            "indent 2, trailing newline; no timestamps, host paths, "
            "environment data or runtime versions; two fresh runs are "
            "byte-identical"
        ),
        "scope_note": (
            "navigation mapping only; this bundle adds no correctness, "
            "completion, coverage, ownership or architecture conclusion"
        ),
        "inputs": input_meta(g02c, g02u, g01),
    }


def emit(out_dir, constants, unresolved_dynamic, callables, h04_unmatched,
         g02c, g02u, g01):
    os.makedirs(out_dir, exist_ok=True)

    by_scope = {"local": 0, "package_level": 0}
    decl_joined = decl_unmatched = 0
    type_joined = type_unmatched = type_na = 0
    enc_joined = enc_unmatched = 0
    typed = untyped = iota = 0
    for rec in constants.values():
        by_scope[rec["canonical"]["scope"]] += 1
        if rec["declaration_join"]["joined"]:
            decl_joined += 1
        else:
            decl_unmatched += 1
        tj = rec["type_declaration_join"]
        if tj["applicable"] and tj["joined"]:
            type_joined += 1
        elif tj["applicable"]:
            type_unmatched += 1
        else:
            type_na += 1
        if rec["enclosing_callable_join"]["applicable"]:
            if rec["enclosing_callable_join"]["joined"]:
                enc_joined += 1
            else:
                enc_unmatched += 1
        if rec["facts"]["typed"]:
            typed += 1
        else:
            untyped += 1
        if rec["facts"]["uses_iota"]:
            iota += 1

    use_total = use_joined = use_unmatched = 0
    for rec in constants.values():
        for use in rec["uses"]:
            use_total += 1
            if use["callable_join"]["joined"]:
                use_joined += 1
            else:
                use_unmatched += 1
    dyn_total = len(unresolved_dynamic)
    dyn_joined = sum(
        1 for it in unresolved_dynamic
        if it["navigation"]["callable_join"]["joined"])
    dyn_unmatched = dyn_total - dyn_joined

    reverse_use_total = sum(
        e["counts"]["constant_use_sites"] for e in callables.values())
    reverse_dyn_total = sum(
        e["counts"]["dynamic_reference_sites"] for e in callables.values())
    reverse_local_total = sum(
        e["counts"]["local_constant_declarations"]
        for e in callables.values())
    if reverse_use_total != use_joined:
        fail("reverse reconciliation: constant_use_sites %d != joined use "
             "sites %d" % (reverse_use_total, use_joined))
    if reverse_dyn_total != dyn_joined:
        fail("reverse reconciliation: dynamic_reference_sites %d != joined "
             "dynamic sites %d" % (reverse_dyn_total, dyn_joined))
    if reverse_local_total != enc_joined:
        fail("reverse reconciliation: local_constant_declarations %d != "
             "joined enclosing callables %d" % (reverse_local_total,
                                                enc_joined))

    producer_sections = {
        sec: len(g02u["unmatched"][sec]) for sec in PRODUCER_UNMATCHED_SECTIONS
    }
    producer_total = sum(producer_sections.values())
    h04_new_unmatched = 0
    for section, items in h04_unmatched.items():
        for item in items:
            if item["producer_unmatched_section"] is None:
                h04_new_unmatched += 1

    counts = {
        "constants": len(constants),
        "constants_by_scope": dict(sorted(by_scope.items())),
        "constants_typed": typed,
        "constants_untyped": untyped,
        "constants_using_iota": iota,
        "constant_declarations_joined_to_g01_const": decl_joined,
        "constant_declarations_unmatched": decl_unmatched,
        "type_identities_joined_to_g01_type": type_joined,
        "type_identities_unmatched": type_unmatched,
        "type_identities_not_applicable": type_na,
        "enclosing_callables_joined": enc_joined,
        "enclosing_callables_unmatched": enc_unmatched,
        "use_sites": use_total,
        "use_sites_joined_to_g01_callable": use_joined,
        "use_sites_unmatched": use_unmatched,
        "unresolved_dynamic_sites": dyn_total,
        "unresolved_dynamic_sites_joined_to_g01_callable": dyn_joined,
        "unresolved_dynamic_sites_unmatched": dyn_unmatched,
        "callables_in_reverse_index": len(callables),
        "reverse_constant_use_sites": reverse_use_total,
        "reverse_dynamic_reference_sites": reverse_dyn_total,
        "reverse_local_constant_declarations": reverse_local_total,
        "producer_unmatched_records_preserved": producer_total,
        "producer_unmatched_by_section": dict(sorted(
            producer_sections.items())),
        "zsb_h04_join_unmatched": {
            "constant_declaration": len(h04_unmatched["constant_declaration"]),
            "enclosing_callable": len(h04_unmatched["enclosing_callable"]),
            "type_identity": len(h04_unmatched["type_identity"]),
            "unresolved_site_callable": len(
                h04_unmatched["unresolved_site_callable"]),
            "use_site_callable": len(h04_unmatched["use_site_callable"]),
        },
        "zsb_h04_join_unmatched_total": sum(
            len(v) for v in h04_unmatched.values()),
        "zsb_h04_new_unmatched_beyond_producer": h04_new_unmatched,
    }

    doc = dict(base_meta(g02c, g02u, g01))
    doc["counts"] = counts
    doc["join_model"] = {
        "constant_declaration_identity": (
            "ZSB-G02 constant declaration -> ZSB-G01 declaration universe "
            "on the exact tuple package_path + receiver('') + name + "
            "kind='const' AND file/line/column agreement; the ZSB-F13 "
            "record key carried by the ZSB-G01 entry must agree with the "
            "ZSB-G02 f13_declaration_identity canonical key"
        ),
        "callable_identity": (
            "ZSB-G02 enclosing/use-site/unresolved-site function -> ZSB-G01 "
            "func/method declaration by canonical package_path + receiver + "
            "name + kind AND exact declaration position agreement; the "
            "identity-tuple lookup and the ZSB-F13 record-key lookup must "
            "select the same ZSB-G01 entry (double-checked, never "
            "name-only)"
        ),
        "type_identity": (
            "ZSB-G02 typed-constant ZSB-F14 canonical type key -> the "
            "ZSB-G01 declaration carrying the same zsb_f14 record key, with "
            "package/name and position agreement"
        ),
        "unmatched_rule": (
            "every identity without an exact ZSB-G01 counterpart is emitted "
            "in unmatched.json with the producer reason copied verbatim and "
            "a pointer to the mirroring producer-unmatched record; a "
            "ZSB-G02-joined identity failing its ZSB-G01 lookup is a hard "
            "stop (inconsistent frozen inputs)"
        ),
        "preserved_verbatim": (
            "dynamic reference facts (unresolved_dynamic), scope "
            "classification (package_level/local) and all 213 producer "
            "unmatched records are preserved verbatim; ZSB-H04 adds "
            "navigation joins alongside, never rewrites producer facts"
        ),
        "guessed_joins": "none",
    }
    doc["constant_uses"] = dict(sorted(constants.items()))
    doc["unresolved_dynamic"] = unresolved_dynamic
    doc["callables"] = dict(sorted(callables.items()))

    unmatched_doc = dict(base_meta(g02c, g02u, g01))
    unmatched_doc["counts"] = {
        "preserved_producer_unmatched_total": producer_total,
        "preserved_producer_unmatched_by_section": dict(sorted(
            producer_sections.items())),
        "zsb_h04_join_unmatched_total": sum(
            len(v) for v in h04_unmatched.values()),
        "zsb_h04_join_unmatched_by_section": dict(sorted(
            (k, len(v)) for k, v in h04_unmatched.items())),
        "zsb_h04_new_unmatched_beyond_producer": h04_new_unmatched,
    }
    unmatched_doc["preserved_producer_unmatched"] = copy.deepcopy(
        g02u["unmatched"])
    unmatched_doc["zsb_h04_join_unmatched"] = h04_unmatched
    unmatched_doc["mirror_reconciliation"] = {
        "rule": (
            "every ZSB-H04 join-unmatched record mirrors a producer "
            "unmatched record (same constant_key or site identity) and "
            "carries its producer_unmatched_section pointer; the ZSB-G01 "
            "join introduces no unmatched record beyond the producer's own"
        ),
        "new_unmatched_beyond_producer": h04_new_unmatched,
        "producer_sections_covered_by_h04_join_unmatched": sorted({
            item["producer_unmatched_section"]
            for items in h04_unmatched.values() for item in items
        }),
        "producer_sections_preserved_only": sorted(
            set(PRODUCER_UNMATCHED_SECTIONS)
            - {
                item["producer_unmatched_section"]
                for items in h04_unmatched.values() for item in items
            }),
    }

    summary = dict(base_meta(g02c, g02u, g01))
    summary["counts"] = counts
    summary["reconciliation"] = {
        "every_record_disposition": {
            "rule": (
                "every ZSB-G02 constant, use site, unresolved dynamic site, "
                "type identity and producer unmatched record is either "
                "joined to a ZSB-G01 declaration at exact identity or "
                "recorded explicitly in unmatched.json with the producer "
                "reason verbatim"
            ),
            "constant_declarations": {
                "records": len(constants),
                "joined": decl_joined,
                "explicitly_unmatched": decl_unmatched,
                "records_without_disposition": 0,
            },
            "use_sites": {
                "records": use_total,
                "joined": use_joined,
                "explicitly_unmatched": use_unmatched,
                "records_without_disposition": 0,
            },
            "unresolved_dynamic_sites": {
                "records": dyn_total,
                "joined": dyn_joined,
                "explicitly_unmatched": dyn_unmatched,
                "records_without_disposition": 0,
            },
            "type_identities": {
                "records": type_joined + type_unmatched + type_na,
                "applicable": type_joined + type_unmatched,
                "joined": type_joined,
                "explicitly_unmatched": type_unmatched,
                "not_applicable": type_na,
                "records_without_disposition": 0,
            },
            "enclosing_callables": {
                "records": enc_joined + enc_unmatched,
                "joined": enc_joined,
                "explicitly_unmatched": enc_unmatched,
                "records_without_disposition": 0,
            },
            "producer_unmatched_records": {
                "records": producer_total,
                "preserved_verbatim": producer_total,
                "dropped": 0,
            },
        },
        "forward_counts": {
            "rule": (
                "for every constant, facts.use_count (preserved from "
                "ZSB-G02/ZSB-F05) equals the number of emitted uses, and "
                "the per-constant joined+unmatched uses sum to the totals"
            ),
            "per_constant_use_count_agrees": all(
                rec["facts"]["use_count"] == len(rec["uses"])
                for rec in constants.values()),
            "use_site_total": use_total,
            "use_sites_joined": use_joined,
            "use_sites_unmatched": use_unmatched,
        },
        "reverse_counts": {
            "rule": (
                "every joined use site / dynamic reference site / local "
                "constant appears exactly once in exactly one reverse "
                "callable entry; reverse sums equal the forward joined "
                "totals"
            ),
            "callables_in_reverse_index": len(callables),
            "reverse_constant_use_sites": reverse_use_total,
            "reverse_dynamic_reference_sites": reverse_dyn_total,
            "reverse_local_constant_declarations": reverse_local_total,
            "equals_forward_joined_totals": (
                reverse_use_total == use_joined
                and reverse_dyn_total == dyn_joined
                and reverse_local_total == enc_joined
            ),
        },
        "const_universe_set_equality": {
            "rule": (
                "the package-level constants joined to ZSB-G01 const "
                "declarations are exactly the ZSB-G01 const universe "
                "(bidirectional set equality, hard-gated at build time)"
            ),
            "g01_const_universe": sum(
                1 for r in g01["declarations"].values()
                if r["canonical"]["kind"] == "const"),
            "joined_constants": decl_joined,
            "sets_identical": True,
        },
        "producer_declared_counts_reproduced": {
            "zsb_g02_constants": len(g02c["constants"]),
            "zsb_g02_use_sites": sum(
                len(r["navigation"]["uses"]) for r in g02c["constants"]),
            "zsb_g02_unresolved_dynamic": len(g02c["unresolved_dynamic"]),
            "zsb_g02_unmatched_total": producer_total,
        },
    }

    for name, payload in (("constant_uses.json", doc),
                          ("unmatched.json", unmatched_doc),
                          ("summary.json", summary)):
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h04"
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
                fail("working tree at mailbox commit is missing input %s"
                     % path)
            got = sha256_file(wt)
            if got != pin:
                fail("working-tree input %s hashes to %s, pinned %s"
                     % (path, got, pin))

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    docs = {}
    for path, _pin, _task in INPUT_PINS:
        with open(extracted[path], "r", encoding="utf-8") as fh:
            try:
                docs[path] = json.load(fh)
            except json.JSONDecodeError as exc:
                fail("%s is not valid JSON: %s" % (path, exc))

    g02c = docs[INPUT_G02_CONSTANTS]
    g02u = docs[INPUT_G02_UNMATCHED]
    g01 = docs[INPUT_G01_DECLARATIONS]

    check_g02_constants(g02c)
    check_g02_unmatched(g02u)
    check_g01(g01)

    constants, unresolved_dynamic, callables, h04_unmatched = build(
        g02c, g02u, g01)
    emit(args.out_dir, constants, unresolved_dynamic, callables,
         h04_unmatched, g02c, g02u, g01)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h04: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
