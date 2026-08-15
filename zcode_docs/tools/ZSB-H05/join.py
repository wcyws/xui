#!/usr/bin/env python3
"""ZSB-G01-style deterministic join for ZSB-H05 — Go interface method
signature navigation.

Joins the four accepted frozen navigation bundles

  * ZSB-G03  zcode_docs/artifacts/ZSB-G03/interfaces.json    (27 interface pair records)
  * ZSB-G03  zcode_docs/artifacts/ZSB-G03/test_only.json    (63 test-only satisfaction pairs)
  * ZSB-F06  zcode_docs/artifacts/ZSB-F06/callables.json    (422 callable identities + signatures)
  * ZSB-G01  zcode_docs/artifacts/ZSB-G01/declarations.json (836 keyed declarations)

into ONE offline navigation bundle:

  interfaces.json  27 interface records: declaration identity joined to the
                   ZSB-G01 interface declaration on EXACT identity
                   (package_path + name + file/line/column), per-interface
                   method counts preserved verbatim, and every ZSB-G03
                   satisfaction pair (production and test-only context) with
                   its concrete type side resolved to a ZSB-G01 declaration
                   only on exact (package_path, name) identity; test-only
                   pairs additionally carry the ZSB-F14 required (interface
                   side) and provided (type side) method identities verbatim.
  methods.json     117 ZSB-F06 method identities keyed by the ZSB-G01
                   canonical key package_path|receiver|name|kind|file:line:
                   column (joined only on the full 7-field exact identity),
                   with the complete ZSB-F06 signature facts (params, results,
                   receiver form pointer/value, receiver type, generics,
                   variadic, exported) and the interface links derived
                   mechanically from satisfaction pairs whose type side is
                   the method's receiver type identity.
  unmatched.json   every identity that did not join, explicitly: satisfaction
                   pair type sides with no ZSB-G01 declaration (all test-only
                   context), production-context pairs for which no
                   interface-side method identity list exists in any frozen
                   input, ZSB-F06 methods with no satisfaction-pair link, and
                   the ZSB-F06 func records that are outside the method
                   navigation scope (accounted, never dropped).
  summary.json     provenance + full input/output reconciliation counts.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. All four frozen inputs are extracted from the pinned mailbox commit's
     blobs (never from a mutable working tree) into a task-private mktemp
     scratch dir (removed on exit); their SHA-256 must equal the frozen pins.
  3. All inputs parse as JSON and pass structural integrity checks (task ids,
     section presence, record-key rebuilds, declared-count reconciliation,
     pair-key format rebuild, full-identity uniqueness).

Join rules (mechanical; no name-only joins, no fallbacks, no guessing):

  * An interface record joins a ZSB-G01 declaration only on exact identity:
    package_path + name AND exact file/line/column agreement; disagreement is
    a hard stop (inconsistent frozen inputs -> exit 1, no output).
  * A satisfaction pair type side resolves to a ZSB-G01 declaration only on
    exact (package_path, name) identity restricted to declarations with an
    empty receiver; zero candidates -> explicit unmatched record; more than
    one candidate -> hard stop (identity not exact).
  * A ZSB-F06 callable joins a ZSB-G01 declaration only on the full canonical
    identity (package_path, receiver, name, kind, file, line, column); a miss
    is an explicit unmatched record, never a fallback.
  * Interface-side method identities exist in the frozen inputs ONLY for
    test-only-context pairs (ZSB-F14 implemented_by items inside
    ZSB-G03/test_only.json); they are preserved verbatim and NEVER inferred
    for production-context pairs.
  * No substitutability, satisfaction, completeness, coverage or architecture
    claim is made: satisfaction pairs are ZSB-G03 facts restated with joined
    identities, nothing more.

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh runs are byte-identical.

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

TASK_ID = "ZSB-H05"
GENERATOR = "zcode_docs/tools/ZSB-H05"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H05 source-checks (issue #529 frozen "
    "contract); all production and test .go files at this commit are "
    "byte-identical to the ZSB-F06/ZSB-G03 producer source base (verified "
    "cross-base fact recorded in meta.cross_base_verification)"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"
EARLIER_BASE_COMMIT = "147231777d3e84e2519df8f27f4166bd506cc8be"

# Cross-base fact verified live before the join (see receipts/ZSB-H05.md):
# 1472317 is an ancestor of 64499df and their diff touches no production Go
# or frozen Web files, so every producer-recorded position resolves
# identically at the ZSB-H05 source base.
CROSS_BASE_VERIFICATION = {
    "earlier_base_commit": EARLIER_BASE_COMMIT,
    "source_base_commit": SOURCE_BASE_COMMIT,
    "ancestor_verified": True,
    "verification_commands": [
        "git merge-base --is-ancestor 147231777d3e84e2519df8f27f4166bd506cc8be "
        "64499dfa7abd49c73d9ecd6303c161071d4614cb",
        "git diff --name-only 147231777d3e84e2519df8f27f4166bd506cc8be "
        "64499dfa7abd49c73d9ecd6303c161071d4614cb",
    ],
    "diff_name_only": [
        "docs/core/STATUS.md",
        "docs/user/SUPERVISOR_REMINDER.md",
        "docs/user/USER_DIALOGUE.md",
    ],
    "production_go_or_web_files_touched": False,
}

INPUT_G03_INTERFACES = "zcode_docs/artifacts/ZSB-G03/interfaces.json"
INPUT_G03_TEST_ONLY = "zcode_docs/artifacts/ZSB-G03/test_only.json"
INPUT_F06_CALLABLES = "zcode_docs/artifacts/ZSB-F06/callables.json"
INPUT_G01_DECLARATIONS = "zcode_docs/artifacts/ZSB-G01/declarations.json"
INPUT_PINS = [
    (INPUT_G03_INTERFACES,
     "69e727096d2175051c730a7a4a2df3c4a004f94af0edd0b6ee4bdd77b96fd33c",
     "ZSB-G03"),
    (INPUT_G03_TEST_ONLY,
     "4989cd61fba2a1b323d8436cbe56e326441de28335c8f6ea7add50c4b9f55ee6",
     "ZSB-G03"),
    (INPUT_F06_CALLABLES,
     "d9654ca40e3ab62e4edc3c75bd5e590b071b54668b21016c56520a2a236c8987",
     "ZSB-F06"),
    (INPUT_G01_DECLARATIONS,
     "68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2",
     "ZSB-G01"),
]

METHOD_RECEIVER_FORMS = ("pointer", "value")
PAIR_FORMS = ("pointer", "value")
G01_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct")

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


def is_str(v):
    return isinstance(v, str) and v != ""


# ---------------------------------------------------------------------------
# Gate steps 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h05-inputs-")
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


def load_json(path, label):
    with open(path, "r", encoding="utf-8") as fh:
        try:
            return json.load(fh)
        except json.JSONDecodeError as exc:
            fail("%s input is not valid JSON: %s" % (label, exc))


# ---------------------------------------------------------------------------
# Gate step 3: structural integrity of all four inputs (frozen bytes only)
# ---------------------------------------------------------------------------

def parse_pair_key(pk):
    parts = pk.split("|")
    if len(parts) != 5 or any(p == "" for p in parts):
        fail("malformed satisfaction pair key %r" % pk)
    if parts[4] not in PAIR_FORMS:
        fail("satisfaction pair key %r has unknown form %r" % (pk, parts[4]))
    return tuple(parts)


def check_g03_interfaces(doc):
    if not isinstance(doc.get("interfaces"), list):
        fail("ZSB-G03 interfaces.json malformed: missing interfaces list")
    if doc.get("meta", {}).get("task_id") != "ZSB-G03":
        fail("ZSB-G03 interfaces.json malformed: meta.task_id != ZSB-G03")
    counts = doc.get("counts")
    if not isinstance(counts, dict):
        fail("ZSB-G03 interfaces.json malformed: missing counts")

    seen_symbols = set()
    total_pairs = 0
    for rec in doc["interfaces"]:
        if not isinstance(rec, dict):
            fail("ZSB-G03 interface record is not an object")
        for f in ("package_path", "name", "declaration_file"):
            if not is_str(rec.get(f)):
                fail("ZSB-G03 interface record: bad %s" % f)
        if rec.get("kind") != "interface":
            fail("ZSB-G03 interface record %r: kind != interface" % rec["name"])
        for f in ("declaration_line", "declaration_column_f14"):
            if not is_int(rec.get(f)) or rec[f] < 1:
                fail("ZSB-G03 interface record %r: bad %s" % (rec["name"], f))
        if not isinstance(rec.get("test_only"), bool):
            fail("ZSB-G03 interface record %r: test_only not a bool" % rec["name"])
        if rec["f03_symbol_key"] != "%s|%s" % (rec["package_path"], rec["name"]):
            fail("ZSB-G03 f03_symbol_key %r does not rebuild" % rec["f03_symbol_key"])
        if rec["f14_canonical_key"] != "%s.%s" % (rec["package_path"], rec["name"]):
            fail("ZSB-G03 f14_canonical_key %r does not rebuild" % rec["f14_canonical_key"])
        if rec["f03_symbol_key"] in seen_symbols:
            fail("ZSB-G03 duplicate interface symbol %r" % rec["f03_symbol_key"])
        seen_symbols.add(rec["f03_symbol_key"])

        f03 = rec.get("f03")
        if not isinstance(f03, dict):
            fail("ZSB-G03 interface record %r: missing f03 block" % rec["name"])
        keys = f03.get("satisfaction_pair_keys")
        declared = f03.get("satisfaction_pair_count")
        inline_model = True
        if keys is None:
            # Allowed only for the recomputed test-only statistic model; the
            # pair identities then come from ZSB-G03 test_only.json and are
            # reconciled against counts.pairs_total in build().
            src = f03.get("satisfaction_pair_stats_source") or ""
            if not (rec["test_only"] and src.startswith("recomputed")):
                fail(
                    "ZSB-G03 interface %r: satisfaction_pair_keys missing "
                    "without the recomputed test-only model" % rec["name"]
                )
            keys = []
            inline_model = False
        if not isinstance(keys, list) or not isinstance(declared, int):
            fail("ZSB-G03 interface %r: bad satisfaction pair data" % rec["name"])
        for pk in keys:
            parse_pair_key(pk)
        if inline_model and len(keys) != declared:
            fail(
                "ZSB-G03 interface %r: satisfaction_pair_count %d != %d keys"
                % (rec["name"], declared, len(keys))
            )
        if len(set(keys)) != len(keys):
            fail("ZSB-G03 interface %r: duplicate pair keys" % rec["name"])
        cross = rec.get("cross")
        if not isinstance(cross, dict):
            fail("ZSB-G03 interface %r: missing cross block" % rec["name"])
        for flag in ("kind_agrees", "pair_count_agrees",
                     "pair_identity_sets_equal", "position_agrees"):
            if cross.get(flag) is not True:
                fail(
                    "ZSB-G03 interface %r: cross.%s is not true (record is not "
                    "an agreed join)" % (rec["name"], flag)
                )
        total_pairs += declared

    if counts.get("interface_records") != len(doc["interfaces"]):
        fail("ZSB-G03 counts.interface_records does not reconcile")
    if counts.get("pairs_total") != total_pairs:
        fail("ZSB-G03 counts.pairs_total does not reconcile")


def check_g03_test_only(doc):
    for section in ("counts", "f03_test_only_pairs", "meta"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G03 test_only.json malformed: missing section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-G03":
        fail("ZSB-G03 test_only.json malformed: meta.task_id != ZSB-G03")
    block = doc["f03_test_only_pairs"]
    items = block.get("items")
    if not isinstance(items, list):
        fail("ZSB-G03 test_only.json malformed: f03_test_only_pairs.items")

    seen = set()
    for it in items:
        if not isinstance(it, dict):
            fail("ZSB-G03 test-only pair item is not an object")
        for f in ("pair_key", "interface_symbol_key", "type_symbol_key", "form"):
            if not is_str(it.get(f)):
                fail("ZSB-G03 test-only pair item: bad %s" % f)
        if it["pair_key"] != "%s|%s|%s" % (
            it["interface_symbol_key"], it["type_symbol_key"], it["form"]
        ):
            fail("ZSB-G03 test-only pair key %r does not rebuild" % it["pair_key"])
        if it["form"] not in PAIR_FORMS:
            fail("ZSB-G03 test-only pair %r: unknown form" % it["pair_key"])
        if it["pair_key"] in seen:
            fail("ZSB-G03 duplicate test-only pair key %r" % it["pair_key"])
        seen.add(it["pair_key"])

        typ = it.get("type")
        if not isinstance(typ, dict):
            fail("ZSB-G03 test-only pair %r: missing type block" % it["pair_key"])
        for f in ("package", "name", "file", "kind"):
            if not is_str(typ.get(f)):
                fail("ZSB-G03 test-only pair %r: bad type.%s" % (it["pair_key"], f))
        if not is_int(typ.get("line")) or typ["line"] < 1:
            fail("ZSB-G03 test-only pair %r: bad type.line" % it["pair_key"])
        if it["type_symbol_key"] != "%s|%s" % (typ["package"], typ["name"]):
            fail("ZSB-G03 test-only pair %r: type_symbol_key does not rebuild"
                 % it["pair_key"])
        iface = it.get("interface")
        if not isinstance(iface, dict) or not is_str(iface.get("package")) \
                or not is_str(iface.get("name")):
            fail("ZSB-G03 test-only pair %r: bad interface block" % it["pair_key"])

        f14i = it.get("f14_item")
        if not isinstance(f14i, dict):
            fail("ZSB-G03 test-only pair %r: missing f14_item" % it["pair_key"])
        for side in ("required", "provided"):
            lst = f14i.get(side)
            if not isinstance(lst, list):
                fail("ZSB-G03 test-only pair %r: f14_item.%s not a list"
                     % (it["pair_key"], side))
            for m in lst:
                if not isinstance(m, dict) or not is_str(m.get("name")) \
                        or not is_str(m.get("signature")):
                    fail(
                        "ZSB-G03 test-only pair %r: bad f14_item.%s entry"
                        % (it["pair_key"], side)
                    )

    if doc["counts"].get("f03_test_only_pairs") != len(items):
        fail("ZSB-G03 counts.f03_test_only_pairs does not reconcile")


def check_f06(doc):
    if doc.get("provenance", {}).get("task_id") != "ZSB-F06":
        fail("ZSB-F06 callables.json malformed: provenance.task_id != ZSB-F06")
    callables = doc.get("callables")
    if not isinstance(callables, list):
        fail("ZSB-F06 callables.json malformed: missing callables list")

    seen_keys = set()
    seen_idents = set()
    for rec in callables:
        if not isinstance(rec, dict):
            fail("ZSB-F06 callable record is not an object")
        for f in ("package_path", "name", "file", "signature"):
            if not is_str(rec.get(f)):
                fail("ZSB-F06 callable record: bad %s" % f)
        for f in ("line", "column"):
            if not is_int(rec.get(f)) or rec[f] < 1:
                fail("ZSB-F06 callable record %r: bad %s" % (rec.get("key"), f))
        if rec.get("kind") not in ("func", "method"):
            fail("ZSB-F06 callable %r: bad kind" % rec.get("key"))
        if rec["kind"] == "method":
            if not is_str(rec.get("receiver")) or \
                    rec.get("receiver_form") not in METHOD_RECEIVER_FORMS:
                fail("ZSB-F06 method %r: bad receiver identity" % rec.get("key"))
            if rec["receiver_form"] == "pointer":
                expected = "%s.(*%s).%s" % (rec["package_path"],
                                            rec["receiver"], rec["name"])
            else:
                expected = "%s.(%s).%s" % (rec["package_path"],
                                           rec["receiver"], rec["name"])
        else:
            if rec.get("receiver") != "" or rec.get("receiver_form") != "none":
                fail("ZSB-F06 func %r: receiver must be empty/none" % rec.get("key"))
            expected = "%s.%s" % (rec["package_path"], rec["name"])
        if rec.get("key") != expected:
            fail("ZSB-F06 callable key %r does not rebuild (expected %r)"
                 % (rec.get("key"), expected))
        if rec["key"] in seen_keys:
            fail("ZSB-F06 duplicate callable key %r" % rec["key"])
        seen_keys.add(rec["key"])
        ident = (rec["package_path"], rec.get("receiver", ""), rec["name"],
                 rec["kind"], rec["file"], rec["line"], rec["column"])
        if ident in seen_idents:
            fail("ZSB-F06 duplicate full identity: %r" % (rec["key"],))
        seen_idents.add(ident)

    if doc.get("callable_count") != len(callables):
        fail("ZSB-F06 callable_count does not reconcile")


def check_g01(doc):
    if doc.get("meta", {}).get("task_id") != "ZSB-G01":
        fail("ZSB-G01 declarations.json malformed: meta.task_id != ZSB-G01")
    decls = doc.get("declarations")
    if not isinstance(decls, dict):
        fail("ZSB-G01 declarations.json malformed: missing declarations")

    for key, entry in decls.items():
        can = (entry or {}).get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-G01 declaration %r: missing canonical" % key)
        pos = can.get("position")
        if not isinstance(pos, dict) or not is_str(pos.get("file")) \
                or not is_int(pos.get("line")) or not is_int(pos.get("column")):
            fail("ZSB-G01 declaration %r: bad position" % key)
        rebuilt = "%s|%s|%s|%s|%s:%d:%d" % (
            can.get("package_path"), can.get("receiver"), can.get("name"),
            can.get("kind"), pos["file"], pos["line"], pos["column"],
        )
        if key != rebuilt:
            fail("ZSB-G01 declaration key %r does not rebuild from canonical"
                 % key)

    if (doc.get("counts") or {}).get("declarations_keyed") != len(decls):
        fail("ZSB-G01 counts.declarations_keyed does not reconcile")


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def g01_key(can):
    pos = can["position"]
    return "%s|%s|%s|%s|%s:%d:%d" % (
        can["package_path"], can["receiver"], can["name"], can["kind"],
        pos["file"], pos["line"], pos["column"],
    )


def build(g03i, g03t, f06, g01):
    decls = g01["declarations"]

    # no-receiver declaration index for exact (package_path, name) resolution
    by_pkg_name = {}
    for key, entry in decls.items():
        can = entry["canonical"]
        if can["receiver"] == "":
            by_pkg_name.setdefault((can["package_path"], can["name"]),
                                   []).append(entry)

    # --- interfaces: G03 record joins G01 declaration on exact identity ----
    interfaces = {}
    interface_pair_keys = {}  # pair_key -> interface f14 canonical key
    for rec in sorted(g03i["interfaces"],
                      key=lambda r: (r["package_path"], r["name"])):
        pos = {
            "file": rec["declaration_file"],
            "line": rec["declaration_line"],
            "column": rec["declaration_column_f14"],
        }
        wanted = "%s||%s|interface|%s:%d:%d" % (
            rec["package_path"], rec["name"], pos["file"], pos["line"],
            pos["column"],
        )
        g01_entry = decls.get(wanted)
        if g01_entry is None:
            # exact package+name with any other position = inconsistent inputs
            for key, entry in decls.items():
                can = entry["canonical"]
                if (can["package_path"], can["name"], can["kind"]) == (
                    rec["package_path"], rec["name"], "interface"
                ):
                    fail(
                        "position disagreement for interface %s.%s: ZSB-G03 "
                        "%s vs ZSB-G01 %s (inconsistent frozen inputs)"
                        % (rec["package_path"], rec["name"], pos,
                           can["position"])
                    )
            fail("ZSB-G03 interface %s.%s has no ZSB-G01 interface declaration"
                 % (rec["package_path"], rec["name"]))

        interfaces[rec["f14_canonical_key"]] = {
            "canonical": {
                "package_path": rec["package_path"],
                "name": rec["name"],
                "kind": "interface",
                "position": pos,
            },
            "sources": ["ZSB-G03", "ZSB-G01"],
            "record_keys": {
                "zsb_g03_symbol": rec["f03_symbol_key"],
                "zsb_g03_canonical": rec["f14_canonical_key"],
                "zsb_g01_declaration": wanted,
            },
            "test_only": rec["test_only"],
            "method_counts_zsb_f14": {
                "explicit": rec["f14"]["explicit_method_count"],
                "expanded": rec["f14"]["expanded_method_count"],
                "embedded_elements": rec["f14"]["embedded_element_count"],
                "note": (
                    "counts preserved verbatim from ZSB-G03/ZSB-F14; no "
                    "per-method identity list exists in the frozen inputs "
                    "for production-context pairs"
                ),
            },
        }
        for pk in rec["f03"].get("satisfaction_pair_keys", []):
            interface_pair_keys[pk] = rec["f14_canonical_key"]

    # --- pair universe: inline G03 keys + test-only pair items -------------
    test_pairs = {it["pair_key"]: it for it in g03t["f03_test_only_pairs"]["items"]}
    for pk in test_pairs:
        if pk not in interface_pair_keys:
            iface_pkg, iface_name = pk.split("|")[0], pk.split("|")[1]
            ck = "%s.%s" % (iface_pkg, iface_name)
            if ck not in interfaces:
                fail("test-only pair %r references unknown interface" % pk)
            interface_pair_keys[pk] = ck
    if len(interface_pair_keys) != g03i["counts"]["pairs_total"]:
        fail(
            "pair universe %d does not reconcile with ZSB-G03 "
            "counts.pairs_total %d (inline pair keys + test-only pair items)"
            % (len(interface_pair_keys), g03i["counts"]["pairs_total"])
        )

    production_pairs_without_method_identities = []
    pair_type_sides_unresolved = []
    pair_records = {}  # pair_key -> pair payload (for interfaces.json)

    for pk in sorted(interface_pair_keys):
        iface_pkg, iface_name, type_pkg, type_name, form = parse_pair_key(pk)
        iface_ck = interface_pair_keys[pk]
        is_test_only = pk in test_pairs

        candidates = by_pkg_name.get((type_pkg, type_name), [])
        if len(candidates) > 1:
            fail(
                "ambiguous satisfaction pair type side %s|%s: %d ZSB-G01 "
                "declarations share the identity (cannot join exactly)"
                % (type_pkg, type_name, len(candidates))
            )
        if candidates:
            can = candidates[0]["canonical"]
            resolution = {
                "joined": True,
                "zsb_g01_canonical_key": g01_key(can),
                "kind": can["kind"],
                "position": can["position"],
            }
        else:
            resolution = {
                "joined": False,
                "zsb_g01_canonical_key": None,
                "kind": None,
                "position": None,
            }

        pair = {
            "pair_key": pk,
            "form": form,
            "context": "test_only" if is_test_only else "production",
            "interface": iface_ck,
            "type_side": {
                "package_path": type_pkg,
                "name": type_name,
                "zsb_g01_declaration": resolution,
            },
        }
        if is_test_only:
            item = test_pairs[pk]
            pair["zsb_g03_test_only"] = {
                "type_declaration": {
                    "file": item["type"]["file"],
                    "line": item["type"]["line"],
                    "kind": item["type"]["kind"],
                    "test_only": item["type"]["test_only"],
                },
                "type_c01_resolution": item["type_c01_resolution"],
                "interface_c01_resolution": item["interface_c01_resolution"],
                "zsb_f14_item": {
                    "where": item["f14_item"]["where"],
                    "present": item["f14_item"]["present"],
                    "form_equal": item["f14_item"]["form_equal"],
                    "test_only_equal": item["f14_item"]["test_only_equal"],
                    "type_side_joined": item["f14_item"]["type_side_joined"],
                    "required_provided_verbatim_equal": item["f14_item"][
                        "required_provided_verbatim_equal"
                    ],
                },
                "required_methods_interface_side": item["f14_item"]["required"],
                "provided_methods_type_side": item["f14_item"]["provided"],
            }
        else:
            production_pairs_without_method_identities.append(pk)

        if not resolution["joined"]:
            entry = {
                "pair_key": pk,
                "form": form,
                "context": pair["context"],
                "interface": iface_ck,
                "type_side": {"package_path": type_pkg, "name": type_name},
                "evidence": (
                    "no ZSB-G01 declaration with an empty receiver exists at "
                    "package %s name %s; the identity is kept verbatim and "
                    "never joined by fallback"
                    % (type_pkg, type_name)
                ),
            }
            if is_test_only:
                entry["zsb_g03_test_only_type_declaration"] = {
                    "file": test_pairs[pk]["type"]["file"],
                    "line": test_pairs[pk]["type"]["line"],
                    "kind": test_pairs[pk]["type"]["kind"],
                    "source": "ZSB-G03 test_only.json type block (verbatim)",
                }
            pair_type_sides_unresolved.append(entry)

        pair_records[pk] = pair

    for ck in interfaces:
        interfaces[ck]["satisfaction_pairs"] = [
            pair_records[pk] for pk in sorted(interface_pair_keys)
            if pair_records[pk]["interface"] == ck
        ]

    # --- methods: F06 identity joins G01 on the full canonical identity ----
    methods = {}
    methods_unmatched_g01 = []
    funcs_out_of_scope = []
    receiver_index = {}  # (package_path, receiver) -> [method canonical keys]

    for rec in f06["callables"]:
        receiver = rec.get("receiver", "")
        key = "%s|%s|%s|%s|%s:%d:%d" % (
            rec["package_path"], receiver, rec["name"], rec["kind"],
            rec["file"], rec["line"], rec["column"],
        )
        if rec["kind"] == "func":
            funcs_out_of_scope.append(rec)
            g01_hit = key in decls
            if not g01_hit:
                methods_unmatched_g01.append(rec)
            continue

        g01_entry = decls.get(key)
        if g01_entry is None or g01_entry["canonical"]["kind"] != "method":
            methods_unmatched_g01.append(rec)
            continue

        recv_ident = (rec["package_path"], receiver)
        recv_cands = by_pkg_name.get(recv_ident, [])
        if len(recv_cands) > 1:
            fail("ambiguous receiver type %s|%s: %d ZSB-G01 declarations"
                 % (recv_ident[0], recv_ident[1], len(recv_cands)))
        recv_decl = None
        if recv_cands:
            can = recv_cands[0]["canonical"]
            recv_decl = {
                "zsb_g01_canonical_key": g01_key(can),
                "kind": can["kind"],
                "position": can["position"],
            }

        methods[key] = {
            "canonical": {
                "package_path": rec["package_path"],
                "receiver": receiver,
                "name": rec["name"],
                "kind": "method",
                "position": {
                    "file": rec["file"], "line": rec["line"],
                    "column": rec["column"],
                },
            },
            "sources": ["ZSB-F06", "ZSB-G01"],
            "record_keys": {
                "zsb_f06": rec["key"],
                "zsb_g01_declaration": key,
            },
            "signature_zsb_f06": {
                "signature": rec["signature"],
                "params": rec["params"],
                "results": rec["results"],
                "variadic": rec["variadic"],
                "receiver": {
                    "form": rec["receiver_form"],
                    "name": rec["receiver_name"],
                    "type": rec["receiver_type"],
                    "type_params": rec["receiver_type_params"],
                },
                "type_params": rec["type_params"],
                "exported": rec["exported"],
            },
            "receiver_type_declaration": recv_decl,
            "interface_links": [],
        }
        receiver_index.setdefault(recv_ident, []).append(key)

    # --- interface links: pair type side == method receiver identity -------
    methods_without_link = []
    for recv_ident in sorted(receiver_index):
        links = [
            pk for pk in sorted(interface_pair_keys)
            if (parse_pair_key(pk)[2], parse_pair_key(pk)[3]) == recv_ident
        ]
        for mk in receiver_index[recv_ident]:
            method = methods[mk]
            method["interface_links"] = [
                {
                    "interface": pair_records[pk]["interface"],
                    "pair_key": pk,
                    "form": pair_records[pk]["form"],
                    "context": pair_records[pk]["context"],
                }
                for pk in links
            ]
            if not links:
                methods_without_link.append(mk)

    return {
        "interfaces": interfaces,
        "methods": methods,
        "pair_count": len(pair_records),
        "production_pairs": production_pairs_without_method_identities,
        "pair_type_sides_unresolved": pair_type_sides_unresolved,
        "methods_unmatched_g01": methods_unmatched_g01,
        "methods_without_link": methods_without_link,
        "funcs_out_of_scope": funcs_out_of_scope,
    }


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(g03i, g03t, f06, g01):
    g03m = g03i["meta"]
    f06p = f06["provenance"]
    g01m = g01["meta"]
    return [
        {
            "task_id": "ZSB-G03",
            "artifact_path": INPUT_G03_INTERFACES,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": g03m["generator"],
            "producer_source_base_commit": EARLIER_BASE_COMMIT,
            "producer_mailbox_base_commit": g03m["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-G03",
            "artifact_path": INPUT_G03_TEST_ONLY,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer_generator": g03m["generator"],
            "producer_source_base_commit": EARLIER_BASE_COMMIT,
            "producer_mailbox_base_commit": g03m["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-F06",
            "artifact_path": INPUT_F06_CALLABLES,
            "artifact_sha256": INPUT_PINS[2][1],
            "producer_generator": f06p["generator"],
            "producer_source_base_commit": f06p["source_base_commit"],
            "producer_mailbox_base_commit": f06p["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-G01",
            "artifact_path": INPUT_G01_DECLARATIONS,
            "artifact_sha256": INPUT_PINS[3][1],
            "producer_generator": g01m["generator"],
            "producer_source_base_commit": g01m["source_base_commit"],
            "producer_mailbox_base_commit": g01m["mailbox_base_commit"],
        },
    ]


def base_meta(inputs):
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
            "offline navigation join only; identities and verbatim producer "
            "facts, no substitutability, satisfaction, completeness, "
            "coverage, ownership or architecture conclusion is made; "
            "interface-side method identities are preserved only where the "
            "frozen inputs carry them (test-only-context pairs)"
        ),
        "inputs": inputs,
        "identity_models": {
            "interface": (
                "ZSB-G03 f14_canonical key package_path.Name, joined to the "
                "ZSB-G01 declaration package_path||name|interface|file:line:"
                "column on exact identity (position disagreement = hard stop)"
            ),
            "method": (
                "ZSB-G01 canonical key package_path|receiver|name|method|"
                "file:line:column; a ZSB-F06 record joins only on the full "
                "seven-field exact identity"
            ),
            "satisfaction_pair": (
                "ZSB-G03 pair key interface_package|interface_name|type_"
                "package|type_name|form; the type side resolves to a "
                "ZSB-G01 declaration only on exact (package_path, name) "
                "identity among declarations with an empty receiver; zero "
                "candidates = explicit unmatched, more than one = hard stop"
            ),
            "interface_link": (
                "a method links to a satisfaction pair only when the pair "
                "type-side identity equals the method (package_path, "
                "receiver) identity; mechanical restatement of a ZSB-G03 "
                "pair, never a substitutability claim"
            ),
        },
        "cross_base_verification": CROSS_BASE_VERIFICATION,
    }


def emit(out_dir, built, g03i, g03t, f06, g01):
    os.makedirs(out_dir, exist_ok=True)
    inputs = input_meta(g03i, g03t, f06, g01)

    interfaces = built["interfaces"]
    methods = built["methods"]
    pair_records_total = built["pair_count"]
    prod_pairs = built["production_pairs"]
    unresolved_sides = built["pair_type_sides_unresolved"]
    methods_unmatched_g01 = built["methods_unmatched_g01"]
    methods_without_link = built["methods_without_link"]
    funcs = built["funcs_out_of_scope"]

    test_only_pairs = g03t["f03_test_only_pairs"]["items"]
    prod_pair_items = []
    for pk in prod_pairs:
        iface_pkg, iface_name, type_pkg, type_name, form = parse_pair_key(pk)
        prod_pair_items.append({
            "pair_key": pk,
            "form": form,
            "interface": interface_pair_iface(built, pk),
            "type_side": {"package_path": type_pkg, "name": type_name},
            "evidence": (
                "no interface-side method identity list exists in any "
                "frozen input for this production-context pair; ZSB-G03 "
                "records only per-interface method counts "
                "(explicit/expanded/embedded), preserved in interfaces.json; "
                "no method identity is inferred"
            ),
        })

    linked_methods = sum(1 for m in methods.values() if m["interface_links"])
    link_count = sum(len(m["interface_links"]) for m in methods.values())
    resolved_sides = sum(
        1 for pk in interfaces_pair_keys(built)
        if built_pair(built, pk)["type_side"]["zsb_g01_declaration"]["joined"]
    )
    by_form = {"pointer": 0, "value": 0}
    for m in methods.values():
        by_form[m["signature_zsb_f06"]["receiver"]["form"]] += 1

    receiver_types = sorted({
        (m["canonical"]["package_path"], m["canonical"]["receiver"])
        for m in methods.values()
    })
    receiver_types_resolved = sum(
        1 for t in receiver_types
        if any(
            m["receiver_type_declaration"] is not None
            for m in methods.values()
            if (m["canonical"]["package_path"], m["canonical"]["receiver"]) == t
        )
    )

    interfaces_doc = {
        "meta": base_meta(inputs),
        "counts": {
            "interfaces_keyed": len(interfaces),
            "by_context": {
                "production": sum(
                    1 for i in interfaces.values() if not i["test_only"]
                ),
                "test_only": sum(
                    1 for i in interfaces.values() if i["test_only"]
                ),
            },
            "satisfaction_pairs": pair_records_total,
            "pairs_by_context": {
                "production": len(prod_pair_items),
                "test_only": len(test_only_pairs),
            },
            "pair_type_sides_resolved_to_zsb_g01": resolved_sides,
            "pair_type_sides_without_zsb_g01_declaration": len(unresolved_sides),
            "pairs_with_interface_side_method_identities": len(test_only_pairs),
        },
        "interfaces": dict(sorted(interfaces.items())),
    }

    methods_doc = {
        "meta": base_meta(inputs),
        "counts": {
            "methods_keyed": len(methods),
            "by_receiver_form": dict(sorted(by_form.items())),
            "with_generic_receiver_type_params": sum(
                1 for m in methods.values()
                if m["signature_zsb_f06"]["receiver"]["type_params"]
            ),
            "receiver_types": len(receiver_types),
            "receiver_types_resolved_to_zsb_g01": receiver_types_resolved,
            "methods_linked_to_satisfaction_pairs": linked_methods,
            "interface_links_total": link_count,
            "methods_without_interface_link": len(methods_without_link),
        },
        "methods": dict(sorted(methods.items())),
    }

    unmatched_doc = {
        "meta": base_meta(inputs),
        "counts": {
            "satisfaction_pair_type_sides_without_zsb_g01_declaration": len(
                unresolved_sides
            ),
            "production_satisfaction_pairs_without_interface_method_"
            "identities_in_inputs": len(prod_pair_items),
            "zsb_f06_methods_not_linked_to_any_satisfaction_pair": len(
                methods_without_link
            ),
            "zsb_f06_callable_records_without_zsb_g01_declaration": len(
                methods_unmatched_g01
            ),
            "zsb_f06_func_callables_out_of_method_scope": len(funcs),
        },
        "unmatched": {
            "satisfaction_pair_type_sides_without_zsb_g01_declaration": {
                "count": len(unresolved_sides),
                "items": unresolved_sides,
            },
            "production_satisfaction_pairs_without_interface_method_"
            "identities_in_inputs": {
                "count": len(prod_pair_items),
                "items": prod_pair_items,
            },
            "zsb_f06_methods_not_linked_to_any_satisfaction_pair": {
                "count": len(methods_without_link),
                "items": [
                    {
                        "method_canonical_key": mk,
                        "receiver_type": {
                            "package_path": methods[mk]["canonical"][
                                "package_path"
                            ],
                            "name": methods[mk]["canonical"]["receiver"],
                        },
                        "receiver_form": methods[mk]["signature_zsb_f06"][
                            "receiver"
                        ]["form"],
                        "evidence": (
                            "receiver type identity is not the type side of "
                            "any ZSB-G03 satisfaction pair; no interface link "
                            "is asserted"
                        ),
                    }
                    for mk in sorted(methods_without_link)
                ],
            },
            "zsb_f06_callable_records_without_zsb_g01_declaration": {
                "count": len(methods_unmatched_g01),
                "items": [
                    {
                        "zsb_f06_key": rec["key"],
                        "kind": rec["kind"],
                        "position": {
                            "file": rec["file"], "line": rec["line"],
                            "column": rec["column"],
                        },
                        "evidence": (
                            "no ZSB-G01 declaration at the full canonical "
                            "identity; never joined by fallback"
                        ),
                    }
                    for rec in sorted(methods_unmatched_g01,
                                      key=lambda r: r["key"])
                ],
            },
            "zsb_f06_func_callables_out_of_method_scope": {
                "count": len(funcs),
                "items": [
                    {
                        "zsb_f06_key": rec["key"],
                        "position": {
                            "file": rec["file"], "line": rec["line"],
                            "column": rec["column"],
                        },
                        "exported": rec["exported"],
                        "zsb_g01_declaration_joined": (
                            "%s||%s|func|%s:%d:%d" % (
                                rec["package_path"], rec["name"],
                                rec["file"], rec["line"], rec["column"],
                            ) in g01["declarations"]
                        ),
                        "evidence": (
                            "kind=func records carry no receiver and are "
                            "outside the ZSB-H05 interface-method navigation "
                            "scope; accounted here, never keyed in "
                            "methods.json"
                        ),
                    }
                    for rec in sorted(funcs, key=lambda r: r["key"])
                ],
            },
        },
    }

    summary_doc = {
        "meta": base_meta(inputs),
        "input_reconciliation": {
            "zsb_g03_interfaces": {
                "interface_records": len(g03i["interfaces"]),
                "interface_records_keyed": len(interfaces),
                "declared_pairs_total": g03i["counts"]["pairs_total"],
                "pair_records_joined": pair_records_total,
                "dropped_records": 0,
            },
            "zsb_g03_test_only": {
                "test_only_pair_items": len(test_only_pairs),
                "pair_records_joined_as_test_only_context": len(test_only_pairs),
                "pairs_with_required_and_provided_method_identities": sum(
                    1 for it in test_only_pairs
                    if it["f14_item"]["required"] is not None
                    and it["f14_item"]["provided"] is not None
                ),
                "declared_counts_preserved_verbatim": dict(
                    sorted(g03t["counts"].items())
                ),
                "dropped_records": 0,
            },
            "zsb_f06": {
                "callable_records": len(f06["callables"]),
                "method_records_keyed": len(methods),
                "func_records_out_of_method_scope": len(funcs),
                "records_without_zsb_g01_declaration": len(methods_unmatched_g01),
                "dropped_records": 0,
            },
            "zsb_g01": {
                "declaration_records": len(g01["declarations"]),
                "interface_declarations_joined": len(interfaces),
                "method_declarations_joined": len(methods),
                "type_side_declarations_resolved": resolved_sides,
                "other_declarations_referenced": 0,
                "note": (
                    "declarations not referenced by any join above are "
                    "simply not consumed; no completeness claim is made "
                    "about the ZSB-G01 universe"
                ),
            },
        },
        "join_results": {
            "interfaces_joined_to_zsb_g01_exact_identity": len(interfaces),
            "methods_joined_to_zsb_g01_exact_identity": len(methods),
            "satisfaction_pairs": pair_records_total,
            "pairs_production_context": len(prod_pair_items),
            "pairs_test_only_context": len(test_only_pairs),
            "pair_type_sides_resolved": resolved_sides,
            "pair_type_sides_unresolved": len(unresolved_sides),
            "pairs_with_interface_side_method_identities": len(test_only_pairs),
            "production_pairs_without_interface_side_method_identities": len(
                prod_pair_items
            ),
            "methods_with_interface_links": linked_methods,
            "interface_links_total": link_count,
            "methods_without_interface_links": len(methods_without_link),
            "guessed_joins": 0,
        },
        "output_counts": {
            "interfaces_json_interfaces": len(interfaces),
            "methods_json_methods": len(methods),
            "unmatched_json_items_total": (
                len(unresolved_sides) + len(prod_pair_items)
                + len(methods_without_link) + len(methods_unmatched_g01)
                + len(funcs)
            ),
            "duplicate_keys": 0,
        },
    }

    payloads = (
        ("interfaces.json", interfaces_doc),
        ("methods.json", methods_doc),
        ("unmatched.json", unmatched_doc),
        ("summary.json", summary_doc),
    )
    for name, payload in payloads:
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h05"
        with open(tmp_target, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=2, sort_keys=True)
            fh.write("\n")
        os.replace(tmp_target, target)


def interfaces_pair_keys(built):
    # stable view of every pair key with its record
    keys = set()
    for iface in built["interfaces"].values():
        for pair in iface["satisfaction_pairs"]:
            keys.add(pair["pair_key"])
    return keys


def built_pair(built, pk):
    for iface in built["interfaces"].values():
        for pair in iface["satisfaction_pairs"]:
            if pair["pair_key"] == pk:
                return pair
    return None


def interface_pair_iface(built, pk):
    pair = built_pair(built, pk)
    return pair["interface"] if pair else None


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
    # a plain checkout; any other checkout is judged solely by the pinned
    # mailbox blobs extracted below).
    head_now = git(args.repo, "rev-parse", "HEAD").stdout.strip()
    if head_now == resolved:
        for path, pin, _task in INPUT_PINS:
            wt = os.path.join(args.repo, path)
            if not os.path.isfile(wt):
                fail("working tree at mailbox commit is missing input %s" % path)
            got = sha256_file(wt)
            if got != pin:
                fail("working-tree input %s hashes to %s, pinned %s"
                     % (path, got, pin))

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    g03i = load_json(extracted[INPUT_G03_INTERFACES], "ZSB-G03 interfaces.json")
    g03t = load_json(extracted[INPUT_G03_TEST_ONLY], "ZSB-G03 test_only.json")
    f06 = load_json(extracted[INPUT_F06_CALLABLES], "ZSB-F06 callables.json")
    g01 = load_json(extracted[INPUT_G01_DECLARATIONS], "ZSB-G01 declarations.json")

    check_g03_interfaces(g03i)
    check_g03_test_only(g03t)
    check_f06(f06)
    check_g01(g01)

    built = build(g03i, g03t, f06, g01)
    emit(args.out_dir, built, g03i, g03t, f06, g01)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h05: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
