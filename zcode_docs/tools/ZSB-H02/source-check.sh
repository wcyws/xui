#!/usr/bin/env bash
# ZSB-H02 source-check: verify every construction-site position in the
# committed (or given) construction_sites.json against the frozen read-only
# source base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# For EVERY one of the 329 construction sites:
#   * literal position (Go token position of the CompositeLit node, 1-based
#     line / 1-based byte column):
#       - type_elided=true  -> the byte at the position must be '{'
#         (ZSB-F07 positions elided literals at their opening brace);
#       - type_elided=false -> the type expression must start at the
#         position: the source token stream (identifiers/selectors and
#         punctuation) must begin with the static_type token stream after
#         dropping package-qualifier segments from both sides
#         (types.TypeString qualifies with the package NAME, the source may
#         spell the qualifier or rely on the same package); for named types
#         the matched final identifier is the declared name.
#   * joined declaration positions: the identifier at each referenced
#     named-type / enclosing-callable declaration file:line:column must
#     match the canonical name exactly with non-identifier boundaries on
#     both sides (ZSB-G01 convention).
# Nesting is recomputed from the source by brace matching (strings, char
# literals and comments skipped) so nested literals are identified from the
# source base itself, not from the artifact.
#
# A representative table (first site per category in sorted site-key order)
# is printed for keyed, positional, empty, nested, external, anonymous,
# package_init, func_lit and elided sites, covering the issue's minimum
# source-check requirement; the full verification covers 100% of sites plus
# every referenced declaration position.
#
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree, so
# the check works from any plain clone containing the commit.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<construction_sites.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-H02/construction_sites.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import json
import re
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)
sites = doc["construction_sites"]

files = set()
for s in sites.values():
    files.add(s["literal"]["position"]["file"])
    for side in ("named_type_declaration", "enclosing_callable_declaration"):
        ref = s[side]
        if ref is not None:
            files.add(ref["position"]["file"])
files = sorted(files)
blobs = {}
offsets = {}  # file -> list of line-start offsets into the decoded text
for path in files:
    proc = subprocess.run(
        ["git", "-C", repo, "show", "%s:%s" % (source, path)],
        capture_output=True,
    )
    if proc.returncode != 0:
        print("SOURCE-CHECK FAIL: %s missing at %s" % (path, source))
        sys.exit(1)
    text = proc.stdout.decode("latin-1")  # byte-faithful 1:1 decoding
    starts = [0]
    for i, ch in enumerate(text):
        if ch == "\n":
            starts.append(i + 1)
    blobs[path] = text
    offsets[path] = starts

def byte_at(file, line, column):
    return offsets[file][line - 1] + column - 1

IDENT_TAIL = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)
TOKEN_RE = re.compile(r"[A-Za-z_][A-Za-z0-9_]*|\S")

def tokens(s):
    return TOKEN_RE.findall(s)

def norm_tokens(toks):
    # Drop package-qualifier segments: an identifier immediately followed
    # by '.' is a qualifier in a type expression rendering ("pkg.Name").
    out = []
    for i, t in enumerate(toks):
        if t == ".":
            continue
        if i + 1 < len(toks) and toks[i + 1] == ".":
            continue
        out.append(t)
    return out

SKIP_LIMIT = 300  # max chars from the literal position to its opening '{'

def scan_braces(text, open_idx):
    """Match the brace at open_idx, skipping strings/runes/comments."""
    depth = 0
    i = open_idx
    n = len(text)
    while i < n:
        c = text[i]
        if c == '"' or c == "`":
            q = c
            i += 1
            while i < n:
                if q == '"' and text[i] == "\\":
                    i += 2
                    continue
                if text[i] == q:
                    break
                i += 1
        elif c == "'":
            i += 1
            while i < n and text[i] != "'":
                if text[i] == "\\":
                    i += 1
                i += 1
        elif c == "/" and i + 1 < n and text[i + 1] == "/":
            while i < n and text[i] != "\n":
                i += 1
        elif c == "/" and i + 1 < n and text[i + 1] == "*":
            i += 2
            while i + 1 < n and not (text[i] == "*" and text[i + 1] == "/"):
                i += 1
            i += 1
        elif c == "{":
            depth += 1
        elif c == "}":
            depth -= 1
            if depth == 0:
                return i
        i += 1
    return None

# --- pass 1: literal position token checks -------------------------------
failures = []
for key, site in sorted(sites.items()):
    lit = site["literal"]
    pos = lit["position"]
    text = blobs[pos["file"]]
    off = byte_at(pos["file"], pos["line"], pos["column"])
    if off >= len(text):
        failures.append((key, "position past end of file"))
        continue
    if lit["type_elided"]:
        if text[off] != "{":
            failures.append(
                (key, "elided literal: expected '{' at %s:%d:%d, found %r"
                 % (pos["file"], pos["line"], pos["column"], text[off]))
            )
        continue
    want = norm_tokens(tokens(lit["static_type"]))
    if not want:
        failures.append((key, "static_type produced no tokens"))
        continue
    got = norm_tokens(tokens(text[off:off + 400]))
    if got[:len(want)] != want:
        failures.append(
            (key, "type expression mismatch at %s:%d:%d: static_type %r "
                  "not spelled at position (normalized tokens %r vs %r)"
             % (pos["file"], pos["line"], pos["column"], lit["static_type"],
                want, got[:len(want)]))
        )
        continue
    if site["named_type_declaration"] is not None:
        name = site["named_type_declaration"]["name"]
        if want[0] != name:
            failures.append(
                (key, "named type head token %r != declared name %r"
                 % (want[0], name))
            )

# --- pass 2: referenced declaration identifier checks ---------------------
decl_checked = {}
for key, site in sorted(sites.items()):
    for side in ("named_type_declaration", "enclosing_callable_declaration"):
        ref = site[side]
        if ref is None:
            continue
        dkey = ref["canonical_key"]
        if dkey in decl_checked:
            continue
        dpos = ref["position"]
        text = blobs[dpos["file"]]
        off = byte_at(dpos["file"], dpos["line"], dpos["column"])
        end = off + len(ref["name"])
        ok = (
            text[off:end] == ref["name"]
            and not (off > 0 and text[off - 1] in IDENT_TAIL)
            and not (end < len(text) and text[end] in IDENT_TAIL)
        )
        decl_checked[dkey] = ok
        if not ok:
            failures.append(
                (dkey, "declaration name %r not at %s:%d:%d"
                 % (ref["name"], dpos["file"], dpos["line"], dpos["column"]))
            )

# --- pass 3: nesting recomputed from the source base ----------------------
nested = {}  # inner site key -> outer site key
by_file = {}
for key, site in sites.items():
    pos = site["literal"]["position"]
    by_file.setdefault(pos["file"], []).append(key)
for path, keys in by_file.items():
    text = blobs[path]
    lit_off = {}
    for key in keys:
        pos = sites[key]["literal"]["position"]
        lit_off[key] = byte_at(path, pos["line"], pos["column"])
    for outer in keys:
        o = lit_off[outer]
        seg = text[o:o + SKIP_LIMIT]
        brace = seg.find("{")
        if brace < 0:
            continue
        end = scan_braces(text, o + brace)
        if end is None:
            continue
        for inner in keys:
            if inner == outer:
                continue
            i = lit_off[inner]
            if o < i < end and inner not in nested:
                nested[inner] = outer

print("source base: %s" % source)
print("files fetched: %d" % len(files))
print("construction sites position-checked: %d" % len(sites))
print("distinct referenced declarations checked: %d" % len(decl_checked))
print("nested sites recomputed from source: %d" % len(nested))
print("failures: %d" % len(failures))
for key, why in failures[:20]:
    print("  FAIL %s: %s" % (key, why))
if failures:
    sys.exit(1)

print()
print("representative sites (first per category, sorted site key):")

def line_text(pos):
    text = blobs[pos["file"]]
    off = byte_at(pos["file"], pos["line"], pos["column"])
    end = text.find("\n", off)
    return text[off:end if end >= 0 else len(text)].strip()

def show(label, key):
    site = sites[key]
    lit = site["literal"]
    pos = lit["position"]
    print("  %-12s %s" % (label, key))
    print("               %s form=%s class=%s static_type=%r elided=%s"
          % (site["join_status"]["named_type"], lit["form"], lit["class"],
             lit["static_type"], lit["type_elided"]))
    print("               callable: %s"
          % (site["join_status"]["enclosing_callable"]))
    print("               -> %s" % line_text(pos))

order = sorted(sites)
first = {}
for key in order:
    lit = sites[key]["literal"]
    for cat in ("keyed", "positional", "empty"):
        if lit["form"] == cat:
            first.setdefault("form=" + cat, key)
    if sites[key]["join_status"]["named_type"] == "external_no_module_declaration":
        first.setdefault("external", key)
    if sites[key]["join_status"]["named_type"] == "anonymous_no_type_identity":
        first.setdefault("anonymous", key)
    if sites[key]["join_status"]["enclosing_callable"] == "package_init_not_a_declaration":
        first.setdefault("package_init", key)
    if sites[key]["join_status"]["enclosing_callable"] == "func_lit_not_a_named_declaration":
        first.setdefault("func_lit", key)
    if lit["type_elided"]:
        first.setdefault("elided", key)
for key in sorted(nested):
    first.setdefault("nested", key)
    break

for cat in ("form=keyed", "form=positional", "form=empty", "nested",
            "external", "anonymous", "package_init", "func_lit", "elided"):
    key = first.get(cat)
    if key is None:
        print("  %-12s (none in this bundle)" % cat)
        continue
    show(cat, key)
    if cat == "nested":
        print("               (nested inside site %s)"
              % nested[key])

print("SOURCE-CHECK PASS")
PY
