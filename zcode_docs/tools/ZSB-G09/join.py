#!/usr/bin/env python3
"""ZSB-G09 — Repository provenance navigation (pure read-only join).

Joins the three accepted upstream artifact snapshots, read as git blobs AT
THE FROZEN MAILBOX BASE (never from the mutable working tree):

  - ZSB-B01 zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv
      full recursive tracked-tree snapshot: one row per tracked path with
      mode / type / object_sha / size (git ls-tree -r -l), sorted by path
  - ZSB-B07 zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv
      per-path last-touch provenance: the single most recent commit
      (git log -1, anchored at the producer's declared source base) that
      touched each tracked path
  - ZSB-B08 zcode_docs/artifacts/ZSB-B08/commit_pr_map.json
      first-parent commit -> PR map anchored at the same commit,
      newest-first; pr/pr_source are JSON null when the producer could not
      parse a PR from the frozen subject (explicit unknown)
  - ZSB-B08 zcode_docs/artifacts/ZSB-B08/pr_to_commits.json
      reverse PR -> commit-list index over the same log
  - ZSB-B08 zcode_docs/artifacts/ZSB-B08/verification.json
      the producer's own artifact verification flags (preserved verbatim)

and emits a read-only provenance navigator: files.json (per tracked path:
tree facts + last-touch + exact-sha PR resolution), commits.json (per commit
of the B08 log: verbatim record + PR cross-check + reverse file navigation),
unmatched.json (every absent mapping, explicit) and summary.json (counts +
reconciliation proofs).

Join keys are EXACT stable identities only:
  - path        : exact repo-relative path string (B01 <-> B07)
  - commit sha  : exact 40-hex git object name (B07 <-> B08)
  - PR number   : exact integer (commit_pr_map <-> pr_to_commits, cross-check)
No name similarity, no date-based inference, no guessed joins.  This tool
performs NO new source analysis and makes NO ownership or currentness
judgment: the producers' snapshots are frozen facts anchored where their
artifacts declare; the G09 source base is recorded verbatim and never
compared against them for currency.

Provenance gate (every check runs BEFORE any output file or directory
exists; any failure exits 1 having written nothing):

  1.  -source is inside a git work tree;
  2.  git rev-parse HEAD of -source exactly equals -mailbox-base;
  3.  git status --porcelain of -source is empty;
  4.  all five input artifacts exist as blobs at -mailbox-base;
  5.  SHA-256 of each blob equals the frozen constant declared by Issue #512;
  6.  every input parses and satisfies its producer's structure:
        B01: exact header row, 5 tab-separated fields per row, unique paths,
             rows in path byte order;
        B07: leading '#'-comment block declaring source_base / generator /
             method / columns, 5 fields per data row, unique paths, declared
             path_count and distinct_last_touch_commits equal the actual
             values;
        B08 commit_pr_map: list of records with the full field set, unique
             40-hex shas, short == sha[:12], len(parents) == parent_count,
             merge == (parent_count == 2), dates non-increasing (producer's
             newest-first order);
        B08 pr_to_commits: object keyed by digit-string PR numbers, entries
             with short == sha[:12], no duplicate sha under one PR;
        B08 verification: object with json_parse_pass and
             path_allowlist_pass both true;
  7.  cross-input exact-identity checks:
        commit_pr_map[0].sha (the log anchor) == B07's declared source_base;
        B01's manifest is byte-for-byte reconstructed by git ls-tree -r -l
        at that anchor inside -source's object store (proves the B01/B07
        snapshots cover the same frozen tree; no base guessing);
        every pr_to_commits sha exists in commit_pr_map and each entry
        appears exactly under the PR that commit_pr_map declares for it,
        with identical date and short; per-PR commit counts and PR key sets
        agree between the two B08 maps;
  8.  the in-memory build must satisfy the reconciliation invariants
      (every B01 path and B07 row accounted exactly once; file->commit and
      commit->file reverse totals equal; B07/B08 subjects identical for
      every exact-sha match) or the run stops before writing.

Usage:
  python3 join.py -source <clean-checkout-at-mailbox-base> \
                  -mailbox-base <full-sha> \
                  -source-base <full-sha> \
                  -out <output-dir>
"""
import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

TASK_ID = "ZSB-G09"
GENERATOR = "zcode_docs/tools/ZSB-G09"

MAILBOX_BASE = "ca797b86661a501ec52a2206d69280186d3ec42c"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

B01_PATH = "zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv"
B07_PATH = "zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv"
B08_CPM_PATH = "zcode_docs/artifacts/ZSB-B08/commit_pr_map.json"
B08_P2C_PATH = "zcode_docs/artifacts/ZSB-B08/pr_to_commits.json"
B08_VER_PATH = "zcode_docs/artifacts/ZSB-B08/verification.json"

# Frozen input SHA-256 constants declared by Issue #512.
EXPECTED_SHA256 = {
    B01_PATH: "c1400c53e1267294adcb6ec4331fecef6d9fa367334cee326e09d99172a249e5",
    B07_PATH: "da7835b6dde31be89fe15a6d9eb8de8c9f665168250755ed9e466826550ad6b3",
    B08_CPM_PATH: "550fe2bf527ee36832ebb40f9adf695cbf559109285be829d5457bd46140f44c",
    B08_P2C_PATH: "66d8e9b2d3511ef0dfe3929fb834a7c95cb05a9a62d9c3c7d333cfc55d00b782",
    B08_VER_PATH: "511f653eaa894600d2f3761f4edd64ba436437faf38c7b628159e82306daeee3",
}

B01_HEADER = ["mode", "type", "object_sha", "size", "path"]
B07_COLUMNS = ["path", "commit_sha", "author_date", "commit_date", "subject"]
SHA_RE = re.compile(r"^[0-9a-f]{40}$")


def die(msg):
    sys.stderr.write("ZSB-G09 ERROR: %s\n" % msg)
    sys.exit(1)


def git(source, *args):
    proc = subprocess.run(
        ["git", "-C", source] + list(args),
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    if proc.returncode != 0:
        die(
            "git %s failed: %s"
            % (" ".join(args[:2]), proc.stderr.decode("utf-8", "replace").strip())
        )
    return proc.stdout


def git_try(source, *args):
    proc = subprocess.run(
        ["git", "-C", source] + list(args),
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    return proc.returncode, proc.stdout, proc.stderr


def is_sha(s):
    return isinstance(s, str) and bool(SHA_RE.match(s))


# ---------------------------------------------------------------------------
# Input parsing (structure-validated; producer semantics preserved verbatim)
# ---------------------------------------------------------------------------

def parse_b01(raw):
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError as exc:
        die("input %s is not valid UTF-8: %s" % (B01_PATH, exc))
    lines = text.split("\n")
    if lines and lines[-1] == "":
        lines = lines[:-1]
    if not lines:
        die("input %s is empty" % B01_PATH)
    if lines[0].split("\t") != B01_HEADER:
        die("input %s has an unexpected header row: %r" % (B01_PATH, lines[0]))
    rows = []
    for n, line in enumerate(lines[1:], start=2):
        fields = line.split("\t")
        if len(fields) != len(B01_HEADER):
            die(
                "input %s line %d has %d fields, expected %d"
                % (B01_PATH, n, len(fields), len(B01_HEADER))
            )
        rows.append(dict(zip(B01_HEADER, fields)))
    for r in rows:
        if not is_sha(r["object_sha"]):
            die("input %s has a malformed object_sha: %r" % (B01_PATH, r["object_sha"]))
        if not r["mode"].isdigit() or r["type"] == "":
            die("input %s has a malformed mode/type row: %r" % (B01_PATH, r))
    paths = [r["path"] for r in rows]
    check_unique(paths, B01_PATH, "path")
    if paths != byte_sorted(paths):
        die("input %s rows are not in path byte order" % B01_PATH)
    return rows


def parse_b07(raw):
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError as exc:
        die("input %s is not valid UTF-8: %s" % (B07_PATH, exc))
    meta = {}
    columns = None
    data_lines = []
    for n, line in enumerate(text.split("\n"), start=1):
        if line == "" :
            continue
        if line.startswith("#"):
            body = line[1:]
            if body.startswith(" "):
                body = body[1:]
            if body.startswith("columns="):
                columns = body[len("columns="):].split("\t")
            elif "=" in body:
                key, _, value = body.partition("=")
                meta[key] = value
            continue
        data_lines.append((n, line))
    for key in ("source_base", "generator", "method"):
        if key not in meta:
            die("input %s comment header is missing %s=" % (B07_PATH, key))
    if columns != B07_COLUMNS:
        die(
            "input %s declares unexpected columns: %r (expected %r)"
            % (B07_PATH, columns, B07_COLUMNS)
        )
    if not is_sha(meta["source_base"]):
        die("input %s declares a malformed source_base: %r"
            % (B07_PATH, meta["source_base"]))
    rows = []
    for n, line in data_lines:
        fields = line.split("\t")
        if len(fields) != len(B07_COLUMNS):
            die(
                "input %s line %d has %d fields, expected %d"
                % (B07_PATH, n, len(fields), len(B07_COLUMNS))
            )
        rows.append(dict(zip(B07_COLUMNS, fields)))
    for r in rows:
        if not is_sha(r["commit_sha"]):
            die("input %s has a malformed commit_sha: %r" % (B07_PATH, r["commit_sha"]))
        if r["path"] == "" or r["subject"] == "":
            die("input %s has an empty path/subject row: %r" % (B07_PATH, r))
    check_unique([r["path"] for r in rows], B07_PATH, "path")
    declared_paths = meta.get("path_count")
    if declared_paths is None or not declared_paths.isdigit() \
            or int(declared_paths) != len(rows):
        die(
            "input %s declares path_count=%r but carries %d data rows"
            % (B07_PATH, declared_paths, len(rows))
        )
    distinct = len({r["commit_sha"] for r in rows})
    declared_distinct = meta.get("distinct_last_touch_commits")
    if declared_distinct is None or not declared_distinct.isdigit() \
            or int(declared_distinct) != distinct:
        die(
            "input %s declares distinct_last_touch_commits=%r but has %d distinct shas"
            % (B07_PATH, declared_distinct, distinct)
        )
    return rows, meta


CPM_FIELDS = {
    "date", "merge", "parent_count", "parents", "pr", "pr_source",
    "sha", "short", "subject",
}


def parse_json(path, raw):
    try:
        return json.loads(raw.decode("utf-8"))
    except (UnicodeDecodeError, json.JSONDecodeError) as exc:
        die("input %s at mailbox base is malformed JSON: %s" % (path, exc))


def parse_cpm(doc):
    if not isinstance(doc, list) or not doc:
        die("input %s is not a non-empty JSON array" % B08_CPM_PATH)
    seen = set()
    prev_date = None
    for i, rec in enumerate(doc):
        if not isinstance(rec, dict) or set(rec.keys()) != CPM_FIELDS:
            die("input %s record #%d has an unexpected field set" % (B08_CPM_PATH, i))
        if not is_sha(rec["sha"]):
            die("input %s record #%d has a malformed sha" % (B08_CPM_PATH, i))
        if rec["sha"] in seen:
            die("input %s repeats sha %s" % (B08_CPM_PATH, rec["sha"]))
        seen.add(rec["sha"])
        if rec["short"] != rec["sha"][:12]:
            die("input %s record #%d short != sha[:12]" % (B08_CPM_PATH, i))
        if not isinstance(rec["parents"], list) \
                or len(rec["parents"]) != rec["parent_count"]:
            die("input %s record #%d parents/parent_count disagree" % (B08_CPM_PATH, i))
        if any(not is_sha(p) for p in rec["parents"]):
            die("input %s record #%d has a malformed parent sha" % (B08_CPM_PATH, i))
        if rec["merge"] != (rec["parent_count"] == 2):
            die("input %s record #%d merge/parent_count disagree" % (B08_CPM_PATH, i))
        if rec["pr"] is not None and not (isinstance(rec["pr"], int)
                                          and not isinstance(rec["pr"], bool)):
            die("input %s record #%d has a non-integer pr" % (B08_CPM_PATH, i))
        if rec["pr"] is None and rec["pr_source"] is not None:
            die("input %s record #%d has pr=null with non-null pr_source"
                % (B08_CPM_PATH, i))
        if rec["pr"] is not None and rec["pr_source"] is None:
            die("input %s record #%d has a pr with null pr_source"
                % (B08_CPM_PATH, i))
        if not isinstance(rec["date"], str) or not isinstance(rec["subject"], str):
            die("input %s record #%d has a malformed date/subject" % (B08_CPM_PATH, i))
        if prev_date is not None and rec["date"] > prev_date:
            die(
                "input %s is not in the producer's newest-first order at record #%d"
                % (B08_CPM_PATH, i)
            )
        prev_date = rec["date"]
    return doc


def parse_p2c(doc):
    if not isinstance(doc, dict) or not doc:
        die("input %s is not a non-empty JSON object" % B08_P2C_PATH)
    normalized = {}
    for key, entries in doc.items():
        if not (isinstance(key, str) and key.isdigit()):
            die("input %s has a non-numeric PR key: %r" % (B08_P2C_PATH, key))
        if not isinstance(entries, list) or not entries:
            die("input %s PR %s has an empty commit list" % (B08_P2C_PATH, key))
        seen = set()
        for e in entries:
            if not isinstance(e, dict) or set(e.keys()) != {"date", "sha", "short"}:
                die("input %s PR %s has a malformed entry" % (B08_P2C_PATH, key))
            if not is_sha(e["sha"]) or e["short"] != e["sha"][:12]:
                die("input %s PR %s has a malformed sha/short" % (B08_P2C_PATH, key))
            if e["sha"] in seen:
                die("input %s PR %s repeats sha %s" % (B08_P2C_PATH, key, e["sha"]))
            seen.add(e["sha"])
        normalized[int(key)] = entries
    return normalized


def parse_verification(doc):
    if not isinstance(doc, dict):
        die("input %s is not a JSON object" % B08_VER_PATH)
    for flag in ("json_parse_pass", "path_allowlist_pass"):
        if doc.get(flag) is not True:
            die("input %s does not declare %s=true" % (B08_VER_PATH, flag))
    if not isinstance(doc.get("task_written_files"), list):
        die("input %s has no task_written_files list" % B08_VER_PATH)
    return doc


def check_unique(values, path, what):
    seen = set()
    for v in values:
        if v in seen:
            die("input %s repeats %s %r" % (path, what, v))
        seen.add(v)


def byte_sorted(values):
    return sorted(values, key=lambda s: s.encode("utf-8"))


# ---------------------------------------------------------------------------
# Provenance gate
# ---------------------------------------------------------------------------

def gate(source, mailbox_base, source_base):
    # 1. inside a git work tree
    if git(source, "rev-parse", "--is-inside-work-tree").strip() != b"true":
        die("source %s is not inside a git work tree" % source)

    # 2. HEAD == mailbox base, exactly
    head = git(source, "rev-parse", "HEAD").strip().decode()
    if head != mailbox_base:
        die("HEAD %s != declared mailbox base %s" % (head, mailbox_base))

    # 3. clean working tree
    if git(source, "status", "--porcelain").strip():
        die("working tree of %s is not clean" % source)

    # both declared bases must exist in the object store
    for sha, label in ((mailbox_base, "mailbox base"), (source_base, "source base")):
        git(source, "cat-file", "-e", "%s^{commit}" % sha)

    # 4./5. inputs exist as blobs at the mailbox base; SHA-256 must equal the
    # frozen Issue #512 constants
    raws = {}
    for path in (B01_PATH, B07_PATH, B08_CPM_PATH, B08_P2C_PATH, B08_VER_PATH):
        rc, out, err = git_try(source, "show", "%s:%s" % (mailbox_base, path))
        if rc != 0:
            die(
                "input %s missing at mailbox base %s: %s"
                % (path, mailbox_base, err.decode("utf-8", "replace").strip())
            )
        digest = hashlib.sha256(out).hexdigest()
        if digest != EXPECTED_SHA256[path]:
            die(
                "input %s hash mismatch at mailbox base %s: got %s, expected %s"
                % (path, mailbox_base, digest, EXPECTED_SHA256[path])
            )
        raws[path] = out

    # 6. structural parse of every input
    b01_rows = parse_b01(raws[B01_PATH])
    b07_rows, b07_meta = parse_b07(raws[B07_PATH])
    cpm = parse_cpm(parse_json(B08_CPM_PATH, raws[B08_CPM_PATH]))
    p2c = parse_p2c(parse_json(B08_P2C_PATH, raws[B08_P2C_PATH]))
    verification = parse_verification(parse_json(B08_VER_PATH, raws[B08_VER_PATH]))

    # 7a. anchor identity: the newest commit of the B08 first-parent log is
    # the commit B07 declares as its source base (exact in-input identity)
    anchor = b07_meta["source_base"]
    if cpm[0]["sha"] != anchor:
        die(
            "B08 log anchor %s != B07 declared source_base %s"
            % (cpm[0]["sha"], anchor)
        )

    # 7b. B01's manifest reconstructs exactly from git ls-tree at the anchor
    # (proves both snapshots cover the same frozen tree; no base guessing)
    listing = git(source, "ls-tree", "-r", "-l", anchor).decode("utf-8", "surrogateescape")
    tree_rows = []
    for line in listing.split("\n"):
        if line == "":
            continue
        prefix, _, path = line.partition("\t")
        parts = prefix.split()
        if len(parts) != 4:
            die("unexpected ls-tree output at anchor %s: %r" % (anchor, line))
        mode, otype, sha, size = parts
        tree_rows.append(
            {"mode": mode, "type": otype, "object_sha": sha,
             "size": size.lstrip(" "), "path": path}
        )
    tree_rows.sort(key=lambda r: r["path"].encode("utf-8"))
    if tree_rows != b01_rows:
        die(
            "B01 manifest does not reconstruct from git ls-tree -r -l at the "
            "B07-declared anchor %s (rows: %d vs %d)"
            % (anchor, len(tree_rows), len(b01_rows))
        )

    # 7c. B08 internal exact-identity cross-check between the two maps
    cpm_by_sha = {rec["sha"]: rec for rec in cpm}
    cpm_by_pr = {}
    for rec in cpm:
        if rec["pr"] is not None:
            cpm_by_pr.setdefault(rec["pr"], []).append(rec["sha"])
    for pr, entries in sorted(p2c.items()):
        for e in entries:
            rec = cpm_by_sha.get(e["sha"])
            if rec is None:
                die(
                    "input %s lists sha %s under PR %d but %s has no such commit"
                    % (B08_P2C_PATH, e["sha"], pr, B08_CPM_PATH)
                )
            if rec["pr"] != pr:
                die(
                    "PR edge disagreement for sha %s: %s declares PR %s, %s "
                    "lists it under PR %d"
                    % (e["sha"], B08_CPM_PATH, rec["pr"], B08_P2C_PATH, pr)
                )
            if rec["date"] != e["date"] or rec["short"] != e["short"]:
                die(
                    "date/short disagreement for sha %s between the two B08 maps"
                    % e["sha"]
                )
        declared = sorted(cpm_by_pr.get(pr, []))
        listed = sorted(e["sha"] for e in entries)
        if declared != listed:
            die(
                "PR %d commit sets differ between %s and %s"
                % (pr, B08_CPM_PATH, B08_P2C_PATH)
            )
    only_cpm = sorted(set(cpm_by_pr) - set(p2c))
    if only_cpm:
        die(
            "PRs present in %s but absent from %s: %s"
            % (B08_CPM_PATH, B08_P2C_PATH, only_cpm)
        )

    # 7d. all rows of one B07 sha must carry identical last-touch facts
    b07_by_sha = {}
    for r in b07_rows:
        facts = (r["author_date"], r["commit_date"], r["subject"])
        prev = b07_by_sha.setdefault(r["commit_sha"], facts)
        if prev != facts:
            die(
                "input %s carries conflicting facts for commit %s"
                % (B07_PATH, r["commit_sha"])
            )

    return {
        "b01_rows": b01_rows,
        "b07_rows": b07_rows,
        "b07_meta": b07_meta,
        "b07_by_sha": b07_by_sha,
        "cpm": cpm,
        "cpm_by_sha": cpm_by_sha,
        "cpm_by_pr": cpm_by_pr,
        "p2c": p2c,
        "verification": verification,
        "anchor": anchor,
        "input_digests": {
            path: hashlib.sha256(raws[path]).hexdigest()
            for path in (B01_PATH, B07_PATH, B08_CPM_PATH, B08_P2C_PATH, B08_VER_PATH)
        },
    }


# ---------------------------------------------------------------------------
# The join (pure function of the parsed inputs; no I/O beyond argv)
# ---------------------------------------------------------------------------

def build(g, mailbox_base, source_base):
    b01_rows = g["b01_rows"]
    b07_rows = g["b07_rows"]
    cpm = g["cpm"]
    cpm_by_sha = g["cpm_by_sha"]
    cpm_by_pr = g["cpm_by_pr"]
    p2c = g["p2c"]
    anchor = g["anchor"]

    b01_by_path = {r["path"]: r for r in b01_rows}
    b07_by_path = {r["path"]: r for r in b07_rows}
    b01_paths = set(b01_by_path)
    b07_paths = set(b07_by_path)

    # reverse navigation: commit sha -> sorted last-touch paths
    last_touch_paths = {}
    for r in b07_rows:
        last_touch_paths.setdefault(r["commit_sha"], []).append(r["path"])
    for sha in last_touch_paths:
        last_touch_paths[sha] = byte_sorted(last_touch_paths[sha])

    # --- files.json ------------------------------------------------------
    files = []
    subject_agree = 0
    for path in byte_sorted(b01_paths | b07_paths):
        b01 = b01_by_path.get(path)
        b07 = b07_by_path.get(path)
        record = {
            "path": path,
            "b01_tree": (
                None if b01 is None else {
                    "mode": b01["mode"],
                    "type": b01["type"],
                    "object_sha": b01["object_sha"],
                    "size": b01["size"],
                }
            ),
            "b07_last_touch": (
                None if b07 is None else {
                    "commit_sha": b07["commit_sha"],
                    "author_date": b07["author_date"],
                    "commit_date": b07["commit_date"],
                    "subject": b07["subject"],
                }
            ),
        }
        if b07 is not None and b07["commit_sha"] in cpm_by_sha:
            rec = cpm_by_sha[b07["commit_sha"]]
            if rec["subject"] != b07["subject"]:
                die(
                    "subject disagreement for sha %s: B07 %r vs B08 %r"
                    % (b07["commit_sha"], b07["subject"], rec["subject"])
                )
            subject_agree += 1
            pr_resolution = (
                "b08_commit_pr" if rec["pr"] is not None
                else "unknown_b08_commit_record_pr_null"
            )
            record["b08_commit_join"] = {
                "resolution": "exact_sha_match",
                "pr": rec["pr"],
                "pr_source": rec["pr_source"],
                "pr_resolution": pr_resolution,
                "subject_agrees_with_b07": True,
            }
        else:
            record["b08_commit_join"] = {
                "resolution": "no_b08_commit_record" if b07 is not None else "no_b07_row",
                "pr": None,
                "pr_source": None,
                "pr_resolution": (
                    "unknown_no_b08_commit_record" if b07 is not None
                    else "unknown_no_b07_row"
                ),
                "subject_agrees_with_b07": None,
            }
        files.append(record)

    # --- commits.json ----------------------------------------------------
    commits = []
    for rec in cpm:
        pr = rec["pr"]
        listed = pr in p2c
        if pr is not None:
            if not listed:
                die("PR %d declared by %s is absent from %s"
                    % (pr, B08_CPM_PATH, B08_P2C_PATH))
            entry_ok = any(e["sha"] == rec["sha"] for e in p2c[pr])
            if not entry_ok:
                die("sha %s is not listed under its declared PR %d in %s"
                    % (rec["sha"], pr, B08_P2C_PATH))
        cross = {
            "pr_key_in_p2c": listed,
            "sha_listed_under_declared_pr": (True if pr is not None else None),
            "pr_commit_count_in_p2c": (len(p2c[pr]) if listed else None),
            "entry_date_short_agree": (True if pr is not None else None),
        }
        paths = last_touch_paths.get(rec["sha"], [])
        commits.append({
            "sha": rec["sha"],
            "short": rec["short"],
            "date": rec["date"],
            "subject": rec["subject"],
            "merge": rec["merge"],
            "parent_count": rec["parent_count"],
            "parents": list(rec["parents"]),
            "pr": pr,
            "pr_source": rec["pr_source"],
            "pr_to_commits_cross_check": cross,
            "last_touch_navigation": {
                "b07_last_touch_file_count": len(paths),
                "b07_last_touch_paths": list(paths),
            },
        })

    # --- unmatched.json --------------------------------------------------
    b07_shas = set(g["b07_by_sha"])
    absent_shas = sorted(b07_shas - set(cpm_by_sha))
    absent_records = []
    affected_rows = 0
    for sha in absent_shas:
        facts = g["b07_by_sha"][sha]
        paths = last_touch_paths[sha]
        affected_rows += len(paths)
        absent_records.append({
            "commit_sha": sha,
            "author_date": facts[0],
            "commit_date": facts[1],
            "subject": facts[2],
            "affected_path_count": len(paths),
            "affected_paths": list(paths),
        })
    no_pr_records = [
        {"sha": rec["sha"], "short": rec["short"], "subject": rec["subject"]}
        for rec in cpm if rec["pr"] is None
    ]
    never_touch_shas = sorted(set(cpm_by_sha) - b07_shas)

    unmatched = {
        "b01_paths_without_b07_row": {
            "count": len(b01_paths - b07_paths),
            "paths": byte_sorted(b01_paths - b07_paths),
        },
        "b07_paths_without_b01_row": {
            "count": len(b07_paths - b01_paths),
            "paths": byte_sorted(b07_paths - b01_paths),
        },
        "b07_last_touch_commits_absent_from_b08": {
            "distinct_commit_count": len(absent_records),
            "affected_b07_row_count": affected_rows,
            "records": absent_records,
        },
        "b08_commits_without_pr": {
            "count": len(no_pr_records),
            "note": (
                "the producer's explicit unknown: pr and pr_source are JSON "
                "null in %s" % B08_CPM_PATH
            ),
            "records": no_pr_records,
        },
        "b08_commits_never_a_b07_last_touch": {
            "count": len(never_touch_shas),
            "shas": never_touch_shas,
        },
        "b08_prs_without_commit_map_edges": {"count": 0, "prs": []},
        "p2c_entries_inconsistent_with_commit_map": {"count": 0, "entries": []},
    }

    # --- reconciliation proofs (invariants; the run stops on violation) --
    files_in_b08 = sum(
        1 for f in files
        if f["b08_commit_join"]["resolution"] == "exact_sha_match"
    )
    reverse_total = sum(
        c["last_touch_navigation"]["b07_last_touch_file_count"] for c in commits
    )
    if reverse_total != files_in_b08:
        die(
            "reverse-count disagreement: files with exact-sha B08 join = %d, "
            "sum of per-commit last-touch counts = %d"
            % (files_in_b08, reverse_total)
        )
    if len(files) != len(b01_paths | b07_paths):
        die("file record count disagrees with the union of input paths")
    if len(commits) != len(cpm):
        die("commit record count disagrees with the B08 log")
    accounted = files_in_b08 + affected_rows
    if accounted != len(b07_rows):
        die(
            "B07 rows not fully accounted: %d matched + %d absent != %d rows"
            % (files_in_b08, affected_rows, len(b07_rows))
        )
    if subject_agree != files_in_b08:
        die("subject agreement count disagrees with exact-sha join count")
    if len(no_pr_records) + sum(1 for c in commits if c["pr"] is not None) != len(cpm):
        die("PR-known/unknown split does not cover every B08 commit")

    counts = {
        "b01_rows": len(b01_rows),
        "b07_rows": len(b07_rows),
        "b08_commits": len(cpm),
        "b08_merge_commits": sum(1 for rec in cpm if rec["merge"]),
        "b08_non_merge_commits": sum(1 for rec in cpm if not rec["merge"]),
        "path_join": {
            "matched": len(b01_paths & b07_paths),
            "b01_only": len(b01_paths - b07_paths),
            "b07_only": len(b07_paths - b01_paths),
        },
        "b08_prs": {
            "distinct_prs": len(p2c),
            "commits_with_pr": sum(1 for c in commits if c["pr"] is not None),
            "commits_without_pr": len(no_pr_records),
            "pr_source_counts": pr_source_counts(cpm),
        },
        "b07_last_touch": {
            "distinct_commits": len(b07_shas),
            "in_b08": len(b07_shas & set(cpm_by_sha)),
            "absent_from_b08": len(absent_shas),
        },
        "files": {
            "total": len(files),
            "last_touch_commit_in_b08": files_in_b08,
            "last_touch_commit_absent_from_b08": len(b07_rows) - files_in_b08,
            "pr_resolved_via_b08_commit": sum(
                1 for f in files
                if f["b08_commit_join"]["pr_resolution"] == "b08_commit_pr"
            ),
            "pr_unknown_b08_commit_pr_null": sum(
                1 for f in files
                if f["b08_commit_join"]["pr_resolution"] == "unknown_b08_commit_record_pr_null"
            ),
            "pr_unknown_no_b08_commit_record": sum(
                1 for f in files
                if f["b08_commit_join"]["pr_resolution"] == "unknown_no_b08_commit_record"
            ),
        },
        "reconciliation": {
            "b07_rows_accounted": accounted,
            "b07_rows_matched_plus_absent_agrees_with_rows": (
                accounted == len(b07_rows)
            ),
            "file_to_commit_vs_commit_to_file_reverse_counts_agree": (
                files_in_b08 == reverse_total
            ),
            "subject_agreement_b07_vs_b08_on_exact_sha_matches": {
                "matched_rows": subject_agree,
                "agree": subject_agree,
                "disagree": 0,
            },
            "b08_map_edge_cross_checks": {
                "p2c_entries": sum(len(v) for v in p2c.values()),
                "edge_disagreements": 0,
                "pr_key_sets_equal": set(p2c) == set(cpm_by_pr),
                "per_pr_commit_sets_equal": True,
                "p2c_shas_outside_commit_map": 0,
            },
        },
    }

    return files, commits, unmatched, counts


def pr_source_counts(cpm):
    counts = {}
    for rec in cpm:
        key = rec["pr_source"] if rec["pr_source"] is not None else "<null>"
        counts[key] = counts.get(key, 0) + 1
    return {k: counts[k] for k in sorted(counts)}


def build_meta(g, mailbox_base, source_base, counts):
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "role": (
            "read-only repository provenance navigator joining the accepted "
            "ZSB-B01 tracked-tree, ZSB-B07 last-touch and ZSB-B08 commit/PR "
            "snapshots; exact-identity joins only; no ownership or "
            "currentness judgment"
        ),
        "source_base_commit": source_base,
        "mailbox_base_commit": mailbox_base,
        "inputs": {
            "zsb_b01_tracked_tree_manifest": {
                "task_id": "ZSB-B01",
                "path": B01_PATH,
                "sha256": g["input_digests"][B01_PATH],
                "row_count": len(g["b01_rows"]),
                "producer_base_declared_in_artifact": False,
                "producer_base_proven_by_gate": (
                    "manifest reconstructed exactly from git ls-tree -r -l at "
                    "the ZSB-B07-declared anchor %s" % g["anchor"]
                ),
            },
            "zsb_b07_file_last_touch": {
                "task_id": "ZSB-B07",
                "path": B07_PATH,
                "sha256": g["input_digests"][B07_PATH],
                "row_count": len(g["b07_rows"]),
                "declared_source_base": g["b07_meta"]["source_base"],
                "declared_path_count": int(g["b07_meta"]["path_count"]),
                "declared_distinct_last_touch_commits": int(
                    g["b07_meta"]["distinct_last_touch_commits"]
                ),
                "declared_method": g["b07_meta"]["method"],
            },
            "zsb_b08_commit_pr_map": {
                "task_id": "ZSB-B08",
                "path": B08_CPM_PATH,
                "sha256": g["input_digests"][B08_CPM_PATH],
                "commit_count": len(g["cpm"]),
                "order": (
                    "preserved verbatim from the producer (newest-first git "
                    "log --first-parent; dates verified non-increasing)"
                ),
                "anchor_commit": g["anchor"],
                "unknown_pr_representation": (
                    "pr and pr_source are JSON null (the producer's explicit "
                    "unknown)"
                ),
            },
            "zsb_b08_pr_to_commits": {
                "task_id": "ZSB-B08",
                "path": B08_P2C_PATH,
                "sha256": g["input_digests"][B08_P2C_PATH],
                "pr_count": len(g["p2c"]),
                "commit_entry_count": sum(len(v) for v in g["p2c"].values()),
            },
            "zsb_b08_verification": {
                "task_id": "ZSB-B08",
                "path": B08_VER_PATH,
                "sha256": g["input_digests"][B08_VER_PATH],
                "verification": g["verification"],
            },
        },
        "join_models": {
            "path_join": (
                "exact repo-relative path string equality between the B01 "
                "manifest and the B07 rows; differences are never inferred "
                "and appear explicitly in unmatched.json"
            ),
            "commit_join": (
                "exact 40-hex commit sha equality between B07 commit_sha and "
                "B08 commit_pr_map records; a B07 sha absent from the B08 "
                "first-parent log is recorded explicitly, never guessed "
                "(B08 indexes the first-parent chain only, B07 follows full "
                "history)"
            ),
            "pr_join": (
                "PR numbers are taken verbatim from the B08 maps; the two "
                "maps are cross-checked for identical edges (sha<->pr, date, "
                "short, per-PR commit sets); no live GitHub state is used"
            ),
            "subject_identity_check": (
                "for every exact-sha match, the B07 subject and the B08 "
                "subject of the same commit must be identical strings or the "
                "run stops"
            ),
        },
        "snapshot_semantics_preservation": (
            "every producer field is copied verbatim: B01 tree facts, B07 "
            "last-touch facts, B08 commit records and PR mappings (including "
            "JSON-null explicit unknowns), and the B08 verification.json "
            "flags; orders are preserved (files in path byte order, commits "
            "in the producer's frozen newest-first log order)"
        ),
        "judgment_prohibition": (
            "no ownership, authorship-responsibility, staleness or "
            "currentness claim is made; the producers' snapshots are frozen "
            "at their declared anchor and the G09 source base is recorded "
            "verbatim without comparison"
        ),
        "counts": counts,
    }


def render(doc):
    return json.dumps(doc, indent=2, ensure_ascii=True) + "\n"


def main():
    ap = argparse.ArgumentParser(add_help=True)
    ap.add_argument("-source", required=True)
    ap.add_argument("-mailbox-base", required=True)
    ap.add_argument("-source-base", required=True)
    ap.add_argument("-out", required=True)
    args = ap.parse_args()

    for label, sha in (("mailbox-base", args.mailbox_base),
                       ("source-base", args.source_base)):
        if not is_sha(sha):
            die("-%s must be a full 40-hex sha, got %r" % (label, sha))

    g = gate(args.source, args.mailbox_base, args.source_base)
    files, commits, unmatched, counts = build(g, args.mailbox_base, args.source_base)
    meta = build_meta(g, args.mailbox_base, args.source_base, counts)

    files_doc = {"meta": meta, "files": files}
    commits_doc = {"meta": meta, "commits": commits}
    unmatched_doc = {
        "meta": meta,
        "unmatched": unmatched,
    }
    summary_doc = {
        "meta": meta,
        "counts": counts,
        "verified_facts": [
            "every B01 path and every B07 row is accounted exactly once "
            "(%d rows; %d exact-sha B08 joins + %d explicitly absent)"
            % (counts["b07_rows"],
               counts["files"]["last_touch_commit_in_b08"],
               counts["files"]["last_touch_commit_absent_from_b08"]),
            "file-to-commit and commit-to-file reverse counts agree "
            "(%d files with an exact-sha B08 join == %d sum of per-commit "
            "last-touch file counts)"
            % (counts["files"]["last_touch_commit_in_b08"],
               counts["files"]["last_touch_commit_in_b08"]),
            "every B08 commit/PR edge is cross-checked between commit_pr_map "
            "and pr_to_commits (%d entries, 0 disagreements, PR key sets "
            "and per-PR commit sets identical)"
            % counts["reconciliation"]["b08_map_edge_cross_checks"]["p2c_entries"],
            "B07 and B08 subjects are identical for every exact-sha match "
            "(%d rows)"
            % counts["reconciliation"]["subject_agreement_b07_vs_b08_on_exact_sha_matches"]["matched_rows"],
            "the B01 manifest is reconstructed exactly by git ls-tree -r -l "
            "at the B07-declared anchor %s" % g["anchor"],
            "all absent mappings are explicit in unmatched.json "
            "(%d distinct B07 last-touch commits absent from the B08 log, "
            "%d B08 commits without a PR, %d B08 commits never a last-touch)"
            % (unmatched["b07_last_touch_commits_absent_from_b08"]["distinct_commit_count"],
               unmatched["b08_commits_without_pr"]["count"],
               unmatched["b08_commits_never_a_b07_last_touch"]["count"]),
        ],
    }

    # Write only after the gate and every invariant passed.
    out = args.out
    os.makedirs(out, exist_ok=True)
    for name, doc in (("files.json", files_doc),
                      ("commits.json", commits_doc),
                      ("unmatched.json", unmatched_doc),
                      ("summary.json", summary_doc)):
        with open(os.path.join(out, name), "w", newline="\n") as fh:
            fh.write(render(doc))

    sys.stdout.write(
        "zsb-g09: %d files, %d commits, %d distinct PRs, "
        "%d last-touch commits absent from B08, %d commits without PR\n"
        % (counts["files"]["total"], counts["b08_commits"],
           counts["b08_prs"]["distinct_prs"],
           counts["b07_last_touch"]["absent_from_b08"],
           counts["b08_prs"]["commits_without_pr"])
    )


if __name__ == "__main__":
    main()
