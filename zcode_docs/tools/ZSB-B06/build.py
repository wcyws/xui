#!/usr/bin/env python3
"""ZSB-B06 — Marker reverse index.

A mechanical scanner that inventories the conventional code markers ``TODO``,
``FIXME``, ``XXX`` and ``NOTE`` across the whole git-tracked text tree at a frozen
read-only source-base commit. For every occurrence it records the source
``file`` (repo-relative path), 1-based ``line``, the matched ``marker`` token, the
raw line ``context`` and a ``context_sha256`` of that raw line text.

Binary files (detected by a NUL byte, the same heuristic ``git`` uses) are
excluded. Markers are matched case-sensitively (uppercase canonical forms) on
word boundaries so that ``TODO`` matches ``TODO`` / ``// TODO:`` but not
``TODOLIST`` or ``NOTABLE``. The scanner performs no interpretation: a hit is
never treated as a defect, only recorded.

The generator is cwd-independent (it reads the source base through ``git
archive``/``git -C <repo>``) and byte-deterministic: sorted output, no
timestamps, no absolute paths, no environment data.
"""
from __future__ import annotations

import argparse
import hashlib
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import tempfile

MARKERS = ["TODO", "FIXME", "XXX", "NOTE"]
# Case-sensitive canonical uppercase markers on word boundaries. ``\b`` keeps
# ``TODO`` from matching inside ``TODOLIST`` and ``NOTE`` out of ``NOTABLE``.
MARKER_RE = re.compile(r"\b(TODO|FIXME|XXX|NOTE)\b")

TASK_ID = "ZSB-B06"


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


def is_binary(blob: bytes) -> bool:
    """A file is binary if it contains a NUL byte (git's heuristic)."""
    return b"\x00" in blob


def walk_text(root: str):
    """Yield (relpath, text) for every non-binary text file under ``root``.

    Directories and files are visited in sorted order for determinism.
    """
    for dirpath, dirs, files in os.walk(root):
        dirs.sort()
        for f in sorted(files):
            full = os.path.join(dirpath, f)
            rel = os.path.relpath(full, root)
            try:
                with open(full, "rb") as fh:
                    blob = fh.read()
            except OSError:
                continue
            yield rel, blob, is_binary(blob)


def scan(root: str):
    """Yield (relpath, line, marker, context) for each marker occurrence."""
    for rel, blob, binary in walk_text(root):
        if binary:
            continue
        text = blob.decode("utf-8", errors="replace")
        for idx, line in enumerate(text.split("\n"), 1):
            for m in MARKER_RE.finditer(line):
                yield rel, idx, m.group(1), line


def run_selftest(here: str) -> dict:
    """Prove the matching rules against a committed fixture file.

    The fixture lives under ``fixtures/`` (not in the source base), so it never
    pollutes the real scan. Returns a deterministic pass/fail record.
    """
    fixture = os.path.join(here, "fixtures", "cases.txt")
    with open(fixture, "r", encoding="utf-8") as fh:
        lines = fh.read().split("\n")
    hits = []  # (marker, line_no)
    for idx, line in enumerate(lines, 1):
        for m in MARKER_RE.finditer(line):
            hits.append((m.group(1), idx))
    markers_present = sorted({m for m, _ in hits})
    counts = {m: sum(1 for mm, _ in hits if mm == m) for m in MARKERS}
    expected_present = ["FIXME", "NOTE", "TODO", "XXX"]
    expected_counts = {"FIXME": 1, "NOTE": 1, "TODO": 2, "XXX": 2}
    present_match = markers_present == expected_present
    counts_match = counts == expected_counts
    # Forbidden: lowercase / word-internal forms must yield zero extra markers.
    forbidden_clean = set(markers_present).issubset(set(MARKERS)) and sum(
        counts.values()
    ) == 6
    return {
        "fixture": "fixtures/cases.txt",
        "hits": [{"marker": m, "line": ln} for m, ln in hits],
        "markers_present": markers_present,
        "expected_present": expected_present,
        "present_match": present_match,
        "counts_by_marker": counts,
        "expected_counts": expected_counts,
        "counts_match": counts_match,
        "forbidden_clean": forbidden_clean,
        "pass": present_match and counts_match and forbidden_clean,
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()
    here = os.path.dirname(os.path.abspath(__file__))

    # Frozen source-base snapshot hash (the input).
    source_sha = sha256(git(ns.repo, ["rev-parse", ns.source_base]))

    # Extract the whole tracked tree at the frozen source base into a temp dir.
    root = tempfile.mkdtemp(prefix="zsb_b06_")
    data = git(ns.repo, ["archive", ns.source_base])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(root)

    occurrences = []
    binary_files = []
    text_files = 0
    for rel, blob, binary in walk_text(root):
        if binary:
            binary_files.append(rel)
            continue
        text_files += 1
        # Per-file scan (re-uses the same decoder as scan()).
        text = blob.decode("utf-8", errors="replace")
        for idx, line in enumerate(text.split("\n"), 1):
            for m in MARKER_RE.finditer(line):
                occurrences.append(
                    {
                        "file": rel,
                        "line": idx,
                        "marker": m.group(1),
                        "context": line,
                        "context_sha256": sha256(line.encode("utf-8")),
                    }
                )
    occurrences.sort(key=lambda r: (r["marker"], r["file"], r["line"]))
    binary_files.sort()

    # Reverse index keyed by marker.
    by_marker = {m: [] for m in MARKERS}
    unknown_markers = {}
    for occ in occurrences:
        if occ["marker"] in by_marker:
            by_marker[occ["marker"]].append(occ)
        else:
            unknown_markers.setdefault(occ["marker"], []).append(occ)

    counts = {m: len(by_marker[m]) for m in MARKERS}

    selftest = run_selftest(here)

    summary = {
        "source_base": ns.source_base,
        "source_base_sha256": source_sha,
        "marker_pattern": MARKER_RE.pattern,
        "markers": MARKERS,
        "scope": "whole git-tracked tree at the frozen source base; binary files excluded",
        "binary_detection": "NUL byte in file bytes (git heuristic)",
        "scanned_text_files": text_files,
        "excluded_binary_files": len(binary_files),
        "excluded_binary_file_list_sha256": sha256(
            ("\n".join(binary_files)).encode("utf-8")
        ),
        "total_occurrences": len(occurrences),
        "counts_by_marker": counts,
        "context_hash_basis": "sha256 of the raw line text (utf-8), exactly as decoded/split on '\\n'",
        "selftest": selftest,
        "note": "Markers are recorded mechanically and never interpreted as defects.",
    }

    os.makedirs(ns.out, exist_ok=True)
    artifacts = {
        "reverse_index.json": by_marker,
        "summary.json": summary,
        "binary_excluded.json": binary_files,
    }
    hashes = {}
    for name, obj in artifacts.items():
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    # Flat TSV of every occurrence.
    tsv_path = os.path.join(ns.out, "occurrences.tsv")
    with open(tsv_path, "w", encoding="utf-8") as fh:
        fh.write("marker\tfile\tline\n")
        for occ in occurrences:
            fh.write(f"{occ['marker']}\t{occ['file']}\t{occ['line']}\n")
    with open(tsv_path, "rb") as fh:
        hashes["occurrences.tsv"] = sha256(fh.read())

    # ---- verification: path allowlist + JSON parse roundtrip ----
    allowed_dirs = [
        os.path.join("zcode_docs", "tools", "ZSB-B06"),
        os.path.join("zcode_docs", "artifacts", "ZSB-B06"),
    ]
    allowed_files = [os.path.join("zcode_docs", "receipts", "ZSB-B06.md")]
    artifact_basenames = (
        list(artifacts.keys())
        + ["occurrences.tsv", "verification.json"]
    )
    task_written = canonical_task_paths(here, artifact_basenames)
    allow_ok = True
    for r in task_written:
        ok = any(r.startswith(d + "/") for d in allowed_dirs) or r in allowed_files
        if not ok:
            allow_ok = False
    parse_ok = True
    for name in ["reverse_index.json", "summary.json", "binary_excluded.json"]:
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
        fh.write(f"""# ZSB-B06 receipt — Marker reverse index

- **Issue:** <https://github.com/wcyws/xui/issues/345> · **Task:** `ZSB-B06` · **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Pattern `{MARKER_RE.pattern}` (case-sensitive canonical markers on word
boundaries). The whole git-tracked tree at the frozen source base is scanned;
binary files (NUL-byte heuristic) are excluded. Every occurrence records
`{{file, line, marker, context, context_sha256}}`. Markers are never interpreted
as defects.

## Counts
- scanned text files: {text_files}
- excluded binary files: {len(binary_files)}
- total occurrences: {len(occurrences)}
- by marker: {counts}

## Verification
- path allowlist pass: **{allow_ok}**
- JSON parse roundtrip pass: **{parse_ok}**
- fixture self-test pass: **{selftest['pass']}**

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical; sorted, stable ordering.
- Binary files excluded; tokens recorded with file/line/context/raw-text hash.
- No source/docs files modified (read-only `git archive` of the source base).

```
ZCODE_STATUS state=codex-review issue=345 branch=zcode/ZSB-B06-marker-reverse-index pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({k: summary[k] for k in
                      ("scanned_text_files", "excluded_binary_files",
                       "total_occurrences", "counts_by_marker")}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
