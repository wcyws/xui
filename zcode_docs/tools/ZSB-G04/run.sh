#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-G04 (Go test lifecycle navigation join).
#
# Usage:
#   run.sh <repo-checkout> <mailbox-commit> <out-dir>
#
# Provenance gate (runs BEFORE any output byte is written; on mismatch the
# script exits nonzero and writes NOTHING):
#   1. <repo-checkout> is a git work tree.
#   2. <mailbox-commit> exists; join.py additionally pins it to the frozen
#      mailbox base ca797b86661a501ec52a2206d69280186d3ec42c.
#   3. If HEAD == <mailbox-commit>, the working tree must be clean.
#   4. Both frozen input artifacts are extracted from the pinned blobs of
#      <mailbox-commit> (never from a mutable working tree) into a private
#      mktemp -d scratch dir and their SHA-256 must match the frozen pins
#      exactly (missing / truncated / tampered => nonzero, no output).
#   5. join.py then enforces producer-meta compatibility (independently
#      recomputing the shared scoped test-Go hash at every declared source
#      base and at the batch source base from the frozen git object store),
#      every intra-artifact count reconciliation and the exact-identity
#      enclosure<->entrypoint join before emitting the four artifacts.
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
	echo "zsb-g04: GATE FAIL: $REPO is not a git work tree" >&2
	exit 1
fi
if ! git -C "$REPO" rev-parse --verify --quiet "${MAILBOX}^{commit}" >/dev/null; then
	echo "zsb-g04: GATE FAIL: mailbox commit ${MAILBOX} not found" >&2
	exit 1
fi
HEAD_NOW="$(git -C "$REPO" rev-parse HEAD)"
if [[ "$HEAD_NOW" == "${MAILBOX}" ]]; then
	if [[ -n "$(git -C "$REPO" status --porcelain)" ]]; then
		echo "zsb-g04: GATE FAIL: working tree dirty at mailbox commit" >&2
		exit 1
	fi
fi

# Extract the two frozen inputs from the pinned mailbox blobs and hash-check.
# Task-private scratch only (mktemp -d + EXIT trap); no fixed/global paths.
TMP="$(mktemp -d -t zsb-g04-inputs-XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

check_blob() {
	local path="$1" pin="$2"
	mkdir -p "$TMP/$(dirname "$path")"
	if ! git -C "$REPO" show "${MAILBOX}:${path}" > "$TMP/$path" 2>/dev/null; then
		echo "zsb-g04: GATE FAIL: input missing at ${MAILBOX}: ${path}" >&2
		exit 1
	fi
	local got
	got="$(sha256sum "$TMP/$path" | cut -d' ' -f1)"
	if [[ "$got" != "$pin" ]]; then
		echo "zsb-g04: GATE FAIL: hash mismatch for ${path}: got ${got}, pinned ${pin}" >&2
		exit 1
	fi
}

check_blob zcode_docs/artifacts/ZSB-E11/test_topology.json \
	63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59
check_blob zcode_docs/artifacts/ZSB-F09/test_lifecycle.json \
	7d610de78ebb867eb8be58635b9f987b4d8eab0d93ec52473c3fd08387da8186

python3 "$SCRIPT_DIR/join.py" "$REPO" "$MAILBOX" "$TMP" "$OUT_DIR"
