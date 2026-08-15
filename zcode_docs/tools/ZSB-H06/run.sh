#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-H06 (Go test-to-callable navigation join).
#
# Usage:
#   run.sh [<repo-checkout>] [<mailbox-commit>] [<out-dir>]
#
# Defaults regenerate the committed artifacts in this work tree.
#
# Provenance gate (runs BEFORE any output byte is written; on mismatch the
# script exits nonzero and writes NOTHING):
#   1. <repo-checkout> is a git work tree.
#   2. <mailbox-commit> exists; join.py additionally pins it to the frozen
#      mailbox base bb32a11bc4c29a29c67a3d7b8e388519db60f804.
#   3. If HEAD == <mailbox-commit>, every frozen input on disk must hash to
#      its pin (refuses uncommitted tampering of a plain checkout at the
#      mailbox base; task files added on top of the mailbox base are not
#      inputs and do not affect this check).
#   4. All three frozen input artifacts are extracted from the pinned blobs
#      of <mailbox-commit> (never from a mutable working tree) into a private
#      mktemp -d scratch dir and their SHA-256 must match the frozen pins
#      exactly (missing / truncated / tampered => nonzero, no output).
#   5. join.py then enforces source-base compatibility (recomputing the
#      scoped *_test.go hash at every declared producer base and at the
#      frozen source base, plus the earlier-F-base ancestor/diff cross-base
#      fact), every intra-artifact reconciliation and the exact-identity
#      forward/reverse join before emitting the four artifacts.
set -euo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$SCRIPT_DIR/../../.." && pwd)}"
MAILBOX="${2:-bb32a11bc4c29a29c67a3d7b8e388519db60f804}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-H06}"

if [[ "$#" -gt 3 ]]; then
	echo "usage: $0 [<repo-checkout>] [<mailbox-commit>] [<out-dir>]" >&2
	exit 2
fi

if [[ "$(git -C "$REPO" rev-parse --is-inside-work-tree 2>/dev/null)" != "true" ]]; then
	echo "zsb-h06: GATE FAIL: $REPO is not a git work tree" >&2
	exit 1
fi
if ! git -C "$REPO" rev-parse --verify --quiet "${MAILBOX}^{commit}" >/dev/null; then
	echo "zsb-h06: GATE FAIL: mailbox commit ${MAILBOX} not found" >&2
	exit 1
fi
HEAD_NOW="$(git -C "$REPO" rev-parse HEAD)"
if [[ "$HEAD_NOW" == "${MAILBOX}" ]]; then
	for pair in \
		"zcode_docs/artifacts/ZSB-G04/tests.json aa2fc0ef63b4f64b46a2b7b0ed5c6dc323cb007930111198c08c00d5747eb2fc" \
		"zcode_docs/artifacts/ZSB-G04/helpers.json eef96c3eeecc009b3b47af62fe3667c3a6f8ff94bb7aca9fe2cd10f052532a7a" \
		"zcode_docs/artifacts/ZSB-G01/declarations.json 68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2"; do
		set -- $pair
		path="$1"; pin="$2"
		if [[ -f "$REPO/$path" ]]; then
			got="$(sha256sum "$REPO/$path" | cut -d' ' -f1)"
			if [[ "$got" != "$pin" ]]; then
				echo "zsb-h06: GATE FAIL: working-tree input $path hashes to $got, pinned $pin" >&2
				exit 1
			fi
		else
			echo "zsb-h06: GATE FAIL: working tree at mailbox commit is missing input $path" >&2
			exit 1
		fi
	done
fi

# Extract the three frozen inputs from the pinned mailbox blobs and
# hash-check. Task-private scratch only (mktemp -d + EXIT trap).
TMP="$(mktemp -d -t zsb-h06-inputs-XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

check_blob() {
	local path="$1" pin="$2"
	mkdir -p "$TMP/$(dirname "$path")"
	if ! git -C "$REPO" show "${MAILBOX}:${path}" > "$TMP/$path" 2>/dev/null; then
		echo "zsb-h06: GATE FAIL: input missing at ${MAILBOX}: ${path}" >&2
		exit 1
	fi
	local got
	got="$(sha256sum "$TMP/$path" | cut -d' ' -f1)"
	if [[ "$got" != "$pin" ]]; then
		echo "zsb-h06: GATE FAIL: hash mismatch for ${path}: got ${got}, pinned ${pin}" >&2
		exit 1
	fi
}

check_blob zcode_docs/artifacts/ZSB-G04/tests.json \
	aa2fc0ef63b4f64b46a2b7b0ed5c6dc323cb007930111198c08c00d5747eb2fc
check_blob zcode_docs/artifacts/ZSB-G04/helpers.json \
	eef96c3eeecc009b3b47af62fe3667c3a6f8ff94bb7aca9fe2cd10f052532a7a
check_blob zcode_docs/artifacts/ZSB-G01/declarations.json \
	68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2

python3 "$SCRIPT_DIR/join.py" "$REPO" "$MAILBOX" "$TMP" "$OUT_DIR"

sha256sum "$OUT_DIR/tests.json" "$OUT_DIR/helpers.json" \
	"$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"
