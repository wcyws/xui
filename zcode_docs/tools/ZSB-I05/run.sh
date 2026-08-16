#!/usr/bin/env bash
# ZSB-I05 reproducer: run the frozen-input provenance-gated lineage refresh
# and write accepted_lineage_refresh.json + reverse_consumers.json +
# summary.json into <out-dir> (default: the repo's committed artifact
# directory).
#
# Pure python3 stdlib refresh over the accepted ZSB-H12 navigation bundle
# (accepted_lineage_refresh.json, reverse_consumers.json); no network, no
# writes outside <out-dir>. Inputs are read from the pinned mailbox
# commit's git blobs, never from a mutable working tree. Run twice into two
# fresh mktemp dirs and compare sha256s to prove byte-identical determinism
# (see zcode_docs/receipts/ZSB-I05.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/xui-zsb-i05 4c1132bbde7e53c1d1a878986e899f23442e7c33 /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-I05}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/refresh.py" --repo "$REPO" --mailbox-commit "$MAILBOX" --out "$OUT_DIR"

sha256sum "$OUT_DIR/accepted_lineage_refresh.json" \
          "$OUT_DIR/reverse_consumers.json" \
          "$OUT_DIR/summary.json"
