#!/bin/sh
# ZSB-K02 source-position check at the frozen read-only source base 64499df.
# Verifies, byte-exactly, against the frozen blobs:
#   1. the three committed input pins (fail-closed before anything else);
#   2. every distinct ATTACHED ZSB-J01 callable declaration: the declared
#      name identifier sits at the canonical file:line:column (all 132
#      distinct callables attached by the committed artifacts);
#   3. every production reference site in both committed side artifacts
#      (3105 sites): the referenced_identifier token sits at the recorded
#      file:line:column;
#   4. every referenced test file exists at 64499df with the package clause
#      recorded in its neighborhood's package_identity.
# Identifier boundaries are checked on both sides. Any failure -> exit 1.
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
REPO=$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)
REPO=${1:-$REPO}
ART=${2:-$REPO/zcode_docs/artifacts/ZSB-K02}
BASE=64499dfa7abd49c73d9ecd6303c161071d4614cb

python3 - "$REPO" "$ART" "$BASE" <<'PY'
import hashlib
import json
import re
import subprocess
import sys

REPO, ART, BASE = sys.argv[1], sys.argv[2], sys.argv[3]
IDENT = re.compile(r"[A-Za-z0-9_]")
fails = []
checks = 0
blobs = {}

def blob(path):
    if path not in blobs:
        r = subprocess.run(["git", "-C", REPO, "cat-file", "blob",
                            BASE + ":" + path], capture_output=True)
        if r.returncode != 0:
            fails.append("missing blob at %s: %s" % (BASE[:7], path))
            blobs[path] = None
            return None
        blobs[path] = r.stdout.decode("utf-8", "replace").split("\n")
    return blobs[path]

def ident_at(path, line, col, name, what):
    global checks
    checks += 1
    ls = blob(path)
    if ls is None:
        fails.append("%s: no blob for %s" % (what, path)); return
    if line < 1 or line > len(ls):
        fails.append("%s: line %d out of range in %s" % (what, line, path))
        return
    ln = ls[line - 1]
    b = col - 1
    if b < 0 or b + len(name) > len(ln):
        fails.append("%s: column %d out of range in %s:%d"
                     % (what, col, path, line)); return
    if ln[b:b + len(name)] != name:
        fails.append("%s: %s:%d:%d does not hold %r (holds %r)"
                     % (what, path, line, col, name, ln[b:b + 40])); return
    if b > 0 and IDENT.match(ln[b - 1:b]):
        fails.append("%s: identifier boundary before %s:%d:%d"
                     % (what, path, line, col)); return
    if b + len(name) < len(ln) and IDENT.match(ln[b + len(name):b + len(name) + 1]):
        fails.append("%s: identifier boundary after %s:%d:%d"
                     % (what, path, line, col))

# 1. committed input pins (fail-closed)
for rel, pin in [
    ("zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json",
     "7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858"),
    ("zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json",
     "32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80"),
    ("zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json",
     "8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133"),
]:
    raw = open(REPO + "/" + rel, "rb").read()
    got = hashlib.sha256(raw).hexdigest()
    checks += 1
    if got != pin:
        fails.append("input pin drift for %s: got %s" % (rel, got))

j1 = json.load(open(REPO + "/zcode_docs/artifacts/ZSB-J01/"
                    "callable_neighborhoods.json"))
test = json.load(open(ART + "/test_callable_neighborhoods.json"))
helper = json.load(open(ART + "/helper_callable_neighborhoods.json"))

# 2. every distinct attached J01 callable declaration
attached = set()
for doc, side in ((test, "test"), (helper, "helper")):
    for nb in doc["neighborhoods"]:
        for r in nb["production_references"]:
            blk = r["callable_attachment"]
            if blk["status"] == "attached":
                attached.add(blk["callable_neighborhood_key"])
n = 0
for key in sorted(attached):
    c = j1["callable_neighborhoods"][key]["canonical"]
    p = c["position"]
    ident_at(p["file"], p["line"], p["column"], c["name"],
             "attached J01 declaration " + key)
    n += 1
print("  attached J01 callable declarations : %d checked" % n)

# 3. every reference site in both side artifacts (all roles)
n = 0
pkg_re = re.compile(r"^package[ \t]+([A-Za-z_][A-Za-z0-9_]*)")
for doc, side in ((test, "test"), (helper, "helper")):
    for nb in doc["neighborhoods"]:
        pi = nb["package_identity"]
        for r in nb["production_references"]:
            ref = r["reference"]
            ident_at(ref["file"], ref["line"], ref["column"],
                     r["source_position_check"]["referenced_identifier"],
                     "%s reference %s@%s:%d" % (
                         side, r["production_declaration"]["name"],
                         ref["file"], ref["line"]))
            n += 1
        # 4. package clause of every referenced/enclosing test file
        ls = blob(nb["entrypoint"]["file"] if side == "test"
                  else nb["helper"]["file"])
        if ls is not None:
            checks += 1
            m = pkg_re.match(ls[pi["package_line"] - 1] if
                             pi["package_line"] <= len(ls) else "")
            if not m or m.group(1) != pi["package_clause"]:
                fails.append("%s: package clause mismatch in %s (recorded %r)"
                             % (side, nb["entrypoint"]["file"] if side ==
                                "test" else nb["helper"]["file"],
                                pi["package_clause"]))
print("  reference sites (test + helper)   : %d checked" % n)

print("source-check at %s:" % BASE)
print("  total checks                      : %d, failures: %d"
      % (checks, len(fails)))
for f in fails[:20]:
    print("  FAIL " + f)
sys.exit(1 if fails else 0)
PY
