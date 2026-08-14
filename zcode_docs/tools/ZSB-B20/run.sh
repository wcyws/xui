#!/usr/bin/env bash
# ZSB-B20 deterministic generator runner.
#
# Builds zcode_docs/tools/ZSB-B20/gen (stdlib-only, standalone) and writes
# matrix.json + matrix.md into the artifacts directory.
#
# Provenance is bound to the frozen source base by the generator itself: it
# verifies that <repo-root> is a clean git work tree whose HEAD is exactly
# SOURCE_BASE BEFORE compiling, failing fast with a clear error on any
# missing/dirty/mismatched provenance (before any `go` invocation). So the
# artifact can never claim SOURCE_BASE while a different tree was scanned.
# Callers must pass a clean checkout at SOURCE_BASE; to obtain one:
#   git clone <xui-repo> <tmpdir> && git -C <tmpdir> checkout --detach f6f51dc
#
# For each package in `go list ./...` it runs `go test -run '^$'` with fresh
# temp caches outside the repo and -mod=readonly (go.mod/go.sum never
# modified). No tests execute; this is a compile-only point-in-time receipt.
# Failures are recorded raw and never gate anything.
#
# Usage: ./run.sh <repo-root> <artifacts-dir>
#   repo-root     clean git checkout at the frozen commit (read-only); required
#   artifacts-dir output directory (default: ../artifacts/ZSB-B20)
set -euo pipefail

SOURCE_BASE="f6f51dc66ed19dd08b32d64231741a7752e895d3"

REPO_ROOT="${1:-}"
if [[ -z "$REPO_ROOT" ]]; then
	echo "usage: $0 <repo-root: clean git checkout at $SOURCE_BASE> [artifacts-dir]" >&2
	exit 2
fi

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ARTIFACTS="${2:-$(cd "$SCRIPT_DIR/../../artifacts/ZSB-B20" && pwd)}"

BIN="$(mktemp -d)/zsb20-gen"
trap 'rm -rf "$(dirname "$BIN")"' EXIT

( cd "$SCRIPT_DIR/gen" && go build -o "$BIN" . )

"$BIN" -src "$REPO_ROOT" -out "$ARTIFACTS" -source-base "$SOURCE_BASE"

echo "wrote: $ARTIFACTS/matrix.json, $ARTIFACTS/matrix.md"
