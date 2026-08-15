#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-F06 (Go callable signature catalog).
#
# Usage:
#   run.sh <source-checkout> <source-commit> <mailbox-commit> <out-dir>
#   run.sh <source-checkout> <source-commit> <mailbox-commit> <out-dir> --ast-reconcile
#
# Behaviour:
#   * All Go caches live OUTSIDE the repository (a temp dir, or
#     $ZSB_F06_CACHE_DIR if provided so callers may reuse a populated cache).
#   * Module dependencies for the generator (golang.org/x/tools) and for the
#     analyzed source module are downloaded once into GOMODCACHE.
#   * The generator itself runs fully OFFLINE with GOPROXY=off and -mod=readonly
#     so analysis depends only on the frozen source checkout + generator code.
#   * The generator's own provenance gate (HEAD == -source-commit, clean tree,
#     inside a work tree, and the MANDATORY -mailbox-commit exists as a commit
#     object in the repository) runs first and writes NO artifact on mismatch.
#   * With --ast-reconcile the second, independent go/parser FuncDecl count is
#     reconciled against the emitted callables.json rows AFTER generation; the
#     artifacts are still written, and reconciliation failure exits nonzero.
set -euo pipefail

if [[ "$#" -lt 4 || "$#" -gt 5 ]]; then
	echo "usage: $0 <source-checkout> <source-commit> <mailbox-commit> <out-dir> [--ast-reconcile]" >&2
	exit 2
fi

SOURCE="$1"
SOURCE_COMMIT="$2"
MAILBOX_COMMIT="$3"
OUT_DIR="$4"
AST_RECONCILE="${5:-}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

CACHE_DIR="${ZSB_F06_CACHE_DIR:-}"
OWN_CACHE=""
if [[ -z "$CACHE_DIR" ]]; then
	OWN_CACHE="$(mktemp -d -t zsb-f06-cache-XXXXXX)"
	trap 'rm -rf "$OWN_CACHE"' EXIT
	CACHE_DIR="$OWN_CACHE"
fi

export GOCACHE="$CACHE_DIR/gocache"
export GOMODCACHE="$CACHE_DIR/gomodcache"
export GOPATH="$CACHE_DIR/gopath"
mkdir -p "$GOCACHE" "$GOMODCACHE" "$GOPATH"

# 1. Populate caches (network allowed here; not during analysis).
echo "zsb-f06: downloading generator dependencies" >&2
( cd "$SCRIPT_DIR" && go mod download )

echo "zsb-f06: downloading source module dependencies" >&2
( cd "$SOURCE" && go mod download )

# 2. Run the generator offline + readonly.
export GOPROXY=off
export GOFLAGS=-mod=readonly

( cd "$SCRIPT_DIR" && go run . -source "$SOURCE" -source-commit "$SOURCE_COMMIT" -mailbox-commit "$MAILBOX_COMMIT" -out "$OUT_DIR" )

if [[ "$AST_RECONCILE" == "--ast-reconcile" ]]; then
	( cd "$SCRIPT_DIR" && go run . -mode astcount -source "$SOURCE" -source-commit "$SOURCE_COMMIT" -mailbox-commit "$MAILBOX_COMMIT" -artifacts "$OUT_DIR" )
fi
