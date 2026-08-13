#!/usr/bin/env bash
# ZSB-B19 deterministic generator runner.
#
# Builds zcode_docs/tools/ZSB-B19/gen (stdlib-only, standalone) and writes
# depgraph.json + depgraph.md into the artifacts directory. The generator parses
# go.mod/go.sum (read-only) and runs `go list -m -json all` with caches kept in
# temp dirs outside the repo and -mod=readonly so go.mod/go.sum are never
# modified. Only environment-independent module fields are recorded, so reruns
# are byte-identical.
#
# Usage: ./run.sh <repo-root> <artifacts-dir>
#   repo-root     repository root containing go.mod (read-only, source base f6f51dc)
#   artifacts-dir output directory (default: ../artifacts/ZSB-B19)
set -euo pipefail

REPO_ROOT="${1:-/work/xui}"
SOURCE_BASE="f6f51dc66ed19dd08b32d64231741a7752e895d3"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ARTIFACTS="${2:-$(cd "$SCRIPT_DIR/../../artifacts/ZSB-B19" && pwd)}"

BIN="$(mktemp -d)/zsb19-gen"
trap 'rm -rf "$(dirname "$BIN")"' EXIT

( cd "$SCRIPT_DIR/gen" && go build -o "$BIN" . )

"$BIN" -src "$REPO_ROOT" -out "$ARTIFACTS" -source-base "$SOURCE_BASE"

echo "wrote: $ARTIFACTS/depgraph.json, $ARTIFACTS/depgraph.md"
