#!/usr/bin/env python3
"""ZSB-K02: Go test reference -> callable evidence neighborhood (Issue #579).

Deterministic pure-stdlib join (python3 only; no Go toolchain, no network)
attaching the production callable evidence neighborhood to every test/helper
production reference published by ZSB-J03:

  inputs (frozen pins, verified as mailbox-commit blobs AND on disk when the
  checkout sits at the mailbox base):
    zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json
                                        (418 entrypoint neighborhoods,
                                         2848 production references)
    zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json
                                        (145 helper neighborhoods,
                                         257 production references)
    zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json
                                        (422 callable evidence neighborhoods
                                         keyed by the exact ZSB-I01 canonical
                                         identity pkg|recv|name|kind|f:l:c)

  outputs (written only after EVERY gate passes; otherwise exit 1, no output):
    test_callable_neighborhoods.json   (J03 test topology verbatim + the
                                        callable attachment per reference)
    helper_callable_neighborhoods.json (J03 helper topology verbatim + the
                                        callable attachment per reference)
    unmatched.json                     (references resolving to no exactly-one
                                        ZSB-J01 callable, explicit reasons)
    summary.json                       (counts + full reconciliation)

Join rule (exact identity only; never name-only, never nearest-match):
a J03 production reference is attached to a ZSB-J01 callable neighborhood iff
the J03 producer-recorded production_declaration identity and the ZSB-J01
canonical callable key agree EXACTLY on all seven fields -- package_path,
receiver, name, kind, declaration file, declaration line, declaration column.
The J03 test/helper topology (entrypoints, helpers, package identities,
enclosure proofs, lifecycle/helper facts, run/fuzz children) and every
reference site are preserved verbatim; only the callable_attachment block is
added per reference. A reference whose declaration kind is not a callable
kind in the rebuilt J01 universe (func/method only) is unmatched with reason
non_callable_declaration_kind; a callable-kind reference whose exact 7-field
identity is not a J01 key is unmatched with reason
no_callable_at_exact_identity; a J03 declaration that shares the 4-field
identity (package, receiver, name, kind) with a J01 callable but disagrees on
the declaration position is a HARD STOP (canonical-position conflict, never a
silent non-join).

Navigation only: no coverage, adequacy, causality, behavior, quality or
completeness claim is made or implied.

All gates run BEFORE any output byte is written; on any failure the tool
exits 1 and writes nothing. --pin overrides exist for the negative gate-test
harness ONLY and are never used for real output.
"""

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
from collections import Counter

# ---------------------------------------------------------------------------
# Frozen pins.
# ---------------------------------------------------------------------------

TASK_ID = "ZSB-K02"
GENERATOR = "zcode_docs/tools/ZSB-K02"

MAILBOX_BASE = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

INPUT_PINS = [
    ("zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json",
     "7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858",
     "ZSB-J03", "test"),
    ("zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json",
     "32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80",
     "ZSB-J03", "helper"),
    ("zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json",
     "8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133",
     "ZSB-J01", None),
]

MODULE_PATH = "github.com/wcyws/xui"

ENTRYPOINT_KIND_RULES = ("Test", "Benchmark", "Fuzz", "Example")
ENTRYPOINT_KINDS = ("benchmark", "example", "fuzz", "test")

NAVIGATION_NOTE = (
    "navigation facts only: exact-identity attachment of producer-recorded "
    "reference and callable identities; no coverage, adequacy, causality, "
    "behavior, quality, currentness or completeness claim")

JOIN_MODEL = (
    "exact 7-field identity join: a ZSB-J03 production_reference attaches to "
    "a ZSB-J01 callable neighborhood iff package_path, receiver, name, kind, "
    "declaration file, declaration line and declaration column all agree "
    "exactly between the J03 production_declaration and the ZSB-J01 canonical "
    "callable (whose spine key is itself rebuilt from the canonical record "
    "fields and compared before any join). Non-callable declaration kinds "
    "(not present in the rebuilt J01 kind universe) and callable-kind "
    "identities absent from the J01 universe stay unmatched with explicit "
    "reasons; a 4-field identity match with a disagreeing declaration "
    "position is a hard stop. Name-only, package-only, similarity and "
    "nearest-match joins are never performed")

DETERMINISM_NOTE = (
    "stable JSON: object keys sorted, lists keep the frozen ZSB-J03 "
    "neighborhood/reference order (re-proven sorted by their stable record "
    "keys), the unmatched list is sorted by side then reference-site then "
    "declaration identity, indent 2, trailing newline; no timestamps, host "
    "paths, environment data or runtime versions; two fresh isolated runs "
    "are byte-identical")

PKG_RE = re.compile(rb"(?m)^package[ \t]+([A-Za-z_][A-Za-z0-9_]*)")

# ---------------------------------------------------------------------------
# Fail-fast helper: every stop condition funnels through here. Outputs are
# written only at the very end, so a gate failure leaves no output bytes.
# ---------------------------------------------------------------------------


def fail(msg):
    print(f"zsb-k02: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def sha256_hex(data):
    return hashlib.sha256(data).hexdigest()


# ---------------------------------------------------------------------------
# Read-only git access against the frozen object store.
# ---------------------------------------------------------------------------


def git(repo, *args, check=True):
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True,
                       text=True)
    if check and p.returncode != 0:
        fail(f"git {' '.join(args)} failed: {p.stderr.strip()}")
    return p


def blob_at(repo, commit, path):
    p = subprocess.run(["git", "-C", repo, "show", f"{commit}:{path}"],
                       capture_output=True)
    if p.returncode != 0:
        fail(f"blob missing at {commit}: {path}")
    return p.stdout


def commit_exists(repo, commit):
    p = subprocess.run(["git", "-C", repo, "rev-parse", "--verify",
                        "--quiet", f"{commit}^{{commit}}"],
                       capture_output=True, text=True)
    return p.returncode == 0


# ---------------------------------------------------------------------------
# Input loading: pinned hash + parse-time duplicate-object-key detection.
# ---------------------------------------------------------------------------


def parse_no_dup_keys(raw, rel):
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
        fail(f"input {rel} does not parse as JSON: {e}")
    if dups:
        fail(f"duplicate object key(s) in {rel}: {sorted(set(dups))[:3]}")
    return doc


# ---------------------------------------------------------------------------
# Key rebuild helpers (every universe key is rebuilt from record fields).
# ---------------------------------------------------------------------------


def j01_key_from_canonical(c):
    """ZSB-J01 spine key, rebuilt from the canonical record fields."""
    p = c["position"]
    return "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"],
                                     c["name"], c["kind"], p["file"],
                                     p["line"], p["column"])


def j03_decl_key(pd):
    """The same 7-field identity, rebuilt from a J03 production_declaration."""
    return "%s|%s|%s|%s|%s:%d:%d" % (
        pd["package_path"], pd["receiver"], pd["name"], pd["kind"],
        pd["declaration_file"], pd["declaration_line"], pd["declaration_column"])


def decl_sort_key(pd):
    return (pd["package_path"], pd["receiver"], pd["name"], pd["kind"],
            pd["declaration_file"], pd["declaration_line"],
            pd["declaration_column"])


def ref_sort_key(r):
    ref = r["reference"]
    pd = r["production_declaration"]
    return (ref["file"], ref["line"], ref["column"]) + decl_sort_key(pd)


def enc_identity(side, nb):
    e = nb["entrypoint"] if side == "test" else nb["helper"]
    return (e["file"], e["name"], e["line"], e["column"])


def prefix_kind(name):
    for p in ENTRYPOINT_KIND_RULES:
        if name.startswith(p):
            return p.lower()
    return "helper"


# ---------------------------------------------------------------------------
# Main build.
# ---------------------------------------------------------------------------


def main():
    ap = argparse.ArgumentParser(description="ZSB-K02 deterministic join")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--pin", action="append", default=[],
                    help="path=sha256 pin override (gate-test harness only)")
    args = ap.parse_args()

    repo = args.repo
    mailbox = args.mailbox
    pins = {p: s for p, s, _t, _side in INPUT_PINS}
    for ov in args.pin:
        if "=" not in ov:
            fail(f"bad --pin (expected path=sha256): {ov}")
        p, s = ov.split("=", 1)
        if p not in pins:
            fail(f"--pin for unknown input path: {p}")
        pins[p] = s

    # --- provenance gate ---------------------------------------------------
    inside = git(repo, "rev-parse", "--is-inside-work-tree",
                 check=False).stdout.strip()
    if inside != "true":
        fail(f"{repo} is not a git work tree")
    for c, label in ((SOURCE_BASE, "source base"), (mailbox, "mailbox")):
        if not commit_exists(repo, c):
            fail(f"{label} commit {c} not found in {repo}")
    head_now = git(repo, "rev-parse", "HEAD").stdout.strip()
    if head_now == mailbox:
        for path, pin in pins.items():
            disk = os.path.join(repo, path)
            if not os.path.isfile(disk):
                fail(f"working tree at mailbox commit is missing input "
                     f"{path}")
            got = sha256_hex(open(disk, "rb").read())
            if got != pin:
                fail(f"working-tree input {path} hashes to {got}, "
                     f"pinned {pin}")

    inputs = {}
    for path, _pin, _tid, _side in INPUT_PINS:
        data = blob_at(repo, mailbox, path)
        got = sha256_hex(data)
        if got != pins[path]:
            fail(f"input hash mismatch for {path}: got {got}, "
                 f"pinned {pins[path]}")
        inputs[path] = parse_no_dup_keys(data, path)

    jt = inputs["zcode_docs/artifacts/ZSB-J03/"
               "test_reference_neighborhoods.json"]
    jh = inputs["zcode_docs/artifacts/ZSB-J03/"
                "helper_reference_neighborhoods.json"]
    j1 = inputs["zcode_docs/artifacts/ZSB-J01/"
                "callable_neighborhoods.json"]

    # --- base agreement (recomputed, never trusted from the Issue) ---------
    for art, name in ((jt, "J03 test"), (jh, "J03 helper"), (j1, "J01")):
        if art["meta"]["source_base_commit"] != SOURCE_BASE:
            fail(f"{name} meta source_base_commit drift")
    for art, name in ((jt, "J03 test"), (jh, "J03 helper")):
        if art["meta"]["module_path"] != MODULE_PATH:
            fail(f"{name} meta module_path drift")
        if art["meta"]["task_id"] != "ZSB-J03":
            fail(f"{name} meta task_id drift")
    if j1["meta"]["task_id"] != "ZSB-J01":
        fail("J01 meta task_id drift")
    go_mod = blob_at(repo, SOURCE_BASE, "go.mod").decode()
    gm = re.search(r"(?m)^module\s+(\S+)", go_mod)
    if not gm or gm.group(1) != MODULE_PATH:
        fail("go.mod module path mismatch at the frozen source base")

    # --- ZSB-J01 callable universe: independent key rebuild ----------------
    j1_records = j1["callable_neighborhoods"]
    j1_universe = {}
    for key, rec in j1_records.items():
        rebuilt = j01_key_from_canonical(rec["canonical"])
        if rebuilt != key:
            fail(f"ZSB-J01 canonical key rebuild mismatch at {key} "
                 f"(canonical fields rebuild to {rebuilt})")
        j1_universe[key] = rec
    if len(j1_universe) != len(j1_records):
        fail("ZSB-J01 universe duplicate-key accounting drift")
    j1_kinds = Counter(rec["canonical"]["kind"]
                       for rec in j1_universe.values())
    j1_by4 = {}
    for key, rec in j1_universe.items():
        c = rec["canonical"]
        k4 = (c["package_path"], c["receiver"], c["name"], c["kind"])
        if k4 in j1_by4:
            fail(f"ZSB-J01 universe duplicate 4-field identity {k4}")
        j1_by4[k4] = key
    if j1["counts"]["neighborhoods_keyed"] != len(j1_universe):
        fail("ZSB-J01 counts.neighborhoods_keyed drift")
    if dict(j1["counts"]["by_kind"]) != dict(j1_kinds):
        fail(f"ZSB-J01 counts.by_kind drift: meta "
             f"{j1['counts']['by_kind']} vs rebuilt {dict(j1_kinds)}")
    callable_kinds = set(j1_kinds)  # rebuilt from records: {func, method}

    # --- ZSB-J03 side files: independent identity/aggregate rebuild --------
    def rebuild_side(art, side):
        hoods = art["neighborhoods"]
        if art["neighborhood_count"] != len(hoods):
            fail(f"ZSB-J03 {side} neighborhood_count drift: meta "
                 f"{art['neighborhood_count']} vs actual {len(hoods)}")
        enc_ids = {}
        nb_keysets = set()
        refs_out = []          # (enclosure identity, reference record)
        site_ids = {}
        for nb in hoods:
            nb_keysets.add(tuple(sorted(nb.keys())))
            eid = enc_identity(side, nb)
            if eid in enc_ids:
                fail(f"duplicate ZSB-J03 {side} enclosure identity {eid}")
            enc_ids[eid] = True
            if nb["production_reference_count"] != \
                    len(nb["production_references"]):
                fail(f"ZSB-J03 {side} production_reference_count drift at "
                     f"{eid}: recorded "
                     f"{nb['production_reference_count']} vs actual "
                     f"{len(nb['production_references'])}")
            rl = nb["production_references"]
            rk = [ref_sort_key(r) for r in rl]
            if rk != sorted(rk):
                fail(f"ZSB-J03 {side} reference order drift at {eid}")
            for r in rl:
                ref = r["reference"]
                pd = r["production_declaration"]
                for fld in ("file", "line", "column", "role", "test_kind",
                            "test_package", "package_under_test",
                            "enclosing_function", "enclosing_function_kind"):
                    if fld not in ref:
                        fail(f"ZSB-J03 {side} reference missing field "
                             f"'{fld}' at {eid}")
                for fld in ("package_path", "receiver", "name", "kind",
                            "declaration_file", "declaration_line",
                            "declaration_column"):
                    if fld not in pd:
                        fail(f"ZSB-J03 {side} production_declaration missing "
                             f"field '{fld}' at {eid}")
                if r["source_position_check"]["referenced_identifier"] != \
                        pd["name"]:
                    fail(f"ZSB-J03 {side} referenced_identifier disagrees "
                         f"with the production declaration name at "
                         f"{ref['file']}:{ref['line']}:{ref['column']}")
                site = (ref["file"], ref["line"], ref["column"])
                if site in site_ids:
                    fail(f"duplicate ZSB-J03 {side} reference-site identity "
                         f"{site}")
                site_ids[site] = True
                if not ref["file"].endswith("_test.go"):
                    fail(f"ZSB-J03 {side} reference path outside the frozen "
                         f"*_test.go scope: {ref['file']}")
                refs_out.append((eid, r))
        if len(nb_keysets) != 1:
            fail(f"ZSB-J03 {side} neighborhood key sets are not uniform: "
                 f"{[k[:3] for k in nb_keysets]}")
        keys_sorted = sorted(enc_ids)
        if [enc_identity(side, nb) for nb in hoods] != keys_sorted:
            fail(f"ZSB-J03 {side} neighborhood order drift (expected the "
                 f"stable (file, name, line, column) record order)")
        return {"hoods": hoods, "enc_ids": enc_ids, "refs": refs_out,
                "site_ids": site_ids, "keyset": nb_keysets.pop()}

    side_test = rebuild_side(jt, "test")
    side_helper = rebuild_side(jh, "helper")

    # entrypoint/helper kind rule + enclosure disjointness, re-derived from
    # the records' own fields (the ZSB-J03 kind_rule)
    for nb in side_test["hoods"]:
        e = nb["entrypoint"]
        if e["kind"] != prefix_kind(e["name"]) or \
                e["kind"] not in ENTRYPOINT_KINDS:
            fail(f"ZSB-J03 test entrypoint kind rule disagreement at "
                 f"{(e['file'], e['name'], e['line'], e['column'])}")
        if e["entrypoint_id"] != f"{e['package_path']}.{e['name']}":
            fail(f"ZSB-J03 entrypoint_id drift at {e['name']}")
    for nb in side_helper["hoods"]:
        e = nb["helper"]
        if e["kind"] != "helper" or prefix_kind(e["name"]) != "helper":
            fail(f"ZSB-J03 helper kind rule disagreement at "
                 f"{(e['file'], e['name'], e['line'], e['column'])}")
    overlap = set(side_test["enc_ids"]) & set(side_helper["enc_ids"])
    if overlap:
        fail(f"ZSB-J03 test/helper enclosure identity overlap: "
             f"{sorted(overlap)[:3]}")

    # reference-site identities are unique across BOTH sides
    cross = set(side_test["site_ids"]) & set(side_helper["site_ids"])
    if cross:
        fail(f"ZSB-J03 reference-site identity appears on both sides: "
             f"{sorted(cross)[:3]}")

    # --- package identity re-derived from the frozen source blobs ----------
    pkg_cache = {}

    def file_pkg(path):
        if path not in pkg_cache:
            raw = blob_at(repo, SOURCE_BASE, path)
            m = PKG_RE.search(raw)
            if not m:
                fail(f"no package clause found in {path} at the frozen "
                     f"source base")
            clause = m.group(1).decode()
            d = path.rsplit("/", 1)[0] if "/" in path else ""
            base = MODULE_PATH + ("/" + d if d else "")
            external = clause.endswith("_test")
            pkg_cache[path] = {
                "package_clause": clause,
                "package_line": raw[:m.start()].count(b"\n") + 1,
                "test_package_path": base + "_test" if external else base,
                "test_package_kind": "external" if external else "internal",
            }
        return pkg_cache[path]

    for side_data, side in ((side_test, "test"), (side_helper, "helper")):
        for nb in side_data["hoods"]:
            pi = nb["package_identity"]
            head = nb["entrypoint"] if side == "test" else nb["helper"]
            src = file_pkg(head["file"])
            for fld in ("package_clause", "package_line",
                        "test_package_path", "test_package_kind"):
                if pi[fld] != src[fld]:
                    fail(f"ZSB-J03 {side} package_identity {fld} disagrees "
                         f"with the frozen source at {head['file']}: "
                         f"{pi[fld]!r} vs {src[fld]!r}")
            for r in nb["production_references"]:
                ref = r["reference"]
                if ref["file"] not in pkg_cache:
                    file_pkg(ref["file"])
                rp = pkg_cache[ref["file"]]
                if ref["test_package"] != rp["test_package_path"] or \
                        ref["test_kind"] != rp["test_package_kind"]:
                    fail(f"ZSB-J03 {side} reference package identity "
                         f"disagrees with the frozen source at "
                         f"{ref['file']}:{ref['line']}:{ref['column']}")
                if rp["test_package_kind"] == "external":
                    if ref["package_under_test"] + "_test" != \
                            ref["test_package"]:
                        fail(f"ZSB-J03 {side} package_under_test derivation "
                             f"conflict at "
                             f"{ref['file']}:{ref['line']}:{ref['column']}")
                elif ref["package_under_test"] != ref["test_package"]:
                    fail(f"ZSB-J03 {side} package_under_test derivation "
                         f"conflict at "
                         f"{ref['file']}:{ref['line']}:{ref['column']}")

    # --- the join (exact identity only) -------------------------------------
    REASON_NON_CALLABLE = "non_callable_declaration_kind"
    REASON_NO_EXACT = "no_callable_at_exact_identity"

    attachments = {}   # (side, site) -> attachment block
    unmatched = []     # (side, ref record, reason)
    attached_keys = set()
    attach_pairs = set()
    amb_conflicts = []

    for side, side_data in (("test", side_test), ("helper", side_helper)):
        for _eid, r in side_data["refs"]:
            ref = r["reference"]
            pd = r["production_declaration"]
            key = j03_decl_key(pd)
            site = (ref["file"], ref["line"], ref["column"])
            if pd["kind"] not in callable_kinds:
                unmatched.append((side, r, REASON_NON_CALLABLE))
                continue
            k4 = (pd["package_path"], pd["receiver"], pd["name"], pd["kind"])
            if key in j1_universe:
                c = j1_universe[key]["canonical"]
                p = c["position"]
                agree = (
                    c["package_path"] == pd["package_path"] and
                    c["receiver"] == pd["receiver"] and
                    c["name"] == pd["name"] and
                    c["kind"] == pd["kind"] and
                    p["file"] == pd["declaration_file"] and
                    p["line"] == pd["declaration_line"] and
                    p["column"] == pd["declaration_column"])
                if not agree:
                    fail(f"joined identity field disagreement at "
                         f"{site} for key {key} (never silently re-joined)")
                attachments[(side, site)] = {
                    "status": "attached",
                    "callable_neighborhood_key": key,
                    "join_basis": (
                        "exact 7-field identity agreement (package_path, "
                        "receiver, name, kind, declaration file, declaration "
                        "line, declaration column) between the ZSB-J03 "
                        "production_declaration and the ZSB-J01 canonical "
                        "callable; the J01 spine key is rebuilt from the "
                        "canonical record fields before the join"),
                    "identity_agreement": {
                        "package_path": True,
                        "receiver": True,
                        "name": True,
                        "kind": True,
                        "declaration_file": True,
                        "declaration_line": True,
                        "declaration_column": True,
                        "j01_key_rebuilt_from_canonical_fields": True,
                    },
                    "zsb_j01_canonical": {
                        "kind": c["kind"],
                        "name": c["name"],
                        "package_path": c["package_path"],
                        "position": {
                            "column": p["column"],
                            "file": p["file"],
                            "line": p["line"],
                        },
                        "receiver": c["receiver"],
                    },
                }
                attached_keys.add(key)
                pair = (side, site, key)
                if pair in attach_pairs:
                    fail(f"duplicate attach of {key} at {side} {site}")
                attach_pairs.add(pair)
            elif k4 in j1_by4:
                amb_conflicts.append((side, site, key, j1_by4[k4]))
            else:
                unmatched.append((side, r, REASON_NO_EXACT))

    if amb_conflicts:
        side, site, key, other = amb_conflicts[0]
        fail(f"canonical-position conflict: ZSB-J03 production_declaration "
             f"at {side} reference {site} shares the 4-field identity "
             f"(package, receiver, name, kind) with ZSB-J01 callable "
             f"{other} but disagrees on the declaration position "
             f"({len(amb_conflicts)} conflict(s)); never a silent non-join")

    # --- accounting ---------------------------------------------------------
    totals = {"test": len(side_test["refs"]), "helper": len(side_helper["refs"])}
    att = {"test": 0, "helper": 0}
    unm = {"test": 0, "helper": 0}
    for (side, _site) in attachments:
        att[side] += 1
    for side, _r, _reason in unmatched:
        unm[side] += 1
    for side in ("test", "helper"):
        if att[side] + unm[side] != totals[side]:
            fail(f"join accounting drift on the {side} side: "
                 f"{att[side]} attached + {unm[side]} unmatched != "
                 f"{totals[side]} references (silent drop forbidden)")
    if len(attachments) + len(unmatched) != totals["test"] + totals["helper"]:
        fail("join accounting drift: partition does not cover the reference "
             "set exactly")
    unmatched_reasons = {
        REASON_NON_CALLABLE: sum(1 for _, _, x in unmatched
                                 if x == REASON_NON_CALLABLE),
        REASON_NO_EXACT: sum(1 for _, _, x in unmatched
                             if x == REASON_NO_EXACT),
    }
    if sum(unmatched_reasons.values()) != len(unmatched):
        fail("unmatched reason accounting drift")

    # --- emit ----------------------------------------------------------------
    j03_meta = jt["meta"]
    inputs_meta = []
    for path, _s, tid, side in INPUT_PINS:
        if tid == "ZSB-J03":
            src = j03_meta
        else:
            src = j1["meta"]
        entry = {
            "artifact_path": path,
            "artifact_sha256": pins[path],
            "producer_task_id": tid,
            "producer_generator": src["generator"],
            "producer_source_base_commit": src["source_base_commit"],
        }
        if side:
            entry["producer_side"] = f"{side}_reference_neighborhoods"
        inputs_meta.append(entry)

    meta = {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "mailbox_base_commit": mailbox,
        "source_base_commit": SOURCE_BASE,
        "module_path": MODULE_PATH,
        "inputs": inputs_meta,
        "join_model": JOIN_MODEL,
        "navigation_only": NAVIGATION_NOTE,
        "determinism": DETERMINISM_NOTE,
    }

    def attach_view(side, r):
        ref = r["reference"]
        site = (ref["file"], ref["line"], ref["column"])
        att_block = attachments.get((side, site))
        if att_block is not None:
            return att_block
        reason = next(x for s, rr, x in unmatched
                      if s == side and rr is r)
        if reason == REASON_NON_CALLABLE:
            evidence = (
                "the ZSB-J01 callable universe (%d records, kinds %s, every "
                "key rebuilt from its canonical fields) holds no callable "
                "of declaration kind %r: ZSB-J01 neighborhoods exist exactly "
                "for the ZSB-I01 accepted production callables and a "
                "non-callable declaration kind is never joined by name, "
                "package, similarity or proximity; the reference and its "
                "producer-recorded declaration are preserved verbatim"
                % (len(j1_universe), "/".join(sorted(callable_kinds)),
                   r["production_declaration"]["kind"]))
        else:
            k4 = (r["production_declaration"]["package_path"],
                  r["production_declaration"]["receiver"],
                  r["production_declaration"]["name"],
                  r["production_declaration"]["kind"])
            evidence = (
                "the ZSB-J01 callable universe holds no record at the exact "
                "7-field identity %s and no J01 record shares its 4-field "
                "identity %s (a 4-field match with a disagreeing position "
                "would have stopped the build); no name-only, nearest-match "
                "or similarity join is performed; the reference is preserved "
                "verbatim" % (j03_decl_key(r["production_declaration"]),
                              "|".join(k4)))
        return {"status": "unmatched", "reason": reason, "evidence": evidence}

    def side_artifact(side_data, side):
        hoods = []
        nbs_with = 0
        for nb in side_data["hoods"]:
            out_nb = dict(nb)  # J03 topology kept verbatim (same keys)
            refs = []
            has_att = False
            for r in nb["production_references"]:
                nr = dict(r)  # the three J03 reference blocks stay verbatim
                nr["callable_attachment"] = attach_view(side, r)
                if nr["callable_attachment"]["status"] == "attached":
                    has_att = True
                refs.append(nr)
            out_nb["production_references"] = refs
            if has_att:
                nbs_with += 1
            hoods.append(out_nb)
        return hoods, nbs_with

    test_hoods, test_nbs_with = side_artifact(side_test, "test")
    helper_hoods, helper_nbs_with = side_artifact(side_helper, "helper")

    test_artifact = {
        "meta": meta,
        "neighborhood_model": (
            "one neighborhood per frozen ZSB-J03 test entrypoint: the J03 "
            "topology (entrypoint, package identity, enclosure identity "
            "proof, run/fuzz children, H06 lifecycle facts) and every "
            "production reference site are preserved verbatim; each "
            "reference additionally carries its ZSB-J01 callable evidence "
            "neighborhood attachment when the exact 7-field identity agrees, "
            "else an explicit unmatched block"),
        "neighborhood_count": len(test_hoods),
        "neighborhoods": test_hoods,
    }
    helper_artifact = {
        "meta": meta,
        "neighborhood_model": (
            "one neighborhood per frozen ZSB-J03 helper record: the J03 "
            "topology (helper, package identity, enclosure identity proof, "
            "H06 helper facts) and every production reference site are "
            "preserved verbatim; each reference additionally carries its "
            "ZSB-J01 callable evidence neighborhood attachment when the "
            "exact 7-field identity agrees, else an explicit unmatched "
            "block"),
        "neighborhood_count": len(helper_hoods),
        "neighborhoods": helper_hoods,
    }

    unmatched_records = []
    for side, r, reason in sorted(
            unmatched,
            key=lambda x: (x[0], x[1]["reference"]["file"],
                           x[1]["reference"]["line"],
                           x[1]["reference"]["column"]) +
            decl_sort_key(x[1]["production_declaration"])):
        blk = attach_view(side, r)
        unmatched_records.append({
            "side": f"{side}_reference_neighborhoods",
            "production_declaration": r["production_declaration"],
            "reference": r["reference"],
            "source_position_check": r["source_position_check"],
            "reason": reason,
            "evidence": blk["evidence"],
        })
    unmatched_artifact = {
        "meta": meta,
        "unmatched_model": (
            "every ZSB-J03 production reference that resolves to no exactly-"
            "one ZSB-J01 callable, each with an explicit reason and "
            "evidence; nothing dropped, nothing guessed, no name-only or "
            "nearest-match join; the reference stays verbatim inside its "
            "side artifact with callable_attachment.status=unmatched"),
        "unmatched_count": len(unmatched_records),
        "unmatched_reasons": dict(sorted(unmatched_reasons.items())),
        "unmatched": unmatched_records,
    }

    att_kind = {"test": Counter(), "helper": Counter()}
    unm_kind = {"test": Counter(), "helper": Counter()}
    for (side, _site), blk in attachments.items():
        att_kind[side][blk["callable_neighborhood_key"].split("|")[3]] += 1
    for side, r, _reason in unmatched:
        unm_kind[side][r["production_declaration"]["kind"]] += 1

    summary = {
        "meta": meta,
        "input_rebuild": {
            "zsb_j03_test": {
                "neighborhoods": len(side_test["hoods"]),
                "neighborhood_count_agrees": True,
                "enclosure_identities_unique": len(side_test["enc_ids"]),
                "production_references": totals["test"],
                "reference_site_identities_unique": len(side_test["site_ids"]),
                "neighborhood_key_sets_uniform": True,
            },
            "zsb_j03_helper": {
                "neighborhoods": len(side_helper["hoods"]),
                "neighborhood_count_agrees": True,
                "enclosure_identities_unique": len(side_helper["enc_ids"]),
                "production_references": totals["helper"],
                "reference_site_identities_unique":
                    len(side_helper["site_ids"]),
                "neighborhood_key_sets_uniform": True,
            },
            "zsb_j01": {
                "callable_neighborhoods": len(j1_universe),
                "keys_rebuilt_from_canonical_fields": len(j1_universe),
                "counts_neighborhoods_keyed_agrees": True,
                "by_kind": dict(sorted(j1_kinds.items())),
                "counts_by_kind_agrees": True,
                "callable_kind_universe": sorted(callable_kinds),
            },
        },
        "join_accounting": {
            "reference_totals": {"test": totals["test"],
                                 "helper": totals["helper"],
                                 "total": totals["test"] + totals["helper"]},
            "attached": {"test": att["test"], "helper": att["helper"],
                         "total": att["test"] + att["helper"]},
            "unmatched": {"test": unm["test"], "helper": unm["helper"],
                          "total": unm["test"] + unm["helper"]},
            "attached_plus_unmatched_equals_totals": True,
            "unmatched_reasons": dict(sorted(unmatched_reasons.items())),
            "distinct_callables_attached": len(attached_keys),
            "attachment_pairs_unique": len(attach_pairs) ==
                att["test"] + att["helper"],
            "reference_site_identities_unique_across_sides": True,
            "j03_topology_preserved_verbatim": True,
        },
        "neighborhood_accounting": {
            "test_neighborhoods": len(test_hoods),
            "test_neighborhoods_with_callable_attachments": test_nbs_with,
            "test_neighborhoods_without_callable_attachments":
                len(test_hoods) - test_nbs_with,
            "helper_neighborhoods": len(helper_hoods),
            "helper_neighborhoods_with_callable_attachments":
                helper_nbs_with,
            "helper_neighborhoods_without_callable_attachments":
                len(helper_hoods) - helper_nbs_with,
        },
        "distributions": {
            "attached_by_side_and_kind": {
                "test": dict(sorted(att_kind["test"].items())),
                "helper": dict(sorted(att_kind["helper"].items())),
            },
            "unmatched_by_side_and_kind": {
                "test": dict(sorted(unm_kind["test"].items())),
                "helper": dict(sorted(unm_kind["helper"].items())),
            },
            "unmatched_by_side_and_reason": {
                "test": {
                    REASON_NON_CALLABLE: sum(
                        1 for s, _r, x in unmatched
                        if s == "test" and x == REASON_NON_CALLABLE),
                    REASON_NO_EXACT: sum(
                        1 for s, _r, x in unmatched
                        if s == "test" and x == REASON_NO_EXACT),
                },
                "helper": {
                    REASON_NON_CALLABLE: sum(
                        1 for s, _r, x in unmatched
                        if s == "helper" and x == REASON_NON_CALLABLE),
                    REASON_NO_EXACT: sum(
                        1 for s, _r, x in unmatched
                        if s == "helper" and x == REASON_NO_EXACT),
                },
            },
            "zsb_j01_callables_never_referenced":
                len(j1_universe) - len(attached_keys),
        },
    }

    outs = {
        "test_callable_neighborhoods.json": test_artifact,
        "helper_callable_neighborhoods.json": helper_artifact,
        "unmatched.json": unmatched_artifact,
        "summary.json": summary,
    }
    os.makedirs(args.out_dir, exist_ok=True)
    for name, obj in outs.items():
        data = json.dumps(obj, indent=2, sort_keys=True,
                          ensure_ascii=True) + "\n"
        with open(os.path.join(args.out_dir, name), "w",
                  encoding="utf-8", newline="\n") as fh:
            fh.write(data)
    print(f"zsb-k02: wrote {len(outs)} artifacts to {args.out_dir}: "
          f"{totals['test'] + totals['helper']} references = "
          f"{att['test'] + att['helper']} attached to "
          f"{len(attached_keys)} distinct ZSB-J01 callables + "
          f"{len(unmatched_records)} unmatched "
          f"({unmatched_reasons[REASON_NON_CALLABLE]} "
          f"{REASON_NON_CALLABLE}, "
          f"{unmatched_reasons[REASON_NO_EXACT]} {REASON_NO_EXACT}); "
          f"{len(test_hoods)} test + {len(helper_hoods)} helper "
          f"neighborhoods kept verbatim")


if __name__ == "__main__":
    main()
