#!/usr/bin/env bash
# ZSB-B17 deterministic generator runner.
#
# Builds zcode_docs/tools/ZSB-B17/gen (stdlib-only, standalone) and writes
# index.json + index.md into the artifacts directory. The generator parses
# cmd/xnode read-only (via go/ast) and records command/alias/flag/default/help/
# version literals with repo-relative file:line anchors. Output is
# deterministic: sorted, no timestamps, no absolute paths, no environment data.
# Two runs from any cwd produce byte-identical files.
#
# Usage: ./run.sh <repo-root> <artifacts-dir>
#   repo-root     repository root containing cmd/xnode (read-only, source base f6f51dc)
#   artifacts-dir output directory (default: ../artifacts/ZSB-B17)
set -euo pipefail

REPO_ROOT="${1:-/work/xui}"
SOURCE_BASE="f6f51dc66ed19dd08b32d64231741a7752e895d3"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ARTIFACTS="${2:-$(cd "$SCRIPT_DIR/../../artifacts/ZSB-B17" && pwd)}"

BIN="$(mktemp -d)/zsb17-gen"
trap 'rm -rf "$(dirname "$BIN")"' EXIT

# Build the generator from its own (worktree) directory; it imports only stdlib.
( cd "$SCRIPT_DIR/gen" && go build -o "$BIN" . )

"$BIN" \
  -src "$REPO_ROOT/cmd/xnode" \
  -repo-root "$REPO_ROOT" \
  -out "$ARTIFACTS" \
  -source-base "$SOURCE_BASE"

echo "wrote: $ARTIFACTS/index.json, $ARTIFACTS/index.md"
