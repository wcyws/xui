#!/usr/bin/env bash
# ZSB-I02 source-check: representative frozen-source verification at the
# read-only source base 64499dfa (issue #553 frozen contract).
#
# Mechanical checks only, straight against the git blobs of the frozen
# commit (the working tree is never consulted):
#   A. every declaration file of the dossier spine (all 75 ZSB-H10 files)
#      exists at 64499dfa and every declaration line number is within the
#      file's line count;
#   B. a fixed representative sample (deterministic: the sorted-first record
#      of each category) is line-content checked:
#        - named construction (empty + keyed form) + its named-type decl
#        - anonymous construction (slice)
#        - named-external construction
#        - both no-join constructions (anonymous map under package init,
#          anonymous struct under a func lit)
#        - interface declaration + its interface-method fact line
#        - method with interface links + its receiver type decl
#        - method without interface links + its receiver type decl
#        - an unjoined satisfaction-pair type side (test-only struct)
# No semantic conclusion is drawn; each check asserts that the producer-
# recorded file:line contains the producer-recorded identity tokens.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE_BASE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
ARTIFACTS="${3:-$REPO/zcode_docs/artifacts/ZSB-I02}"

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

# ---- A. spine declaration files exist; recorded lines are in range -------
python3 - "$REPO" "$SOURCE_BASE" "$ARTIFACTS" <<'PY'
import json
import subprocess
import sys

repo, base, artifacts = sys.argv[1], sys.argv[2], sys.argv[3]
failures = 0
with open("%s/type_dossiers.json" % artifacts, "rb") as fh:
    dossiers = json.loads(fh.read().decode("utf-8"))["dossiers"]

files = {}
for key, d in dossiers.items():
    pos = d["canonical"]["position"]
    files.setdefault(pos["file"], []).append(pos["line"])

for path in sorted(files):
    try:
        blob = subprocess.check_output(
            ["git", "-C", repo, "show", "%s:%s" % (base, path)],
            stderr=subprocess.DEVNULL)
    except subprocess.CalledProcessError:
        print("FAIL [spine file]: %s missing at %s" % (path, base))
        failures += 1
        continue
    nlines = blob.decode("utf-8", "replace").count("\n")
    for lineno in files[path]:
        if not (1 <= lineno <= max(nlines, 1)):
            print("FAIL [spine line]: %s:%d out of range at %s" % (path, lineno, base))
            failures += 1
print("PASS [spine]: %d declaration files exist at %s; all %d recorded lines in range"
      % (len(files), base, sum(len(v) for v in files.values())) if failures == 0
      else "spine file/line failures: %d" % failures)
sys.exit(1 if failures else 0)
PY
if [ $? -ne 0 ]; then FAILURES=1; fi

# ---- B. representative line-content checks (fixed sample) ---------------
# named construction, empty form (H02 site joined to a named type + callable)
check_line "named construction (empty form)" \
  "cmd/xnode/bootstrap.go" 69 "install.InitNodeConfig{}"
# named construction, keyed form
check_line "named construction (keyed form)" \
  "cmd/xnode/bootstrap.go" 71 "install.InitNodeConfig{"
# the named type declaration those sites construct
check_line "named type declaration" \
  "internal/node/install/bootstrap.go" 20 "type InitNodeConfig struct"
# anonymous construction (slice), joined only to its enclosing callable
check_line "anonymous construction (slice)" \
  "cmd/xnode/bootstrap.go" 142 "[]string{"
# named-external construction (outside the module)
check_line "named-external construction" \
  "internal/controller/sshtransport/dial.go" 131 "ssh.ClientConfig{"
# no-join construction 1: anonymous map under package init
check_line "no-join construction (anonymous map, package init)" \
  "internal/controller/httpapi/common/map.go" 15 "map[APICode]int{"
# no-join construction 2: anonymous struct inside a function literal
check_line "no-join construction (anonymous struct, func lit)" \
  "internal/xraymodel/ir/validate.go" 308 "struct{}{}"
# interface declaration + interface-method fact
check_line "interface declaration" \
  "internal/controller/app/controller.go" 29 "type HTTPServer interface"
check_line "interface method fact" \
  "internal/controller/app/controller.go" 30 "Start("
# method with interface links + its receiver type declaration
check_line "method with interface links" \
  "internal/contracts/bundle/bundle.go" 33 "func (s Slot) String() string"
check_line "receiver type declaration (linked method)" \
  "internal/contracts/bundle/bundle.go" 23 "type Slot "
# method without interface links + its receiver type declaration
check_line "method without interface links" \
  "internal/contracts/bundle/bundle.go" 320 "func (r *ApplyResult) AddStage("
check_line "receiver type declaration (unlinked method)" \
  "internal/contracts/bundle/bundle.go" 307 "type ApplyResult struct"
# unjoined satisfaction-pair type side (test-only declaration)
check_line "unjoined pair type side (test-only)" \
  "internal/controller/app/controller_test.go" 347 "type buildControllerServer struct"

if [ "$FAILURES" -ne 0 ]; then
  note "source-check.sh: FAILURES present"
  exit 1
fi
note "source-check.sh: all representative source checks PASS at $SOURCE_BASE"
exit 0
