#!/usr/bin/env python3
"""ZSB-B02 Text metrics inventory generator.

Read-only input: every git-tracked blob at the frozen source base commit.
For each text file it records path / bytes / lines / extension. Binary
files are explicitly detected and excluded.

Determinism contract:
  - No timestamps, absolute paths, host names or environment-derived data.
  - Outputs sorted for stable output; every line rstripped of trailing
    whitespace so `git diff --check` is clean.
  - Two runs produce byte-identical artifacts.

Definitions (documented for stable interpretation):
  - bytes : blob length in bytes (== `git cat-file -s`).
  - lines : count of 0x0A (LF) bytes in the blob (matches `wc -l`).
  - extension : substring after the last '.' of the basename, without the
    leading dot, original case; empty when the basename has no such
    suffix (dotfiles like `.gitignore` and extensionless names map to "").
  - binary : a blob is binary if it contains a 0x00 (NUL) byte anywhere
    (git's own binary heuristic); such files are excluded from the text
    metrics and listed in binary-excluded.tsv.

The generator reads git objects via plumbing only and writes only inside
zcode_docs/artifacts/ZSB-B02/.
"""

import hashlib
import os
import subprocess
import sys

SOURCE_BASE = "f6f51dc66ed19dd08b32d64231741a7752e895d3"

ART_DIR = "zcode_docs/artifacts/ZSB-B02"
TEXT_OUT = ART_DIR + "/text-metrics.tsv"
BIN_OUT = ART_DIR + "/binary-excluded.tsv"
EXT_OUT = ART_DIR + "/extension-summary.tsv"


def git_bytes(args):
    return subprocess.run(["git"] + args, check=True, capture_output=True).stdout


def git_text(args):
    return git_bytes(args).decode("utf-8", errors="surrogateescape")


def list_blobs():
    """Return list of (sha, size, path) for every tracked blob."""
    out = git_text(["ls-tree", "-rl", SOURCE_BASE])
    blobs = []
    for line in out.split("\n"):
        if not line:
            continue
        prefix, _, path = line.partition("\t")
        parts = prefix.split()
        mode, otype, sha, size = parts[0], parts[1], parts[2], parts[3]
        if otype != "blob":
            continue
        blobs.append((sha, int(size), path))
    return blobs


def extension_of(path):
    base = path.rsplit("/", 1)[-1]
    ext = os.path.splitext(base)[1]
    return ext[1:] if ext.startswith(".") else ext


def measure(sha, size):
    data = git_bytes(["cat-file", "blob", sha])
    assert len(data) == size, "size mismatch sha=%s len=%d size=%d" % (
        sha, len(data), size)
    binary = b"\x00" in data
    lines = data.count(b"\n")
    return binary, lines


def write_tsv(path, header, rows):
    lines = [header]
    for row in rows:
        lines.append("\t".join(str(c) for c in row).rstrip())
    data = "\n".join(lines) + "\n"
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(data)
    return data


def main():
    blobs = list_blobs()

    text_rows = []   # (path, bytes, lines, extension)
    bin_rows = []    # (path, bytes, reason)
    for sha, size, path in blobs:
        binary, lines = measure(sha, size)
        if binary:
            bin_rows.append((path, size, "nul_byte"))
        else:
            text_rows.append((path, size, lines, extension_of(path)))

    text_rows.sort(key=lambda r: r[0])
    bin_rows.sort(key=lambda r: r[0])

    # extension is column 2 (never the trailing column) so that an empty
    # extension does not produce a trailing tab after rstrip; bytes/lines are
    # always non-empty integers and stay last for clean, uniform 4-col rows.
    text_data = write_tsv(TEXT_OUT, "path\textension\tbytes\tlines",
                          [(p, e, b, l) for (p, b, l, e) in text_rows])
    bin_data = write_tsv(BIN_OUT, "path\tbytes\treason", bin_rows)

    # Extension summary: per extension -> files, bytes, lines.
    ext_agg = {}
    for path, size, lines, ext in text_rows:
        a = ext_agg.setdefault(ext, [0, 0, 0])
        a[0] += 1
        a[1] += size
        a[2] += lines
    ext_rows = [(ext, agg[0], agg[1], agg[2]) for ext, agg in ext_agg.items()]
    ext_rows.sort(key=lambda r: r[0])
    ext_data = write_tsv(EXT_OUT, "extension\tfiles\tbytes\tlines", ext_rows)

    # ---- proof / self-checks ----
    total_files = len(blobs)
    text_files = len(text_rows)
    bin_files = len(bin_rows)
    total_bytes = sum(r[1] for r in text_rows)
    total_lines = sum(r[2] for r in text_rows)

    # summaries must equal per-file totals
    assert text_files + bin_files == total_files, "file count mismatch"
    assert sum(r[1] for r in ext_rows) == text_files, "ext file sum"
    assert sum(r[2] for r in ext_rows) == total_bytes, "ext bytes sum"
    assert sum(r[3] for r in ext_rows) == total_lines, "ext lines sum"

    text_sha = hashlib.sha256(text_data.encode("utf-8")).hexdigest()
    bin_sha = hashlib.sha256(bin_data.encode("utf-8")).hexdigest()
    ext_sha = hashlib.sha256(ext_data.encode("utf-8")).hexdigest()

    sys.stderr.write("ZSB-B02 text metrics proof:\n")
    sys.stderr.write("  source_base: %s\n" % SOURCE_BASE)
    sys.stderr.write("  total_files: %d\n" % total_files)
    sys.stderr.write("  text_files: %d\n" % text_files)
    sys.stderr.write("  binary_files: %d\n" % bin_files)
    sys.stderr.write("  total_bytes: %d\n" % total_bytes)
    sys.stderr.write("  total_lines: %d\n" % total_lines)
    sys.stderr.write("  extension_kinds: %d\n" % len(ext_rows))
    sys.stderr.write("  summaries_equal_per_file_totals: true\n")
    sys.stderr.write("  text_metrics_sha256: %s\n" % text_sha)
    sys.stderr.write("  binary_excluded_sha256: %s\n" % bin_sha)
    sys.stderr.write("  extension_summary_sha256: %s\n" % ext_sha)
    sys.stderr.write("OK\n")


if __name__ == "__main__":
    main()
