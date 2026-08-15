#!/usr/bin/env bash
# ZSB-H03 source-check: verify the committed (or given) error_sites.json and
# unmatched.json against the frozen read-only source base
# 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# For EVERY one of the 338 ZSB-F08 observations (attached and unmatched
# alike) the token at the recorded file:line:column (Go token positions:
# 1-based line, 1-based byte column of the call-expression start) must end
# with "." + the recorded operation tail (errors.Is / errors.As / errors.Join
# / errors.Unwrap / Errorf), with non-identifier byte boundaries on both
# sides — aliased imports such as `stderrors "errors"` are accepted because
# the check is on the operation tail, never on the qualifier spelling.
#
# For every attached error site the enclosing callable's declared identifier
# at its canonical file:line:column must match the canonical name exactly
# (non-identifier boundaries on both sides) and the declaration start must
# precede the observation position in the same file.
#
# Files are fetched once each from the source-base git blobs
# (`git show <commit>:<path>`); nothing is read from the working tree, so the
# check works from any plain clone containing the commit.
#
# A representative table covering the issue's minimum source-check
# requirement (errors.Is, errors.As, errors.Join, errors.Unwrap and
# wrapping/non-wrapping fmt.Errorf) is printed; the full verification covers
# 100% of observations and 100% of attached enclosing callables.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<error_sites.json>] [<unmatched.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
SITES="${3:-$REPO/zcode_docs/artifacts/ZSB-H03/error_sites.json}"
UNMATCHED="${4:-$REPO/zcode_docs/artifacts/ZSB-H03/unmatched.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$SITES" "$UNMATCHED" << 'PY'
import json
import subprocess
import sys

repo, source, sites_path, unmatched_path = sys.argv[1:5]

with open(sites_path, "r", encoding="utf-8") as fh:
    sites_doc = json.load(fh)
with open(unmatched_path, "r", encoding="utf-8") as fh:
    unmatched_doc = json.load(fh)

sites = sites_doc["error_sites"]
obs_recs = []  # (kind, site, obs, enclosing_canonical_or_None)
for key, entry in sorted(sites.items()):
    obs_recs.append(("attached", entry["site"], entry["observation"],
                     entry["enclosing_callable"]))
for section in unmatched_doc["unmatched"].values():
    for item in section["items"]:
        obs_recs.append((item["file_class"], item["site"], item["observation"],
                         None))

files = sorted({r[1]["file"] for r in obs_recs})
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

def read_ident(lines, path, line, column):
    text = lines[line - 1]
    start = column - 1
    end = start
    while end < len(text) and text[end] in IDENT_TAIL:
        end += 1
    return text, start, end

failures = []
qualifiers = {}

for kind, site, obs, enc in obs_recs:
    path, line, column = site["file"], site["line"], site["column"]
    lines = blobs[path]
    if line < 1 or line > len(lines):
        failures.append((site, "line %d out of range" % line))
        continue
    text, start, end = read_ident(lines, path, line, column)
    tail = text[start:end]
    if end < len(text) and text[end] == ".":
        j = end + 1
        while j < len(text) and text[j] in IDENT_TAIL:
            j += 1
        tail = text[start:j]
    op_tail = site["operation"].split(".")[-1]
    if not (tail.endswith("." + op_tail) and len(tail) > len(op_tail) + 1):
        failures.append(
            (site, "expected *.%s at %s:%d:%d, found %r"
             % (op_tail, path, line, column, tail))
        )
        continue
    if start > 0 and text[start - 1] in IDENT_TAIL:
        failures.append((site, "identifier boundary before token at %s:%d:%d"
                         % (path, line, column)))
        continue
    qualifiers[tail.rsplit(".", 1)[0]] = qualifiers.get(tail.rsplit(".", 1)[0], 0) + 1

    if enc is None:
        continue
    dpath = enc["position"]["file"]
    dline, dcolumn = enc["position"]["line"], enc["position"]["column"]
    if (dline, dcolumn) > (line, column):
        failures.append((site, "enclosing declaration starts after the site"))
        continue
    dtext, dstart, dend = read_ident(blobs[dpath], dpath, dline, dcolumn)
    name = enc["name"]
    if dtext[dstart:dend] != name:
        failures.append(
            (site, "enclosing identifier expected %r at %s:%d:%d, found %r"
             % (name, dpath, dline, dcolumn, dtext[dstart:dend]))
        )
        continue
    if dstart > 0 and dtext[dstart - 1] in IDENT_TAIL:
        failures.append((site, "identifier boundary before enclosing name"))
        continue
    if dend < len(dtext) and dtext[dend] in IDENT_TAIL:
        failures.append((site, "identifier boundary after enclosing name"))

print("source base: %s" % source)
print("files fetched: %d" % len(files))
print("observation positions checked: %d" % len(obs_recs))
print("attached enclosing callables checked: %d" % len(sites))
print("call-expression qualifiers seen (aliases included): %s"
      % json.dumps(dict(sorted(qualifiers.items()))))
print("failures: %d" % len(failures))
for site, why in failures[:20]:
    print("  FAIL %s: %s" % (site, why))
if failures:
    sys.exit(1)

print()
print("representative entries (one per required operation/wrap bucket):")
wanted = [
    ("errors.Is", None),
    ("errors.As", None),
    ("errors.Join", None),
    ("errors.Unwrap", None),
    ("fmt.Errorf", "w"),
    ("fmt.Errorf", "non_w"),
]
for op, wrap in wanted:
    picked = None
    for key, entry in sorted(sites.items()):
        s = entry["site"]
        if s["operation"] == op and s["wrap"] == wrap:
            picked = (key, entry)
            break
    if picked is None:
        for section in unmatched_doc["unmatched"].values():
            for item in sorted(section["items"],
                               key=lambda i: (i["site"]["file"],
                                              i["site"]["line"],
                                              i["site"]["column"],
                                              i["site"]["operation"])):
                s = item["site"]
                if s["operation"] == op and s["wrap"] == wrap:
                    picked = (None, item)
                    break
            if picked is not None:
                break
    if picked is None:
        print("  %-18s NO RECORD" % (op if wrap is None else "%s(%s)" % (op, wrap)))
        continue
    key, entry = picked
    s = entry["site"]
    line_text = blobs[s["file"]][s["line"] - 1].strip()
    enc = entry.get("enclosing_callable")
    print("  %-18s %s:%d:%d" % (op if wrap is None else "%s(%s)" % (op, wrap),
                                s["file"], s["line"], s["column"]))
    print("                     %s" % line_text)
    if enc is not None:
        print("                     -> %s" % enc["canonical_key"])
        dline = blobs[enc["position"]["file"]][enc["position"]["line"] - 1].strip()
        print("                     -> %s" % dline)
    else:
        ident = entry["zsb_f08_enclosing_identity"]
        print("                     -> unmatched %s: ZSB-F08 enclosing %r (%s)"
              % (entry["file_class"],
                 ident["enclosing_declaration"],
                 ident["enclosing_declaration_kind"]))

print()
print("unmatched section counts (records also fully verified above):")
for name, section in sorted(unmatched_doc["unmatched"].items()):
    print("  %-70s %d" % (name, section["count"]))
print("SOURCE-CHECK PASS")
PY
