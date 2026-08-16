#!/usr/bin/env python3
"""ZSB-K06: Go test topology repository-path history navigation (Issue #583).

Deterministic pure-stdlib join (python3 only; no Go toolchain, no network)
navigating every ZSB-J03 test/helper neighborhood and every
producer-recorded production reference file to its ZSB-J05 repository path
history record:

  inputs (frozen pins, read as blobs at the mailbox base commit, never from
  a mutable working tree; verified by SHA-256 before any use; parse is
  strict -- any duplicate JSON object key anywhere is a hard stop):
    zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json
        (418 entrypoint neighborhoods, 2848 production reference sites,
         69 distinct *_test.go files)
    zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json
        (145 helper neighborhoods, 257 production reference sites,
         46 distinct *_test.go files)
    zcode_docs/artifacts/ZSB-J05/path_history_lineage.json
        (585 repository-relative path keys with producer presence and
         verbatim G09/I04/I05 history records)

  outputs (written only after EVERY gate passes; otherwise exit 1, no
  output byte):
    test_path_history.json       (418 test neighborhoods, J03 record
                                   verbatim + joined J05 path record)
    helper_path_history.json     (145 helper neighborhoods, same)
    referenced_production_paths.json (70 distinct production declaration
                                   files recorded by the J03 producers,
                                   joined J05 path record + navigation
                                   attribution)
    unmatched.json               (any neighborhood or production path with
                                   no exact J05 path record, each with an
                                   explicit reason; nothing dropped)
    summary.json                 (counts per category joined vs unmatched,
                                  input hashes, gate ledger)

Join rule (exact identity only): a J03 record joins a ZSB-J05 path record
iff the record's repository-relative path string is BYTE-EQUAL to a
"paths" key of the frozen J05 artifact. No basename, prefix, case-folding,
normalization or similarity join exists in this file; a near-miss path
(e.g. "./cmd/xnode/cli_test.go", "cmd/xnode/cli_test.gx") never joins and
lands in unmatched.json with an explicit reason.

Preservation: every J03 neighborhood (enclosure identity proof, entrypoint
or helper record, package identity, run/fuzz topology, lifecycle facts,
production references) and every attached J05 path record is copied
VERBATIM from the frozen bytes; this task adds navigation joins only.

Navigation only: no test quality, coverage, causality, change-risk,
freshness or completeness claim is made or implied.

All gates run BEFORE any output byte is written; on any failure the tool
exits 1 and writes nothing. --override PATH=FILE and --repin PATH=SHA256
exist ONLY for the negative gate-test harness and are never used for real
output.
"""

import argparse
import hashlib
import json
import os
import subprocess
import sys

# ---------------------------------------------------------------------------
# Frozen pins.
# ---------------------------------------------------------------------------

TASK_ID = "ZSB-K06"
GENERATOR = "zcode_docs/tools/ZSB-K06"

MAILBOX_BASE = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

TEST_ARTIFACT = "zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json"
HELPER_ARTIFACT = "zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json"
J05_ARTIFACT = "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"

INPUT_PINS = [
    (TEST_ARTIFACT,
     "7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858",
     "ZSB-J03",
     "418 test-entrypoint reference neighborhoods over the frozen 70-file "
     "*_test.go scope (entrypoint topology + joined production references)"),
    (HELPER_ARTIFACT,
     "32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80",
     "ZSB-J03",
     "145 helper reference neighborhoods (helper records + joined "
     "production references + verbatim H06 helper lifecycle facts)"),
    (J05_ARTIFACT,
     "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a",
     "ZSB-J05",
     "585 repository-relative path history records (verbatim G09 "
     "tracked-tree/last-touch/commit-join, I04 dossier, I05 consumer "
     "facts per path)"),
]

# Frozen-data constants: the exact key-universe sizes of the pinned input
# bytes. Every one is re-derived from the loaded records and must agree
# exactly (drift = exit 1); this makes even fully self-consistent
# tampers (record dropped/duplicated WITH the input's own counts adjusted)
# fail closed.
TEST_NEIGHBORHOODS_TOTAL = 418
HELPER_NEIGHBORHOODS_TOTAL = 145
TEST_REFERENCE_SITES = 2848
HELPER_REFERENCE_SITES = 257
DISTINCT_TEST_FILES = 69
DISTINCT_HELPER_FILES = 46
DISTINCT_PRODUCTION_FILES = 70
TEST_FILE_SCOPE = 70          # distinct *_test.go files across both J03 inputs
J05_PATHS_TOTAL = 585

TEST_NEIGHBORHOOD_KEYS = frozenset([
    "enclosure_identity_proof", "entrypoint", "h06_lifecycle_facts",
    "package_identity", "production_reference_count",
    "production_references", "run_fuzz_site_count", "run_fuzz_sites",
])
HELPER_NEIGHBORHOOD_KEYS = frozenset([
    "enclosure_identity_proof", "h06_helper_facts", "helper",
    "package_identity", "production_reference_count",
    "production_references",
])
REFERENCE_KEYS = frozenset([
    "column", "enclosing_function", "enclosing_function_kind", "file",
    "line", "package_under_test", "role", "test_kind", "test_package",
])
DECLARATION_KEYS = frozenset([
    "declaration_column", "declaration_file", "declaration_line", "kind",
    "name", "package_path", "receiver",
])
ENTRYPOINT_REQUIRED_KEYS = frozenset([
    "column", "entrypoint_id", "file", "kind", "line", "name",
    "package_path", "producer_records",
])
HELPER_REQUIRED_KEYS = frozenset([
    "column", "file", "kind", "line", "name", "producer_records",
])
J05_PRODUCERS = ("ZSB-G09", "ZSB-I04", "ZSB-I05")

ENTRYPOINT_KINDS = frozenset(["test", "benchmark", "example", "fuzz"])

JOIN_RULE = (
    "a ZSB-J03 record joins a ZSB-J05 path record iff the record's "
    "repository-relative path string is byte-equal to a paths key of the "
    "frozen ZSB-J05 artifact; no basename, prefix, case-folding, "
    "normalization or similarity join is ever performed; near-miss paths "
    "stay unmatched with an explicit reason")

NAVIGATION_NOTE = (
    "navigation facts only: topology, sites and history records copied "
    "verbatim from the frozen producers with exact-path joins added; no "
    "test quality, coverage, causality, change-risk, freshness or "
    "completeness claim")

DETERMINISM_NOTE = (
    "stable JSON: object keys sorted, lists sorted by stable record keys "
    "(file, line, column, name; paths sorted by path), indent 2, trailing "
    "newline; no timestamps, host paths, environment data or runtime "
    "versions; two fresh isolated runs are byte-identical")

UNMATCHED_JOIN_REASON = (
    "no ZSB-J05 paths key is byte-equal to this repository-relative path; "
    "basename, prefix, case-fold and similarity joins are never "
    "attempted, so the record stays unmatched with this explicit reason")


# ---------------------------------------------------------------------------
# Fail-fast helper: every stop condition funnels through here. Outputs are
# written only at the very end, so a gate failure leaves no output bytes.
# ---------------------------------------------------------------------------


def fail(msg):
    print(f"zsb-k06: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def sha256_hex(data):
    return hashlib.sha256(data).hexdigest()


def canonical_dumps(obj):
    return json.dumps(obj, indent=2, sort_keys=True,
                      ensure_ascii=True) + "\n"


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


def head_commit(repo):
    p = subprocess.run(["git", "-C", repo, "rev-parse", "HEAD"],
                       capture_output=True, text=True)
    return p.stdout.strip() if p.returncode == 0 else None


# ---------------------------------------------------------------------------
# Strict JSON parse: any duplicate object key anywhere is a hard stop.
# ---------------------------------------------------------------------------


def load_strict(text, label):
    def hook(pairs):
        seen = set()
        for k, _v in pairs:
            if k in seen:
                raise ValueError(f"duplicate object key {k!r} in {label}")
            seen.add(k)
        return dict(pairs)
    return json.loads(text, object_pairs_hook=hook)


# ---------------------------------------------------------------------------
# Path sanity: only clean repository-relative POSIX paths may take part in
# joins. Anything else is a structural failure, never an "unmatched" join.
# ---------------------------------------------------------------------------


def check_repo_path(path, label, require_go=True):
    if not isinstance(path, str) or not path:
        fail(f"{label}: path is not a non-empty string: {path!r}")
    if path.startswith("/") or "\\" in path or "\x00" in path:
        fail(f"{label}: path is not repo-relative: {path!r}")
    parts = path.split("/")
    for part in parts:
        if part in ("", ".", ".."):
            fail(f"{label}: path is not a clean repo-relative path: "
                 f"{path!r}")
    if require_go and not path.endswith(".go"):
        fail(f"{label}: path is not a Go source path: {path!r}")


# ---------------------------------------------------------------------------
# Input loading with pin verification.
# ---------------------------------------------------------------------------


def load_inputs(args):
    p = git(args.repo, "rev-parse", "--git-dir", check=False)
    if p.returncode != 0:
        fail(f"{args.repo} is not a git work tree")
    if not commit_exists(args.repo, args.mailbox):
        fail(f"mailbox commit not present in {args.repo}: {args.mailbox}")
    head = head_commit(args.repo)

    docs = {}
    for path, pin, task_id, role in INPUT_PINS:
        override = args.override.get(path)
        if override is not None:
            with open(override, "rb") as fh:
                raw = fh.read()
        else:
            raw = blob_at(args.repo, args.mailbox, path)
        expected = args.repin.get(path, pin)
        digest = sha256_hex(raw)
        if digest != expected:
            fail(f"input hash mismatch for {path}: sha256 {digest} != "
                 f"pinned {expected}")
        # working-tree dirtiness gate: when the checkout sits at the
        # mailbox base, the on-disk input must carry the pinned bytes too
        if head == args.mailbox and override is None:
            disk = os.path.join(args.repo, path)
            if not os.path.exists(disk):
                fail(f"working-tree input missing at HEAD == mailbox: "
                     f"{path}")
            with open(disk, "rb") as fh:
                if sha256_hex(fh.read()) != pin:
                    fail(f"working-tree input differs from the mailbox "
                         f"blob (dirty work tree): {path}")
        try:
            docs[path] = load_strict(raw.decode("utf-8"), path)
        except (ValueError, UnicodeDecodeError) as exc:
            fail(f"strict parse failed for {path}: {exc}")
    return docs


# ---------------------------------------------------------------------------
# Gate: ZSB-J03 test_reference_neighborhoods.json structure.
# Rebuilds the entrypoint universe, the test-file universe and every
# per-record count from each record's own fields; any disagreement with
# the input's own keys/counts or with the frozen constants is a hard stop.
# ---------------------------------------------------------------------------


def gate_j03_test(doc):
    hoods = doc.get("neighborhoods")
    if not isinstance(hoods, list) or not hoods:
        fail("J03 test input: neighborhoods is not a non-empty list")
    if doc.get("neighborhood_count") != len(hoods):
        fail(f"J03 test neighborhood_count drift: meta says "
             f"{doc.get('neighborhood_count')}, list has {len(hoods)}")
    if len(hoods) != TEST_NEIGHBORHOODS_TOTAL:
        fail(f"J03 test neighborhood total drift: {len(hoods)} != frozen "
             f"{TEST_NEIGHBORHOODS_TOTAL}")

    entrypoint_ids = set()
    identities = set()
    files = set()
    sites = 0
    for idx, hood in enumerate(hoods):
        where = f"J03 test neighborhoods[{idx}]"
        if set(hood.keys()) != set(TEST_NEIGHBORHOOD_KEYS):
            fail(f"{where}: unexpected record key set "
                 f"{sorted(hood.keys())}")
        ep = hood["entrypoint"]
        if not ENTRYPOINT_REQUIRED_KEYS <= set(ep.keys()):
            fail(f"{where}: entrypoint record misses required keys: "
                 f"{sorted(ENTRYPOINT_REQUIRED_KEYS - set(ep.keys()))}")
        if ep["kind"] not in ENTRYPOINT_KINDS:
            fail(f"{where}: entrypoint kind {ep['kind']!r} outside "
                 f"{sorted(ENTRYPOINT_KINDS)}")
        if ep["entrypoint_id"] != f"{ep['package_path']}.{ep['name']}":
            fail(f"{where}: entrypoint_id disagrees with its own fields: "
                 f"{ep['entrypoint_id']!r}")
        identity = (ep["file"], ep["line"], ep["column"], ep["name"])
        if ep["entrypoint_id"] in entrypoint_ids or identity in identities:
            fail(f"{where}: duplicate entrypoint identity "
                 f"{ep['entrypoint_id']!r} at {identity}")
        entrypoint_ids.add(ep["entrypoint_id"])
        identities.add(identity)
        check_repo_path(ep["file"], f"{where} entrypoint.file")
        if not ep["file"].endswith("_test.go"):
            fail(f"{where}: entrypoint file is not a *_test.go path: "
                 f"{ep['file']!r}")
        files.add(ep["file"])

        if hood["production_reference_count"] != len(
                hood["production_references"]):
            fail(f"{where}: production_reference_count drift: "
                 f"{hood['production_reference_count']} != "
                 f"{len(hood['production_references'])}")
        if hood["run_fuzz_site_count"] != len(hood["run_fuzz_sites"]):
            fail(f"{where}: run_fuzz_site_count drift")
        lf = hood["h06_lifecycle_facts"]
        if lf["site_count"] != len(lf["sites"]):
            fail(f"{where}: h06_lifecycle_facts.site_count drift")
        if lf["subtest_closure_site_count"] != sum(
                1 for s in lf["sites"] if s.get("subtest_closure")):
            fail(f"{where}: h06_lifecycle_facts.subtest_closure_site_count "
                 f"drift")

        for ridx, ref in enumerate(hood["production_references"]):
            rwhere = f"{where} production_references[{ridx}]"
            if set(ref.keys()) != {"reference", "production_declaration",
                                   "source_position_check"}:
                fail(f"{rwhere}: unexpected reference-record key set "
                     f"{sorted(ref.keys())}")
            r = ref["reference"]
            if set(r.keys()) != set(REFERENCE_KEYS):
                fail(f"{rwhere}: unexpected reference key set "
                     f"{sorted(r.keys())}")
            d = ref["production_declaration"]
            if set(d.keys()) != set(DECLARATION_KEYS):
                fail(f"{rwhere}: unexpected declaration key set "
                     f"{sorted(d.keys())}")
            check_repo_path(r["file"], f"{rwhere} reference.file")
            check_repo_path(d["declaration_file"],
                            f"{rwhere} declaration_file")
            if r["file"] != ep["file"]:
                fail(f"{rwhere}: reference file disagreement: reference "
                     f"{r['file']!r} vs entrypoint {ep['file']!r}")
            if r["enclosing_function"] != ep["name"] or \
                    r["enclosing_function_kind"] != ep["kind"]:
                fail(f"{rwhere}: enclosure disagreement: reference names "
                     f"{r['enclosing_function']!r}/"
                     f"{r['enclosing_function_kind']!r} vs entrypoint "
                     f"{ep['name']!r}/{ep['kind']!r}")
            sites += 1
    if sites != TEST_REFERENCE_SITES:
        fail(f"J03 test production reference site total drift: {sites} != "
             f"frozen {TEST_REFERENCE_SITES}")
    if len(files) != DISTINCT_TEST_FILES:
        fail(f"J03 test distinct-file universe drift: {len(files)} != "
             f"frozen {DISTINCT_TEST_FILES}")
    return {
        "neighborhoods": hoods,
        "entrypoint_ids": entrypoint_ids,
        "identities": identities,
        "files": files,
        "sites": sites,
    }


# ---------------------------------------------------------------------------
# Gate: ZSB-J03 helper_reference_neighborhoods.json structure.
# ---------------------------------------------------------------------------


def gate_j03_helper(doc):
    hoods = doc.get("neighborhoods")
    if not isinstance(hoods, list) or not hoods:
        fail("J03 helper input: neighborhoods is not a non-empty list")
    if doc.get("neighborhood_count") != len(hoods):
        fail(f"J03 helper neighborhood_count drift: meta says "
             f"{doc.get('neighborhood_count')}, list has {len(hoods)}")
    if len(hoods) != HELPER_NEIGHBORHOODS_TOTAL:
        fail(f"J03 helper neighborhood total drift: {len(hoods)} != "
             f"frozen {HELPER_NEIGHBORHOODS_TOTAL}")

    identities = set()
    files = set()
    sites = 0
    for idx, hood in enumerate(hoods):
        where = f"J03 helper neighborhoods[{idx}]"
        if set(hood.keys()) != set(HELPER_NEIGHBORHOOD_KEYS):
            fail(f"{where}: unexpected record key set "
                 f"{sorted(hood.keys())}")
        hp = hood["helper"]
        if not HELPER_REQUIRED_KEYS <= set(hp.keys()):
            fail(f"{where}: helper record misses required keys: "
                 f"{sorted(HELPER_REQUIRED_KEYS - set(hp.keys()))}")
        if hp["kind"] != "helper":
            fail(f"{where}: helper kind is {hp['kind']!r}")
        identity = (hp["file"], hp["line"], hp["column"], hp["name"])
        if identity in identities:
            fail(f"{where}: duplicate helper identity {identity}")
        identities.add(identity)
        check_repo_path(hp["file"], f"{where} helper.file")
        if not hp["file"].endswith("_test.go"):
            fail(f"{where}: helper file is not a *_test.go path: "
                 f"{hp['file']!r}")
        files.add(hp["file"])

        if hood["production_reference_count"] != len(
                hood["production_references"]):
            fail(f"{where}: production_reference_count drift: "
                 f"{hood['production_reference_count']} != "
                 f"{len(hood['production_references'])}")
        hf = hood["h06_helper_facts"]
        if hf["site_count"] != len(hf["sites"]):
            fail(f"{where}: h06_helper_facts.site_count drift")
        if hf["subtest_closure_site_count"] != sum(
                1 for s in hf["sites"] if s.get("subtest_closure")):
            fail(f"{where}: h06_helper_facts.subtest_closure_site_count "
                 f"drift")

        for ridx, ref in enumerate(hood["production_references"]):
            rwhere = f"{where} production_references[{ridx}]"
            if set(ref.keys()) != {"reference", "production_declaration",
                                   "source_position_check"}:
                fail(f"{rwhere}: unexpected reference-record key set "
                     f"{sorted(ref.keys())}")
            r = ref["reference"]
            if set(r.keys()) != set(REFERENCE_KEYS):
                fail(f"{rwhere}: unexpected reference key set "
                     f"{sorted(r.keys())}")
            d = ref["production_declaration"]
            if set(d.keys()) != set(DECLARATION_KEYS):
                fail(f"{rwhere}: unexpected declaration key set "
                     f"{sorted(d.keys())}")
            check_repo_path(r["file"], f"{rwhere} reference.file")
            check_repo_path(d["declaration_file"],
                            f"{rwhere} declaration_file")
            if r["file"] != hp["file"]:
                fail(f"{rwhere}: reference file disagreement: reference "
                     f"{r['file']!r} vs helper {hp['file']!r}")
            if r["enclosing_function"] != hp["name"] or \
                    r["enclosing_function_kind"] != "helper":
                fail(f"{rwhere}: enclosure disagreement: reference names "
                     f"{r['enclosing_function']!r}/"
                     f"{r['enclosing_function_kind']!r} vs helper "
                     f"{hp['name']!r}/helper")
            sites += 1
    if sites != HELPER_REFERENCE_SITES:
        fail(f"J03 helper production reference site total drift: {sites} "
             f"!= frozen {HELPER_REFERENCE_SITES}")
    if len(files) != DISTINCT_HELPER_FILES:
        fail(f"J03 helper distinct-file universe drift: {len(files)} != "
             f"frozen {DISTINCT_HELPER_FILES}")
    return {
        "neighborhoods": hoods,
        "identities": identities,
        "files": files,
        "sites": sites,
    }


# ---------------------------------------------------------------------------
# Gate: ZSB-J05 path_history_lineage.json structure.
# ---------------------------------------------------------------------------


def gate_j05(doc):
    paths = doc.get("paths")
    if not isinstance(paths, dict) or not paths:
        fail("J05 input: paths is not a non-empty object")
    counts = doc.get("counts", {})
    if counts.get("union_paths") != len(paths):
        fail(f"J05 counts.union_paths drift: meta says "
             f"{counts.get('union_paths')}, object has {len(paths)} keys")
    if len(paths) != J05_PATHS_TOTAL:
        fail(f"J05 paths universe drift: {len(paths)} != frozen "
             f"{J05_PATHS_TOTAL}")
    for key, rec in paths.items():
        check_repo_path(key, "J05 paths key", require_go=False)
        producers = rec.get("producers")
        if not isinstance(producers, dict):
            fail(f"J05 path {key!r}: producers block is not an object")
        if tuple(sorted(producers.keys())) != J05_PRODUCERS:
            fail(f"J05 path {key!r}: producers key set is "
                 f"{sorted(producers.keys())}")
        for producer_id, block in producers.items():
            if not isinstance(block, dict) or \
                    not isinstance(block.get("present"), bool):
                fail(f"J05 path {key!r}: producer {producer_id} block "
                     f"malformed")
    return {"paths": paths}


# ---------------------------------------------------------------------------
# Gate: every J03-side path (test entrypoint file, helper file, production
# declaration file) exists as a blob at the frozen source base. This is the
# representative frozen-source check inside the build; the deeper per-blob
# identity and sampled token checks live in source-check.sh.
# ---------------------------------------------------------------------------


def gate_source_base(repo, test_info, helper_info, prod_files):
    if not commit_exists(repo, SOURCE_BASE):
        fail(f"frozen source base not present in {repo}: {SOURCE_BASE}")
    union = sorted(test_info["files"] | helper_info["files"] | prod_files)
    if len(union) != TEST_FILE_SCOPE + DISTINCT_PRODUCTION_FILES:
        fail(f"J03-side path universe drift: {len(union)} != "
             f"{TEST_FILE_SCOPE + DISTINCT_PRODUCTION_FILES} "
             f"(expected disjoint test scope and production scope)")
    for path in union:
        p = subprocess.run(["git", "-C", repo, "cat-file", "-e",
                            f"{SOURCE_BASE}:{path}"], capture_output=True)
        if p.returncode != 0:
            fail(f"joined-scope path missing at source base "
                 f"{SOURCE_BASE}: {path}")


# ---------------------------------------------------------------------------
# Build: exact path joins + full accounting.
# ---------------------------------------------------------------------------


def helper_identity(hp):
    return f"{hp['file']}:{hp['line']}:{hp['column']}:{hp['name']}"


def helper_identity_from_tuple(identity):
    file, line, column, name = identity
    return f"{file}:{line}:{column}:{name}"


def build_join(test_info, helper_info, j05_info):
    j05_paths = j05_info["paths"]

    # (a) test neighborhoods -> J05 path records
    test_out = []
    test_unmatched = []
    for hood in test_info["neighborhoods"]:
        ep = hood["entrypoint"]
        record = dict(hood)  # verbatim J03 neighborhood fields
        record["path_history_navigation"] = {
            "category": "test_entrypoint_file",
            "join_rule": JOIN_RULE,
            "path": ep["file"],
        }
        if ep["file"] in j05_paths:
            record["path_history_navigation"]["join_status"] = \
                "joined_exact_j05_path_key"
            record["path_history_navigation"]["j05_path_record"] = \
                j05_paths[ep["file"]]
            test_out.append(record)
        else:
            record["path_history_navigation"]["join_status"] = \
                "unmatched_no_exact_j05_path_key"
            record["path_history_navigation"]["reason"] = \
                UNMATCHED_JOIN_REASON
            test_unmatched.append(record)
    test_out.sort(key=lambda r: (
        r["entrypoint"]["file"], r["entrypoint"]["line"],
        r["entrypoint"]["column"], r["entrypoint"]["name"]))
    test_unmatched.sort(key=lambda r: (
        r["entrypoint"]["file"], r["entrypoint"]["line"],
        r["entrypoint"]["column"], r["entrypoint"]["name"]))

    # (b) helper neighborhoods -> J05 path records
    helper_out = []
    helper_unmatched = []
    for hood in helper_info["neighborhoods"]:
        hp = hood["helper"]
        record = dict(hood)  # verbatim J03 neighborhood fields
        record["path_history_navigation"] = {
            "category": "helper_file",
            "join_rule": JOIN_RULE,
            "path": hp["file"],
        }
        if hp["file"] in j05_paths:
            record["path_history_navigation"]["join_status"] = \
                "joined_exact_j05_path_key"
            record["path_history_navigation"]["j05_path_record"] = \
                j05_paths[hp["file"]]
            helper_out.append(record)
        else:
            record["path_history_navigation"]["join_status"] = \
                "unmatched_no_exact_j05_path_key"
            record["path_history_navigation"]["reason"] = \
                UNMATCHED_JOIN_REASON
            helper_unmatched.append(record)
    helper_out.sort(key=lambda r: (
        r["helper"]["file"], r["helper"]["line"], r["helper"]["column"],
        r["helper"]["name"]))
    helper_unmatched.sort(key=lambda r: (
        r["helper"]["file"], r["helper"]["line"], r["helper"]["column"],
        r["helper"]["name"]))

    # (c) production reference files recorded by the J03 producers
    prod = {}  # path -> attribution
    for source, hoods in (
            ("test", test_info["neighborhoods"]),
            ("helper", helper_info["neighborhoods"])):
        for hood in hoods:
            for ref in hood["production_references"]:
                d = ref["production_declaration"]
                r = ref["reference"]
                path = d["declaration_file"]
                entry = prod.setdefault(path, {
                    "declarations": {},
                    "test_site_count": 0,
                    "helper_site_count": 0,
                    "entrypoint_ids": set(),
                    "helper_identities": set(),
                })
                decl_key = (d["declaration_line"], d["declaration_column"],
                            d["name"], d["kind"], d["receiver"],
                            d["package_path"])
                entry["declarations"].setdefault(decl_key, d)
                entry[f"{source}_site_count"] += 1
                if source == "test":
                    entry["entrypoint_ids"].add(
                        hood["entrypoint"]["entrypoint_id"])
                else:
                    entry["helper_identities"].add(
                        helper_identity(hood["helper"]))

    prod_out = []
    prod_unmatched = []
    for path in sorted(prod):
        entry = prod[path]
        declarations = [entry["declarations"][k] for k in
                        sorted(entry["declarations"])]
        site_count = entry["test_site_count"] + entry["helper_site_count"]
        record = {
            "path": path,
            "path_history_navigation": {
                "category": "production_reference_path",
                "join_rule": JOIN_RULE,
                "path": path,
            },
            "referenced_by": {
                "production_declarations": declarations,
                "production_declaration_count": len(declarations),
                "reference_site_count": site_count,
                "reference_sites_by_source": {},
                "referencing_entrypoint_ids": sorted(
                    entry["entrypoint_ids"]),
                "referencing_helper_identities": sorted(
                    entry["helper_identities"]),
            },
        }
        if entry["test_site_count"]:
            record["referenced_by"]["reference_sites_by_source"][
                TEST_ARTIFACT] = entry["test_site_count"]
        if entry["helper_site_count"]:
            record["referenced_by"]["reference_sites_by_source"][
                HELPER_ARTIFACT] = entry["helper_site_count"]
        if path in j05_paths:
            record["path_history_navigation"]["join_status"] = \
                "joined_exact_j05_path_key"
            record["path_history_navigation"]["j05_path_record"] = \
                j05_paths[path]
            prod_out.append(record)
        else:
            record["path_history_navigation"]["join_status"] = \
                "unmatched_no_exact_j05_path_key"
            record["path_history_navigation"]["reason"] = \
                UNMATCHED_JOIN_REASON
            prod_unmatched.append(record)

    return {
        "test_joined": test_out,
        "test_unmatched": test_unmatched,
        "helper_joined": helper_out,
        "helper_unmatched": helper_unmatched,
        "prod_joined": prod_out,
        "prod_unmatched": prod_unmatched,
    }


# ---------------------------------------------------------------------------
# Accounting: exact partitions, no silent drop, no duplicate attach.
# ---------------------------------------------------------------------------


def gate_accounting(join, test_info, helper_info):
    tj, tu = len(join["test_joined"]), len(join["test_unmatched"])
    if tj + tu != TEST_NEIGHBORHOODS_TOTAL:
        fail(f"test accounting is not an exact partition: joined {tj} + "
             f"unmatched {tu} != total {TEST_NEIGHBORHOODS_TOTAL}")
    hj, hu = len(join["helper_joined"]), len(join["helper_unmatched"])
    if hj + hu != HELPER_NEIGHBORHOODS_TOTAL:
        fail(f"helper accounting is not an exact partition: joined {hj} + "
             f"unmatched {hu} != total {HELPER_NEIGHBORHOODS_TOTAL}")
    pj, pu = len(join["prod_joined"]), len(join["prod_unmatched"])
    if pj + pu != DISTINCT_PRODUCTION_FILES:
        fail(f"production-path accounting is not an exact partition: "
             f"joined {pj} + unmatched {pu} != {DISTINCT_PRODUCTION_FILES}")

    # no duplicate attach and no silent drop: every output identity
    # appears exactly once and the output identity set equals the frozen
    # input identity universe
    out_ids = [r["entrypoint"]["entrypoint_id"]
               for r in join["test_joined"] + join["test_unmatched"]]
    if len(out_ids) != len(set(out_ids)):
        fail("duplicate attach: an entrypoint_id appears more than once")
    if set(out_ids) != test_info["entrypoint_ids"]:
        fail("test identity accounting drift: the output identity set "
             "differs from the frozen input universe")
    out_hp = [helper_identity(r["helper"])
              for r in join["helper_joined"] + join["helper_unmatched"]]
    if len(out_hp) != len(set(out_hp)):
        fail("duplicate attach: a helper identity appears more than once")
    if set(out_hp) != {helper_identity_from_tuple(i)
                       for i in helper_info["identities"]}:
        fail("helper identity accounting drift: the output identity set "
             "differs from the frozen input universe")
    out_paths = [r["path"] for r in join["prod_joined"]]
    if len(out_paths) != len(set(out_paths)):
        fail("duplicate attach: a production path appears more than once")

    # reference-site accounting: every production reference site lands on
    # exactly one production path record, joined or unmatched
    joined_sites = sum(r["referenced_by"]["reference_site_count"]
                       for r in join["prod_joined"])
    unmatched_sites = sum(r["referenced_by"]["reference_site_count"]
                          for r in join["prod_unmatched"])
    total_sites = TEST_REFERENCE_SITES + HELPER_REFERENCE_SITES
    if joined_sites + unmatched_sites != total_sites:
        fail(f"production reference site accounting drift: {joined_sites} "
             f"+ {unmatched_sites} != {total_sites}")
    by_src = {}
    for r in join["prod_joined"] + join["prod_unmatched"]:
        for src, cnt in r["referenced_by"][
                "reference_sites_by_source"].items():
            by_src[src] = by_src.get(src, 0) + cnt
    if by_src.get(TEST_ARTIFACT) != TEST_REFERENCE_SITES or \
            by_src.get(HELPER_ARTIFACT) != HELPER_REFERENCE_SITES:
        fail(f"production reference site source accounting drift: "
             f"{by_src}")

    # verbatim preservation is gated separately (gate_verbatim)
    return {
        "test_joined": tj, "test_unmatched": tu,
        "helper_joined": hj, "helper_unmatched": hu,
        "prod_joined": pj, "prod_unmatched": pu,
        "joined_sites": joined_sites, "unmatched_sites": unmatched_sites,
    }


def gate_verbatim(join, test_doc, helper_doc, j05_doc):
    src_test = {(n["entrypoint"]["entrypoint_id"]): n
                for n in test_doc["neighborhoods"]}
    src_helper = {helper_identity(n["helper"]): n
                  for n in helper_doc["neighborhoods"]}
    for rec in join["test_joined"] + join["test_unmatched"]:
        src = src_test[rec["entrypoint"]["entrypoint_id"]]
        frozen = canonical_dumps(src)
        mine = {k: v for k, v in rec.items()
                if k != "path_history_navigation"}
        if canonical_dumps(mine) != frozen:
            fail(f"verbatim preservation failed for test neighborhood "
                 f"{rec['entrypoint']['entrypoint_id']!r}")
        nav = rec["path_history_navigation"]
        if nav["join_status"] == "joined_exact_j05_path_key":
            if canonical_dumps(nav["j05_path_record"]) != \
                    canonical_dumps(j05_doc["paths"][nav["path"]]):
                fail(f"attached J05 record differs from the frozen bytes "
                     f"for {nav['path']!r}")
    for rec in join["helper_joined"] + join["helper_unmatched"]:
        src = src_helper[helper_identity(rec["helper"])]
        frozen = canonical_dumps(src)
        mine = {k: v for k, v in rec.items()
                if k != "path_history_navigation"}
        if canonical_dumps(mine) != frozen:
            fail(f"verbatim preservation failed for helper neighborhood "
                 f"{helper_identity(rec['helper'])!r}")
        nav = rec["path_history_navigation"]
        if nav["join_status"] == "joined_exact_j05_path_key":
            if canonical_dumps(nav["j05_path_record"]) != \
                    canonical_dumps(j05_doc["paths"][nav["path"]]):
                fail(f"attached J05 record differs from the frozen bytes "
                     f"for {nav['path']!r}")
    for rec in join["prod_joined"]:
        nav = rec["path_history_navigation"]
        if canonical_dumps(nav["j05_path_record"]) != \
                canonical_dumps(j05_doc["paths"][rec["path"]]):
            fail(f"attached J05 record differs from the frozen bytes for "
                 f"{rec['path']!r}")


# ---------------------------------------------------------------------------
# Main.
# ---------------------------------------------------------------------------


def parse_kv(pairs, label):
    out = {}
    for item in pairs or []:
        if "=" not in item:
            fail(f"{label} item is not PATH=VALUE: {item!r}")
        path, value = item.split("=", 1)
        out[path] = value
    return out


def main():
    ap = argparse.ArgumentParser(
        description="ZSB-K06 repository-path history navigation build")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--override", nargs="*",
                    help="PATH=FILE test-only input override")
    ap.add_argument("--repin", nargs="*",
                    help="PATH=SHA256 test-only pin override")
    args = ap.parse_args()
    args.override = parse_kv(args.override, "--override")
    args.repin = parse_kv(args.repin, "--repin")

    docs = load_inputs(args)
    test_doc = docs[TEST_ARTIFACT]
    helper_doc = docs[HELPER_ARTIFACT]
    j05_doc = docs[J05_ARTIFACT]

    test_info = gate_j03_test(test_doc)
    helper_info = gate_j03_helper(helper_doc)
    j05_info = gate_j05(j05_doc)

    test_scope = test_info["files"] | helper_info["files"]
    if len(test_scope) != TEST_FILE_SCOPE:
        fail(f"test *_test.go scope drift: {len(test_scope)} != "
             f"{TEST_FILE_SCOPE}")
    if not all(p.endswith("_test.go") for p in test_scope):
        fail("test scope contains a non-_test.go path")
    prod_files = set()
    for hood in test_info["neighborhoods"] + helper_info["neighborhoods"]:
        for ref in hood["production_references"]:
            prod_files.add(ref["production_declaration"]["declaration_file"])
    if len(prod_files) != DISTINCT_PRODUCTION_FILES:
        fail(f"production declaration file universe drift: "
             f"{len(prod_files)} != frozen {DISTINCT_PRODUCTION_FILES}")
    if prod_files & test_scope:
        fail("production declaration file overlaps the *_test.go scope")

    gate_source_base(args.repo, test_info, helper_info, prod_files)

    join = build_join(test_info, helper_info, j05_info)
    acc = gate_accounting(join, test_info, helper_info)
    gate_verbatim(join, test_doc, helper_doc, j05_doc)

    joined_paths_union = (
        {r["path_history_navigation"]["path"] for r in join["test_joined"]} |
        {r["path_history_navigation"]["path"] for r in join["helper_joined"]} |
        {r["path"] for r in join["prod_joined"]})

    meta = {
        "determinism": DETERMINISM_NOTE,
        "frozen_source_base_commit": SOURCE_BASE,
        "generator": GENERATOR,
        "inputs": [
            {
                "artifact_path": path,
                "artifact_sha256": pin,
                "producer_task_id": task_id,
                "read_from": f"git blob {MAILBOX_BASE}:{path}",
                "role": role,
                "status": "present_hash_verified_strict_parse",
            }
            for path, pin, task_id, role in INPUT_PINS
        ],
        "issue": 583,
        "join_model": (
            "exact byte-equal repository-relative path join only: (a) each "
            "ZSB-J03 test neighborhood joins the ZSB-J05 paths record "
            "keyed by its entrypoint file; (b) each ZSB-J03 helper "
            "neighborhood joins by its helper file; (c) each distinct "
            "production declaration file recorded in the J03 producers' "
            "production_references joins by its declaration_file; "
            "topology, sites, lifecycle facts and the attached ZSB-J05 "
            "history records are preserved verbatim; near-miss paths stay "
            "unmatched with explicit reasons"),
        "mailbox_base_commit": MAILBOX_BASE,
        "navigation_only": NAVIGATION_NOTE,
        "task_id": TASK_ID,
    }

    test_artifact = {
        "meta": meta,
        "navigation_model": (
            "one record per ZSB-J03 test neighborhood: the frozen "
            "neighborhood verbatim (enclosure identity proof, entrypoint, "
            "package identity, run/fuzz topology, H06 lifecycle facts, "
            "production references) plus the exact-path join to the "
            "ZSB-J05 repository path history record; neighborhoods whose "
            "entrypoint file has no byte-equal ZSB-J05 path key stay in "
            "unmatched.json"),
        "neighborhood_count": TEST_NEIGHBORHOODS_TOTAL,
        "joined_count": acc["test_joined"],
        "neighborhoods": join["test_joined"],
    }
    helper_artifact = {
        "meta": meta,
        "navigation_model": (
            "one record per ZSB-J03 helper neighborhood: the frozen "
            "neighborhood verbatim plus the exact-path join to the ZSB-J05 "
            "repository path history record; helper neighborhoods whose "
            "helper file has no byte-equal ZSB-J05 path key stay in "
            "unmatched.json"),
        "neighborhood_count": HELPER_NEIGHBORHOODS_TOTAL,
        "joined_count": acc["helper_joined"],
        "neighborhoods": join["helper_joined"],
    }
    prod_artifact = {
        "meta": meta,
        "navigation_model": (
            "one record per distinct production declaration file recorded "
            "by the ZSB-J03 producers' production_references: the exact-"
            "path join to the ZSB-J05 repository path history record plus "
            "navigation attribution (verbatim declaration identities, "
            "reference-site counts per source artifact, referencing "
            "entrypoint ids and helper identities); paths with no "
            "byte-equal ZSB-J05 path key stay in unmatched.json"),
        "path_count": DISTINCT_PRODUCTION_FILES,
        "joined_count": acc["prod_joined"],
        "paths": join["prod_joined"],
    }
    unmatched_records = []
    for rec in join["test_unmatched"]:
        ep = rec["entrypoint"]
        unmatched_records.append({
            "category": "test_entrypoint_file",
            "path": rec["path_history_navigation"]["path"],
            "reason": UNMATCHED_JOIN_REASON,
            "evidence": {
                "entrypoint_id": ep["entrypoint_id"],
                "file": ep["file"],
                "kind": ep["kind"],
                "line": ep["line"],
                "column": ep["column"],
                "name": ep["name"],
                "producer_records": ep["producer_records"],
            },
        })
    for rec in join["helper_unmatched"]:
        hp = rec["helper"]
        unmatched_records.append({
            "category": "helper_file",
            "path": rec["path_history_navigation"]["path"],
            "reason": UNMATCHED_JOIN_REASON,
            "evidence": {
                "helper_identity": helper_identity(hp),
                "file": hp["file"],
                "kind": hp["kind"],
                "line": hp["line"],
                "column": hp["column"],
                "name": hp["name"],
                "producer_records": hp["producer_records"],
            },
        })
    for rec in join["prod_unmatched"]:
        unmatched_records.append({
            "category": "production_reference_path",
            "path": rec["path"],
            "reason": UNMATCHED_JOIN_REASON,
            "evidence": {
                "production_declaration_count":
                    rec["referenced_by"]["production_declaration_count"],
                "reference_site_count":
                    rec["referenced_by"]["reference_site_count"],
                "reference_sites_by_source":
                    rec["referenced_by"]["reference_sites_by_source"],
            },
        })
    unmatched_records.sort(key=lambda r: (r["category"], r["path"],
                                          json.dumps(r["evidence"],
                                                     sort_keys=True)))
    unmatched_artifact = {
        "meta": meta,
        "unmatched_model": (
            "every ZSB-J03 neighborhood or production reference path with "
            "no byte-equal ZSB-J05 paths key, each with an explicit reason "
            "and its frozen producer evidence; nothing dropped, nothing "
            "guessed, no basename/prefix/case-fold/similarity fallback"),
        "unmatched_count": len(unmatched_records),
        "counts": {
            "test_entrypoint_file": len(join["test_unmatched"]),
            "helper_file": len(join["helper_unmatched"]),
            "production_reference_path": len(join["prod_unmatched"]),
        },
        "unmatched": unmatched_records,
    }

    summary = {
        "meta": meta,
        "counts": {
            "j03_test_neighborhoods": {
                "total": TEST_NEIGHBORHOODS_TOTAL,
                "joined": acc["test_joined"],
                "unmatched": acc["test_unmatched"],
            },
            "j03_test_entrypoint_files": {
                "distinct": len(test_info["files"]),
                "joined": len({r["path_history_navigation"]["path"]
                               for r in join["test_joined"]}),
                "unmatched": len({r["path_history_navigation"]["path"]
                                  for r in join["test_unmatched"]}),
            },
            "j03_helper_neighborhoods": {
                "total": HELPER_NEIGHBORHOODS_TOTAL,
                "joined": acc["helper_joined"],
                "unmatched": acc["helper_unmatched"],
            },
            "j03_helper_files": {
                "distinct": len(helper_info["files"]),
                "joined": len({r["path_history_navigation"]["path"]
                               for r in join["helper_joined"]}),
                "unmatched": len({r["path_history_navigation"]["path"]
                                  for r in join["helper_unmatched"]}),
            },
            "production_reference_paths": {
                "distinct": DISTINCT_PRODUCTION_FILES,
                "joined": acc["prod_joined"],
                "unmatched": acc["prod_unmatched"],
            },
            "production_reference_sites": {
                "total": TEST_REFERENCE_SITES + HELPER_REFERENCE_SITES,
                "from_test_neighborhoods": TEST_REFERENCE_SITES,
                "from_helper_neighborhoods": HELPER_REFERENCE_SITES,
                "on_joined_paths": acc["joined_sites"],
                "on_unmatched_paths": acc["unmatched_sites"],
            },
            "test_file_scope": {
                "distinct_test_go_files": TEST_FILE_SCOPE,
            },
            "j05_paths": {
                "total": J05_PATHS_TOTAL,
                "joined_by_any_category": len(joined_paths_union),
                "never_joined_by_this_task": J05_PATHS_TOTAL -
                                             len(joined_paths_union),
            },
        },
        "inputs": [dict(entry) for entry in meta["inputs"]],
        "checks": {
            "frozen_inputs_present_hash_verified_strict_parse": "pass",
            "j03_test_structure_and_key_universes_rebuilt": "pass",
            "j03_helper_structure_and_key_universes_rebuilt": "pass",
            "j05_structure_and_path_universe_rebuilt": "pass",
            "j03_side_paths_exist_at_frozen_source_base": "pass",
            "joins_exact_partition_no_silent_drop": "pass",
            "no_duplicate_attach": "pass",
            "verbatim_preservation_test_helper_and_j05_records": "pass",
            "outputs_round_trip_strict_parse": "pass",
        },
    }
    # round-trip self-check: every output strict-parses back to the exact
    # object it was serialized from (duplicate-key free, stable)
    outs = {
        "test_path_history.json": test_artifact,
        "helper_path_history.json": helper_artifact,
        "referenced_production_paths.json": prod_artifact,
        "unmatched.json": unmatched_artifact,
        "summary.json": summary,
    }
    for name, obj in outs.items():
        text = canonical_dumps(obj)
        try:
            back = load_strict(text, name)
        except ValueError as exc:
            fail(f"output round-trip failed for {name}: {exc}")
        if canonical_dumps(back) != text:
            fail(f"output round-trip is not byte-stable for {name}")

    os.makedirs(args.out_dir, exist_ok=True)
    for name, obj in outs.items():
        with open(os.path.join(args.out_dir, name), "w",
                  encoding="utf-8", newline="\n") as fh:
            fh.write(canonical_dumps(obj))
    print(f"zsb-k06: wrote {len(outs)} artifacts to {args.out_dir}: "
          f"test {acc['test_joined']}+{acc['test_unmatched']} == "
          f"{TEST_NEIGHBORHOODS_TOTAL}; helper "
          f"{acc['helper_joined']}+{acc['helper_unmatched']} == "
          f"{HELPER_NEIGHBORHOODS_TOTAL}; production paths "
          f"{acc['prod_joined']}+{acc['prod_unmatched']} == "
          f"{DISTINCT_PRODUCTION_FILES}; reference sites "
          f"{acc['joined_sites']}+{acc['unmatched_sites']} == "
          f"{TEST_REFERENCE_SITES + HELPER_REFERENCE_SITES}; "
          f"{len(joined_paths_union)} of {J05_PATHS_TOTAL} J05 paths "
          f"joined")


if __name__ == "__main__":
    main()
