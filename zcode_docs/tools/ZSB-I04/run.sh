#!/usr/bin/env bash
# ZSB-I04 reproducer: run the frozen-input exact-path join and write
# repo_path_dossiers.json + reverse_indices.json into <out-dir>
# (default: the repo's committed artifact directory).
#
# Pure python3 stdlib join over the three accepted producer bundles
# (ZSB-G08 docs_navigation.json, ZSB-H10 declarations_provenance.json,
# ZSB-H11 commands_provenance.json); no Go toolchain, no npm, no network,
# no execution of any discovered command/script/bin, no writes outside
# <out-dir>. Inputs are read from the pinned mailbox commit's git blobs,
# never from a mutable working tree, and every input sha256 must equal its
# frozen pin before any output byte is written. Run twice into two fresh
# mktemp dirs and compare sha256s to prove byte-identical determinism
# (see zcode_docs/receipts/ZSB-I04.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/xui-zsb-i04 4c1132bbde7e53c1d1a878986e899f23442e7c33 /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-I04}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/repo_path_dossiers.json" "$OUT_DIR/reverse_indices.json"
