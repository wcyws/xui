#!/usr/bin/env bash
# ZSB-E14 provenance mismatch-rejection proof.
#
# Proves the analyzer's provenance gate fails closed (exit 1, NO artifact
# written) for: wrong HEAD, dirty working tree, and non-git directory.
#
# Usage: ./analyze-gate-test.sh <source-checkout> <source-commit>
set -euo pipefail

SOURCE=${1:?usage: analyze-gate-test.sh <source-checkout> <source-commit>}
SOURCE_COMMIT=${2:?usage: analyze-gate-test.sh <source-checkout> <source-commit>}

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
TOOL="$SCRIPT_DIR/analyze.js"
DEPS_DIR=${ZSB_E14_DEPS_DIR:-/tmp/e14-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

[[ -d "$NODE_MODULES/typescript" ]] || {
  echo "external deps missing; run ./run.sh first" >&2; exit 1; }

WRONG_COMMIT=$(git -C "$SOURCE" rev-parse "$SOURCE_COMMIT^")
fail=0

expect_reject() {
  local label="$1" source_dir="$2" declared="$3"
  local out="$TMP/artifact-$label.json"
  local tsv="$TMP/artifact-$label.tsv"
  local rc=0
  node "$TOOL" \
    -source "$source_dir" \
    -source-commit "$declared" \
    -node-modules "$NODE_MODULES" \
    -out-json "$out" \
    -out-tsv "$tsv" > "$TMP/stdout-$label" 2> "$TMP/stderr-$label" || rc=$?
  local wrote=no
  [[ -e "$out" || -e "$tsv" ]] && wrote=yes
  if [[ "$rc" == "1" && "$wrote" == "no" ]]; then
    echo "PASS [$label] exit=1, no artifact: $(head -1 "$TMP/stderr-$label")"
  else
    echo "FAIL [$label] exit=$rc artifact_written=$wrote" >&2
    cat "$TMP/stderr-$label" >&2 || true
    fail=1
  fi
}

# case 1: checkout at the WRONG commit (parent), declared = frozen base
C1="$TMP/wrong-head"
git clone --quiet --shared --no-checkout "$SOURCE" "$C1"
git -C "$C1" checkout --quiet --detach "$WRONG_COMMIT"
expect_reject wrong-head "$C1" "$SOURCE_COMMIT"

# case 2: right commit, DIRTY working tree
C2="$TMP/dirty"
git clone --quiet --shared --no-checkout "$SOURCE" "$C2"
git -C "$C2" checkout --quiet --detach "$SOURCE_COMMIT"
echo "// DIRTY_MARKER" >> "$C2/web/src/main.tsx"
expect_reject dirty-tree "$C2" "$SOURCE_COMMIT"

# case 3: not a git work tree at all
C3="$TMP/not-git"
mkdir -p "$C3/web/src"
expect_reject not-git "$C3" "$SOURCE_COMMIT"

exit "$fail"
