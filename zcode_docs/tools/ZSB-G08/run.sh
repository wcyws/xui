#!/usr/bin/env bash
# ZSB-G08 reproducer: run the frozen-input provenance-gated join and write
# docs_navigation.json + unresolved.json + summary.json into <out-dir>
# (default: the repo's committed artifact directory).
#
# Pure python3 stdlib join over the seventeen accepted producer artifacts
# (ZSB-A06/A07/B29/B31/B32/B33/B34/B35/F02); no network, no writes outside
# <out-dir>. Inputs are read from the pinned mailbox commit's git blobs,
# never from a mutable working tree. Run twice into two fresh mktemp dirs
# and compare sha256s to prove byte-identical determinism (see
# zcode_docs/receipts/ZSB-G08.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/ZSB-G08 ca797b86661a501ec52a2206d69280186d3ec42c /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-ca797b86661a501ec52a2206d69280186d3ec42c}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-G08}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" \
  --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/docs_navigation.json" "$OUT_DIR/unresolved.json" \
  "$OUT_DIR/summary.json"
