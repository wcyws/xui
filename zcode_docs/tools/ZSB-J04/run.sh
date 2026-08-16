#!/usr/bin/env bash
# ZSB-J04 reproducer: run the frozen-input provenance-gated join and write
# route_symbol_neighborhoods.json + navigation_sites.json + unmatched.json +
# summary.json into <out-dir> (default: the repo's committed artifact
# directory).
#
# Pure python3 stdlib join over the two accepted producer artifacts
# (ZSB-I03 web_symbol_dossier.json, ZSB-E15 routes.json); no JS/TS toolchain,
# no build, no network, no writes outside <out-dir>. Inputs are read from the
# pinned mailbox commit's git blobs, never from a mutable working tree. The
# earlier-producer-base ancestry / docs-only diff / web byte-scope facts are
# recomputed from the git object store on every run. Run twice into two fresh
# mktemp dirs and compare sha256s to prove byte-identical determinism (see
# zcode_docs/receipts/ZSB-J04.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zsb-j04 f1bb635d31e3da06173821511014686e59c4bbea /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-J04}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/route_symbol_neighborhoods.json" \
          "$OUT_DIR/navigation_sites.json" \
          "$OUT_DIR/unmatched.json" \
          "$OUT_DIR/summary.json"
