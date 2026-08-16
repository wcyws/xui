#!/usr/bin/env bash
# ZSB-I03 reproducer: run the frozen-input provenance-gated join and write
# web_symbol_dossier.json + unmatched.json + summary.json into <out-dir>
# (default: the repo's committed artifact directory).
#
# Pure python3 stdlib join over the four accepted producer artifacts
# (ZSB-H07 web_calls.json, ZSB-H08 web_async.json, ZSB-H09 web_props.json,
# ZSB-G07 web-navigation-bundle.json); no JS/TS toolchain, no build, no
# network, no writes outside <out-dir>. Inputs are read from the pinned
# mailbox commit's git blobs, never from a mutable working tree. Run twice
# into two fresh mktemp dirs and compare sha256s to prove byte-identical
# determinism (see zcode_docs/receipts/ZSB-I03.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/xui-zsb-i03 4c1132bbde7e53c1d1a878986e899f23442e7c33 /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-I03}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/web_symbol_dossier.json" "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
