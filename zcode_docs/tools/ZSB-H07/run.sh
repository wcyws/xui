#!/usr/bin/env bash
# ZSB-H07 reproducer: run the frozen-input provenance-gated join and write
# web_calls.json + unmatched.json + summary.json into <out-dir> (default: the
# repo's committed artifact directory).
#
# Pure python3 stdlib join over the two accepted producer artifacts
# (ZSB-F10 call_graph.json, ZSB-G07 web-navigation-bundle.json); no JS/TS
# toolchain, no build, no network, no writes outside <out-dir>. Inputs are
# read from the pinned mailbox commit's git blobs, never from a mutable
# working tree. Run twice into two fresh mktemp dirs and compare sha256s to
# prove byte-identical determinism (see zcode_docs/receipts/ZSB-H07.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/ZSB-H07 bb32a11bc4c29a29c67a3d7b8e388519db60f804 /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-bb32a11bc4c29a29c67a3d7b8e388519db60f804}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-H07}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/web_calls.json" "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
