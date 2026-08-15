#!/usr/bin/env python3
"""ZSB-H02 — Go construction-site declaration navigation (exact-identity join).

Attaches every ZSB-F07 composite literal (construction site) to the exact
named-type declaration and the exact enclosing callable declaration recorded
in the ZSB-G01 declaration lookup:

  * ZSB-F07  zcode_docs/artifacts/ZSB-F07/composite_literals.json  (329 sites)
  * ZSB-G01  zcode_docs/artifacts/ZSB-G01/declarations.json        (836 keys)

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. Both frozen inputs are extracted from the pinned mailbox commit's blobs
     (never from a mutable working tree) into a task-private mktemp scratch
     dir (removed on exit) and their SHA-256 must equal the frozen pins.
  3. Both inputs parse as JSON and pass structural integrity checks
     (ZSB-F07 literal model self-consistency; ZSB-G01 canonical key rebuild
     and declared-count reconciliation).

Join rules (mechanical; no name-only joins, no fallbacks):

  * A ZSB-F07 `named_type` identity block joins a ZSB-G01 declaration ONLY
    on EXACT canonical identity: package_path + receiver('') + name + kind
    AND exact position agreement (file, line, column) — i.e. the full
    ZSB-G01 canonical key `package|receiver|name|kind|file:line:column`.
  * A ZSB-F07 `callable` block of kind func/method joins a ZSB-G01
    declaration under the same exact-identity rule.
  * Same package_path + receiver + name in ZSB-G01 with a differing kind or
    position is a hard stop (inconsistent frozen inputs -> exit 1, no output).
  * Records with NO stable declaration identity are NEVER joined by a name
    or package fallback; they are kept explicit and listed verbatim with
    evidence under `unmatched.json`:
      - `named_external` types (declared outside the XUI module; ZSB-G01
        holds no such declaration),
      - `anonymous` types (unnamed; no named-type identity exists),
      - `package_init` enclosing callables (package initialization is not a
        Go declaration; ZSB-F13/ZSB-G01 classify <package-init> as a
        synthetic non-keyed record),
      - `func_lit` enclosing callables (a function literal has no
        package-level declaration identity),
      - any func/method or named-type identity whose exact-key lookup found
        no ZSB-G01 record (currently 0; stays explicit if ever non-zero).
  * Duplicate site keys (file:line:column) are a hard stop.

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

TASK_ID = "ZSB-H02"
GENERATOR = "zcode_docs/tools/ZSB-H02"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H02 source-checks (issue #526 frozen "
    "contract); ancestor of the ZSB-F07 producer source base "
    "147231777d3e84e2519df8f27f4166bd506cc8be with zero production Go/Web "
    "file differences, so every recorded position resolves identically at "
    "64499df"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

INPUT_LITERALS = "zcode_docs/artifacts/ZSB-F07/composite_literals.json"
INPUT_DECLARATIONS = "zcode_docs/artifacts/ZSB-G01/declarations.json"
INPUT_PINS = [
    (INPUT_LITERALS,
     "dc9e99030e95125fad9721df3b4ed7d67ad70323decda4972bc467c5c33fa069",
     "ZSB-F07"),
    (INPUT_DECLARATIONS,
     "68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2",
     "ZSB-G01"),
]

TYPE_CLASSES = ("named_xui", "named_external", "anonymous")
TYPE_KINDS = ("array", "map", "slice", "struct")
FORMS = ("empty", "keyed", "mixed", "positional")
NAMED_TYPE_KINDS = ("alias", "array", "map", "slice", "struct")
CALLABLE_KINDS = ("func", "func_lit", "method", "package_init")
DECLARATION_CALLABLE_KINDS = ("func", "method")
NON_DECLARATION_CALLABLE_KINDS = ("func_lit", "package_init")

JOIN_STATUS_JOINED = "joined_exact_identity"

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
# Gate step 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h02-inputs-")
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

def position_ok(pos):
    return (
        isinstance(pos, dict)
        and is_str(pos.get("file"))
        and is_int(pos.get("line")) and pos["line"] >= 1
        and is_int(pos.get("column")) and pos["column"] >= 1
    )


def identity_block_ok(rec, key, kind_whitelist, require_empty_receiver):
    if not isinstance(rec, dict):
        fail("ZSB-F07 %s: identity block is not an object" % key)
    if not is_str(rec.get("package_path")):
        fail("ZSB-F07 %s: bad identity package_path" % key)
    if not is_str(rec.get("name")) and rec.get("name") != "":
        fail("ZSB-F07 %s: bad identity name" % key)
    if not isinstance(rec.get("receiver"), str):
        fail("ZSB-F07 %s: bad identity receiver" % key)
    if rec.get("kind") not in kind_whitelist:
        fail("ZSB-F07 %s: bad identity kind %r" % (key, rec.get("kind")))
    if require_empty_receiver and rec["receiver"] != "":
        fail("ZSB-F07 %s: receiver must be empty" % key)
    if not position_ok(rec):
        fail("ZSB-F07 %s: bad identity position" % key)


def check_f07(doc):
    if not isinstance(doc, dict) or not isinstance(doc.get("literals"), list):
        fail("ZSB-F07 malformed: missing/invalid literals list")
    prov = doc.get("provenance")
    if not isinstance(prov, dict) or prov.get("task_id") != "ZSB-F07":
        fail("ZSB-F07 malformed: provenance.task_id != ZSB-F07")
    if not is_str(prov.get("module_path")):
        fail("ZSB-F07 malformed: provenance.module_path missing")
    if not is_int(doc.get("literal_count")):
        fail("ZSB-F07 malformed: literal_count missing/not an int")
    if doc["literal_count"] != len(doc["literals"]):
        fail(
            "ZSB-F07 literal_count %d != %d literal records"
            % (doc["literal_count"], len(doc["literals"]))
        )

    seen_sites = {}
    prev_order = None
    for lit in doc["literals"]:
        if not position_ok(lit):
            fail("ZSB-F07 literal: bad position block")
        site_key = "%s:%d:%d" % (lit["file"], lit["line"], lit["column"])
        if site_key in seen_sites:
            fail(
                "ZSB-F07 duplicate literal position (site key) %r"
                % site_key
            )
        seen_sites[site_key] = True
        if not is_str(lit.get("package_path")):
            fail("ZSB-F07 %s: bad package_path" % site_key)
        if lit.get("type_class") not in TYPE_CLASSES:
            fail("ZSB-F07 %s: bad type_class" % site_key)
        if lit.get("type_kind") not in TYPE_KINDS:
            fail("ZSB-F07 %s: bad type_kind" % site_key)
        if lit.get("class") != "%s_%s" % (lit["type_class"], lit["type_kind"]):
            fail(
                "ZSB-F07 %s: class %r does not rebuild from type_class+type_kind"
                % (site_key, lit.get("class"))
            )
        if not is_str(lit.get("static_type")):
            fail("ZSB-F07 %s: bad static_type" % site_key)
        if not isinstance(lit.get("type_elided"), bool):
            fail("ZSB-F07 %s: bad type_elided" % site_key)
        if lit.get("form") not in FORMS:
            fail("ZSB-F07 %s: bad form" % site_key)
        for f in ("element_count", "keyed_elements", "positional_elements"):
            if not is_int(lit.get(f)) or lit[f] < 0:
                fail("ZSB-F07 %s: bad %s" % (site_key, f))
        if lit["keyed_elements"] + lit["positional_elements"] != lit["element_count"]:
            fail(
                "ZSB-F07 %s: keyed+positional != element_count" % site_key
            )
        expect_form = (
            "empty" if lit["element_count"] == 0
            else "keyed" if lit["positional_elements"] == 0
            else "positional" if lit["keyed_elements"] == 0
            else "mixed"
        )
        if lit["form"] != expect_form:
            fail(
                "ZSB-F07 %s: form %r does not rebuild from element counts (%r)"
                % (site_key, lit["form"], expect_form)
            )
        fields = lit.get("struct_fields")
        want_fields = lit["form"] == "keyed" and lit["type_kind"] == "struct"
        if want_fields:
            if not isinstance(fields, list) or not all(
                is_str(f) for f in fields
            ):
                fail("ZSB-F07 %s: bad struct_fields" % site_key)
            if len(fields) != lit["keyed_elements"]:
                fail(
                    "ZSB-F07 %s: struct_fields length != keyed_elements"
                    % site_key
                )
        elif fields is not None:
            fail(
                "ZSB-F07 %s: struct_fields present for non-keyed-struct literal"
                % site_key
            )

        if lit["type_class"] == "named_xui":
            if "named_type" not in lit or "external_type" in lit:
                fail("ZSB-F07 %s: named_xui literal without named_type block"
                     % site_key)
            identity_block_ok(
                lit["named_type"], "%s named_type" % site_key,
                NAMED_TYPE_KINDS, require_empty_receiver=True,
            )
        elif lit["type_class"] == "named_external":
            if "external_type" not in lit or "named_type" in lit:
                fail("ZSB-F07 %s: named_external literal without external_type"
                     % site_key)
            ext = lit["external_type"]
            if not isinstance(ext, dict):
                fail("ZSB-F07 %s: external_type is not an object" % site_key)
            for f in ("package_path", "name"):
                if not is_str(ext.get(f)):
                    fail("ZSB-F07 %s: bad external_type.%s" % (site_key, f))
            if ext.get("package_path").startswith(prov["module_path"]):
                fail(
                    "ZSB-F07 %s: external_type inside the XUI module" % site_key
                )
        else:
            if "named_type" in lit or "external_type" in lit:
                fail(
                    "ZSB-F07 %s: anonymous literal carries a named type block"
                    % site_key
                )

        ca = lit.get("callable")
        identity_block_ok(
            ca, "%s callable" % site_key, CALLABLE_KINDS,
            require_empty_receiver=False,
        )
        if ca["kind"] in DECLARATION_CALLABLE_KINDS and not is_str(ca.get("name")):
            fail("ZSB-F07 %s: func/method callable with empty name" % site_key)
        if ca["kind"] in NON_DECLARATION_CALLABLE_KINDS and ca.get("name") != "":
            fail(
                "ZSB-F07 %s: %s callable must have an empty name"
                % (site_key, ca["kind"])
            )

        order = (lit["package_path"], lit["file"], lit["line"], lit["column"])
        if prev_order is not None and order < prev_order:
            fail(
                "ZSB-F07 literals not sorted by package_path,file,line,column at %s"
                % site_key
            )
        prev_order = order


def check_g01(doc):
    for section in ("classifications", "counts", "declarations", "meta",
                    "unmatched"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G01 malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-G01":
        fail("ZSB-G01 malformed: meta.task_id != ZSB-G01")

    by_kind = {}
    for key, entry in doc["declarations"].items():
        can = entry.get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-G01 declaration %r: missing canonical" % key)
        pos = can.get("position")
        if not position_ok(pos):
            fail("ZSB-G01 declaration %r: bad canonical.position" % key)
        for f in ("package_path", "receiver", "name", "kind"):
            if not isinstance(can.get(f), str):
                fail("ZSB-G01 declaration %r: bad canonical.%s" % (key, f))
        rebuilt = "%s|%s|%s|%s|%s:%d:%d" % (
            can["package_path"], can["receiver"], can["name"], can["kind"],
            pos["file"], pos["line"], pos["column"],
        )
        if key != rebuilt:
            fail(
                "ZSB-G01 canonical key %r does not rebuild from canonical"
                " identity" % key
            )
        by_kind[can["kind"]] = by_kind.get(can["kind"], 0) + 1

    counts = doc["counts"]
    if counts.get("declarations_keyed") != len(doc["declarations"]):
        fail("ZSB-G01 counts.declarations_keyed does not reconcile")
    if dict(counts.get("by_kind") or {}) != by_kind:
        fail("ZSB-G01 counts.by_kind does not reconcile with declarations")


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def canonical_key(package_path, receiver, name, kind, pos):
    return "%s|%s|%s|%s|%s:%d:%d" % (
        package_path, receiver, name, kind,
        pos["file"], pos["line"], pos["column"],
    )


def lookup_exact(decls, by_name, ident, origin):
    """Exact canonical-identity lookup; never a name-only join.

    Returns the ZSB-G01 canonical key, or None when no exact counterpart
    exists. Same package+receiver+name with a differing kind or position is
    a hard stop (inconsistent frozen inputs).
    """
    key = canonical_key(
        ident["package_path"], ident["receiver"], ident["name"],
        ident["kind"], ident,
    )
    if key in decls:
        return key
    for cand in by_name.get(
        (ident["package_path"], ident["receiver"], ident["name"]), []
    ):
        fail(
            "identity disagreement at %s.%s (%s): ZSB-F07 identity %s has no "
            "exact ZSB-G01 counterpart but ZSB-G01 keys %s for the same "
            "package/receiver/name — inconsistent frozen inputs"
            % (ident["package_path"], ident["name"], origin,
               "%s:%d:%d kind=%s" % (ident["file"], ident["line"],
                                     ident["column"], ident["kind"]),
               cand)
        )
    return None


def declaration_ref(decls, key):
    can = decls[key]["canonical"]
    pos = can["position"]
    return {
        "canonical_key": key,
        "package_path": can["package_path"],
        "receiver": can["receiver"],
        "name": can["name"],
        "kind": can["kind"],
        "position": {
            "file": pos["file"], "line": pos["line"], "column": pos["column"],
        },
    }


def literal_block(lit):
    block = {
        "package_path": lit["package_path"],
        "position": {
            "file": lit["file"], "line": lit["line"], "column": lit["column"],
        },
        "class": lit["class"],
        "type_class": lit["type_class"],
        "type_kind": lit["type_kind"],
        "static_type": lit["static_type"],
        "type_elided": lit["type_elided"],
        "form": lit["form"],
        "element_count": lit["element_count"],
        "keyed_elements": lit["keyed_elements"],
        "positional_elements": lit["positional_elements"],
    }
    if lit.get("struct_fields") is not None:
        block["struct_fields"] = list(lit["struct_fields"])
    return block


def build(f07, g01):
    decls = g01["declarations"]
    by_name = {}
    for key in decls:
        can = decls[key]["canonical"]
        by_name.setdefault(
            (can["package_path"], can["receiver"], can["name"]), []
        ).append(key)

    sites = {}
    unmatched = {
        "named_type_without_g01_declaration": [],
        "named_external_types": [],
        "anonymous_types": [],
        "callable_without_g01_declaration": [],
        "package_init_callables": [],
        "func_lit_callables": [],
    }

    for lit in f07["literals"]:
        site_key = "%s:%d:%d" % (lit["file"], lit["line"], lit["column"])

        # --- named-type declaration join ---------------------------------
        if lit["type_class"] == "named_xui":
            gkey = lookup_exact(
                decls, by_name, lit["named_type"], "named_type"
            )
            if gkey is None:
                named_type_status = "unresolved_no_g01_record"
                unmatched["named_type_without_g01_declaration"].append({
                    "site_key": site_key,
                    "named_type": dict(lit["named_type"]),
                    "evidence": (
                        "no ZSB-G01 declaration at canonical identity %s "
                        "(exact-identity join failed; never joined by a "
                        "name fallback)"
                        % canonical_key(
                            lit["named_type"]["package_path"],
                            lit["named_type"]["receiver"],
                            lit["named_type"]["name"],
                            lit["named_type"]["kind"],
                            lit["named_type"],
                        )
                    ),
                })
            else:
                named_type_status = JOIN_STATUS_JOINED
        elif lit["type_class"] == "named_external":
            gkey = None
            named_type_status = "external_no_module_declaration"
            unmatched["named_external_types"].append({
                "site_key": site_key,
                "external_type": dict(lit["external_type"]),
                "static_type": lit["static_type"],
                "evidence": (
                    "type %s.%s is declared outside the XUI module; ZSB-G01 "
                    "holds no declaration for it and no join is attempted"
                    % (lit["external_type"]["package_path"],
                       lit["external_type"]["name"])
                ),
            })
        else:
            gkey = None
            named_type_status = "anonymous_no_type_identity"
            unmatched["anonymous_types"].append({
                "site_key": site_key,
                "static_type": lit["static_type"],
                "type_kind": lit["type_kind"],
                "evidence": (
                    "unnamed %s type %r carries no named-type identity; no "
                    "declaration join exists by construction"
                    % (lit["type_kind"], lit["static_type"])
                ),
            })

        # --- enclosing callable declaration join -------------------------
        ca = lit["callable"]
        if ca["kind"] in DECLARATION_CALLABLE_KINDS:
            ckey = lookup_exact(decls, by_name, ca, "enclosing_callable")
            if ckey is None:
                callable_status = "unresolved_no_g01_record"
                unmatched["callable_without_g01_declaration"].append({
                    "site_key": site_key,
                    "callable": dict(ca),
                    "evidence": (
                        "no ZSB-G01 declaration at canonical identity %s "
                        "(exact-identity join failed; never joined by a "
                        "name fallback)"
                        % canonical_key(ca["package_path"], ca["receiver"],
                                        ca["name"], ca["kind"], ca)
                    ),
                })
            else:
                callable_status = JOIN_STATUS_JOINED
        elif ca["kind"] == "package_init":
            ckey = None
            callable_status = "package_init_not_a_declaration"
            unmatched["package_init_callables"].append({
                "site_key": site_key,
                "callable": dict(ca),
                "evidence": (
                    "the enclosing callable is package initialization "
                    "(package-level ValueSpec at %s:%d:%d): not a Go "
                    "declaration; ZSB-F13/ZSB-G01 classify <package-init> "
                    "as a synthetic never-keyed record, so no declaration "
                    "join exists and none is guessed"
                    % (ca["file"], ca["line"], ca["column"])
                ),
            })
        else:
            ckey = None
            callable_status = "func_lit_not_a_named_declaration"
            unmatched["func_lit_callables"].append({
                "site_key": site_key,
                "callable": dict(ca),
                "evidence": (
                    "the enclosing callable is a function literal "
                    "('func' keyword at %s:%d:%d): it has no package-level "
                    "declaration identity; never joined by a name fallback"
                    % (ca["file"], ca["line"], ca["column"])
                ),
            })

        sites[site_key] = {
            "literal": literal_block(lit),
            "named_type_declaration": (
                declaration_ref(decls, gkey) if gkey is not None else None
            ),
            "enclosing_callable_declaration": (
                declaration_ref(decls, ckey) if ckey is not None else None
            ),
            "join_status": {
                "named_type": named_type_status,
                "enclosing_callable": callable_status,
            },
            "record_keys": {
                "zsb_f07_site": site_key,
                "zsb_g01_named_type": gkey,
                "zsb_g01_callable": ckey,
            },
        }

    if len(sites) != len(f07["literals"]):
        fail("duplicate construction-site key (hard stop)")
    return sites, unmatched


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(f07, g01):
    prov = f07["provenance"]
    g01m = g01["meta"]
    return [
        {
            "task_id": "ZSB-F07",
            "artifact_path": INPUT_LITERALS,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": prov["generator"],
            "producer_declared_source_base": prov["source_base_commit"],
            "producer_mailbox_base": prov["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-G01",
            "artifact_path": INPUT_DECLARATIONS,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer_generator": g01m["generator"],
            "producer_declared_source_base": g01m["source_base_commit"],
            "producer_mailbox_base": g01m["mailbox_base_commit"],
        },
    ]


META_CORE = {
    "task_id": TASK_ID,
    "generator": GENERATOR,
    "source_base_commit": SOURCE_BASE_COMMIT,
    "mailbox_base_commit": MAILBOX_BASE_COMMIT,
    "runtime": "python3 stdlib only (pure join; no Go compilation)",
    "determinism": (
        "output depends only on the frozen input bytes: JSON with all object "
        "keys sorted, arrays sorted by site key or canonical key, indent 2, "
        "trailing newline; no timestamps, host paths, environment data or "
        "runtime versions; two fresh runs are byte-identical"
    ),
    "scope_note": (
        "navigation data only: which named type and which enclosing callable "
        "declaration each composite literal constructs under exact identity; "
        "no ownership, contract, provider, consumer, correctness, coverage "
        "or architecture conclusion is drawn"
    ),
}


def counts_of(sites, unmatched):
    by_class = {}
    by_form = {}
    by_type_status = {}
    by_callable_status = {}
    for site in sites.values():
        lit = site["literal"]
        by_class[lit["class"]] = by_class.get(lit["class"], 0) + 1
        by_form[lit["form"]] = by_form.get(lit["form"], 0) + 1
        st = site["join_status"]["named_type"]
        by_type_status[st] = by_type_status.get(st, 0) + 1
        st = site["join_status"]["enclosing_callable"]
        by_callable_status[st] = by_callable_status.get(st, 0) + 1
    return {
        "construction_sites": len(sites),
        "by_class": dict(sorted(by_class.items())),
        "by_form": dict(sorted(by_form.items())),
        "by_named_type_join_status": dict(sorted(by_type_status.items())),
        "by_enclosing_callable_join_status": dict(
            sorted(by_callable_status.items())
        ),
        "distinct_named_type_declarations_referenced": len({
            s["record_keys"]["zsb_g01_named_type"]
            for s in sites.values()
            if s["record_keys"]["zsb_g01_named_type"] is not None
        }),
        "distinct_callable_declarations_referenced": len({
            s["record_keys"]["zsb_g01_callable"]
            for s in sites.values()
            if s["record_keys"]["zsb_g01_callable"] is not None
        }),
        "unmatched_items_total": sum(
            len(v) for v in unmatched.values()
        ),
    }


def emit(out_dir, sites, unmatched, f07, g01):
    os.makedirs(out_dir, exist_ok=True)

    join_model = {
        "join_rule": (
            "exact canonical identity only: package_path + receiver + name "
            "+ kind AND exact position agreement (file, line, column) — "
            "the full ZSB-G01 canonical key; name-only or package-only "
            "matching is never performed"
        ),
        "joined_axes": (
            "ZSB-F07 literal.named_type (type_class=named_xui) and "
            "ZSB-F07 literal.callable (kind=func|method) each join a "
            "ZSB-G01 declarations key"
        ),
        "identity_disagreement": (
            "hard stop: same package/receiver/name in ZSB-G01 with a "
            "differing kind or position means inconsistent frozen inputs; "
            "exit 1, no output"
        ),
        "duplicate_site_key": (
            "hard stop: two literals at the same file:line:column; exit 1, "
            "no output"
        ),
        "explicit_non_joins": (
            "named_external types, anonymous types, package_init and "
            "func_lit enclosing callables carry no stable declaration "
            "identity in ZSB-G01: kept explicit with null references and "
            "listed verbatim under unmatched.json; no guessed joins"
        ),
        "guessed_joins": "none",
    }
    site_key_model = (
        "repo-relative file + line + column of the ZSB-F07 CompositeLit "
        "node (ZSB-F07 literal_key convention: unique within a file; sites "
        "sorted by site key)"
    )

    counts = counts_of(sites, unmatched)

    doc = dict(META_CORE)
    doc.update({
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "inputs": input_meta(f07, g01),
        "site_key_model": site_key_model,
        "join_model": join_model,
        "counts": counts,
        "construction_sites": dict(sorted(sites.items())),
    })

    unmatched_doc = dict(META_CORE)
    unmatched_doc.update({
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "inputs": input_meta(f07, g01),
        "site_key_model": site_key_model,
        "join_model": join_model,
        "counts": {
            "unmatched_items_total": counts["unmatched_items_total"],
            "by_section": dict(sorted(
                (name, len(items)) for name, items in unmatched.items()
            )),
        },
        "unmatched": {
            name: {
                "count": len(items),
                "items": sorted(items, key=lambda i: i["site_key"]),
            }
            for name, items in sorted(unmatched.items())
        },
    })

    summary = dict(META_CORE)
    summary.update({
        "inputs": input_meta(f07, g01),
        "input_reconciliation": {
            "zsb_f07": {
                "literal_records": len(f07["literals"]),
                "declared_literal_count": f07["literal_count"],
                "records_keyed_as_sites": len(sites),
                "dropped_records": 0,
            },
            "zsb_g01": {
                "declaration_records": len(g01["declarations"]),
                "referenced_by_exact_identity": (
                    counts["distinct_named_type_declarations_referenced"]
                    + counts["distinct_callable_declarations_referenced"]
                ),
                "note": (
                    "ZSB-G01 declarations not referenced by any literal are "
                    "simply not construction sites; they are neither "
                    "dropped from ZSB-G01 nor altered here"
                ),
            },
        },
        "join_reconciliation": {
            "named_type_axis": {
                "joined_exact_identity": counts[
                    "by_named_type_join_status"
                ].get(JOIN_STATUS_JOINED, 0),
                "anonymous_no_type_identity": counts[
                    "by_named_type_join_status"
                ].get("anonymous_no_type_identity", 0),
                "external_no_module_declaration": counts[
                    "by_named_type_join_status"
                ].get("external_no_module_declaration", 0),
                "unresolved_no_g01_record": counts[
                    "by_named_type_join_status"
                ].get("unresolved_no_g01_record", 0),
                "axis_total": len(sites),
            },
            "enclosing_callable_axis": {
                "joined_exact_identity": counts[
                    "by_enclosing_callable_join_status"
                ].get(JOIN_STATUS_JOINED, 0),
                "package_init_not_a_declaration": counts[
                    "by_enclosing_callable_join_status"
                ].get("package_init_not_a_declaration", 0),
                "func_lit_not_a_named_declaration": counts[
                    "by_enclosing_callable_join_status"
                ].get("func_lit_not_a_named_declaration", 0),
                "unresolved_no_g01_record": counts[
                    "by_enclosing_callable_join_status"
                ].get("unresolved_no_g01_record", 0),
                "axis_total": len(sites),
            },
            "identity_disagreements": 0,
            "guessed_joins": 0,
        },
        "output_counts": counts,
    })

    for name, payload in (
        ("construction_sites.json", doc),
        ("unmatched.json", unmatched_doc),
        ("summary.json", summary),
    ):
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h02"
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
    for path, pin, task in INPUT_PINS:
        with open(extracted[path], "r", encoding="utf-8") as fh:
            try:
                docs[path] = json.load(fh)
            except json.JSONDecodeError as exc:
                fail("%s input is not valid JSON: %s" % (task, exc))

    f07 = docs[INPUT_LITERALS]
    g01 = docs[INPUT_DECLARATIONS]
    check_f07(f07)
    check_g01(g01)

    sites, unmatched = build(f07, g01)
    emit(args.out_dir, sites, unmatched, f07, g01)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h02: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
