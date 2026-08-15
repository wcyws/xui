#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-F05 (Go constant + resolved-use index).
#
# Usage:
#   run.sh <source-checkout> <source-commit> <mailbox-base-commit> <out-dir>
#
# Behaviour:
#   * All Go caches live OUTSIDE the repository (a temp dir, or
#     $ZSB_F05_CACHE_DIR if provided so callers may reuse a populated cache).
#   * Module dependencies for the generator (golang.org/x/tools) and for the
#     analyzed source module are downloaded once into GOMODCACHE.
#   * The generator itself runs fully OFFLINE with GOPROXY=off and -mod=readonly
#     so analysis depends only on the frozen source checkout + generator code.
#   * The generator's own provenance gate (HEAD == -source-commit, clean tree,
#     inside a work tree) runs first and writes NO artifact on mismatch.
#   * After generation the INDEPENDENT parser-only reconciliation check runs
#     (same offline env) and must pass, otherwise run.sh exits non-zero.
set -euo pipefail

if [[ "$#" -lt 4 ]]; then
	echo "usage: $0 <source-checkout> <source-commit> <mailbox-base-commit> <out-dir>" >&2
	exit 2
fi

SOURCE="$1"
SOURCE_COMMIT="$2"
MAILBOX_BASE="$3"
OUT_DIR="$4"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

CACHE_DIR="${ZSB_F05_CACHE_DIR:-}"
OWN_CACHE=""
if [[ -z "$CACHE_DIR" ]]; then
	OWN_CACHE="$(mktemp -d -t zsb-f05-cache-XXXXXX)"
	trap 'rm -rf "$OWN_CACHE"' EXIT
	CACHE_DIR="$OWN_CACHE"
fi

export GOCACHE="$CACHE_DIR/gocache"
export GOMODCACHE="$CACHE_DIR/gomodcache"
export GOPATH="$CACHE_DIR/gopath"
mkdir -p "$GOCACHE" "$GOMODCACHE" "$GOPATH"

# 1. Populate caches (network allowed here; not during analysis).
echo "zsb-f05: downloading generator dependencies" >&2
( cd "$SCRIPT_DIR" && go mod download )

echo "zsb-f05: downloading source module dependencies" >&2
( cd "$SOURCE" && go mod download )

# 2. Run the generator + independent check offline + readonly.
export GOPROXY=off
export GOFLAGS=-mod=readonly

( cd "$SCRIPT_DIR" && go run . -source "$SOURCE" -source-commit "$SOURCE_COMMIT" -mailbox-base "$MAILBOX_BASE" -out "$OUT_DIR" )

echo "zsb-f05: running independent parser-only reconciliation check" >&2
( cd "$SCRIPT_DIR" && go run ./independent_check -source "$SOURCE" -source-commit "$SOURCE_COMMIT" -artifacts "$OUT_DIR" )
