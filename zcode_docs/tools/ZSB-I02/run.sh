#!/usr/bin/env bash
# ZSB-I02 reproducer: run the frozen-input provenance-gated join and write
# type_dossiers.json + unmatched.json + summary.json into <out-dir>
# (default: the repo's committed artifact directory).
#
# Pure python3 stdlib join over the four accepted producer bundles
# (ZSB-H02 construction_sites.json, ZSB-H05 interfaces.json,
# ZSB-H05 methods.json, ZSB-H10 declarations_provenance.json); no Go
# toolchain, no network, no writes outside <out-dir>. Inputs are read from
# the pinned mailbox commit's git blobs, never from a mutable working tree.
# Run twice into two fresh mktemp dirs and compare sha256s to prove
# byte-identical determinism (see zcode_docs/receipts/ZSB-I02.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/xui-zsb-i02 4c1132bbde7e53c1d1a878986e899f23442e7c33 /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-I02}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/type_dossiers.json" "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
