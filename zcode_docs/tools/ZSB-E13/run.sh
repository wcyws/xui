#!/usr/bin/env bash
# ZSB-E13 orchestrator.
#
# Nothing is written into the repo (/work/zcode-wt/E13) except the final
# committed artifact. node_modules, clones and caches live in /tmp.
#
# Usage:
#   ./run.sh <source-checkout> <source-commit> <out-dir>
#       Single-run mode: run the provenance-gated analyzer once on the given
#       checkout/commit and write <out-dir>/jsx-consumer-graph.json.
#
#   ./run.sh
#       Proof mode: ensure external deps (npm ci from the FROZEN lockfile),
#       analyze two independent fresh clones of the frozen source base, prove
#       the two outputs byte-identical, then copy one run to
#       zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json.
set -euo pipefail

REPO=/work/zcode-wt/E13
WORKTREE_BASE_HEAD=fd5eacae5c1bae9cd1002fca32a75e4f70656ef1
FROZEN_COMMIT=772d0bb93401e62d52b9eaa272c89b810f413de6
DEFAULT_SOURCE=${ZSB_E13_SOURCE:-/work/zcode-wt/src-E}
DEPS_DIR=${ZSB_E13_DEPS_DIR:-/tmp/e13-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
PINNED_TS=5.6.3
TOOL="$REPO/zcode_docs/tools/ZSB-E13/analyze.js"
ARTIFACT="$REPO/zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }

install_deps() {
  local from="${1:-$DEFAULT_SOURCE}"
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external; source objects: $from)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$from" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$from" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
  local v
  v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
  [[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }
  echo "typescript $v (pinned by frozen web/package-lock.json)"
}

ensure_deps() {
  if [[ ! -d "$NODE_MODULES/typescript" ]]; then
    install_deps "$1"
  else
    local v
    v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
    [[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }
  fi
}

fresh_clone() { # fresh_clone <dir> <commit>
  local dir="$1" commit="$2"
  rm -rf "$dir"
  git clone -q "$DEFAULT_SOURCE" "$dir"
  git -C "$dir" checkout -q --detach "$commit"
  git -C "$dir" rev-parse HEAD >/dev/null
}

run_once() { # run_once <clone-dir> <commit> <out-dir>
  node "$TOOL" \
    -source "$1" \
    -source-commit "$2" \
    -node-modules "$NODE_MODULES" \
    -out "$3/jsx-consumer-graph.json" >/dev/null
  sha256sum "$3/jsx-consumer-graph.json"
}

# ---------------------------------------------------------------- single run
if [[ $# -ge 3 ]]; then
  SRC="$1"; COMMIT="$2"; OUTDIR="$3"
  ensure_deps "$SRC"
  mkdir -p "$OUTDIR"
  run_once "$SRC" "$COMMIT" "$OUTDIR"
  exit 0
fi

# -------------------------------------------------------------- proof mode
[[ $# -eq 0 ]] || { echo "usage: $0 [<source-checkout> <source-commit> <out-dir>]" >&2; exit 1; }

# sanity: repo worktree HEAD must equal the declared mailbox base
actual_head=$(git -C "$REPO" rev-parse HEAD)
if [[ "$actual_head" != "$WORKTREE_BASE_HEAD" ]]; then
  echo "repo worktree HEAD $actual_head != expected $WORKTREE_BASE_HEAD" >&2
  exit 1
fi

ensure_deps

out_a=$(mktemp -d) ; out_b=$(mktemp -d)
trap 'rm -rf "$out_a" "$out_b" /tmp/e13-runA /tmp/e13-runB' EXIT

echo ">> fresh clone A at $FROZEN_COMMIT"
fresh_clone /tmp/e13-runA "$FROZEN_COMMIT"
echo ">> fresh clone B at $FROZEN_COMMIT"
fresh_clone /tmp/e13-runB "$FROZEN_COMMIT"

echo ">> run A"
sha_a=$(run_once /tmp/e13-runA "$FROZEN_COMMIT" "$out_a" | awk '{print $1}')
echo ">> run B"
sha_b=$(run_once /tmp/e13-runB "$FROZEN_COMMIT" "$out_b" | awk '{print $1}')

echo "================ ZSB-E13 two-run proof ================"
echo "run1 sha256: $sha_a"
echo "run2 sha256: $sha_b"
if cmp -s "$out_a/jsx-consumer-graph.json" "$out_b/jsx-consumer-graph.json"; then
  echo "MATCH: byte-identical (cmp)"
  mkdir -p "$(dirname "$ARTIFACT")"
  cp "$out_a/jsx-consumer-graph.json" "$ARTIFACT"
  echo "artifact written: $ARTIFACT ($sha_a)"
else
  echo "MISMATCH: NOT byte-identical" >&2
  cmp "$out_a/jsx-consumer-graph.json" "$out_b/jsx-consumer-graph.json" | head -5 || true
  exit 1
fi
echo "======================================================="
