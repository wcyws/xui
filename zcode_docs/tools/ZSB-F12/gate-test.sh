#!/usr/bin/env bash
# ZSB-F12 negative test: the provenance gate must reject, with exit code != 0
# and WITHOUT writing any output artifact:
#   (1) a dirty working tree at the right commit
#   (2) a clean tree at the WRONG commit (declared != HEAD)
#   (3) a missing/unknown -mailbox-base commit
#
# All scratch (deps, clone, outputs) lives in ONE task-private mktemp -d
# workdir removed on exit -- no fixed/global scratch paths. Deps default to a
# fresh `npm ci` from the frozen lockfile inside that workdir; an external
# cache may be supplied via ZSB_F12_DEPS_DIR. The clone uses
# `git clone --no-local`, which works from a plain checkout AND from a linked
# worktree.
#
# Usage: ./gate-test.sh <source-repo-containing-FROZEN_COMMIT>
set -euo pipefail

TOOL_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
FROZEN_COMMIT=147231777d3e84e2519df8f27f4166bd506cc8be
MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee
PINNED_TS=5.6.3
TOOL="$TOOL_DIR/analyze.mjs"

WORK=$(mktemp -d "${TMPDIR:-/tmp}/zsb-f12-gate.XXXXXXXX")
trap 'rm -rf "$WORK"' EXIT

[[ $# -eq 1 ]] || { echo "usage: $0 <source-repo-containing-FROZEN_COMMIT>" >&2; exit 1; }
SRC_REPO="$1"

# deps: external cache via ZSB_F12_DEPS_DIR if it holds the pinned
# typescript, else a fresh npm ci from the frozen lockfile in $WORK/deps.
if [[ -n "${ZSB_F12_DEPS_DIR:-}" && -d "$ZSB_F12_DEPS_DIR/node_modules/typescript" ]]; then
  DEPS_DIR="$ZSB_F12_DEPS_DIR"
else
  DEPS_DIR="$WORK/deps"
  echo ">> installing frozen lockfile deps into $DEPS_DIR (task-private)"
  mkdir -p "$DEPS_DIR"
  git -C "$SRC_REPO" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$SRC_REPO" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund >/dev/null )
fi
NODE_MODULES="$DEPS_DIR/node_modules"
v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
[[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }

clone="$WORK/clone"
out="$WORK/out"
mkdir -p "$out"

git clone -q --no-local "$SRC_REPO" "$clone"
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
