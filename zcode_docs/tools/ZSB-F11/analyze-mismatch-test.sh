#!/usr/bin/env bash
# ZSB-F11 provenance mismatch-rejection proof.
#
# Proves the analyzer (and the independent syntax scanner) refuse to run when
# the provenance gate fails, each time exiting 1 and writing NO artifact:
#   1. wrong HEAD     - checkout at the mailbox base declared as the frozen
#                       source commit;
#   2. dirty tree     - checkout at the frozen commit with a modified
#                       web/src file;
#   3. not a work tree- -source pointing at a plain /tmp directory.
#
# Usage:
#   ./analyze-mismatch-test.sh [<repo> [<source-commit>]]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_REPO="$(git -C "$TOOL_DIR" rev-parse --show-toplevel)"
REPO=${1:-$DEFAULT_REPO}
FROZEN_COMMIT=${2:-147231777d3e84e2519df8f27f4166bd506cc8be}
MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee
ANALYZE="$TOOL_DIR/analyze.mjs"
SCAN="$TOOL_DIR/scan-syntax.mjs"
DEPS_DIR=${ZSB_F11_DEPS_DIR:-/tmp/f11-deps}
NODE_MODULES="$DEPS_DIR/node_modules"

[[ -d "$NODE_MODULES/typescript" ]] || { echo "deps missing; run ./run.sh first" >&2; exit 1; }

declared_full=$(git -C "$REPO" rev-parse "$FROZEN_COMMIT^{commit}")

fresh_checkout_at() {
  local dir="$1" commit="$2"
  rm -rf "$dir"
  git clone --quiet --shared --no-checkout "$REPO" "$dir" 2>/dev/null
  git -C "$dir" checkout --quiet --detach "$commit"
}

fails=0
# expect_fail <label> <expected-output-path> <cmd...>
expect_fail() {
  local label="$1"; local out="$2"; shift 2
  rm -f "$out"
  if "$@" > /tmp/f11-mismatch.log 2>&1; then
    echo "FAIL [$label]: command unexpectedly succeeded" >&2
    fails=$((fails + 1))
    return
  fi
  if [[ -e "$out" ]]; then
    echo "FAIL [$label]: artifact was written despite gate failure: $out" >&2
    rm -f "$out"
    fails=$((fails + 1))
    return
  fi
  echo "PASS [$label]: exit 1, no artifact - $(tail -n 1 /tmp/f11-mismatch.log)"
}

echo "=== ZSB-F11 provenance mismatch-rejection proof ==="

# 1. wrong HEAD: checkout at the mailbox base, declared as the frozen commit
CK="/tmp/f11-mismatch-wronghead"
fresh_checkout_at "$CK" "$MAILBOX_BASE"
expect_fail "analyzer wrong HEAD" /tmp/f11-mismatch-wronghead-out.json \
  node "$ANALYZE" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -mailbox-base "$MAILBOX_BASE" -out /tmp/f11-mismatch-wronghead-out.json
expect_fail "scanner wrong HEAD" /tmp/f11-mismatch-wronghead-scan.json \
  node "$SCAN" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -out /tmp/f11-mismatch-wronghead-scan.json
rm -rf "$CK"

# 2. dirty tree: checkout at the frozen commit + modified web/src file
CK="/tmp/f11-mismatch-dirty"
fresh_checkout_at "$CK" "$declared_full"
echo "// tampered" >> "$CK/web/src/main.tsx"
expect_fail "analyzer dirty tree" /tmp/f11-mismatch-dirty-out.json \
  node "$ANALYZE" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -mailbox-base "$MAILBOX_BASE" -out /tmp/f11-mismatch-dirty-out.json
expect_fail "scanner dirty tree" /tmp/f11-mismatch-dirty-scan.json \
  node "$SCAN" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -out /tmp/f11-mismatch-dirty-scan.json
rm -rf "$CK"

# 3. not a git work tree
CK="/tmp/f11-mismatch-notgit"
rm -rf "$CK"; mkdir -p "$CK"
expect_fail "analyzer not a work tree" /tmp/f11-mismatch-notgit-out.json \
  node "$ANALYZE" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -mailbox-base "$MAILBOX_BASE" -out /tmp/f11-mismatch-notgit-out.json
expect_fail "scanner not a work tree" /tmp/f11-mismatch-notgit-scan.json \
  node "$SCAN" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -out /tmp/f11-mismatch-notgit-scan.json
rm -rf "$CK"

if [[ "$fails" != "0" ]]; then
  echo "=== $fails gate case(s) FAILED ===" >&2
  exit 1
fi
echo "=== all 6 gate cases PASS (exit 1, no artifact) ==="
