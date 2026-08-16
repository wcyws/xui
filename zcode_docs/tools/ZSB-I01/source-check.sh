#!/bin/sh
# ZSB-I01 source-position check at the frozen read-only source base 64499df.
# Verifies, byte-exactly, that every recorded position in the four inputs
# resolves in the frozen source blobs:
#   - all 422 ZSB-H01 callable declarations (identifier at line:column)
#   - all 67 ZSB-H03 error-call sites (aliased-qualified operation at position)
#   - all 227 ZSB-H04 constant declarations + all 433 use sites +
#     all 166 unresolved dynamic sites (identifier at position)
# Columns are Go byte offsets (1-based); identifier boundaries are checked on
# both sides. Any failure -> nonzero exit.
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
IDENT = re.compile(rb"[A-Za-z0-9_]")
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
        blobs[path] = r.stdout.split(b"\n")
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
    if b < 0 or b > len(ln):
        fails.append("%s: column %d out of range in %s:%d" % (what, col, path, line)); return
    exp = name.encode()
    if ln[b:b + len(exp)] != exp:
        fails.append("%s: %s:%d:%d does not hold %r (holds %r)"
                     % (what, path, line, col, name, ln[b:b + 40])); return
    if b > 0 and IDENT.match(ln[b - 1:b]):
        fails.append("%s: identifier boundary before %s:%d:%d" % (what, path, line, col)); return
    if b + len(exp) < len(ln) and IDENT.match(ln[b + len(exp):b + len(exp) + 1]):
        fails.append("%s: identifier boundary after %s:%d:%d" % (what, path, line, col)); return

def op_at(path, line, col, operation, what):
    # the producer records the canonical package-qualified operation; the source
    # may bind the package under a local alias (e.g. stderrors "errors"), so the
    # mechanical check is <any Go identifier>.<FuncName>( at the exact position
    global checks
    checks += 1
    ls = lines(path)
    if ls is None:
        fails.append("%s: no blob for %s" % (what, path)); return
    ln = ls[line - 1]
    seg = ln[col - 1:]
    fname = operation.rsplit(".", 1)[1].encode()
    if not re.match(rb"^[A-Za-z_][A-Za-z0-9_]*\." + re.escape(fname) + rb"\(", seg):
        fails.append("%s: %s:%d:%d does not hold aliased %s (holds %r)"
                     % (what, path, line, col, operation, seg[:40]))

A = "zcode_docs/artifacts/"
h01 = json.load(open(REPO + "/" + A + "ZSB-H01/callable_signatures.json"))
h03 = json.load(open(REPO + "/" + A + "ZSB-H03/error_sites.json"))
h04 = json.load(open(REPO + "/" + A + "ZSB-H04/constant_uses.json"))
h10 = json.load(open(REPO + "/" + A + "ZSB-H10/declarations_provenance.json"))

# 1. callable declarations (H01 == dossier universe; H10 carries the same 422)
h01n = h03n = h10n = 0
for k, v in sorted(h01["callable_signatures"].items()):
    c = v["canonical"]; p = c["position"]
    ident_at(p["file"], p["line"], p["column"], c["name"], "H01 declaration " + k)
    h01n += 1
for k, v in sorted(h10["declarations"].items()):
    if v["canonical"]["kind"] in ("func", "method"):
        c = v["canonical"]; p = c["position"]
        ident_at(p["file"], p["line"], p["column"], c["name"], "H10 declaration " + k)
        h10n += 1

# 2. all H03 error-call sites
for k, v in sorted(h03["error_sites"].items()):
    s = v["site"]
    op_at(s["file"], s["line"], s["column"], s["operation"], "H03 site " + k)
    h03n += 1

# 3. H04 constant declarations, use sites, unresolved dynamic sites
constn = usen = unresn = 0
for k, v in sorted(h04["constant_uses"].items()):
    c = v["canonical"]; p = c["position"]
    ident_at(p["file"], p["line"], p["column"], c["name"], "H04 constant " + k)
    constn += 1
    for u in v.get("uses", []):
        s = u["site"]
        ident_at(s["file"], s["line"], s["column"], c["name"], "H04 use of " + k)
        usen += 1
for u in h04["unresolved_dynamic"]:
    s = u["site"]
    ident_at(s["file"], s["line"], s["column"], u["const_name"],
             "H04 unresolved #%d" % u["index"])
    unresn += 1

print("source-check at %s:" % BASE)
print("  H01 callable declarations : %d checked" % h01n)
print("  H10 callable declarations : %d checked" % h10n)
print("  H03 error-call sites      : %d checked" % h03n)
print("  H04 constant declarations : %d checked" % constn)
print("  H04 constant use sites    : %d checked" % usen)
print("  H04 unresolved sites      : %d checked" % unresn)
print("  total position checks     : %d, failures: %d" % (checks, len(fails)))
for f in fails[:20]:
    print("  FAIL " + f)
sys.exit(1 if fails else 0)
PY
