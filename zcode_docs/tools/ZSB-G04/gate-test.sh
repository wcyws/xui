#!/usr/bin/env bash
# ZSB-G04 provenance mismatch-rejection proof (Issue stop conditions).
#
# Every case must end with a NONZERO exit and ZERO artifact files written.
#
#   Case 1 (wrong mailbox pin): join.py invoked with a valid but different
#     commit as the mailbox base must be refused (!= frozen pin).
#   Case 2 (missing input): run.sh with a mailbox commit that does not carry
#     the frozen input artifacts must be refused (input missing).
#   Case 3 (tampered input): an input whose bytes were modified after the
#     hash gate content check (simulated by a copy with flipped content and a
#     LYING pre-computed sha256 that cannot match the pin) must be refused.
#   Case 4 (not a work tree): a non-git directory must be refused.
#
# All scratch lives in a private mktemp -d removed on EXIT; nothing is
# written into the repo worktree.
#
# Usage:
#   ./gate-test.sh [repo-checkout] [mailbox-commit]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO=${1:-/work/zcode-wt/G04}
MAILBOX=${2:-ca797b86661a501ec52a2206d69280186d3ec42c}
BATCH_SOURCE_BASE=64499dfa7abd49c73d9ecd6303c161071d4614cb

SCRATCH="$(mktemp -d -t zsb-g04-gatetest-XXXXXX)"
cleanup() { rm -rf "$SCRATCH"; }
trap cleanup EXIT

fail_proof() {
	echo "FAIL: $1" >&2
	exit 1
}

expect_refusal() {
	local desc="$1"; shift
	local out="$1"; shift
	set +e
	"$@" >/dev/null 2>"$SCRATCH/stderr.txt"
	local rc=$?
	set -e
	echo "  exit code: $rc"
	echo "  stderr: $(tail -n 1 "$SCRATCH/stderr.txt")"
	[[ "$rc" -ne 0 ]] || fail_proof "$desc: expected nonzero exit, got 0"
	[[ ! -e "$out" ]] || fail_proof "$desc: artifact written despite gate failure"
	local n
	n="$(find "$SCRATCH/outdirs" -type f 2>/dev/null | wc -l || true)"
	[[ "$n" -eq 0 ]] || fail_proof "$desc: $n file(s) written despite gate failure"
	echo "PASS: $desc (nonzero exit, no artifact written)"
}

echo "== case 1: wrong mailbox pin (valid commit, != frozen pin) =="
echo "  join.py mailbox arg: $BATCH_SOURCE_BASE (batch source base, not the mailbox pin)"
expect_refusal "wrong mailbox pin" "$SCRATCH/outdirs/a/tests.json" \
	python3 "$TOOL_DIR/join.py" "$REPO" "$BATCH_SOURCE_BASE" "$SCRATCH/nothing" "$SCRATCH/outdirs/a"

echo "== case 2: missing input at the requested mailbox commit =="
# A commit that predates the frozen artifacts cannot provide the pinned blobs.
git -C "$REPO" rev-parse --verify --quiet "${BATCH_SOURCE_BASE}^{commit}" >/dev/null
expect_refusal "missing input blobs" "$SCRATCH/outdirs/b/tests.json" \
	"$TOOL_DIR/run.sh" "$REPO" "$BATCH_SOURCE_BASE" "$SCRATCH/outdirs/b"

echo "== case 3: tampered input (hash mismatch) =="
mkdir -p "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-E11" \
	"$SCRATCH/tampered/zcode_docs/artifacts/ZSB-F09"
git -C "$REPO" show "${MAILBOX}:zcode_docs/artifacts/ZSB-F09/test_lifecycle.json" \
	> "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-F09/test_lifecycle.json"
git -C "$REPO" show "${MAILBOX}:zcode_docs/artifacts/ZSB-E11/test_topology.json" \
	> "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-E11/test_topology.json"
# Flip one byte deep inside the E11 artifact (still valid-ish JSON shape; the
# hash gate must fire before any parsing/joining happens).
python3 - "$SCRATCH/tampered/zcode_docs/artifacts/ZSB-E11/test_topology.json" <<'PY'
import sys
p = sys.argv[1]
data = bytearray(open(p, "rb").read())
data[-4] = data[-4] ^ 0x01
open(p, "wb").write(bytes(data))
PY
expect_refusal "tampered input hash" "$SCRATCH/outdirs/c/tests.json" \
	python3 "$TOOL_DIR/join.py" "$REPO" "$MAILBOX" "$SCRATCH/tampered" "$SCRATCH/outdirs/c"

echo "== case 4: not a git work tree =="
mkdir -p "$SCRATCH/notgit"
expect_refusal "not a work tree" "$SCRATCH/outdirs/d/tests.json" \
	"$TOOL_DIR/run.sh" "$SCRATCH/notgit" "$MAILBOX" "$SCRATCH/outdirs/d"

echo
echo "all ZSB-G04 gate-rejection cases PASS (every case: nonzero exit, no artifact)"
