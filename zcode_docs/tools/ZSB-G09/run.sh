#!/usr/bin/env bash
# ZSB-G09 orchestrator.
#
# 1. materialize two independent throwaway clean clones at the frozen mailbox
#    base (nothing is written into the repo worktree or its refs),
# 2. run the provenance-gated join once in each clone (the join reads the
#    five input artifacts as git blobs AT the mailbox base and verifies each
#    SHA-256 against the constants declared by Issue #512),
# 3. prove the two outputs are byte-identical,
# 4. copy one into zcode_docs/artifacts/ZSB-G09/ and print the SHA-256s.
#
# Usage:  ./run.sh [repo-root]      (default: the repo containing this tool)
# Env:    ZSB_G09_TMP  scratch dir (default: task-private $(mktemp -d),
#                                    removed on EXIT)
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT=${1:-"$(cd "$TOOL_DIR/../../.." && pwd)"}

MAILBOX_BASE=ca797b86661a501ec52a2206d69280186d3ec42c
SOURCE_BASE=64499dfa7abd49c73d9ecd6303c161071d4614cb

command -v git >/dev/null || { echo "git not found" >&2; exit 1; }
command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }
python3 -c 'import sys; sys.exit(0 if sys.version_info >= (3,8) else 1)' \
  || { echo "python3 >= 3.8 required" >&2; exit 1; }

git -C "$REPO_ROOT" cat-file -e "${MAILBOX_BASE}^{commit}" || {
  echo "mailbox base ${MAILBOX_BASE} not found in ${REPO_ROOT}" >&2; exit 1; }
git -C "$REPO_ROOT" cat-file -e "${SOURCE_BASE}^{commit}" || {
  echo "source base ${SOURCE_BASE} not found in ${REPO_ROOT}" >&2; exit 1; }

TMP=${ZSB_G09_TMP:-$(mktemp -d)}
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

for f in files.json commits.json unmatched.json summary.json; do
  cmp "$TMP/run1/$f" "$TMP/run2/$f"
done
echo ">> two runs byte-identical (cmp: empty for all four artifacts)"

DEST="$REPO_ROOT/zcode_docs/artifacts/ZSB-G09"
mkdir -p "$DEST"
for f in files.json commits.json unmatched.json summary.json; do
  cp "$TMP/run1/$f" "$DEST/$f"
done

echo ">> artifacts written:"
sha256sum "$DEST/files.json" "$DEST/commits.json" "$DEST/unmatched.json" "$DEST/summary.json"
