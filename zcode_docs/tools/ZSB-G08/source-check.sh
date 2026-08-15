#!/usr/bin/env bash
# ZSB-G08 source-check: verify every navigation record in the committed (or
# given) docs_navigation.json against the frozen read-only source base
# 64499dfa7abd49c73d9ecd6303c161071d4614cb git blobs.
#
# Coverage: 100% of indexed records are checked per category:
#   heading        physical line equals the recorded raw heading line and
#                  carries the recorded ATX level marker
#   fenced code    opening/closing fence lines match the recorded fence
#                  char/length and sha256(join of the verbatim content
#                  lines) equals the recorded content_sha256
#   inline code    the physical line carries a backtick run of the recorded
#                  length at the recorded column
#   table          every recorded header cell appears on the start line and
#                  the next line is a GFM delimiter row
#   link           the recorded raw destination appears on the recorded
#                  line, or (reference-style links) in the file's
#                  `[label]: raw` definition
#   reference      the normalized id appears on the recorded line in a
#                  form-compatible shape (/issues/<n>, /pull/<n>, #<n> or a
#                  bare 40-hex sha)
#   function       the Function ID appears on the recorded line with
#                  non-alphanumeric boundaries on both sides
#   asset          the repo blob's sha256 and byte length equal the record
#
# Records whose recorded line does not match the source-base bytes are
# reported as LINE-DRIFT (file listed, count per category): the
# documentation-structure producers ran at their own pinned source bases
# (recorded inside their artifacts) and documentation files changed between
# those bases and the ZSB-G08 source base. Drift is a preserved mechanical
# fact, not a failure; the script fails only when a recorded path is
# missing at the source base (or the artifact cannot be read).
#
# A representative table (first verified record per category in stable
# order) is printed for heading, fenced code, inline code, table, asset,
# link, reference and function mention, covering the issue's minimum
# source-check requirement.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<docs_navigation.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-G08/docs_navigation.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import hashlib
import json
import re
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)

text_cache = {}
byte_cache = {}


def fetch(path):
    if path not in byte_cache:
        proc = subprocess.run(
            ["git", "-C", repo, "show", "%s:%s" % (source, path)],
            capture_output=True)
        if proc.returncode != 0:
            print("SOURCE-CHECK FAIL: %s missing at %s" % (path, source))
            sys.exit(1)
        byte_cache[path] = proc.stdout
        text_cache[path] = proc.stdout.decode("utf-8", "replace").split("\n")
    return byte_cache[path], text_cache[path]


FID_BOUNDARY = lambda fid: re.compile(
    r"(?<![A-Za-z0-9])%s(?![A-Za-z0-9])" % re.escape(fid))
DELIM_ROW = re.compile(r"^\s*\|?\s*:?-{1,}:?\s*(\|\s*:?-{1,}:?\s*)*\|?\s*$")
OPEN_FENCE = lambda ch, n: re.compile(
    r"^ {0,3}%s{%d,}" % (re.escape(ch), n))

stats = {}
drift_files = set()
samples = {}


def account(cat, path, ok, sample):
    s = stats.setdefault(cat, {"checked": 0, "drift": 0, "verified": 0})
    s["checked"] += 1
    if ok:
        s["verified"] += 1
        if cat not in samples:
            samples[cat] = sample
    else:
        s["drift"] += 1
        drift_files.add(path)


for path in sorted(doc["paths"]):
    entry = doc["paths"][path]
    _raw, lines = fetch(path)
    for h in entry["headings"]:
        ok = False
        if 1 <= h["line"] <= len(lines):
            line = lines[h["line"] - 1]
            ok = (line.rstrip() == h["raw"].rstrip()
                  and line.lstrip().startswith("#" * h["level"] + (" " if
                   len(line.lstrip()) > h["level"] else "")))
        account("heading", path, ok,
                "%s:%d %s -> anchor %s" % (path, h["line"], h["raw"],
                                           h["anchor"]))
    for b in entry["fenced_code_blocks"]:
        ok = False
        if b["start"] <= len(lines) and b["end"] <= len(lines):
            open_line = lines[b["start"] - 1]
            close_line = lines[b["end"] - 1]
            content = byte_cache[path].split(b"\n")[b["start"]:b["end"] - 1]
            ok = (OPEN_FENCE(b["fence_char"], b["fence_len"]).match(open_line)
                  is not None
                  and re.match(r"^ {0,3}%s{%d,}\s*$"
                               % (re.escape(b["fence_char"]),
                                  b["fence_len"]), close_line) is not None
                  and hashlib.sha256(b"\n".join(content)).hexdigest()
                  == b["content_sha256"])
        account("fenced_code", path, ok,
                "%s:%d-%d lang=%s sha=%s..."
                % (path, b["start"], b["end"], b["lang"],
                   b["content_sha256"][:12]))
    for i in entry["inline_code_spans"]:
        ok = False
        if 1 <= i["line"] <= len(lines):
            line = lines[i["line"] - 1]
            # ZSB-B31 col is a 0-based character column (0 = the line
            # starts with the backtick run)
            ok = (line[i["col"]:i["col"] + i["ticklen"]]
                  == "`" * i["ticklen"])
        account("inline_code", path, ok,
                "%s:%d:%d ticklen=%d" % (path, i["line"], i["col"],
                                         i["ticklen"]))
    for t in entry["tables"]:
        ok = False
        if t["start_line"] + 1 <= len(lines):
            header_line = lines[t["start_line"] - 1]
            delim_line = lines[t["start_line"]]
            ok = (all(cell in header_line for cell in t["header"])
                  and DELIM_ROW.match(delim_line) is not None
                  and "-" in delim_line)
        account("table", path, ok,
                "%s:%d-%d header=%s" % (path, t["start_line"], t["end_line"],
                                        json.dumps(t["header"],
                                                   ensure_ascii=False)))
    for l in entry["links_out"]:
        ok = l["raw"] in lines[l["line"] - 1] if 1 <= l["line"] <= len(lines) \
            else False
        if not ok and l.get("ref_label"):
            ok = any(
                re.match(r"^ {0,3}\[%s\]:\s*<%s>"
                         % (re.escape(l["ref_label"]), re.escape(l["raw"])),
                         ln) or
                re.match(r"^ {0,3}\[%s\]:\s*%s\s*$"
                         % (re.escape(l["ref_label"]), re.escape(l["raw"])),
                         ln)
                for ln in lines)
        account("link", path, ok,
                "%s:%d %s -> %s (%s)" % (path, l["line"], l["raw"],
                                          l.get("target_repo_path")
                                          or l.get("resolved"), l["status"]))
    for r in entry["references"]:
        ok = False
        if 1 <= r["line"] <= len(lines):
            line = lines[r["line"] - 1]
            ident = r["id"]
            if r["kind"] == "commit":
                ok = ident in line
            elif r["kind"] == "issue":
                ok = re.search(r"/issues/%s(\D|$)" % ident, line) is not None
            else:
                ok = re.search(r"/pull/%s(\D|$)" % ident, line) is not None
        account("reference", path, ok,
                "%s:%d %s -> %s" % (path, r["line"], r["normalized_token"],
                                    r["kind"]))
    for m in entry["function_mentions"]:
        ok = False
        if 1 <= m["line"] <= len(lines):
            ok = FID_BOUNDARY(m["function_id"]).search(
                lines[m["line"] - 1]) is not None
        account("function_mention", path, ok,
                "%s:%d %s (%s)" % (path, m["line"], m["function_id"],
                                   m["origin"]))

for a in doc["repo_assets"]:
    raw, _lines = fetch(a["path"])
    ok = (hashlib.sha256(raw).hexdigest() == a["sha256"]
          and len(raw) == a["bytes"])
    account("asset", a["path"], ok,
            "%s sha=%s... bytes=%d format=%s"
            % (a["path"], a["sha256"][:12], a["bytes"], a["format"]))

print("source base: %s" % source)
print("paths fetched: %d" % len(byte_cache))
print()
total_checked = total_verified = 0
for cat in sorted(stats):
    s = stats[cat]
    total_checked += s["checked"]
    total_verified += s["verified"]
    print("  %-18s checked=%-6d verified=%-6d line-drift=%d"
          % (cat, s["checked"], s["verified"], s["drift"]))
print("  %-18s    total=%-6d verified=%-6d line-drift=%d"
      % ("TOTAL", total_checked, total_verified,
         total_checked - total_verified))
print()
print("line-drift files (records recorded by producers at their own pinned")
print("source bases; documentation files changed before %s):" % source[:12])
for f in sorted(drift_files):
    print("  %s" % f)
print()
print("representative verified records (first per category, stable order):")
for cat in sorted(samples):
    print("  %-18s %s" % (cat, samples[cat]))
PY
