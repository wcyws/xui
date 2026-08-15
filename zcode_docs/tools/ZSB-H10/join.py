#!/usr/bin/env python3
"""ZSB-H10 — Go declaration repository-provenance navigation.

Attaches the exact declaration file paths of the accepted ZSB-G01
declaration lookup to the mechanical file last-touch commit/PR facts of
the accepted ZSB-G09 repository provenance snapshot:

  * ZSB-G01  zcode_docs/artifacts/ZSB-G01/declarations.json  (836 keyed
    declarations + 1 unmatched type declaration, each carrying its exact
    repo-relative declaration file path)
  * ZSB-G09  zcode_docs/artifacts/ZSB-G09/files.json         (348 tracked
    paths with B07 last-touch commit + B08 commit/PR join facts)
  * ZSB-G09  zcode_docs/artifacts/ZSB-G09/commits.json       (220 B08
    first-parent-log commit records with verbatim PR mappings)

Provenance gate (runs BEFORE any output byte is written; any failure
exits 1 with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. If the checkout sits exactly at the mailbox commit, every frozen
     input on disk must hash to its pin (refuses uncommitted tampering).
  3. All three frozen inputs are extracted from the mailbox commit's
     blobs (never a mutable working tree) into a task-private mktemp
     scratch dir (removed on exit); SHA-256 must equal the frozen pins
     and each must parse as JSON.
  4. Structural integrity from the frozen bytes only: G01 canonical-key
     rebuild + count reconciliation; G09 path/sha uniqueness + count
     reconciliation; exact-identity joinability of every hop (a
     files.json record declaring exact_sha_match must have its sha in
     commits.json and a record declaring no_b08_commit_record must not;
     per-commit reverse navigation must agree with the file records);
     identical author/commit dates and subject for every appearance of
     one commit sha across files.json.

Join rules (mechanical; exact stable identities only; no fallbacks):

  * declaration -> file: exact repo-relative path string equality between
    the G01 canonical.position.file and the G09 files.json path. A
    declaration file absent from the G09 snapshot is preserved with the
    explicit unknown `no_g09_file_record` (never inferred).
  * file -> last-touch commit: the ZSB-G09 b07_last_touch block copied
    verbatim (sha, author_date, commit_date, subject).
  * commit -> B08 record/PR: exact 40-hex sha lookup in the G09
    commits.json records; pr/pr_source are copied verbatim (JSON null is
    the producer's explicit unknown). files.json and commits.json must
    agree on pr for every exact-sha join or the run stops.

This bundle is navigation data only: no ownership, freshness, blame,
priority, authorship-responsibility or currentness conclusion is drawn;
nothing is inferred that the producers did not already state.

Determinism: output depends only on the frozen input bytes. JSON with
sorted keys, explicit stable sorts for every array, indent 2, trailing
newline; no timestamps, host paths, environment data or runtime
versions. Two fresh runs are byte-identical.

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

TASK_ID = "ZSB-H10"
GENERATOR = "zcode_docs/tools/ZSB-H10"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base of the ZSB-G01 declaration positions (issue #533 "
    "frozen contract); ZSB-H10 attaches repository provenance facts only and "
    "re-checks nothing about file content"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

EARLIER_F_SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"
CROSS_BASE_FACT = (
    "frozen issue #533 fact (verified live by source-check.sh, never derived "
    "here): %s is an ancestor of %s and their diff touches no production Go "
    "or Web files" % (EARLIER_F_SOURCE_BASE, SOURCE_BASE_COMMIT)
)

INPUT_DECLARATIONS = "zcode_docs/artifacts/ZSB-G01/declarations.json"
INPUT_FILES = "zcode_docs/artifacts/ZSB-G09/files.json"
INPUT_COMMITS = "zcode_docs/artifacts/ZSB-G09/commits.json"
INPUT_PINS = [
    (INPUT_DECLARATIONS,
     "68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2",
     "ZSB-G01"),
    (INPUT_FILES,
     "117f172bc75ce4d47676bb301d856f580e30a2ab348241697f84a02a6495794c",
     "ZSB-G09"),
    (INPUT_COMMITS,
     "612a07fc5262248d19e4bfaef925e78d5ee5620b80edfe2b07a8ce5d2b98652c",
     "ZSB-G09"),
]

SHA_RE = re.compile(r"^[0-9a-f]{40}$")
NO_G09_FILE_RECORD = "no_g09_file_record"
UNKNOWN_NO_G09_FILE_RECORD = "unknown_no_g09_file_record"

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


def is_sha(v):
    return isinstance(v, str) and SHA_RE.fullmatch(v) is not None


# ---------------------------------------------------------------------------
# Gate step 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h10-inputs-")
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
            fail("hash mismatch for %s: got %s, pinned %s" % (path, got, pin))
        extracted[path] = target
    return extracted


# ---------------------------------------------------------------------------
# Gate step 3: structural integrity of all three inputs (frozen bytes only)
# ---------------------------------------------------------------------------

def canonical_key(can):
    pos = can["position"]
    return "%s|%s|%s|%s|%s:%d:%d" % (
        can["package_path"], can["receiver"], can["name"], can["kind"],
        pos["file"], pos["line"], pos["column"],
    )


def check_canonical(can, where):
    for f in ("package_path", "name", "kind"):
        if not isinstance(can.get(f), str) or not can[f]:
            fail("%s: canonical.%s not a non-empty string" % (where, f))
    if not isinstance(can.get("receiver"), str):
        fail("%s: canonical.receiver not a string" % where)
    pos = can.get("position")
    if not isinstance(pos, dict):
        fail("%s: missing canonical.position" % where)
    pf = pos.get("file")
    if not isinstance(pf, str) or not pf:
        fail("%s: bad canonical.position.file" % where)
    if pf.startswith("/") or pf.startswith("./") or ".." in pf.split("/"):
        fail("%s: canonical.position.file is not repo-relative: %r" % (where, pf))
    for f in ("line", "column"):
        if not is_int(pos.get(f)) or pos[f] < 1:
            fail("%s: bad canonical.position.%s" % (where, f))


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
        check_canonical(can, "ZSB-G01 declaration %r" % key)
        if key != canonical_key(can):
            fail("ZSB-G01 declaration key %r does not rebuild from canonical"
                 % key)
        if not isinstance(rec.get("sources"), list) or not rec["sources"]:
            fail("ZSB-G01 declaration %r: bad sources" % key)

    um = doc["unmatched"].get("zsb_f14_types_without_f13_type_record")
    if not isinstance(um, dict) or not isinstance(um.get("items"), list):
        fail("ZSB-G01 malformed: missing unmatched type section")
    if um.get("count") != len(um["items"]):
        fail("ZSB-G01 unmatched count does not reconcile")
    for item in um["items"]:
        can = item.get("canonical")
        if not isinstance(can, dict):
            fail("ZSB-G01 unmatched item: missing canonical")
        check_canonical(can, "ZSB-G01 unmatched item")
        if item.get("canonical_key") != canonical_key(can):
            fail("ZSB-G01 unmatched canonical_key does not rebuild")
        if not isinstance(item.get("sources"), list) or not item["sources"]:
            fail("ZSB-G01 unmatched item: bad sources")
        # A ZSB-G01 unmatched type item is a CROSS-REFERENCE to a declaration
        # that is already keyed standalone from ZSB-F14, never a second
        # record: its canonical key must exist in the keyed declarations.
        if item["canonical_key"] not in doc["declarations"]:
            fail("ZSB-G01 unmatched item %r does not reference a keyed "
                 "declaration" % item["canonical_key"])


def check_g09_files(doc):
    for section in ("files", "meta"):
        if not isinstance(doc.get(section), (dict, list)):
            fail("ZSB-G09 files.json malformed: missing/invalid section %r"
                 % section)
    if doc["meta"].get("task_id") != "ZSB-G09":
        fail("ZSB-G09 files.json malformed: meta.task_id != ZSB-G09")
    if not isinstance(doc["files"], list):
        fail("ZSB-G09 files.json malformed: files is not a list")

    seen_paths = set()
    for rec in doc["files"]:
        path = rec.get("path")
        if not isinstance(path, str) or not path:
            fail("ZSB-G09 files.json: bad path %r" % path)
        if path in seen_paths:
            fail("ZSB-G09 files.json: duplicate path %r" % path)
        seen_paths.add(path)
        lt = rec.get("b07_last_touch")
        if not isinstance(lt, dict):
            fail("ZSB-G09 files.json %r: missing b07_last_touch" % path)
        if not is_sha(lt.get("commit_sha")):
            fail("ZSB-G09 files.json %r: bad last-touch commit_sha" % path)
        for f in ("author_date", "commit_date", "subject"):
            if not isinstance(lt.get(f), str):
                fail("ZSB-G09 files.json %r: bad b07_last_touch.%s" % (path, f))
        join = rec.get("b08_commit_join")
        if not isinstance(join, dict):
            fail("ZSB-G09 files.json %r: missing b08_commit_join" % path)
        if join.get("resolution") not in ("exact_sha_match",
                                          "no_b08_commit_record"):
            fail("ZSB-G09 files.json %r: bad b08 join resolution %r"
                 % (path, join.get("resolution")))
        for f in ("pr_resolution",):
            if not isinstance(join.get(f), str):
                fail("ZSB-G09 files.json %r: bad b08_commit_join.%s" % (path, f))
        if not (join.get("pr") is None or is_int(join.get("pr"))):
            fail("ZSB-G09 files.json %r: bad b08_commit_join.pr" % path)
        if not (join.get("pr_source") is None
                or isinstance(join.get("pr_source"), str)):
            fail("ZSB-G09 files.json %r: bad b08_commit_join.pr_source" % path)

    meta_counts = ((doc["meta"].get("counts") or {}).get("files") or {})
    if meta_counts.get("total") != len(doc["files"]):
        fail("ZSB-G09 files.json meta.counts.files.total does not reconcile")
    return seen_paths


def check_g09_commits(doc):
    for section in ("commits", "meta"):
        if not isinstance(doc.get(section), (dict, list)):
            fail("ZSB-G09 commits.json malformed: missing/invalid section %r"
                 % section)
    if doc["meta"].get("task_id") != "ZSB-G09":
        fail("ZSB-G09 commits.json malformed: meta.task_id != ZSB-G09")
    if not isinstance(doc["commits"], list):
        fail("ZSB-G09 commits.json malformed: commits is not a list")

    seen_shas = set()
    for rec in doc["commits"]:
        sha = rec.get("sha")
        if not is_sha(sha):
            fail("ZSB-G09 commits.json: bad sha %r" % sha)
        if sha in seen_shas:
            fail("ZSB-G09 commits.json: duplicate sha %r" % sha)
        seen_shas.add(sha)
        if not (rec.get("pr") is None or is_int(rec.get("pr"))):
            fail("ZSB-G09 commits.json %r: bad pr" % sha)
        if not (rec.get("pr_source") is None
                or isinstance(rec.get("pr_source"), str)):
            fail("ZSB-G09 commits.json %r: bad pr_source" % sha)
        nav = rec.get("last_touch_navigation")
        if not isinstance(nav, dict):
            fail("ZSB-G09 commits.json %r: missing last_touch_navigation" % sha)
        paths = nav.get("b07_last_touch_paths")
        if not isinstance(paths, list):
            fail("ZSB-G09 commits.json %r: bad b07_last_touch_paths" % sha)
        if nav.get("b07_last_touch_file_count") != len(paths):
            fail("ZSB-G09 commits.json %r: last-touch count disagrees with "
                 "path list" % sha)

    meta_counts = doc["meta"].get("counts") or {}
    if meta_counts.get("b08_commits") != len(doc["commits"]):
        fail("ZSB-G09 commits.json meta.counts.b08_commits does not reconcile")
    return {rec["sha"]: rec for rec in doc["commits"]}


def check_cross_input(g09f, commits_by_sha):
    """Exact-identity joinability of every hop; hard stop on disagreement."""
    sha_facts = {}
    for rec in g09f["files"]:
        lt = rec["b07_last_touch"]
        sha = lt["commit_sha"]
        facts = (lt["author_date"], lt["commit_date"], lt["subject"])
        prev = sha_facts.setdefault(sha, facts)
        if prev != facts:
            fail("ZSB-G09 files.json: sha %s appears with differing "
                 "author/commit dates or subject" % sha)
        join = rec["b08_commit_join"]
        in_commits = sha in commits_by_sha
        if join["resolution"] == "exact_sha_match":
            if not in_commits:
                fail("ZSB-G09 inputs inconsistent: %s reports exact_sha_match "
                     "but commits.json has no record for %s"
                     % (rec["path"], sha))
            crec = commits_by_sha[sha]
            if join["pr"] != crec["pr"]:
                fail("ZSB-G09 inputs inconsistent: pr disagreement for %s "
                     "(files.json %r vs commits.json %r)"
                     % (sha, join["pr"], crec["pr"]))
            if join["pr_source"] != crec["pr_source"]:
                fail("ZSB-G09 inputs inconsistent: pr_source disagreement "
                     "for %s" % sha)
            if crec["subject"] != lt["subject"]:
                fail("ZSB-G09 inputs inconsistent: subject disagreement for %s"
                     % sha)
            if join.get("subject_agrees_with_b07") is not True:
                fail("ZSB-G09 files.json %s: exact_sha_match without subject "
                     "agreement" % rec["path"])
        else:  # no_b08_commit_record
            if in_commits:
                fail("ZSB-G09 inputs inconsistent: %s reports "
                     "no_b08_commit_record but commits.json has %s"
                     % (rec["path"], sha))

    # Reverse navigation agreement: each commit's listed last-touch paths must
    # point back at that commit in files.json.
    for sha, crec in commits_by_sha.items():
        for path in crec["last_touch_navigation"]["b07_last_touch_paths"]:
            frec = g09f_by_path(g09f).get(path)
            if frec is None:
                fail("ZSB-G09 commits.json %s: reverse path %r not in "
                     "files.json" % (sha, path))
            if frec["b07_last_touch"]["commit_sha"] != sha:
                fail("ZSB-G09 commits.json %s: reverse path %r points at a "
                     "different commit" % (sha, path))


_G09F_PATH_INDEX = None


def g09f_by_path(g09f):
    global _G09F_PATH_INDEX
    if _G09F_PATH_INDEX is None:
        _G09F_PATH_INDEX = {rec["path"]: rec for rec in g09f["files"]}
    return _G09F_PATH_INDEX


def reset_indices():
    global _G09F_PATH_INDEX
    _G09F_PATH_INDEX = None


# ---------------------------------------------------------------------------
# Join
# ---------------------------------------------------------------------------

def iter_g01_declaration_records(g01):
    """Every G01 keyed declaration record exactly once (the unmatched type
    section cross-references keyed records and is preserved separately)."""
    for key in sorted(g01["declarations"]):
        yield key, g01["declarations"][key]


def file_provenance(path, files_by_path, commits_by_sha):
    rec = files_by_path.get(path)
    if rec is None:
        return {
            "g09_file_join": NO_G09_FILE_RECORD,
            "file_last_touch": None,
            "b08_commit_join": None,
            "b08_commit_record": None,
            "pr": None,
            "pr_source": None,
            "pr_resolution": UNKNOWN_NO_G09_FILE_RECORD,
            "evidence": (
                "no ZSB-G09 files.json record at exact path %s (the G09 "
                "tracked-tree snapshot does not carry this path); no "
                "last-touch or PR fact is attached and none is inferred"
                % path
            ),
        }
    lt = rec["b07_last_touch"]
    join = rec["b08_commit_join"]
    out = {
        "g09_file_join": "exact_path_match",
        "file_last_touch": {
            "commit_sha": lt["commit_sha"],
            "author_date": lt["author_date"],
            "commit_date": lt["commit_date"],
            "subject": lt["subject"],
        },
        "b08_commit_join": {
            "resolution": join["resolution"],
            "pr": join["pr"],
            "pr_source": join["pr_source"],
            "pr_resolution": join["pr_resolution"],
            "subject_agrees_with_b07": join["subject_agrees_with_b07"],
        },
        "b08_commit_record": None,
        "pr": None,
        "pr_source": None,
        "pr_resolution": join["pr_resolution"],
    }
    if join["resolution"] == "exact_sha_match":
        crec = commits_by_sha[lt["commit_sha"]]
        out["b08_commit_record"] = {
            "sha": crec["sha"],
            "short": crec["short"],
            "date": crec["date"],
            "subject": crec["subject"],
            "merge": crec["merge"],
            "parent_count": crec["parent_count"],
            "parents": list(crec["parents"]),
            "pr": crec["pr"],
            "pr_source": crec["pr_source"],
        }
        out["pr"] = crec["pr"]
        out["pr_source"] = crec["pr_source"]
    return out


def build(g01, g09f, g09c):
    files_by_path = g09f_by_path(g09f)
    commits_by_sha = {rec["sha"]: rec for rec in g09c["commits"]}

    declarations = {}
    decl_files = {}     # path -> {"count": n, "keys": [...]}
    for key, rec in iter_g01_declaration_records(g01):
        path = rec["canonical"]["position"]["file"]
        entry = {}
        for f in ("canonical", "sources", "record_keys", "classifications",
                  "navigation"):
            if f in rec:
                entry[f] = rec[f]
        entry["provenance"] = dict(
            file_provenance(path, files_by_path, commits_by_sha),
            file=path,
        )
        if key in declarations:
            fail("duplicate declaration key after G01 re-keying: %r" % key)
        declarations[key] = entry
        slot = decl_files.setdefault(path, {"count": 0, "keys": []})
        slot["count"] += 1
        slot["keys"].append(key)

    for slot in decl_files.values():
        slot["keys"].sort()

    # Commit-side navigation: every distinct last-touch commit of a
    # declaration-bearing file that the G09 snapshot tracks.
    commit_nav = {}
    for path in sorted(decl_files):
        rec = files_by_path.get(path)
        if rec is None:
            continue
        sha = rec["b07_last_touch"]["commit_sha"]
        slot = commit_nav.setdefault(sha, {"files": [], "declaration_count": 0})
        slot["files"].append(path)
        slot["declaration_count"] += decl_files[path]["count"]

    commits_out = []
    for sha in sorted(commit_nav):
        slot = commit_nav[sha]
        sample = files_by_path[slot["files"][0]]["b07_last_touch"]
        crec = commits_by_sha.get(sha)
        if crec is None:
            pr_resolution = "unknown_no_b08_commit_record"
        else:
            pr_resolution = (
                "resolved_via_b08_commit" if crec["pr"] is not None
                else "unknown_b08_commit_record_pr_null"
            )
        commits_out.append({
            "commit_sha": sha,
            "g09_b08_log_membership": crec is not None,
            "last_touch_facts": {
                "author_date": sample["author_date"],
                "commit_date": sample["commit_date"],
                "subject": sample["subject"],
                "source": "verbatim ZSB-G09 files.json b07_last_touch (identical for every path last touched by this commit; enforced)",
            },
            "b08_record": None if crec is None else {
                "sha": crec["sha"],
                "short": crec["short"],
                "date": crec["date"],
                "subject": crec["subject"],
                "merge": crec["merge"],
                "parent_count": crec["parent_count"],
                "parents": list(crec["parents"]),
                "pr": crec["pr"],
                "pr_source": crec["pr_source"],
                "pr_to_commits_cross_check": crec["pr_to_commits_cross_check"],
            },
            "pr": None if crec is None else crec["pr"],
            "pr_source": None if crec is None else crec["pr_source"],
            "pr_resolution": pr_resolution,
            "declaration_file_count": len(slot["files"]),
            "declaration_files": slot["files"],
            "declaration_count": slot["declaration_count"],
        })

    # Reverse-count invariant: every joined declaration-bearing file appears
    # under exactly one commit record.
    joined_files = sum(c["declaration_file_count"] for c in commits_out)
    expected_joined = sum(
        1 for p in decl_files
        if files_by_path.get(p) is not None
    )
    if joined_files != expected_joined:
        fail("file->commit vs commit->file reverse counts disagree: %d vs %d"
             % (joined_files, expected_joined))
    listed = [f for c in commits_out for f in c["declaration_files"]]
    if len(listed) != len(set(listed)):
        fail("a declaration file appears under two last-touch commits")

    # Unmatched / preserved records.
    decl_files_without_g09 = sorted(
        p for p in decl_files if files_by_path.get(p) is None
    )
    decls_without_g09 = sorted(
        (key, entry["provenance"]["file"])
        for key, entry in declarations.items()
        if entry["provenance"]["g09_file_join"] == NO_G09_FILE_RECORD
    )
    g09_paths_without_decls = sorted(
        rec["path"] for rec in g09f["files"]
        if rec["path"] not in decl_files
    )
    never_touch = [
        {
            "sha": crec["sha"],
            "short": crec["short"],
            "subject": crec["subject"],
            "pr": crec["pr"],
            "pr_source": crec["pr_source"],
        }
        for crec in sorted(g09c["commits"], key=lambda c: c["sha"])
        if crec["sha"] not in commit_nav
    ]
    absent_from_b08 = [
        {
            "commit_sha": c["commit_sha"],
            "author_date": c["last_touch_facts"]["author_date"],
            "commit_date": c["last_touch_facts"]["commit_date"],
            "subject": c["last_touch_facts"]["subject"],
            "declaration_file_count": c["declaration_file_count"],
            "declaration_files": c["declaration_files"],
        }
        for c in commits_out if not c["g09_b08_log_membership"]
    ]

    return {
        "declarations": declarations,
        "decl_files": decl_files,
        "commits": commits_out,
        "unmatched": {
            "declaration_files_without_g09_file_record": {
                "count": len(decl_files_without_g09),
                "records": [
                    {
                        "path": p,
                        "declaration_count": decl_files[p]["count"],
                        "declaration_keys": decl_files[p]["keys"],
                        "evidence": (
                            "no ZSB-G09 files.json record at exact path %s; "
                            "every declaration in this file is preserved with "
                            "the explicit unknown %s"
                            % (p, UNKNOWN_NO_G09_FILE_RECORD)
                        ),
                    }
                    for p in decl_files_without_g09
                ],
            },
            "declarations_without_g09_file_record": {
                "count": len(decls_without_g09),
                "items": [
                    {"canonical_key": key, "file": path}
                    for key, path in decls_without_g09
                ],
            },
            "g09_tracked_files_without_declarations": {
                "count": len(g09_paths_without_decls),
                "go_file_count": sum(
                    1 for p in g09_paths_without_decls if p.endswith(".go")
                ),
                "paths": g09_paths_without_decls,
                "evidence": (
                    "ZSB-G09 tracked paths carrying no ZSB-G01 declaration "
                    "record (no test/doc-only Go file or non-Go path carries "
                    "one); preserved explicitly, never judged"
                ),
            },
            "declaration_last_touch_commits_absent_from_g09_b08_log": {
                "count": len(absent_from_b08),
                "records": absent_from_b08,
            },
            "b08_commits_never_a_declaration_file_last_touch": {
                "count": len(never_touch),
                "records": never_touch,
            },
        },
    }


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def input_meta(g01, g09f, g09c):
    g01m = g01["meta"]
    g09m = g09f["meta"]
    b08 = g09m["inputs"]["zsb_b08_commit_pr_map"]
    b07 = g09m["inputs"]["zsb_b07_file_last_touch"]
    b01 = g09m["inputs"]["zsb_b01_tracked_tree_manifest"]
    producer = {
        "generator": g09m["generator"],
        "source_base_commit": g09m["source_base_commit"],
        "mailbox_base_commit": g09m["mailbox_base_commit"],
        "producer_snapshot_anchor": b07["declared_source_base"],
        "producer_snapshot_note": (
            "ZSB-G09 navigated the B01/B07/B08 snapshots anchored at %s; "
            "ZSB-H10 copies those facts verbatim and re-anchors nothing"
            % b07["declared_source_base"]
        ),
        "b01_rows": b01["row_count"],
        "b07_rows": b07["row_count"],
        "b08_commits": b08["commit_count"],
        "unknown_pr_representation": b08["unknown_pr_representation"],
    }
    return [
        {
            "task_id": "ZSB-G01",
            "artifact_path": INPUT_DECLARATIONS,
            "artifact_sha256": INPUT_PINS[0][1],
            "producer_generator": g01m["generator"],
            "producer_source_base_commit": g01m["source_base_commit"],
            "producer_mailbox_base_commit": g01m["mailbox_base_commit"],
        },
        {
            "task_id": "ZSB-G09",
            "artifact_path": INPUT_FILES,
            "artifact_sha256": INPUT_PINS[1][1],
            "producer": producer,
        },
        {
            "task_id": "ZSB-G09",
            "artifact_path": INPUT_COMMITS,
            "artifact_sha256": INPUT_PINS[2][1],
            "producer": producer,
        },
    ]


def common_meta(g01, g09f, g09c):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "role": (
            "read-only declaration repository-provenance navigator joining "
            "the accepted ZSB-G01 declaration lookup with the accepted "
            "ZSB-G09 file last-touch commit/PR snapshot; exact-identity "
            "joins only; no ownership, freshness, blame or priority judgment"
        ),
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_commit_role": SOURCE_BASE_ROLE,
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "runtime": "python3 stdlib only (pure join; no Go compilation)",
        "determinism": (
            "output depends only on the frozen input bytes: JSON with all "
            "object keys sorted, arrays sorted by exact identity keys "
            "(canonical key, repo-relative path or commit sha), indent 2, "
            "trailing newline; no timestamps, host paths, environment data "
            "or runtime versions; two fresh runs are byte-identical"
        ),
        "scope_note": (
            "navigation data only; this bundle attaches mechanical "
            "last-touch commit/PR facts to exact declaration file paths and "
            "adds no correctness, completion, coverage, ownership, blame, "
            "freshness or priority conclusion"
        ),
        "cross_base_fact": CROSS_BASE_FACT,
        "inputs": input_meta(g01, g09f, g09c),
        "join_models": {
            "declaration_file_join": (
                "exact repo-relative path string equality between "
                "ZSB-G01 canonical.position.file and ZSB-G09 files.json "
                "path; a declaration file absent from the G09 snapshot is "
                "preserved with the explicit unknown %s and never inferred"
                % NO_G09_FILE_RECORD
            ),
            "file_commit_join": (
                "the ZSB-G09 b07_last_touch block is copied verbatim; the "
                "producer's method was %s" % (
                    g09f["meta"]["inputs"]["zsb_b07_file_last_touch"][
                        "declared_method"
                    ]
                )
            ),
            "commit_pr_join": (
                "exact 40-hex commit sha lookup in ZSB-G09 commits.json; "
                "pr/pr_source are copied verbatim (JSON null is the "
                "producer's explicit unknown); files.json and commits.json "
                "must agree on pr, pr_source and subject for every "
                "exact-sha join or the run stops"
            ),
            "guessed_joins": "none",
        },
        "judgment_prohibition": (
            "no ownership, authorship-responsibility, staleness, freshness, "
            "blame or priority claim is made; last-touch facts are "
            "mechanical git-log facts frozen by the producers and are not "
            "interpreted"
        ),
    }


def emit(out_dir, g01, g09f, g09c, built):
    os.makedirs(out_dir, exist_ok=True)
    declarations = built["declarations"]
    decl_files = built["decl_files"]
    commits_out = built["commits"]
    unmatched = built["unmatched"]
    meta = common_meta(g01, g09f, g09c)

    files_by_path = g09f_by_path(g09f)

    decl_by_join = {"exact_path_match": 0, NO_G09_FILE_RECORD: 0}
    decl_by_pr_resolution = {}
    for entry in declarations.values():
        prov = entry["provenance"]
        decl_by_join[prov["g09_file_join"]] += 1
        decl_by_pr_resolution[prov["pr_resolution"]] = (
            decl_by_pr_resolution.get(prov["pr_resolution"], 0) + 1
        )

    joined_files = [p for p in decl_files if files_by_path.get(p) is not None]
    absent_files = [p for p in decl_files if files_by_path.get(p) is None]

    provenance_doc = {
        "meta": meta,
        "counts": {
            "declarations_carried": len(declarations),
            "by_declaration_file_join": dict(sorted(decl_by_join.items())),
            "by_pr_resolution": dict(sorted(decl_by_pr_resolution.items())),
            "distinct_declaration_files": len(decl_files),
            "g01_unmatched_type_cross_references": {
                "count": len(
                    g01["unmatched"]["zsb_f14_types_without_f13_type_record"][
                        "items"
                    ]
                ),
                "note": (
                    "each ZSB-G01 unmatched type item cross-references a "
                    "declaration already keyed in this lookup (verified by "
                    "the gate); it is preserved verbatim below, never "
                    "double-counted"
                ),
            },
            "g01_classifications_preserved_counts": {
                "zsb_f13_init_callers": len(
                    g01["classifications"]["zsb_f13_init_callers"]["items"]
                ),
                "zsb_f14_signature_nodes": (
                    g01["classifications"]["zsb_f14_signature_nodes"][
                        "func_count"
                    ]
                    + g01["classifications"]["zsb_f14_signature_nodes"][
                        "method_count"
                    ]
                ),
                "zsb_f14_anonymous_structs": g01["classifications"][
                    "zsb_f14_anonymous_structs"
                ]["count"],
                "note": (
                    "non-declaration G01 classification records carry no "
                    "declaration position and are never keyed; accounted "
                    "here so no G01 input record is silently dropped"
                ),
            },
        },
        "declarations": dict(sorted(declarations.items())),
        "unmatched_g01_cross_references": {
            "count": len(
                g01["unmatched"]["zsb_f14_types_without_f13_type_record"][
                    "items"
                ]
            ),
            "items": sorted(
                g01["unmatched"]["zsb_f14_types_without_f13_type_record"][
                    "items"
                ],
                key=lambda i: i["canonical_key"],
            ),
        },
    }

    commits_doc = {
        "meta": meta,
        "counts": {
            "distinct_last_touch_commits_of_declaration_files": len(commits_out),
            "with_g09_b08_record": sum(
                1 for c in commits_out if c["g09_b08_log_membership"]
            ),
            "absent_from_g09_b08_log": sum(
                1 for c in commits_out if not c["g09_b08_log_membership"]
            ),
            "g09_b08_commits_total": len(g09c["commits"]),
            "g09_b08_commits_never_a_declaration_file_last_touch": len(
                unmatched["b08_commits_never_a_declaration_file_last_touch"][
                    "records"
                ]
            ),
            "pr_resolved_via_b08_commit": sum(
                1 for c in commits_out if c["pr"] is not None
            ),
            "declaration_files_covered_by_commit_records": sum(
                c["declaration_file_count"] for c in commits_out
            ),
        },
        "commits": commits_out,
    }

    unmatched_doc = {
        "meta": meta,
        "unmatched": unmatched,
    }

    reverse_ok = (
        sum(c["declaration_file_count"] for c in commits_out)
        == len(joined_files)
    )
    summary = {
        "meta": meta,
        "counts": {
            "zsb_g01": {
                "keyed_declarations": len(g01["declarations"]),
                "unmatched_type_cross_references": len(
                    g01["unmatched"]["zsb_f14_types_without_f13_type_record"][
                        "items"
                    ]
                ),
                "declaration_records_carried": len(declarations),
                "dropped_declaration_records": 0,
            },
            "declaration_file_join": {
                "distinct_declaration_files": len(decl_files),
                "matched_to_g09_file_record": len(joined_files),
                "without_g09_file_record": len(absent_files),
            },
            "declarations_by_join": dict(sorted(decl_by_join.items())),
            "declarations_by_pr_resolution": dict(
                sorted(decl_by_pr_resolution.items())
            ),
            "g09_files": {
                "total": len(g09f["files"]),
                "with_declarations": len(joined_files),
                "without_declarations": len(
                    unmatched["g09_tracked_files_without_declarations"]["paths"]
                ),
                "without_declarations_go_files": unmatched[
                    "g09_tracked_files_without_declarations"
                ]["go_file_count"],
            },
            "commit_join": {
                "distinct_last_touch_commits": len(commits_out),
                "with_g09_b08_record": sum(
                    1 for c in commits_out if c["g09_b08_log_membership"]
                ),
                "absent_from_g09_b08_log": sum(
                    1 for c in commits_out if not c["g09_b08_log_membership"]
                ),
                "g09_b08_commits_total": len(g09c["commits"]),
                "g09_b08_commits_never_a_declaration_file_last_touch": len(
                    unmatched["b08_commits_never_a_declaration_file_last_touch"][
                        "records"
                    ]
                ),
            },
            "pr_resolution": {
                "declarations_with_resolved_pr": sum(
                    1 for e in declarations.values()
                    if e["provenance"]["pr"] is not None
                ),
            },
        },
        "verified_facts": {
            "every_g01_declaration_record_carried_exactly_once": (
                len(declarations) == len(g01["declarations"])
            ),
            "every_g01_unmatched_cross_reference_resolves": all(
                item["canonical_key"] in declarations
                for item in g01["unmatched"][
                    "zsb_f14_types_without_f13_type_record"
                ]["items"]
            ),
            "every_g01_declaration_file_accounted": (
                len(joined_files) + len(absent_files) == len(decl_files)
            ),
            "every_g09_file_accounted": (
                len(joined_files)
                + len(unmatched["g09_tracked_files_without_declarations"][
                    "paths"])
                == len(g09f["files"])
            ),
            "file_to_commit_vs_commit_to_file_reverse_counts_agree": reverse_ok,
            "exact_sha_pr_agreement_files_json_vs_commits_json": {
                "checked_joins": sum(
                    1 for rec in g09f["files"]
                    if rec["b08_commit_join"]["resolution"]
                    == "exact_sha_match"
                ),
                "disagreements": 0,
                "note": (
                    "enforced invariant over ALL ZSB-G09 exact-sha joins, not "
                    "only declaration files; the run stops on any "
                    "disagreement"
                ),
            },
            "guessed_joins": 0,
        },
    }

    payloads = (
        ("declarations_provenance.json", provenance_doc),
        ("commits.json", commits_doc),
        ("unmatched.json", unmatched_doc),
        ("summary.json", summary),
    )
    for name, payload in payloads:
        target = os.path.join(out_dir, name)
        tmp_target = target + ".tmp-zsb-h10"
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
    docs = {}
    for path in (INPUT_DECLARATIONS, INPUT_FILES, INPUT_COMMITS):
        with open(extracted[path], "r", encoding="utf-8") as fh:
            try:
                docs[path] = json.load(fh)
            except json.JSONDecodeError as exc:
                fail("%s is not valid JSON: %s" % (path, exc))

    g01 = docs[INPUT_DECLARATIONS]
    g09f = docs[INPUT_FILES]
    g09c = docs[INPUT_COMMITS]

    check_g01(g01)
    check_g09_files(g09f)
    reset_indices()
    commits_by_sha = check_g09_commits(g09c)
    check_cross_input(g09f, commits_by_sha)

    built = build(g01, g09f, g09c)
    emit(args.out_dir, g01, g09f, g09c, built)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-h10: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
