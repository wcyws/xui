#!/usr/bin/env python3
"""ZSB-A08 — Snapshot Reference remote commits.

Read-only snapshot of the seven manifest References: repository, default branch,
resolved default-branch HEAD commit + committer date, source URL and query time.
Uses the GitHub REST API via ``gh``. Network failure for any field is recorded as
an explicit ``unknown``; pins are never recommended and reference checkouts are
never mutated. The artifact is a point-in-time snapshot (re-runs may differ as
remote HEAD advances).
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import subprocess
import sys
from datetime import datetime, timezone

import yaml

MANIFEST = "docs/catalog/reference_manifest.yaml"


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def gh_api(path: str):
    """Return parsed JSON from `gh api <path>`, or raise."""
    out = subprocess.check_output(["gh", "api", path], stderr=subprocess.STDOUT, timeout=30)
    return json.loads(out)


def snapshot_repo(repo: str):
    """Return one evidence row. Fields become 'unknown' on any failure."""
    row = {"repository": repo, "source_url": f"https://github.com/{repo}",
           "default_branch": "unknown", "resolved_commit": "unknown",
           "commit_date": "unknown", "method": "github-api", "error": None}
    try:
        info = gh_api(f"repos/{repo}")
        row["default_branch"] = info.get("default_branch") or "unknown"
        branch = row["default_branch"]
        if branch != "unknown":
            commit = gh_api(f"repos/{repo}/commits/{branch}")
            row["resolved_commit"] = commit.get("sha") or "unknown"
            row["commit_date"] = (commit.get("commit", {}).get("committer", {}).get("date")
                                  or commit.get("commit", {}).get("author", {}).get("date")
                                  or "unknown")
    except subprocess.CalledProcessError as e:
        row["error"] = e.output.decode("utf-8", "replace").strip().splitlines()[-1][:200]
    except Exception as e:  # noqa: BLE001 — network/parse: record as unknown
        row["error"] = f"{type(e).__name__}: {e}"[:200]
    return row


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    man_blob = git(ns.repo, ["show", f"{ns.source_base}:{MANIFEST}"])
    manifest = yaml.safe_load(man_blob)
    repos = [r["repository"] for r in manifest.get("repositories", [])]

    query_time = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    rows = [snapshot_repo(r) for r in repos]

    complete = sum(1 for r in rows if r["resolved_commit"] != "unknown")
    unknown = sum(1 for r in rows if r["resolved_commit"] == "unknown")
    snapshot = {
        "source_base": ns.source_base,
        "manifest_input_sha256": sha256(man_blob),
        "query_time": query_time,
        "reference_count": len(rows),
        "rows_complete": complete,
        "rows_unknown": unknown,
        "rows": rows,
        "note": "Point-in-time read-only snapshot via GitHub API; no pin or checkout mutation.",
    }

    os.makedirs(ns.out, exist_ok=True)
    with open(os.path.join(ns.out, "remote_snapshot.json"), "w", encoding="utf-8") as fh:
        json.dump(snapshot, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "remote_snapshot.json"), "rb") as fh:
        snap_hash = sha256(fh.read())
    with open(os.path.join(ns.out, "remote_snapshot.tsv"), "w", encoding="utf-8") as fh:
        fh.write("repository\tdefault_branch\tresolved_commit\tcommit_date\n")
        for r in rows:
            fh.write(f"{r['repository']}\t{r['default_branch']}\t{r['resolved_commit']}\t{r['commit_date']}\n")

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A08 receipt — Snapshot Reference remote commits

- **Issue:** <https://github.com/wcyws/xui/issues/281> · **Task:** `ZSB-A08` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Method
Read-only GitHub REST API queries (``gh api``) per Reference: default branch,
resolved default-branch HEAD commit + committer date. Query time: `{query_time}`.

## Rows ({complete}/{len(rows)} complete, {unknown} unknown)
| repository | default_branch | resolved_commit | commit_date |
|---|---|---|---|
""")
        for r in rows:
            fh.write(f"| {r['repository']} | {r['default_branch']} | `{r['resolved_commit']}` | {r['commit_date']} |\n")
        fh.write(f"""
## Artifacts
| file | sha-256 |
|---|---|
| remote_snapshot.json | `{snap_hash}` |

## Minimum proof
- {complete}/{len(rows)} rows carry API commit evidence; any network failure is an explicit ``unknown``.
- No pin recommendation; no reference checkout mutation. Point-in-time snapshot.

```
ZCODE_STATUS state=codex-review issue=281 branch=zcode/ZSB-A08-ref-remote-snapshot pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"rows_complete": complete, "rows_unknown": unknown, "total": len(rows)}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
