#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-J03 (Go test topology to
# production-reference navigation; Issue #568).
#
# Usage:
#   run.sh [<repo-checkout>] [<mailbox-commit>] [<out-dir>]
#
# Defaults regenerate the committed artifacts in this work tree.
#
# Provenance gate (all inside build.py, which runs BEFORE any output byte is
# written; on mismatch exit 1 and NOTHING is written):
#   1. <repo-checkout> is a git work tree.
#   2. <mailbox-commit> exists and carries all four frozen input blobs whose
#      SHA-256 match the frozen pins exactly (missing/truncated/tampered =>
#      nonzero, no output). If HEAD == <mailbox-commit>, the on-disk inputs
#      must also hash to the pins.
#   3. build.py then enforces base compatibility (earlier producer base
#      772d0bb9... is an ancestor of the frozen source base 64499df... with a
#      docs-only intervening diff; the 70-file *_test.go scope is
#      byte-identical across both bases and matches the E03/E11 scoped
#      hashes and E11 per-file hashes), independently rebuilds every
#      entrypoint/helper identity and package identity from the frozen
#      source blobs, proves the H06/E11 shared topology facts agree,
#      exhaustively position-checks every reference/site/declaration, and
#      joins each E03 reference to its producer-recorded enclosure by exact
#      identity only.
set -euo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$SCRIPT_DIR/../../.." && pwd)}"
MAILBOX="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-J03}"

if [[ "$#" -gt 3 ]]; then
	echo "usage: $0 [<repo-checkout>] [<mailbox-commit>] [<out-dir>]" >&2
	exit 2
fi

python3 "$SCRIPT_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
	--out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/test_reference_neighborhoods.json" \
	"$OUT_DIR/helper_reference_neighborhoods.json" \
	"$OUT_DIR/unmatched.json" \
	"$OUT_DIR/summary.json"
