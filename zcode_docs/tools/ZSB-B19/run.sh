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
# Provenance is bound to the scanned tree: <repo-root> must be a clean git
# checkout whose HEAD is exactly the frozen source base below. The generator
# verifies HEAD and the working tree before generating anything and fails hard
# on mismatch or missing provenance, so the recorded source_base is always the
# commit that was actually scanned.
#
# Usage: ./run.sh <repo-root> <artifacts-dir>
#   repo-root     clean checkout of f6f51dc66ed19dd08b32d64231741a7752e895d3
#                 containing go.mod (read-only, verified before generation)
#   artifacts-dir output directory (default: ../artifacts/ZSB-B19)
set -euo pipefail

SOURCE_BASE="f6f51dc66ed19dd08b32d64231741a7752e895d3"

if [ $# -lt 1 ] || [ -z "${1:-}" ]; then
	echo "usage: $0 <repo-root> [artifacts-dir]" >&2
	echo "  repo-root: clean checkout of $SOURCE_BASE (HEAD verified before generation)" >&2
	exit 2
fi
REPO_ROOT="$1"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ARTIFACTS="${2:-$(cd "$SCRIPT_DIR/../../artifacts/ZSB-B19" && pwd)}"

BIN="$(mktemp -d)/zsb19-gen"
trap 'rm -rf "$(dirname "$BIN")"' EXIT

( cd "$SCRIPT_DIR/gen" && go build -o "$BIN" . )

"$BIN" -src "$REPO_ROOT" -out "$ARTIFACTS" -source-base "$SOURCE_BASE"

echo "wrote: $ARTIFACTS/depgraph.json, $ARTIFACTS/depgraph.md"
