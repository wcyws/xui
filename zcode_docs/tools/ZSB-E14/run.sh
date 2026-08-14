#!/usr/bin/env bash
# ZSB-E14 orchestrator: React hook and dependency-array inventory.
#
# Usage:
#   ./run.sh <source-checkout> <source-commit> <out-dir>
#
#   <source-checkout>  read-only frozen checkout providing the git object
#                      store (never written to; never analyzed directly)
#   <source-commit>    declared source base (provenance gate target)
#   <out-dir>          artifact destination (hook_inventory.json,
#                      hook_calls.tsv); only these files are written
#
# What it does:
#   1. installs the frozen web lockfile deps into an EXTERNAL temp dir
#      (default /tmp/e14-deps) so typescript 5.6.3 + react types come from the
#      frozen package-lock; nothing is ever installed inside the repo or the
#      read-only source checkout;
#   2. pre-verifies <source-checkout> HEAD == <source-commit> and clean;
#   3. creates TWO independent throwaway clones (git clone --shared
#      --no-checkout + checkout --detach) at the frozen commit — the read-only
#      checkout itself is never written to or analyzed;
#   4. runs the provenance-gated analyzer once per clone;
#   5. proves both runs are byte-identical (cmp on json + tsv) before copying
#      run 1 into <out-dir>.
#
# Environment: ZSB_E14_DEPS_DIR (default /tmp/e14-deps).
set -euo pipefail

SOURCE=${1:?usage: run.sh <source-checkout> <source-commit> <out-dir>}
SOURCE_COMMIT=${2:?usage: run.sh <source-checkout> <source-commit> <out-dir>}
OUT_DIR=${3:?usage: run.sh <source-checkout> <source-commit> <out-dir>}

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
TOOL="$SCRIPT_DIR/analyze.js"
DEPS_DIR=${ZSB_E14_DEPS_DIR:-/tmp/e14-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
PINNED_TS=5.6.3

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }
command -v git  >/dev/null || { echo "git not found"  >&2; exit 1; }
[[ -f "$TOOL" ]] || { echo "analyzer not found: $TOOL" >&2; exit 1; }

install_deps() {
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$SOURCE" show "$SOURCE_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$SOURCE" show "$SOURCE_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
  local v
  v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
  [[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }
  echo ">> typescript $v (frozen lockfile) OK"
}

# --- pre-verification of the declared source base (mirror of the analyzer gate)
src_head=$(git -C "$SOURCE" rev-parse HEAD)
[[ "$src_head" == "$(git -C "$SOURCE" rev-parse "$SOURCE_COMMIT^{commit}")" ]] || {
  echo "source checkout HEAD $src_head != declared $SOURCE_COMMIT" >&2; exit 1; }
[[ -z "$(git -C "$SOURCE" status --porcelain)" ]] || {
  echo "source checkout working tree not clean" >&2; exit 1; }
echo ">> source base verified: HEAD $src_head clean"

[[ -d "$NODE_MODULES/typescript" ]] || install_deps

# --- one analysis run on a fresh throwaway clone of the frozen commit -------
# git clone --shared writes NOTHING into <source-checkout> or its git dir.
run_once() {
  local tag="$1" out_json="$2" out_tsv="$3"
  local checkout="/tmp/e14-$tag"
  rm -rf "$checkout"
  git clone --quiet --shared --no-checkout "$SOURCE" "$checkout"
  git -C "$checkout" checkout --quiet --detach "$SOURCE_COMMIT"
  node "$TOOL" \
    -source "$checkout" \
    -source-commit "$SOURCE_COMMIT" \
    -node-modules "$NODE_MODULES" \
    -out-json "$out_json" \
    -out-tsv "$out_tsv"
  rm -rf "$checkout"
}

tmp_a_json=$(mktemp); tmp_a_tsv=$(mktemp)
tmp_b_json=$(mktemp); tmp_b_tsv=$(mktemp)
trap 'rm -f "$tmp_a_json" "$tmp_a_tsv" "$tmp_b_json" "$tmp_b_tsv"' EXIT

run_once run1 "$tmp_a_json" "$tmp_a_tsv" > /tmp/e14-run1.info
run_once run2 "$tmp_b_json" "$tmp_b_tsv" > /tmp/e14-run2.info

echo "================ ZSB-E14 two-run determinism proof ================"
sha_aj=$(sha256sum "$tmp_a_json" | awk '{print $1}')
sha_bj=$(sha256sum "$tmp_b_json" | awk '{print $1}')
sha_at=$(sha256sum "$tmp_a_tsv"  | awk '{print $1}')
sha_bt=$(sha256sum "$tmp_b_tsv"  | awk '{print $1}')
echo "run1 json sha256: $sha_aj"
echo "run2 json sha256: $sha_bj"
echo "run1 tsv  sha256: $sha_at"
echo "run2 tsv  sha256: $sha_bt"

if cmp -s "$tmp_a_json" "$tmp_b_json" && cmp -s "$tmp_a_tsv" "$tmp_b_tsv"; then
  echo "MATCH: json and tsv byte-identical"
  mkdir -p "$OUT_DIR"
  cp "$tmp_a_json" "$OUT_DIR/hook_inventory.json"
  cp "$tmp_a_tsv"  "$OUT_DIR/hook_calls.tsv"
  echo "artifacts written: $OUT_DIR/hook_inventory.json ($sha_aj)"
  echo "                   $OUT_DIR/hook_calls.tsv ($sha_at)"
else
  echo "MISMATCH: outputs NOT byte-identical" >&2
  diff <(head -c 4000 "$tmp_a_json") <(head -c 4000 "$tmp_b_json") | head -40 || true
  exit 1
fi
echo "==================================================================="
