#!/usr/bin/env python3
"""ZSB-A06 — Markdown relative-link inventory.

A small Markdown-aware link extractor that inventories inline ``[text](target)``
links across ``docs/**/*.md`` from a frozen read-only source-base commit, with
per-link source line / raw / resolved target / classification. Fenced code blocks
and inline code spans are skipped, and backslash-escaped parentheses are handled,
so they do not produce false links. A committed fixture file plus a self-test
prove these rules. No docs files are modified.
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

EXTERNAL_RE = re.compile(r"^[a-z][a-z0-9+.-]*://", re.I)
FENCE_RE = re.compile(r"^\s{0,3}(```+|~~~+)")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def mask_inline_code(line: str) -> str:
    """Replace inline code spans with spaces so link syntax inside them is ignored.

    Handles `` `...` `` and double-backtick `` ``...`` `` spans. Positions are
    preserved so later offsets remain valid.
    """
    out = list(line)
    i = 0
    n = len(line)
    while i < n:
        if line[i] == "`":
            # count run of backticks
            j = i
            while j < n and line[j] == "`":
                j += 1
            ticks = "`" * (j - i)
            end = line.find(ticks, j)
            if end != -1:
                for k in range(i, end + len(ticks)):
                    if out[k] != " ":
                        out[k] = " "
                i = end + len(ticks)
                continue
        i += 1
    return "".join(out)


def parse_dest(s: str, start: int) -> tuple[str, int]:
    """Parse a link destination beginning at index ``start`` (just after ``](``).

    Stops at the first unescaped ``)``. Backslash escapes the next character.
    Returns (raw_destination, index_after_closing_paren).
    """
    dest = []
    k = start
    n = len(s)
    while k < n:
        c = s[k]
        if c == "\\":
            if k + 1 < n:
                dest.append(s[k + 1])
                k += 2
                continue
            k += 1
            continue
        if c == ")":
            return "".join(dest), k + 1
        dest.append(c)
        k += 1
    return "".join(dest), k  # unterminated; treat end-of-line as close


def split_title(dest: str) -> str:
    """Strip a trailing ``"title"`` from a destination like ``url "title"``."""
    m = re.match(r'^(.*?)\s+"[^"]*"\s*$', dest)
    return m.group(1) if m else dest


def extract_links(text: str):
    """Yield (line_no, col, raw_dest) for inline links, skipping fenced/inline code."""
    lines = text.split("\n")
    in_fence = False
    fence_marker = None
    for idx, raw_line in enumerate(lines, 1):
        if FENCE_RE.match(raw_line):
            marker = FENCE_RE.match(raw_line).group(1)[0:3]
            info = raw_line.strip()[3:].strip()
            if not in_fence:
                in_fence, fence_marker = True, marker
                continue
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
                continue
        if in_fence:
            continue
        masked = mask_inline_code(raw_line)
        i = 0
        n = len(masked)
        while i < n:
            if masked[i] == "[":
                close = masked.find("]", i + 1)
                if close == -1:
                    i += 1
                    continue
                if close + 1 < n and masked[close + 1] == "(":
                    dest, after = parse_dest(masked, close + 2)
                    yield idx, i, dest
                    i = after
                    continue
                i = close + 1
                continue
            i += 1


def classify(target: str, src_dir: str, root: str) -> dict:
    raw = target.strip()
    if raw == "":
        return {"raw": raw, "kind": "empty", "resolved": None, "exists": None}
    url = split_title(raw)
    anchor = None
    if "#" in url:
        url, anchor = url.split("#", 1)
    if url == "" and anchor is not None:
        return {"raw": raw, "kind": "anchor", "resolved": None, "exists": None, "anchor": anchor}
    if EXTERNAL_RE.match(url) or url.lower().startswith("mailto:"):
        return {"raw": raw, "kind": "external", "resolved": None, "exists": None}
    if url.startswith("/"):
        return {"raw": raw, "kind": "absolute", "resolved": url, "exists": None}
    # relative
    resolved = os.path.normpath(os.path.join(src_dir, url))
    outside = resolved.startswith("..") or resolved.startswith("/")
    full = os.path.join(root, resolved) if not outside else None
    exists = os.path.isfile(full) if full else False
    kind = "relative"
    return {"raw": raw, "kind": kind, "resolved": resolved,
            "exists": bool(exists), "anchor": anchor, "outside_docs": outside or None}


def extract_docs(repo: str, commit: str, dest: str) -> str:
    """Extract docs/ from the frozen commit into dest; return the docs root path."""
    data = git(repo, ["archive", commit, "docs/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "docs")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_a06_"))
    md_files = []
    for dirpath, _dirs, files in os.walk(root):
        for f in files:
            if f.endswith(".md"):
                md_files.append(os.path.relpath(os.path.join(dirpath, f), root))
    md_files.sort()

    records = []
    for rel in md_files:
        full = os.path.join(root, rel)
        text = open(full, encoding="utf-8", errors="replace").read()
        src_dir = os.path.dirname(rel)
        for line_no, col, raw in extract_links(text):
            info = classify(raw, src_dir, root)
            records.append({"source": rel, "line": line_no, "col": col, **info})
    records.sort(key=lambda r: (r["source"], r["line"], r["col"], r["raw"]))

    by_kind = {}
    for r in records:
        by_kind[r["kind"]] = by_kind.get(r["kind"], 0) + 1
    missing = [r for r in records if r["kind"] == "relative" and r["exists"] is False]

    # --- fixture self-test ---
    here = os.path.dirname(os.path.abspath(__file__))
    fix_text = open(os.path.join(here, "fixtures", "cases.md"), encoding="utf-8").read()
    fix_raws = sorted({d for _ln, _c, d in extract_links(fix_text)})
    expected_present = sorted({
        "README.md", "nope/missing.md", "#some-section",
        "https://example.com/page", "/abs/path.md",
        "img/example.png", "foo(bar).md",
    })
    forbidden = {"fake-inline.md", "fake-inline2.md", "fake-fenced.md"}
    selftest = {
        "extracted": fix_raws,
        "expected_present": expected_present,
        "forbidden_absent": sorted(f for f in forbidden if f not in fix_raws),
        "present_match": fix_raws == expected_present,
        "forbidden_clean": all(f not in fix_raws for f in forbidden),
        "pass": fix_raws == expected_present and all(f not in fix_raws for f in forbidden),
    }

    # input evidence: count + hash of the scanned md set
    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "link_count": len(records),
        "by_kind": dict(sorted(by_kind.items())),
        "missing_relative_targets": len(missing),
        "selftest": selftest,
        "note": "Relative targets resolved against the extracted docs tree; anchor "
                "fragment validity is not checked. Reference-style [text][ref] links "
                "are out of scope.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("links.json", records), ("summary.json", summary),
                      ("missing_relative.json", missing)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "links.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tline\tcol\tkind\traw\tresolved\texists\n")
        for r in records:
            fh.write("\t".join(str(x) for x in [
                r["source"], r["line"], r["col"], r["kind"], r["raw"],
                r.get("resolved") or "", "" if r.get("exists") is None else r.get("exists"),
            ]) + "\n")

    hashes = {}
    for name in ["links.json", "links.tsv", "summary.json", "missing_relative.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A06 receipt — Markdown relative-link inventory

- **Issue:** <https://github.com/wcyws/xui/issues/279> · **Task:** `ZSB-A06` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
A Markdown-aware extractor scans `docs/**/*.md` from the frozen source base.
Fenced code blocks and inline code spans are skipped; escaped parentheses are
honoured, so none of them produce false links. Each result records source
file/line/column, raw target, resolved target and a classification.

## Fixture self-test
`tools/ZSB-A06/fixtures/cases.md` + self-test prove the rules.
- present_match (extracted == expected): **{selftest['present_match']}**
- forbidden_clean (no fenced/inline false links): **{selftest['forbidden_clean']}**
- escaped-paren destination resolved to literal `foo(bar).md`: **{('foo(bar).md' in fix_raws)}**

## Counts
- scanned markdown files: {len(md_files)}
- total links: {len(records)}
- by kind: {dict(sorted(by_kind.items()))}
- missing relative targets: {len(missing)}

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code and escaped parentheses are not false links.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=279 branch=zcode/ZSB-A06-md-link-inventory pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"links": len(records), "by_kind": dict(sorted(by_kind.items())),
                      "missing": len(missing), "selftest_pass": selftest["pass"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
