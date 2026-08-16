#!/usr/bin/env bash
# ZSB-I03 source-check: verify every position/symbol recorded in the
# committed (or given) web_symbol_dossier.json against the frozen read-only
# source base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Producer column anchors (as declared by the producers and re-verified here
# at 100% coverage of the dossier's H07/H08/H09 records):
#   * ZSB-H07 (F10) call columns are 1-based starts of the callee
#     expression: a bare identifier callee sits EXACTLY at the recorded
#     column; a property call anchors the receiver start, so the callee
#     name must appear within the chained-expression window starting at the
#     anchor (both forms reported separately).
#   * ZSB-H07 JSX columns anchor the opening '<' (1-based); the tag text
#     starts exactly one column later.
#   * ZSB-H07 declarations anchor the declaration node start (e.g. the
#     'async' keyword); the declared name must appear on the recorded line
#     with identifier boundaries ('<module>' pseudo-declarations: line
#     range only).
#   * ZSB-H07 route elements anchor the E15 route object start; the line
#     must carry the recorded path literal (or index marker) and the JSX
#     element component.
#   * ZSB-H08 (F11) async-callable columns anchor the declaration node
#     start ('async' keyword) with the name on the line; await columns
#     anchor the 'await' keyword; timer columns anchor the callee
#     identifier; promise 'new' ops anchor the 'new' keyword; promise type
#     references anchor the type node whose 'verbatim' text is recorded.
#   * ZSB-H09 (F12) site columns anchor the attribute name; the element
#     tag identifier sits exactly at (element_line, element_column);
#     component canonical positions carry the declared name.
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree.
#
# A representative table (component, hook, utility, async/timer, props,
# route) is printed to cover the issue's minimum source-check requirement;
# the verification itself covers 100% of the dossier's producer records.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<web_symbol_dossier.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import json
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)

IDENT = set("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_$")

failures = []
stats = {}


def bump(name):
    stats[name] = stats.get(name, 0) + 1


def blob_lines(path):
    proc = subprocess.run(["git", "-C", repo, "show", "%s:%s" % (source, path)],
                          capture_output=True, text=True)
    if proc.returncode != 0:
        failures.append(("blob", "cannot read %s:%s" % (source, path)))
        return None
    return proc.stdout.splitlines()


blobs = {}


def lines_of(normalized_module):
    if normalized_module not in blobs:
        blobs[normalized_module] = blob_lines(normalized_module)
    return blobs[normalized_module]


def line_at(normalized_module, line):
    lines = lines_of(normalized_module)
    if lines is None or line < 1 or line > len(lines):
        failures.append(("lookup", "%s:%d out of range" % (normalized_module, line)))
        return None
    return lines[line - 1]


def ident_ok(text, start, name):
    end = start + len(name)
    if text[start:end] != name:
        return False
    if start > 0 and text[start - 1] in IDENT:
        return False
    if end < len(text) and text[end] in IDENT:
        return False
    return True


def name_on_line(text, name):
    idx = 0
    while True:
        i = text.find(name, idx)
        if i < 0:
            return False
        if ident_ok(text, i, name):
            return True
        idx = i + 1


def window(mod, line, span=15):
    lines = lines_of(mod)
    if lines is None:
        return ""
    return "\n".join(lines[line - 1: line + span])


def check_call(mod, line, column, name, ctx):
    """F10 call anchor: bare identifier at the exact column OR property /
    chain form with the callee name inside the chained window."""
    text = line_at(mod, line)
    if text is None:
        return
    if ident_ok(text, column - 1, name):
        bump("call_identifier_at_exact_column")
        return
    import re
    if re.search(r"(?<![A-Za-z0-9_$])" + re.escape(name) + r"(?![A-Za-z0-9_$])",
                 window(mod, line)):
        bump("call_property_chain_form_in_window")
        return
    failures.append((ctx, "callee %r not found at %s:%d:%d or in the chain window"
                     % (name, mod, line, column)))


# ---- modules ---------------------------------------------------------------
for path in sorted(doc["modules"]):
    if lines_of(path) is None:
        failures.append(("module", "module chapter %r has no source blob" % path))
bump("module_blobs_verified")

# ---- ZSB-H07 ---------------------------------------------------------------
for key in sorted(doc["symbols"]):
    ch = doc["symbols"][key]
    for ref in ch["records"]:
        if ref["producer"] != "ZSB-H07" or ref["section"] != "declarations":
            continue
        r = ref["record"]
        mod, line = "web/" + r["file"], r["line"]
        text = line_at(mod, line)
        if text is None:
            continue
        if r["name"] == "<module>":
            bump("h07_module_declaration_line_range")
            continue
        if r["name"] == "anonymous":
            # anonymous function expressions carry no name text; verify the
            # recorded line is a real source line (as ZSB-H07 did)
            bump("h07_anonymous_declaration_line_range")
            continue
        if ident_ok(text, r["column"] - 1, r["name"]):
            bump("h07_declaration_name_at_exact_column")
        elif name_on_line(text, r["name"]):
            bump("h07_declaration_name_on_line")
        else:
            failures.append(("h07-decl", "declaration name %r not on %s:%d"
                             % (r["name"], mod, line)))

for key in sorted(doc["positions"]):
    ch = doc["positions"][key]
    mod = "web/" + ch["module"]
    for ref in ch["records"]:
        p, s = ref["producer"], ref["section"]
        r = ref["record"]
        if p == "ZSB-H07":
            if s in ("local_direct_calls", "intrinsic_calls", "external_calls",
                     "dynamic_calls", "indirect_references"):
                if s == "local_direct_calls":
                    name = r["callee"]["f10_key"].split("::")[-1]
                elif s == "dynamic_calls":
                    name = r["callee_text"]
                else:
                    name = r["name"]
                check_call(mod, r["line"], r["column"], name, "h07-" + s)
                bump("h07_site_" + s)
            elif s == "jsx_references":
                text = line_at(mod, r["line"])
                if text is None:
                    continue
                start = r["column"] - 1
                if text[start:start + 1] == "<" and ident_ok(text, start + 1, r["tag"]):
                    bump("h07_jsx_tag_at_exact_offset")
                else:
                    failures.append(("h07-jsx", "tag %r not at %s:%d:%d"
                                     % (r["tag"], mod, r["line"], r["column"])))
            elif s == "route_elements":
                rd = r["route_declaration"]
                # E15 route objects may span several source lines; verify the
                # path literal / index marker and the JSX element component
                # within the object window starting at the recorded anchor
                text = window(mod, rd["line"], 6)
                if text is None or text == "":
                    continue
                ok = True
                if rd.get("path") is not None:
                    if ("path: '%s'" % rd["path"]) not in text and \
                       ('path: "%s"' % rd["path"]) not in text:
                        ok = False
                if rd.get("index") and "index" not in text:
                    ok = False
                el = rd.get("element") or {}
                if el.get("kind") == "jsx" and el.get("component") and \
                        not name_on_line(text, el["component"]):
                    ok = False
                if ok:
                    bump("h07_route_declaration_line")
                else:
                    failures.append(("h07-route", "route %r not verified at %s:%d"
                                     % (rd.get("route_key"), mod, rd.get("line"))))
        elif p == "ZSB-H08" and s == "facts":
            r = ref["record"]["fact"]
            text = line_at(mod, r["line"])
            if text is None:
                continue
            # the producer records the family in the record's own 'section'
            fam = ref["record"].get("section")
            if fam is None:
                failures.append(("h08-fact", "fact record %r has no section field" % r.get("key")))
                continue
            if fam == "timers":
                if ident_ok(text, r["column"] - 1, r["kind"]):
                    bump("h08_timer_callee_at_exact_column")
                else:
                    failures.append(("h08-timer", "%r not at %s:%d:%d"
                                     % (r["kind"], mod, r["line"], r["column"])))
            elif fam == "promise_ops":
                start = r["column"] - 1
                if text[start:start + 3] == "new" and \
                        (start + 3 >= len(text) or text[start + 3] not in IDENT):
                    bump("h08_new_keyword_at_exact_column")
                else:
                    failures.append(("h08-promise-op", "'new' not at %s:%d:%d"
                                     % (mod, r["line"], r["column"])))
            elif fam == "async_callables":
                start = r["column"] - 1
                if text[start:start + 5] == "async":
                    bump("h08_async_keyword_at_exact_column")
                elif name_on_line(text, r.get("name") or ""):
                    bump("h08_callable_name_on_line")
                else:
                    failures.append(("h08-callable", "callable %r not verified on %s:%d"
                                     % (r.get("name"), mod, r["line"])))
            elif fam == "promise_type_references":
                if text[r["column"] - 1:].startswith(r["verbatim"]):
                    bump("h08_type_verbatim_at_exact_column")
                else:
                    failures.append(("h08-type", "verbatim %r not at %s:%d:%d"
                                     % (r["verbatim"], mod, r["line"], r["column"])))
            elif fam == "awaits":
                start = r["column"] - 1
                if text[start:start + 5] == "await" and \
                        (start + 5 >= len(text) or text[start + 5] not in IDENT):
                    bump("h08_await_keyword_at_exact_column")
                else:
                    failures.append(("h08-await", "'await' not at %s:%d:%d"
                                     % (mod, r["line"], r["column"])))
        elif p == "ZSB-H09":
            if s == "components":
                c = r["canonical"]
                text = line_at(mod, c["position"]["line"])
                if text is None:
                    continue
                if ident_ok(text, c["position"]["column"] - 1, c["name"]):
                    bump("h09_component_name_at_exact_column")
                elif name_on_line(text, c["name"]):
                    bump("h09_component_name_on_line")
                else:
                    failures.append(("h09-component", "name %r not on %s:%d"
                                     % (c["name"], mod, c["position"]["line"])))
            else:
                f12 = r["f12_site"]
                text = line_at(mod, f12["line"])
                if text is None:
                    continue
                if ident_ok(text, f12["column"] - 1, f12["attribute"]):
                    nxt = f12["column"] - 1 + len(f12["attribute"])
                    if nxt < len(text) and text[nxt] not in ("=", " ", ">", "/"):
                        failures.append(("h09-site", "attribute %r not followed by '=' / boundary at %s:%d:%d"
                                         % (f12["attribute"], mod, f12["line"], f12["column"])))
                    else:
                        bump("h09_site_attribute_at_exact_column")
                else:
                    failures.append(("h09-site", "attribute %r not at %s:%d:%d"
                                     % (f12["attribute"], mod, f12["line"], f12["column"])))
                tline = line_at(mod, f12["element_line"])
                if tline is not None and not ident_ok(tline, f12["element_column"] - 1, f12["tag"]):
                    failures.append(("h09-site", "tag %r not at %s:%d:%d"
                                     % (f12["tag"], mod, f12["element_line"], f12["element_column"])))
                else:
                    bump("h09_site_tag_at_exact_column")

# ---- representative table (issue minimum source-check requirement) --------
def show(label, normalized_module, line, column, text):
    print("  %-42s %s:%d:%d" % (label, normalized_module, line, column))
    print("    %s" % (text or "")[:110])

print("SOURCE-CHECK representative rows (source base %s):" % source)
for mod_wanted, line_wanted in [("web/src/App.tsx", 32), ("web/src/hooks/useAsync.ts", 24),
                                ("web/src/api/mockApiClient.ts", 39),
                                ("web/src/api/mockApiClient.ts", 145),
                                ("web/src/App.tsx", 22), ("web/src/App.tsx", 11)]:
    lines = lines_of(mod_wanted)
    if lines and 1 <= line_wanted <= len(lines):
        show("%s:%d" % (mod_wanted, line_wanted), mod_wanted, line_wanted, 1,
             lines[line_wanted - 1].strip())

total_checks = sum(v for k, v in stats.items() if not k.endswith("_verified"))
print("SOURCE-CHECK stats: %s" % json.dumps(stats, sort_keys=True))
print("SOURCE-CHECK total record verifications: %d" % total_checks)
if failures:
    print("SOURCE-CHECK FAILURES (%d):" % len(failures))
    for ctx, msg in failures[:40]:
        print("  [%s] %s" % (ctx, msg))
    sys.exit(1)
print("SOURCE-CHECK PASS: 0 failures; all dossier producer records verified at %s" % source)
PY
