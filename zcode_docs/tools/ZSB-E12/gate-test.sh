#!/usr/bin/env bash
# ZSB-E12 provenance mismatch-rejection proof.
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
SOURCE_CHECKOUT=${1:-/work/zcode-wt/src-E}
FROZEN_COMMIT=${2:-772d0bb93401e62d52b9eaa272c89b810f413de6}
OTHER_COMMIT=${3:-fd5eacae5c1bae9cd1002fca32a75e4f70656ef1}   # mailbox base (different commit)
DEPS_DIR=${ZSB_E12_DEPS_DIR:-/tmp/e12-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
OUT=/tmp/e12-gate-out.json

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
    -out "$OUT"
}

cleanup() {
  rm -rf /tmp/e12-gate-wrong /tmp/e12-gate-dirty
  rm -f "$OUT"
}
trap cleanup EXIT
cleanup

echo "== case 1: wrong HEAD =="
clone_at /tmp/e12-gate-wrong "$OTHER_COMMIT"
echo "checkout HEAD: $(git -C /tmp/e12-gate-wrong rev-parse HEAD)"
echo "declared -source-commit: $FROZEN_COMMIT"
set +e
run_analyzer /tmp/e12-gate-wrong
rc=$?
set -e
echo "analyzer exit code: $rc"
if [[ -e "$OUT" ]]; then
  echo "FAIL: artifact was written despite HEAD mismatch" >&2
  exit 1
fi
if [[ "$rc" -ne 1 ]]; then
  echo "FAIL: expected exit 1, got $rc" >&2
  exit 1
fi
echo "PASS: gate rejected HEAD mismatch (exit 1, no artifact written)"

echo "== case 2: dirty working tree =="
clone_at /tmp/e12-gate-dirty "$FROZEN_COMMIT"
echo "checkout HEAD: $(git -C /tmp/e12-gate-dirty rev-parse HEAD)"
echo '// gate-dirty-marker' >> /tmp/e12-gate-dirty/web/src/api/types.ts
set +e
run_analyzer /tmp/e12-gate-dirty
rc=$?
set -e
echo "analyzer exit code: $rc"
if [[ -e "$OUT" ]]; then
  echo "FAIL: artifact was written despite dirty tree" >&2
  exit 1
fi
if [[ "$rc" -ne 1 ]]; then
  echo "FAIL: expected exit 1, got $rc" >&2
  exit 1
fi
echo "PASS: gate rejected dirty working tree (exit 1, no artifact written)"
