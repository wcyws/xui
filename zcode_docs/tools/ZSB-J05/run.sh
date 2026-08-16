#!/usr/bin/env bash
# ZSB-J05 reproducer: run the frozen-input provenance-gated path-history /
# accepted-lineage neighborhood join and write path_history_lineage.json,
# commit_reverse_paths.json, artifact_consumers.json, unmatched.json and
# summary.json into <out-dir> (default: the repo's committed artifact
# directory).
#
# Pure python3 stdlib join over the accepted ZSB-I04 / ZSB-G09 / ZSB-I05
# navigation bundles; no network, no writes outside <out-dir>. Inputs are
# read from the frozen input base commit's git blobs (default
# f1bb635d31e3da06173821511014686e59c4bbea), never from a mutable working
# tree. Run twice into two fresh mktemp dirs and compare sha256s to prove
# byte-identical determinism (see zcode_docs/receipts/ZSB-J05.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<input-base-commit>] [<out-dir>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
INPUT_BASE="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-J05}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/build.py" --repo "$REPO" --input-base "$INPUT_BASE" --out "$OUT_DIR"

sha256sum "$OUT_DIR/path_history_lineage.json" \
          "$OUT_DIR/commit_reverse_paths.json" \
          "$OUT_DIR/artifact_consumers.json" \
          "$OUT_DIR/unmatched.json" \
          "$OUT_DIR/summary.json"
