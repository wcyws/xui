#!/usr/bin/env bash
# ZSB-H09 source-check: verify every joined identity recorded in the
# committed (or given) web_props.json against the frozen read-only source
# base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# For EVERY record the identifier at the recorded file:line:column (1-based
# line, 1-based UTF-8 character column, exactly as produced by the ZSB-F12
# TypeScript checker) must match exactly, with non-identifier boundaries on
# both sides:
#   * all 19 joined component declarations ((export )?function <name>( ...);
#   * all 25 prop field property signatures;
#   * all 7 interface props types ((export )?interface <Name>) and all 6
#     inline type literals ("{" at the recorded column);
#   * all 192 JSX attribute assignment sites (direct literal/identifier/
#     expression, shorthand with no "=", spread 0);
#   * all 217 ZSB-G07 JSX element records (tag at the element position);
#   * all 13 route declarations ("{" at the route position; the balanced
#     window contains the element component tag, the literal path and the
#     index property when recorded).
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree, so
# the check works from any plain clone containing the commit.
#
# A representative table is printed for the issue's minimum source-check
# requirement (direct, shorthand, spread, intrinsic, unresolved), plus
# component, prop-field and route representatives.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<web_props.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-H09/web_props.json}"
NAV="${4:-$REPO/zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" "$NAV" << 'PY'
import json
import re
import subprocess
import sys

repo, source, doc_path, nav_path = (
    sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
)

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)
with open(nav_path, "r", encoding="utf-8") as fh:
    nav = json.load(fh)

files = set()
for key, comp in doc["components"].items():
    files.add("web/" + comp["canonical"]["module"])
    for fld in comp["props"]["fields"]:
        files.add("web/" + fld["declared_at"]["file"])
    da = comp["props"].get("props_type_declared_at")
    if da:
        files.add("web/" + da["file"])
for section in ("assignment_sites", "intrinsic_sites", "external_sites"):
    for site in doc[section].values():
        files.add("web/" + site["f12_site"]["file"])
for m in nav["modules"]:
    if m["path"].startswith("web/src/"):
        files.add(m["path"])
for r in (doc["unresolved_tag_sites"] or []) + (doc["dynamic_tag_sites"] or []):
    files.add("web/" + r["file"])

blobs = {}
for path in sorted(files):
    proc = subprocess.run(
        ["git", "-C", repo, "show", "%s:%s" % (source, path)],
        capture_output=True,
    )
    if proc.returncode != 0:
        print("SOURCE-CHECK FAIL: %s missing at %s" % (path, source))
        sys.exit(1)
    blobs[path] = proc.stdout.decode("utf-8").split("\n")

IDENT_TAIL = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_$"
)

failures = []
checked = {"component": 0, "prop_field": 0, "props_type": 0,
           "attribute": 0, "element": 0, "route": 0}


def ident_at(path, line, column, name, what, key):
    lines = blobs[path]
    if line < 1 or line > len(lines):
        failures.append((key, "%s line %d out of range" % (what, line)))
        return False
    text = lines[line - 1]
    start = column - 1
    end = start + len(name)
    if text[start:end] != name:
        failures.append(
            (key, "%s expected %r at %s:%d:%d, found %r"
             % (what, name, path, line, column, text[start:end]))
        )
        return False
    if start > 0 and text[start - 1] in IDENT_TAIL:
        failures.append(
            (key, "%s boundary before name at %s:%d:%d"
             % (what, path, line, column))
        )
        return False
    if end < len(text) and text[end] in IDENT_TAIL:
        failures.append(
            (key, "%s boundary after name at %s:%d:%d"
             % (what, path, line, column))
        )
        return False
    return True


def balanced_window(path, line, column, key):
    lines = blobs[path]
    text = lines[line - 1]
    start = column - 1
    if not text[start:].startswith("{"):
        failures.append(
            (key, "route does not start with '{' at %s:%d:%d"
             % (path, line, column))
        )
        return None
    buf = text[start:]
    depth = 0
    i = 0
    while True:
        if buf[i] == "{":
            depth += 1
        elif buf[i] == "}":
            depth -= 1
            if depth == 0:
                return buf[: i + 1]
        i += 1
        if i >= len(buf):
            line += 1
            if line > len(lines):
                failures.append((key, "route window unbalanced in %s" % path))
                return None
            buf += lines[line - 1]


# 1) component declarations
for key, comp in doc["components"].items():
    can = comp["canonical"]
    path = "web/" + can["module"]
    lines = blobs[path]
    text = lines[can["position"]["line"] - 1]
    rest = text[can["position"]["column"] - 1:]
    if not re.match(
        r"(export )?function %s\(" % re.escape(can["name"]), rest
    ):
        failures.append(
            (key, "component declaration mismatch at %s:%d:%d: %r"
             % (path, can["position"]["line"], can["position"]["column"],
                rest[:40]))
        )
    else:
        checked["component"] += 1

# 2) prop fields and props types
for key, comp in doc["components"].items():
    for fld in comp["props"]["fields"]:
        da = fld["declared_at"]
        if ident_at("web/" + da["file"], da["line"], da["column"],
                    fld["name"], "prop_field", key + "#" + fld["name"]):
            checked["prop_field"] += 1
    da = comp["props"].get("props_type_declared_at")
    if da:
        path = "web/" + da["file"]
        text = blobs[path][da["line"] - 1]
        rest = text[da["column"] - 1:]
        ok = False
        if da.get("kind") == "interface_declaration":
            name = comp["props"]["props_type_name"]
            ok = re.match(
                r"(export )?interface %s\b" % re.escape(name), rest
            ) is not None
        else:
            ok = rest.startswith("{")
        if ok:
            checked["props_type"] += 1
        else:
            failures.append(
                (key, "props type mismatch at %s:%d:%d: %r"
                 % (path, da["line"], da["column"], rest[:40]))
            )

# 3) assignment sites (direct / shorthand / spread / unresolved classes)
shorthand_keys = doc["classifications"]["shorthand_attribute_sites"][
    "site_keys"
]
for section in ("assignment_sites", "intrinsic_sites", "external_sites"):
    for site_key, site in doc[section].items():
        s = site["f12_site"]
        path = "web/" + s["file"]
        if not ident_at(path, s["line"], s["column"], s["attribute"],
                        "attribute", site_key):
            continue
        if s.get("assignment_kind") == "shorthand":
            text = blobs[path][s["line"] - 1]
            end = s["column"] - 1 + len(s["attribute"])
            if text[end:].lstrip().startswith("="):
                failures.append(
                    (site_key, "shorthand attribute has '=' at %s:%d"
                     % (path, s["line"]))
                )
                continue
        checked["attribute"] += 1

# 4) ZSB-G07 JSX element records
element_checked = 0
for m in nav["modules"]:
    for bucket in ("local", "intrinsic", "external"):
        for r in (m.get("jsx_sites") or {}).get(bucket) or []:
            if ident_at("web/" + r["file"], r["line"], r["column"],
                        r["tag"], "element", r["file"] + ":" + str(r["line"])
                        + ":" + str(r["column"])):
                element_checked += 1
checked["element"] = element_checked

# 5) route declarations
route_checked = 0
for m in nav["modules"]:
    for r in (m.get("router") or {}).get("route_declarations") or []:
        path = "web/" + r["module"]
        w = balanced_window(path, r["line"], r["column"], r["route_key"])
        if w is None:
            continue
        ok = "<%s" % r["element"]["component"] in w
        if ok and r["path_kind"] == "literal" and r["path"] is not None:
            ok = "'%s'" % r["path"] in w
        if ok and r["index"]:
            ok = "index" in w
        if ok:
            route_checked += 1
        else:
            failures.append(
                (r["route_key"], "route window lacks element/path/index "
                 "evidence in %s:%d" % (path, r["line"]))
            )
checked["route"] = route_checked

print("source base: %s" % source)
print("files fetched: %d" % len(blobs))
print("positions checked: %d %s" % (
    sum(checked.values()), json.dumps(checked, sort_keys=True)))
print("failures: %d" % len(failures))
for key, why in failures[:20]:
    print("  FAIL %s: %s" % (key, why))
if failures:
    sys.exit(1)

print()
print("representative entries (issue minimum proof: direct, shorthand, "
      "spread, intrinsic, unresolved):")


def site_row(label, site):
    s = site["f12_site"]
    text = blobs["web/" + s["file"]][s["line"] - 1].strip()
    print("  %-11s %s" % (label, site["site_key"]))
    j = site["joins"]
    print("              assignment_kind=%s tag=%s attribute=%s"
          % (s.get("assignment_kind"), s["tag"], s["attribute"]))
    if j.get("component"):
        print("              component=%s export=%s"
              % (j["component"]["normalized_key"],
                 j["export"]["status"] if j["export"] else "n/a"))
    if j.get("routes"):
        print("              routes=%s"
              % ",".join(r["route_key"] for r in j["routes"]))
    print("              %s:%d:%d -> %s" % (s["file"], s["line"], s["column"],
                                            text[:90]))


def first_of_kind(section, kind):
    for site_key in sorted(doc[section]):
        site = doc[section][site_key]
        if site["f12_site"].get("assignment_kind") == kind:
            return site
    return None


first_by_key = {}
for site_key in sorted(doc["assignment_sites"]):
    first_by_key.setdefault(
        doc["assignment_sites"][site_key]["f12_site"].get(
            "assignment_kind"
        ),
        doc["assignment_sites"][site_key],
    )
for kind in ("literal", "identifier", "expression"):
    site = first_by_key.get(kind)
    if site:
        site_row("direct/%s" % kind, site)
sh_key = shorthand_keys[0] if shorthand_keys else None
if sh_key:
    for section in ("assignment_sites", "intrinsic_sites", "external_sites"):
        if sh_key in doc[section]:
            site_row("shorthand", doc[section][sh_key])
            break
intr_keys = sorted(doc["intrinsic_sites"])
if intr_keys:
    site_row("intrinsic", doc["intrinsic_sites"][intr_keys[0]])
ext_keys = sorted(doc["external_sites"])
if ext_keys:
    site_row("external", doc["external_sites"][ext_keys[0]])
print("  %-11s %d records in the frozen input; nothing to source-check; "
      "preserved verbatim" % ("spread",
                              doc["classifications"]["spread_attribute_sites"]
                              ["count"]))
print("  %-11s %d records in the frozen input; nothing to source-check; "
      "preserved verbatim" % ("unresolved",
                              len(doc["unresolved_tag_sites"])))
print("  %-11s %d records in the frozen input; nothing to source-check; "
      "preserved verbatim" % ("dynamic", len(doc["dynamic_tag_sites"])))

comp_key = sorted(doc["components"])[0]
comp = doc["components"][comp_key]
can = comp["canonical"]
print()
print("component representative: %s" % can["normalized_key"])
print("  declaration at web/%s:%d:%d -> %s"
      % (can["module"], can["position"]["line"], can["position"]["column"],
         blobs["web/" + can["module"]][can["position"]["line"] - 1].strip()
         [:90]))
print("  export_identity=%s routes=%d prop_fields=%d"
      % (comp["export_identity"]["status"], len(comp["routes"]),
         len(comp["props"]["fields"])))
route_comp = next(
    (k for k in sorted(doc["components"]) if doc["components"][k]["routes"]),
    None,
)
if route_comp:
    r = doc["components"][route_comp]["routes"][0]
    print("route representative: %s -> path=%r index=%s parent=%s"
          % (r["route_key"], r["path"], r["index"], r["parent_route_key"]))
print("SOURCE-CHECK PASS")
PY
