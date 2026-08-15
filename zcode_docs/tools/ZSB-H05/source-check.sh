#!/usr/bin/env bash
# ZSB-H05 source-check: verify every identity position recorded in the
# committed (or given) ZSB-H05 artifacts against the frozen read-only source
# base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Checks (all mechanical, read-only):
#   1. cross-base fact: 1472317 (ZSB-F06/ZSB-G03 producer base) is an
#      ancestor of the source base and their diff touches no production Go
#      or frozen Web file.
#   2. every interface declaration position (27): the identifier at
#      file:line:column matches the canonical name with non-identifier
#      boundaries, and the line is a `type NAME interface` declaration.
#   3. every resolved satisfaction-pair type-side declaration position (64)
#      and every method receiver-type declaration position: identifier
#      match; for struct/interface kinds the line is a `type NAME <kind>`
#      declaration.
#   4. every method declaration position (117): identifier match AND the
#      receiver form recorded by ZSB-F06 agrees with the source line —
#      `func (r *T) M` for pointer form, `func (r T) M` (or `func (T) M`)
#      for value form, with generic `[T]` receivers allowed — plus the
#      method name match.
#   5. every test-only pair type-side declaration line (62) recorded in
#      unmatched.json: a `type NAME <kind>` declaration in the *_test.go
#      file recorded by ZSB-G03.
#   6. every ZSB-F06 func position listed in unmatched.json (305): the
#      identifier at file:line:column matches the func name.
#
# A representative table (embedded-method interface, pointer receiver,
# value receiver, generic value receiver, interface-valued type side,
# test-only interface and test-only fake type side) is printed to cover the
# issue's minimum source-check requirement; the full verification covers
# 100% of the positions recorded in the artifacts.
#
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<artifact-dir>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ART="${3:-$REPO/zcode_docs/artifacts/ZSB-H05}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

echo "== cross-base fact =="
git -C "$REPO" merge-base --is-ancestor \
  147231777d3e84e2519df8f27f4166bd506cc8be "$SOURCE"
echo "ancestor: OK (1472317 is an ancestor of $SOURCE)"
CHANGED=$(git -C "$REPO" diff --name-only \
  147231777d3e84e2519df8f27f4166bd506cc8be "$SOURCE")
echo "changed paths between the bases:"
echo "$CHANGED" | sed 's/^/  /'
if echo "$CHANGED" | grep -Eq '\.go$|^web/|\.tsx$|\.ts$'; then
  echo "SOURCE-CHECK FAIL: production Go/Web files differ between the bases" >&2
  exit 1
fi
echo "no production Go/Web file touched: OK"

python3 - "$REPO" "$SOURCE" "$ART" << 'PY'
import json
import re
import subprocess
import sys

repo, source, art = sys.argv[1], sys.argv[2], sys.argv[3]

docs = {}
for name in ("interfaces", "methods", "unmatched", "summary"):
    with open("%s/%s.json" % (art, name), "r", encoding="utf-8") as fh:
        docs[name] = json.load(fh)

ident_checks = []   # (label, file, line, column, name, kind_hint)
form_checks = []    # (label, file, line, receiver, method, form)
type_lines = []     # (label, file, line, name, kind)

ifdoc = docs["interfaces"]
for ck, rec in sorted(ifdoc["interfaces"].items()):
    can = rec["canonical"]
    pos = can["position"]
    ident_checks.append(("interface %s" % ck, pos["file"], pos["line"],
                         pos["column"], can["name"], "interface"))
    for pair in rec["satisfaction_pairs"]:
        res = pair["type_side"]["zsb_g01_declaration"]
        if res["joined"]:
            p = res["position"]
            ident_checks.append(
                ("pair type side %s" % pair["pair_key"], p["file"], p["line"],
                 p["column"], pair["type_side"]["name"], res["kind"])
            )

mdoc = docs["methods"]
for mk, rec in sorted(mdoc["methods"].items()):
    can = rec["canonical"]
    pos = can["position"]
    ident_checks.append(("method %s" % mk, pos["file"], pos["line"],
                         pos["column"], can["name"], None))
    form_checks.append((
        "receiver form %s" % mk, pos["file"], pos["line"], can["receiver"],
        can["name"], rec["signature_zsb_f06"]["receiver"]["form"],
    ))
    rt = rec["receiver_type_declaration"]
    if rt is not None:
        p = rt["position"]
        ident_checks.append(("receiver type of %s" % mk, p["file"], p["line"],
                             p["column"], can["receiver"], rt["kind"]))

udoc = docs["unmatched"]
for section, item_key in (
    ("satisfaction_pair_type_sides_without_zsb_g01_declaration", None),
    ("zsb_f06_func_callables_out_of_method_scope", None),
):
    for item in udoc["unmatched"][section]["items"]:
        if "zsb_g03_test_only_type_declaration" in item:
            td = item["zsb_g03_test_only_type_declaration"]
            type_lines.append(("test-only type side %s" % item["pair_key"],
                               td["file"], td["line"], item["type_side"]["name"],
                               td["kind"]))
        else:
            pos = item["position"]
            name = item["zsb_f06_key"].split(".")[-1]
            ident_checks.append(("func %s" % item["zsb_f06_key"], pos["file"],
                                 pos["line"], pos["column"], name, None))

files = sorted({c[1] for c in ident_checks} | {c[1] for c in form_checks}
               | {c[1] for c in type_lines})
blobs = {}
for path in files:
    proc = subprocess.run(
        ["git", "-C", repo, "show", "%s:%s" % (source, path)],
        capture_output=True,
    )
    if proc.returncode != 0:
        print("SOURCE-CHECK FAIL: %s missing at %s" % (path, source))
        sys.exit(1)
    blobs[path] = proc.stdout.decode("latin-1").split("\n")

IDENT_TAIL = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)
FORM_RE = re.compile(
    r"^\s*func\s*\(\s*(?:[A-Za-z_]\w*\s+)?(?P<star>\*)?\s*"
    r"(?P<recv>[A-Za-z_]\w*)(?:\[[^\]]*\])?\s*\)\s*(?P<name>[A-Za-z_]\w*)\b"
)

failures = []
for label, path, line, column, name, kind in ident_checks:
    lines = blobs[path]
    if line < 1 or line > len(lines):
        failures.append((label, "line %d out of range" % line))
        continue
    text = lines[line - 1]
    start, end = column - 1, column - 1 + len(name)
    if text[start:end] != name:
        failures.append((label, "expected %r at %s:%d:%d, found %r"
                         % (name, path, line, column, text[start:end])))
        continue
    if start > 0 and text[start - 1] in IDENT_TAIL:
        failures.append((label, "identifier boundary before name"))
        continue
    if end < len(text) and text[end] in IDENT_TAIL:
        failures.append((label, "identifier boundary after name"))
        continue
    if kind in ("struct", "interface") and not re.match(
        r"^\s*type\s+%s(?:\[[^\]]*\])?\s+%s\b" % (re.escape(name), kind), text
    ):
        failures.append((label, "line is not a `type %s %s` declaration"
                         % (name, kind)))

for label, path, line, recv, name, form in form_checks:
    text = blobs[path][line - 1]
    mo = FORM_RE.match(text)
    if not mo:
        failures.append((label, "line is not a method declaration: %r"
                         % text.strip()))
        continue
    if mo.group("recv") != recv or mo.group("name") != name:
        failures.append((label, "receiver/method mismatch on %r" % text.strip()))
        continue
    starred = mo.group("star") is not None
    if starred != (form == "pointer"):
        failures.append((label, "receiver form %r disagrees with %r"
                         % (form, text.strip())))

for label, path, line, name, kind in type_lines:
    text = blobs[path][line - 1]
    if not re.match(r"^\s*type\s+%s\b" % re.escape(name), text):
        failures.append((label, "line is not a `type %s` declaration: %r"
                         % (name, text.strip())))
        continue
    if kind in ("struct", "interface") and not re.search(r"\b%s\b" % kind,
                                                          text):
        failures.append((label, "kind %r not on the declaration line" % kind))

print()
print("source base: %s" % source)
print("files fetched: %d" % len(files))
print("identifier positions checked: %d" % len(ident_checks))
print("receiver-form method lines checked: %d" % len(form_checks))
print("test-only type declaration lines checked: %d" % len(type_lines))
print("failures: %d" % len(failures))
for label, why in failures[:20]:
    print("  FAIL %s: %s" % (label, why))
if failures:
    sys.exit(1)

print()
print("representative entries:")


def line_of(path, line):
    return blobs[path][line - 1].strip()


# embedded-method interface
for ck, rec in sorted(ifdoc["interfaces"].items()):
    mc = rec["method_counts_zsb_f14"]
    if mc["embedded_elements"] > 0:
        pos = rec["canonical"]["position"]
        print("  embedded    %s (explicit=%d expanded=%d embedded=%d)"
              % (ck, mc["explicit"], mc["expanded"], mc["embedded_elements"]))
        print("              %s:%d -> %s" % (pos["file"], pos["line"],
                                             line_of(pos["file"], pos["line"])))
        break

# pointer / value / generic receiver methods
shown = set()
for mk, rec in sorted(mdoc["methods"].items()):
    sig = rec["signature_zsb_f06"]
    form = sig["receiver"]["form"]
    generic = bool(sig["receiver"]["type_params"])
    tag = ("generic+" + form) if generic else form
    if tag in shown:
        continue
    shown.add(tag)
    pos = rec["canonical"]["position"]
    print("  %-12s %s" % (tag, mk))
    print("               %s" % sig["signature"])
    print("               %s:%d -> %s" % (pos["file"], pos["line"],
                                          line_of(pos["file"], pos["line"])))

# interface-valued resolved type side
for ck, rec in sorted(ifdoc["interfaces"].items()):
    for pair in rec["satisfaction_pairs"]:
        res = pair["type_side"]["zsb_g01_declaration"]
        if res["joined"] and res["kind"] == "interface":
            p = res["position"]
            print("  %-12s %s" % ("iface side", pair["pair_key"]))
            print("               %s:%d -> %s" % (p["file"], p["line"],
                                                  line_of(p["file"], p["line"])))
            break
    else:
        continue
    break

# test-only interface + test-only fake type side
for ck, rec in sorted(ifdoc["interfaces"].items()):
    if rec["test_only"]:
        pos = rec["canonical"]["position"]
        print("  %-12s %s (test_only=true)" % ("test-only", ck))
        print("               %s:%d -> %s" % (pos["file"], pos["line"],
                                              line_of(pos["file"], pos["line"])))
        break
for item in udoc["unmatched"][
        "satisfaction_pair_type_sides_without_zsb_g01_declaration"]["items"]:
    td = item["zsb_g03_test_only_type_declaration"]
    print("  %-12s %s" % ("test fake", item["pair_key"]))
    print("               %s:%d -> %s" % (td["file"], td["line"],
                                          line_of(td["file"], td["line"])))
    break

print("SOURCE-CHECK PASS")
PY
