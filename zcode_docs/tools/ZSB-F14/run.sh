#!/usr/bin/env bash
# ZSB-F14 reproducer: run the frozen-input provenance-gated join and write
# types.json + summary.json into <out-dir> (default: the repo's committed
# artifact directory).
#
# Pure python3 stdlib join over the four accepted producer artifacts
# (ZSB-E02, ZSB-E04, ZSB-E05, ZSB-C02); no Go toolchain, no network, no
# writes outside <out-dir>. Run twice and compare sha256s to prove
# byte-identical determinism (see zcode_docs/receipts/ZSB-F14.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/F14 /tmp/f14-run1
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
OUT_DIR="${2:-$REPO/zcode_docs/artifacts/ZSB-F14}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/types.json" "$OUT_DIR/summary.json"
