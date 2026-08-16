#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-K03 (Go test reference to type evidence
# neighborhood; Issue #580).
#
# Usage:
#   run.sh [<repo-checkout>] [<mailbox-commit>] [<out-dir>]
#
# Defaults regenerate the committed artifacts in this work tree.
#
# Provenance gate (all inside build.py, which runs BEFORE any output byte is
# written; on mismatch exit 1 and NOTHING is written):
#   1. <repo-checkout> is a git work tree.
#   2. <mailbox-commit> exists and carries all three frozen input blobs whose
#      SHA-256 match the frozen pins exactly (missing/truncated/tampered =>
#      nonzero, no output). If HEAD == <mailbox-commit>, the on-disk inputs
#      must also hash to the pins.
#   3. build.py then recomputes base compatibility (meta source bases agree
#      at 64499df; the earlier producer base 772d0bb9... is an ancestor of
#      the frozen source base with a docs-only intervening diff), rebuilds
#      the ZSB-J02 key/count universe and both ZSB-J03 enclosure/reference
#      universes from each record's own fields, re-proves every joined type
#      declaration position, enclosure position and joined reference site
#      against the 64499df blobs, and joins each declared-type reference to
#      its ZSB-J02 type record by exact identity only.
set -euo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$SCRIPT_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-K03}"

if [[ "$#" -gt 3 ]]; then
	echo "usage: $0 [<repo-checkout>] [<mailbox-commit>] [<out-dir>]" >&2
	exit 2
fi

python3 "$SCRIPT_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
	--out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/test_type_neighborhoods.json" \
	"$OUT_DIR/helper_type_neighborhoods.json" \
	"$OUT_DIR/unmatched.json" \
	"$OUT_DIR/summary.json"
