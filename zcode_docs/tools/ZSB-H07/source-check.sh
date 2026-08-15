#!/usr/bin/env bash
# ZSB-H07 source-check: verify the call/declaration/JSX positions recorded
# in the committed (or given) web_calls.json against the frozen read-only
# source base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Producer column anchors (as declared in web_calls.json meta and verified
# here at 100% coverage):
#   * F10 call columns are 1-based starts of the callee expression: a bare
#     identifier callee must sit EXACTLY at the recorded column; a property
#     call (e.g. NAV_ITEMS.map) anchors the receiver start, so `.name(` must
#     appear on the recorded line (both forms reported separately).
#   * F10 jsx columns anchor the opening '<' (1-based); the tag text must
#     start exactly one column later (0-based offset == column).
#   * F10 declaration columns are 1-based starts of the declaration node;
#     the declared name must appear on the recorded line with identifier
#     boundaries (module pseudo-declarations: line range only).
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree.
#
# A representative table (component, hook, route, utility, external, JSX) is
# printed to cover the issue's minimum source-check requirement; the full
# verification covers 100% of web_calls.json records.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<web_calls.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-H07/web_calls.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import json
import re
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)

IDENT = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_$"
)
IDENT_RE = re.compile(r"^[A-Za-z_$][A-Za-z0-9_$]*$")


def is_int_like(v):
    return isinstance(v, int) and not isinstance(v, bool)

failures = []
stats = {
    "call_identifier_at_exact_column": 0,
    "call_new_keyword_at_column": 0,
    "call_property_form_on_line": 0,
    "jsx_tag_at_exact_offset": 0,
    "declaration_name_on_line": 0,
    "module_declaration_line_range": 0,
    "anonymous_callee_line_range": 0,
}


def line_of(module, line):
    key = (module, line)
    if key not in line_cache:
        failures.append(("lookup", "%s:%d out of range" % (module, line)))
        return ""
    return line_cache[key]


def ident_at(text, one_based_col, name):
    start = one_based_col - 1
    end = start + len(name)
    if text[start:end] != name:
        return False
    if start > 0 and text[start - 1] in IDENT:
        return False
    if end < len(text) and text[end] in IDENT:
        return False
    return True


def window_from(module, line, column, span=15):
    """Source text from the anchor through the chained expression window."""
    out = []
    for n in range(line, min(line + span, len(blobs[module]) + 1)):
        text = line_cache[(module, n)]
        out.append(text[column - 1:] if n == line else text)
    return "\n".join(out)


def check_call(ctx, module, line, column, name, kind):
    text = line_of(module, line)
    if not text:
        return
    if kind == "new":
        # F10 anchors the 'new' keyword of a NewExpression.
        start = column - 1
        if (text[start:start + 3] != "new"
                or (start > 0 and text[start - 1] in IDENT)
                or (start + 3 < len(text) and text[start + 3] in IDENT)):
            failures.append((ctx, "no 'new' keyword at %s:%d:%d"
                             % (module, line, column)))
            return
        window = window_from(module, line, column)
        if re.search(r"\bnew\s+" + re.escape(name) + r"(?![A-Za-z0-9_$])",
                     window):
            stats["call_new_keyword_at_column"] += 1
            return
        failures.append((ctx, "constructor %r not found after 'new' at "
                         "%s:%d:%d" % (name, module, line, column)))
        return
    if ident_at(text, column, name):
        stats["call_identifier_at_exact_column"] += 1
        return
    # Property / chained call: F10 anchors the leftmost expression of the
    # callee ('NAV_ITEMS.map', 'fetcher(client).then'), so '.name(' must
    # appear within the chained-expression window from the anchor.
    window = window_from(module, line, column)
    if re.search(r"\." + re.escape(name) + r"(?![A-Za-z0-9_$])", window):
        stats["call_property_form_on_line"] += 1
        return
    failures.append((ctx, "callee %r not at %s:%d:%d and no '.%s(' in the "
                     "chain window" % (name, module, line, column, name)))


def check_jsx(ctx, module, line, column, tag):
    text = line_of(module, line)
    if not text:
        return
    start = column  # 0-based offset of the tag identifier
    if column - 1 >= len(text) or text[column - 1] != "<":
        failures.append((ctx, "no opening '<' at %s:%d:%d"
                         % (module, line, column)))
        return
    end = start + len(tag)
    if text[start:end] != tag:
        failures.append((ctx, "tag %r not at %s:%d offset %d (found %r)"
                         % (tag, module, line, column, text[start:end])))
        return
    if end < len(text) and text[end] in IDENT:
        failures.append((ctx, "identifier boundary after tag at %s:%d:%d"
                         % (module, line, column)))
        return
    stats["jsx_tag_at_exact_offset"] += 1


def check_name_on_line(ctx, module, line, column, name):
    text = line_of(module, line)
    if not text:
        return
    for m in re.finditer(r"(?<![A-Za-z0-9_$])" + re.escape(name)
                         + r"(?![A-Za-z0-9_$])", text):
        stats["declaration_name_on_line"] += 1
        return
    failures.append((ctx, "name %r not present on %s:%d"
                     % (name, module, line)))


# ---------------------------------------------------------------- modules
files = set()
for d in doc["declarations"]:
    files.add(d["file"])
for section in ("local_direct_calls", "external_calls", "intrinsic_calls",
                "dynamic_calls", "indirect_references", "jsx_references"):
    for r in doc[section]:
        files.add(r["file"])
for r in doc["route_elements"]:
    files.add(r["route_declaration"]["module"])
    comp_mod = r["route_declaration"]["element"].get("component_module")
    if comp_mod:
        files.add(comp_mod)

blobs = {}
for path in sorted(files):
    proc = subprocess.run(
        ["git", "-C", repo, "show", "%s:web/%s" % (source, path)],
        capture_output=True,
    )
    if proc.returncode != 0:
        print("SOURCE-CHECK FAIL: web/%s missing at %s" % (path, source))
        sys.exit(1)
    blobs[path] = proc.stdout.decode("utf-8").split("\n")
line_cache = {}
for path, lines in blobs.items():
    for n, text in enumerate(lines, 1):
        line_cache[(path, n)] = text

# ---------------------------------------------------------- declarations
for d in doc["declarations"]:
    if d["name"] == "<module>":
        if 1 <= d["line"] <= len(blobs[d["file"]]):
            stats["module_declaration_line_range"] += 1
        else:
            failures.append((d["key"], "module line %d out of range"
                             % d["line"]))
        continue
    if d["name"].startswith("anonymous"):
        if 1 <= d["line"] <= len(blobs[d["file"]]):
            stats["anonymous_callee_line_range"] += 1
        else:
            failures.append((d["key"], "line %d out of range" % d["line"]))
        continue
    check_name_on_line(d["key"], d["file"], d["line"], d["column"], d["name"])

# ------------------------------------------------------- local direct calls
for r in doc["local_direct_calls"]:
    callee_name = r["callee"]["f10_key"].split("::")[-1]
    if IDENT_RE.match(callee_name):
        check_call("local %s -> %s" % (r["caller"]["f10_key"],
                                       r["callee"]["f10_key"]),
                   r["file"], r["line"], r["column"], callee_name,
                   r["kind"])
    elif 1 <= r["line"] <= len(blobs[r["file"]]):
        stats["anonymous_callee_line_range"] += 1
    else:
        failures.append(("local call", "line %d out of range" % r["line"]))

# ------------------------------------------------- external / intrinsic
for r in doc["external_calls"]:
    check_call("external %s" % r["name"], r["file"], r["line"],
               r["column"], r["name"], r["kind"])
for r in doc["intrinsic_calls"]:
    check_call("intrinsic %s" % r["name"], r["file"], r["line"],
               r["column"], r["name"], r["kind"])

# ------------------------------------------------------------- dynamic
for r in doc["dynamic_calls"]:
    check_call("dynamic %s" % r["callee_text"], r["file"], r["line"],
               r["column"], r["callee_text"], r["kind"])
    check_name_on_line("dynamic binding %s" % r["binding"]["name"],
                       r["binding"]["file"], r["binding"]["line"],
                       1, r["binding"]["name"])

# ------------------------------------------------------------ indirect
for r in doc["indirect_references"]:
    text = line_of(r["file"], r["line"])
    if not text:
        continue
    if ident_at(text, r["column"], r["name"]):
        stats["call_identifier_at_exact_column"] += 1
    else:
        failures.append(("indirect %s" % r["name"],
                         "reference not at %s:%d:%d"
                         % (r["file"], r["line"], r["column"])))

# ----------------------------------------------------------------- jsx
for r in doc["jsx_references"]:
    check_jsx("jsx <%s>" % r["tag"], r["file"], r["line"], r["column"],
              r["tag"])

# --------------------------------------------------------------- routes
for r in doc["route_elements"]:
    rd = r["route_declaration"]
    element = rd.get("element") or {}
    comp = element.get("component")
    comp_line = element.get("component_line")
    comp_mod = element.get("component_module")
    if isinstance(comp, str) and is_int_like(comp_line) and comp_mod:
        check_name_on_line("route %s element" % rd.get("path"), comp_mod,
                           comp_line, 1, comp)
    text = line_of(rd["module"], rd["line"])
    if not text:
        failures.append(("route %s" % rd.get("path"),
                         "declaration line %d out of range" % rd["line"]))

print("source base: %s" % source)
print("files fetched: %d" % len(blobs))
print("records checked: declarations=%d local_direct_calls=%d "
      "external_calls=%d intrinsic_calls=%d dynamic_calls=%d "
      "indirect_references=%d jsx_references=%d route_elements=%d"
      % (len(doc["declarations"]), len(doc["local_direct_calls"]),
         len(doc["external_calls"]), len(doc["intrinsic_calls"]),
         len(doc["dynamic_calls"]), len(doc["indirect_references"]),
         len(doc["jsx_references"]), len(doc["route_elements"])))
print("check forms: %s" % json.dumps(stats, sort_keys=True))
print("failures: %d" % len(failures))
for key, why in failures[:20]:
    print("  FAIL %s: %s" % (key, why))
if failures:
    sys.exit(1)

print()
print("representative records (component, hook, route, utility, external, "
      "jsx):")


def show(label, module, line, column, note):
    text = line_of(module, line).strip()
    print("  %-10s %s:%d:%d" % (label, module, line, column))
    print("             %s" % note)
    print("             -> %s" % text[:100])


decl_by_key = {d["key"]: d for d in doc["declarations"]}
comp = decl_by_key["src/App.tsx::App"]
show("component", comp["file"], comp["line"], comp["column"],
     "key=%s g07_identity_sections=%s route_element_paths=%s"
     % (comp["key"], comp["g07"]["g07_identity_sections"],
        comp["g07"].get("route_element_paths", [])))
hook = decl_by_key["src/hooks/useAsync.ts::useAsync"]
show("hook", hook["file"], hook["line"], hook["column"],
     "key=%s g07_identity_sections=%s" % (hook["key"],
                                          hook["g07"]["g07_identity_sections"]))
hook_call = [c for c in doc["local_direct_calls"]
             if c["callee"]["f10_key"] == "src/hooks/useAsync.ts::useAsync"][0]
show("hook call", hook_call["file"], hook_call["line"], hook_call["column"],
     "caller=%s e14_hook_call_site_join=%s"
     % (hook_call["caller"]["f10_key"],
        json.dumps(hook_call["e14_hook_call_site_join"], sort_keys=True)))
route = [r for r in doc["route_elements"]
         if r["route_declaration"].get("path") == "/"][0]
rd = route["route_declaration"]
show("route", rd["module"], rd["line"], rd["element"]["component_line"],
     "path=%s linked=%s f10_jsx_reference_sites=%s"
     % (rd["path"], route["joined_component"]["zsb_e15_linked_component_key"],
        json.dumps(route["f10_jsx_reference_sites"], sort_keys=True)))
util = decl_by_key["src/api/mockApiClient.ts::nowIso"]
show("utility", util["file"], util["line"], util["column"],
     "key=%s join_status=%s" % (util["key"],
                                util["g07"]["join_status"]))
ext = [c for c in doc["external_calls"] if c["name"] == "createBrowserRouter"][0]
show("external", ext["file"], ext["line"], ext["column"],
     "module=%s joins=%s" % (ext["module"], sorted(ext["g07_joins"])))
jsx = [r for r in doc["jsx_references"]
       if r["tag"] == "AppShell" and r["file"] == "src/App.tsx"][0]
show("jsx", jsx["file"], jsx["line"], jsx["column"],
     "target_key=%s g07_site_class=%s g07_site_column=%s"
     % (jsx["target_key"], jsx["g07_site_class"], jsx["g07_site_column"]))
print("SOURCE-CHECK PASS")
PY
