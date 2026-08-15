#!/usr/bin/env python3
"""ZSB-H03 — Go error-observation callable navigation (exact-identity join).

Joins the two accepted navigation bundles

  * ZSB-F08  zcode_docs/artifacts/ZSB-F08/error_observations.json
             (338 mechanical error observations: errors.Is / errors.As /
             errors.Join / errors.Unwrap / fmt.Errorf sites)
  * ZSB-G01  zcode_docs/artifacts/ZSB-G01/declarations.json
             (836 declarations keyed by canonical
             package_path|receiver|name|kind|file:line:column; 422 of them
             callable func/method declarations)

into ONE error-site lookup that attaches every error observation to its exact
enclosing callable declaration.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. If the checkout sits exactly at the mailbox commit, every frozen input
     path in the working tree must hash to its pin (refuses uncommitted
     tampering of a plain checkout).
  3. Both frozen inputs are extracted from the pinned mailbox commit's blobs
     (never from a mutable working tree) into a task-private mktemp scratch
     dir (removed on exit) and their SHA-256 must equal the frozen pins;
     both must parse as JSON.
  4. Cross-base verification (issue #527 frozen fact): the ZSB-F08 producer
     source base 147231777d3e84e2519df8f27f4166bd506cc8be must be an ancestor
     of the ZSB-H03 read-only source base 64499dfa7abd49c73d9ecd6303c161071d4614cb
     and their diff must touch no .go file and no frozen web/ input, so every
     recorded position resolves identically at 64499df.
  5. Structural integrity of both inputs (from the frozen bytes only):
     declared-count reconciliation, site-key rebuild and uniqueness, and
     ZSB-G01 canonical-key rebuild / by-kind reconciliation.

Join rules (mechanical; no name-only joins, no fallbacks):

  * Join target universe: ZSB-G01 callable declarations only (kind func or
    method). Non-callable declarations and the synthetic <package-init>
    pseudo-records are never join targets by construction.
  * An observation is attached ONLY when the position span permits an exact
    identity agreement between the two independent producers: the enclosing
    declaration is the innermost (greatest start position) ZSB-G01 callable
    in the SAME file whose start position <= the observation position, AND
    ZSB-F08's producer-recorded enclosing_declaration label equals that
    declaration's canonical receiver.name exactly, AND the kind agrees
    (ZSB-F08 func/method -> ZSB-G01 func/method), AND the compiled package
    equals the canonical package_path.
  * ZSB-G01 keys production-scope callables only (its producer ZSB-F13
    carries no *_test.go callable), so every *_test.go observation is
    preserved verbatim under unmatched (test-scope) together with the
    ZSB-F08-recorded enclosing identity -- never guessed, never dropped.
  * A production observation that fails any exact-identity check is listed
    verbatim under unmatched (production) with evidence.
  * ZSB-G01 synthetic <package-init> pseudo-records are NOT declarations and
    cannot enclose a call site; they are preserved verbatim under
    classifications so no input record is silently dropped.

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
import shutil
import subprocess
import sys
import tempfile

TASK_ID = "ZSB-H03"
GENERATOR = "zcode_docs/tools/ZSB-H03"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H03 source-checks (issue #527 frozen contract); "
    "all production and test .go files at this commit are byte-identical to the "
    "ZSB-F08 producer source base 147231777d3e84e2519df8f27f4166bd506cc8be "
    "(ancestor relationship and zero .go / web/ diff verified by this gate)"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

EARLIER_SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"

INPUT_OBSERVATIONS = "zcode_docs/artifacts/ZSB-F08/error_observations.json"
INPUT_DECLARATIONS = "zcode_docs/artifacts/ZSB-G01/declarations.json"
INPUT_PINS = [
    (
        INPUT_OBSERVATIONS,
        "4e65f779bdf6efe3f99755187fc016ef6443c6b99a1457a9491badedffc0952a",
        "ZSB-F08",
    ),
    (
        INPUT_DECLARATIONS,
        "68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2",
        "ZSB-G01",
    ),
]

OPERATIONS = (
    "errors.As",
    "errors.Is",
    "errors.Join",
    "errors.Unwrap",
    "fmt.Errorf",
)
FILE_CLASSES = ("external_test", "internal_test", "production")
OBS_KINDS = ("example", "func", "helper", "method", "test")
CALLABLE_KINDS = ("func", "method")
# ZSB-F08 records Go's mechanical test classification by name prefix in the
# enclosing_declaration_kind of *_test.go files; those are Go `func`
# declarations as far as a canonical declaration identity is concerned.
OBS_KIND_TO_DECL_KIND = {
    "func": "func",
    "method": "method",
    "test": "func",
    "helper": "func",
    "example": "func",
}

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
# Gate steps 1-4: repo / mailbox commit / frozen input bytes / cross-base
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h03-inputs-")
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
            fail(
                "hash mismatch for %s: got %s, pinned %s" % (path, got, pin)
            )
        extracted[path] = target
    return extracted


def verify_cross_base(repo):
    """Issue #527 frozen fact, re-verified before any cross-base join."""
    proc = git(repo, "merge-base", "--is-ancestor", EARLIER_SOURCE_BASE,
               SOURCE_BASE_COMMIT, ok_fail=True)
    if proc.returncode != 0:
        fail(
            "cross-base fact violated: %s is not an ancestor of %s"
            % (EARLIER_SOURCE_BASE, SOURCE_BASE_COMMIT)
        )
    proc = git(
        repo, "diff", "--name-only", EARLIER_SOURCE_BASE, SOURCE_BASE_COMMIT
    )
    names = [n for n in proc.stdout.split("\n") if n]
    offenders = sorted(
        n for n in names if n.endswith(".go") or n == "web" or n.startswith("web/")
    )
    if offenders:
        fail(
            "cross-base fact violated: %s..%s touches production Go / frozen "
            "web inputs: %r" % (EARLIER_SOURCE_BASE, SOURCE_BASE_COMMIT,
                                offenders[:5])
        )
    return names


# ---------------------------------------------------------------------------
# Gate step 5: structural integrity of both inputs (frozen bytes only)
# ---------------------------------------------------------------------------

def site_key(obs):
    return "%s|%d|%d|%s" % (
        obs["file"], obs["line"], obs["column"], obs["operation"],
    )


def check_f08(doc):
    for section in ("files", "meta", "observations"):
        if not isinstance(doc.get(section), (list, dict)):
            fail("ZSB-F08 malformed: missing/invalid section %r" % section)
    if not isinstance(doc.get("observations"), list):
        fail("ZSB-F08 malformed: observations is not a list")
    if not isinstance(doc.get("files"), list):
        fail("ZSB-F08 malformed: files is not a list")
    if doc["meta"].get("task_id") != "ZSB-F08":
        fail("ZSB-F08 malformed: meta.task_id != ZSB-F08")

    meta = doc["meta"]
    declared = meta.get("observation_count")
    if not is_int(declared) or declared != len(doc["observations"]):
        fail("ZSB-F08 meta.observation_count does not reconcile")
    if meta.get("file_count") != len(doc["files"]):
        fail("ZSB-F08 meta.file_count does not reconcile")

    seen_keys = {}
    op_counts = {}
    class_counts = {}
    per_file = {}
    for obs in doc["observations"]:
        if not isinstance(obs, dict):
            fail("ZSB-F08 observation is not an object")
        if not isinstance(obs.get("file"), str) or not obs["file"]:
            fail("ZSB-F08 observation: bad file")
        for f in ("line", "column"):
            if not is_int(obs.get(f)) or obs[f] < 1:
                fail("ZSB-F08 observation: bad %s" % f)
        if obs.get("operation") not in OPERATIONS:
            fail("ZSB-F08 observation: bad operation %r" % obs.get("operation"))
        if obs.get("file_class") not in FILE_CLASSES:
            fail("ZSB-F08 observation: bad file_class %r" % obs.get("file_class"))
        if not isinstance(obs.get("compiled_package"), str) or not obs["compiled_package"]:
            fail("ZSB-F08 observation: bad compiled_package")
        if not isinstance(obs.get("enclosing_declaration"), str) or not obs["enclosing_declaration"]:
            fail("ZSB-F08 observation: bad enclosing_declaration")
        if obs.get("enclosing_declaration_kind") not in OBS_KINDS:
            fail(
                "ZSB-F08 observation: bad enclosing_declaration_kind %r"
                % obs.get("enclosing_declaration_kind")
            )
        wrap = obs.get("wrap")
        if obs["operation"] == "fmt.Errorf":
            if wrap not in ("w", "non_w"):
                fail("ZSB-F08 fmt.Errorf observation: bad wrap %r" % wrap)
            if not isinstance(obs.get("format"), str):
                fail("ZSB-F08 fmt.Errorf observation: bad format")
        elif wrap is not None:
            fail("ZSB-F08 %s observation: wrap must be null" % obs["operation"])

        key = site_key(obs)
        if key in seen_keys:
            fail("ZSB-F08 duplicate site key: %r vs %r" % (key, seen_keys[key]))
        seen_keys[key] = True

        # ZSB-F08 buckets fmt.Errorf by wrap inside operation_counts.
        op_bucket = (
            "fmt.Errorf(%s)" % obs["wrap"]
            if obs["operation"] == "fmt.Errorf" else obs["operation"]
        )
        op_counts[op_bucket] = op_counts.get(op_bucket, 0) + 1
        fc = obs["file_class"]
        class_counts[fc] = class_counts.get(fc, 0) + 1
        slot = per_file.setdefault(obs["file"], {})
        slot["observation_count"] = slot.get("observation_count", 0) + 1
        bucket = "fmt_errorf_%s_count" % obs["wrap"] if obs["operation"] == "fmt.Errorf" \
            else "%s_count" % obs["operation"].replace(".", "_").lower()
        slot[bucket] = slot.get(bucket, 0) + 1

    declared_ops = dict(meta.get("operation_counts") or {})
    if declared_ops != op_counts:
        fail("ZSB-F08 meta.operation_counts does not reconcile")
    declared_cls = dict(meta.get("file_class_counts") or {})
    if declared_cls != class_counts:
        fail("ZSB-F08 meta.file_class_counts does not reconcile")

    for rec in doc["files"]:
        if not isinstance(rec, dict) or not isinstance(rec.get("file"), str):
            fail("ZSB-F08 files: bad record")
        expect = per_file.get(rec["file"], {})
        # Every count field the producer declares must reconcile exactly,
        # including files the walk visited without any observation.
        for field in (
            "observation_count",
            "errors_is_count",
            "errors_as_count",
            "errors_join_count",
            "errors_unwrap_count",
            "fmt_errorf_w_count",
            "fmt_errorf_non_w_count",
            "fmt_errorf_dynamic_format_count",
        ):
            if rec.get(field) != expect.get(field, 0):
                fail(
                    "ZSB-F08 files: %s.%s is %r, observations say %r"
                    % (rec["file"], field, rec.get(field), expect.get(field, 0))
                )
        if rec.get("file_class") not in FILE_CLASSES:
            fail("ZSB-F08 files: %s bad file_class" % rec["file"])

    if sum(1 for rec in doc["files"] if rec.get("observation_count")) != len(
        per_file
    ):
        fail("ZSB-F08 files: observations reference unlisted files")


def canonical_key(can, pos):
    return "%s|%s|%s|%s|%s:%d:%d" % (
        can["package_path"], can["receiver"], can["name"], can["kind"],
        pos["file"], pos["line"], pos["column"],
    )


def check_g01(doc):
    for section in ("classifications", "counts", "declarations", "meta", "unmatched"):
        if not isinstance(doc.get(section), dict):
            fail("ZSB-G01 malformed: missing/invalid section %r" % section)
    if doc["meta"].get("task_id") != "ZSB-G01":
        fail("ZSB-G01 malformed: meta.task_id != ZSB-G01")

    by_kind = {}
    seen = {}
    for key, entry in doc["declarations"].items():
        can = entry.get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-G01 declaration %r: missing canonical" % key)
        if not isinstance(can.get("position"), dict):
            fail("ZSB-G01 declaration %r: missing canonical.position" % key)
        pos = can["position"]
        for f in ("package_path", "receiver", "name", "kind"):
            if not isinstance(can.get(f), str):
                fail("ZSB-G01 declaration %r: bad canonical.%s" % (key, f))
        for f in ("package_path", "name", "kind"):
            if not can[f]:
                fail("ZSB-G01 declaration %r: empty canonical.%s" % (key, f))
        if not isinstance(pos.get("file"), str) or not pos["file"]:
            fail("ZSB-G01 declaration %r: bad position.file" % key)
        for f in ("line", "column"):
            if not is_int(pos.get(f)) or pos[f] < 1:
                fail("ZSB-G01 declaration %r: bad position.%s" % (key, f))
        if key != canonical_key(can, pos):
            fail("ZSB-G01 key %r does not rebuild from canonical identity" % key)
        ident = (
            can["package_path"], can["receiver"], can["name"], can["kind"],
            pos["file"], pos["line"], pos["column"],
        )
        if ident in seen:
            fail("ZSB-G01 duplicate full identity: %r vs %r" % (key, seen[ident]))
        seen[ident] = key
        by_kind[can["kind"]] = by_kind.get(can["kind"], 0) + 1

    counts = doc["counts"]
    if counts.get("declarations_keyed") != len(doc["declarations"]):
        fail("ZSB-G01 counts.declarations_keyed does not reconcile")
    if dict(counts.get("by_kind") or {}) != by_kind:
        fail("ZSB-G01 counts.by_kind does not reconcile with declarations")

    init = doc["classifications"].get("zsb_f13_init_callers")
    if not isinstance(init, dict) or not isinstance(init.get("items"), list):
        fail("ZSB-G01 malformed: missing zsb_f13_init_callers classification")
    if init.get("count") != len(init["items"]):
        fail("ZSB-G01 zsb_f13_init_callers count does not reconcile")


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def enclosing_label(can):
    if can["kind"] == "method":
        return "%s.%s" % (can["receiver"], can["name"])
    return can["name"]


def index_callables(declarations):
    """ZSB-G01 callable declarations indexed by file, sorted by position."""
    by_file = {}
    for key, entry in sorted(declarations.items()):
        can = entry["canonical"]
        if can["kind"] not in CALLABLE_KINDS:
            continue
        pos = can["position"]
        by_file.setdefault(pos["file"], []).append(
            (pos["line"], pos["column"], key, can)
        )
    for file in by_file:
        by_file[file].sort(key=lambda t: (t[0], t[1], t[2]))
    return by_file


def innermost_preceding(by_file, file, line, column):
    """Innermost callable whose start position precedes the observation."""
    best = None
    for cand in by_file.get(file, ()):
        if (cand[0], cand[1]) <= (line, column):
            if best is None or (cand[0], cand[1]) > (best[0], best[1]):
                best = cand
        else:
            break
    return best


def attach(obs, by_file):
    """Return (declaration_key, canonical) on an exact-identity match, else None."""
    cand = innermost_preceding(by_file, obs["file"], obs["line"], obs["column"])
    if cand is None:
        return None
    _line, _column, key, can = cand
    if enclosing_label(can) != obs["enclosing_declaration"]:
        return None
    if OBS_KIND_TO_DECL_KIND[obs["enclosing_declaration_kind"]] != can["kind"]:
        return None
    if obs["compiled_package"] != can["package_path"]:
        return None
    return key, can


def f08_enclosing_identity(obs):
    """The ZSB-F08-recorded enclosing identity, preserved verbatim."""
    ident = {
        "enclosing_declaration": obs["enclosing_declaration"],
        "enclosing_declaration_kind": obs["enclosing_declaration_kind"],
    }
    for field in ("enclosing_test_function", "package_under_test", "test_kind"):
        if field in obs:
            ident[field] = obs[field]
    return ident


def build(f08, g01, cross_base_files):
    observations = f08["observations"]
    by_file = index_callables(g01["declarations"])

    sites = {}
    unmatched_test = []
    unmatched_production = []
    used_declarations = {}

    for obs in observations:
        key = site_key(obs)
        hit = attach(obs, by_file)
        if hit is not None:
            dkey, can = hit
            pos = dict(can["position"])
            sites[key] = {
                "site": {
                    "file": obs["file"],
                    "line": obs["line"],
                    "column": obs["column"],
                    "operation": obs["operation"],
                    "wrap": obs.get("wrap"),
                },
                "file_class": obs["file_class"],
                "compiled_package": obs["compiled_package"],
                "observation": obs,
                "enclosing_callable": {
                    "canonical_key": dkey,
                    "package_path": can["package_path"],
                    "receiver": can["receiver"],
                    "name": can["name"],
                    "kind": can["kind"],
                    "position": pos,
                },
                "sources": ["ZSB-F08", "ZSB-G01"],
            }
            used_declarations[dkey] = used_declarations.get(dkey, 0) + 1
            continue

        record = {
            "site": {
                "file": obs["file"],
                "line": obs["line"],
                "column": obs["column"],
                "operation": obs["operation"],
                "wrap": obs.get("wrap"),
            },
            "file_class": obs["file_class"],
            "compiled_package": obs["compiled_package"],
            "observation": obs,
            "zsb_f08_enclosing_identity": f08_enclosing_identity(obs),
        }
        if obs["file_class"] == "production":
            record["evidence"] = (
                "no ZSB-G01 callable in %s satisfies the exact identity "
                "agreement (innermost preceding func/method start position + "
                "ZSB-F08 enclosing_declaration label + kind + compiled "
                "package); never joined by name fallback"
                % obs["file"]
            )
            unmatched_production.append(record)
        else:
            record["evidence"] = (
                "ZSB-G01 keys production-scope callables only (its producer "
                "ZSB-F13 emits no *_test.go callable), so no canonical "
                "declaration exists to join in a test file; the ZSB-F08 "
                "mechanical enclosing identity is preserved verbatim and "
                "nothing is guessed or dropped"
            )
            unmatched_test.append(record)

    order = lambda r: (
        r["site"]["file"], r["site"]["line"], r["site"]["column"],
        r["site"]["operation"],
    )
    unmatched_test.sort(key=order)
    unmatched_production.sort(key=order)

    if len(sites) + len(unmatched_test) + len(unmatched_production) != len(
        observations
    ):
        fail("internal reconciliation failure: observation records lost")

    return sites, unmatched_test, unmatched_production, used_declarations


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(f08, g01):
    f08m = f08["meta"]
    g01m = g01["meta"]
    return [
        {
            "task_id": "ZSB-F08",
            "artifact_path": INPUT_OBSERVATIONS,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": f08m["generator"],
            "producer_declared_source_base": f08m["source_base_commit"],
            "producer_mailbox_base": f08m["mailbox_base_commit"],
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


def core_meta(f08, g01, cross_base_files):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "runtime": "python3 stdlib only (pure join; no Go compilation)",
        "determinism": (
            "output depends only on the frozen input bytes: JSON with all "
            "object keys sorted, arrays sorted by site position, indent 2, "
            "trailing newline; no timestamps, host paths, environment data "
            "or runtime versions; two fresh runs are byte-identical"
        ),
        "inputs": input_meta(f08, g01),
        "cross_base_verification": {
            "earlier_source_base": EARLIER_SOURCE_BASE,
            "relationship": (
                "ancestor of the ZSB-H03 read-only source base %s "
                "(git merge-base --is-ancestor, verified by this gate "
                "before any join)" % SOURCE_BASE_COMMIT
            ),
            "diff_files_between_bases": sorted(cross_base_files),
            "diff_touches_go_or_web_inputs": False,
            "consequence": (
                "every ZSB-F08-recorded position resolves identically at "
                "%s, so the cross-base join uses stable identities only"
                % SOURCE_BASE_COMMIT
            ),
        },
    }


def scope_note():
    return (
        "navigation lookup only; this bundle adds no error-contract, "
        "correctness, handling-quality, coverage, ownership or architecture "
        "conclusion"
    )


def join_model():
    return {
        "join_rule": (
            "exact identity agreement between two independent producers: "
            "the innermost ZSB-G01 callable (kind func/method) in the SAME "
            "file whose start position <= the observation position, AND "
            "ZSB-F08's enclosing_declaration label equals that canonical "
            "receiver.name, AND the kind agrees, AND the compiled package "
            "equals the canonical package_path; name-only matching is never "
            "performed"
        ),
        "position_span_rule": (
            "a site is attached only when the position span permits it: the "
            "declaration start (Go token position of the declared name) "
            "precedes the observation position in the same file, and the "
            "innermost such callable is selected deterministically"
        ),
        "identity_disagreement": (
            "a production observation failing any identity check is listed "
            "verbatim under unmatched with evidence; never a name fallback"
        ),
        "test_scope_rule": (
            "ZSB-G01 keys production-scope callables only, so *_test.go "
            "observations are preserved verbatim under unmatched with the "
            "ZSB-F08 mechanical enclosing identity; nothing is guessed or "
            "dropped"
        ),
        "synthetic_init_callers": (
            "ZSB-G01 <package-init> pseudo-records are not declarations and "
            "cannot enclose a call site; never join targets and accounted "
            "verbatim under classifications"
        ),
        "guessed_joins": "none",
    }


def emit(out_dir, sites, unmatched_test, unmatched_production, used_declarations,
         f08, g01, cross_base_files):
    os.makedirs(out_dir, exist_ok=True)

    callables_total = sum(
        1 for e in g01["declarations"].values()
        if e["canonical"]["kind"] in CALLABLE_KINDS
    )
    init_items = g01["classifications"]["zsb_f13_init_callers"]["items"]

    sites_by_op = {}
    for entry in sites.values():
        op = entry["site"]["operation"]
        sites_by_op[op] = sites_by_op.get(op, 0) + 1

    doc = {
        "meta": dict(
            core_meta(f08, g01, cross_base_files),
            **{
                "scope_note": scope_note(),
                "site_key_model": (
                    "file|line|column|operation (Go token position of the "
                    "call-expression start; unique over all %d ZSB-F08 "
                    "observations)" % len(f08["observations"])
                ),
                "join_model": join_model(),
            }
        ),
        "counts": {
            "error_sites_keyed": len(sites),
            "observations_total": len(f08["observations"]),
            "error_sites_by_operation": dict(sorted(sites_by_op.items())),
            "distinct_enclosing_callables": len(used_declarations),
            "unmatched": {
                "zsb_f08_test_file_observations_without_zsb_g01_callable": len(
                    unmatched_test
                ),
                "zsb_f08_production_observations_without_exact_identity_counterpart": len(
                    unmatched_production
                ),
            },
        },
        "error_sites": dict(sorted(sites.items())),
        "classifications": {
            "zsb_g01_synthetic_init_callers": {
                "classification": (
                    "ZSB-G01 preserved classification: synthetic "
                    "<package-init> pseudo-records are package initialization "
                    "call-graph nodes, not Go declarations; they carry no "
                    "declaration position, cannot enclose an error call site "
                    "and are accounted here verbatim so no input record is "
                    "silently dropped"
                ),
                "count": len(init_items),
                "items": [
                    {
                        "record_key": item["record_key"],
                        "package_path": item["package_path"],
                        "name": item["name"],
                        "kind": item["kind"],
                        "synthetic": item["synthetic"],
                    }
                    for item in sorted(
                        init_items, key=lambda i: i["record_key"]
                    )
                ],
            },
            "zsb_f08_test_scope_observations": {
                "classification": (
                    "ZSB-F08 *_test.go observations carry a producer-recorded "
                    "mechanical enclosing identity (Test/Benchmark/Fuzz/"
                    "Example/helper classification by name prefix) but no "
                    "ZSB-G01 canonical callable exists for them; they are "
                    "preserved verbatim in unmatched.json and never judged"
                ),
                "count": len(unmatched_test),
                "note": (
                    "full records live in unmatched.json; duplicated here as "
                    "a count only to keep error_sites.json a callable-keyed "
                    "lookup"
                ),
            },
        },
    }

    unmatched_doc = {
        "meta": dict(
            core_meta(f08, g01, cross_base_files),
            **{
                "scope_note": scope_note(),
                "unmatched_model": (
                    "every ZSB-F08 observation with no exact ZSB-G01 "
                    "canonical callable counterpart is listed verbatim with "
                    "evidence; test-scope records preserve the ZSB-F08 "
                    "mechanical enclosing identity; nothing is dropped and "
                    "nothing is guessed"
                ),
            }
        ),
        "counts": {
            "observations_total": len(f08["observations"]),
            "unmatched_total": len(unmatched_test) + len(unmatched_production),
            "zsb_f08_test_file_observations_without_zsb_g01_callable": len(
                unmatched_test
            ),
            "zsb_f08_production_observations_without_exact_identity_counterpart": len(
                unmatched_production
            ),
        },
        "unmatched": {
            "zsb_f08_test_file_observations_without_zsb_g01_callable": {
                "count": len(unmatched_test),
                "items": unmatched_test,
            },
            "zsb_f08_production_observations_without_exact_identity_counterpart": {
                "count": len(unmatched_production),
                "items": unmatched_production,
            },
        },
    }

    summary = {
        "meta": dict(
            core_meta(f08, g01, cross_base_files),
            **{
                "determinism": (
                    "byte-identical across fresh isolated runs; see "
                    "error_sites.json meta.determinism"
                ),
            }
        ),
        "input_reconciliation": {
            "zsb_f08": {
                "observations": len(f08["observations"]),
                "attached_to_exact_zsb_g01_callable": len(sites),
                "test_scope_without_zsb_g01_callable": len(unmatched_test),
                "production_without_exact_identity_counterpart": len(
                    unmatched_production
                ),
                "accounted_for": (
                    len(sites) + len(unmatched_test) + len(unmatched_production)
                ),
                "dropped_records": 0,
                "by_operation": dict(sorted(
                    (k, v) for k, v in f08["meta"]["operation_counts"].items()
                )),
                "by_file_class": dict(sorted(
                    (k, v) for k, v in f08["meta"]["file_class_counts"].items()
                )),
                "files": len(f08["files"]),
            },
            "zsb_g01": {
                "declarations": len(g01["declarations"]),
                "callables": callables_total,
                "callables_used_as_enclosing": len(used_declarations),
                "callables_without_error_site": (
                    callables_total - len(used_declarations)
                ),
                "non_callable_declarations": (
                    len(g01["declarations"]) - callables_total
                ),
                "synthetic_init_callers": len(init_items),
                "synthetic_init_callers_used_as_enclosing": 0,
                "dropped_records": 0,
                "by_kind": dict(sorted(g01["counts"]["by_kind"].items())),
            },
        },
        "output_counts": {
            "error_sites_keyed": len(sites),
            "error_sites_by_operation": dict(sorted(sites_by_op.items())),
            "distinct_enclosing_callables": len(used_declarations),
            "unmatched_items_total": (
                len(unmatched_test) + len(unmatched_production)
            ),
            "duplicate_site_keys": 0,
        },
        "reconciliation": {
            "observations_in": len(f08["observations"]),
            "attached_plus_unmatched": (
                len(sites) + len(unmatched_test) + len(unmatched_production)
            ),
            "balanced": (
                len(f08["observations"])
                == len(sites) + len(unmatched_test) + len(unmatched_production)
            ),
        },
    }

    for name, payload in (
        ("error_sites.json", doc),
        ("unmatched.json", unmatched_doc),
        ("summary.json", summary),
    ):
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h03"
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

    cross_base_files = verify_cross_base(args.repo)

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    docs = {}
    for path, _pin, task in INPUT_PINS:
        with open(extracted[path], "r", encoding="utf-8") as fh:
            try:
                docs[path] = json.load(fh)
            except json.JSONDecodeError as exc:
                fail("%s input is not valid JSON: %s" % (task, exc))
    f08 = docs[INPUT_OBSERVATIONS]
    g01 = docs[INPUT_DECLARATIONS]

    check_f08(f08)
    check_g01(g01)

    sites, unmatched_test, unmatched_production, used = build(
        f08, g01, cross_base_files
    )
    emit(args.out_dir, sites, unmatched_test, unmatched_production, used,
         f08, g01, cross_base_files)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h03: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
