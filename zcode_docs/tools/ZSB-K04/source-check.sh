#!/bin/sh
# ZSB-K04 frozen-source check at the read-only source base 64499df.
# For every joined callable (i.e. all 422 ZSB-J01 callables in this build):
#   - the declaration file exists as a git blob at 64499dfa;
#   - the declared identifier sits byte-exactly at canonical
#     line:column with identifier boundaries on both sides (the same
#     position contract ZSB-J01's source-check enforces).
# Columns are Go byte offsets (1-based). Any failure -> nonzero exit.
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)
REPO=${1:-$REPO}

python3 - "$REPO" <<'PY'
import json
import re
import subprocess
import sys

REPO = sys.argv[1]
BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
IDENT = re.compile(r"[A-Za-z0-9_]")
fails = []
checks = 0
blobs = {}

def lines(path):
    if path not in blobs:
        r = subprocess.run(["git", "-C", REPO, "cat-file", "blob", BASE + ":" + path],
                           capture_output=True)
        if r.returncode != 0:
            fails.append("missing blob at %s: %s" % (BASE[:7], path))
            blobs[path] = None
            return None
        blobs[path] = r.stdout.decode("utf-8", "replace").split("\n")
    return blobs[path]

def ident_at(path, line, col, name, what):
    global checks
    checks += 1
    ls = lines(path)
    if ls is None:
        fails.append("%s: no blob for %s" % (what, path)); return
    if line < 1 or line > len(ls):
        fails.append("%s: line %d out of range in %s" % (what, line, path)); return
    ln = ls[line - 1]
    b = col - 1
    if b < 0 or b + len(name) > len(ln):
        fails.append("%s: column %d out of range in %s:%d" % (what, col, path, line))
        return
    if ln[b:b + len(name)] != name:
        fails.append("%s: %s:%d:%d does not hold %r (holds %r)"
                     % (what, path, line, col, name, ln[b:b + 40])); return
    if b > 0 and IDENT.match(ln[b - 1:b]):
        fails.append("%s: identifier boundary before %s:%d:%d" % (what, path, line, col))
        return
    if b + len(name) < len(ln) and IDENT.match(ln[b + len(name):b + len(name) + 1]):
        fails.append("%s: identifier boundary after %s:%d:%d" % (what, path, line, col))

art = json.load(open(REPO + "/zcode_docs/artifacts/ZSB-K04/callable_path_history.json"))
cph = art["callable_path_history"]

files = sorted({r["canonical"]["position"]["file"] for r in cph.values()})
for f in files:
    lines(f)                      # existence check at the frozen source base

n = 0
for k in sorted(cph):
    c = cph[k]["canonical"]; p = c["position"]
    ident_at(p["file"], p["line"], p["column"], c["name"],
             "K04 joined declaration " + k)
    n += 1

print("source-check at %s:" % BASE)
print("  declaration blobs present   : %d checked" % len(files))
print("  declaration identifiers    : %d checked" % n)
print("  total checks               : %d, failures: %d" % (checks, len(fails)))
for f in fails[:20]:
    print("  FAIL " + f)
sys.exit(1 if fails else 0)
PY
