#!/usr/bin/env python3
"""ZSB-B03 Executable and shebang inventory generator.

Read-only inputs at the frozen source base commit:
  - git tree modes (`git ls-tree -rl`);
  - the first line of every tracked file.

It produces two stable-sorted inventories:
  - executable-files.tsv : every mode 100755 file (path, mode, object_sha, size);
  - shebang-files.tsv    : every file whose first line starts with `#!`
                           (path, mode, object_sha, shebang).

No tracked file is ever executed; the generator only reads git objects via
plumbing (git cat-file).

Determinism contract:
  - No timestamps, absolute paths, host names or environment-derived data.
  - Outputs sorted (stable); every emitted line rstripped of trailing
    whitespace so `git diff --check` is clean; two runs are byte-identical.

Definitions:
  - executable : tree entry mode == 100755.
  - shebang    : the first line of a blob, where the line (decoded as UTF-8
    with surrogateescape) begins with the two characters `#!`. The recorded
    shebang value is that first line with trailing whitespace removed.
"""

import hashlib
import subprocess
import sys

SOURCE_BASE = "f6f51dc66ed19dd08b32d64231741a7752e895d3"

ART_DIR = "zcode_docs/artifacts/ZSB-B03"
EXEC_OUT = ART_DIR + "/executable-files.tsv"
SHEBANG_OUT = ART_DIR + "/shebang-files.tsv"

EXEC_MODE = "100755"


def git_bytes(args):
    return subprocess.run(["git"] + args, check=True, capture_output=True).stdout


def git_text(args):
    return git_bytes(args).decode("utf-8", errors="surrogateescape")


def list_entries():
    """Return list of (mode, sha, size, path) for every tracked blob."""
    out = git_text(["ls-tree", "-rl", SOURCE_BASE])
    entries = []
    for line in out.split("\n"):
        if not line:
            continue
        prefix, _, path = line.partition("\t")
        parts = prefix.split()
        mode, otype, sha, size = parts[0], parts[1], parts[2], parts[3]
        if otype != "blob":
            continue
        entries.append((mode, sha, int(size), path))
    return entries


def first_line(sha):
    data = git_bytes(["cat-file", "blob", sha])
    nl = data.find(b"\n")
    first = data if nl == -1 else data[:nl]
    return first.decode("utf-8", errors="surrogateescape")


def write_tsv(path, header, rows):
    lines = [header]
    for row in rows:
        lines.append("\t".join(str(c) for c in row).rstrip())
    data = "\n".join(lines) + "\n"
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(data)
    return data


def main():
    entries = list_entries()

    exec_rows = []   # (path, mode, object_sha, size)
    shebang_rows = []  # (path, mode, object_sha, shebang)
    for mode, sha, size, path in entries:
        if mode == EXEC_MODE:
            exec_rows.append((path, mode, sha, size))
        first = first_line(sha)
        if first.startswith("#!"):
            shebang = first.rstrip()
            # A tab inside the shebang would break TSV field boundaries; real
            # shebangs never contain tabs. Guard determinism explicitly.
            assert "\t" not in shebang, "tab in shebang for %s" % path
            shebang_rows.append((path, mode, sha, shebang))

    exec_rows.sort(key=lambda r: r[0])
    shebang_rows.sort(key=lambda r: r[0])

    exec_data = write_tsv(EXEC_OUT, "path\tmode\tobject_sha\tsize", exec_rows)
    shebang_data = write_tsv(SHEBANG_OUT, "path\tmode\tobject_sha\tshebang",
                             shebang_rows)

    # cross-check: every executable's mode is 100755; no duplicates.
    assert all(r[1] == EXEC_MODE for r in exec_rows)
    assert len({r[0] for r in exec_rows}) == len(exec_rows)
    assert len({r[0] for r in shebang_rows}) == len(shebang_rows)

    exec_sha = hashlib.sha256(exec_data.encode("utf-8")).hexdigest()
    shebang_sha = hashlib.sha256(shebang_data.encode("utf-8")).hexdigest()

    # how many executables also carry a shebang
    exec_paths = {r[0] for r in exec_rows}
    shebang_paths = {r[0] for r in shebang_rows}
    exec_with_shebang = exec_paths & shebang_paths

    sys.stderr.write("ZSB-B03 exec/shebang proof:\n")
    sys.stderr.write("  source_base: %s\n" % SOURCE_BASE)
    sys.stderr.write("  executable_files (100755): %d\n" % len(exec_rows))
    sys.stderr.write("  shebang_files: %d\n" % len(shebang_rows))
    sys.stderr.write("  executables_with_shebang: %d\n" % len(exec_with_shebang))
    sys.stderr.write("  stable_sorted: true\n")
    sys.stderr.write("  executed_any_file: false\n")
    sys.stderr.write("  executable_files_sha256: %s\n" % exec_sha)
    sys.stderr.write("  shebang_files_sha256: %s\n" % shebang_sha)
    sys.stderr.write("OK\n")


if __name__ == "__main__":
    main()
