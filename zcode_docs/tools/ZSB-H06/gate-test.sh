#!/usr/bin/env bash
# ZSB-H06 provenance mismatch-rejection proof (Issue #530 stop conditions).
#
# Every case must end with a NONZERO exit and ZERO artifact files written.
#
#   Case 1 (wrong mailbox pin): join.py invoked with a valid but different
#     commit as the mailbox base must be refused (!= frozen pin).
#   Case 2 (missing input): run.sh with a mailbox commit that does not carry
#     the frozen input artifacts must be refused (input missing).
#   Case 3 (tampered input): an extracted input whose bytes were modified
#     must be refused by the hash gate before any parsing or joining.
#   Case 4 (not a work tree): a non-git directory must be refused.
#   Case 5 (tampered input on disk at the mailbox commit): a throwaway clone
#     checked out exactly at the frozen mailbox base with one frozen input
#     byte-modified (uncommitted) must be refused (the gate verifies the
#     on-disk bytes, not just blob availability).
#
# All scratch lives in a private mktemp -d removed on EXIT; nothing is
# written into the real worktree.
#
# Usage:
#   ./gate-test.sh [<repo-checkout>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="bb32a11bc4c29a29c67a3d7b8e388519db60f804"
SOURCE_BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"

SCRATCH="$(mktemp -d -t zsb-h06-gatetest-XXXXXX)"
cleanup() { rm -rf "$SCRATCH"; }
trap cleanup EXIT

fail_proof() {
	echo "FAIL: $1" >&2
	exit 1
}

expect_refusal() {
	local desc="$1"; shift
	local outroot="$1"; shift
	set +e
	"$@" >/dev/null 2>"$SCRATCH/stderr.txt"
	local rc=$?
	set -e
	echo "  exit code: $rc"
	echo "  stderr: $(tail -n 1 "$SCRATCH/stderr.txt")"
	[[ "$rc" -ne 0 ]] || fail_proof "$desc: expected nonzero exit, got 0"
	local n
	n="$(find "$outroot" -type f 2>/dev/null | wc -l || true)"
	[[ "$n" -eq 0 ]] || fail_proof "$desc: $n file(s) written despite gate failure"
	echo "PASS: $desc (nonzero exit, no artifact written)"
}

echo "== case 1: wrong mailbox pin (valid commit, != frozen pin) =="
echo "  join.py mailbox arg: $SOURCE_BASE (source base, not the mailbox pin)"
mkdir -p "$SCRATCH/outdirs/a"
expect_refusal "wrong mailbox pin" "$SCRATCH/outdirs/a" \
	python3 "$TOOL_DIR/join.py" "$REPO" "$SOURCE_BASE" "$SCRATCH/nothing" \
	"$SCRATCH/outdirs/a"

echo "== case 2: missing input at the requested mailbox commit =="
# The frozen source base predates the frozen artifacts and cannot provide
# the pinned blobs.
git -C "$REPO" rev-parse --verify --quiet "${SOURCE_BASE}^{commit}" >/dev/null
mkdir -p "$SCRATCH/outdirs/b"
expect_refusal "missing input blobs" "$SCRATCH/outdirs/b" \
	"$TOOL_DIR/run.sh" "$REPO" "$SOURCE_BASE" "$SCRATCH/outdirs/b"

echo "== case 3: tampered input (hash mismatch) =="
mkdir -p "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-G04" \
	"$SCRATCH/tampered/zcode_docs/artifacts/ZSB-G01"
git -C "$REPO" show "${MAILBOX}:zcode_docs/artifacts/ZSB-G04/tests.json" \
	> "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-G04/tests.json"
git -C "$REPO" show "${MAILBOX}:zcode_docs/artifacts/ZSB-G04/helpers.json" \
	> "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-G04/helpers.json"
git -C "$REPO" show "${MAILBOX}:zcode_docs/artifacts/ZSB-G01/declarations.json" \
	> "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-G01/declarations.json"
# Flip one byte deep inside the tests artifact (still parses as JSON shape;
# the hash gate must fire before any parsing or joining happens).
python3 - "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-G04/tests.json" <<'PY'
import sys
p = sys.argv[1]
data = bytearray(open(p, "rb").read())
data[-4] = data[-4] ^ 0x01
open(p, "wb").write(bytes(data))
PY
mkdir -p "$SCRATCH/outdirs/c"
expect_refusal "tampered input hash" "$SCRATCH/outdirs/c" \
	python3 "$TOOL_DIR/join.py" "$REPO" "$MAILBOX" "$SCRATCH/tampered" \
	"$SCRATCH/outdirs/c"

echo "== case 4: not a git work tree =="
mkdir -p "$SCRATCH/notgit" "$SCRATCH/outdirs/d"
expect_refusal "not a work tree" "$SCRATCH/outdirs/d" \
	"$TOOL_DIR/run.sh" "$SCRATCH/notgit" "$MAILBOX" "$SCRATCH/outdirs/d"

echo "== case 5: tampered input on disk at the mailbox commit =="
CLONE="$SCRATCH/clone"
git clone --quiet --shared --no-checkout "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
python3 - "$CLONE/zcode_docs/artifacts/ZSB-G04/helpers.json" <<'PY'
import sys
p = sys.argv[1]
data = bytearray(open(p, "rb").read())
data[-4] = data[-4] ^ 0x01
open(p, "wb").write(bytes(data))
PY
mkdir -p "$SCRATCH/outdirs/e"
expect_refusal "tampered on-disk input at mailbox HEAD" "$SCRATCH/outdirs/e" \
	"$TOOL_DIR/run.sh" "$CLONE" "$MAILBOX" "$SCRATCH/outdirs/e"

echo
echo "all ZSB-H06 gate-rejection cases PASS (every case: nonzero exit, no artifact)"
