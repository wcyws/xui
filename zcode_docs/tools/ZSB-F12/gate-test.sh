#!/usr/bin/env bash
# ZSB-F12 negative test: the provenance gate must reject, with exit code != 0
# and WITHOUT writing any output artifact:
#   (1) a dirty working tree at the right commit
#   (2) a clean tree at the WRONG commit (declared != HEAD)
#   (3) a missing/unknown -mailbox-base commit
#
# Usage: ./gate-test.sh <source-repo-containing-FROZEN_COMMIT>
set -euo pipefail

TOOL_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
FROZEN_COMMIT=147231777d3e84e2519df8f27f4166bd506cc8be
MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee
DEPS_DIR=${ZSB_F12_DEPS_DIR:-/tmp/f12-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
TOOL="$TOOL_DIR/analyze.mjs"

[[ $# -eq 1 ]] || { echo "usage: $0 <source-repo-containing-FROZEN_COMMIT>" >&2; exit 1; }
SRC_REPO="$1"
[[ -d "$NODE_MODULES/typescript" ]] || { echo "deps missing; run ./run.sh proof first" >&2; exit 1; }

clone=$(mktemp -d /tmp/f12-gate.XXXXXX)
out=$(mktemp -d /tmp/f12-gate-out.XXXXXX)
trap 'rm -rf "$clone" "$out"' EXIT

git clone -q "$SRC_REPO" "$clone"
git -C "$clone" checkout -q --detach "$FROZEN_COMMIT"

run_tool() { # run_tool <expect-label> ; uses env DIRTY/DECLARED/MAILBOX
  set +e
  node "$TOOL" \
    -source "$clone" \
    -source-commit "$DECLARED" \
    -mailbox-base "$MAILBOX" \
    -node-modules "$NODE_MODULES" \
    -out "$out/props_index.json" \
    -out-summary "$out/summary.json" >/dev/null 2>"$out/err.txt"
  rc=$?
  set -e
  wrote=no
  [[ -f "$out/props_index.json" || -f "$out/summary.json" ]] && wrote=yes
  echo "  $1: exit=$rc wrote_artifact=$wrote msg=$(head -c 140 "$out/err.txt" | tr '\n' ' ')"
  rm -f "$out/props_index.json" "$out/summary.json" "$out/err.txt"
  if [[ $rc -eq 0 || "$wrote" == "yes" ]]; then
    echo "GATE TEST FAILED: $1 was not rejected" >&2
    exit 1
  fi
}

echo "================ ZSB-F12 gate mismatch test ================"

# (1) dirty tree at the right commit
echo dirty-note > "$clone/DIRTY"
DECLARED="$FROZEN_COMMIT"; MAILBOX="$MAILBOX_BASE"
run_tool "dirty-tree"
git -C "$clone" checkout -q -- DIRTY 2>/dev/null || rm -f "$clone/DIRTY"

# (2) clean tree, wrong declared commit (HEAD is FROZEN, declared is parent)
PARENT=$(git -C "$clone" rev-parse "$FROZEN_COMMIT^")
DECLARED="$PARENT"; MAILBOX="$MAILBOX_BASE"
run_tool "wrong-declared-commit"

# (3) unknown mailbox base
DECLARED="$FROZEN_COMMIT"; MAILBOX="0000000000000000000000000000000000000000"
run_tool "unknown-mailbox-base"

echo "all gate rejections OK (nonzero exit, no artifact written)"
echo "============================================================"
