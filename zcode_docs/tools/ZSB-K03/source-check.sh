#!/usr/bin/env bash
# ZSB-K03 frozen-source position checks: re-prove, against the read-only
# source base blobs, that
#   * every ZSB-J02 named-type declaration the join relies on really
#     declares its type at the recorded file:line:column (name token at the
#     position, preceded by the 'type' keyword on the same line);
#   * every preserved ZSB-J03 test/helper enclosure declares its name at
#     the recorded position on a top-level 'func' line;
#   * every joined type-reference site token is the referenced type name
#     (or a qualified selector segment containing it).
# Comments, strings, raw strings and rune literals are masked before any
# token comparison. Exit 1 on the first mismatch (no partial output).
set -euo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$SCRIPT_DIR/../../.." && pwd)}"
SRC_BASE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ART_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-K03}"

if [[ "$#" -gt 3 ]]; then
	echo "usage: $0 [<repo-checkout>] [<source-base>] [<artifacts-dir>]" >&2
	exit 2
fi

REPO="$REPO" SRC_BASE="$SRC_BASE" ART_DIR="$ART_DIR" python3 - <<'PY'
import json
import os
import subprocess
import sys

REPO = os.environ["REPO"]
SRC = os.environ["SRC_BASE"]
ART = os.environ["ART_DIR"]
IDENT = set(b"abcdefghijklmnopqrstuvwxyz"
            b"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")
NAMED = ("alias", "basic", "interface", "signature", "struct",
         "map", "slice", "array", "pointer", "chan")


def die(msg):
    print("zsb-k03 source-check: FAIL: " + msg, file=sys.stderr)
    sys.exit(1)


def blob(path):
    p = subprocess.run(["git", "-C", REPO, "show", f"{SRC}:{path}"],
                       capture_output=True)
    if p.returncode != 0:
        die(f"blob missing at {SRC}: {path}")
    return p.stdout


def mask(text):
    m = bytearray(text)
    n = len(text)
    i = 0
    while i < n:
        c = text[i:i + 1]
        if c == b"/" and text[i + 1:i + 2] == b"/":
            j = text.find(b"\n", i)
            j = n if j < 0 else j
            for k in range(i, j):
                m[k] = 32
            i = j
        elif c == b"/" and text[i + 1:i + 2] == b"*":
            j = text.find(b"*/", i + 2)
            j = n - 2 if j < 0 else j
            end = min(n, j + 2)
            for k in range(i, end):
                if m[k] != 10:
                    m[k] = 32
            i = end
        elif c == b'"':
            j = i + 1
            while j < n:
                if text[j:j + 1] == b"\\":
                    j += 2
                    continue
                if text[j:j + 1] == b'"':
                    break
                j += 1
            j = min(n, j + 1)
            for k in range(i, j):
                if m[k] != 10:
                    m[k] = 32
            i = j
        elif c == b"`":
            j = text.find(b"`", i + 1)
            j = n - 1 if j < 0 else j
            end = min(n, j + 1)
            for k in range(i, end):
                if m[k] != 10:
                    m[k] = 32
            i = end
        elif c == b"'":
            j = i + 1
            while j < n:
                if text[j:j + 1] == b"\\":
                    j += 2
                    continue
                if text[j:j + 1] == b"'":
                    break
                j += 1
            j = min(n, j + 1)
            for k in range(i, j):
                if m[k] != 10:
                    m[k] = 32
            i = j
        else:
            i += 1
    return bytes(m)


views = {}


def view(path):
    if path not in views:
        text = blob(path)
        masked = mask(text)
        starts = [0]
        for ln in text.split(b"\n")[:-1]:
            starts.append(starts[-1] + len(ln) + 1)
        views[path] = (text, masked, starts)
    return views[path]


def token_at(path, line, column):
    _t, masked, starts = view(path)
    if line < 1 or line > len(starts):
        die(f"position out of bounds: {path}:{line}:{column}")
    idx = starts[line - 1] + column - 1
    if idx >= len(masked) or not (masked[idx] in IDENT or masked[idx] >= 0x80):
        return None, masked, idx, starts
    j = idx
    while j < len(masked) and (masked[j] in IDENT or masked[j] >= 0x80):
        j += 1
    return masked[idx:j].decode(errors="replace"), masked, idx, starts


with open(os.path.join(ART, "test_type_neighborhoods.json")) as fh:
    tdoc = json.load(fh)
with open(os.path.join(ART, "helper_type_neighborhoods.json")) as fh:
    hdoc = json.load(fh)
with open(os.path.join(REPO,
                       "zcode_docs/artifacts/ZSB-J02/"
                       "type_neighborhoods.json")) as fh:
    j2 = json.load(fh)

named_checked = 0
for key, rec in j2["neighborhoods"].items():
    c = rec["canonical"]
    if c["kind"] not in NAMED:
        continue
    p = c["position"]
    tok, masked, idx, starts = token_at(p["file"], p["line"], p["column"])
    prefix = masked[starts[p["line"] - 1]:idx].strip()
    if tok != c["name"] or prefix != b"type":
        die(f"named-type declaration mismatch: {key} (token {tok!r}, "
            f"prefix {prefix!r})")
    named_checked += 1

enc_checked = 0
for doc, field in ((tdoc, "entrypoint"), (hdoc, "helper")):
    for nb in doc["neighborhoods"]:
        e = nb[field]
        tok, masked, idx, starts = token_at(e["file"], e["line"], e["column"])
        line_start = starts[e["line"] - 1]
        if tok != e["name"] or masked[line_start:line_start + 4] != b"func":
            die(f"enclosure mismatch: {e['file']}:{e['line']}:"
                f"{e['column']} {e['name']} (token {tok!r})")
        enc_checked += 1

site_checked = 0
for doc in (tdoc, hdoc):
    for nb in doc["neighborhoods"]:
        for tr in nb["type_references"]:
            r = tr["reference"]
            name = tr["production_declaration"]["name"]
            tok, masked, idx, _starts = token_at(r["file"], r["line"],
                                                 r["column"])
            if tok == name:
                site_checked += 1
                continue
            seg = masked[idx:idx + 96].split(b" ")[0]
            if name.encode() not in seg:
                die(f"joined reference site mismatch: {name} at "
                    f"{r['file']}:{r['line']}:{r['column']} "
                    f"(token {tok!r})")
            site_checked += 1

print(f"zsb-k03 source-check: OK at {SRC}: {named_checked} named-type "
      f"declarations, {enc_checked} enclosures, {site_checked} joined "
      f"reference sites verified ({len(views)} files read)")
PY
