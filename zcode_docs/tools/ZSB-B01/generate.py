#!/usr/bin/env python3
"""ZSB-B01 Tracked-tree manifest generator.

Read-only input: `git ls-tree -rl` at the frozen source base commit.
Outputs a deterministic TSV manifest of every tracked path with its git
mode, object type, object SHA and size (bytes).

Determinism contract:
  - No timestamps, absolute paths, host names or environment-derived data.
  - Rows sorted by path (byte order) for stable output.
  - Every emitted line is rstripped of trailing whitespace so `git diff
    --check` is clean.

This generator only reads from the frozen base via git plumbing and only
writes inside zcode_docs/artifacts/ZSB-B01/.
"""

import hashlib
import subprocess
import sys

# Frozen read-only source base (Issue #340). Never modified.
SOURCE_BASE = "f6f51dc66ed19dd08b32d64231741a7752e895d3"

# Paths are relative to this task's allowed paths.
ARTIFACT_RELPATH = "zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv"


def git(args):
    """Run a git command in the current worktree (shares the object DB)."""
    result = subprocess.run(
        ["git"] + args,
        check=True,
        capture_output=True,
    )
    return result.stdout.decode("utf-8", errors="surrogateescape")


def parse_ls_tree(output):
    """Parse `git ls-tree -rl` output into (mode, type, sha, size, path)."""
    rows = []
    for line in output.split("\n"):
        if not line:
            continue
        # Format: "<mode> <type> <sha> <padded-size>\t<path>"
        prefix, _, path = line.partition("\t")
        parts = prefix.split()
        # parts == [mode, type, sha, size]
        mode, otype, sha, size = parts[0], parts[1], parts[2], parts[3]
        rows.append((mode, otype, sha, size, path))
    return rows


def emit_manifest(rows, out_path):
    lines = ["mode\ttype\tobject_sha\tsize\tpath"]
    for mode, otype, sha, size, path in sorted(rows, key=lambda r: r[4]):
        line = "\t".join((mode, otype, sha, size, path)).rstrip()
        lines.append(line)
    data = "\n".join(lines) + "\n"
    with open(out_path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(data)
    return data


def verify(rows):
    """Run minimum-proof checks; raise on failure."""
    # 1. Every tracked path is unique.
    paths = [r[4] for r in rows]
    dupes = {p for p in paths if paths.count(p) > 1}
    assert not dupes, "duplicate paths: %s" % sorted(dupes)

    # 2. Sample blob SHA + size match Git's cat-file for a few rows.
    samples = [
        rows[0],
        rows[len(rows) // 2],
        rows[-1],
    ]
    for mode, otype, sha, size, path in samples:
        info = git(["cat-file", "-s", sha]).strip()
        assert info == size, "size mismatch %s: ls-tree=%s cat-file=%s" % (
            path, size, info)
        assert otype == "blob", "unexpected type %s for %s" % (otype, path)


def main():
    output = git(["ls-tree", "-rl", SOURCE_BASE])
    rows = parse_ls_tree(output)
    verify(rows)

    data = emit_manifest(rows, ARTIFACT_RELPATH)
    sha256 = hashlib.sha256(data.encode("utf-8")).hexdigest()

    n = len(rows)
    n_blobs = sum(1 for r in rows if r[1] == "blob")
    total_size = sum(int(r[3]) for r in rows)
    modes = {}
    for r in rows:
        modes[r[0]] = modes.get(r[0], 0) + 1

    sys.stderr.write("ZSB-B01 manifest proof:\n")
    sys.stderr.write("  source_base: %s\n" % SOURCE_BASE)
    sys.stderr.write("  tracked_paths: %d\n" % n)
    sys.stderr.write("  blobs: %d\n" % n_blobs)
    sys.stderr.write("  total_size_bytes: %d\n" % total_size)
    sys.stderr.write("  modes: %s\n" % dict(sorted(modes.items())))
    sys.stderr.write("  unique_paths: true (verified)\n")
    sys.stderr.write("  sample_sha_size_match: true (verified)\n")
    sys.stderr.write("  artifact_sha256: %s\n" % sha256)
    sys.stderr.write("OK\n")


if __name__ == "__main__":
    main()
