#!/bin/sh
# ZSB-K04: rebuild the callable -> repository-path history artifacts
# deterministically into the worktree artifacts dir, verify JSON
# well-formedness, then run the independent verifier (which re-reads the
# inputs from the mailbox commit's git blobs, re-derives the join, and
# proves determinism by two fresh isolated builds).
# Usage: run.sh [repo_root]   (default: the repository containing this script)
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=${1:-$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)}
OUT="$REPO/zcode_docs/artifacts/ZSB-K04"
MAILBOX=eb03d87ab816e15115adffad8e271519542c1aab

python3 "$SCRIPT_DIR/build.py" --repo "$REPO" --out "$OUT"
for f in callable_path_history.json path_callables.json unmatched.json summary.json; do
  python3 -m json.tool "$OUT/$f" > /dev/null
done
python3 "$SCRIPT_DIR/verify.py" --repo "$REPO" --mailbox "$MAILBOX" --artifacts "$OUT"
sha256sum "$OUT/callable_path_history.json" "$OUT/path_callables.json" \
          "$OUT/unmatched.json" "$OUT/summary.json"
echo "run.sh: OK"
