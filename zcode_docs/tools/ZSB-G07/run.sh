#!/usr/bin/env bash
# ZSB-G07 reproducer: run the frozen-input provenance-gated join and write
# web-navigation-bundle.json, web-navigation-bundle.tsv and summary.json
# into <out-dir> (default: the repo's committed artifact directory).
#
# Pure python3-stdlib join over the nine accepted Web-side producer
# artifacts (ZSB-B21, ZSB-B22, ZSB-B23, ZSB-C03, ZSB-E12, ZSB-E13, ZSB-E14,
# ZSB-E15, ZSB-E16); no node_modules, no TypeScript compiler, no network,
# no writes outside <out-dir>. Inputs are read from the pinned mailbox
# commit's git blobs (never from a mutable working tree), so the tool
# re-runs byte-identically even after this task's commit lands on top of
# the mailbox base. Run twice in two fresh scratch directories and compare
# sha256s to prove byte-identical determinism (see
# zcode_docs/receipts/ZSB-G07.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/G07 "$(mktemp -d)"
set -euo pipefail
export LC_ALL=C

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
OUT_DIR="${2:-$REPO/zcode_docs/artifacts/ZSB-G07}"

command -v python3 >/dev/null || { echo "zsb-g07: python3 not found" >&2; exit 1; }
command -v git >/dev/null || { echo "zsb-g07: git not found" >&2; exit 1; }

python3 "$TOOL_DIR/build.py" --repo "$REPO" --out-dir "$OUT_DIR"
