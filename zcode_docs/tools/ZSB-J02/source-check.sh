#!/usr/bin/env bash
# ZSB-J02 source-check: representative frozen-source verification at the
# read-only source base 64499dfa (issue #567 frozen contract).
#
# Mechanical checks only, straight against the git blobs of the frozen
# commit (the working tree is never consulted):
#   A. every file carrying an E02 node declaration, an edge site or a
#      non-XUI site exists at 64499dfa and every recorded line number is
#      within the file's line count;
#   B. a fixed representative sample (deterministic: one site per edge role,
#      one per non-XUI category, plus declaration and absent-counterpart
#      lines) is line/column-content checked against the frozen bytes.
# No semantic conclusion is drawn; each check asserts that the producer-
# recorded file:line[:column] contains the producer-recorded identity
# tokens.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE_BASE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ARTIFACTS="${3:-$REPO/zcode_docs/artifacts/ZSB-J02}"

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
    with open("%s/type_neighborhoods.json" % artifacts, "rb") as fh:
        hoods = json.loads(fh.read().decode("utf-8"))["neighborhoods"]
    for v in hoods.values():
        p = v["canonical"]["position"]
        yield p["file"], p["line"]
        for ref in v.get("outgoing_type_references", []) + \
                v.get("incoming_type_references", []):
            for s in ref["sites"]:
                yield s["file"], s["line"]
    with open("%s/non_xui_references.json" % artifacts, "rb") as fh:
        nx = json.loads(fh.read().decode("utf-8"))["references_by_source_declaration"]
    for items in nx.values():
        for it in items:
            yield it["site"]["file"], it["site"]["line"]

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
# one edge site per role (identifier starts exactly at the recorded column)
check_col "edge site, role result" \
  "cmd/xnode/bootstrap.go" 57 62 "InitNodeConfig"
check_col "edge site, role parameter" \
  "cmd/xnode/bootstrap.go" 102 52 "EnvironmentReport"
check_col "edge site, role field" \
  "internal/contracts/bundle/bundle.go" 311 7 "Slot"
check_col "edge site, role element" \
  "internal/contracts/bundle/bundle.go" 315 11 "StageResult"
check_col "edge site, role receiver" \
  "internal/contracts/bundle/bundle.go" 320 10 "ApplyResult"
check_col "edge site, role embedded" \
  "internal/controller/credentials/update.go" 32 2 "CredentialGetter"
check_col "edge site, role underlying" \
  "internal/node/deploy/inspect_bundle.go" 53 35 "DomainError"
# non-XUI facts: one per producer category
check_col "non-XUI site, predeclared" \
  "cmd/xnode/bootstrap.go" 17 23 "string"
check_line "non-XUI site, external" \
  "cmd/xnode/bootstrap.go" 102 "io.Writer"
check_col "non-XUI site, type_param" \
  "internal/contracts/result/result.go" 23 8 "T"
# named-type declarations carrying attached neighborhoods
check_line "named type declaration (attached neighborhood)" \
  "internal/node/install/bootstrap.go" 20 "type InitNodeConfig struct"
check_line "named type declaration with incoming receiver edges" \
  "internal/contracts/bundle/bundle.go" 307 "type ApplyResult struct"
check_line "named type declaration (interface, attached)" \
  "internal/controller/credentials/resolve_auth.go" 25 "type CredentialGetter interface"
check_col "named type declaration (basic kind)" \
  "internal/contracts/bundle/bundle.go" 23 6 "Slot"
# function-signature node joined but not attached (result-role source side)
check_col "function-signature node declaration" \
  "cmd/xnode/bootstrap.go" 57 6 "parseInitConfig"
# absent counterpart: spine interface with no E02 node (test file)
check_line "absent counterpart declaration (no E02 node)" \
  "internal/node/install/fakes_test.go" 145 "type testingT interface"

if [ "$FAILURES" -ne 0 ]; then
  note "source-check.sh: FAILURES present"
  exit 1
fi
note "source-check.sh: all representative source checks PASS at $SOURCE_BASE"
exit 0
