#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-F13 (Go callable navigation bundle join).
#
# Usage:
#   run.sh <repo-checkout> <mailbox-commit> <out-dir>
#
# Provenance gate (runs BEFORE any output byte is written; on mismatch the
# script exits nonzero and writes NOTHING):
#   1. <repo-checkout> is a git work tree.
#   2. <mailbox-commit> exists and equals the frozen pin inside join.py.
#   3. If HEAD == <mailbox-commit>, the working tree must be clean.
#   4. All six frozen input artifacts are extracted from the pinned blobs of
#      <mailbox-commit> (never from a mutable working tree) and their SHA-256
#      must match the frozen pins exactly.
#   5. join.py then enforces producer-meta compatibility (it independently
#      recomputes the scoped production-Go input hash at every declared
#      source base from the frozen git object store) and every count
#      reconciliation before emitting the bundle.
set -euo pipefail
export LC_ALL=C

if [[ "$#" -ne 3 ]]; then
	echo "usage: $0 <repo-checkout> <mailbox-commit> <out-dir>" >&2
	exit 2
fi

REPO="$1"
MAILBOX="$2"
OUT_DIR="$3"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ "$(git -C "$REPO" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]]; then
	echo "zsb-f13: GATE FAIL: $REPO is not a git work tree" >&2
	exit 1
fi
if ! git -C "$REPO" rev-parse --verify --quiet "${MAILBOX}^{commit}" >/dev/null; then
	echo "zsb-f13: GATE FAIL: mailbox commit ${MAILBOX} not found" >&2
	exit 1
fi
HEAD_NOW="$(git -C "$REPO" rev-parse HEAD)"
if [[ "$HEAD_NOW" == "${MAILBOX}" ]]; then
	if [[ -n "$(git -C "$REPO" status --porcelain)" ]]; then
		echo "zsb-f13: GATE FAIL: working tree dirty at mailbox commit" >&2
		exit 1
	fi
fi

# Extract the six frozen inputs from the pinned mailbox blobs and hash-check.
TMP="$(mktemp -d -t zsb-f13-inputs-XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

check_blob() {
	local path="$1" pin="$2"
	mkdir -p "$TMP/$(dirname "$path")"
	if ! git -C "$REPO" show "${MAILBOX}:${path}" > "$TMP/$path" 2>/dev/null; then
		echo "zsb-f13: GATE FAIL: input missing at ${MAILBOX}: ${path}" >&2
		exit 1
	fi
	local got
	got="$(sha256sum "$TMP/$path" | cut -d' ' -f1)"
	if [[ "$got" != "$pin" ]]; then
		echo "zsb-f13: GATE FAIL: hash mismatch for ${path}: got ${got}, pinned ${pin}" >&2
		exit 1
	fi
}

check_blob zcode_docs/artifacts/ZSB-E01/caller_to_callee.json \
	85c614f0c1100d2de5f2f9c4cd370494aaac419c87b0c52f5b834d9ac9c88cad
check_blob zcode_docs/artifacts/ZSB-E01/callee_to_caller.json \
	c474a68be37700708844eee9b288f64c02fc62976b15a20d36bac5b7547feb49
check_blob zcode_docs/artifacts/ZSB-E01/summary.json \
	16e2f2f7459ef83454fb4527303124cb672b40d9e871aa32b8bd195cf317193d
check_blob zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json \
	0616b555116b0cb5fb2d87f8c0cccb6302c2ff88e86a71c28c4d7792d210a5a5
check_blob zcode_docs/artifacts/ZSB-E03/test_references.json \
	efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b
check_blob zcode_docs/artifacts/ZSB-C01/references.json \
	58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162

python3 "$SCRIPT_DIR/join.py" "$REPO" "$MAILBOX" "$TMP" "$OUT_DIR"
