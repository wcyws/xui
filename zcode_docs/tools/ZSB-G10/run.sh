#!/usr/bin/env bash
# ZSB-G10 reproducer: run the frozen-input provenance-gated navigator and
# write commands.json + scripts.json + unmatched.json + summary.json into
# <out-dir> (default: the repo's committed artifact directory).
#
# Pure python3 stdlib navigation over the six accepted producer artifacts
# (ZSB-B03 x2, ZSB-B17, ZSB-B25 x2, ZSB-R05); no node/npm/go toolchain, no
# network, no discovered command is ever executed, no writes outside
# <out-dir>. Run twice and compare sha256s to prove byte-identical
# determinism (see zcode_docs/receipts/ZSB-G10.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/G10 /tmp/g10-run1
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
OUT_DIR="${2:-$REPO/zcode_docs/artifacts/ZSB-G10}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/generate.py" --repo "$REPO" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/commands.json" "$OUT_DIR/scripts.json" \
          "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
