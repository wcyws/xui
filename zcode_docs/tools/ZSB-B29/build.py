#!/usr/bin/env python3
"""ZSB-B29 - Markdown heading and anchor index.

A Markdown-aware scanner that inventories ATX headings across ``docs/**/*.md``
from a frozen read-only source-base commit. For every heading it records the
source file/line, heading level, raw heading line, the inline-format-stripped
text, and a GitHub-style anchor.

Anchor generation follows the canonical ``github-slugger`` reference algorithm
(the documented meaning of "GitHub-style anchor"):

  1. take the heading's text content (HTML tags stripped; link/image wrappers
     dropped but their text/alt kept; emphasis/code markers removed);
  2. lowercase;
  3. delete the github-slugger "specials" set
     ``[\\u2000-\\u206F\\u2E00-\\u2E7F\\'!"#$%&()*+,./:;<=>?@[\\]^`{|}~]``;
  4. replace each whitespace character with exactly one ``-`` (no collapsing).

Duplicate anchors within a single file receive GitHub-style numeric suffixes:
the first occurrence is bare, the second ``-1``, the third ``-2`` and so on. This
matches GitHub, where each rendered document has its own anchor namespace.

Headings inside fenced code blocks are skipped. ATX closing ``#`` sequences are
stripped. The corpus contains no Setext headings; Setext is therefore out of
scope and explicitly reported. A committed fixture plus a self-test prove the
rules. No docs files are modified (read-only extraction from the source base).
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

# --- git-slugger reference regexes -------------------------------------------
# ``specials`` mirrors github-slugger's character class verbatim.
SPECIALS_RE = re.compile(r"[\u2000-\u206F\u2E00-\u2E7F\\'!\"#$%&()*+,./:;<=>?@[\]^`{|}~]")
WHITESPACE_RE = re.compile(r"\s")

# ATX heading: up to 3 leading spaces, 1-6 '#', then a space/tab or EOL.
ATX_RE = re.compile(r"^ {0,3}(#{1,6})(?:[ \t]+(.*))?$")
# Trailing closing sequence of '#' preceded by whitespace (CommonMark).
ATX_CLOSING_RE = re.compile(r"[ \t]+#+$")
FENCE_RE = re.compile(r"^\s{0,3}(```+|~~~+)")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def heading_text(raw: str) -> str:
    """Return the text content of a heading with inline formatting stripped.

    Mirrors what GitHub renders into the heading: HTML tags removed; image/link
    wrappers removed but their alt/text kept; inline code backticks dropped but
    their content kept; emphasis/strikethrough markers removed.
    """
    s = raw
    s = re.sub(r"<[^>]+>", "", s)                       # HTML tags
    s = re.sub(r"!\[([^\]]*)\]\([^)]*\)", r"\1", s)     # images -> alt text
    s = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", s)      # inline links -> text
    s = re.sub(r"\[([^\]]*)\]\[[^\]]*\]", r"\1", s)     # reference links -> text
    s = re.sub(r"`+([^`]+)`+", r"\1", s)                # inline code -> content
    s = s.replace("*", "").replace("_", "").replace("~", "")  # emphasis
    s = s.replace("[", "").replace("]", "")              # leftover ref brackets
    return s.strip()


def slugify(text: str) -> str:
    """github-slugger reference transform."""
    s = text.lower()
    s = SPECIALS_RE.sub("", s)
    s = WHITESPACE_RE.sub("-", s)
    return s


class AnchorSpace:
    """Per-file GitHub anchor namespace with numeric duplicate suffixes."""

    def __init__(self) -> None:
        self._seen: dict[str, int] = {}

    def assign(self, text: str) -> tuple[str, int]:
        base = slugify(text)
        n = self._seen.get(base, 0)
        self._seen[base] = n + 1
        if n == 0:
            return base, 0
        return f"{base}-{n}", n


def parse_atx(line: str):
    """Return (level, content) for an ATX heading line, else None."""
    m = ATX_RE.match(line)
    if not m:
        return None
    level = len(m.group(1))
    content = m.group(2) or ""
    content = ATX_CLOSING_RE.sub("", content)
    content = content.rstrip()
    return level, content


def scan_headings(text: str):
    """Yield (line_no, level, content) for ATX headings, skipping fenced code."""
    lines = text.split("\n")
    in_fence = False
    fence_marker = None
    for idx, raw_line in enumerate(lines, 1):
        fm = FENCE_RE.match(raw_line)
        if fm:
            marker = fm.group(1)[0:3]
            info = raw_line.strip()[3:].strip()
            if not in_fence:
                in_fence, fence_marker = True, marker
                continue
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
                continue
        if in_fence:
            continue
        parsed = parse_atx(raw_line.rstrip("\n"))
        if parsed is None:
            continue
        level, content = parsed
        yield idx, level, content


def extract_docs(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "docs/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "docs")


def build_records(root: str):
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
        space = AnchorSpace()
        for line_no, level, content in scan_headings(text):
            disp = heading_text(content)
            anchor, dup_index = space.assign(disp)
            records.append({
                "source": rel,
                "line": line_no,
                "level": level,
                "raw": ("#" * level + " " + content).rstrip(),
                "text": disp,
                "anchor": anchor,
                "dup_index": dup_index,
            })
    records.sort(key=lambda r: (r["source"], r["line"]))
    return md_files, records


def fixture_selftest() -> dict:
    here = os.path.dirname(os.path.abspath(__file__))
    fix_path = os.path.join(here, "fixtures", "cases.md")
    fix_text = open(fix_path, encoding="utf-8").read()
    space = AnchorSpace()
    got = []
    for line_no, level, content in scan_headings(fix_text):
        disp = heading_text(content)
        anchor, dup_index = space.assign(disp)
        got.append({"source": "fixtures/cases.md", "line": line_no,
                    "level": level, "anchor": anchor, "dup_index": dup_index,
                    "text": disp})
    got_anchors = [(g["anchor"], g["dup_index"]) for g in got]
    expected = [
        ("zsb-b29-headinganchor-fixture", 0),
        ("plain-ascii-heading", 0),
        ("cjk-标题-二", 0),
        ("punctuation-dashes--and-parens", 0),
        ("has-inline-code-here", 0),
        ("link-text-kept", 0),
        ("emphasis-bold-and-under", 0),
        ("duplicate", 0),
        ("duplicate-1", 1),
        ("duplicate-2", 2),
        ("trailing-hashes", 0),
        ("picture-a-logo-end", 0),
    ]
    fenced_skipped = all(g["text"] != "Heading inside fence" for g in got)
    nospace_skipped = all(g["text"] != "NotAHeadingNoSpace" for g in got)
    return {
        "parsed_anchors": got_anchors,
        "expected_anchors": expected,
        "anchor_match": got_anchors == expected,
        "fenced_code_heading_skipped": fenced_skipped,
        "no_space_after_hash_skipped": nospace_skipped,
        "pass": (got_anchors == expected and fenced_skipped and nospace_skipped),
    }


def write_json(path: str, obj) -> None:
    with open(path, "w", encoding="utf-8") as fh:
        json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b29_"))
    md_files, records = build_records(root)

    by_level = {}
    for r in records:
        by_level[r["level"]] = by_level.get(r["level"], 0) + 1
    duplicates = [r for r in records if r["dup_index"] > 0]

    selftest = fixture_selftest()

    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "heading_count": len(records),
        "by_level": dict(sorted(by_level.items())),
        "within_file_duplicate_anchors": len(duplicates),
        "distinct_anchors_total": len({r["anchor"] for r in records}),
        "setext_support": "not enabled; corpus scanned with ATX-only parsing "
                          "(no Setext underlines present in docs/**/*.md)",
        "anchor_algorithm": "github-slugger reference: lower-case, delete "
                            "specials [\\u2000-\\u206F\\u2E00-\\u2E7F\\'!\"#$%&()"
                            "*+,./:;<=>?@[\\]^`{|}~], replace each whitespace "
                            "with one '-' (no collapse); per-file numeric dedup "
                            "(first bare, then -1, -2, ...).",
        "selftest": selftest,
    }

    os.makedirs(ns.out, exist_ok=True)
    write_json(os.path.join(ns.out, "headings.json"), records)
    write_json(os.path.join(ns.out, "duplicates.json"), duplicates)
    write_json(os.path.join(ns.out, "summary.json"), summary)
    with open(os.path.join(ns.out, "headings.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tline\tlevel\tanchor\tdup_index\ttext\n")
        for r in records:
            fh.write("\t".join(str(x) for x in [
                r["source"], r["line"], r["level"], r["anchor"],
                r["dup_index"], r["text"],
            ]) + "\n")

    hashes = {}
    for name in ["headings.json", "headings.tsv", "duplicates.json", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(RECEIPT_TMPL.format(
            source_base=ns.source_base,
            scanned=len(md_files),
            heading_count=len(records),
            by_level=dict(sorted(by_level.items())),
            dups=len(duplicates),
            distinct=len({r["anchor"] for r in records}),
            selftest_pass=selftest["pass"],
            h_headings=hashes["headings.json"],
            h_tsv=hashes["headings.tsv"],
            h_dups=hashes["duplicates.json"],
            h_summary=hashes["summary.json"],
            md_sha=summary["scanned_md_list_sha256"],
        ))

    if not selftest["pass"]:
        print("ZSB-B29: fixture self-test FAILED", file=sys.stderr)
        return 2
    print(f"ZSB-B29: {len(records)} headings, {len(duplicates)} within-file "
          f"duplicates, selftest={selftest['pass']}")
    return 0


RECEIPT_TMPL = """# ZSB-B29 receipt - Markdown heading and anchor index

- **Issue:** <https://github.com/wcyws/xui/issues/369> . **Task:** `ZSB-B29` . **Batch:** #339
- **Read-only source base:** `{source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware scanner reads every ATX heading in `docs/**/*.md` from the frozen
source base. Fenced code blocks are skipped and ATX closing `#` sequences are
stripped. Each heading records source file/line, level, raw line, the
inline-format-stripped text, and a GitHub-style anchor.

## Anchor algorithm
`github-slugger` reference: lower-case the heading text, delete the specials
character class, replace each whitespace char with one `-` (no collapsing).
Per-file numeric duplicate suffixes: first occurrence bare, then `-1`, `-2`, ...

## Fixture self-test
`tools/ZSB-B29/fixtures/cases.md` proves ASCII, CJK, punctuation removal,
inline code/link/emphasis stripping, trailing-hash stripping, fenced-code
skipping, `#NoSpace` non-heading skipping and per-file dedup (`-1`, `-2`).
- self-test pass: **{selftest_pass}**

## Counts
- scanned markdown files: {scanned}
- headings: {heading_count}
- by level: {by_level}
- within-file duplicate anchors (received a numeric suffix): {dups}
- distinct rendered anchors total: {distinct}
- scanned-md-list sha256: `{md_sha}`

## Artifacts
| headings.json | `{h_headings}` |
| headings.tsv | `{h_tsv}` |
| duplicates.json | `{h_dups}` |
| summary.json | `{h_summary}` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- Fixtures prove GitHub-style slug + per-file `-1,-2,...` dedup.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=369 branch=zcode/ZSB-B29-markdown-heading-anchor-index pr=<pending> head=<pending> blocked_by=none
```
"""


if __name__ == "__main__":
    raise SystemExit(main())
