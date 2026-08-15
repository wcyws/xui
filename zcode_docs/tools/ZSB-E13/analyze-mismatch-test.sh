#!/usr/bin/env bash
# ZSB-E13 provenance mismatch-rejection proof.
#
# Proves the analyzer's provenance gate refuses (exit code 1) and writes NO
# artifact when: (1) the checkout HEAD differs from the declared
# -source-commit, (2) the working tree is dirty, (3) -source is not a git
# work tree.
#
# The analyzer location is derived from this script's own location
# (BASH_SOURCE), so the test runs from ANY checkout of this repository; the
# clone source is passed explicitly (argument 1, or $ZSB_E13_SOURCE) and
# must contain both the frozen source base commit and the other commit.
#
# Usage: ./analyze-mismatch-test.sh <source-remote-or-checkout>
set -euo pipefail

TOOL_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
FROZEN_COMMIT=772d0bb93401e62d52b9eaa272c89b810f413de6
OTHER_COMMIT=fd5eacae5c1bae9cd1002fca32a75e4f70656ef1   # mailbox base
SOURCE_REPO=${1:-${ZSB_E13_SOURCE:-}}
DEPS_DIR=${ZSB_E13_DEPS_DIR:-/tmp/e13-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
TOOL="$TOOL_DIR/analyze.js"
OUT=/tmp/e13-mismatch-out.json

[[ -n "$SOURCE_REPO" ]] || {
  echo "usage: $0 <source-remote-or-checkout containing $FROZEN_COMMIT and $OTHER_COMMIT>" >&2
  exit 1
}

fresh_clone() { # fresh_clone <dir> <commit>
  rm -rf "$1"
  git clone -q "$SOURCE_REPO" "$1"
  git -C "$1" checkout -q --detach "$2"
}

gate_run() { # gate_run <checkout> <commit>; echoes exit code
  local checkout="$1" commit="$2" rc
  rm -f "$OUT"
  set +e
  node "$TOOL" \
    -source "$checkout" \
    -source-commit "$commit" \
    -node-modules "$NODE_MODULES" \
    -out "$OUT" >/dev/null 2>&1
  rc=$?
  set -e
  echo "$rc"
}

fail=0

# --- case 1: wrong HEAD ----------------------------------------------------
fresh_clone /tmp/e13-mismatch "$OTHER_COMMIT"
echo "case1 checkout HEAD: $(git -C /tmp/e13-mismatch rev-parse HEAD)"
echo "case1 declared -source-commit: $FROZEN_COMMIT"
rc=$(gate_run /tmp/e13-mismatch "$FROZEN_COMMIT")
echo "case1 analyzer exit code: $rc"
if [[ "$rc" -ne 1 || -e "$OUT" ]]; then
  echo "FAIL: wrong-HEAD not rejected (rc=$rc, artifact exists: $([[ -e $OUT ]] && echo yes || echo no))" >&2
  fail=1
else
  echo "PASS: gate rejected HEAD mismatch (exit 1, no artifact written)"
fi
rm -rf /tmp/e13-mismatch

# --- case 2: dirty working tree --------------------------------------------
fresh_clone /tmp/e13-mismatch "$FROZEN_COMMIT"
echo "dirty-me" >> /tmp/e13-mismatch/web/src/main.tsx
rc=$(gate_run /tmp/e13-mismatch "$FROZEN_COMMIT")
echo "case2 (dirty tree) analyzer exit code: $rc"
if [[ "$rc" -ne 1 || -e "$OUT" ]]; then
  echo "FAIL: dirty tree not rejected" >&2
  fail=1
else
  echo "PASS: gate rejected dirty working tree (exit 1, no artifact written)"
fi
rm -rf /tmp/e13-mismatch

# --- case 3: not a git work tree -------------------------------------------
rm -rf /tmp/e13-notgit && mkdir -p /tmp/e13-notgit
rc=$(gate_run /tmp/e13-notgit "$FROZEN_COMMIT")
echo "case3 (not a git dir) analyzer exit code: $rc"
if [[ "$rc" -ne 1 || -e "$OUT" ]]; then
  echo "FAIL: non-git dir not rejected" >&2
  fail=1
else
  echo "PASS: gate rejected non-git -source (exit 1, no artifact written)"
fi
rm -rf /tmp/e13-notgit

[[ "$fail" -eq 0 ]] || exit 1
echo "ALL PROVENANCE MISMATCH CASES REJECTED"
