#!/usr/bin/env bash
# ZSB-C03 orchestrator: install frozen lockfile deps in an EXTERNAL dir,
# create a clean detached frozen checkout, run the provenance-gated analyzer
# twice on independent checkouts, and prove byte-identical output.
#
# Nothing is written into the repo (/work/zw/C03) except the final committed
# artifact. node_modules, checkouts and caches live in /tmp.
#
# Usage:
#   ./run.sh                         # full two-run proof + prints sha256s
#   ./run.sh install                 # (re)install external deps only
set -euo pipefail

REPO=/work/zw/C03
WORKTREE_BASE_HEAD=2da78db4712b14041600a23247e79417f6281da1
FROZEN_COMMIT=7eb22808a8b23309b3a0672a36fb3e179f7bdccf
DEPS_DIR=${ZSB_C03_DEPS_DIR:-/tmp/c03-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
TOOL="$REPO/zcode_docs/tools/ZSB-C03/analyze.js"
ARTIFACT="$REPO/zcode_docs/artifacts/ZSB-C03/consumers.json"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }

install_deps() {
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
  node -e "console.log('typescript', require('$NODE_MODULES/typescript/package.json').version)"
}

run_once() {
  local tag="$1" out="$2"
  local checkout="/tmp/c03-$tag"
  echo ">> creating clean detached frozen checkout at $FROZEN_COMMIT -> $checkout"
  rm -rf "$checkout"
  git -C "$REPO" worktree remove --force "$checkout" 2>/dev/null || true
  git -C "$REPO" worktree add --detach "$checkout" "$FROZEN_COMMIT" >/dev/null
  node "$TOOL" \
    -source "$checkout" \
    -source-commit "$FROZEN_COMMIT" \
    -node-modules "$NODE_MODULES" \
    -out "$out"
  git -C "$REPO" worktree remove --force "$checkout"
  sha256sum "$out"
}

if [[ "${1:-}" == "install" ]]; then install_deps; exit 0; fi

[[ -d "$NODE_MODULES/typescript" ]] || install_deps

# sanity: repo worktree HEAD must equal the declared mailbox base
actual_head=$(git -C "$REPO" rev-parse HEAD)
if [[ "$actual_head" != "$WORKTREE_BASE_HEAD" ]]; then
  echo "repo worktree HEAD $actual_head != expected $WORKTREE_BASE_HEAD" >&2
  exit 1
fi

tmp_a=$(mktemp)
tmp_b=$(mktemp)
trap 'rm -f "$tmp_a" "$tmp_b"' EXIT

run_once run1 "$tmp_a" > /tmp/c03-run1.info
run_once run2 "$tmp_b" > /tmp/c03-run2.info

sha_a=$(sha256sum "$tmp_a" | awk '{print $1}')
sha_b=$(sha256sum "$tmp_b" | awk '{print $1}')

echo "================ ZSB-C03 two-run proof ================"
echo "run1 sha256: $sha_a"
echo "run2 sha256: $sha_b"
if [[ "$sha_a" == "$sha_b" ]]; then
  echo "MATCH: byte-identical"
  mkdir -p "$(dirname "$ARTIFACT")"
  cp "$tmp_a" "$ARTIFACT"
  echo "artifact written: $ARTIFACT ($sha_a)"
else
  echo "MISMATCH: NOT byte-identical" >&2
  diff <(head -c 4000 "$tmp_a") <(head -c 4000 "$tmp_b") | head -40 || true
  exit 1
fi

# provenance mismatch-rejection proof: tamper the checkout HEAD and confirm
# the gate refuses (exit 1, no artifact). Done in analyze-mismatch-test.sh.
echo "======================================================="
