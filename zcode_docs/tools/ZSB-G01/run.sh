#!/usr/bin/env bash
# ZSB-G01 reproducer: run the frozen-input provenance-gated join and write
# declarations.json + summary.json into <out-dir> (default: the repo's
# committed artifact directory).
#
# Pure python3 stdlib join over the two accepted producer bundles
# (ZSB-F13 callables.json, ZSB-F14 types.json); no Go toolchain, no network,
# no writes outside <out-dir>. Inputs are read from the pinned mailbox
# commit's git blobs, never from a mutable working tree. Run twice into two
# fresh mktemp dirs and compare sha256s to prove byte-identical determinism
# (see zcode_docs/receipts/ZSB-G01.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/G01 ca797b86661a501ec52a2206d69280186d3ec42c /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-ca797b86661a501ec52a2206d69280186d3ec42c}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-G01}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/declarations.json" "$OUT_DIR/summary.json"
