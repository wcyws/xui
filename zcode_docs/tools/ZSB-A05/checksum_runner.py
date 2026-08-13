#!/usr/bin/env python3
"""ZSB-A05 — Cwd-independent source checksum runner.

Verifies the immutable planning checksum manifest against the files in the frozen
read-only source-base commit. It does not depend on the working tree and writes
nothing to the repository, so the manifest remains unchanged. Run from any cwd.

Usage:
  python3 checksum_runner.py --repo <git-repo> --source-base <commit>
  python3 checksum_runner.py --source-base <commit>        # repo auto-detected if cwd is inside one

Exit code 0 iff every manifest entry matches.
"""
from __future__ import annotations

import argparse
import hashlib
import re
import subprocess
import sys

MANIFEST = "docs/catalog/source_planning_v2.0.sha256"
SOURCE_DIR = "docs/source/planning_v2.0"
LINE_RE = re.compile(r"^([0-9a-f]{64})\s+\*?(.+)$")


def git_text(repo: str, args: list[str]) -> str:
    return subprocess.check_output(["git", "-C", repo, *args]).decode("utf-8")


def git_bytes(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def detect_repo() -> str:
    try:
        return subprocess.check_output(
            ["git", "rev-parse", "--show-toplevel"], stderr=subprocess.DEVNULL
        ).decode().strip()
    except subprocess.CalledProcessError:
        return ""


def verify(repo: str, source_base: str, manifest: str = MANIFEST, source_dir: str = SOURCE_DIR):
    manifest_blob = git_bytes(repo, ["show", f"{source_base}:{manifest}"])
    results = []
    for line in manifest_blob.decode("utf-8").splitlines():
        if not line.strip():
            continue
        m = LINE_RE.match(line)
        if not m:
            results.append({"name": line, "status": "PARSE_ERROR", "expected": "", "actual": ""})
            continue
        expected, name = m.group(1), m.group(2).strip()
        try:
            data = git_bytes(repo, ["show", f"{source_base}:{source_dir}/{name}"])
            actual = hashlib.sha256(data).hexdigest()
            status = "PASS" if actual == expected else "FAIL"
        except subprocess.CalledProcessError:
            actual, status = "", "MISSING"
        results.append({"name": name, "status": status, "expected": expected, "actual": actual})
    total = len(results)
    passed = sum(1 for r in results if r["status"] == "PASS")
    return {
        "repo": repo, "source_base": source_base, "manifest": manifest,
        "manifest_sha256": hashlib.sha256(manifest_blob).hexdigest(),
        "total": total, "passed": passed, "results": results,
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", default="")
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--manifest", default=MANIFEST)
    ap.add_argument("--source-dir", default=SOURCE_DIR)
    ns = ap.parse_args()
    repo = ns.repo or detect_repo()
    if not repo:
        print("error: --repo not given and cwd is not inside a git repository", file=sys.stderr)
        return 2
    res = verify(repo, ns.source_base, ns.manifest, ns.source_dir)
    for r in res["results"]:
        print(f"{r['status']}\t{r['name']}")
    print(f"{res['passed']}/{res['total']} PASS (source-base {ns.source_base[:12]}, repo {repo})")
    return 0 if res["passed"] == res["total"] and res["total"] > 0 else 1


if __name__ == "__main__":
    sys.exit(main())
