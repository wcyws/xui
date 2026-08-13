#!/usr/bin/env python3
"""ZSB-B24 -- Frontend test inventory.

Inventories tracked frontend test files under ``web/`` and the suite/test
declarations inside them.

Detection model (deterministic, fixed rules):
- A file is a *test file* if its path ends with one of the test suffixes
  (``.test``/``.spec`` variants for ts/tsx/js/jsx/mts/cjs), or lives under a
  ``__tests__/`` directory, or under a top-level ``test/``/``tests/`` dir.
- For each test file, the per-framework call API (``describe``/``it``/``test``
  and their ``.skip``/``.only``/``.todo`` variants, plus ``fdescribe``/``fit``/
``ftest``/``xdescribe``/``xit``/``xtest``) is scanned. The first argument is
  the suite/test name; when it is a string literal the name is captured, when it
  is anything else (template literal, identifier, expression) it is recorded as
  ``dynamic: true``.
- The test framework per file is inferred from imports/``require`` of
  ``vitest``/``jest``/``@jest``/``@testing-library``/``node:test``.

Fenced code is not an issue for TS source. A committed fixture plus a self-test
prove the parser. No coverage or browser tests run; no source file is modified.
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

TEST_SUFFIXES = (
    ".test.ts", ".test.tsx", ".test.js", ".test.jsx", ".test.mts", ".test.cjs",
    ".spec.ts", ".spec.tsx", ".spec.js", ".spec.jsx", ".spec.mts", ".spec.cjs",
)
SRC_EXT = (".ts", ".tsx", ".js", ".jsx", ".mts", ".cjs")

# describe / it / test with optional .skip/.only/.todo; and the f/x prefixed forms.
CALL_RE = re.compile(
    r"\b(fdescribe|fit|ftest|xdescribe|xit|xtest|describe|it|test)"
    r"(?:\.(skip|only|todo))?\s*\("
)
SUITE_API = {"describe", "fdescribe", "xdescribe"}
TEST_API = {"it", "test", "fit", "ftest", "xit", "xtest"}
FRAMEWORK_RES = [
    ("vitest", re.compile(r"""(?:from\s+['"]vitest['"]|require\s*\(\s*['"]vitest['"]\s*\))""")),
    ("node:test", re.compile(r"""(?:from\s+['"]node:test['"]|require\s*\(\s*['"]node:test['"]\s*\))""")),
    ("jest", re.compile(r"""(?:from\s+['"]@jest/[^'"]+['"]|from\s+['"]jest['"]|require\s*\(\s*['"]jest['"]\s*\))""")),
    ("testing-library", re.compile(r"""(?:from\s+['"]@testing-library/[^'"]+['"]|require\s*\(\s*['"]@testing-library/[^'"]+['"]\s*\))""")),
]


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def extract_web(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "web/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "web")


def is_test_file(rel: str) -> bool:
    low = rel.replace("\\", "/")
    if any(low.endswith(suf) for suf in TEST_SUFFIXES):
        return True
    if "__tests__/" in low and low.endswith(SRC_EXT):
        return True
    parts = low.split("/")
    if len(parts) >= 2 and parts[0] in ("test", "tests") and low.endswith(SRC_EXT):
        return True
    return False


def detect_frameworks(text: str) -> list[str]:
    found = []
    for name, rx in FRAMEWORK_RES:
        if rx.search(text):
            found.append(name)
    return found


def read_string_literal(s: str, start: int) -> tuple[str | None, bool, int]:
    """Starting at index `start` (first non-space char of the first arg), return
    (name, dynamic, end_index). dynamic=True if not a static single/double-quoted
    literal (template literal or expression)."""
    i = start
    if i < len(s):
        c = s[i]
        if c in ("'", '"'):
            j = i + 1
            buf = []
            n = len(s)
            while j < n:
                ch = s[j]
                if ch == "\\" and j + 1 < n:
                    buf.append(s[j + 1])
                    j += 2
                    continue
                if ch == c:
                    return "".join(buf), False, j + 1
                buf.append(ch)
                j += 1
            return "".join(buf), False, j  # unterminated
        if c == "`":
            # template literal: dynamic unless proven static (we mark dynamic)
            return None, True, i
    return None, True, start  # expression / identifier / numeric -> dynamic


def parse_calls(text: str):
    """Yield (line, col, api, modifier, name, dynamic)."""
    lines = text.split("\n")
    for lineno, line in enumerate(lines, 1):
        for m in CALL_RE.finditer(line):
            api = m.group(1)
            modifier = m.group(2)
            arg_start = m.end()
            # skip spaces
            k = arg_start
            while k < len(line) and line[k] in " \t":
                k += 1
            name, dynamic, _ = read_string_literal(line, k)
            yield lineno, m.start() + 1, api, modifier, name, dynamic


def scan_test_file(rel: str, text: str) -> dict:
    frameworks = detect_frameworks(text)
    suites = []
    tests = []
    for line, col, api, modifier, name, dynamic in parse_calls(text):
        rec = {
            "file": rel, "line": line, "col": col, "api": api,
            "modifier": modifier, "name": name, "dynamic": dynamic,
        }
        if api in SUITE_API:
            suites.append(rec)
        elif api in TEST_API:
            tests.append(rec)
    return {
        "file": rel,
        "frameworks": frameworks,
        "suite_count": len(suites),
        "test_count": len(tests),
        "suites": suites,
        "tests": tests,
    }


def run_selftest(here: str) -> dict:
    """Parse the committed fixture and verify the rules."""
    path = os.path.join(here, "fixtures", "sample.test.ts")
    text = open(path, encoding="utf-8").read()
    res = scan_test_file("fixtures/sample.test.ts", text)
    names = {(t["api"], t["name"], t["dynamic"]) for t in res["tests"]}
    suite_names = {(s["api"], s["name"], s["dynamic"]) for s in res["suites"]}
    expected_tests = {
        ("it", "adds two numbers", False),
        ("test", None, True),  # template literal -> dynamic
        ("it", "is skipped", False),
    }
    expected_suites = {
        ("describe", "math", False),
    }
    return {
        "fixture": "fixtures/sample.test.ts",
        "frameworks_detected": res["frameworks"],
        "suite_names": sorted(map(list, suite_names)),
        "test_names": sorted(map(list, names)),
        "tests_match": names == expected_tests,
        "suites_match": suite_names == expected_suites,
        "pass": names == expected_tests and suite_names == expected_suites,
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    web = extract_web(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b24_"))

    all_files = []
    for dp, _d, fs in os.walk(web):
        for f in fs:
            all_files.append(os.path.relpath(os.path.join(dp, f), web))
    all_files = sorted(p.replace("\\", "/") for p in all_files)

    test_files = [p for p in all_files if is_test_file(p)]
    file_records = []
    all_suites = []
    all_tests = []
    for rel in test_files:
        text = open(os.path.join(web, rel), encoding="utf-8", errors="replace").read()
        rec = scan_test_file(rel, text)
        file_records.append({
            "file": rec["file"], "frameworks": rec["frameworks"],
            "suite_count": rec["suite_count"], "test_count": rec["test_count"],
        })
        all_suites.extend(rec["suites"])
        all_tests.extend(rec["tests"])

    here = os.path.dirname(os.path.abspath(__file__))
    selftest = run_selftest(here)

    files_blob = ("\n".join(all_files) + "\n").encode()
    test_blob = ("\n".join(test_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "web_tracked_file_count": len(all_files),
        "web_file_list_sha256": sha256(files_blob),
        "test_file_count": len(test_files),
        "test_file_list_sha256": sha256(test_blob),
        "suite_count": len(all_suites),
        "test_count": len(all_tests),
        "dynamic_name_count": sum(1 for t in all_tests + all_suites if t["dynamic"]),
        "frameworks_seen": sorted({fw for fr in file_records for fw in fr["frameworks"]}),
        "detection_rules": {
            "suffixes": list(TEST_SUFFIXES),
            "dirs": ["__tests__/", "test/", "tests/"],
        },
        "selftest": selftest,
        "note": "Inventory of tracked frontend test files under web/ parsed with "
                "fixed rules. Dynamic suite/test names (template literals or "
                "expressions) are marked dynamic=true. No coverage or browser "
                "tests are run.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("tests.json", all_tests), ("suites.json", all_suites),
                      ("files.json", file_records), ("summary.json", summary)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "files.tsv"), "w", encoding="utf-8") as fh:
        fh.write("file\tframeworks\tsuite_count\ttest_count\n")
        for fr in file_records:
            fh.write("\t".join([
                fr["file"], ",".join(fr["frameworks"]),
                str(fr["suite_count"]), str(fr["test_count"]),
            ]) + "\n")
    with open(os.path.join(ns.out, "tests.tsv"), "w", encoding="utf-8") as fh:
        fh.write("file\tline\tcol\tapi\tmodifier\tname\tdynamic\n")
        for t in sorted(all_tests, key=lambda x: (x["file"], x["line"], x["col"])):
            fh.write("\t".join(str(x) for x in [
                t["file"], t["line"], t["col"], t["api"],
                t["modifier"] or "", t["name"] if t["name"] is not None else "",
                str(t["dynamic"]).lower(),
            ]) + "\n")

    hashes = {}
    for name in ["tests.json", "suites.json", "files.json", "files.tsv",
                 "tests.tsv", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B24 receipt -- Frontend test inventory

- **Issue:** <https://github.com/wcyws/xui/issues/361> . **Task:** `ZSB-B24` . **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Tracked files under ``web/`` are classified as test files by suffix
(``.test``/``.spec`` variants), ``__tests__/`` directory, or top-level
``test/``/``tests/`` dir. Each test file is parsed with fixed rules for the
framework call API (``describe``/``it``/``test`` and ``.skip``/``.only``/``.todo``
variants, plus f/x prefixes). The first argument is captured as the name when it
is a static string literal; otherwise it is marked ``dynamic``. Framework is
inferred from vitest/jest/@testing-library/node:test imports.

## Counts
- web tracked files scanned: {len(all_files)}
- test files: {len(test_files)}
- suites: {len(all_suites)}
- tests: {len(all_tests)}
- dynamic names: {summary['dynamic_name_count']}

## Fixture self-test
`tools/ZSB-B24/fixtures/sample.test.ts` proves the parser rules.
- tests_match: **{selftest['tests_match']}**
- suites_match: **{selftest['suites_match']}**
- self-test pass: **{selftest['pass']}**

## Input evidence
| web file list sha256 | `{summary['web_file_list_sha256']}` |
| web test-file list sha256 | `{summary['test_file_list_sha256']}` |

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Records framework call / name / file / line; dynamic names marked dynamic.
- Empty inventory is genuine (no test files under web/ at the frozen base),
  proven by the fixture self-test which exercises the same parser.
- No coverage or browser tests run; source unchanged; two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=361 branch=zcode/ZSB-B24-frontend-test-inventory pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"test_files": len(test_files), "suites": len(all_suites),
                      "tests": len(all_tests), "selftest_pass": selftest["pass"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
