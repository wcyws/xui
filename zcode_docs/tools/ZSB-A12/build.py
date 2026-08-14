#!/usr/bin/env python3
"""ZSB-A12 - Sidecar artifact provenance manifest.

Enumerates every visible file under ``zcode_docs/tools/**`` and
``zcode_docs/artifacts/**`` at a given frozen git commit, reading blob content
straight from the object store via git plumbing (never the working tree). For
each file it records path, byte size, SHA-256, producer task ID and the frozen
source base. This manifest's own output is excluded so it cannot recurse.

Determinism: ``generated_at`` is pinned to the source-base committer date
(strict ISO-8601). No wall-clock is recorded, so identical inputs produce
byte-identical output. The producer task ID is derived mechanically from the
``ZSB-*`` directory immediately under ``tools/`` or ``artifacts/``; anything not
matching that pattern is recorded honestly as ``unknown``.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

SELF_OUTPUT_REL = "artifacts/ZSB-A12/provenance.json"
SCAN_PATHS = ["zcode_docs/tools", "zcode_docs/artifacts"]
DOCS_PREFIX = "zcode_docs/"
# producer = the ZSB-* task directory directly under tools/ or artifacts/
PRODUCER_RE = re.compile(r"^(?:tools|artifacts)/(ZSB-[A-Z]\d{2})(?:/|$)")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def producer_of(rel: str) -> str:
    m = PRODUCER_RE.search(rel)
    return m.group(1) if m else "unknown"


def enumerate_tree(repo: str, source_base: str) -> list[dict]:
    """List every regular blob under the scan paths at ``source_base``.

    Uses ``git ls-tree`` + ``git cat-file`` so the result depends only on the
    object store at the frozen commit, not on the working tree.
    """
    listing = git(
        repo, ["ls-tree", "-r", "--full-tree", source_base, "--", *SCAN_PATHS]
    ).decode("utf-8")
    entries: list[dict] = []
    for line in listing.splitlines():
        if not line.strip():
            continue
        meta, path = line.split("\t", 1)
        _mode, otype, oid = meta.split()
        if otype != "blob":
            continue
        if path == DOCS_PREFIX + SELF_OUTPUT_REL:
            continue  # recursion guard (own output)
        rel = path[len(DOCS_PREFIX):] if path.startswith(DOCS_PREFIX) else path
        size = int(git(repo, ["cat-file", "-s", oid]))
        content = git(repo, ["cat-file", "blob", oid])
        digest = hashlib.sha256(content).hexdigest()
        entries.append(
            {
                "path": rel,
                "size": size,
                "sha256": digest,
                "producer": producer_of(rel),
                "source_base": source_base,
            }
        )
    entries.sort(key=lambda e: e["path"])
    return entries


def distinct_producers(entries: list[dict]) -> list[str]:
    return sorted({e["producer"] for e in entries})


def build_manifest(repo: str, source_base: str) -> dict:
    entries = enumerate_tree(repo, source_base)
    generated_at = (
        git(repo, ["show", "-s", "--format=%cI", source_base]).decode().strip()
    )
    return {
        "producer": "ZSB-A12",
        "source_base": source_base,
        "generated_at": generated_at,
        "generated_at_basis": (
            "source-base committer date (deterministic; wall-clock omitted)"
        ),
        "scope": (
            "zcode_docs/tools/** + zcode_docs/artifacts/** at the frozen "
            "source-base commit, read from the object store; this manifest's "
            "own output excluded"
        ),
        "artifact_count": len(entries),
        "producers": distinct_producers(entries),
        "entries": entries,
    }


def write_manifest(out_dir: str, manifest: dict) -> str:
    os.makedirs(out_dir, exist_ok=True)
    out_path = os.path.join(out_dir, "provenance.json")
    with open(out_path, "w", encoding="utf-8") as fh:
        json.dump(manifest, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    return out_path


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--repo", required=True, help="git repository root")
    ap.add_argument(
        "--source-base",
        required=True,
        help="frozen commit SHA whose tree is the source of truth",
    )
    ap.add_argument("--out", required=True, help="output dir for provenance.json")
    args = ap.parse_args()

    manifest = build_manifest(args.repo, args.source_base)
    out_path = write_manifest(args.out, manifest)
    with open(out_path, "rb") as fh:
        man_hash = hashlib.sha256(fh.read()).hexdigest()
    print(
        json.dumps(
            {
                "artifact_count": manifest["artifact_count"],
                "manifest_sha256": man_hash,
                "producers": manifest["producers"],
            }
        )
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
