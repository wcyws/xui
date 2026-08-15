#!/usr/bin/env bash
# ZSB-F10 orchestrator: install the frozen lockfile deps in an EXTERNAL temp
# dir, create a throwaway clean checkout at the declared commit (never writing
# into the read-only source checkout), run the provenance-gated analyzer once,
# then the INDEPENDENT second-pass verifier, and write
# <out-dir>/call_graph.json + <out-dir>/summary.json.
#
# Nothing is written into the repo worktree except the final committed
# artifacts. node_modules, the throwaway checkout and caches live in /tmp.
#
# Usage:
#   ./run.sh <source-checkout> <source-commit> <out-dir>
#
# Env:
#   ZSB_F10_DEPS_DIR  external deps dir (default /tmp/f10-deps)
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ $# -ne 3 ]]; then
  echo "usage: $0 <source-checkout> <source-commit> <out-dir>" >&2
  exit 2
fi

SOURCE_CHECKOUT=$1
SOURCE_COMMIT=$2
OUT_DIR=$3

DEPS_DIR=${ZSB_F10_DEPS_DIR:-/tmp/f10-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
PINNED_TS=$(node -e "console.log(require('$TOOL_DIR/package.json').devDependencies.typescript)")

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }
command -v git  >/dev/null || { echo "git not found"  >&2; exit 1; }

install_deps() {
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$SOURCE_CHECKOUT" show "$SOURCE_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$SOURCE_CHECKOUT" show "$SOURCE_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
}

[[ -d "$NODE_MODULES/typescript" ]] || install_deps

# frozen compiler triple-check: tool pin == frozen web lock == installed
LOCK_TS=$(node -e "const l=require('$DEPS_DIR/package-lock.json');console.log(l.packages['node_modules/typescript'].version)")
INST_TS=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
if [[ "$LOCK_TS" != "$PINNED_TS" || "$INST_TS" != "$PINNED_TS" ]]; then
  echo "typescript version mismatch: pin=$PINNED_TS lock=$LOCK_TS installed=$INST_TS" >&2
  exit 1
fi

# the declared commit must exist in the source checkout's object store
git -C "$SOURCE_CHECKOUT" cat-file -e "$SOURCE_COMMIT^{commit}" || {
  echo "commit $SOURCE_COMMIT not found in $SOURCE_CHECKOUT" >&2
  exit 1
}

# throwaway clean clone at the declared commit. The read-only source checkout
# is only READ (git show / clone objects via alternates); its working tree and
# git metadata are never modified. The analyzer's own provenance gate
# independently verifies this clone (HEAD == commit, clean tree).
CLONE=$(mktemp -d /tmp/f10-frozen-XXXXXX)
trap 'rm -rf "$CLONE"' EXIT
git clone --quiet --shared --no-checkout "$SOURCE_CHECKOUT" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$SOURCE_COMMIT"

echo ">> analyzing clone $CLONE at $SOURCE_COMMIT (typescript $INST_TS)"
mkdir -p "$OUT_DIR"
node "$TOOL_DIR/analyze.mjs" \
  -source "$CLONE" \
  -source-commit "$SOURCE_COMMIT" \
  -node-modules "$NODE_MODULES" \
  -out "$OUT_DIR/call_graph.json" \
  -summary "$OUT_DIR/summary.json"

echo ">> independent second-pass verification (artifact-only)"
node "$TOOL_DIR/verify.mjs" \
  -artifact "$OUT_DIR/call_graph.json" \
  -summary "$OUT_DIR/summary.json"

sha256sum "$OUT_DIR/call_graph.json" "$OUT_DIR/summary.json"
