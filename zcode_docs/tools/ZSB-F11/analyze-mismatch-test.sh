#!/usr/bin/env bash
# ZSB-F11 provenance mismatch-rejection proof.
#
# Proves the analyzer (and the independent syntax scanner) refuse to run when
# the provenance gate fails, each time exiting 1 and writing NO artifact:
#   1. wrong HEAD     - checkout at the mailbox base declared as the frozen
#                       source commit;
#   2. dirty tree     - checkout at the frozen commit with a modified
#                       web/src file;
#   3. not a work tree- -source pointing at a plain non-git directory.
#
# All scratch locations (deps, clones, expected outputs, logs) live under ONE
# task-private mktemp scratch root removed on exit; concurrent invocations
# never collide and no fixed/global path is created or recursively deleted.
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

# Task-private scratch root (unique per invocation; trap removes exactly this
# dir on exit).
WORK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/zsb-f11-mismatch.XXXXXX")
trap 'rm -rf "$WORK_DIR"' EXIT

DEPS_DIR=${ZSB_F11_DEPS_DIR:-$WORK_DIR/deps}
NODE_MODULES="$DEPS_DIR/node_modules"

if [[ ! -d "$NODE_MODULES/typescript" ]]; then
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external, task-private)"
  mkdir -p "$DEPS_DIR"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
fi
[[ -d "$NODE_MODULES/typescript" ]] || { echo "deps unavailable" >&2; exit 1; }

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
  if "$@" > "$WORK_DIR/mismatch.log" 2>&1; then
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
  echo "PASS [$label]: exit 1, no artifact - $(tail -n 1 "$WORK_DIR/mismatch.log")"
}

echo "=== ZSB-F11 provenance mismatch-rejection proof ==="

# 1. wrong HEAD: checkout at the mailbox base, declared as the frozen commit
CK="$WORK_DIR/ck-wronghead"
fresh_checkout_at "$CK" "$MAILBOX_BASE"
expect_fail "analyzer wrong HEAD" "$WORK_DIR/wronghead-out.json" \
  node "$ANALYZE" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -mailbox-base "$MAILBOX_BASE" -out "$WORK_DIR/wronghead-out.json"
expect_fail "scanner wrong HEAD" "$WORK_DIR/wronghead-scan.json" \
  node "$SCAN" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -out "$WORK_DIR/wronghead-scan.json"
rm -rf "$CK"

# 2. dirty tree: checkout at the frozen commit + modified web/src file
CK="$WORK_DIR/ck-dirty"
fresh_checkout_at "$CK" "$declared_full"
echo "// tampered" >> "$CK/web/src/main.tsx"
expect_fail "analyzer dirty tree" "$WORK_DIR/dirty-out.json" \
  node "$ANALYZE" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -mailbox-base "$MAILBOX_BASE" -out "$WORK_DIR/dirty-out.json"
expect_fail "scanner dirty tree" "$WORK_DIR/dirty-scan.json" \
  node "$SCAN" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -out "$WORK_DIR/dirty-scan.json"
rm -rf "$CK"

# 3. not a git work tree
CK="$WORK_DIR/ck-notgit"
mkdir -p "$CK"
expect_fail "analyzer not a work tree" "$WORK_DIR/notgit-out.json" \
  node "$ANALYZE" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -mailbox-base "$MAILBOX_BASE" -out "$WORK_DIR/notgit-out.json"
expect_fail "scanner not a work tree" "$WORK_DIR/notgit-scan.json" \
  node "$SCAN" -source "$CK" -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" -out "$WORK_DIR/notgit-scan.json"
rm -rf "$CK"

if [[ "$fails" != "0" ]]; then
  echo "=== $fails gate case(s) FAILED ===" >&2
  exit 1
fi
echo "=== all 6 gate cases PASS (exit 1, no artifact) ==="
