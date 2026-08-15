#!/usr/bin/env bash
# ZSB-H06 source-check: verify EVERY emitted test-side position and every
# reverse declaration position against the frozen read-only source base
# 64499dfa7abd49c73d9ecd6303c161071d4614cb (git blobs, never the working
# tree).
#
# Checked position classes (Go token positions: 1-based line, 1-based byte
# column):
#   * all 418 test entrypoint declared-name positions (table tests included)
#   * all 132 typed t.Run/b.Run/f.Fuzz subtest call positions (selector
#     expression must end with '.'+method)
#   * all 91 test lifecycle call positions (method-name token)
#   * all 145 helper declared-name positions
#   * all 185 helper lifecycle call positions (helper call positions)
#   * all 836 reverse ZSB-G01 declaration declared-name positions
#   * every unmatched/unknown record position (test-only entrypoints and
#     helpers, test-only call positions, dynamic-receiver sites, dynamic
#     subtest-name run sites) -- each is also covered by the classes above;
#     the script counts them separately for the Issue's minimum proof.
#
# A representative table (internal table-test entrypoint, external example,
# literal and dynamic subtest sites, helper, helper call position,
# dynamic-receiver unmatched site, the name-colliding-but-unjoined
# production method Run, and the single *_test.go declaration testingT) is
# printed for the Issue's source-check requirement.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<artifacts-dir>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ART="${3:-$REPO/zcode_docs/artifacts/ZSB-H06}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$ART" << 'PY'
import json
import subprocess
import sys

repo, source, art = sys.argv[1], sys.argv[2], sys.argv[3]

tests = json.load(open(f"{art}/tests.json", encoding="utf-8"))["tests"]
helpers = json.load(open(f"{art}/helpers.json", encoding="utf-8"))["helpers"]
unmatched = json.load(open(f"{art}/unmatched.json", encoding="utf-8"))["unmatched"]

IDENT_TAIL = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)

# (class, key, file, line, column, expected-token, mode)
#   mode "ident"  : expected identifier with non-identifier boundaries
#   mode "select" : selector expression starting at column must end '.<tok>'
checks = []
for x in tests:
    checks.append(("entrypoint", x["entrypoint_id"], x["file"], x["line"],
                   x["column"], x["name"], "ident"))
    for s in x["run_fuzz_sites"]:
        checks.append(("subtest_run_fuzz_site",
                       f"{x['entrypoint_id']} {s['method']}@{s['line']}",
                       s["file"], s["line"], s["column"], s["method"], "select"))
    for s in x["lifecycle"]["sites"]:
        checks.append(("test_lifecycle_site",
                       f"{x['entrypoint_id']} {s['method']}@{s['line']}",
                       s["file"], s["line"], s["column"], s["method"], "ident"))
for x in helpers:
    checks.append(("helper", f"{x['file']}::{x['name']}", x["file"],
                   x["line"], x["column"], x["name"], "ident"))
    for s in x["sites"]:
        checks.append(("helper_call_position",
                       f"{x['name']} {s['method']}@{s['line']}",
                       s["file"], s["line"], s["column"], s["method"], "ident"))
for key in unmatched["reverse_declarations_without_test_side_identity"]["items"]:
    # canonical key: package_path|receiver|name|kind|file:line:column
    # (package paths contain no '|' or ':', so a left split is exact)
    parts = key.split("|")
    name = parts[2]
    f, ln, col = parts[4].rsplit(":", 2)
    checks.append(("reverse_declaration", key, f, int(ln), int(col), name,
                   "ident"))

# unmatched/unknown records: every one of them re-verifies a position that is
# already in the classes above; count them for the minimum proof.
um_counts = {
    "test_only_entrypoints": len(unmatched["test_only_entrypoints"]),
    "test_only_helpers": len(unmatched["test_only_helpers"]),
    "test_only_run_fuzz_sites":
        len(unmatched["test_only_call_positions"]["run_fuzz_sites"]),
    "test_only_test_lifecycle_sites":
        len(unmatched["test_only_call_positions"]["test_lifecycle_sites"]),
    "test_only_helper_lifecycle_sites":
        len(unmatched["test_only_call_positions"]["helper_lifecycle_sites"]),
    "dynamic_receiver_sites":
        len(unmatched["unknown_runtime_facts"]["dynamic_receiver_sites"]),
    "dynamic_name_run_sites":
        len(unmatched["unknown_runtime_facts"]["dynamic_name_run_sites"]),
    "reverse_declarations_without_test_side_identity":
        unmatched["reverse_declarations_without_test_side_identity"]["count"],
}

files = sorted({c[2] for c in checks})
blobs = {}
for path in files:
    proc = subprocess.run(
        ["git", "-C", repo, "show", f"{source}:{path}"], capture_output=True)
    if proc.returncode != 0:
        print(f"SOURCE-CHECK FAIL: {path} missing at {source}")
        sys.exit(1)
    blobs[path] = proc.stdout.decode("latin-1").split("\n")

failures = []
for cls, key, path, line, column, token, mode in checks:
    lines = blobs[path]
    if line < 1 or line > len(lines):
        failures.append((cls, key, f"line {line} out of range"))
        continue
    text = lines[line - 1]
    start = column - 1
    end = start + len(token)
    if mode == "ident":
        if text[start:end] != token:
            failures.append((cls, key, (
                f"expected {token!r} at {path}:{line}:{column}, "
                f"found {text[start:end]!r}")))
            continue
        if start > 0 and text[start - 1] in IDENT_TAIL:
            failures.append((cls, key,
                             f"identifier boundary before name at "
                             f"{path}:{line}:{column}"))
            continue
        if end < len(text) and text[end] in IDENT_TAIL:
            failures.append((cls, key,
                             f"identifier boundary after name at "
                             f"{path}:{line}:{column}"))
    else:  # selector: expression from column must end with '.'+method
        if start >= len(text) or text[start] not in IDENT_TAIL:
            failures.append((cls, key, (
                f"no identifier starts at {path}:{line}:{column} "
                f"(found {text[start:start+1]!r})")))
            continue
        paren = text.find("(", start)
        expr = text[start:paren if paren != -1 else len(text)].rstrip()
        if not expr.endswith("." + token):
            failures.append((cls, key, (
                f"selector at {path}:{line}:{column} is {expr!r}, does not "
                f"end with '.{token}'")))

by_class = {}
for c in checks:
    by_class[c[0]] = by_class.get(c[0], 0) + 1

print(f"source base: {source}")
print(f"files fetched: {len(files)}")
print("positions checked by class:")
for k in sorted(by_class):
    print(f"  {k}: {by_class[k]}")
print(f"positions checked total: {len(checks)}")
print("unmatched/unknown records re-verified (positions in classes above):")
for k in sorted(um_counts):
    print(f"  {k}: {um_counts[k]}")
print(f"failures: {len(failures)}")
for cls, key, why in failures[:20]:
    print(f"  FAIL [{cls}] {key}: {why}")
if failures:
    sys.exit(1)

print()
print("representative entries:")
def show(cls, key, path, line, column, token):
    text = blobs[path][line - 1].strip()
    print(f"  {cls}")
    print(f"    {key}")
    print(f"    {path}:{line}:{column} -> {text}")

ep_table = next(x for x in tests
                if any(s.get("inside_range_loop")
                       for s in x["run_fuzz_sites"]))
show("internal table-test entrypoint",
     ep_table["entrypoint_id"], ep_table["file"], ep_table["line"],
     ep_table["column"], ep_table["name"])
site_lit = next((x, s) for x in tests for s in x["run_fuzz_sites"]
                if s["name_kind"] == "literal")
lit_name = site_lit[1].get("name_expr", site_lit[1].get("name"))
show("subtest site (literal name)",
     f"{site_lit[0]['entrypoint_id']} name={lit_name!r}",
     site_lit[1]["file"], site_lit[1]["line"], site_lit[1]["column"],
     site_lit[1]["method"])
site_dyn = next((x, s) for x in tests for s in x["run_fuzz_sites"]
                if s["name_kind"] == "dynamic")
show("subtest site (dynamic name, unmatched/unknown fact)",
     f"{site_dyn[0]['entrypoint_id']} name_expr={site_dyn[1]['name_expr']!r}",
     site_dyn[1]["file"], site_dyn[1]["line"], site_dyn[1]["column"],
     site_dyn[1]["method"])
ep_ext = next(x for x in tests if x["test_package_kind"] == "external")
show("external example entrypoint", ep_ext["entrypoint_id"], ep_ext["file"],
     ep_ext["line"], ep_ext["column"], ep_ext["name"])
hp = helpers[0]
show("helper (with call position below)", f"{hp['file']}::{hp['name']}",
     hp["file"], hp["line"], hp["column"], hp["name"])
hs = hp["sites"][0]
show("helper call position (lifecycle method)",
     f"{hp['name']} .{hs['method']}", hs["file"], hs["line"], hs["column"],
     hs["method"])
dr = unmatched["unknown_runtime_facts"]["dynamic_receiver_sites"][0]
show("dynamic-receiver unmatched site",
     f"{dr['enclosing_function']} .{dr['method']} "
     f"({dr['classification']})", dr["file"], dr["line"], dr["column"],
     dr["method"])
run_key = ("github.com/wcyws/xui/internal/node/install|ExecRunner|Run|method|"
           "internal/node/install/runner.go:25:19")
show("name-colliding production method (never joined by name)", run_key,
     "internal/node/install/runner.go", 25, 19, "Run")
tt_key = ("github.com/wcyws/xui/internal/node/install||testingT|interface|"
          "internal/node/install/fakes_test.go:145:6")
show("the only *_test.go declaration in the lookup", tt_key,
     "internal/node/install/fakes_test.go", 145, 6, "testingT")
print("SOURCE-CHECK PASS")
PY
