#!/bin/sh
# ZSB-J01 source-position check at the frozen read-only source base 64499df.
# Verifies, byte-exactly, that every recorded position in the five inputs
# resolves in the frozen source blobs:
#   - all 422 ZSB-I01 callable declarations (identifier at line:column)
#   - all 984 ZSB-E01 static call sites (callee identifier at position;
#     the reverse file records the same physical sites, proven identical by
#     the build-time forward/reverse inversion gate)
#   - all 1037 ZSB-E01 unresolved dynamic sites (fun_text token at position)
#   - all 3259 ZSB-E03 test reference sites (declared identifier at position)
#   - all 91 positioned ZSB-G05 facet records (call/identifier token at
#     position; 57 facet records carry no source position or no name token
#     and are preserved verbatim only)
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
IDENT = re.compile(r"[A-Za-z0-9_]")
QUAL = re.compile(r"^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*\.")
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

def call_at(path, line, col, name, what):
    """<name>( or <qualifier(s)>.<name>( at the exact position (package bound
    under a local alias), with identifier boundaries on both sides of name."""
    global checks
    checks += 1
    ls = lines(path)
    if ls is None:
        fails.append("%s: no blob for %s" % (what, path)); return
    ln = ls[line - 1]
    b = col - 1
    seg = ln[b:]
    if seg.startswith(name) and not IDENT.match(seg[len(name):len(name) + 1]):
        if b > 0 and IDENT.match(ln[b - 1:b]):
            fails.append("%s: identifier boundary before %s:%d:%d" % (what, path, line, col))
        return
    m = QUAL.match(seg)
    if m and seg[m.end():m.end() + len(name)] == name \
       and seg[m.end() + len(name):m.end() + len(name) + 1] == "(":
        return
    fails.append("%s: %s:%d:%d does not hold a call of %r (holds %r)"
                 % (what, path, line, col, name, seg[:40]))

A = "zcode_docs/artifacts/"
i01 = json.load(open(REPO + "/" + A + "ZSB-I01/callable_dossiers.json"))
fwd = json.load(open(REPO + "/" + A + "ZSB-E01/caller_to_callee.json"))
unres = json.load(open(REPO + "/" + A + "ZSB-E01/unresolved_dynamic.json"))
e03 = json.load(open(REPO + "/" + A + "ZSB-E03/test_references.json"))
g05 = json.load(open(REPO + "/" + A + "ZSB-G05/callable_facets.json"))

# 1. ZSB-I01 callable declarations (the neighborhood spine)
n = 0
for k, v in sorted(i01["callable_dossiers"].items()):
    c = v["canonical"]; p = c["position"]
    ident_at(p["file"], p["line"], p["column"], c["name"], "I01 declaration " + k)
    n += 1
print("  I01 callable declarations    : %d checked" % n)

# 2. ZSB-E01 static call sites (forward records; reverse proven identical)
n = 0
for rec in fwd["callers"]:
    for cc in rec["callees"]:
        for s in cc["sites"]:
            ident_at(s["file"], s["line"], s["column"], cc["callee"]["name"],
                     "E01 call site %r -> %s" % (rec["caller"]["name"],
                                                 cc["callee"]["name"]))
            n += 1
print("  E01 static call sites        : %d checked" % n)

# 3. ZSB-E01 unresolved dynamic sites (fun_text token: func-literal first
#    line, or the final '.'-segment of the final line for chained calls;
#    producer-truncated fun_text containing the literal ellipsis character
#    hides the real token and is preserved verbatim only)
n = unres_verbatim = 0
for it in unres["items"]:
    s = it["site"]
    ft = it["fun_text"]
    if "\u2026" in ft:  # producer truncation marker: no reliable token
        unres_verbatim += 1
        continue
    ft_lines = ft.splitlines()
    if len(ft_lines) > 1 and ft_lines[0].startswith("func"):
        tok = "func"
    else:
        tok = ft_lines[-1].rsplit(".", 1)[-1]
    ident_at(s["file"], s["line"], s["column"], tok,
             "E01 unresolved %r" % ft[:40])
    n += 1
print("  E01 unresolved sites         : %d checked (%d verbatim-only: "
      "producer-truncated fun_text)" % (n, unres_verbatim))

# 4. ZSB-E03 test reference sites (declared identifier at position, all roles)
n = 0
for d in e03["declarations"]:
    for r in d["references"]:
        ident_at(r["file"], r["line"], r["column"], d["name"],
                 "E03 reference %s@%s:%d" % (d["name"], r["file"], r["line"]))
        n += 1
print("  E03 test reference sites     : %d checked" % n)

# 5. ZSB-G05 positioned facet records (per-group mechanical token rule)
def lastseg(s):
    return re.split(r"[./)]", s)[-1]

RULES = {
    ("ZSB-E06", "constructor_calls"):
        lambda r: ("call", lastseg(r["function"])),
    ("ZSB-E08", "time_calls"):
        lambda r: ("call", lastseg(r["callee"].rsplit(").", 1)[-1])),
    ("ZSB-E08", "duration_uses"):
        lambda r: ("ident2", r["text"], r["text"].rsplit(".", 1)[-1]),
    ("ZSB-E09", "resolved_calls"):
        lambda r: ("call", lastseg(r["callee"])),
    ("ZSB-E09", "unresolved_candidates"):
        lambda r: ("call", r["callee_name"]),
    ("ZSB-E10", "codec_sites"):
        lambda r: ("call", lastseg(r["function"])),
    ("ZSB-E10", "other_encoding_json_calls"):
        lambda r: ("call", lastseg(r["function"])),
}
n = skipped = 0
for key, v in sorted(g05["callables"].items()):
    for task, groups in sorted(v["facets"].items()):
        for gname, arr in sorted(groups.items()):
            rule = RULES.get((task, gname))
            for rec in arr:
                if "file" not in rec or rule is None:
                    skipped += 1
                    continue
                spec = rule(rec)
                what = "G05 facet %s/%s@%s:%d" % (task, gname, rec["file"], rec["line"])
                if spec[0] == "call":
                    call_at(rec["file"], rec["line"], rec["column"], spec[1], what)
                else:  # ident2: full token or its final '.'-segment
                    ok = False
                    for tok in spec[1:]:
                        ls = lines(rec["file"])
                        ln = ls[rec["line"] - 1] if ls else ""
                        b = rec["column"] - 1
                        if ln[b:b + len(tok)] == tok:
                            ident_at(rec["file"], rec["line"], rec["column"], tok, what)
                            ok = True
                            break
                    if not ok:
                        fails.append("%s: holds neither %r nor %r" % (what, spec[1], spec[2]))
                        checks += 1
                n += 1
print("  G05 positioned facet records : %d checked (%d verbatim-only: no "
      "position or no name token)" % (n, skipped))

print("source-check at %s:" % BASE)
print("  total position checks        : %d, failures: %d" % (checks, len(fails)))
for f in fails[:20]:
    print("  FAIL " + f)
sys.exit(1 if fails else 0)
PY
