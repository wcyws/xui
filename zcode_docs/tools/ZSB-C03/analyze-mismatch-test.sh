#!/usr/bin/env bash
# ZSB-C03 provenance mismatch-rejection proof.
#
# Creates a clean detached checkout at a DIFFERENT commit than the declared
# -source-commit, then asserts the analyzer's provenance gate refuses
# (exit code 1) and writes NO artifact.
set -euo pipefail

REPO=/work/zw/C03
FROZEN_COMMIT=7eb22808a8b23309b3a0672a36fb3e179f7bdccf
OTHER_COMMIT=2da78db4712b14041600a23247e79417f6281da1   # mailbox base (worktree HEAD)
DEPS_DIR=${ZSB_C03_DEPS_DIR:-/tmp/c03-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
TOOL="$REPO/zcode_docs/tools/ZSB-C03/analyze.js"
CHECKOUT=/tmp/c03-mismatch
OUT=/tmp/c03-mismatch-out.json

rm -f "$OUT"
git -C "$REPO" worktree remove --force "$CHECKOUT" 2>/dev/null || true
rm -rf "$CHECKOUT"
git -C "$REPO" worktree add --detach "$CHECKOUT" "$OTHER_COMMIT" >/dev/null

echo "checkout HEAD: $(git -C "$CHECKOUT" rev-parse HEAD)"
echo "declared -source-commit: $FROZEN_COMMIT"

set +e
node "$TOOL" \
  -source "$CHECKOUT" \
  -source-commit "$FROZEN_COMMIT" \
  -node-modules "$NODE_MODULES" \
  -out "$OUT"
rc=$?
set -e

echo "analyzer exit code: $rc"
if [[ -e "$OUT" ]]; then
  echo "FAIL: artifact was written despite mismatch" >&2
  git -C "$REPO" worktree remove --force "$CHECKOUT" || true
  exit 1
fi
if [[ "$rc" -ne 1 ]]; then
  echo "FAIL: expected exit 1, got $rc" >&2
  git -C "$REPO" worktree remove --force "$CHECKOUT" || true
  exit 1
fi
echo "PASS: gate rejected HEAD mismatch (exit 1, no artifact written)"

# also prove a dirty-tree rejection: mutate the checkout and re-run with the
# matching commit; the gate must refuse on non-empty `git status --porcelain`.
git -C "$REPO" worktree remove --force "$CHECKOUT" || true
rm -rf "$CHECKOUT"
git -C "$REPO" worktree add --detach "$CHECKOUT" "$FROZEN_COMMIT" >/dev/null
echo "dirty-me" >> "$CHECKOUT/web/src/main.tsx"

set +e
node "$TOOL" \
  -source "$CHECKOUT" \
  -source-commit "$FROZEN_COMMIT" \
  -node-modules "$NODE_MODULES" \
  -out "$OUT"
rc=$?
set -e
echo "dirty-tree analyzer exit code: $rc"
git -C "$REPO" worktree remove --force "$CHECKOUT" 2>/dev/null || true
rm -f "$OUT"
if [[ "$rc" -ne 1 ]]; then
  echo "FAIL: dirty tree not rejected" >&2; exit 1
fi
echo "PASS: gate rejected dirty working tree (exit 1, no artifact written)"
