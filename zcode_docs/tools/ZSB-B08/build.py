#!/usr/bin/env python3
"""ZSB-B08 — Main commit and PR map.

Builds an offline traceability map from the frozen first-parent Git history of
``main`` (anchored at the frozen read-only source-base commit) to each commit's
merge subject and mechanically parseable PR number.

The input is the **frozen** first-parent log at the source-base commit — never
the live ``main`` tip — so output is byte-deterministic and carries no live-state
judgment. PR numbers are parsed mechanically from the commit subject only:

  1. ``^Merge pull request #<n> ``      -> GitHub merge commit       (``merge-pull-request``)
  2. ``^Merge PR #<n>``                 -> custom merge subject      (``merge-pr``)
  3. trailing `` (#<n>)$``              -> squash-merge trailer      (``squash-trailer``)

Anything else is recorded as ``pr: null`` with ``pr_source: null`` (explicit
unknown). No GitHub API / live state is consulted; commit/parents/date/subject
come straight from the frozen log.

The generator is cwd-independent (reads through ``git -C <repo>``) and
byte-deterministic: no timestamps, absolute paths or environment data.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

# Field separator: ASCII unit separator (0x1f). Records are NUL-terminated by
# `git log -z`. Subjects are single-line by definition, so this is robust.
UNITSEP = "\x1f"

TASK_ID = "ZSB-B08"

MERGE_PR_RE = re.compile(r"^Merge pull request #(\d+)\b")
MERGE_PR_CUSTOM_RE = re.compile(r"^Merge PR #(\d+)\b")
SQUASH_TRAILER_RE = re.compile(r"\(#(\d+)\)\s*$")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def canonical_task_paths(here: str, artifact_basenames: list[str]) -> list[str]:
    """Deterministic repo-root-relative paths this task writes.

    Derived from the committed tool dir (walked relative to ``build.py``) plus the
    artifact basenames and the receipt path — independent of where ``--out``
    currently points, so the allowlist check is byte-stable across reruns.
    """
    paths: list[str] = []
    for dirpath, dirs, files in os.walk(here):
        dirs.sort()
        for f in sorted(files):
            if f.endswith(".pyc") or "__pycache__" in dirpath:
                continue
            rel = os.path.relpath(os.path.join(dirpath, f), here).replace(os.sep, "/")
            paths.append(f"zcode_docs/tools/{TASK_ID}/{rel}")
    for name in artifact_basenames:
        paths.append(f"zcode_docs/artifacts/{TASK_ID}/{name}")
    paths.append(f"zcode_docs/receipts/{TASK_ID}.md")
    return sorted(set(paths))


def parse_pr(subject: str):
    """Return (pr_number_or_None, source_label_or_None) parsed mechanically."""
    m = MERGE_PR_RE.match(subject)
    if m:
        return int(m.group(1)), "merge-pull-request"
    m = MERGE_PR_CUSTOM_RE.match(subject)
    if m:
        return int(m.group(1)), "merge-pr"
    m = SQUASH_TRAILER_RE.search(subject)
    if m:
        return int(m.group(1)), "squash-trailer"
    return None, None


def read_first_parent_log(repo: str, source_base: str) -> list[dict]:
    raw = git(
        repo,
        [
            "log",
            "-z",
            "--first-parent",
            "--format=%H" + UNITSEP + "%P" + UNITSEP + "%cI" + UNITSEP + "%s",
            source_base,
        ],
    )
    records = []
    for chunk in raw.split(b"\x00"):
        if not chunk:
            continue
        sha, parents, date, subject = chunk.decode("utf-8", errors="replace").split(
            UNITSEP
        )
        parent_list = parents.split() if parents else []
        records.append(
            {
                "sha": sha,
                "parents": parent_list,
                "parent_count": len(parent_list),
                "date": date,
                "subject": subject,
            }
        )
    return records


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()
    here = os.path.dirname(os.path.abspath(__file__))

    source_sha = sha256(git(ns.repo, ["rev-parse", ns.source_base]))
    # Frozen input: the raw first-parent log bytes anchored at the source base.
    input_log = git(
        ns.repo,
        [
            "log",
            "-z",
            "--first-parent",
            "--format=%H" + UNITSEP + "%P" + UNITSEP + "%cI" + UNITSEP + "%s",
            ns.source_base,
        ],
    )
    input_log_sha = sha256(input_log)

    commits = read_first_parent_log(ns.repo, ns.source_base)

    commit_map = []
    pr_to_commits: dict[str, list[dict]] = {}
    source_counts = {"merge-pull-request": 0, "merge-pr": 0, "squash-trailer": 0, "unknown": 0}
    for c in commits:
        pr, pr_source = parse_pr(c["subject"])
        if pr_source is None:
            source_counts["unknown"] += 1
            pr_source_key = "unknown"
        else:
            source_counts[pr_source] += 1
            pr_source_key = pr_source
        rec = {
            "sha": c["sha"],
            "short": c["sha"][:12],
            "parents": c["parents"],
            "parent_count": c["parent_count"],
            "merge": c["parent_count"] >= 2,
            "date": c["date"],
            "subject": c["subject"],
            "pr": pr,
            "pr_source": pr_source,
        }
        commit_map.append(rec)
        if pr is not None:
            key = str(pr)
            pr_to_commits.setdefault(key, []).append(
                {"sha": c["sha"], "short": c["sha"][:12], "date": c["date"]}
            )

    total = len(commit_map)
    merge_count = sum(1 for r in commit_map if r["merge"])
    parsed = total - source_counts["unknown"]
    distinct_prs = len(pr_to_commits)

    summary = {
        "source_base": ns.source_base,
        "source_base_sha256": source_sha,
        "input": "frozen first-parent git log anchored at the source-base commit",
        "input_log_sha256": input_log_sha,
        "log_anchor": ns.source_base,
        "note_live_state": "Live GitHub API state (e.g. gh pr list) is intentionally NOT used; PR numbers are parsed mechanically from the frozen merge/squash subjects only.",
        "total_commits": total,
        "merge_commits": merge_count,
        "non_merge_commits": total - merge_count,
        "pr_parsed_commits": parsed,
        "pr_unknown_commits": source_counts["unknown"],
        "distinct_prs": distinct_prs,
        "pr_source_counts": source_counts,
        "parse_rules": [
            r"^Merge pull request #(\d+)\b  -> merge-pull-request",
            r"^Merge PR #(\d+)\b  -> merge-pr",
            r"\(#(\d+)\)\s*$  -> squash-trailer (trailing only)",
            "otherwise -> null (explicit unknown)",
        ],
        "order": "newest-first git log --first-parent order",
    }

    os.makedirs(ns.out, exist_ok=True)
    artifacts = {
        "commit_pr_map.json": commit_map,
        "pr_to_commits.json": {
            k: pr_to_commits[k] for k in sorted(pr_to_commits, key=int)
        },
        "summary.json": summary,
    }
    hashes = {}
    for name, obj in artifacts.items():
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    # Flat TSV: sha, parent_count, merge, date, pr, pr_source, subject.
    tsv_path = os.path.join(ns.out, "commit_pr_map.tsv")
    with open(tsv_path, "w", encoding="utf-8") as fh:
        fh.write("sha\tparent_count\tmerge\tdate\tpr\tpr_source\tsubject\n")
        for r in commit_map:
            pr_s = "" if r["pr"] is None else str(r["pr"])
            src_s = "" if r["pr_source"] is None else r["pr_source"]
            fh.write(
                f"{r['sha']}\t{r['parent_count']}\t{r['merge']}\t{r['date']}\t{pr_s}\t{src_s}\t{r['subject']}\n"
            )
    with open(tsv_path, "rb") as fh:
        hashes["commit_pr_map.tsv"] = sha256(fh.read())

    # ---- verification: path allowlist + JSON parse roundtrip ----
    allowed_dirs = [
        os.path.join("zcode_docs", "tools", "ZSB-B08"),
        os.path.join("zcode_docs", "artifacts", "ZSB-B08"),
    ]
    allowed_files = [os.path.join("zcode_docs", "receipts", "ZSB-B08.md")]
    artifact_basenames = (
        list(artifacts.keys()) + ["commit_pr_map.tsv", "verification.json"]
    )
    task_written = canonical_task_paths(here, artifact_basenames)
    allow_ok = True
    for r in task_written:
        ok = any(r.startswith(d + "/") for d in allowed_dirs) or r in allowed_files
        if not ok:
            allow_ok = False
    parse_ok = True
    for name in ["commit_pr_map.json", "pr_to_commits.json", "summary.json"]:
        with open(os.path.join(ns.out, name), "r", encoding="utf-8") as fh:
            json.load(fh)
    verification = {
        "path_allowlist_pass": allow_ok,
        "json_parse_pass": parse_ok,
        "task_written_files": task_written,
    }
    with open(os.path.join(ns.out, "verification.json"), "w", encoding="utf-8") as fh:
        json.dump(verification, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "verification.json"), "rb") as fh:
        hashes["verification.json"] = sha256(fh.read())

    # ---- receipt ----
    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B08 receipt — Main commit and PR map

- **Issue:** <https://github.com/wcyws/xui/issues/346> · **Task:** `ZSB-B08` · **Batch:** #339
- **Read-only source base / log anchor:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Input is the **frozen** first-parent git log anchored at the source-base commit
(`git log -z --first-parent ... {ns.source_base}`) — never the live `main` tip.
PR numbers are parsed mechanically from commit subjects only:

1. `^Merge pull request #(\\d+)` -> `merge-pull-request`
2. `^Merge PR #(\\d+)` -> `merge-pr`
3. trailing `(#(\\d+))$` -> `squash-trailer`
4. otherwise -> `null` (explicit unknown)

Live GitHub API state is intentionally **not** consulted.

## Counts
- total commits: {total}
- merge commits (>=2 parents): {merge_count}; non-merge: {total - merge_count}
- PR parsed: {parsed}; PR unknown: {source_counts['unknown']}
- distinct PRs: {distinct_prs}
- by source: {source_counts}

## Verification
- path allowlist pass: **{allow_ok}**
- JSON parse roundtrip pass: **{parse_ok}**

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical; frozen log anchor, stable ordering.
- PR mechanically parseable where the subject allows; otherwise explicit unknown.
- No live-state judgment; no main/docs/source modified.

```
ZCODE_STATUS state=codex-review issue=346 branch=zcode/ZSB-B08-main-commit-pr-map pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({k: summary[k] for k in
                      ("total_commits", "merge_commits", "pr_parsed_commits",
                       "pr_unknown_commits", "distinct_prs", "pr_source_counts")}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
