#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-G02 (Go constant navigation bundle join).
#
# Usage:
#   run.sh <repo-checkout> <mailbox-commit> <out-dir>
#
# Provenance gate (runs BEFORE any output byte is written; on mismatch the
# script exits nonzero and writes NOTHING):
#   1. <repo-checkout> is a git work tree.
#   2. <mailbox-commit> exists and equals the frozen pin inside join.py
#      (ca797b86661a501ec52a2206d69280186d3ec42c).
#   3. If HEAD == <mailbox-commit>, the working tree must be clean.
#   4. All four frozen input artifacts are extracted from the pinned blobs of
#      <mailbox-commit> (never from a mutable working tree) and their SHA-256
#      must match the frozen pins exactly.
#   5. join.py then enforces cross-producer scope compatibility (it
#      independently recomputes the scoped production-Go hash at every
#      declared source base and at the batch source base from the frozen git
#      object store), every internal count reconciliation, the bidirectional
#      use-site reconciliation and the frozen-source position checks before
#      emitting the bundle.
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
	echo "zsb-g02: GATE FAIL: $REPO is not a git work tree" >&2
	exit 1
fi
if ! git -C "$REPO" rev-parse --verify --quiet "${MAILBOX}^{commit}" >/dev/null; then
	echo "zsb-g02: GATE FAIL: mailbox commit ${MAILBOX} not found" >&2
	exit 1
fi
HEAD_NOW="$(git -C "$REPO" rev-parse HEAD)"
if [[ "$HEAD_NOW" == "${MAILBOX}" ]]; then
	if [[ -n "$(git -C "$REPO" status --porcelain)" ]]; then
		echo "zsb-g02: GATE FAIL: working tree dirty at mailbox commit" >&2
		exit 1
	fi
fi

# Extract the four frozen inputs from the pinned mailbox blobs and hash-check
# into a task-private scratch directory (removed on exit).
TMP="$(mktemp -d -t zsb-g02-inputs-XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

check_blob() {
	local path="$1" pin="$2"
	mkdir -p "$TMP/$(dirname "$path")"
	if ! git -C "$REPO" show "${MAILBOX}:${path}" > "$TMP/$path" 2>/dev/null; then
		echo "zsb-g02: GATE FAIL: input missing at ${MAILBOX}: ${path}" >&2
		exit 1
	fi
	local got
	got="$(sha256sum "$TMP/$path" | cut -d' ' -f1)"
	if [[ "$got" != "$pin" ]]; then
		echo "zsb-g02: GATE FAIL: hash mismatch for ${path}: got ${got}, pinned ${pin}" >&2
		exit 1
	fi
}

check_blob zcode_docs/artifacts/ZSB-F05/constants.json \
	3365bea69a51b38561cbb1717c1f2fbff5bce043fa4f511746d4b9b3c1fb6071
check_blob zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json \
	6105022d96e03c086c39bc4e64e03f1b67d2a0405fb8dc7de4f9f4509f4db66f
check_blob zcode_docs/artifacts/ZSB-F13/callables.json \
	0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4
check_blob zcode_docs/artifacts/ZSB-F14/types.json \
	7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2

python3 "$SCRIPT_DIR/join.py" "$REPO" "$MAILBOX" "$TMP" "$OUT_DIR"

sha256sum "$OUT_DIR/constants.json" "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
