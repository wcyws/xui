#!/usr/bin/env bash
# ZSB-J02 reproducer: run the frozen-input provenance-gated join and write
# type_neighborhoods.json + non_xui_references.json + unmatched.json +
# summary.json into <out-dir> (default: the repo's committed artifact
# directory).
#
# Pure python3 stdlib join over the five accepted inputs (ZSB-I02
# type_dossiers.json; ZSB-E02 nodes.json, type_to_referenced.json,
# referenced_to_type.json, non_xui_type_references.json); no Go toolchain, no
# network, no writes outside <out-dir>. Inputs are read from the pinned
# mailbox commit's git blobs, never from a mutable working tree. The E02
# producer-base/sourge-base scope relation is recomputed from the repository
# on every run. Run twice into two fresh mktemp dirs and compare sha256s to
# prove byte-identical determinism (see zcode_docs/receipts/ZSB-J02.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zsb-j02 f1bb635d31e3da06173821511014686e59c4bbea /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-J02}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/type_neighborhoods.json" "$OUT_DIR/non_xui_references.json" \
          "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
