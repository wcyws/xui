#!/usr/bin/env bash
# ZSB-G01 source-check: verify declaration positions in the committed (or
# given) declarations.json against the frozen read-only source base
# 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# For EVERY keyed declaration the identifier at the recorded file:line:column
# (Go token positions: 1-based line, 1-based byte column of the declared
# name) must match the canonical name exactly, with non-identifier byte
# boundaries on both sides. Files are fetched once each from the source-base
# git blobs (`git show <commit>:<path>`); nothing is read from the working
# tree, so the check works from any plain clone containing the commit.
#
# A representative table (first entry per kind in sorted canonical-key
# order) is printed for func, method, interface, struct, alias, const and
# var, covering the issue's minimum source-check requirement; the full
# verification covers 100% of keyed declarations plus every unmatched
# record's position.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<declarations.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-G01/declarations.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import json
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)

idents = []  # (canonical_key, file, line, column, name)
for key, entry in doc["declarations"].items():
    can = entry["canonical"]
    pos = can["position"]
    idents.append((key, pos["file"], pos["line"], pos["column"], can["name"]))
for section in doc["unmatched"].values():
    for item in section["items"]:
        can = item["canonical"]
        pos = can["position"]
        idents.append(
            (item["canonical_key"], pos["file"], pos["line"], pos["column"],
             can["name"])
        )

files = sorted({i[1] for i in idents})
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
for key, path, line, column, name in idents:
    lines = blobs[path]
    if line < 1 or line > len(lines):
        failures.append((key, "line %d out of range" % line))
        continue
    text = lines[line - 1]
    start = column - 1
    end = start + len(name)
    if text[start:end] != name:
        failures.append(
            (key, "expected %r at %s:%d:%d, found %r"
             % (name, path, line, column, text[start:end]))
        )
        continue
    if start > 0 and text[start - 1] in IDENT_TAIL:
        failures.append((key, "identifier boundary before name at %s:%d:%d"
                         % (path, line, column)))
        continue
    if end < len(text) and text[end] in IDENT_TAIL:
        failures.append((key, "identifier boundary after name at %s:%d:%d"
                         % (path, line, column)))

print("source base: %s" % source)
print("files fetched: %d" % len(files))
print("declaration positions checked: %d" % len(idents))
print("failures: %d" % len(failures))
for key, why in failures[:20]:
    print("  FAIL %s: %s" % (key, why))
if failures:
    sys.exit(1)

print()
print("representative entries (first per kind, sorted canonical key):")
wanted = ["func", "method", "interface", "struct", "alias", "const", "var"]
picked = {k: None for k in wanted}
for key in sorted(doc["declarations"]):
    entry = doc["declarations"][key]
    kind = entry["canonical"]["kind"]
    if kind in picked and picked[kind] is None:
        picked[kind] = (key, entry)
for kind in wanted:
    key, entry = picked[kind]
    can = entry["canonical"]
    pos = can["position"]
    line_text = blobs[pos["file"]][pos["line"] - 1].strip()
    print("  %-10s %s" % (kind, key))
    print("             sources=%s classifications=%s"
          % (",".join(entry["sources"]),
             json.dumps(entry["classifications"], sort_keys=True)))
    print("             %s:%d:%d -> %s"
          % (pos["file"], pos["line"], pos["column"], line_text))

um = doc["unmatched"]["zsb_f14_types_without_f13_type_record"]["items"]
print()
print("unmatched F14-only type positions (also fully verified above):")
for item in um:
    can = item["canonical"]
    pos = can["position"]
    line_text = blobs[pos["file"]][pos["line"] - 1].strip()
    print("  %s -> %s:%d:%d -> %s"
          % (item["canonical_key"], pos["file"], pos["line"], pos["column"],
             line_text))
print("SOURCE-CHECK PASS")
PY
