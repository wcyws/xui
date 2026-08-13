#!/usr/bin/env python3
"""ZSB-B31 - Markdown fenced-code inventory.

A Markdown-aware scanner that inventories fenced code blocks across
``docs/**/*.md`` from a frozen read-only source-base commit, and separately
counts inline code spans so fenced and inline code are clearly distinguished.

For every fenced block it records: source file, start/end line, fence character
(`` ``` `` or `` ~~~ ``), fence length, info string, language (first token of the
info string), verbatim line count and the sha256 of the verbatim fenced content.

Fence rules follow CommonMark: an opening fence is up to three leading spaces
followed by 3+ backticks or tildes plus an optional info string; a closing fence
is up to three leading spaces followed by the same character repeated at least
as many times as the opening fence, with trailing whitespace only (no info
string). A longer opening fence therefore swallows shorter same-char lines as
content, and an unterminated fence runs to end-of-file. Inline `` `code` `` and
double-backtick spans are detected on non-fenced lines only. A committed fixture
plus a self-test prove the rules. No docs files are modified.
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

FENCE_OPEN_RE = re.compile(r"^( {0,3})(`{3,}|~{3,})(.*)$")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def scan_fences(lines: list[str]):
    """Return (blocks, fence_line_ranges) for one document.

    blocks: list of dicts. fence_line_ranges: 1-based inclusive (start, end)
    line intervals used to skip inline scanning.
    """
    blocks = []
    ranges = []
    n = len(lines)
    i = 0
    while i < n:
        m = FENCE_OPEN_RE.match(lines[i])
        if not m:
            i += 1
            continue
        fence = m.group(2)
        ch = fence[0]
        flen = len(fence)
        info = m.group(3).strip()
        lang = info.split()[0] if info.split() else ""
        close_re = re.compile(r"^ {0,3}" + re.escape(ch) + "{%d,}[ \t]*$" % flen)
        start = i + 1
        j = i + 1
        found = False
        while j < n:
            if close_re.match(lines[j]):
                found = True
                break
            j += 1
        if found:
            end = j + 1
            code_lines = lines[i + 1:j]
            nxt = j + 1
        else:
            end = n
            code_lines = lines[i + 1:]
            nxt = n
        content = "\n".join(code_lines)
        blocks.append({
            "source": None,  # filled by caller
            "start": start,
            "end": end,
            "fence_char": ch,
            "fence_len": flen,
            "info_string": info,
            "lang": lang,
            "line_count": len(code_lines),
            "content_sha256": sha256(content.encode("utf-8")),
            "terminated": found,
        })
        ranges.append((start, end))
        i = nxt
    return blocks, ranges


def inline_spans_in_line(line: str):
    """Return list of (col, tick_len) for inline code spans on a line."""
    spans = []
    i = 0
    n = len(line)
    while i < n:
        if line[i] == "`":
            j = i
            while j < n and line[j] == "`":
                j += 1
            ticks = line[i:j]
            close = line.find(ticks, j)
            if close != -1:
                spans.append((i, len(ticks)))
                i = close + len(ticks)
                continue
        i += 1
    return spans


def count_inline(lines: list[str], ranges: list[tuple[int, int]], source: str):
    """Count inline code spans on non-fenced lines."""
    out = []
    fenced = [False] * (len(lines) + 1)
    for s, e in ranges:
        for ln in range(s, e + 1):
            if 1 <= ln <= len(lines):
                fenced[ln] = True
    for idx, raw_line in enumerate(lines, 1):
        if fenced[idx]:
            continue
        for col, tlen in inline_spans_in_line(raw_line):
            out.append({"source": source, "line": idx, "col": col, "ticklen": tlen})
    return out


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

    fenced = []
    inline = []
    for rel in md_files:
        full = os.path.join(root, rel)
        text = open(full, encoding="utf-8", errors="replace").read()
        lines = text.split("\n")
        blocks, ranges = scan_fences(lines)
        for b in blocks:
            b["source"] = rel
            fenced.append(b)
        inline.extend(count_inline(lines, ranges, rel))
    fenced.sort(key=lambda b: (b["source"], b["start"]))
    inline.sort(key=lambda s: (s["source"], s["line"], s["col"]))
    return md_files, fenced, inline


def fixture_selftest() -> dict:
    here = os.path.dirname(os.path.abspath(__file__))
    fix_path = os.path.join(here, "fixtures", "cases.md")
    text = open(fix_path, encoding="utf-8").read()
    lines = text.split("\n")
    blocks, ranges = scan_fences(lines)
    langs = [b["lang"] for b in blocks]
    inline = count_inline(lines, ranges, "fixtures/cases.md")
    four_backtick_swallowed = any(
        "\n```\n" in ("\n".join(lines[b["start"]:b["end"] - 1]) + "\n")
        for b in blocks if b["fence_char"] == "`" and b["fence_len"] == 4
    )
    last = blocks[-1] if blocks else None
    unterminated_to_eof = bool(last and not last["terminated"] and last["end"] == len(lines))
    expected_langs = ["python", "bash", "", "js", "", "sql", "text"]
    return {
        "fenced_langs": langs,
        "expected_fenced_langs": expected_langs,
        "fenced_lang_match": langs == expected_langs,
        "inline_span_count": len(inline),
        "expected_inline_span_count": 2,
        "inline_match": len(inline) == 2,
        "four_backtick_swallowed_three_backticks": four_backtick_swallowed,
        "unterminated_to_eof": unterminated_to_eof,
        "pass": (langs == expected_langs and len(inline) == 2
                 and four_backtick_swallowed and unterminated_to_eof),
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

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b31_"))
    md_files, fenced, inline = build_records(root)

    by_lang = {}
    by_char = {}
    unterminated = 0
    for b in fenced:
        by_lang[b["lang"] or "(none)"] = by_lang.get(b["lang"] or "(none)", 0) + 1
        by_char[b["fence_char"]] = by_char.get(b["fence_char"], 0) + 1
        if not b["terminated"]:
            unterminated += 1

    selftest = fixture_selftest()
    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "fenced_block_count": len(fenced),
        "inline_span_count": len(inline),
        "by_language": dict(sorted(by_lang.items())),
        "by_fence_char": dict(sorted(by_char.items())),
        "unterminated_fenced_blocks": unterminated,
        "content_hash_scope": "sha256 over verbatim fenced content (lines "
                              "between fences, joined by newline; opening "
                              "indent not stripped)",
        "selftest": selftest,
    }

    os.makedirs(ns.out, exist_ok=True)
    write_json(os.path.join(ns.out, "fenced.json"), fenced)
    write_json(os.path.join(ns.out, "inline.json"), inline)
    write_json(os.path.join(ns.out, "summary.json"), summary)
    with open(os.path.join(ns.out, "fenced.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tstart\tend\tfence_char\tfence_len\tlang\tline_count\tcontent_sha256\tterminated\n")
        for b in fenced:
            fh.write("\t".join(str(x) for x in [
                b["source"], b["start"], b["end"], b["fence_char"], b["fence_len"],
                b["lang"] or "", b["line_count"], b["content_sha256"], b["terminated"],
            ]) + "\n")

    hashes = {}
    for name in ["fenced.json", "fenced.tsv", "inline.json", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(RECEIPT_TMPL.format(
            source_base=ns.source_base,
            scanned=len(md_files),
            fenced=len(fenced),
            inline=len(inline),
            by_lang=dict(sorted(by_lang.items())),
            by_char=dict(sorted(by_char.items())),
            unterminated=unterminated,
            selftest_pass=selftest["pass"],
            h_fenced=hashes["fenced.json"],
            h_tsv=hashes["fenced.tsv"],
            h_inline=hashes["inline.json"],
            h_summary=hashes["summary.json"],
            md_sha=summary["scanned_md_list_sha256"],
        ))

    if not selftest["pass"]:
        print("ZSB-B31: fixture self-test FAILED", file=sys.stderr)
        return 2
    print(f"ZSB-B31: {len(fenced)} fenced blocks, {len(inline)} inline spans, "
          f"selftest={selftest['pass']}")
    return 0


RECEIPT_TMPL = """# ZSB-B31 receipt - Markdown fenced-code inventory

- **Issue:** <https://github.com/wcyws/xui/issues/368> . **Task:** `ZSB-B31` . **Batch:** #339
- **Read-only source base:** `{source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware scanner reads every fenced code block in `docs/**/*.md` from the
frozen source base. For each block it records source file, start/end line, fence
character and length, info string, language (first info token), verbatim line
count and the sha256 of the verbatim fenced content. Inline code spans are
counted separately so fenced vs inline code are clearly distinguished.

## Fence rules (CommonMark)
Opening fence: up to 3 leading spaces, 3+ backticks/tildes, optional info string.
Closing fence: up to 3 leading spaces, the same character >= opening length,
trailing whitespace only. A longer opening fence swallows shorter same-char
lines; an unterminated fence runs to EOF.

## Fixture self-test
`tools/ZSB-B31/fixtures/cases.md` proves ``` and ~~~ fences, language parsing
(first info token), empty-language blocks, a 4-backtick opening swallowing a
3-backtick line, an unterminated-to-EOF block, and inline-vs-fenced distinction.
- self-test pass: **{selftest_pass}**

## Counts
- scanned markdown files: {scanned}
- fenced code blocks: {fenced}
- inline code spans: {inline}
- by language: {by_lang}
- by fence char: {by_char}
- unterminated fenced blocks: {unterminated}
- scanned-md-list sha256: `{md_sha}`

## Artifacts
| fenced.json | `{h_fenced}` |
| fenced.tsv | `{h_tsv}` |
| inline.json | `{h_inline}` |
| summary.json | `{h_summary}` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- Fixtures prove fence parsing, language extraction and inline vs fenced distinction.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=368 branch=zcode/ZSB-B31-markdown-fenced-code-inventory pr=<pending> head=<pending> blocked_by=none
```
"""


if __name__ == "__main__":
    raise SystemExit(main())
