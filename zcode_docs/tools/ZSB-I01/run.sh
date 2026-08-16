#!/bin/sh
# ZSB-I01: regenerate the callable evidence dossier artifacts.
# Usage: run.sh [repo_root]   (default: the repository containing this script)
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=${1:-$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)}
OUT="$REPO/zcode_docs/artifacts/ZSB-I01"

python3 "$SCRIPT_DIR/join.py" --repo "$REPO" --out "$OUT"
sha256sum "$OUT/callable_dossiers.json" "$OUT/unmatched.json" "$OUT/summary.json"
python3 -m json.tool "$OUT/callable_dossiers.json" > /dev/null
python3 -m json.tool "$OUT/unmatched.json"         > /dev/null
python3 -m json.tool "$OUT/summary.json"           > /dev/null
echo "run.sh: OK"
