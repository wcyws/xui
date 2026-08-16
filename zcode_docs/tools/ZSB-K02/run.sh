#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-K02 (test/helper reference -> ZSB-J01
# callable evidence neighborhood; Issue #579).
#
# Usage:
#   run.sh [<repo-checkout>] [<mailbox-commit>] [<out-dir>]
#
# Defaults regenerate the committed artifacts in this work tree and then
# re-verify them with verify.py (independent rebuild + canonical-JSON byte
# check). Everything is python3 stdlib; no Go toolchain, no network.
#
# Provenance gates (all inside build.py, which runs BEFORE any output byte
# is written; on mismatch exit 1 and NOTHING is written):
#   1. <repo-checkout> is a git work tree; the frozen source base
#      64499dfa... and the mailbox commit exist.
#   2. the three frozen input blobs at <mailbox-commit> hash to the frozen
#      pins exactly (missing/truncated/tampered => exit 1, no output). If
#      HEAD == <mailbox-commit>, the on-disk inputs must also hash to the
#      pins. Inputs parse with duplicate-object-key detection.
#   3. build.py then rebuilds both key universes from each record's own
#      fields (418 test + 145 helper J03 enclosure identities with unique
#      reference-site identities, sorted per the frozen order; the 422
#      ZSB-J01 canonical callable keys), re-derives every test-file package
#      identity from the frozen source blobs, and joins each reference to
#      its ZSB-J01 callable neighborhood by exact 7-field identity only
#      (a 4-field identity match with a disagreeing position is a hard
#      stop; non-callable kinds and missing identities stay unmatched with
#      explicit reasons; full attached+unmatched accounting).
set -euo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$SCRIPT_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-K02}"

if [[ "$#" -gt 3 ]]; then
	echo "usage: $0 [<repo-checkout>] [<mailbox-commit>] [<out-dir>]" >&2
	exit 2
fi

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$SCRIPT_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
	--out-dir "$OUT_DIR"

python3 "$SCRIPT_DIR/verify.py" --repo "$REPO" --mailbox "$MAILBOX" \
	--artifacts "$OUT_DIR"

sha256sum "$OUT_DIR/test_callable_neighborhoods.json" \
	"$OUT_DIR/helper_callable_neighborhoods.json" \
	"$OUT_DIR/unmatched.json" \
	"$OUT_DIR/summary.json"
