#!/usr/bin/env bash
# ZSB-F03 orchestrator.
#
# 1. materialize two independent throwaway clean clones at the frozen mailbox
#    base (nothing is written into the repo worktree or its refs),
# 2. run the provenance-gated join once in each clone (the join reads the
#    input artifacts as git blobs AT the mailbox base and independently
#    recomputes the scoped production Go input hash at the frozen source base),
# 3. prove the two outputs are byte-identical,
# 4. copy one into zcode_docs/artifacts/ZSB-F03/ and print the SHA-256s.
#
# Usage:  ./run.sh [repo-root]
# Env:    ZSB_F03_TMP  scratch dir (default $(mktemp -d))
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT=${1:-"$(cd "$TOOL_DIR/../../.." && pwd)"}

MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee
SOURCE_BASE=147231777d3e84e2519df8f27f4166bd506cc8be

command -v git >/dev/null || { echo "git not found" >&2; exit 1; }
command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }
python3 -c 'import sys; sys.exit(0 if sys.version_info >= (3,8) else 1)' \
  || { echo "python3 >= 3.8 required" >&2; exit 1; }

git -C "$REPO_ROOT" cat-file -e "${MAILBOX_BASE}^{commit}" || {
  echo "mailbox base ${MAILBOX_BASE} not found in ${REPO_ROOT}" >&2; exit 1; }
git -C "$REPO_ROOT" cat-file -e "${SOURCE_BASE}^{commit}" || {
  echo "source base ${SOURCE_BASE} not found in ${REPO_ROOT}" >&2; exit 1; }

TMP=${ZSB_F03_TMP:-$(mktemp -d)}
cleanup() { rm -rf "$TMP"; }
trap cleanup EXIT

clone_at() {
  local dir=$1
  rm -rf "$dir"
  git clone --quiet --shared --no-checkout "$REPO_ROOT" "$dir"
  git -C "$dir" checkout --quiet --detach "$MAILBOX_BASE"
}

echo ">> clone A at mailbox base ${MAILBOX_BASE:0:8}"
clone_at "$TMP/cloneA"
echo ">> clone B at mailbox base ${MAILBOX_BASE:0:8}"
clone_at "$TMP/cloneB"

echo ">> join run 1 (clone A)"
python3 "$TOOL_DIR/join.py" \
  -source "$TMP/cloneA" \
  -mailbox-base "$MAILBOX_BASE" \
  -source-base "$SOURCE_BASE" \
  -out "$TMP/run1"

echo ">> join run 2 (clone B)"
python3 "$TOOL_DIR/join.py" \
  -source "$TMP/cloneB" \
  -mailbox-base "$MAILBOX_BASE" \
  -source-base "$SOURCE_BASE" \
  -out "$TMP/run2"

cmp "$TMP/run1/interfaces.json" "$TMP/run2/interfaces.json"
cmp "$TMP/run1/summary.json" "$TMP/run2/summary.json"
echo ">> two runs byte-identical (cmp: empty)"

DEST="$REPO_ROOT/zcode_docs/artifacts/ZSB-F03"
mkdir -p "$DEST"
cp "$TMP/run1/interfaces.json" "$DEST/interfaces.json"
cp "$TMP/run1/summary.json" "$DEST/summary.json"

echo ">> artifacts written:"
sha256sum "$DEST/interfaces.json" "$DEST/summary.json"
