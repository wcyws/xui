#!/usr/bin/env bash
# ZSB-K01 source-check: representative frozen-source verification at the
# read-only source base 64499dfa (issue #578 frozen contract).
#
# Mechanical checks only, straight against the git blobs of the frozen
# commit (the working tree is never consulted):
#   A. every file carrying a joined callable declaration, a named-type
#      declaration, an unmatched J02 declaration or a carried edge site
#      exists at 64499dfa and every recorded line number is within the
#      file's line count;
#   B. a fixed representative sample (deterministic: one carried edge site
#      per role, joined func/method declarations, a joined callable with
#      zero type references, named-type targets, an unmatched named type,
#      an unmatched non-callable declaration and a preserved type-to-type
#      edge site) is line/column-content checked against the frozen bytes.
# No semantic conclusion is drawn; each check asserts that the producer-
# recorded file:line[:column] contains the producer-recorded identity
# tokens.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE_BASE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ARTIFACTS="${3:-$REPO/zcode_docs/artifacts/ZSB-K01}"

FAILURES=0
note() { printf '%s\n' "$*"; }

line_at() { # line_at <file> <line>
  git -C "$REPO" show "$SOURCE_BASE:$1" | sed -n "$2p"
}

check_line() { # check_line <label> <file> <line> <expected-substring>
  local label="$1" file="$2" lineno="$3" want="$4" got
  got="$(line_at "$file" "$lineno")" || true
  if [ -z "$got" ] && ! git -C "$REPO" cat-file -e "$SOURCE_BASE:$file" 2>/dev/null; then
    note "FAIL [$label]: $file missing at $SOURCE_BASE"; FAILURES=1; return
  fi
  if printf '%s' "$got" | grep -qF -- "$want"; then
    note "PASS [$label]: $file:$lineno contains '$want'"
  else
    note "FAIL [$label]: $file:$lineno is '$got' (wanted substring '$want')"; FAILURES=1
  fi
}

check_col() { # check_col <label> <file> <line> <col> <identifier>
  local label="$1" file="$2" lineno="$3" col="$4" want="$5" got
  got="$(line_at "$file" "$lineno")" || true
  if [ -z "$got" ] && ! git -C "$REPO" cat-file -e "$SOURCE_BASE:$file" 2>/dev/null; then
    note "FAIL [$label]: $file missing at $SOURCE_BASE"; FAILURES=1; return
  fi
  if printf '%s' "$got" | cut -c"$col"- | grep -q "^$want"; then
    note "PASS [$label]: $file:$lineno:$col starts with '$want'"
  else
    note "FAIL [$label]: $file:$lineno:$col does not start with '$want' (line: '$got')"; FAILURES=1
  fi
}

# ---- A. every recorded position file exists; lines are in range ---------
python3 - "$REPO" "$SOURCE_BASE" "$ARTIFACTS" <<'PY'
import json
import subprocess
import sys

repo, base, artifacts = sys.argv[1], sys.argv[2], sys.argv[3]
failures = 0

def positions():
    with open("%s/callable_to_types.json" % artifacts, "rb") as fh:
        c2t = json.loads(fh.read().decode("utf-8"))["callable_to_types"]
    for v in c2t.values():
        p = v["canonical"]["position"]
        yield p["file"], p["line"]
        for ref in v["outgoing_type_references"]:
            for s in ref["sites"]:
                yield s["file"], s["line"]
    with open("%s/type_to_callables.json" % artifacts, "rb") as fh:
        t2c = json.loads(fh.read().decode("utf-8"))["type_to_callables"]
    for v in t2c.values():
        p = v["canonical"]["position"]
        yield p["file"], p["line"]
        for ref in v["callable_references"]:
            for s in ref["sites"]:
                yield s["file"], s["line"]
    with open("%s/unmatched.json" % artifacts, "rb") as fh:
        um = json.loads(fh.read().decode("utf-8"))["unmatched"]
    for r in um["j02_records_without_callable_counterpart"]["records"]:
        yield r["declaration_file"], r["declaration_line"]
    for r in um["callables_without_j02_record"]["records"]:
        yield r["declaration_file"], r["declaration_line"]
    for r in um["type_to_type_edges_out_of_callable_join"]["records"]:
        for s in r["sites"]:
            yield s["file"], s["line"]

files = {}
for path, lineno in positions():
    files.setdefault(path, []).append(lineno)

for path in sorted(files):
    try:
        blob = subprocess.check_output(
            ["git", "-C", repo, "show", "%s:%s" % (base, path)],
            stderr=subprocess.DEVNULL)
    except subprocess.CalledProcessError:
        print("FAIL [position file]: %s missing at %s" % (path, base))
        failures += 1
        continue
    nlines = blob.decode("utf-8", "replace").count("\n")
    for lineno in files[path]:
        if not (1 <= lineno <= max(nlines, 1)):
            print("FAIL [position line]: %s:%d out of range at %s"
                  % (path, lineno, base))
            failures += 1
print("PASS [positions]: %d referenced files exist at %s; all %d recorded "
      "lines in range" % (len(files), base, sum(len(v) for v in files.values()))
      if failures == 0 else "position file/line failures: %d" % failures)
sys.exit(1 if failures else 0)
PY
if [ $? -ne 0 ]; then FAILURES=1; fi

# ---- B. representative line/column-content checks (fixed sample) --------
# joined callable declarations (exact identities of both sides)
check_col "joined func declaration (J01 callable == J02 function signature)" \
  "cmd/xnode/bootstrap.go" 32 6 "cmdBootstrap"
check_col "joined method declaration" \
  "internal/contracts/bundle/bundle.go" 320 23 "AddStage"
check_col "joined callable with zero type references" \
  "cmd/xnode/bootstrap.go" 17 6 "cmdDetect"
# carried callable->type edge sites, one per carried role
check_col "carried edge site, role result" \
  "cmd/xnode/bootstrap.go" 57 62 "InitNodeConfig"
check_col "carried edge site, role parameter" \
  "cmd/xnode/bootstrap.go" 102 52 "EnvironmentReport"
check_col "carried edge site, role receiver" \
  "internal/contracts/bundle/bundle.go" 320 10 "ApplyResult"
check_col "carried edge site, role element" \
  "internal/contracts/bundle/bundle.go" 320 48 "ApplyResult"
# named-type targets keyed in type_to_callables.json
check_col "named type target (referenced by callables)" \
  "internal/node/install/bootstrap.go" 20 6 "InitNodeConfig"
check_col "named type target with receiver-role references" \
  "internal/contracts/bundle/bundle.go" 307 6 "ApplyResult"
# unmatched side: kinds that can never join a callable identity
check_col "unmatched named type (never a callable kind)" \
  "internal/contracts/bundle/bundle.go" 23 6 "Slot"
check_col "unmatched non-callable declaration (no E02 node)" \
  "cmd/xnode/version.go" 38 5 "stderr"
# preserved type-to-type edge site (out of the callable join by kind)
check_col "preserved type-to-type edge site, role field" \
  "internal/contracts/bundle/bundle.go" 311 7 "Slot"

if [ "$FAILURES" -ne 0 ]; then
  note "source-check.sh: FAILURES present"
  exit 1
fi
note "source-check.sh: all representative source checks PASS at $SOURCE_BASE"
exit 0
