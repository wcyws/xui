#!/usr/bin/env bash
# ZSB-K07 frozen-source check: every joined repository path of both K07
# artifacts must exist at the read-only source base 64499dfa (git blobs),
# and every positioned carried fact must still sit on a valid line with a
# representative token of its own record. Exit 1 on any mismatch.
#
# Checks (all recomputed from the artifacts, never hardcoded):
#   1. every joined repository path in route_path_history.json /
#      navigation_path_history.json path_history_records exists as a blob
#      at 64499dfa;
#   2. every carried record with a (module, line) has line <= blob line
#      count and column >= 1;
#   3. representative token checks: route table line contains its api;
#      Link/NavLink site lines contain '<' + api; router import statement
#      lines contain the module specifier; router import binding lines
#      contain the local name; usage site lines contain the symbol name;
#      literal route paths and component names appear in their modules.
#
# Usage: ./source-check.sh [<repo-root>] [<source-base>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE_BASE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ART="$REPO/zcode_docs/artifacts/ZSB-K07"

git -C "$REPO" cat-file -e "$SOURCE_BASE^{commit}"

REPO_DIR="$REPO" SOURCE_BASE="$SOURCE_BASE" ART="$ART" python3 - << 'PY'
import json
import os
import subprocess
import sys

repo = os.environ["REPO_DIR"]
base = os.environ["SOURCE_BASE"]
art = os.environ["ART"]

failures = []


def blob_lines(path):
    out = subprocess.run(["git", "-C", repo, "cat-file", "blob",
                          "%s:%s" % (base, path)],
                         capture_output=True)
    if out.returncode != 0:
        return None
    return out.stdout.decode("utf-8").splitlines()


with open(os.path.join(art, "route_path_history.json"), encoding="utf-8") as fh:
    route = json.load(fh)
with open(os.path.join(art, "navigation_path_history.json"),
          encoding="utf-8") as fh:
    nav = json.load(fh)

# 1. every joined repository path exists at the frozen source base
joined = sorted(set(route["path_history_records"])
                | set(nav["path_history_records"]))
path_checks = line_checks = token_checks = 0
for path in joined:
    lines = blob_lines(path)
    if lines is None:
        failures.append("joined repository path %r is not a blob at %s"
                        % (path, base))
        continue
    path_checks += 1

    def check_line(module_src, line, column, what, tokens=None):
        global line_checks, token_checks
        p = "web/" + module_src
        if line < 1 or column < 1:
            failures.append("%s: non-positive position %r" % (what, line))
            return
        ls = blob_lines(p)
        if ls is None:
            failures.append("%s: module %r missing at %s" % (what, p, base))
            return
        if line > len(ls):
            failures.append("%s: line %d beyond %s (%d lines)"
                            % (what, line, p, len(ls)))
            return
        line_checks += 1
        for token in tokens or ():
            if token not in ls[line - 1]:
                failures.append("%s: line %d of %s does not contain %r"
                                % (what, line, p, token))
            else:
                token_checks += 1

    # route-side records living on this path
    for key, rec in route["neighborhoods"].items():
        if "web/" + rec["module"] != path:
            continue
        check_line(rec["module"], rec["line"], rec["column"],
                   "neighborhood %s" % key, ("{",))
        decl = rec["declaration"]
        if decl.get("path_kind") == "literal":
            blob = "\n".join(blob_lines(path))
            if decl["path"] not in blob:
                failures.append("neighborhood %s: literal path %r not in %s"
                                % (key, decl["path"], path))
            else:
                token_checks += 1
        csj = rec["component_symbol_join"]
        comp_module = csj["component_module"]
        comp_lines = blob_lines("web/" + comp_module)
        if comp_lines is None:
            failures.append("neighborhood %s: component module %r missing"
                            % (key, comp_module))
        elif csj["component"] not in "\n".join(comp_lines):
            failures.append("neighborhood %s: component %r not in %s"
                            % (key, csj["component"], comp_module))
        else:
            token_checks += 1
    for key, rec in route["route_tables"].items():
        if "web/" + rec["module"] == path:
            check_line(rec["module"], rec["line"], rec["column"],
                       "route table %s" % key, (rec["api"],))

    # navigation-side records living on this path
    for key, rec in nav["sites"].items():
        if "web/" + rec["module"] == path:
            check_line(rec["module"], rec["line"], rec["column"],
                       "navigation site %s" % key,
                       ("<" + rec["api"],) if rec["api"] in ("Link",
                                                             "NavLink")
                       else (rec["api"],))
    for section, tokfield in (("router_import_statements", None),
                              ("router_imports", "local"),
                              ("dynamic_facts", None)):
        for rec in nav[section]:
            if "web/" + rec["module"] != path:
                continue
            line = rec.get("line") or rec["record"].get("line")
            if line is None:
                continue
            tokens = None
            if tokfield:
                tokens = (rec[tokfield],)
            elif section == "router_import_statements":
                tokens = (rec["record"]["specifier"],)
            else:
                tokens = (rec["record"]["api"],)
            check_line(rec["module"], line, 1,
                       "%s %s" % (section, rec.get("record",
                                                   {}).get("nav_key",
                                                           "")), tokens)
    for group in nav["router_symbol_usage"]:
        for site in group["sites"]:
            if "web/" + site["module"] == path:
                check_line(site["module"], site["line"], site["column"],
                           "usage site %s %s:%s:%s"
                           % (group["name"], site["module"], site["line"],
                              site["column"]),
                           (group["name"],))

print("source-check at %s: %d joined paths exist, %d positioned line "
      "checks, %d token checks, %d failures"
      % (base[:8], path_checks, line_checks, token_checks, len(failures)))
for f in failures:
    print("  FAIL: %s" % f)
sys.exit(1 if failures else 0)
PY
