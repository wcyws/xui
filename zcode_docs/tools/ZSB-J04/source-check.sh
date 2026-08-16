#!/usr/bin/env bash
# ZSB-J04 source-check: verify the route/navigation facts recorded in the
# committed (or given) ZSB-J04 artifacts against the frozen read-only source
# base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Producer column anchors (as declared by the producers and re-verified here
# at 100% coverage of the carried ZSB-E15 facts):
#   * ZSB-E15 route declarations anchor the route object start; the object
#     window starting at the recorded line must carry the recorded path
#     literal (or the index marker) and the element component (plus every
#     literal element attribute value).
#   * ZSB-E15 route tables anchor the call's callee identifier exactly.
#   * ZSB-E15 navigation sites anchor the JSX opening '<' (1-based); the tag
#     identifier starts exactly one column later.
#   * ZSB-E15 router usage sites anchor the tag identifier / callee
#     identifier exactly; unmatched usage sites are closing tags
#     ('/' immediately before the '<' of the identifier).
#   * ZSB-I03 H09 to-attribute sites anchor the attribute name exactly; the
#     element tag identifier sits at (element_line, element_column) with the
#     declared '<' = identifier-column - 1 relation.
#   * joined component symbols: the component name appears on every
#     declaring-section line recorded in the neighborhood.
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree.
#
# A representative table (root route, param route, splat route, dynamic nav,
# literal nav, route table) is printed to cover the issue's minimum
# source-check requirement; the verification itself covers 100% of the
# carried E15 route/navigation facts.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<artifacts-dir>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ART="${3:-$REPO/zcode_docs/artifacts/ZSB-J04}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$ART" << 'PY'
import json
import subprocess
import sys

repo, source, art_dir = sys.argv[1], sys.argv[2], sys.argv[3]

routes_doc = json.load(open(art_dir + "/route_symbol_neighborhoods.json", encoding="utf-8"))
nav_doc = json.load(open(art_dir + "/navigation_sites.json", encoding="utf-8"))
unmatched_doc = json.load(open(art_dir + "/unmatched.json", encoding="utf-8"))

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
    if start < 0 or end > len(text) or text[start:end] != name:
        return False
    if start > 0 and text[start - 1] in IDENT:
        return False
    if end < len(text) and text[end] in IDENT:
        return False
    return True


def window(mod, line, span):
    lines = lines_of(mod)
    if lines is None:
        return ""
    return "\n".join(lines[line - 1: line + span])


# ---- route tables -----------------------------------------------------------
for tk, tb in sorted(routes_doc["route_tables"].items()):
    j = tb["i03_call_position_join"]
    text = line_at(tb["normalized_module"], tb["line"])
    if text is None:
        continue
    if ident_ok(text, tb["column"] - 1, tb["api"]):
        bump("route_table_callee_at_exact_column")
    else:
        failures.append(("route-table", "%s not at %s:%d:%d"
                         % (tb["api"], tb["normalized_module"], tb["line"], tb["column"])))
    if j["g07_joins_e15_route_table_table_key"] != tk:
        failures.append(("route-table", "embedded table_key != %r" % tk))
    else:
        bump("route_table_embedded_table_key_agrees")

# ---- route declarations -----------------------------------------------------
for rk, nb in sorted(routes_doc["neighborhoods"].items()):
    pf = nb["path_facts"]
    text = window(nb["normalized_module"], nb["line"], 6)
    ok = True
    if pf["path"] is not None:
        if ("path: '%s'" % pf["path"]) not in text and ('path: "%s"' % pf["path"]) not in text:
            ok = False
    if pf["index"] and "index" not in text:
        ok = False
    cj = nb["component_symbol_join"]
    if cj["component"] not in text:
        ok = False
    for attr in nb["element_attributes"]:
        if attr.get("kind") == "literal" and ('%s="%s"' % (attr.get("name"), attr.get("value"))) not in text:
            ok = False
    if ok:
        bump("route_declaration_window_verified")
    else:
        failures.append(("route", "route %r window not verified at %s:%d"
                         % (rk, nb["normalized_module"], nb["line"])))

    # exact component symbol: name on every recorded declaring-section line
    for sec, ln in sorted(cj["declaring_section_lines"].items()):
        text = line_at(cj["normalized_component_module"], ln)
        if text is None:
            continue
        if ident_ok(text, 0, cj["component"]) or cj["component"] in text:
            bump("component_declaring_line_%s" % sec)
        else:
            failures.append(("component", "%s not on %s:%d (section %s)"
                             % (cj["component"], cj["normalized_component_module"], ln, sec)))

    # element JSX site: '<' at the exact anchor column, tag one column later
    ej = nb["element_jsx_join"]
    module, line, column, tag = ej["position_key"].rsplit(":", 3)[0], \
        int(ej["position_key"].rsplit(":", 3)[1]), int(ej["position_key"].rsplit(":", 3)[2]), \
        ej["position_key"].rsplit(":", 3)[3]
    text = line_at("web/" + module, line)
    if text is None:
        continue
    if text[column - 1:column] == "<" and ident_ok(text, column, tag):
        bump("element_jsx_tag_at_exact_offset")
    else:
        failures.append(("element-jsx", "tag %r not at %s:%d:%d"
                         % (tag, module, line, column)))

# ---- navigation sites -------------------------------------------------------
for nk, site in sorted(nav_doc["sites"].items()):
    tf = site["to_facts"]
    text = line_at(site["normalized_module"], site["line"])
    if text is None:
        continue
    if text[site["column"] - 1:site["column"]] == "<" and ident_ok(text, site["column"], site["api"]):
        bump("nav_jsx_open_at_exact_column")
    else:
        failures.append(("nav", "<%s not at %s:%d:%d"
                         % (site["api"], site["normalized_module"], site["line"], site["column"])))
    if tf["to_kind"] == "literal":
        # literal to value appears on the element line
        if tf["to"] is not None and ('"%s"' % tf["to"]) in window(site["normalized_module"], site["line"], 2):
            bump("nav_literal_to_on_element")
        else:
            failures.append(("nav-to", "literal to %r not found near %s:%d"
                             % (tf["to"], site["normalized_module"], site["line"])))
    if tf["to_expression"]:
        if tf["to_expression"] in window(site["normalized_module"], site["line"], 4):
            bump("nav_dynamic_expression_verbatim")
        else:
            failures.append(("nav-to", "dynamic expression %r not found near %s:%d"
                             % (tf["to_expression"], site["normalized_module"], site["line"])))
    for a in site["i03_attribute_sites"]:
        atext = line_at(site["normalized_module"], int(a["position_key"].split(":")[-2]))
        if atext is None:
            continue
        col = int(a["position_key"].split(":")[-1])
        if ident_ok(atext, col - 1, a["attribute"]):
            bump("nav_attribute_at_exact_column")
        else:
            failures.append(("nav-attr", "attribute %r not at %s"
                             % (a["attribute"], a["position_key"])))

# ---- router usage sites -----------------------------------------------------
for u in nav_doc["router_symbol_usage"]:
    for s in u["sites"]:
        text = line_at(s["normalized_module"], s["line"])
        if text is None:
            continue
        if s["join_status"] == "joined":
            if s["join_anchor"] == "jsx_opening_tag_identifier_column":
                if text[s["column"] - 2:s["column"] - 1] == "<" and ident_ok(text, s["column"] - 1, u["name"]):
                    bump("usage_opening_tag_identifier_verified")
                else:
                    failures.append(("usage", "opening tag %r not at %s:%d:%d"
                                     % (u["name"], s["normalized_module"], s["line"], s["column"])))
            else:
                if ident_ok(text, s["column"] - 1, u["name"]):
                    bump("usage_callee_identifier_verified")
                else:
                    failures.append(("usage", "callee %r not at %s:%d:%d"
                                     % (u["name"], s["normalized_module"], s["line"], s["column"])))
        else:
            if text[s["column"] - 2:s["column"] - 1] == "/" and ident_ok(text, s["column"] - 1, u["name"]):
                bump("usage_closing_tag_identifier_verified")
            else:
                failures.append(("usage-unmatched", "closing tag %r not at %s:%d:%d"
                                 % (u["name"], s["normalized_module"], s["line"], s["column"])))

# ---- unmatched references resolve 1:1 to the canonical unmatched sites ---------
ref_sites = set()
for e in unmatched_doc["e15_router_symbol_usage_sites_without_i03_position"]:
    slot = e.get("canonical_slot", "")
    ok = (e.get("canonical_artifact") == "navigation_sites.json"
          and isinstance(slot, str)
          and slot.startswith("router_symbol_usage[name=") and slot.endswith("].sites"))
    parts = str(e.get("canonical_site_key", "")).rsplit(":", 2)
    ok = ok and len(parts) == 3 and parts[1].isdigit() and parts[2].isdigit()
    if not ok:
        failures.append(("unmatched-ref", "malformed/dangling reference %r" % e))
        continue
    ref_sites.add((slot[len("router_symbol_usage[name="):-len("].sites")],
                   parts[0], int(parts[1]), int(parts[2])))
recomputed = {(u["name"], s["module"], s["line"], s["column"])
              for u in nav_doc["router_symbol_usage"] for s in u["sites"]
              if s["join_status"] != "joined"}
if ref_sites == recomputed:
    bump("unmatched_usage_references_resolve")
else:
    failures.append(("unmatched", "unmatched references %s != recomputed canonical unmatched sites %s"
                     % (sorted(ref_sites), sorted(recomputed))))

# ---- router import statements -------------------------------------------------
for st in nav_doc["router_import_statements"]:
    text = line_at(st["normalized_module"], st["line"])
    if text is None:
        continue
    if "react-router-dom" in text and "import" in text:
        bump("router_import_statement_line_verified")
    else:
        failures.append(("import", "router import statement not on %s:%d"
                         % (st["normalized_module"], st["line"])))

# ---- representative table -------------------------------------------------------
print("SOURCE-CHECK representative rows (source base %s):" % source)
for mod_wanted, line_wanted in [("web/src/App.tsx", 10), ("web/src/App.tsx", 11),
                                ("web/src/App.tsx", 17), ("web/src/App.tsx", 27),
                                ("web/src/AppShell.tsx", 34),
                                ("web/src/pages/NodesPage.tsx", 49)]:
    lines = lines_of(mod_wanted)
    if lines and 1 <= line_wanted <= len(lines):
        print("  %-34s %s:%d" % ("%s:%d" % (mod_wanted.split("/", 1)[1], line_wanted),
                                 mod_wanted, line_wanted))
        print("    %s" % lines[line_wanted - 1].strip()[:110])

total_checks = sum(v for k, v in stats.items() if not k.endswith("_agree"))
print("SOURCE-CHECK stats: %s" % json.dumps(stats, sort_keys=True))
print("SOURCE-CHECK total record verifications: %d" % total_checks)
if failures:
    print("SOURCE-CHECK FAILURES (%d):" % len(failures))
    for ctx, msg in failures[:40]:
        print("  [%s] %s" % (ctx, msg))
    sys.exit(1)
print("SOURCE-CHECK PASS: 0 failures; all carried route/navigation facts verified at %s" % source)
PY
