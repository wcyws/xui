#!/usr/bin/env python3
"""ZSB-A09 — Index Reference license evidence.

For each manifest Reference, resolve the default-branch HEAD, then locate
LICENSE/COPYING/NOTICE/UNLICENSE files in the git tree and record exact commit,
path, blob SHA and GitHub URL. An ``SPDX-License-Identifier`` tag is recorded
only when it actually appears in a file's text; otherwise it is null (unknown,
not inferred). No legal conclusion is made; the manifest is never edited.
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import json
import os
import re
import subprocess
import sys
from datetime import datetime, timezone

import yaml

MANIFEST = "docs/catalog/reference_manifest.yaml"
LICENSE_BASENAMES = {"license", "licence", "copying", "notice", "unlicense"}
SPDX_RE = re.compile(r"SPDX-License-Identifier:\s*([^\n\r<]+)")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def gh_api(path: str):
    out = subprocess.check_output(["gh", "api", path], stderr=subprocess.STDOUT, timeout=40)
    return json.loads(out)


def resolve_head(repo: str):
    info = gh_api(f"repos/{repo}")
    branch = info["default_branch"]
    commit = gh_api(f"repos/{repo}/commits/{branch}")["sha"]
    return branch, commit


def license_rows(repo: str, commit: str):
    """Return list of {path, blob_sha, url, spdx} for license-ish files at commit."""
    tree = gh_api(f"repos/{repo}/git/trees/{commit}?recursive=1")
    rows = []
    for entry in tree.get("tree", []):
        if entry.get("type") != "blob":
            continue
        base = os.path.basename(entry["path"]).lower()
        stem = base.split(".", 1)[0]
        if stem not in LICENSE_BASENAMES:
            continue
        blob_sha = entry.get("sha")
        url = f"https://github.com/{repo}/blob/{commit}/{entry['path']}"
        spdx = None
        try:
            content = gh_api(f"repos/{repo}/contents/{entry['path']}?ref={commit}")
            raw_b64 = content.get("content", "") or ""
            text = base64.b64decode(raw_b64).decode("utf-8", "replace")
            m = SPDX_RE.search(text)
            if m:
                spdx = m.group(1).strip()
        except Exception:  # noqa: BLE001 — record evidence without SPDX
            spdx = None
        rows.append({"path": entry["path"], "blob_sha": blob_sha, "url": url, "spdx": spdx})
    rows.sort(key=lambda r: r["path"])
    return rows


def snapshot_repo(repo: str):
    row = {"repository": repo, "source_url": f"https://github.com/{repo}",
           "default_branch": "unknown", "exact_commit": "unknown",
           "files": [], "error": None}
    try:
        branch, commit = resolve_head(repo)
        row["default_branch"] = branch
        row["exact_commit"] = commit
        row["files"] = license_rows(repo, commit)
    except subprocess.CalledProcessError as e:
        row["error"] = e.output.decode("utf-8", "replace").strip().splitlines()[-1][:200]
    except Exception as e:  # noqa: BLE001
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
    with_files = sum(1 for r in rows if r["files"])
    with_spdx = sum(1 for r in rows if any(f["spdx"] for f in r["files"]))

    snap = {
        "source_base": ns.source_base,
        "manifest_input_sha256": sha256(man_blob),
        "query_time": query_time,
        "reference_count": len(rows),
        "references_with_license_file": with_files,
        "references_with_explicit_spdx": with_spdx,
        "rows": rows,
        "note": "Raw evidence only: file path, git blob SHA, URL, and SPDX tag if "
                "literally present. No license inference or legal conclusion.",
    }

    os.makedirs(ns.out, exist_ok=True)
    with open(os.path.join(ns.out, "license_evidence.json"), "w", encoding="utf-8") as fh:
        json.dump(snap, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "license_evidence.json"), "rb") as fh:
        lev_hash = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A09 receipt — Index Reference license evidence

- **Issue:** <https://github.com/wcyws/xui/issues/282> · **Task:** `ZSB-A09` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Method
Per Reference: resolve default-branch HEAD, list git tree, record LICENSE/COPYING/NOTICE/UNLICENSE
files with exact commit / path / git blob SHA / GitHub URL. SPDX recorded only when the
literal `SPDX-License-Identifier:` tag appears. Query time: `{query_time}`.

## Evidence ({with_files}/{len(rows)} with a license file, {with_spdx} with explicit SPDX)
| repository | exact_commit | files | explicit_spdx |
|---|---|---|---|
""")
        for r in rows:
            spdx = ",".join(sorted({f["spdx"] for f in r["files"] if f["spdx"]}))
            fh.write(f"| {r['repository']} | `{(r['exact_commit'] or '')[:12]}` | {len(r['files'])} | {spdx or 'none'} |\n")
        fh.write(f"""
## Artifacts
| file | sha-256 |
|---|---|
| license_evidence.json | `{lev_hash}` |

## Minimum proof
- Each Reference records exact commit/path/blob-hash/URL; explicit SPDX only when present.
- Unknown never inferred; no legal conclusion; manifest not edited. Point-in-time snapshot.

```
ZCODE_STATUS state=codex-review issue=282 branch=zcode/ZSB-A09-ref-license-evidence pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"with_files": with_files, "with_spdx": with_spdx, "total": len(rows)}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
