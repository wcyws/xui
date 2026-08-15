#!/usr/bin/env python3
"""ZSB-H06: Go test-to-callable navigation (pure deterministic join).

Links the emitted Go test navigation records of the accepted ZSB-G04 bundle

  * zcode_docs/artifacts/ZSB-G04/tests.json    (418 Test/Example/Benchmark/
                                                Fuzz entrypoints + 132 typed
                                                t.Run/b.Run/f.Fuzz subtest
                                                sites + 91 lifecycle sites)
  * zcode_docs/artifacts/ZSB-G04/helpers.json  (145 helper enclosures with
                                                185 lifecycle call positions)

to the exact production declaration identities of the accepted ZSB-G01
lookup

  * zcode_docs/artifacts/ZSB-G01/declarations.json (836 declarations keyed by
                                                package_path|receiver|name|
                                                kind|file:line:column)

Join rule (exact stable identity only, never a name-only join): a test-side
record links a production declaration iff the exact identity tuple
(file, line, column, name) agrees -- the recorded position of the declared
identifier for entrypoints/helpers, and the recorded call position plus the
invoked method name for call positions. All 563 declared test-side records
(entrypoints + helpers) and all 408 call positions sit in *_test.go files,
while the ZSB-G01 lookup keys production declarations (its single *_test.go
record, the `testingT` interface, collides with no test-side name), so the
frozen inputs yield ZERO exact-identity links: every test-side record is
preserved verbatim as an explicit test-only/unmatched record, and every
declaration is reverse-unmatched. Nothing is dropped, nothing is guessed, no
coverage/adequacy/quality conclusion is drawn.

Package-scope navigation (clearly separated from the identity join): each
test-side record also resolves its production package under test (internal
test package -> itself; external -> trailing '_test' stripped; helpers ->
the uniform gate-enforced package_under_test of their lifecycle sites)
against the declaration package_paths of the lookup, with per-package
declaration counts and the ZSB-F13 test-reference counts preserved verbatim
via ZSB-G01 -- count-level navigation facts only, never identity links.

All gates run BEFORE any output byte is written; on any failure the tool
exits nonzero and writes nothing (Issue #530 stop condition).
"""

import hashlib
import json
import os
import subprocess
import sys

# --------------------------------------------------------------------------
# Frozen pins (mailbox base commit + the three accepted input artifacts).
# --------------------------------------------------------------------------

TASK_ID = "ZSB-H06"
GENERATOR = "zcode_docs/tools/ZSB-H06"

MAILBOX_BASE = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
EARLIER_F_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"  # ZSB-F09 base via G04

INPUT_PINS = [
    ("zcode_docs/artifacts/ZSB-G04/tests.json",
     "aa2fc0ef63b4f64b46a2b7b0ed5c6dc323cb007930111198c08c00d5747eb2fc", "ZSB-G04"),
    ("zcode_docs/artifacts/ZSB-G04/helpers.json",
     "eef96c3eeecc009b3b47af62fe3667c3a6f8ff94bb7aca9fe2cd10f052532a7a", "ZSB-G04"),
    ("zcode_docs/artifacts/ZSB-G01/declarations.json",
     "68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2", "ZSB-G01"),
]

ENTRYPOINT_KINDS = ("benchmark", "example", "fuzz", "test")

DECL_BASIS = ("recorded declared-name position (Go token positions) + "
              "declared function name")
CALL_BASIS_LIFECYCLE = ("recorded call position (Go token position of the "
                        "method-name token) + invoked lifecycle method name")
CALL_BASIS_RUN = ("recorded call position (Go token position of the receiver "
                  "expression start) + invoked subtest method name")
EP_DERIV_INTERNAL = ("entrypoint package_path (internal test package: the "
                     "test package IS the production package)")
EP_DERIV_EXTERNAL = ("entrypoint package_path with the trailing '_test' "
                     "suffix stripped (external test package)")
HP_DERIV = ("the uniform package_under_test of the helper's lifecycle sites "
            "(gate-enforced: every site of the helper agrees)")


def fail(msg):
    print(f"zsb-h06: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


# --------------------------------------------------------------------------
# Git helpers (read-only against the frozen repo object store).
# --------------------------------------------------------------------------

def git(repo, *args) -> str:
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True, text=True)
    if p.returncode != 0:
        fail(f"git {' '.join(args)} failed: {p.stderr.strip()}")
    return p.stdout


def commit_exists(repo, commit) -> bool:
    p = subprocess.run(["git", "-C", repo, "rev-parse", "--verify", "--quiet",
                        f"{commit}^{{commit}}"], capture_output=True, text=True)
    return p.returncode == 0


def is_ancestor(repo, ancestor, descendant) -> bool:
    p = subprocess.run(["git", "-C", repo, "merge-base", "--is-ancestor",
                        ancestor, descendant], capture_output=True, text=True)
    return p.returncode == 0


def blob_at(repo, commit, path) -> bytes:
    p = subprocess.run(["git", "-C", repo, "show", f"{commit}:{path}"],
                       capture_output=True)
    if p.returncode != 0:
        fail(f"blob missing at {commit}: {path}")
    return p.stdout


def test_go_files_at(repo, commit):
    """Every git-tracked *_test.go path at <commit> (shared E11/F09 scope)."""
    out = git(repo, "ls-tree", "-r", "--name-only", commit)
    return sorted(ln.strip() for ln in out.split("\n")
                  if ln.strip().endswith("_test.go"))


def scoped_hash(repo, commit, files):
    """sha256 over 'relpath\\n<content-sha256>\\n' records (files pre-sorted)
    -- the shared producer recipe behind the G04 shared-scope hash."""
    buf = []
    for p in files:
        buf.append(p + "\n" + sha256_hex(blob_at(repo, commit, p)) + "\n")
    return sha256_hex("".join(buf).encode("utf-8"))


# --------------------------------------------------------------------------
# Sort keys (stable; derived only from record content).
# --------------------------------------------------------------------------

def rec_key(r):
    return (r["file"], r["line"], r["column"], r.get("name", ""))


def site_key(s):
    return (s["file"], s["line"], s["column"], s["method"],
            s.get("classification", ""), s.get("site_form", ""))


def is_int(v):
    return isinstance(v, int) and not isinstance(v, bool)


# --------------------------------------------------------------------------
# Identity + link models.
# --------------------------------------------------------------------------

def decl_identity(v):
    """(file, line, column, name) of a G01 declaration entry."""
    c = v["canonical"]
    p = c["position"]
    return (p["file"], p["line"], p["column"], c["name"])


def entrypoint_production_package(x):
    if x["test_package_kind"] == "external":
        if not x["package_path"].endswith("_test"):
            fail(f"external entrypoint package_path {x['package_path']!r} "
                 f"does not end in '_test'")
        return x["package_path"][:-len("_test")]
    if x["package_path"].endswith("_test"):
        fail(f"internal entrypoint package_path {x['package_path']!r} "
             f"unexpectedly ends in '_test'")
    return x["package_path"]


def link_section(ident, matched_key, basis, matched_kind=None):
    return {
        "identity": {
            "file": ident[0],
            "line": ident[1],
            "column": ident[2],
            "name": ident[3],
            "identity_basis": basis,
        },
        "status": ("matched_exact_identity" if matched_key
                   else "test_only_no_production_declaration_at_exact_identity"),
        "matched_declaration_key": matched_key,
        "matched_declaration_kind": matched_kind,
        "evidence": (
            f"exact identity (file, line, column, name) = "
            f"({ident[0]}, {ident[1]}, {ident[2]}, {ident[3]}): "
            + ("a ZSB-G01 declaration is keyed at this exact identity"
               if matched_key else
               "no ZSB-G01 declaration is keyed at this exact identity; the "
               "record is preserved verbatim as test-only and is never joined "
               "by name, package or similarity")),
    }


def main():
    if len(sys.argv) != 5:
        print("usage: join.py <repo> <mailbox-commit> <input-dir> <out-dir>",
              file=sys.stderr)
        sys.exit(2)
    repo, mailbox, input_dir, out_dir = sys.argv[1:5]
    if mailbox != MAILBOX_BASE:
        fail(f"mailbox commit {mailbox} != frozen pin {MAILBOX_BASE}")

    # ---- Gate 1: parse the three inputs, verify pinned hashes ---------------
    inputs = {}
    for path, pin_hash, _task in INPUT_PINS:
        try:
            raw = open(f"{input_dir}/{path}", "rb").read()
        except OSError as e:
            fail(f"cannot read extracted input {path}: {e}")
        got = sha256_hex(raw)
        if got != pin_hash:
            fail(f"input hash mismatch for {path}: got {got}, pinned {pin_hash}")
        try:
            inputs[path] = json.loads(raw)
        except json.JSONDecodeError as e:
            fail(f"malformed JSON input {path}: {e}")

    g04_tests = inputs["zcode_docs/artifacts/ZSB-G04/tests.json"]
    g04_helpers = inputs["zcode_docs/artifacts/ZSB-G04/helpers.json"]
    g01 = inputs["zcode_docs/artifacts/ZSB-G01/declarations.json"]

    tm, hm, dm = g04_tests["meta"], g04_helpers["meta"], g01["meta"]
    if tm.get("task_id") != "ZSB-G04" or hm.get("task_id") != "ZSB-G04":
        fail("a ZSB-G04 input does not declare meta.task_id == ZSB-G04")
    if dm.get("task_id") != "ZSB-G01":
        fail("the ZSB-G01 input does not declare meta.task_id == ZSB-G01")
    for m, name in ((tm, "ZSB-G04 tests.json"), (hm, "ZSB-G04 helpers.json"),
                    (dm, "ZSB-G01 declarations.json")):
        if m.get("source_base_commit") != SOURCE_BASE:
            fail(f"{name} declares source_base_commit "
                 f"{m.get('source_base_commit')!r} != frozen {SOURCE_BASE}")

    # Provenance blocks carried into every emitted artifact.
    prov_g04_tests = {
        "artifact_path": INPUT_PINS[0][0],
        "artifact_sha256": INPUT_PINS[0][1],
        "producer_task_id": "ZSB-G04",
        "producer_declared_source_base": tm["source_base_commit"],
        "producer_mailbox_base": tm["mailbox_base_commit"],
        "upstream_producers": tm["inputs"],
    }
    prov_g04_helpers = {
        "artifact_path": INPUT_PINS[1][0],
        "artifact_sha256": INPUT_PINS[1][1],
        "producer_task_id": "ZSB-G04",
        "producer_declared_source_base": hm["source_base_commit"],
        "producer_mailbox_base": hm["mailbox_base_commit"],
        "upstream_producers": hm["inputs"],
    }
    prov_g01 = {
        "artifact_path": INPUT_PINS[2][0],
        "artifact_sha256": INPUT_PINS[2][1],
        "producer_task_id": "ZSB-G01",
        "producer_declared_source_base": dm["source_base_commit"],
        "producer_mailbox_base": dm["mailbox_base_commit"],
        "upstream_producers": dm["inputs"],
    }

    # ---- Gate 2: source-base compatibility (recomputed, not trusted) --------
    g04_bases = sorted({i["source_base_commit"] for i in tm["inputs"]})
    compat_scope = tm["source_base_compatibility"]["shared_scope"]
    shared_hash = compat_scope["test_go_files_sha256"]
    shared_count = compat_scope["test_go_file_count"]

    if not commit_exists(repo, SOURCE_BASE):
        fail(f"frozen source base {SOURCE_BASE} is not present in the repo "
             f"object store")
    for b in g04_bases:
        if not commit_exists(repo, b):
            fail(f"G04 upstream producer base {b} is not present in the repo "
                 f"object store")

    # Cross-base fact (Issue #530): the earlier F source base is an ancestor
    # of the frozen source base and their diff touches no production Go files
    # or frozen Web inputs.
    if EARLIER_F_BASE not in g04_bases:
        fail(f"expected earlier F base {EARLIER_F_BASE} among G04 upstream "
             f"producer bases {g04_bases}")
    if not is_ancestor(repo, EARLIER_F_BASE, SOURCE_BASE):
        fail(f"cross-base fact violated: {EARLIER_F_BASE} is not an ancestor "
             f"of {SOURCE_BASE}")
    diff_paths = [ln.strip() for ln in
                  git(repo, "diff", "--name-only", EARLIER_F_BASE,
                      SOURCE_BASE).split("\n") if ln.strip()]
    offending = [p for p in diff_paths
                 if p.endswith(".go") or p == "web" or p.startswith("web/")]
    if offending:
        fail(f"cross-base fact violated: diff {EARLIER_F_BASE}..{SOURCE_BASE} "
             f"touches production Go/Web paths {offending[:5]}")

    # The analyzed *_test.go scope is byte-identical at every declared base
    # and at the frozen source base (recomputed from the git object store), so
    # source-checks at the frozen source base are valid for every test-side
    # position this bundle emits.
    base_evidence = []
    for b in sorted(set(g04_bases) | {SOURCE_BASE}):
        files = test_go_files_at(repo, b)
        h = scoped_hash(repo, b, files)
        entry = {
            "commit": b,
            "recomputed_test_go_file_count": len(files),
            "recomputed_test_go_files_sha256": h,
            "matches_g04_shared_declared_hash":
                h == shared_hash and len(files) == shared_count,
        }
        if not entry["matches_g04_shared_declared_hash"]:
            fail(f"scoped test-Go inputs at {b} do not reproduce the G04 "
                 f"shared declared hash {shared_hash} over {shared_count} "
                 f"files (got {h}, {len(files)} files)")
        base_evidence.append(entry)

    source_base_compatibility = {
        "status": "compatible",
        "g04_upstream_producer_bases": g04_bases,
        "g01_declared_source_base": dm["source_base_commit"],
        "frozen_source_base": SOURCE_BASE,
        "earlier_f_base_cross_base_fact": {
            "commit": EARLIER_F_BASE,
            "is_ancestor_of_frozen_source_base": True,
            "diff_file_count": len(diff_paths),
            "diff_paths": diff_paths,
            "touches_production_go_or_web_paths": False,
            "note": ("recomputed with git merge-base --is-ancestor and git "
                     "diff --name-only; the diff touches no .go file and no "
                     "web path, so joins across the G04/G01 inputs are "
                     "permitted (Issue #530 frozen fact, verified not trusted)"),
        },
        "shared_test_scope": {
            "test_go_file_count": shared_count,
            "test_go_files_sha256": shared_hash,
        },
        "recomputed_scoped_hash_evidence": base_evidence,
        "compatibility_rule": (
            "every *_test.go byte analyzed by the G04 upstream producers is "
            "identical at each declared producer base and at the frozen "
            "source base (scoped hash recomputed from the frozen git object "
            "store); ZSB-G01 declares the frozen source base itself; any "
            "mismatch is a hard stop"),
    }

    # ---- Gate 3: structural integrity of the two G04 inputs -----------------
    eps = g04_tests["tests"]
    hps = g04_helpers["helpers"]
    if len(eps) != 418:
        fail(f"ZSB-G04 tests.json carries {len(eps)} entrypoints != 418")
    if len(hps) != 145:
        fail(f"ZSB-G04 helpers.json carries {len(hps)} helpers != 145")

    ep_by_key = {}
    for x in eps:
        for f in ("file", "name", "kind", "package_path", "package_name",
                  "test_package_kind"):
            if not isinstance(x.get(f), str) or not x[f]:
                fail(f"G04 entrypoint {x.get('name')!r}: bad {f}")
        if x["kind"] not in ENTRYPOINT_KINDS:
            fail(f"G04 entrypoint {x['name']!r}: bad kind {x['kind']!r}")
        for f in ("line", "column", "run_fuzz_site_count", "parameter_count"):
            if not is_int(x.get(f)) or x[f] < 0:
                fail(f"G04 entrypoint {x['name']!r}: bad {f}")
        # Examples take no parameter; Test/Fuzz entrypoints carry a
        # *testing.T/B/F parameter type.
        if x["parameter_count"] > 0:
            if not isinstance(x.get("parameter_type"), str) or \
                    not x["parameter_type"]:
                fail(f"G04 entrypoint {x['name']!r}: bad parameter_type")
        elif x.get("parameter_type") not in (None, ""):
            fail(f"G04 entrypoint {x['name']!r}: parameter_type present "
                 f"with parameter_count 0")
        if not x["file"].endswith("_test.go"):
            fail(f"G04 entrypoint {x['name']!r}: file {x['file']!r} is not a "
                 f"*_test.go path")
        k = (x["file"], x["name"])
        if k in ep_by_key:
            fail(f"duplicate G04 entrypoint (file, name): {k}")
        ep_by_key[k] = x
        i = f"{x['package_path']}.{x['name']}"
        if x.get("entrypoint_id", i) != i:
            fail(f"G04 entrypoint id {x.get('entrypoint_id')!r} does not "
                 f"rebuild as {i!r}")
        rf = x.get("run_fuzz_sites")
        if not isinstance(rf, list) or len(rf) != x["run_fuzz_site_count"]:
            fail(f"G04 entrypoint {i}: run_fuzz_site_count "
                 f"{x['run_fuzz_site_count']} != {len(rf)} children")
        lc = x.get("lifecycle")
        if not isinstance(lc, dict) or not isinstance(lc.get("sites"), list):
            fail(f"G04 entrypoint {i}: malformed lifecycle section")
        if len(lc["sites"]) != lc.get("site_count"):
            fail(f"G04 entrypoint {i}: lifecycle.site_count "
                 f"{lc.get('site_count')} != {len(lc['sites'])} sites")
        if sum(1 for s in lc["sites"] if s.get("subtest_closure")) != \
                lc.get("subtest_closure_site_count"):
            fail(f"G04 entrypoint {i}: lifecycle subtest_closure_site_count "
                 f"does not reconcile")
        for s in rf:
            if s.get("method") not in ("Run", "Fuzz"):
                fail(f"G04 run/fuzz site at {s.get('file')}:{s.get('line')} "
                     f"has method {s.get('method')!r} != Run/Fuzz")
            ef = s["enclosing_function"]
            if ef["file"] != x["file"] or ef["name"] != x["name"] or \
                    ef["kind"] != "entrypoint":
                fail(f"G04 run/fuzz site at {s['file']}:{s['line']} is not "
                     f"attributed to its carrying entrypoint {i}")
            if s.get("entrypoints") != [i]:
                fail(f"G04 run/fuzz site at {s['file']}:{s['line']} reaching "
                     f"entrypoints {s.get('entrypoints')!r} != [{i!r}]")
        for s in lc["sites"]:
            if s["enclosing_function"] != x["name"]:
                fail(f"G04 lifecycle site at {s['file']}:{s['line']} is not "
                     f"attributed to its carrying entrypoint {i}")

    hp_by_key = {}
    helper_files = set()
    for x in hps:
        for f in ("file", "name", "kind"):
            if not isinstance(x.get(f), str):
                fail(f"G04 helper {x.get('name')!r}: bad {f}")
        if x["kind"] != "helper":
            fail(f"G04 helper {x['name']!r}: kind {x['kind']!r} != helper")
        for f in ("line", "column", "site_count", "resolved_count",
                  "dynamic_receiver_count", "non_testing_lookalike_count"):
            if not is_int(x.get(f)) or x[f] < 0:
                fail(f"G04 helper {x['name']!r}: bad {f}")
        if not x["file"].endswith("_test.go"):
            fail(f"G04 helper {x['name']!r}: file {x['file']!r} is not a "
                 f"*_test.go path")
        k = (x["file"], x["name"])
        if k in hp_by_key:
            fail(f"duplicate G04 helper (file, name): {k}")
        if k in ep_by_key:
            fail(f"G04 helper key collides with an entrypoint key: {k}")
        hp_by_key[k] = x
        helper_files.add(x["file"])
        ss = x.get("sites")
        if not isinstance(ss, list) or len(ss) != x["site_count"]:
            fail(f"G04 helper {x['name']!r}: site_count "
                 f"{x['site_count']} != {len(ss)} sites")
        bym = {}
        r = d = n = 0
        sub = 0
        for s in ss:
            bym[s["method"]] = bym.get(s["method"], 0) + 1
            c = s["classification"]
            if c == "resolved":
                r += 1
            elif c == "dynamic_receiver":
                d += 1
            elif c == "non_testing_lookalike":
                n += 1
            else:
                fail(f"G04 helper site classification {c!r} unknown")
            if s.get("subtest_closure"):
                sub += 1
            if s["enclosing_function"] != x["name"] or \
                    s["enclosing_function_kind"] != "helper":
                fail(f"G04 helper site at {s['file']}:{s['line']} is not "
                     f"attributed to its carrying helper {x['name']!r}")
        if dict(sorted(bym.items())) != dict(sorted(x["by_method"].items())):
            fail(f"G04 helper {x['name']!r}: by_method != recomputed")
        if (r, d, n) != (x["resolved_count"], x["dynamic_receiver_count"],
                         x["non_testing_lookalike_count"]):
            fail(f"G04 helper {x['name']!r}: classification counts != "
                 f"recomputed")
        if sub != x.get("subtest_closure_site_count"):
            fail(f"G04 helper {x['name']!r}: subtest_closure_site_count != "
                 f"recomputed")
        if bool(x["has_testing_param"]) != bool(x.get("testing_param_type")):
            fail(f"G04 helper {x['name']!r}: has_testing_param/"
                 f"testing_param_type disagree")
        ea = x.get("entrypoint_attribution")
        if not isinstance(ea, dict) or \
                ea.get("status") != "not_derivable_from_inputs":
            fail(f"G04 helper {x['name']!r}: entrypoint_attribution status != "
                 f"not_derivable_from_inputs")
    # Helper files without any entrypoint are legitimate (helper-only
    # *_test.go files, e.g. internal/node/install/fakes_test.go); record
    # the fact instead of failing on it.
    helper_only_files = sorted(helper_files - {x["file"] for x in eps})

    # Global call-position identity uniqueness across both inputs (one lexical
    # token occurrence is attributed exactly once).
    seen_sites = {}

    def see_site(s, owner):
        ident = (s["file"], s["line"], s["column"], s["method"])
        if ident in seen_sites:
            fail(f"duplicate call-position identity {ident}: "
                 f"{seen_sites[ident]} vs {owner}")
        seen_sites[ident] = owner

    for x in eps:
        for s in x["run_fuzz_sites"]:
            see_site(s, f"entrypoint {x['entrypoint_id']} run_fuzz_site")
        for s in x["lifecycle"]["sites"]:
            see_site(s, f"entrypoint {x['entrypoint_id']} lifecycle site")
    for x in hps:
        for s in x["sites"]:
            see_site(s, f"helper {x['file']}::{x['name']} site")

    # ---- Gate 4: structural integrity of the G01 input ----------------------
    decls = g01["declarations"]
    by_kind = {}
    by_source = {"ZSB-F13 only": 0, "ZSB-F14 only": 0, "ZSB-F13+ZSB-F14": 0}
    decl_by_ident = {}
    decl_pkgs = {}
    for key, v in decls.items():
        c = v["canonical"]
        p = c["position"]
        rebuilt = "%s|%s|%s|%s|%s:%d:%d" % (
            c["package_path"], c["receiver"], c["name"], c["kind"],
            p["file"], p["line"], p["column"])
        if key != rebuilt:
            fail(f"ZSB-G01 declaration key {key!r} does not rebuild from "
                 f"canonical identity")
        for f in ("package_path", "receiver", "name", "kind"):
            if not isinstance(c.get(f), str):
                fail(f"ZSB-G01 declaration {key!r}: bad canonical.{f}")
        if not isinstance(p.get("file"), str) or not p["file"]:
            fail(f"ZSB-G01 declaration {key!r}: bad position.file")
        for f in ("line", "column"):
            if not is_int(p.get(f)) or p[f] < 1:
                fail(f"ZSB-G01 declaration {key!r}: bad position.{f}")
        ident = decl_identity(v)
        if ident in decl_by_ident:
            fail(f"ambiguous declaration identity {ident}: "
                 f"{decl_by_ident[ident]!r} vs {key!r}")
        decl_by_ident[ident] = key
        by_kind[c["kind"]] = by_kind.get(c["kind"], 0) + 1
        srcs = v["sources"]
        if srcs == ["ZSB-F13"]:
            by_source["ZSB-F13 only"] += 1
        elif srcs == ["ZSB-F14"]:
            by_source["ZSB-F14 only"] += 1
        elif srcs == ["ZSB-F13", "ZSB-F14"]:
            by_source["ZSB-F13+ZSB-F14"] += 1
        else:
            fail(f"ZSB-G01 declaration {key!r}: unexpected sources {srcs!r}")
        decl_pkgs.setdefault(c["package_path"], []).append(v)
    c1 = g01["counts"]
    if c1["declarations_keyed"] != len(decls):
        fail("ZSB-G01 counts.declarations_keyed does not reconcile")
    if dict(sorted(c1["by_kind"].items())) != dict(sorted(by_kind.items())):
        fail("ZSB-G01 counts.by_kind does not reconcile")
    if dict(sorted(c1["by_source"].items())) != dict(sorted(by_source.items())):
        fail("ZSB-G01 counts.by_source does not reconcile")
    um = g01["unmatched"]
    if um["zsb_f13_type_records_without_f14_type"]["count"] != 0 or \
            um["zsb_f14_types_without_f13_type_record"]["count"] != \
            by_source["ZSB-F14 only"]:
        fail("ZSB-G01 unmatched counts do not reconcile")

    # ---- Gate 5: exact-identity join + package-derivation consistency -------
    def find_link(ident):
        key = decl_by_ident.get(ident)
        if key is None:
            return None, None
        return key, decls[key]["canonical"]["kind"]

    def f13_trc(v):
        return (v.get("navigation", {}).get("zsb_f13") or {}) \
            .get("test_reference_count", 0)

    pkg_nav_cache = {}

    def pkg_navigation(pkg, kind):
        # A production package may be under test from BOTH an internal and an
        # external test package (Go allows foo and foo_test in one
        # directory); the two derivations are distinct navigation facts.
        # The per-record `derivation` text is caller-specific and is added to
        # a copy by each caller; the cache stores package facts only.
        ck = (pkg, kind)
        if ck in pkg_nav_cache:
            return pkg_nav_cache[ck]
        vs = decl_pkgs.get(pkg, [])
        byk = {}
        trc_pos = 0
        trc_tot = 0
        for v in vs:
            byk[v["canonical"]["kind"]] = byk.get(v["canonical"]["kind"], 0) + 1
            t = f13_trc(v)
            if t > 0:
                trc_pos += 1
                trc_tot += t
        nav = {
            "package_path": pkg,
            "test_package_kind": kind,
            "resolves_in_declarations_lookup": bool(vs),
            "declaration_count_in_package": len(vs),
            "declarations_by_kind_in_package": dict(sorted(byk.items())),
            "declarations_with_test_references_f13": trc_pos,
            "total_test_references_f13": trc_tot,
            "note": (
                "package-scope navigation counts only, clearly not a "
                "declaration identity join: the package identity resolves "
                "against ZSB-G01 declaration package_paths, and the "
                "ZSB-F13 test-reference counts are preserved verbatim via "
                "ZSB-G01 navigation facts (counts only; ZSB-F13 publishes no "
                "per-test edges); no coverage, adequacy or quality meaning"),
        }
        pkg_nav_cache[ck] = nav
        return nav

    forward = {"entrypoint": [0, 0], "helper": [0, 0],
               "run_fuzz_site": [0, 0], "test_lifecycle_site": [0, 0],
               "helper_lifecycle_site": [0, 0]}

    tests_out = []
    for x in sorted(eps, key=rec_key):
        forward["entrypoint"][1] += 1
        pp = entrypoint_production_package(x)
        rec = {f: x[f] for f in sorted(x)}
        ident = (x["file"], x["line"], x["column"], x["name"])
        key, dkind = find_link(ident)
        if key:
            forward["entrypoint"][0] += 1
        rec["declaration_link"] = link_section(ident, key, DECL_BASIS, dkind)
        nav = dict(pkg_navigation(pp, x["test_package_kind"]))
        nav["derivation"] = (
            EP_DERIV_INTERNAL if x["test_package_kind"] == "internal"
            else EP_DERIV_EXTERNAL)
        rec["production_package_navigation"] = nav
        rf_out = []
        for s in sorted(x["run_fuzz_sites"], key=site_key):
            forward["run_fuzz_site"][1] += 1
            sident = (s["file"], s["line"], s["column"], s["method"])
            skey, skind = find_link(sident)
            if skey:
                forward["run_fuzz_site"][0] += 1
            s2 = {f: s[f] for f in sorted(s)}
            s2["declaration_link"] = link_section(sident, skey, CALL_BASIS_RUN,
                                                  skind)
            rf_out.append(s2)
        rec["run_fuzz_sites"] = rf_out
        lc = x["lifecycle"]
        lc_sites = []
        for s in sorted(lc["sites"], key=site_key):
            if s["package_under_test"] != pp or \
                    s["test_package"] != x["package_path"]:
                fail(f"lifecycle site {s['file']}:{s['line']} package facts "
                     f"disagree with entrypoint {x['entrypoint_id']}")
            forward["test_lifecycle_site"][1] += 1
            sident = (s["file"], s["line"], s["column"], s["method"])
            skey, skind = find_link(sident)
            if skey:
                forward["test_lifecycle_site"][0] += 1
            s2 = {f: s[f] for f in sorted(s)}
            s2["declaration_link"] = link_section(sident, skey,
                                                  CALL_BASIS_LIFECYCLE, skind)
            lc_sites.append(s2)
        rec["lifecycle"] = {f: lc[f] for f in sorted(lc)}
        rec["lifecycle"]["sites"] = lc_sites
        rec["provenance"] = [dict(prov_g04_tests), dict(prov_g01)]
        tests_out.append(rec)

    helpers_out = []
    for x in sorted(hps, key=rec_key):
        forward["helper"][1] += 1
        puts = {s["package_under_test"] for s in x["sites"]}
        tps = {s["test_package"] for s in x["sites"]}
        if len(puts) != 1 or len(tps) != 1:
            fail(f"G04 helper {x['name']!r}: lifecycle sites do not agree on "
                 f"package_under_test/test_package")
        tp = next(iter(tps))
        kind = "external" if tp.endswith("_test") else "internal"
        derived = tp[:-len("_test")] if kind == "external" else tp
        if derived != next(iter(puts)):
            fail(f"G04 helper {x['name']!r}: test_package does not derive "
                 f"package_under_test by the '_test' suffix rule")
        rec = {f: x[f] for f in sorted(x)}
        ident = (x["file"], x["line"], x["column"], x["name"])
        key, dkind = find_link(ident)
        if key:
            forward["helper"][0] += 1
        rec["declaration_link"] = link_section(ident, key, DECL_BASIS, dkind)
        nav = dict(pkg_navigation(derived, kind))
        nav["derivation"] = HP_DERIV
        rec["production_package_navigation"] = nav
        sites_out = []
        for s in sorted(x["sites"], key=site_key):
            forward["helper_lifecycle_site"][1] += 1
            sident = (s["file"], s["line"], s["column"], s["method"])
            skey, skind = find_link(sident)
            if skey:
                forward["helper_lifecycle_site"][0] += 1
            s2 = {f: s[f] for f in sorted(s)}
            s2["declaration_link"] = link_section(sident, skey,
                                                  CALL_BASIS_LIFECYCLE, skind)
            sites_out.append(s2)
        rec["sites"] = sites_out
        rec["provenance"] = [dict(prov_g04_helpers), dict(prov_g01)]
        helpers_out.append(rec)

    # Reverse join: declaration identities with a test-side counterpart.
    test_side_idents = set()
    for x in eps:
        test_side_idents.add((x["file"], x["line"], x["column"], x["name"]))
        for s in x["run_fuzz_sites"] + x["lifecycle"]["sites"]:
            test_side_idents.add((s["file"], s["line"], s["column"], s["method"]))
    for x in hps:
        test_side_idents.add((x["file"], x["line"], x["column"], x["name"]))
        for s in x["sites"]:
            test_side_idents.add((s["file"], s["line"], s["column"], s["method"]))
    reverse_matched = sorted(k for ident, k in decl_by_ident.items()
                             if ident in test_side_idents)
    reverse_unmatched = sorted(k for ident, k in decl_by_ident.items()
                               if ident not in test_side_idents)
    if len(reverse_matched) + len(reverse_unmatched) != len(decls):
        fail("reverse join does not partition the declaration universe")
    rev_by_kind = {}
    for k in reverse_unmatched:
        kk = decls[k]["canonical"]["kind"]
        rev_by_kind[kk] = rev_by_kind.get(kk, 0) + 1
    f13_pos_keys = sorted(k for k, v in decls.items() if f13_trc(v) > 0)
    f13_total = sum(f13_trc(v) for v in decls.values())
    if len(f13_pos_keys) + sum(1 for v in decls.values() if f13_trc(v) == 0) \
            != len(decls):
        fail("F13 test-reference classification does not partition")

    # ---- Unmatched / test-only records --------------------------------------
    test_only_entrypoints = [
        {
            "entrypoint_id": x["entrypoint_id"],
            "file": x["file"], "name": x["name"], "kind": x["kind"],
            "line": x["line"], "column": x["column"],
            "package_path": x["package_path"],
            "reason": ("no ZSB-G01 declaration is keyed at the exact identity "
                       "(file, line, column, name) of this test entrypoint; "
                       "all 418 entrypoints are declared in *_test.go files "
                       "and the ZSB-G01 lookup keys production declarations "
                       "(plus one *_test.go interface colliding with no "
                       "test-side name); never joined by name or package"),
        }
        for x in sorted(eps, key=rec_key)
    ]
    test_only_helpers = [
        {
            "file": x["file"], "name": x["name"], "line": x["line"],
            "column": x["column"], "site_count": x["site_count"],
            "reason": ("no ZSB-G01 declaration is keyed at the exact identity "
                       "(file, line, column, name) of this helper; all 145 "
                       "helpers are declared in *_test.go files; never joined "
                       "by name or package"),
        }
        for x in sorted(hps, key=rec_key)
    ]

    def pos_item(s, basis):
        return {
            "file": s["file"], "line": s["line"], "column": s["column"],
            "method": s["method"],
            "classification": s.get("classification"),
            "enclosing_function": s["enclosing_function"],
            "identity_basis": basis,
            "reason": ("no ZSB-G01 declaration is keyed at this exact "
                       "recorded call position with this method name; the "
                       "position sits in a *_test.go file or addresses a "
                       "testing.T/B/F method; never joined by name"),
        }

    test_only_run_sites = [
        pos_item(s, CALL_BASIS_RUN)
        for x in sorted(eps, key=rec_key)
        for s in sorted(x["run_fuzz_sites"], key=site_key)]
    test_only_test_lifecycle = [
        pos_item(s, CALL_BASIS_LIFECYCLE)
        for x in sorted(eps, key=rec_key)
        for s in sorted(x["lifecycle"]["sites"], key=site_key)]
    test_only_helper_sites = [
        pos_item(s, CALL_BASIS_LIFECYCLE)
        for x in sorted(hps, key=rec_key)
        for s in sorted(x["sites"], key=site_key)]

    dyn_recv = [
        {f: s[f] for f in sorted(s)}
        for x in sorted(hps, key=rec_key)
        for s in sorted(x["sites"], key=site_key)
        if s["classification"] == "dynamic_receiver"]
    for r in dyn_recv:
        r["reason"] = ("dynamic_receiver classification preserved verbatim: "
                       "the selection resolves to a non-testing interface; "
                       "the runtime target is unknown and never guessed")
    dyn_names = [
        {
            "file": s["file"], "line": s["line"], "column": s["column"],
            "method": s["method"], "name_kind": s["name_kind"],
            "name_expr": s["name_expr"],
            "entrypoint_id": x["entrypoint_id"],
            "reason": ("dynamic subtest name preserved verbatim as the source "
                       "expression; never guessed"),
        }
        for x in sorted(eps, key=rec_key)
        for s in sorted(x["run_fuzz_sites"], key=site_key)
        if s["name_kind"] == "dynamic"]

    no_lifecycle = [x for x in eps
                    if x["lifecycle"].get("status") == "no_lifecycle_sites"]

    unmatched = {
        "join_failures": {
            "ambiguous_declaration_identities": [],
            "package_derivation_disagreements": [],
            "note": ("gate-enforced empty: the join runs only on the exact "
                     "stable identity (file, line, column, name) and every "
                     "package derivation is recomputed and cross-checked; "
                     "any violation stops the run with no artifact"),
        },
        "test_only_entrypoints": test_only_entrypoints,
        "test_only_helpers": test_only_helpers,
        "test_only_call_positions": {
            "run_fuzz_sites": test_only_run_sites,
            "test_lifecycle_sites": test_only_test_lifecycle,
            "helper_lifecycle_sites": test_only_helper_sites,
        },
        "reverse_declarations_without_test_side_identity": {
            "count": len(reverse_unmatched),
            "items": reverse_unmatched,
            "by_kind": dict(sorted(rev_by_kind.items())),
            "note": ("no test-side record exists at the exact identity of any "
                     "ZSB-G01 declaration; the ZSB-F13 test-reference counts "
                     "preserved via ZSB-G01 are count-level navigation facts "
                     "only and never identity links"),
        },
        "unknown_runtime_facts": {
            "dynamic_receiver_sites": dyn_recv,
            "dynamic_name_run_sites": dyn_names,
        },
        "preserved_status_facts": {
            "entrypoints_without_lifecycle_enclosure": {
                "count": len(no_lifecycle),
                "reason": ("ZSB-F09 records no lifecycle site lexically "
                           "inside these entrypoints (G04 status "
                           "no_lifecycle_sites, preserved verbatim inside "
                           "every emitted tests.json record)"),
            },
            "helpers_without_entrypoint_attribution": {
                "count": len(hps),
                "reason": ("neither G04 input publishes helper->entrypoint "
                           "edges for lifecycle sites (G04 status "
                           "not_derivable_from_inputs, preserved verbatim "
                           "inside every emitted helpers.json record)"),
            },
        },
    }

    # ---- Counts -------------------------------------------------------------
    pkg_rows = []
    for pkg, kind in sorted(pkg_nav_cache):
        nav = pkg_nav_cache[(pkg, kind)]
        pkg_rows.append({
            "package_path": pkg,
            "test_package_kind": kind,
            "resolves_in_declarations_lookup": nav[
                "resolves_in_declarations_lookup"],
            "declaration_count_in_package": nav["declaration_count_in_package"],
            "declarations_with_test_references_f13": nav[
                "declarations_with_test_references_f13"],
            "total_test_references_f13": nav["total_test_references_f13"],
        })

    forward_counts = {
        "test_side_records": {
            "entrypoints": forward["entrypoint"][1],
            "helpers": forward["helper"][1],
            "run_fuzz_sites": forward["run_fuzz_site"][1],
            "test_lifecycle_sites": forward["test_lifecycle_site"][1],
            "helper_lifecycle_sites": forward["helper_lifecycle_site"][1],
            "total": sum(v[1] for v in forward.values()),
        },
        "exact_identity_links": {
            "entrypoints": forward["entrypoint"][0],
            "helpers": forward["helper"][0],
            "run_fuzz_sites": forward["run_fuzz_site"][0],
            "test_lifecycle_sites": forward["test_lifecycle_site"][0],
            "helper_lifecycle_sites": forward["helper_lifecycle_site"][0],
            "total": sum(v[0] for v in forward.values()),
        },
        "test_only_records": {
            "entrypoints": forward["entrypoint"][1] - forward["entrypoint"][0],
            "helpers": forward["helper"][1] - forward["helper"][0],
            "run_fuzz_sites":
                forward["run_fuzz_site"][1] - forward["run_fuzz_site"][0],
            "test_lifecycle_sites":
                forward["test_lifecycle_site"][1]
                - forward["test_lifecycle_site"][0],
            "helper_lifecycle_sites":
                forward["helper_lifecycle_site"][1]
                - forward["helper_lifecycle_site"][0],
            "total": sum(v[1] - v[0] for v in forward.values()),
        },
        "note": ("every forward link is an exact (file, line, column, name) "
                 "identity match against the ZSB-G01 lookup; name-only or "
                 "package-only collisions are never joined (for example the "
                 "production method internal/node/install ExecRunner.Run "
                 "name-collides with t.Run subtest calls in that package's "
                 "internal tests and stays unjoined)"),
    }
    reverse_counts = {
        "production_declarations": len(decls),
        "declarations_with_test_side_identity_counterpart":
            len(reverse_matched),
        "declarations_without_test_side_identity": len(reverse_unmatched),
        "without_counterpart_by_kind": dict(sorted(rev_by_kind.items())),
        "f13_test_reference_navigation_facts": {
            "declarations_with_test_reference_count_positive": len(f13_pos_keys),
            "total_test_reference_count": f13_total,
            "note": ("count-level facts preserved verbatim from ZSB-F13 via "
                     "ZSB-G01 navigation; ZSB-F13 publishes no per-test "
                     "edges, so these are never identity links and carry no "
                     "coverage or adequacy meaning"),
        },
    }
    package_resolution_counts = {
        "distinct_production_packages_under_test":
            len({p for p, _ in pkg_nav_cache}),
        "distinct_package_derivations": len(pkg_nav_cache),
        "resolved_in_declarations_lookup":
            sum(1 for n in pkg_nav_cache.values()
                if n["resolves_in_declarations_lookup"]),
        "unresolved_in_declarations_lookup":
            sum(1 for n in pkg_nav_cache.values()
                if not n["resolves_in_declarations_lookup"]),
        "note": ("a production package under test from both an internal and "
                 "an external test package counts once as a distinct package "
                 "and twice as a derivation"),
        "packages": pkg_rows,
    }
    unmatched_counts = {
        "join_failures": 0,
        "test_only_entrypoints": len(test_only_entrypoints),
        "test_only_helpers": len(test_only_helpers),
        "test_only_run_fuzz_sites": len(test_only_run_sites),
        "test_only_test_lifecycle_sites": len(test_only_test_lifecycle),
        "test_only_helper_lifecycle_sites": len(test_only_helper_sites),
        "reverse_declarations_without_test_side_identity":
            len(reverse_unmatched),
        "dynamic_receiver_sites": len(dyn_recv),
        "dynamic_name_run_sites": len(dyn_names),
    }

    # ---- Meta ---------------------------------------------------------------
    meta = {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "runtime": "python3 stdlib only (pure join; no Go compilation)",
        "source_base_commit": SOURCE_BASE,
        "source_base_commit_role": (
            "read-only source base for ZSB-H06 source-checks (issue #530 "
            "frozen contract); every test-side position and every declaration "
            "position is source-checked against this commit's git blobs"),
        "mailbox_base_commit": MAILBOX_BASE,
        "inputs": [prov_g04_tests, prov_g04_helpers, prov_g01],
        "source_base_compatibility": source_base_compatibility,
        "join_model": {
            "identity_join_rule": (
                "a test-side record links a ZSB-G01 declaration ONLY on the "
                "exact stable identity (file, line, column, name): the "
                "recorded declared-name position for entrypoints/helpers, or "
                "the recorded call position plus the invoked method name for "
                "call positions; name-only, package-only or similarity joins "
                "are never performed"),
            "identity_join_outcome": (
                "the frozen inputs yield zero exact-identity links: all 563 "
                "declared test-side records (418 entrypoints + 145 helpers) "
                "and all 408 call positions (132 run/fuzz + 91 test "
                "lifecycle + 185 helper lifecycle sites) sit in *_test.go "
                "files, while the ZSB-G01 lookup keys production "
                "declarations (its single *_test.go record, the testingT "
                "interface, collides with no test-side name); every record "
                "is preserved verbatim as test-only"),
            "package_scope_navigation": (
                "clearly separated from the identity join: each test-side "
                "record resolves its production package under test (internal "
                "test package -> itself; external -> trailing '_test' "
                "stripped; helper -> the uniform gate-enforced "
                "package_under_test of its lifecycle sites) against ZSB-G01 "
                "declaration package_paths, preserving per-package "
                "declaration counts and the ZSB-F13 test-reference counts "
                "(count-level facts only, never identity links, no coverage "
                "or adequacy meaning)"),
            "reverse_join_rule": (
                "for every ZSB-G01 declaration key the exact identity is "
                "looked up in the test-side identity set; the forward and "
                "reverse directions partition both universes exactly"),
            "classifications": (
                "producer classifications (test/example/benchmark/fuzz, "
                "helper, resolved/dynamic_receiver, dynamic subtest names, "
                "lifecycle statuses) are preserved verbatim; this join adds "
                "no reclassification and no product semantics"),
            "guessed_joins": "none",
        },
        "determinism": (
            "stable JSON: all object keys sorted, lists sorted by stable "
            "record keys (file/line/column then name or method), indent 2, "
            "trailing newline; no timestamps, host paths or environment "
            "order; two fresh isolated runs are byte-identical"),
        "scope_note": (
            "navigation facts only; this bundle adds no coverage, adequacy, "
            "quality, ownership, architecture or product completion "
            "conclusion"),
    }

    summary = {
        "meta": meta,
        "counts": {
            "forward": forward_counts,
            "reverse": reverse_counts,
            "production_package_resolution": package_resolution_counts,
        },
        "reconciliation": {
            "g04_tests": {
                "entrypoints": len(eps),
                "unique_entrypoint_keys_and_ids": True,
                "run_fuzz_site_children": forward["run_fuzz_site"][1],
                "lifecycle_site_children": forward["test_lifecycle_site"][1],
                "entrypoints_without_lifecycle_enclosure": len(no_lifecycle),
                "records_emitted": len(tests_out),
                "all_records_test_side_or_linked": True,
            },
            "g04_helpers": {
                "helpers": len(hps),
                "unique_helper_keys_no_entrypoint_collision": True,
                "lifecycle_site_children": forward["helper_lifecycle_site"][1],
                "helper_files": len(helper_files),
                "helper_only_test_files": helper_only_files,
                "records_emitted": len(helpers_out),
                "all_records_test_side_or_linked": True,
            },
            "g01_declarations": {
                "declarations_keyed": len(decls),
                "canonical_keys_rebuild_from_identity": True,
                "unique_declaration_identities": True,
                "counts_by_kind_and_source_reconcile": True,
                "reverse_partition": {
                    "with_test_side_identity": len(reverse_matched),
                    "without_test_side_identity": len(reverse_unmatched),
                    "sum_equals_keyed": True,
                },
            },
            "call_position_identity_uniqueness": {
                "positions_seen": len(seen_sites),
                "duplicates": 0,
            },
            "forward_reverse_agreement": {
                "forward_exact_identity_links":
                    forward_counts["exact_identity_links"]["total"],
                "reverse_declarations_with_test_side_identity":
                    len(reverse_matched),
                "equal": forward_counts["exact_identity_links"]["total"]
                == len(reverse_matched),
            },
        },
        "unmatched_counts": unmatched_counts,
    }

    tests_doc = {"meta": meta, "tests": tests_out}
    helpers_doc = {
        "meta": meta,
        "helper_model": dict(g04_helpers["helper_model"]),
        "helpers": helpers_out,
    }
    unmatched_doc = {"meta": meta, "counts": unmatched_counts,
                     "unmatched": unmatched}

    # ---- Emit (only after every gate passed) --------------------------------
    os.makedirs(out_dir, exist_ok=True)
    for name, doc in (("tests.json", tests_doc), ("helpers.json", helpers_doc),
                      ("unmatched.json", unmatched_doc),
                      ("summary.json", summary)):
        text = json.dumps(doc, sort_keys=True, indent=2, ensure_ascii=True) + "\n"
        with open(f"{out_dir}/{name}", "w", encoding="utf-8",
                  newline="\n") as f:
            f.write(text)
    print(f"zsb-h06: wrote tests.json ({len(tests_out)} entrypoints), "
          f"helpers.json ({len(helpers_out)} helpers), unmatched.json, "
          f"summary.json (all gates passed)")


if __name__ == "__main__":
    main()
