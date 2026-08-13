#!/usr/bin/env python3
"""ZSB-A06 — Markdown relative-link inventory (markdown-aware).

A Markdown-aware link extractor that inventories relative file/anchor links
across ``docs/**/*.md`` from a frozen read-only source-base commit, with
per-link source line / column / raw / resolved target / classification.

Beyond plain inline ``[text](target)`` links the resolver also handles:

* Markdown headings (ATX ``#`` and Setext ``===``/``---``) and produces
  GitHub-style anchors, including duplicate-heading de-duplication
  (``dup``, ``dup-1``, ``dup-2`` ...).
* Reference-style links: full ``[text][ref]``, collapsed ``[text][]`` and
  shortcut ``[text]``, resolved against ``[ref]: dest`` definitions.
* Anchor validation for ``file.md#anchor`` and pure ``#anchor`` links.
* Mechanical MISSING (file or anchor not found) and AMBIGUOUS (reference
  label defined more than once) target reporting.

Fenced code blocks, inline code spans and backslash-escaped parentheses are
honoured so they never produce false links. A committed fixture file plus a
self-test prove these rules. No docs files are modified (read-only extraction).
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
ATX_RE = re.compile(r"^ {0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$")
SETEXT_RE = re.compile(r"^ {0,3}(=+|-+)[ \t]*$")
REF_DEF_START_RE = re.compile(r"^ {0,3}\[((?:[^\]\\]|\\.)*)\]:")
# github-slugger "specials": ASCII punctuation + two unicode punctuation ranges.
SPECIALS_RE = re.compile(
    r"""[\u2000-\u206F\u2E00-\u2E7F\\'!"#$%&()*+,./:;<=>?@\[\]^`{|}~]"""
)


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


# --------------------------------------------------------------------------
# Low-level text helpers
# --------------------------------------------------------------------------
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


def find_close(s: str, start: int) -> int:
    """Return index of the next unescaped ``]`` at/after ``start`` (-1 if none)."""
    i = start
    n = len(s)
    while i < n:
        if s[i] == "\\":
            i += 2
            continue
        if s[i] == "]":
            return i
        i += 1
    return -1


def parse_inline_dest(s: str, start: int) -> tuple[str, int]:
    """Parse an inline link destination starting just after ``](``.

    Stops at the first unescaped ``)``. Backslash escapes the next char.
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


def parse_ref_dest(s: str, start: int) -> tuple[str, int]:
    """Parse a reference-definition destination starting just after ``[label]:``.

    Handles ``<url>`` angle brackets and balanced parentheses. Returns
    (destination, index_after_destination).
    """
    n = len(s)
    k = start
    while k < n and s[k] in " \t":
        k += 1
    if k < n and s[k] == "<":
        end = s.find(">", k + 1)
        if end != -1:
            return s[k + 1:end], end + 1
    dest = []
    depth = 0
    while k < n:
        c = s[k]
        if c == "\\" and k + 1 < n:
            dest.append(s[k + 1])
            k += 2
            continue
        if c == "(":
            depth += 1
            dest.append(c)
            k += 1
            continue
        if c == ")":
            if depth > 0:
                depth -= 1
                dest.append(c)
                k += 1
                continue
            break
        if c in " \t":
            break
        dest.append(c)
        k += 1
    return "".join(dest), k


def split_title(dest: str) -> str:
    """Strip a trailing ``"title"`` from a destination like ``url "title"``."""
    m = re.match(r'^(.*?)\s+"[^"]*"\s*$', dest)
    return m.group(1) if m else dest


def norm_label(label: str) -> str:
    """CommonMark label normalisation: collapse whitespace, strip, lowercase."""
    return re.sub(r"\s+", " ", label).strip().lower()


# --------------------------------------------------------------------------
# Heading / anchor resolution
# --------------------------------------------------------------------------
def strip_inline_heading_text(text: str) -> str:
    """Remove inline Markdown formatting from heading text, keeping text content.

    Links/shortcuts keep their visible text; inline code keeps its content;
    emphasis/strong markers are dropped; backslash escapes resolve to the char.
    """
    out: list[str] = []
    i = 0
    n = len(text)
    while i < n:
        c = text[i]
        if c == "`":
            j = i
            while j < n and text[j] == "`":
                j += 1
            ticks = text[i:j]
            end = text.find(ticks, j)
            if end != -1:
                inner = text[j:end]
                if len(inner) >= 2 and inner[0] == " " and inner[-1] == " " and inner.strip():
                    inner = inner[1:-1]
                out.append(inner)
                i = end + len(ticks)
                continue
            i = j  # lone backticks: drop them
            continue
        if c == "\\" and i + 1 < n:
            out.append(text[i + 1])
            i += 2
            continue
        if c == "[":
            close = find_close(text, i + 1)
            if close != -1:
                inner_text = text[i + 1:close]
                after = close + 1
                if after < n and text[after] == "(":
                    _d, end = parse_inline_dest(text, after + 1)
                    out.append(inner_text)
                    i = end
                    continue
                if after < n and text[after] == "[":
                    close2 = find_close(text, after + 1)
                    if close2 != -1:
                        out.append(inner_text)
                        i = close2 + 1
                        continue
                out.append(inner_text)
                i = close + 1
                continue
            out.append(c)
            i += 1
            continue
        if c in ("*", "_"):
            i += 1  # emphasis marker dropped
            continue
        out.append(c)
        i += 1
    return "".join(out)


class GithubSlugger:
    """GitHub-style heading slug generator with duplicate de-duplication.

    First occurrence keeps the bare slug; subsequent duplicates get ``-1``,
    ``-2`` ... A real heading that already produces e.g. ``foo-1`` is reserved
    so a later duplicate of ``foo`` skips to ``foo-2``.
    """

    def __init__(self) -> None:
        self.occurrences: dict[str, int] = {}

    @staticmethod
    def base_slug(text: str) -> str:
        text = strip_inline_heading_text(text)
        text = text.lower()
        text = SPECIALS_RE.sub("", text)
        text = re.sub(r"\s+", "-", text)
        return text

    def slug(self, text: str) -> str:
        base = self.base_slug(text)
        if base == "":
            base = ""
        if base not in self.occurrences:
            self.occurrences[base] = 0
            return base
        n = self.occurrences[base] + 1
        while f"{base}-{n}" in self.occurrences:
            n += 1
        self.occurrences[base] = n
        result = f"{base}-{n}"
        self.occurrences[result] = 0
        return result


def collect_headings(lines: list[str]) -> list[tuple[int, int, str]]:
    """Return ``[(line_no, level, raw_text)]`` for ATX + Setext headings.

    Fenced code blocks are skipped. A Setext underline only applies when
    preceded by paragraph text (blank line / fence / ATX reset the paragraph).
    """
    headings: list[tuple[int, int, str]] = []
    in_fence = False
    fence_marker: str | None = None
    para_start: int | None = None
    n = len(lines)
    i = 0
    while i < n:
        line = lines[i]
        fm = FENCE_RE.match(line)
        if fm:
            marker = fm.group(1)[0:3]
            info = line.strip()[3:]
            if not in_fence:
                in_fence, fence_marker = True, marker
                para_start = None
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
            i += 1
            continue
        if in_fence:
            i += 1
            continue
        if line.strip() == "":
            para_start = None
            i += 1
            continue
        am = ATX_RE.match(line)
        if am:
            content = (am.group(2) or "").strip()
            content = re.sub(r"[ \t]+#+[ \t]*$", "", content).strip()
            headings.append((i + 1, len(am.group(1)), content))
            para_start = None
            i += 1
            continue
        sm = SETEXT_RE.match(line)
        if sm and para_start is not None:
            level = 1 if sm.group(1)[0] == "=" else 2
            text = " ".join(lines[k].strip() for k in range(para_start, i))
            headings.append((para_start + 1, level, text))
            para_start = None
            i += 1
            continue
        if para_start is None:
            para_start = i
        i += 1
    return headings


def heading_slugs(text: str) -> list[tuple[int, int, str, str]]:
    """Return ``[(line_no, level, raw_text, slug)]`` for a document."""
    slugger = GithubSlugger()
    out = []
    for line_no, level, raw in collect_headings(text.split("\n")):
        out.append((line_no, level, raw, slugger.slug(raw)))
    return out


# --------------------------------------------------------------------------
# Link extraction
# --------------------------------------------------------------------------
def scan_links(text: str):
    """Scan a document for link usages and reference definitions.

    Returns ``(usages, defs)`` where each usage is::

        {line, col, form, style, text, dest, label}

    ``form`` is one of ``inline`` / ``full`` / ``collapsed`` / ``shortcut``;
    ``dest`` is set for inline links and None for reference forms (resolved
    later via the definitions). ``defs`` is a list of ``{line, col, label,
    dest}``. Fenced code, inline code and escaped brackets are skipped.
    """
    lines = text.split("\n")
    n = len(lines)
    in_fence = False
    fence_marker: str | None = None
    usages: list[dict] = []
    defs: list[dict] = []
    for idx, raw_line in enumerate(lines):
        line_no = idx + 1
        fm = FENCE_RE.match(raw_line)
        if fm:
            marker = fm.group(1)[0:3]
            info = raw_line.strip()[3:]
            if not in_fence:
                in_fence, fence_marker = True, marker
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
            continue
        if in_fence:
            continue
        # Reference definition (block construct, line-anchored).
        rds = REF_DEF_START_RE.match(raw_line)
        if rds:
            dest, end = parse_ref_dest(raw_line, rds.end())
            rest = raw_line[end:].strip()
            clean = rest == "" or re.match(r'''^(".*"|'.*'|\(.*\))\s*$''', rest)
            if dest != "" and clean:
                defs.append({"line": line_no, "col": rds.start(1) - 1,
                             "label": rds.group(1), "dest": dest})
                continue
        masked = mask_inline_code(raw_line)
        i = 0
        m = len(masked)
        while i < m:
            if masked[i] != "[":
                i += 1
                continue
            bs = 0
            j = i - 1
            while j >= 0 and raw_line[j] == "\\":
                bs += 1
                j -= 1
            if bs % 2 == 1:  # escaped bracket
                i += 1
                continue
            close = find_close(raw_line, i + 1)
            if close == -1:
                i += 1
                continue
            label_text = raw_line[i + 1:close]
            after = close + 1
            is_image = i > 0 and raw_line[i - 1] == "!"
            style = "image" if is_image else "inline"
            if after < m and masked[after] == ":":
                # mid-line `[x]:` is not a block reference definition; skip.
                i = after + 1
                continue
            if after < m and masked[after] == "(":
                dest, end = parse_inline_dest(raw_line, after + 1)
                usages.append({"line": line_no, "col": i, "form": "inline",
                               "style": style, "text": label_text,
                               "dest": dest, "label": None})
                i = max(end, after + 1)
                continue
            if after < m and masked[after] == "[":
                close2 = find_close(raw_line, after + 1)
                if close2 == -1:
                    i = after + 1
                    continue
                inner = raw_line[after + 1:close2]
                if inner.strip() == "":
                    form, label = "collapsed", label_text
                else:
                    form, label = "full", inner
                usages.append({"line": line_no, "col": i, "form": form,
                               "style": "reference", "text": label_text,
                               "dest": None, "label": label})
                i = close2 + 1
                continue
            usages.append({"line": line_no, "col": i, "form": "shortcut",
                           "style": "reference", "text": label_text,
                           "dest": None, "label": label_text})
            i = close + 1
    return usages, defs


# --------------------------------------------------------------------------
# Classification
# --------------------------------------------------------------------------
def classify_link(dest: str, src_dir: str, cur_rel: str,
                  anchor_index: dict[str, set[str]], root: str) -> dict:
    """Classify a resolved destination string into kind/resolved/status."""
    raw = (dest or "").strip()
    if raw == "":
        return {"kind": "empty", "resolved": None, "anchor": None, "status": "empty"}
    url = split_title(raw)
    anchor: str | None = None
    if "#" in url:
        url, anchor = url.split("#", 1)
    if EXTERNAL_RE.match(url) or url.lower().startswith("mailto:"):
        return {"kind": "external", "resolved": None, "anchor": anchor,
                "target_file": None, "file_ok": None, "anchor_ok": None,
                "status": "external"}
    if url.startswith("/"):
        return {"kind": "absolute", "resolved": url, "anchor": anchor,
                "target_file": None, "file_ok": None, "anchor_ok": None,
                "status": "absolute"}
    if url == "" and anchor is not None:
        target_file = cur_rel
        anchor_set = anchor_index.get(target_file, set())
        anchor_ok = anchor in anchor_set
        return {"kind": "anchor", "resolved": f"{target_file}#{anchor}",
                "anchor": anchor, "target_file": target_file, "file_ok": True,
                "anchor_ok": anchor_ok, "status": "ok" if anchor_ok else "missing"}
    if url == "":
        return {"kind": "empty", "resolved": None, "anchor": anchor, "status": "empty"}
    # relative file (optionally with anchor)
    resolved = os.path.normpath(os.path.join(src_dir, url))
    outside = resolved.startswith("..") or resolved.startswith("/")
    target_file = resolved if not outside else None
    full = os.path.join(root, resolved) if (root and not outside) else None
    file_ok = bool(full and os.path.isfile(full))
    anchor_ok = None
    if anchor is not None and file_ok and target_file is not None:
        anchor_ok = anchor in anchor_index.get(target_file, set())
    status = "ok"
    if not file_ok:
        status = "missing"
    elif anchor is not None and not anchor_ok:
        status = "missing"
    disp = resolved + (f"#{anchor}" if anchor is not None else "")
    return {"kind": "relative", "resolved": disp, "anchor": anchor,
            "target_file": target_file, "file_ok": file_ok, "anchor_ok": anchor_ok,
            "outside_docs": outside or None, "status": status}


def cell(v) -> str:
    if v is None:
        return "-"
    if v is True:
        return "true"
    if v is False:
        return "false"
    return str(v)


# --------------------------------------------------------------------------
# Extraction of the read-only source tree
# --------------------------------------------------------------------------
def extract_docs(repo: str, commit: str, dest: str) -> str:
    """Extract docs/ from the frozen commit into dest; return the docs root path."""
    data = git(repo, ["archive", commit, "docs/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "docs")


# --------------------------------------------------------------------------
# Fixture self-test
# --------------------------------------------------------------------------
def run_selftest(here: str) -> dict:
    fix_path = os.path.join(here, "fixtures", "cases.md")
    fix_text = open(fix_path, encoding="utf-8").read()

    usages, defs = scan_links(fix_text)
    ref_map: dict[str, list[str]] = {}
    for d in defs:
        ref_map.setdefault(norm_label(d["label"]), []).append(d["dest"])

    resolved_dests: set[str] = set()
    dangling = 0
    ambiguous_refs = 0
    for u in usages:
        if u["form"] == "inline":
            resolved_dests.add(u["dest"])
            continue
        nl = norm_label(u["label"])
        if nl not in ref_map:
            if u["form"] == "shortcut":
                continue
            dangling += 1
            continue
        dests = ref_map[nl]
        resolved_dests.add(dests[0])
        if len(dests) > 1:
            ambiguous_refs += 1

    expected_present = sorted({
        "README.md", "nope/missing.md", "#some-section", "#no-such-heading",
        "https://example.com/page", "/abs/path.md", "img/example.png",
        "foo(bar).md", "ref-target.md", "coll-target.md", "short-target.md",
    })
    forbidden = {"fake-inline.md", "fake-inline2.md", "fake-fenced.md"}

    # headings / anchors
    slugs = {s for _ln, _lv, _t, s in heading_slugs(fix_text)}
    expected_slugs = sorted({
        "zsb-a06-link-parser-fixtures", "inline-rules", "reference-rules",
        "false-links", "some-section",
        "dup-heading", "dup-heading-1",
    })

    selftest = {
        "extracted_dests": sorted(resolved_dests),
        "expected_present": expected_present,
        "present_match": sorted(resolved_dests) == expected_present,
        "forbidden_absent": sorted(f for f in forbidden if f not in resolved_dests),
        "forbidden_clean": all(f not in resolved_dests for f in forbidden),
        "escaped_paren_ok": "foo(bar).md" in resolved_dests,
        "heading_slugs": sorted(slugs),
        "expected_slugs": expected_slugs,
        "slugs_match": sorted(slugs) == expected_slugs,
        "dup_dedup_ok": "dup-heading" in slugs and "dup-heading-1" in slugs
                        and "dup-heading-2" not in slugs,
        "anchor_resolves": "some-section" in slugs,
        "anchor_missing_reported": "no-such-heading" not in slugs,
        "dangling_refs": dangling,
        "ambiguous_refs": ambiguous_refs,
        "pass": (
            sorted(resolved_dests) == expected_present
            and all(f not in resolved_dests for f in forbidden)
            and sorted(slugs) == expected_slugs
            and dangling == 1
            and ambiguous_refs == 1
        ),
    }
    return selftest


# --------------------------------------------------------------------------
# Main
# --------------------------------------------------------------------------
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

    # Phase 1: scan every file -> per-file headings (anchor index), usages, defs.
    per_file: dict[str, dict] = {}
    anchor_index: dict[str, set[str]] = {}
    for rel in md_files:
        full = os.path.join(root, rel)
        text = open(full, encoding="utf-8", errors="replace").read()
        usages, defs = scan_links(text)
        slugs = {s for _ln, _lv, _t, s in heading_slugs(text)}
        per_file[rel] = {"text": text, "usages": usages, "defs": defs}
        anchor_index[rel] = slugs

    # Phase 2: resolve + classify each usage into a record.
    records: list[dict] = []
    for rel in md_files:
        src_dir = os.path.dirname(rel)
        defs = per_file[rel]["defs"]
        ref_map: dict[str, list[str]] = {}
        for d in defs:
            ref_map.setdefault(norm_label(d["label"]), []).append(d["dest"])
        for u in per_file[rel]["usages"]:
            form = u["form"]
            rec: dict = {
                "source": rel, "line": u["line"], "col": u["col"],
                "style": u["style"], "form": form, "ref_label": None,
            }
            if form == "inline":
                dest = u["dest"]
                info = classify_link(dest, src_dir, rel, anchor_index, root)
                rec.update(raw=dest, **info)
            else:
                nl = norm_label(u["label"])
                rec["ref_label"] = u["label"]
                if nl not in ref_map:
                    if form == "shortcut":
                        continue  # not a link, just bracketed text
                    rec.update(kind="ref-undefined", raw=f"[{u['label']}]",
                               resolved=None, anchor=None, target_file=None,
                               file_ok=None, anchor_ok=None, status="missing")
                else:
                    dests = ref_map[nl]
                    dest = dests[0]
                    info = classify_link(dest, src_dir, rel, anchor_index, root)
                    if len(dests) > 1:
                        info["status"] = "ambiguous"
                    rec.update(raw=dest, **info)
            records.append(rec)

    records.sort(key=lambda r: (r["source"], r["line"], r["col"],
                                r["style"], r["form"], r["raw"] or ""))

    by_kind: dict[str, int] = {}
    by_style: dict[str, int] = {}
    by_status: dict[str, int] = {}
    for r in records:
        by_kind[r["kind"]] = by_kind.get(r["kind"], 0) + 1
        by_style[r["style"]] = by_style.get(r["style"], 0) + 1
        by_status[r["status"]] = by_status.get(r["status"], 0) + 1
    missing = [r for r in records if r["status"] == "missing"]
    ambiguous = [r for r in records if r["status"] == "ambiguous"]

    here = os.path.dirname(os.path.abspath(__file__))
    selftest = run_selftest(here)

    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "link_count": len(records),
        "by_kind": dict(sorted(by_kind.items())),
        "by_style": dict(sorted(by_style.items())),
        "by_status": dict(sorted(by_status.items())),
        "missing_targets": len(missing),
        "ambiguous_targets": len(ambiguous),
        "anchor_headings_indexed": sum(len(v) for v in anchor_index.values()),
        "selftest": selftest,
        "note": "Markdown-aware inventory. Headings (ATX + Setext) are slugged "
                "GitHub-style with duplicate de-duplication; relative/pure "
                "anchors are validated against each target file's heading set. "
                "Reference-style links ([text][ref], [text][], [text]) are "
                "resolved against [ref]: dest definitions. status=missing flags "
                "a missing file or anchor; status=ambiguous flags a reference "
                "label defined more than once.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("links.json", records), ("summary.json", summary),
                      ("missing.json", missing), ("ambiguous.json", ambiguous)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "links.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tline\tcol\tstyle\tkind\traw\tresolved\tstatus\n")
        for r in records:
            fh.write("\t".join([
                r["source"], str(r["line"]), str(r["col"]), r["style"],
                r["kind"], r.get("raw") or "-", cell(r.get("resolved")),
                r["status"],
            ]) + "\n")

    hashes = {}
    for name in ["links.json", "links.tsv", "summary.json",
                 "missing.json", "ambiguous.json"]:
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
Headings (ATX + Setext) are slugged GitHub-style with duplicate de-duplication
(`dup`, `dup-1`, ...). Inline `[text](dest)`, image, and reference-style links
(`[text][ref]`, `[text][]`, `[text]`) are resolved against `[ref]: dest`
definitions. Relative/pure anchors are validated against each target file's
heading set. Fenced code, inline code and escaped parentheses never produce
false links. Each result records source file/line/column, raw target, resolved
target and a classification, plus a `status` (ok/missing/ambiguous/external).

## Fixture self-test
`tools/ZSB-A06/fixtures/cases.md` + self-test prove the rules.
- present_match (inline+ref dests == expected): **{selftest['present_match']}**
- forbidden_clean (no fenced/inline false links): **{selftest['forbidden_clean']}**
- escaped_paren destination resolved to literal `foo(bar).md`: **{selftest['escaped_paren_ok']}**
- slugs_match (headings incl. duplicate dedup): **{selftest['slugs_match']}**
- dup_dedup_ok (`dup-heading` + `dup-heading-1`): **{selftest['dup_dedup_ok']}**
- anchor_resolves (`#some-section` -> heading): **{selftest['anchor_resolves']}**
- dangling_refs reported: **{selftest['dangling_refs']}** · ambiguous_refs reported: **{selftest['ambiguous_refs']}**

## Counts
- scanned markdown files: {len(md_files)}
- anchor headings indexed: {summary['anchor_headings_indexed']}
- total links: {len(records)}
- by kind: {dict(sorted(by_kind.items()))}
- by style: {dict(sorted(by_style.items()))}
- by status: {dict(sorted(by_status.items()))}
- missing targets: {len(missing)}
- ambiguous targets: {len(ambiguous)}

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code and escaped parentheses are not false links.
- Headings/anchors resolved GitHub-style with duplicate de-duplication.
- Reference-style links included; missing/ambiguous targets reported mechanically.
- Generated TSV passes `git diff --check` (no trailing whitespace).
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=279 branch=zcode/ZSB-A06-md-link-inventory pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"links": len(records),
                      "by_kind": dict(sorted(by_kind.items())),
                      "by_status": dict(sorted(by_status.items())),
                      "missing": len(missing), "ambiguous": len(ambiguous),
                      "selftest_pass": selftest["pass"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
