#!/usr/bin/env bash
# ZSB-E15 provenance mismatch-rejection proof.
#
# Proves the analyzer's provenance gate refuses (exit code 1, NO artifact
# written) for:
#   1. wrong HEAD        - a clean checkout at a DIFFERENT commit declared as
#                          the frozen source commit
#   2. dirty tree        - a checkout at the frozen commit with a modified file
#   3. not a work tree   - a plain non-git directory
#   4. read-only base    - the frozen read-only source checkout itself
#                          declared with a mismatched commit (and verified
#                          untouched afterwards)
#
# Usage: ./analyze-mismatch-test.sh [source-checkout] [source-commit]
set -euo pipefail

SRC=${1:-/work/zcode-wt/src-E}
COMMIT=${2:-772d0bb93401e62d52b9eaa272c89b810f413de6}
OTHER_COMMIT=$(git -C "$SRC" rev-parse fd5eacae5c1bae9cd1002fca32a75e4f70656ef1)

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="$TOOL_DIR/analyze.js"
DEPS_DIR=${ZSB_E15_DEPS_DIR:-/tmp/e15-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
OUT=/tmp/e15-mismatch-out.json

fail() { echo "FAIL: $*" >&2; cleanup; exit 1; }
cleanup() { rm -rf /tmp/e15-mismatch-co /tmp/e15-notgit; rm -f "$OUT"; }

expect_reject() {
  local label="$1" src="$2" commit="$3"
  rm -f "$OUT"
  echo "--- case: $label"
  set +e
  node "$TOOL" -source "$src" -source-commit "$commit" -node-modules "$NODE_MODULES" -out "$OUT"
  local rc=$?
  set -e
  echo "exit code: $rc"
  [[ "$rc" -eq 1 ]] || fail "$label: expected exit 1, got $rc"
  [[ ! -e "$OUT" ]] || fail "$label: artifact was written despite mismatch"
  echo "PASS: rejected (exit 1, no artifact)"
}

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
[[ -d "$NODE_MODULES/typescript" ]] || { echo "deps missing; run ./run.sh first" >&2; exit 1; }

# 1. wrong HEAD (clean checkout at a different commit)
rm -rf /tmp/e15-mismatch-co
git clone --quiet --shared --no-checkout "$SRC" /tmp/e15-mismatch-co 2>/dev/null
git -C /tmp/e15-mismatch-co checkout --quiet --detach "$OTHER_COMMIT"
echo "checkout HEAD: $(git -C /tmp/e15-mismatch-co rev-parse HEAD)"
echo "declared -source-commit: $COMMIT"
expect_reject "HEAD mismatch" /tmp/e15-mismatch-co "$COMMIT"

# 2. dirty tree (correct commit, modified file)
git -C /tmp/e15-mismatch-co checkout --quiet --detach "$COMMIT"
echo "dirty-me" >> /tmp/e15-mismatch-co/web/src/main.tsx
expect_reject "dirty working tree" /tmp/e15-mismatch-co "$COMMIT"

# 3. not a git work tree
mkdir -p /tmp/e15-notgit
expect_reject "not a work tree" /tmp/e15-notgit "$COMMIT"

# 4. the read-only frozen source base itself, declared with the wrong commit
#    (gate must die before ANY write; the base must remain clean afterwards)
expect_reject "read-only base, mismatched commit" "$SRC" "$OTHER_COMMIT"
if [[ -n "$(git -C "$SRC" status --porcelain)" ]]; then
  fail "read-only source checkout was modified"
fi
echo "read-only source checkout still clean: $(git -C "$SRC" status --porcelain | wc -l) dirty entries"

cleanup
echo "ALL MISMATCH CASES PASS"
