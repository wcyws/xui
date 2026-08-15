#!/usr/bin/env bash
# ZSB-H01 source-check: verify every position and every declaration-shape
# fact recorded in the committed (or given) callable_signatures.json and
# unmatched.json against the frozen read-only source base
# 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Coverage (all from the source-base git blobs via `git show <commit>:<path>`;
# nothing is read from the working tree, so the check works from any plain
# clone containing the commit):
#
#   1. Positional: for EVERY keyed callable signature, EVERY unmatched item
#      and EVERY out-of-scope declaration, the identifier at the recorded
#      file:line:column (Go token positions: 1-based line, 1-based byte
#      column of the declared name) must match the canonical name exactly,
#      with non-identifier byte boundaries on both sides.
#   2. Declaration shape (keyed entries, the callable universe): func vs
#      method prefix form, pointer vs value receiver form, generic brackets
#      (own type parameters after the name; generic receiver in the
#      receiver clause) and the variadic flag (the parameter-list span of
#      the declaration contains "..." iff the record says variadic).
#   3. Signature self-consistency inside the artifact: the recorded
#      signature string starts with "func ", contains the callable name,
#      and contains "..." iff variadic.
#   4. A representative table (first matching entry in sorted canonical-key
#      order) for plain func, value-receiver method, pointer-receiver
#      method, generic func, generic-receiver method, variadic callable and
#      a callable with unnamed result fields — printed next to the exact
#      source declaration text at the frozen source base.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<artifacts-dir>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ART="${3:-$REPO/zcode_docs/artifacts/ZSB-H01}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$ART" << 'PY'
import json
import re
import subprocess
import sys

repo, source, art_dir = sys.argv[1], sys.argv[2], sys.argv[3]

with open(art_dir + "/callable_signatures.json", "r", encoding="utf-8") as fh:
    doc = json.load(fh)
with open(art_dir + "/unmatched.json", "r", encoding="utf-8") as fh:
    um_doc = json.load(fh)

IDENT = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)

# --- collect every referenced position -----------------------------------
idents = []  # (canonical_key, file, line, column, name)
for key, entry in doc["callable_signatures"].items():
    can = entry["canonical"]
    pos = can["position"]
    idents.append((key, pos["file"], pos["line"], pos["column"], can["name"]))
for section in um_doc["unmatched"].values():
    for item in section["items"]:
        can = item["canonical"]
        pos = can["position"]
        idents.append(
            (item["canonical_key"], pos["file"], pos["line"], pos["column"],
             can["name"])
        )
for block in um_doc["out_of_scope_by_construction"].values():
    for item in block["items"]:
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

failures = []

# --- 1. positional verification -------------------------------------------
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
    if start > 0 and text[start - 1] in IDENT:
        failures.append((key, "identifier boundary before name at %s:%d:%d"
                         % (path, line, column)))
        continue
    if end < len(text) and text[end] in IDENT:
        failures.append((key, "identifier boundary after name at %s:%d:%d"
                         % (path, line, column)))


# --- helpers for the declaration-shape checks -----------------------------
def skip_balanced(text, i, open_ch, close_ch):
    depth = 0
    while i < len(text):
        ch = text[i]
        if ch == open_ch:
            depth += 1
        elif ch == close_ch:
            depth -= 1
            if depth == 0:
                return i
        i += 1
    return -1


def decl_texts(entry):
    """(single line at the name, full declaration text from that line on)."""
    pos = entry["canonical"]["position"]
    lines = blobs[pos["file"]]
    line_text = lines[pos["line"] - 1]
    joined = "\n".join(lines[pos["line"] - 1:])
    return line_text, joined


# --- 2+3. shape and signature self-consistency (keyed entries) ------------
shape_checked = 0
no_signature_keyed = 0
for key, entry in sorted(doc["callable_signatures"].items()):
    can = entry["canonical"]
    pos = can["position"]
    sig = entry["signature"]
    if sig is None:
        # keyed standalone from ZSB-G01 only (no invented signature facts):
        # positionally verified above; no shape check is possible or needed.
        no_signature_keyed += 1
        continue
    # 3. signature self-consistency (from the frozen artifact bytes)
    if not sig["signature"].startswith("func ") or can["name"] not in sig[
        "signature"
    ]:
        failures.append((key, "signature string not self-consistent"))
    if ("..." in sig["signature"]) != sig["variadic"]:
        failures.append((key, "signature string/variadic flag disagree"))
    # 2. declaration shape at the source base
    line_text, joined = decl_texts(entry)
    name = can["name"]
    start = pos["column"] - 1
    end = start + len(name)
    prefix = line_text[:start]
    after = line_text[end:]
    recv = sig["receiver"]
    if can["kind"] == "func":
        if not re.fullmatch(r"func\s*", prefix):
            failures.append((key, "func declaration prefix %r" % prefix))
            continue
        if recv["form"] != "none":
            failures.append((key, "func record claims a receiver form"))
            continue
    else:
        if not re.match(r"^\s*func\s*\(", line_text) or not re.search(
            r"\)\s*$", prefix
        ):
            failures.append((key, "method declaration prefix %r" % prefix))
            continue
        if recv["form"] == "pointer" and "*" not in prefix:
            failures.append((key, "pointer receiver missing * in source"))
            continue
        if recv["form"] == "value" and "*" in prefix:
            failures.append((key, "value receiver has * in source"))
            continue
        if recv["type_params"] and "[" not in prefix:
            failures.append(
                (key, "generic receiver missing [ in receiver clause"))
            continue
        if not recv["type_params"] and "[" in prefix:
            failures.append((key, "non-generic receiver has [ in source"))
            continue
    if sig["type_params"] and not after.startswith("["):
        failures.append((key, "own type params missing [ after name"))
        continue
    if not sig["type_params"] and after.startswith("["):
        failures.append((key, "non-generic has [ after name"))
        continue
    # variadic: inspect the parameter-list span of the declaration
    i2 = joined.index(name, start)
    k = i2 + len(name)
    if joined[k:].startswith("["):
        j = skip_balanced(joined, k, "[", "]")
        if j < 0:
            failures.append((key, "unbalanced type-parameter list"))
            continue
        k = j + 1
    if k >= len(joined) or joined[k] != "(":
        failures.append((key, "no parameter list after declared name"))
        continue
    close = skip_balanced(joined, k, "(", ")")
    if close < 0:
        failures.append((key, "unbalanced parameter list"))
        continue
    span = joined[k:close + 1]
    if ("..." in span) != sig["variadic"]:
        failures.append((key, "variadic flag disagrees with source"))
        continue
    shape_checked += 1

print("source base: %s" % source)
print("files fetched: %d" % len(files))
print("positions checked (keyed + unmatched + out-of-scope): %d" % len(idents))
print("declaration shapes checked (keyed callables with signature): %d"
      % shape_checked)
if no_signature_keyed:
    print("keyed callables without signature facts (ZSB-G01 only): %d"
          % no_signature_keyed)
print("failures: %d" % len(failures))
for key, why in failures[:20]:
    print("  FAIL %s: %s" % (key, why))
if failures:
    sys.exit(1)


# --- 4. representative table (issue minimum source-check requirement) -----
def pick(pred):
    for key in sorted(doc["callable_signatures"]):
        entry = doc["callable_signatures"][key]
        sig = entry["signature"]
        if sig is not None and pred(entry, sig):
            return key, entry
    return None, None


def show(label, key, entry):
    if key is None:
        print("  %-26s MISSING" % label)
        return
    can = entry["canonical"]
    pos = can["position"]
    line_text, _ = decl_texts(entry)
    sig = entry["signature"]
    print("  %-26s %s" % (label, key))
    print("  %-26s sources=%s" % ("", ",".join(entry["sources"])))
    print("  %-26s %s:%d:%d -> %s"
          % ("", pos["file"], pos["line"], pos["column"], line_text.strip()))
    print("  %-26s signature: %s" % ("", sig["signature"][:150]))
    unnamed = [p["type"] for p in sig["results"] if p["name"] == ""]
    if unnamed:
        print("  %-26s unnamed result fields: %s" % ("", unnamed))


print()
print("representative entries (first match in sorted canonical-key order):")
show("func", *pick(lambda e, s: e["canonical"]["kind"] == "func"
                   and not s["type_params"] and not s["variadic"]))
show("value-receiver method", *pick(
    lambda e, s: e["canonical"]["kind"] == "method"
    and s["receiver"]["form"] == "value"
    and not s["receiver"]["type_params"] and not s["variadic"]))
show("pointer-receiver method", *pick(
    lambda e, s: e["canonical"]["kind"] == "method"
    and s["receiver"]["form"] == "pointer"
    and not s["receiver"]["type_params"] and not s["variadic"]))
show("generic func", *pick(lambda e, s: s["type_params"]))
show("generic-receiver method", *pick(lambda e, s: s["receiver"]["type_params"]))
show("variadic callable", *pick(lambda e, s: s["variadic"]))
show("unnamed result fields", *pick(
    lambda e, s: any(p["name"] == "" for p in s["results"])))
print("SOURCE-CHECK PASS")
PY
