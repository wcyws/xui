#!/usr/bin/env python3
"""ZSB-B07 file last-touch provenance generator.

Reads frozen Git history and the tracked tree of the read-only source base
via git plumbing and emits a deterministic manifest mapping every tracked path
to the commit that last touched it (as of the source base).

For each tracked path, runs:
    git log -1 --format=%H%x1f%aI%x1f%cI%x1f%s <source_base> -- <path>

Anchoring the log at <source_base> makes the result identical to running
`git log -1 -- <path>` from a checkout whose HEAD is the source base, and is
independent of the worktree's own HEAD.

Output columns (TSV): path  commit_sha  author_date  commit_date  subject
  - author_date / commit_date: strict ISO-8601 (%aI / %cI), locale-independent.
  - subject: first line of the commit message (%s).

Determinism: output depends only on the frozen source base SHA. No timestamps,
absolute paths, env data, or working-tree state. Paths sorted ascending; every
emitted line rstripped; ends with one newline.

Usage:
    generate.py [--repo REPO] [--output FILE]

REPO is any git repository (e.g. a worktree or clone) whose object store
contains the frozen source base; it defaults to the repository that contains
this script, so the generator runs from any cwd. FILE defaults to the tracked
artifact path inside REPO.
"""

from __future__ import annotations

import argparse
import hashlib
import os
import subprocess
import sys

SOURCE_BASE = "f6f51dc66ed19dd08b32d64231741a7752e895d3"
ARTIFACT_RELPATH = "zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv"
SEP = "\x1f"  # unit separator; never appears in commit metadata


def default_repo() -> str:
    # Repository containing this script; no host-specific path is embedded.
    script_dir = os.path.dirname(os.path.abspath(__file__))
    return subprocess.run(
        ["git", "-C", script_dir, "rev-parse", "--show-toplevel"],
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


def parse_args() -> argparse.Namespace:
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    p.add_argument(
        "--repo",
        default=None,
        help="git repository containing the frozen source history "
        "(default: repository containing this script)",
    )
    p.add_argument(
        "--output",
        default=None,
        help="output TSV path (default: <%s> in REPO)" % ARTIFACT_RELPATH,
    )
    args = p.parse_args()
    if args.repo is None:
        args.repo = default_repo()
    if args.output is None:
        args.output = os.path.join(args.repo, ARTIFACT_RELPATH)
    return args


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.run(
        ["git", "-C", repo] + args, check=True, capture_output=True
    ).stdout


def ls_tree_paths(repo: str) -> list[str]:
    out = git(repo, ["ls-tree", "-r", "--name-only", SOURCE_BASE]).decode(
        "utf-8", "surrogateescape"
    )
    paths = [p for p in out.splitlines() if p]
    paths.sort()
    return paths


def last_touch(repo: str, path: str) -> tuple[str, str, str, str]:
    fmt = "%H" + SEP + "%aI" + SEP + "%cI" + SEP + "%s"
    raw = git(repo, ["log", "-1", f"--format={fmt}", SOURCE_BASE, "--", path])
    text = raw.decode("utf-8", "surrogateescape").rstrip("\n")
    parts = text.split(SEP)
    # pad in case subject was empty
    while len(parts) < 4:
        parts.append("")
    commit, author_date, commit_date, subject = parts[0], parts[1], parts[2], SEP.join(parts[3:])
    subject = subject.replace("\t", " ").replace("\r", " ")
    return commit, author_date, commit_date, subject


def main() -> int:
    args = parse_args()
    paths = ls_tree_paths(args.repo)
    lines: list[str] = []
    lines.append("# ZSB-B07 file last-touch provenance")
    lines.append(f"# source_base={SOURCE_BASE}")
    lines.append("# generator=zcode_docs/tools/ZSB-B07/generate.py")
    lines.append("# method=git log -1 --format=%%H/%%aI/%%cI/%%s <source_base> -- <path> (anchored at source base)")
    lines.append("# columns=path\tcommit_sha\tauthor_date\tcommit_date\tsubject")

    commits: set[str] = set()
    for p in paths:
        commit, author_date, commit_date, subject = last_touch(args.repo, p)
        commits.add(commit)
        lines.append("\t".join([p, commit, author_date, commit_date, subject]))

    lines.append("# summary")
    lines.append(f"# path_count={len(paths)}")
    lines.append(f"# distinct_last_touch_commits={len(commits)}")

    body = "".join(line.rstrip() + "\n" for line in lines)
    with open(args.output, "w", encoding="utf-8", newline="\n") as f:
        f.write(body)
    print(f"path_count={len(paths)} distinct_last_touch_commits={len(commits)}")
    print("artifact_sha256=" + hashlib.sha256(body.encode("utf-8")).hexdigest())
    return 0


if __name__ == "__main__":
    sys.exit(main())
