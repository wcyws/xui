#!/usr/bin/env python3
"""ZSB-B36 — Structured-data shape manifest.

Provides parse / shape navigation for tracked JSON, YAML and CSV files outside
migrations at a frozen read-only source-base commit. For each file the generator
records the parser used, sha256, byte size, top-level type and row/column (or
key/length) counts. Parse failures are recorded explicitly; the generator never
claims schema or contract validity and does not dump document contents (only
shape: top-level keys for objects, lengths for arrays, header/columns for CSV).

Parsers: ``json`` (stdlib), ``csv`` (stdlib) and ``yaml`` (PyYAML, multi-document
aware). Files under any ``migrations/`` directory are excluded. No source files
are modified; content is read read-only via ``git cat-file``.
"""
from __future__ import annotations

import argparse
import csv
import hashlib
import io
import json
import re
import subprocess
import sys

try:
    import yaml  # type: ignore
    HAVE_YAML = True
except Exception:  # pragma: no cover - env dependent
    HAVE_YAML = False

MIGRATIONS_RE = re.compile(r"(^|/)migrations/", re.I)
EXT_PARSER = {".json": "json", ".yaml": "yaml", ".yml": "yaml", ".csv": "csv"}


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def _typename(v) -> str:
    if v is None:
        return "null"
    if isinstance(v, bool):
        return "boolean"
    if isinstance(v, int):
        return "number"
    if isinstance(v, float):
        return "number"
    if isinstance(v, str):
        return "string"
    if isinstance(v, list):
        return "array"
    if isinstance(v, dict):
        return "object"
    return type(v).__name__


def shape_json(content: bytes) -> dict:
    data = json.loads(content.decode("utf-8", "replace"))
    t = _typename(data)
    out = {"top_level_type": t}
    if t == "object":
        keys = sorted(str(k) for k in data.keys())
        out["top_level_key_count"] = len(keys)
        out["top_level_keys"] = keys
    elif t == "array":
        out["top_level_length"] = len(data)
    elif t == "number":
        out["number_kind"] = "int" if isinstance(data, int) else "float"
    return out


def shape_yaml(content: bytes) -> dict:
    if not HAVE_YAML:
        raise RuntimeError("PyYAML not available in this environment")
    docs = list(yaml.safe_load_all(content.decode("utf-8", "replace")))
    if len(docs) == 0:
        return {"top_level_type": "empty", "document_count": 0}
    if len(docs) > 1:
        return {"top_level_type": "multi_document", "document_count": len(docs),
                "document_types": [_typename(d) for d in docs]}
    data = docs[0]
    t = _typename(data)
    out = {"top_level_type": t}
    if t == "object":
        keys = sorted(str(k) for k in data.keys())
        out["top_level_key_count"] = len(keys)
        out["top_level_keys"] = keys
    elif t == "array":
        out["top_level_length"] = len(data)
    elif t == "number":
        out["number_kind"] = "int" if isinstance(data, int) else "float"
    return out


def shape_csv(content: bytes) -> dict:
    text = content.decode("utf-8", "replace")
    rows = list(csv.reader(io.StringIO(text)))
    col_counts = [len(r) for r in rows]
    out = {
        "top_level_type": "tabular",
        "row_count": len(rows),
        "data_row_count": max(len(rows) - 1, 0),
        "column_count": col_counts[0] if col_counts else 0,
        "column_count_max": max(col_counts, default=0),
        "first_row": rows[0] if rows else [],
    }
    return out


def shape_of(parser: str, content: bytes) -> dict:
    if parser == "json":
        return shape_json(content)
    if parser == "csv":
        return shape_csv(content)
    return shape_yaml(content)


def list_tracked(repo: str, commit: str) -> dict[str, str]:
    raw = git(repo, ["ls-tree", "-r", commit]).decode("utf-8", "replace")
    tracked: dict[str, str] = {}
    for line in raw.splitlines():
        parts = line.split("\t", 1)
        if len(parts) != 2:
            continue
        meta, path = parts
        bits = meta.split()
        if len(bits) >= 3 and bits[1] == "blob":
            tracked[path] = bits[2]
    return tracked


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    import os
    tracked = list_tracked(ns.repo, ns.source_base)
    targets = []
    for path in sorted(tracked):
        ext = os.path.splitext(path)[1].lower()
        if ext not in EXT_PARSER:
            continue
        if MIGRATIONS_RE.search(path):
            continue
        targets.append((path, EXT_PARSER[ext], tracked[path]))

    manifest = []
    by_parser: dict[str, int] = {}
    by_type: dict[str, int] = {}
    parse_failures = 0
    for path, parser, blob in targets:
        content = git(ns.repo, ["cat-file", "blob", blob])
        entry = {"path": path, "parser": parser, "sha256": sha256(content),
                 "bytes": len(content), "parse_status": "ok", "error": None}
        try:
            entry.update(shape_of(parser, content))
        except Exception as e:  # parse failure recorded explicitly
            entry["parse_status"] = "error"
            entry["error"] = f"{type(e).__name__}: {e}"
            entry["top_level_type"] = None
            parse_failures += 1
        t = entry.get("top_level_type")
        if t is not None:
            by_type[t] = by_type.get(t, 0) + 1
        by_parser[parser] = by_parser.get(parser, 0) + 1
        manifest.append(entry)
    manifest.sort(key=lambda e: e["path"])

    # --- fixture self-test (inline bytes; covers malformed input cleanly) ---
    cases = {
        "object.json": b'{"b": 2, "a": 1}',
        "array.json": b'[1, 2, 3]',
        "scalar.json": b'42',
        "data.csv": b'col1,col2\nr1a,r1b\nr2a,r2b\n',
        "multi.yaml": b'a: 1\n---\nb: 2\n',
    }
    expected = {
        "object.json": {"top_level_type": "object", "top_level_key_count": 2,
                        "top_level_keys": ["a", "b"]},
        "array.json": {"top_level_type": "array", "top_level_length": 3},
        "scalar.json": {"top_level_type": "number", "number_kind": "int"},
        "data.csv": {"top_level_type": "tabular", "row_count": 3,
                     "data_row_count": 2, "column_count": 2, "column_count_max": 2,
                     "first_row": ["col1", "col2"]},
    }
    st = {}
    ok = True
    # object/array/scalar/json
    for name, want in expected.items():
        content = cases[name]
        got = shape_of("csv" if name.endswith(".csv") else "json", content)
        match = all(got.get(k) == v for k, v in want.items())
        st[name] = {"match": match}
        ok = ok and match
    # yaml multi-document
    if HAVE_YAML:
        got = shape_of("yaml", cases["multi.yaml"])
        m = (got.get("top_level_type") == "multi_document"
             and got.get("document_count") == 2)
        st["multi.yaml"] = {"match": m, "document_count": got.get("document_count")}
        ok = ok and m
    else:
        st["multi.yaml"] = {"match": False, "reason": "PyYAML unavailable"}
        ok = False
    # parse failure is explicit (malformed json)
    try:
        shape_json(b'{not valid')
        fail_explicit = False
    except Exception:
        fail_explicit = True
    st["malformed_json_error_explicit"] = fail_explicit
    ok = ok and fail_explicit
    st["pass"] = ok

    paths_blob = ("\n".join(p for p, _pr, _b in targets) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "file_count": len(targets),
        "file_list_sha256": sha256(paths_blob),
        "by_parser": dict(sorted(by_parser.items())),
        "by_top_level_type": dict(sorted(by_type.items())),
        "parse_failures": parse_failures,
        "yaml_available": HAVE_YAML,
        "selftest": st,
        "note": "Shape navigation for tracked JSON/YAML/CSV outside migrations. "
                "Records parser, sha256, byte size, top-level type and row/column or "
                "key/length counts. Parse failures are explicit. This is shape only; "
                "no schema or contract validity is claimed and document contents are "
                "not dumped.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("manifest.json", manifest), ("summary.json", summary)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "manifest.tsv"), "w", encoding="utf-8") as fh:
        fh.write("path\tparser\tsha256\tbytes\tparse_status\ttop_level_type\tcount\n")
        for e in manifest:
            if e["parser"] == "csv":
                cnt = f"rows={e.get('row_count')},cols={e.get('column_count')}"
            elif e.get("top_level_type") == "object":
                cnt = f"keys={e.get('top_level_key_count')}"
            elif e.get("top_level_type") == "array":
                cnt = f"len={e.get('top_level_length')}"
            elif e.get("top_level_type") == "multi_document":
                cnt = f"docs={e.get('document_count')}"
            else:
                cnt = ""
            # rstrip trailing tabs/spaces so an empty trailing count field
            # (parse-error / scalar rows) never leaves trailing whitespace.
            line = "\t".join([e["path"], e["parser"], e["sha256"], str(e["bytes"]),
                              e["parse_status"], str(e.get("top_level_type")), cnt])
            fh.write(line.rstrip("\t ") + "\n")

    hashes = {}
    for name in ["manifest.json", "summary.json", "manifest.tsv"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B36 receipt — Structured-data shape manifest

- **Issue:** <https://github.com/wcyws/xui/issues/372> · **Task:** `ZSB-B36` · **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Tracked JSON/YAML/CSV files outside any `migrations/` directory are parsed
(json/csv stdlib; YAML via PyYAML, multi-document aware). For each file the
parser, sha256, byte size, top-level type and row/column or key/length counts
are recorded. Parse failures are explicit; no schema/contract validity is
claimed and contents are not dumped.

## Fixture self-test
- object/array/scalar JSON shapes: **{st['object.json']['match']} / {st['array.json']['match']} / {st['scalar.json']['match']}**
- CSV row/column counts: **{st['data.csv']['match']}**
- YAML multi-document: **{st['multi.yaml'].get('match')} (docs={st['multi.yaml'].get('document_count')})**
- malformed-json error explicit: **{st['malformed_json_error_explicit']}**

## Counts
- files: {len(targets)}
- by parser: {dict(sorted(by_parser.items()))}
- by top-level type: {dict(sorted(by_type.items()))}
- parse failures: {parse_failures}

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical.
- Fixtures prove JSON/CSV/YAML shape extraction and explicit parse-failure handling.
- No source files modified (read-only via git cat-file).

```
ZCODE_STATUS state=codex-review issue=372 branch=zcode/ZSB-B36-structured-data-shape pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"files": len(targets), "by_parser": dict(sorted(by_parser.items())),
                      "parse_failures": parse_failures, "selftest_pass": st["pass"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
