#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-E11 (Go test and subtest topology index).
#
# Usage:
#   run.sh <source-checkout> <source-commit> <out.json> [out.tsv]
#
# Behaviour:
#   * All Go caches live OUTSIDE the repository (a temp dir, or
#     $ZSB_E11_GOMODCACHE if provided so callers may reuse a populated cache).
#   * Module dependencies for the generator (golang.org/x/tools) and for the
#     analyzed source module are downloaded once into GOMODCACHE.
#   * The generator itself runs fully OFFLINE with GOPROXY=off and -mod=readonly
#     so analysis depends only on the frozen source checkout + generator code.
#   * The generator's own provenance gate (HEAD == -source-commit, clean tree,
#     inside a work tree) runs first and writes NO artifact on mismatch.
set -euo pipefail

if [[ "$#" -lt 3 ]]; then
	echo "usage: $0 <source-checkout> <source-commit> <out.json> [out.tsv]" >&2
	exit 2
fi

SOURCE="$1"
SOURCE_COMMIT="$2"
OUT_JSON="$3"
OUT_TSV="${4:-}"

CALLER_DIR="$PWD"
# Absolutize outputs: the generator is invoked from the tool directory.
absolutize() {
	case "$1" in
	/*) printf '%s\n' "$1" ;;
	*) printf '%s/%s\n' "$CALLER_DIR" "$1" ;;
	esac
}
OUT_JSON="$(absolutize "$OUT_JSON")"
if [[ -n "$OUT_TSV" ]]; then
	OUT_TSV="$(absolutize "$OUT_TSV")"
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

CACHE_DIR="${ZSB_E11_CACHE_DIR:-}"
OWN_CACHE=""
if [[ -z "$CACHE_DIR" ]]; then
	OWN_CACHE="$(mktemp -d -t zsb-e11-cache-XXXXXX)"
	trap 'rm -rf "$OWN_CACHE"' EXIT
	CACHE_DIR="$OWN_CACHE"
fi

export GOCACHE="$CACHE_DIR/gocache"
export GOMODCACHE="$CACHE_DIR/gomodcache"
export GOPATH="$CACHE_DIR/gopath"
mkdir -p "$GOCACHE" "$GOMODCACHE" "$GOPATH"

# 1. Populate caches (network allowed here; not during analysis). Plain
#    `go mod download` fetches exactly the modules needed to build the
#    generator packages and leaves both checkouts untouched (no go.sum writes).
echo "zsb-e11: downloading generator dependencies" >&2
( cd "$SCRIPT_DIR" && go mod download )

echo "zsb-e11: downloading source module dependencies" >&2
( cd "$SOURCE" && go mod download )

# 2. Run the generator offline + readonly.
export GOPROXY=off
export GOFLAGS=-mod=readonly

args=(-source "$SOURCE" -source-commit "$SOURCE_COMMIT" -out "$OUT_JSON")
if [[ -n "$OUT_TSV" ]]; then
	args+=(-tsv "$OUT_TSV")
fi

( cd "$SCRIPT_DIR" && go run . "${args[@]}" )
