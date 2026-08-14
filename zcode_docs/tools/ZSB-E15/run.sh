#!/usr/bin/env bash
# ZSB-E15 orchestrator.
#
# Installs the frozen lockfile deps in an EXTERNAL temp dir, creates two
# independent clean checkouts of the frozen source commit (shared-alternate
# clones in /tmp - NOTHING is registered in or written to any repo), runs the
# provenance-gated analyzer on each, proves the two outputs are byte-identical
# and copies one to <out-dir>/routes.json.
#
# Usage:
#   ./run.sh <source-checkout> <source-commit> <out-dir>
#     <source-checkout>  frozen read-only source base (a clean git work tree
#                         whose HEAD must equal <source-commit>; used read-only
#                         via git show / ls-tree / clone)
#     <source-commit>    frozen source base commit (full or short sha)
#     <out-dir>          artifact destination directory (routes.json)
#
#   ZSB_E15_DEPS_DIR=/tmp/e15-deps (default) external deps location.
#
# Nothing is written into the repo or the read-only source checkout except the
# final committed artifact. node_modules, clones and caches live in /tmp.
set -euo pipefail

SRC=${1:-}
COMMIT=${2:-}
OUT_DIR=${3:-}

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="$TOOL_DIR/analyze.js"
ARTIFACT="$OUT_DIR/routes.json"

DEPS_DIR=${ZSB_E15_DEPS_DIR:-/tmp/e15-deps}
NODE_MODULES="$DEPS_DIR/node_modules"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }

if [[ -z "$SRC" || -z "$COMMIT" || -z "$OUT_DIR" ]]; then
  echo "usage: $0 <source-checkout> <source-commit> <out-dir>" >&2
  exit 1
fi
[[ -x "$TOOL" ]] || { echo "analyzer missing: $TOOL" >&2; exit 1; }

# pin check: the tool package.json pin, the frozen web/package-lock.json pin
# and the installed compiler must all be the exact same typescript version.
PINNED_TS=$(node -e "console.log(require('$TOOL_DIR/package.json').dependencies.typescript)")

install_deps() {
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$SRC" show "$COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$SRC" show "$COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
}

LOCK_TS=$(git -C "$SRC" show "$COMMIT:web/package-lock.json" \
  | node -e "let s='';process.stdin.on('data',d=>s+=d).on('end',()=>{console.log(JSON.parse(s).packages['node_modules/typescript'].version)})")

if [[ ! -d "$NODE_MODULES/typescript" ]] || \
   [[ "$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")" != "$LOCK_TS" ]]; then
  install_deps
fi
INSTALLED_TS=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")

if [[ "$PINNED_TS" != "$LOCK_TS" || "$INSTALLED_TS" != "$LOCK_TS" ]]; then
  echo "typescript version mismatch: pin=$PINNED_TS lock=$LOCK_TS installed=$INSTALLED_TS" >&2
  exit 1
fi
echo ">> frozen typescript: $INSTALLED_TS (pin == lock == installed)"

# sanity: the declared source base itself must be a clean work tree at COMMIT
# (the analyzer gate re-verifies every throwaway checkout independently)
actual_head=$(git -C "$SRC" rev-parse HEAD)
declared_full=$(git -C "$SRC" rev-parse "$COMMIT^{commit}")
if [[ "$actual_head" != "$declared_full" ]]; then
  echo "source checkout HEAD $actual_head != declared $declared_full" >&2
  exit 1
fi
if [[ -n "$(git -C "$SRC" status --porcelain)" ]]; then
  echo "source checkout working tree not clean" >&2
  exit 1
fi

# fresh shared-alternate clone at the frozen commit (nothing registered in any
# existing repo's git dir; objects shared read-only with the source checkout)
make_checkout() {
  local dir="$1"
  rm -rf "$dir"
  git clone --quiet --shared --no-checkout "$SRC" "$dir" 2>/dev/null
  git -C "$dir" checkout --quiet --detach "$declared_full"
  git -C "$dir" rev-parse HEAD
}

run_once() {
  local tag="$1" out="$2"
  local checkout="/tmp/e15-$tag"
  echo ">> fresh checkout $checkout at $(make_checkout "$checkout")"
  node "$TOOL" \
    -source "$checkout" \
    -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" \
    -out "$out"
  rm -rf "$checkout"
  sha256sum "$out"
}

tmp_a=$(mktemp)
tmp_b=$(mktemp)
trap 'rm -f "$tmp_a" "$tmp_b"; rm -rf /tmp/e15-runA /tmp/e15-runB' EXIT

run_once runA "$tmp_a" > /tmp/e15-runA.info
run_once runB "$tmp_b" > /tmp/e15-runB.info

sha_a=$(sha256sum "$tmp_a" | awk '{print $1}')
sha_b=$(sha256sum "$tmp_b" | awk '{print $1}')

echo "================ ZSB-E15 two-run proof ================"
echo "run1 sha256: $sha_a"
echo "run2 sha256: $sha_b"
if cmp -s "$tmp_a" "$tmp_b"; then
  echo "MATCH: byte-identical (cmp)"
  mkdir -p "$OUT_DIR"
  cp "$tmp_a" "$ARTIFACT"
  echo "artifact written: $ARTIFACT ($sha_a)"
else
  echo "MISMATCH: NOT byte-identical" >&2
  diff <(head -c 4000 "$tmp_a") <(head -c 4000 "$tmp_b") | head -40 || true
  exit 1
fi
echo "======================================================="
