#!/bin/sh
# ZSB-J01: regenerate the callable neighborhood artifacts deterministically.
# Builds into the worktree artifacts dir and verifies JSON well-formedness.
# Usage: run.sh [repo_root]   (default: the repository containing this script)
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=${1:-$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)}
OUT="$REPO/zcode_docs/artifacts/ZSB-J01"

python3 "$SCRIPT_DIR/build.py" --repo "$REPO" --out "$OUT"
sha256sum "$OUT/callable_neighborhoods.json" "$OUT/unmatched.json" "$OUT/summary.json"
python3 -m json.tool "$OUT/callable_neighborhoods.json" > /dev/null
python3 -m json.tool "$OUT/unmatched.json"         > /dev/null
python3 -m json.tool "$OUT/summary.json"           > /dev/null
echo "run.sh: OK"
