#!/usr/bin/env bash
# ZSB-F10 provenance mismatch-rejection proof.
#
# Case 1 (wrong HEAD): a clean checkout at a DIFFERENT commit than the
#   declared -source-commit must be refused (exit 1, no artifact).
# Case 2 (dirty tree): a checkout at the correct commit with a modified file
#   must be refused (exit 1, no artifact).
#
# Both checkouts are throwaway clones in /tmp; nothing is written into the
# repo worktree or the read-only source checkout.
#
# Usage:
#   ./gate-test.sh [source-checkout] [frozen-commit] [other-commit]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SOURCE_CHECKOUT=${1:-/work/zcode-wt/F10}
FROZEN_COMMIT=${2:-147231777d3e84e2519df8f27f4166bd506cc8be}
OTHER_COMMIT=${3:-3ec596f13d83687e4157691b767dabb9d5fd3dee}   # mailbox base (different commit)
DEPS_DIR=${ZSB_F10_DEPS_DIR:-/tmp/f10-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
OUT=/tmp/f10-gate-out.json
SUMMARY=/tmp/f10-gate-summary.json

[[ -d "$NODE_MODULES/typescript" ]] || {
  echo "external deps missing; run ./run.sh once first (it auto-installs them)" >&2
  exit 1
}

clone_at() {
  local dir=$1 sha=$2
  rm -rf "$dir"
  git clone --quiet --shared --no-checkout "$SOURCE_CHECKOUT" "$dir"
  git -C "$dir" checkout --quiet --detach "$sha"
}

run_analyzer() {
  node "$TOOL_DIR/analyze.mjs" \
    -source "$1" \
    -source-commit "$FROZEN_COMMIT" \
    -node-modules "$NODE_MODULES" \
    -out "$OUT" \
    -summary "$SUMMARY"
}

cleanup() {
  rm -rf /tmp/f10-gate-wrong /tmp/f10-gate-dirty
  rm -f "$OUT" "$SUMMARY"
}
trap cleanup EXIT
cleanup

echo "== case 1: wrong HEAD =="
clone_at /tmp/f10-gate-wrong "$OTHER_COMMIT"
echo "checkout HEAD: $(git -C /tmp/f10-gate-wrong rev-parse HEAD)"
echo "declared -source-commit: $FROZEN_COMMIT"
set +e
run_analyzer /tmp/f10-gate-wrong
rc=$?
set -e
echo "analyzer exit code: $rc"
if [[ -e "$OUT" || -e "$SUMMARY" ]]; then
  echo "FAIL: artifact was written despite HEAD mismatch" >&2
  exit 1
fi
if [[ "$rc" -ne 1 ]]; then
  echo "FAIL: expected exit 1, got $rc" >&2
  exit 1
fi
echo "PASS: gate rejected HEAD mismatch (exit 1, no artifact written)"

echo "== case 2: dirty working tree =="
clone_at /tmp/f10-gate-dirty "$FROZEN_COMMIT"
echo "checkout HEAD: $(git -C /tmp/f10-gate-dirty rev-parse HEAD)"
echo '// gate-dirty-marker' >> /tmp/f10-gate-dirty/web/src/api/types.ts
set +e
run_analyzer /tmp/f10-gate-dirty
rc=$?
set -e
echo "analyzer exit code: $rc"
if [[ -e "$OUT" || -e "$SUMMARY" ]]; then
  echo "FAIL: artifact was written despite dirty tree" >&2
  exit 1
fi
if [[ "$rc" -ne 1 ]]; then
  echo "FAIL: expected exit 1, got $rc" >&2
  exit 1
fi
echo "PASS: gate rejected dirty working tree (exit 1, no artifact written)"
