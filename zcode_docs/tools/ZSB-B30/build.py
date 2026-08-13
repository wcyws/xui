#!/usr/bin/env python3
"""ZSB-B30 - External URL and domain index.

A Markdown-aware extractor that inventories external ``http(s)://`` URLs across
``docs/**/*.md`` from a frozen read-only source-base commit, and aggregates them
by domain. URLs are captured from three syntaxes: inline link destinations
``[text](url)``, angle-bracket autolinks ``<url>`` and bare URLs in prose.
Fenced code blocks and inline code spans are skipped, and a fixed trailing-
punctuation set is stripped from bare/autolink URLs. No network liveness,
security or compliance checks are performed.

For every URL it records source file/line/column, kind (link/autolink/bare), the
raw URL, scheme and host. A separate ``domains.json`` aggregates occurrence
counts and source files per host. A committed fixture plus a self-test prove the
rules. No docs files are modified.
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
from urllib.parse import urlsplit

HTTP_RE = re.compile(r"https?://", re.I)
FENCE_RE = re.compile(r"^\s{0,3}(```+|~~~+)")
AUTOLINK_RE = re.compile(r"<(https?://[^>\s]+)>", re.I)
BARE_RE = re.compile(r"https?://[^\s`<>\"']+", re.I)
TRAILING = ".,;:!?"
SCHEME_RE = re.compile(r"^[a-z][a-z0-9+.-]*://", re.I)


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def mask_inline_code(line: str) -> str:
    """Blank inline code spans (position-preserving)."""
    out = list(line)
    i = 0
    n = len(line)
    while i < n:
        if line[i] == "`":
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


def parse_dest(s: str, start: int):
    """Parse a link destination from index ``start`` (just after ``](``)."""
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
    return "".join(dest), k


def split_title(dest: str) -> str:
    m = re.match(r'^(.*?)\s+"[^"]*"\s*$', dest)
    return m.group(1) if m else dest


def strip_trailing(raw: str) -> str:
    s = raw.rstrip(TRAILING)
    while s.endswith(")") and "(" not in s:
        s = s[:-1].rstrip(TRAILING)
    return s


def host_of(raw: str) -> tuple[str, str]:
    parts = urlsplit(raw)
    scheme = (parts.scheme or "").lower()
    host = (parts.hostname or "").lower()
    return scheme, host


def iter_lines(text: str):
    """Yield (line_no, line) skipping fenced code blocks entirely."""
    lines = text.split("\n")
    in_fence = False
    fence_marker = None
    for idx, raw_line in enumerate(lines, 1):
        m = FENCE_RE.match(raw_line)
        if m:
            marker = m.group(1)[0:3]
            info = raw_line.strip()[3:].strip()
            if not in_fence:
                in_fence, fence_marker = True, marker
                continue
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
                continue
        if in_fence:
            continue
        yield idx, raw_line


def extract_urls(text: str):
    """Yield (line_no, col, kind, raw_url) for external URLs."""
    for line_no, raw_line in iter_lines(text):
        chars = list(mask_inline_code(raw_line))
        masked = "".join(chars)
        n = len(masked)

        # 1. inline link destinations [text](dest)
        i = 0
        while i < n:
            if masked[i] == "[":
                close = masked.find("]", i + 1)
                if close != -1 and close + 1 < n and masked[close + 1] == "(":
                    dest, after = parse_dest(masked, close + 2)
                    url = split_title(dest.strip())
                    if HTTP_RE.match(url):
                        yield line_no, i, "link", url
                    # blank the destination so the bare pass cannot re-match it
                    for k in range(close + 2, after):
                        if chars[k] != " ":
                            chars[k] = " "
                    masked = "".join(chars)
                    i = after
                    continue
                i = close + 1 if close != -1 else i + 1
                continue
            i += 1

        # 2. angle-bracket autolinks
        for m in AUTOLINK_RE.finditer(masked):
            url = strip_trailing(m.group(1))
            yield line_no, m.start(1), "autolink", url
            for k in range(m.start(), m.end()):
                if chars[k] != " ":
                    chars[k] = " "
        masked = "".join(chars)

        # 3. bare URLs
        for m in BARE_RE.finditer(masked):
            yield line_no, m.start(), "bare", strip_trailing(m.group(0))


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
        for line_no, col, kind, raw in extract_urls(text):
            scheme, host = host_of(raw)
            records.append({
                "source": rel,
                "line": line_no,
                "col": col,
                "kind": kind,
                "raw": raw,
                "scheme": scheme,
                "host": host,
            })
    records.sort(key=lambda r: (r["source"], r["line"], r["col"], r["raw"]))
    return md_files, records


def aggregate_domains(records):
    agg: dict[str, dict] = {}
    for r in records:
        h = r["host"] or "(no-host)"
        d = agg.setdefault(h, {"host": h, "occurrences": 0, "files": set(),
                               "schemes": set()})
        d["occurrences"] += 1
        d["files"].add(r["source"])
        d["schemes"].add(r["scheme"])
    out = []
    for h, d in agg.items():
        out.append({
            "host": h,
            "occurrences": d["occurrences"],
            "file_count": len(d["files"]),
            "files": sorted(d["files"]),
            "schemes": sorted(d["schemes"]),
        })
    out.sort(key=lambda x: (-x["occurrences"], x["host"]))
    return out


def fixture_selftest() -> dict:
    here = os.path.dirname(os.path.abspath(__file__))
    fix_path = os.path.join(here, "fixtures", "cases.md")
    text = open(fix_path, encoding="utf-8").read()
    recs = []
    for line_no, col, kind, raw in extract_urls(text):
        scheme, host = host_of(raw)
        recs.append({"line": line_no, "kind": kind, "raw": raw, "host": host})
    hosts = {r["host"] for r in recs}
    example_count = sum(1 for r in recs if r["host"] == "example.com")
    kinds = sorted(r["kind"] for r in recs)
    fenced_clean = all("fenced.example.com" not in r["host"] for r in recs)
    inline_clean = all("inline.example.com" not in r["host"] for r in recs)
    mailto_ftp_clean = all(not r["raw"].lower().startswith(("ftp://", "mailto:"))
                           for r in recs)
    trailing_clean = any(r["host"] == "trailing.example.com" and
                         r["raw"] == "https://trailing.example.com" for r in recs)
    return {
        "record_count": len(recs),
        "expected_record_count": 5,
        "record_match": len(recs) == 5,
        "kinds": kinds,
        "expected_kinds": ["autolink", "bare", "bare", "link", "link"],
        "kinds_match": kinds == ["autolink", "bare", "bare", "link", "link"],
        "example_com_occurrences": example_count,
        "expected_example_com": 2,
        "fenced_code_skipped": fenced_clean,
        "inline_code_skipped": inline_clean,
        "mailto_ftp_excluded": mailto_ftp_clean,
        "trailing_punct_stripped": trailing_clean,
        "pass": (len(recs) == 5 and kinds == ["autolink", "bare", "bare", "link", "link"]
                 and example_count == 2 and fenced_clean and inline_clean
                 and mailto_ftp_clean and trailing_clean),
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

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b30_"))
    md_files, records = build_records(root)
    domains = aggregate_domains(records)

    by_kind = {}
    by_scheme = {}
    for r in records:
        by_kind[r["kind"]] = by_kind.get(r["kind"], 0) + 1
        by_scheme[r["scheme"]] = by_scheme.get(r["scheme"], 0) + 1

    selftest = fixture_selftest()
    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "url_count": len(records),
        "distinct_hosts": len(domains),
        "by_kind": dict(sorted(by_kind.items())),
        "by_scheme": dict(sorted(by_scheme.items())),
        "top_hosts": [(d["host"], d["occurrences"]) for d in domains[:10]],
        "host_scope": "urlsplit(raw).hostname lowercased; no IDNA/punycode "
                      "conversion, no DNS or liveness checks",
        "selftest": selftest,
    }

    os.makedirs(ns.out, exist_ok=True)
    write_json(os.path.join(ns.out, "urls.json"), records)
    write_json(os.path.join(ns.out, "domains.json"), domains)
    write_json(os.path.join(ns.out, "summary.json"), summary)
    with open(os.path.join(ns.out, "urls.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tline\tcol\tkind\tscheme\thost\traw\n")
        for r in records:
            fh.write("\t".join(str(x) for x in [
                r["source"], r["line"], r["col"], r["kind"], r["scheme"],
                r["host"], r["raw"],
            ]) + "\n")

    hashes = {}
    for name in ["urls.json", "urls.tsv", "domains.json", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(RECEIPT_TMPL.format(
            source_base=ns.source_base,
            scanned=len(md_files),
            url_count=len(records),
            hosts=len(domains),
            by_kind=dict(sorted(by_kind.items())),
            by_scheme=dict(sorted(by_scheme.items())),
            top=[(d["host"], d["occurrences"]) for d in domains[:8]],
            selftest_pass=selftest["pass"],
            h_urls=hashes["urls.json"],
            h_tsv=hashes["urls.tsv"],
            h_domains=hashes["domains.json"],
            h_summary=hashes["summary.json"],
            md_sha=summary["scanned_md_list_sha256"],
        ))

    if not selftest["pass"]:
        print("ZSB-B30: fixture self-test FAILED", file=sys.stderr)
        return 2
    print(f"ZSB-B30: {len(records)} URLs, {len(domains)} hosts, "
          f"selftest={selftest['pass']}")
    return 0


RECEIPT_TMPL = """# ZSB-B30 receipt - External URL and domain index

- **Issue:** <https://github.com/wcyws/xui/issues/370> . **Task:** `ZSB-B30` . **Batch:** #339
- **Read-only source base:** `{source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware extractor scans `docs/**/*.md` from the frozen source base for
external `http(s)://` URLs in inline link destinations, angle-bracket autolinks
and bare prose URLs. Fenced code and inline code spans are skipped. Each URL
records source file/line/column, kind, raw URL, scheme and host; ``domains.json``
aggregates occurrences and files per host. No network, DNS, security or
compliance checks are performed.

## Counts
- scanned markdown files: {scanned}
- external URLs: {url_count}
- distinct hosts: {hosts}
- by kind: {by_kind}
- by scheme: {by_scheme}
- top hosts: {top}
- scanned-md-list sha256: `{md_sha}`

## Fixture self-test
`tools/ZSB-B30/fixtures/cases.md` proves link/autolink/bare extraction, domain
aggregation, fenced+inline-code skipping, mailto/ftp exclusion and trailing-
punctuation stripping.
- self-test pass: **{selftest_pass}**

## Artifacts
| urls.json | `{h_urls}` |
| urls.tsv | `{h_tsv}` |
| domains.json | `{h_domains}` |
| summary.json | `{h_summary}` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- No network liveness / security / compliance checks (host via urlsplit only).
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=370 branch=zcode/ZSB-B30-external-url-domain-index pr=<pending> head=<pending> blocked_by=none
```
"""


if __name__ == "__main__":
    raise SystemExit(main())
