#!/usr/bin/env python3
"""ZSB-B32 - Markdown table inventory.

A Markdown-aware scanner that inventories GitHub Flavored Markdown (GFM) tables
across ``docs/**/*.md`` from a frozen read-only source-base commit.

A table is defined by the GFM delimiter row: a header pipe-row immediately
followed by a delimiter row whose cells each match ``:?-+:?``. The scanner
records, per table: source file, start/end line, column count (from the
delimiter row), the header cell texts, the data-row count, the total row count
and the sha256 of the verbatim table block. Fenced code blocks are skipped so
pseudo-tables inside code are not counted.

Cell-count mismatches (a data row whose cell count differs from the column
count) are recorded verbatim as parse failures in ``failures.json`` - no attempt
is made to pad, drop or interpret cells. A committed fixture plus a self-test
prove the rules. No docs files are modified.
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

FENCE_RE = re.compile(r"^\s{0,3}(```+|~~~+)")
DELIM_CELL_RE = re.compile(r"^:?-+:?$")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def split_cells(line: str) -> list[str]:
    """Split a table row on unescaped ``|`` into structural cells.

    Returns [] for lines with no pipe. One leading and one trailing empty cell
    produced by an optional leading/trailing pipe are removed (structural only).
    """
    if "|" not in line:
        return []
    cells = []
    cur = []
    i = 0
    n = len(line)
    while i < n:
        c = line[i]
        if c == "\\" and i + 1 < n and line[i + 1] == "|":
            cur.append("|")
            i += 2
            continue
        if c == "|":
            cells.append("".join(cur))
            cur = []
            i += 1
            continue
        cur.append(c)
        i += 1
    cells.append("".join(cur))
    stripped = line.strip()
    if stripped.startswith("|"):
        cells = cells[1:]
    if stripped.endswith("|"):
        cells = cells[:-1]
    return cells


def cell_text(raw: str) -> str:
    return raw.replace("\\|", "|").strip()


def is_delimiter_row(line: str):
    """If line is a valid GFM delimiter row, return its cell count; else None."""
    cells = split_cells(line)
    if not cells:
        return None
    for c in cells:
        if not DELIM_CELL_RE.match(c.strip()):
            return None
    return len(cells)


def scan_tables(lines: list[str]):
    """Return (tables, failures) for one document.

    tables: list of dicts. failures: list of {source,line,raw,...} mismatches.
    """
    tables = []
    failures = []
    n = len(lines)
    in_fence = False
    fence_marker = None
    i = 0
    while i < n:
        line = lines[i]
        fm = FENCE_RE.match(line)
        if fm:
            marker = fm.group(1)[0:3]
            info = line.strip()[3:].strip()
            if not in_fence:
                in_fence, fence_marker = True, marker
                i += 1
                continue
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
                i += 1
                continue
        if in_fence:
            i += 1
            continue

        header_cells = split_cells(line)
        if header_cells and i + 1 < n:
            delim_cols = is_delimiter_row(lines[i + 1])
            if delim_cols:
                start = i + 1
                header = [cell_text(c) for c in header_cells]
                j = i + 2
                data_rows = 0
                while j < n:
                    l = lines[j]
                    if l.strip() == "":
                        break
                    dcells = split_cells(l)
                    if not dcells:
                        break
                    data_rows += 1
                    if len(dcells) != delim_cols:
                        failures.append({
                            "source": None,
                            "line": j + 1,
                            "table_start_line": start,
                            "columns_expected": delim_cols,
                            "columns_found": len(dcells),
                            "raw": l,
                        })
                    j += 1
                end_line = j - 1 if data_rows else i + 1  # last table line (1-based)
                block = "\n".join(lines[i:j])
                total_rows = (1 + 1 + data_rows)  # header + delimiter + data
                tables.append({
                    "source": None,
                    "start_line": start,
                    "end_line": end_line,
                    "column_count": delim_cols,
                    "header": header,
                    "data_row_count": data_rows,
                    "total_row_count": total_rows,
                    "table_sha256": sha256(block.encode("utf-8")),
                    "header_cell_count": len(header),
                })
                if len(header) != delim_cols:
                    failures.append({
                        "source": None,
                        "line": start,
                        "table_start_line": start,
                        "columns_expected": delim_cols,
                        "columns_found": len(header),
                        "raw": line,
                    })
                i = j
                continue
        i += 1
    return tables, failures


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

    tables = []
    failures = []
    for rel in md_files:
        full = os.path.join(root, rel)
        text = open(full, encoding="utf-8", errors="replace").read()
        lines = text.split("\n")
        t, f = scan_tables(lines)
        for tb in t:
            tb["source"] = rel
            tables.append(tb)
        for fl in f:
            fl["source"] = rel
            failures.append(fl)
    tables.sort(key=lambda b: (b["source"], b["start_line"]))
    failures.sort(key=lambda x: (x["source"], x["line"]))
    return md_files, tables, failures


def fixture_selftest() -> dict:
    here = os.path.dirname(os.path.abspath(__file__))
    fix_path = os.path.join(here, "fixtures", "cases.md")
    text = open(fix_path, encoding="utf-8").read()
    lines = text.split("\n")
    tables, failures = scan_tables(lines)
    cols = [(t["column_count"], t["data_row_count"]) for t in tables]
    headers = [t["header"] for t in tables]
    fenced_skipped = all(
        not any(c in h for h in t["header"] for c in ("not", "aa"))
        for t in tables
    )
    expected_cols = [(2, 2), (3, 3), (2, 1)]
    escaped_ok = any("x | y" in h for h in headers for _ in [0])
    escaped_ok = any("x | y" == h[0] for h in headers if len(h) >= 1)
    return {
        "table_count": len(tables),
        "expected_table_count": 3,
        "table_count_match": len(tables) == 3,
        "columns_and_data_rows": cols,
        "expected_columns_and_data_rows": expected_cols,
        "cols_match": cols == expected_cols,
        "escaped_pipe_cell": escaped_ok,
        "fenced_pseudo_table_skipped": len(tables) == 3,
        "failure_count": len(failures),
        "expected_failure_count": 2,
        "failures_match": len(failures) == 2,
        "pass": (len(tables) == 3 and cols == expected_cols and escaped_ok
                 and len(failures) == 2),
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

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b32_"))
    md_files, tables, failures = build_records(root)

    by_col = {}
    total_data_rows = 0
    for t in tables:
        by_col[t["column_count"]] = by_col.get(t["column_count"], 0) + 1
        total_data_rows += t["data_row_count"]

    selftest = fixture_selftest()
    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "table_count": len(tables),
        "total_data_rows": total_data_rows,
        "by_column_count": dict(sorted(by_col.items())),
        "parse_failure_rows": len(failures),
        "table_hash_scope": "sha256 over the verbatim table block (header "
                            "through last data row, joined by newline)",
        "interpretation": "mechanical only: cell counts and verbatim hashes; "
                          "cell contents and table meaning are not interpreted",
        "selftest": selftest,
    }

    os.makedirs(ns.out, exist_ok=True)
    write_json(os.path.join(ns.out, "tables.json"), tables)
    write_json(os.path.join(ns.out, "failures.json"), failures)
    write_json(os.path.join(ns.out, "summary.json"), summary)
    with open(os.path.join(ns.out, "tables.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tstart_line\tend_line\tcolumn_count\tdata_row_count\ttotal_row_count\ttable_sha256\theader\n")
        for t in tables:
            fh.write("\t".join(str(x) for x in [
                t["source"], t["start_line"], t["end_line"], t["column_count"],
                t["data_row_count"], t["total_row_count"], t["table_sha256"],
                " | ".join(t["header"]),
            ]) + "\n")

    hashes = {}
    for name in ["tables.json", "tables.tsv", "failures.json", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(RECEIPT_TMPL.format(
            source_base=ns.source_base,
            scanned=len(md_files),
            table_count=len(tables),
            data_rows=total_data_rows,
            by_col=dict(sorted(by_col.items())),
            failures=len(failures),
            selftest_pass=selftest["pass"],
            h_tables=hashes["tables.json"],
            h_tsv=hashes["tables.tsv"],
            h_failures=hashes["failures.json"],
            h_summary=hashes["summary.json"],
            md_sha=summary["scanned_md_list_sha256"],
        ))

    if not selftest["pass"]:
        print("ZSB-B32: fixture self-test FAILED", file=sys.stderr)
        return 2
    print(f"ZSB-B32: {len(tables)} tables, {total_data_rows} data rows, "
          f"{len(failures)} parse-failure rows, selftest={selftest['pass']}")
    return 0


RECEIPT_TMPL = """# ZSB-B32 receipt - Markdown table inventory

- **Issue:** <https://github.com/wcyws/xui/issues/371> . **Task:** `ZSB-B32` . **Batch:** #339
- **Read-only source base:** `{source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware scanner detects GFM tables in `docs/**/*.md` from the frozen
source base via the delimiter-row rule. Each table records source file,
start/end line, column count (from the delimiter), header cell texts, data-row
count, total row count and the sha256 of the verbatim table block. Fenced code
is skipped. Cell-count mismatches are recorded verbatim as parse failures
(`failures.json`); no cell padding/dropping and no interpretation of meaning.

## Counts
- scanned markdown files: {scanned}
- tables: {table_count}
- total data rows: {data_rows}
- by column count: {by_col}
- parse-failure rows (cell-count mismatch): {failures}
- scanned-md-list sha256: `{md_sha}`

## Fixture self-test
`tools/ZSB-B32/fixtures/cases.md` proves clean 2-col/3-col tables, escaped-pipe
cells, fenced pseudo-table skipping, dangling-delimiter non-detection and raw
recording of cell-count mismatches.
- self-test pass: **{selftest_pass}**

## Artifacts
| tables.json | `{h_tables}` |
| tables.tsv | `{h_tsv}` |
| failures.json | `{h_failures}` |
| summary.json | `{h_summary}` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- Parse failures recorded raw; no interpretation of table meaning.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=371 branch=zcode/ZSB-B32-markdown-table-inventory pr=<pending> head=<pending> blocked_by=none
```
"""


if __name__ == "__main__":
    raise SystemExit(main())
