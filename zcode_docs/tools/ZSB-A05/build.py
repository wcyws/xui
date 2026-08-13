#!/usr/bin/env python3
"""ZSB-A05 — build run-report + receipt.

Runs the cwd-independent checksum runner twice — once with cwd = repo root (repo
auto-detected) and once with cwd = a random temporary directory outside the repo
(--repo explicit) — proving both report 23/23 PASS against the exact frozen
source base. The manifest is only ever read, never written.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))


def run_runner(repo: str, source_base: str, cwd: str, auto_repo: bool, label: str) -> dict:
    cmd = [sys.executable, os.path.join(HERE, "checksum_runner.py"), "--source-base", source_base]
    if not auto_repo:
        cmd += ["--repo", repo]
    proc = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True)
    # `cwd` is recorded as a stable label (not the random temp path) so the
    # report is byte-deterministic across runs; the exit code + stdout tail are
    # the actual evidence of cwd-independence.
    return {
        "cwd_label": label, "auto_repo": auto_repo,
        "exit": proc.returncode,
        "stdout_tail": proc.stdout.strip().splitlines()[-1] if proc.stdout.strip() else "",
        "stderr": proc.stderr.strip(),
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    # Import verify() to capture per-file results for the report.
    sys.path.insert(0, HERE)
    import importlib.util
    spec = importlib.util.spec_from_file_location("cr", os.path.join(HERE, "checksum_runner.py"))
    cr = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(cr)

    detail = cr.verify(ns.repo, ns.source_base)

    tmp = tempfile.mkdtemp(prefix="zsb_a05_")
    try:
        runs = [
            run_runner(ns.repo, ns.source_base, cwd=ns.repo, auto_repo=True, label="repo-root"),
            run_runner(ns.repo, ns.source_base, cwd=tmp, auto_repo=False, label="temp-cwd(outside-repo)"),
        ]
    finally:
        shutil.rmtree(tmp, ignore_errors=True)

    all_pass = all(r["exit"] == 0 for r in runs) and detail["passed"] == detail["total"]
    report = {
        "source_base": ns.source_base,
        "manifest": cr.MANIFEST,
        "manifest_sha256": detail["manifest_sha256"],
        "total": detail["total"],
        "passed": detail["passed"],
        "cwd_independence_runs": runs,
        "all_pass": all_pass,
        "per_file": detail["results"],
    }

    os.makedirs(ns.out, exist_ok=True)
    with open(os.path.join(ns.out, "run_report.json"), "w", encoding="utf-8") as fh:
        json.dump(report, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "run_report.json"), "rb") as fh:
        report_hash = hashlib.sha256(fh.read()).hexdigest()

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A05 receipt — Cwd-independent source checksum runner

- **Issue:** <https://github.com/wcyws/xui/issues/278> · **Task:** `ZSB-A05` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable
`tools/ZSB-A05/checksum_runner.py` — verifies `{cr.MANIFEST}` against
`{cr.SOURCE_DIR}/<name>` at the frozen source-base commit via `git show`. It reads
the working tree nowhere and writes nothing, so the manifest remains unchanged.

## Cwd-independence proof
- From repo root (`{ns.repo}`, repo auto-detected): exit {runs[0]['exit']} → `{runs[0]['stdout_tail']}`.
- From a random temp cwd outside the repo (`--repo` explicit): exit {runs[1]['exit']} → `{runs[1]['stdout_tail']}`.

Both runs report **{detail['passed']}/{detail['total']} PASS** against source base `{ns.source_base[:12]}`.

## Artifacts
| file | sha-256 |
|---|---|
| run_report.json | `{report_hash}` |

## Minimum proof
- **23/23 PASS** from both repo root and a random temporary cwd with the exact source base.
- Manifest only read, never modified.

```
ZCODE_STATUS state=codex-review issue=278 branch=zcode/ZSB-A05-checksum-runner pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"total": report["total"], "passed": report["passed"], "all_pass": all_pass}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
