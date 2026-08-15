#!/usr/bin/env bash
# ZSB-H04 source-check: verify every position recorded in the committed (or
# given) constant_uses.json against the frozen read-only source base
# 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Checks (Go token positions: 1-based line, 1-based byte column):
#   * all 227 constant declaration positions: the identifier at
#     file:line:column must equal the canonical name exactly, with
#     non-identifier byte boundaries on both sides;
#   * all 433 constant use-site positions: the identifier at the site must
#     equal the used constant's name;
#   * all 166 unresolved-dynamic site positions: the identifier at the site
#     must equal the referenced const_name;
#   * every reverse-index callable declaration position (the enclosing
#     func/method declarations actually referenced by constant uses);
#   * every joined type declaration position.
#
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree, so
# the check works from any plain clone containing the commit.
#
# A representative table (first typed / untyped / iota constant with a
# joined use, plus one dynamic reference and one reverse callable) is
# printed, covering the issue's minimum source-check requirement.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<constant_uses.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-H04/constant_uses.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import json
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)

idents = []  # (check, key, file, line, column, name)
for ckey, rec in sorted(doc["constant_uses"].items()):
    can = rec["canonical"]
    pos = can["position"]
    idents.append(("constant_declaration", ckey, pos["file"], pos["line"],
                   pos["column"], can["name"]))
    for use in rec["uses"]:
        site = use["site"]
        idents.append(("constant_use_site", ckey, site["file"], site["line"],
                       site["column"], can["name"]))
for item in doc["unresolved_dynamic"]:
    site = item["site"]
    idents.append(("dynamic_site", item["name_text"], site["file"],
                   site["line"], site["column"], item["const_name"]))
for gkey, entry in sorted(doc["callables"].items()):
    can = entry["canonical"]
    pos = can["position"]
    idents.append(("reverse_callable_declaration", gkey, pos["file"],
                   pos["line"], pos["column"], can["name"]))
for ckey, rec in sorted(doc["constant_uses"].items()):
    tjoin = rec["type_declaration_join"]
    if tjoin["joined"]:
        gkey = tjoin["g01_canonical_key"]
        # parse the G01 canonical key pkg|recv|name|kind|file:line:column
        head, last = gkey.rsplit("|", 1)
        name = head.split("|")[2]
        f, l, c = last.rsplit(":", 2)
        idents.append(("type_declaration", gkey, f, int(l), int(c), name))

files = sorted({i[2] for i in idents})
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

failures = []
for check, key, path, line, column, name in idents:
    lines = blobs[path]
    if line < 1 or line > len(lines):
        failures.append((check, key, "line %d out of range" % line))
        continue
    text = lines[line - 1]
    start = column - 1
    end = start + len(name)
    if text[start:end] != name:
        failures.append(
            (check, key,
             "expected %r at %s:%d:%d, found %r"
             % (name, path, line, column, text[start:end]))
        )
        continue
    if start > 0 and text[start - 1] in IDENT_TAIL:
        failures.append((check, key,
                         "identifier boundary before name at %s:%d:%d"
                         % (path, line, column)))
        continue
    if end < len(text) and text[end] in IDENT_TAIL:
        failures.append((check, key,
                         "identifier boundary after name at %s:%d:%d"
                         % (path, line, column)))

by_check = {}
for check, _key, _p, _l, _c, _n in idents:
    by_check[check] = by_check.get(check, 0) + 1

print("source base: %s" % source)
print("files fetched: %d" % len(files))
print("positions checked by kind: %s"
      % json.dumps(dict(sorted(by_check.items()))))
print("positions checked total: %d" % len(idents))
print("failures: %d" % len(failures))
for check, key, why in failures[:20]:
    print("  FAIL %s %s: %s" % (check, key, why))
if failures:
    sys.exit(1)

print()
print("representative entries (first per class, sorted constant key):")


def rep(pred, label):
    for ckey, rec in sorted(doc["constant_uses"].items()):
        if not pred(rec):
            continue
        for use in rec["uses"]:
            if use["callable_join"]["joined"]:
                site = use["site"]
                line_text = blobs[site["file"]][site["line"] - 1].strip()
                print("  %-8s %s" % (label, ckey))
                print("           facts: typed=%s uses_iota=%s type=%s "
                      "value_exact=%s"
                      % (rec["facts"]["typed"], rec["facts"]["uses_iota"],
                         rec["facts"]["type"], rec["facts"]["value_exact"]))
                print("           use %s:%d:%d -> enclosing %s"
                      % (site["file"], site["line"], site["column"],
                         use["callable_join"]["g01_canonical_key"]))
                print("           source: %s" % line_text)
                return
    print("  %-8s (none)" % label)


rep(lambda r: r["facts"]["typed"] and not r["facts"]["uses_iota"], "typed")
rep(lambda r: not r["facts"]["typed"] and not r["facts"]["uses_iota"],
    "untyped")
rep(lambda r: r["facts"]["uses_iota"], "iota")

dyn = next((it for it in doc["unresolved_dynamic"]
            if it["navigation"]["callable_join"]["joined"]), None)
if dyn is not None:
    site = dyn["site"]
    line_text = blobs[site["file"]][site["line"] - 1].strip()
    print("  %-8s %s (%s)" % ("dynamic", dyn["name_text"], dyn["category"]))
    print("           use %s:%d:%d -> enclosing %s"
          % (site["file"], site["line"], site["column"],
             dyn["navigation"]["callable_join"]["g01_canonical_key"]))
    print("           source: %s" % line_text)

gkey = sorted(doc["callables"])[0]
entry = doc["callables"][gkey]
pos = entry["canonical"]["position"]
line_text = blobs[pos["file"]][pos["line"] - 1].strip()
print("  %-8s %s" % ("reverse", gkey))
print("           counts: %s" % json.dumps(entry["counts"], sort_keys=True))
print("           decl %s:%d:%d -> %s"
      % (pos["file"], pos["line"], pos["column"], line_text))

um = doc["counts"]
print()
print("forward/reverse reconciliation from the checked bundle:")
print("  constants %d (joined %d / unmatched %d); use sites %d (joined %d /"
      " unmatched %d)"
      % (um["constants"],
         um["constant_declarations_joined_to_g01_const"],
         um["constant_declarations_unmatched"], um["use_sites"],
         um["use_sites_joined_to_g01_callable"],
         um["use_sites_unmatched"]))
print("  dynamic sites %d (joined %d / unmatched %d); reverse callables %d "
      "holding %d constant uses + %d dynamic refs + %d local consts"
      % (um["unresolved_dynamic_sites"],
         um["unresolved_dynamic_sites_joined_to_g01_callable"],
         um["unresolved_dynamic_sites_unmatched"],
         um["callables_in_reverse_index"], um["reverse_constant_use_sites"],
         um["reverse_dynamic_reference_sites"],
         um["reverse_local_constant_declarations"]))
print("SOURCE-CHECK PASS")
PY
