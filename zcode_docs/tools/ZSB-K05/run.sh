#!/usr/bin/env bash
# ZSB-K05 reproducer: run the frozen-input pinned join and write
# type_path_history.json + path_types.json + unmatched.json + summary.json
# into <out-dir> (default: the repo's committed artifact directory).
#
# Pure python3 stdlib join over the two accepted inputs (ZSB-J02
# type_neighborhoods.json; ZSB-J05 path_history_lineage.json); no Go
# toolchain, no network, no writes outside <out-dir>. Inputs are pinned by
# sha256 in build.py; any mismatch exits 1 with no output. Run twice into
# two fresh mktemp dirs and compare sha256s to prove byte-identical
# determinism (see zcode_docs/receipts/ZSB-K05.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<out-dir>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
OUT_DIR="${2:-$REPO/zcode_docs/artifacts/ZSB-K05}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/build.py" --repo "$REPO" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/type_path_history.json" "$OUT_DIR/path_types.json" \
          "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
python3 -m json.tool "$OUT_DIR/type_path_history.json" > /dev/null
python3 -m json.tool "$OUT_DIR/path_types.json"          > /dev/null
python3 -m json.tool "$OUT_DIR/unmatched.json"           > /dev/null
python3 -m json.tool "$OUT_DIR/summary.json"             > /dev/null
echo "run.sh: OK"
