#!/usr/bin/env bash
# ZSB-G05 provenance gate mismatch-rejection proof.
#
# Runs against a throwaway PLAIN clone (git clone --no-local — never the real
# worktree) in a task-private mktemp -d scratch removed on EXIT; no fixed or
# global /tmp path is used anywhere.
#
# Cases:
#   1. tampered input artifact committed at a wrong mailbox commit -> the
#      input hash gate must refuse (exit 1, no output byte).
#   2. missing input artifact (removed + committed) -> refuse (exit 1, no
#      output).
#   3. wrong mailbox commit whose input blobs are byte-identical to the pins
#      (the accepted mailbox base's own parent d6d2a24) -> the exact
#      mailbox-commit pin must refuse (exit 1, no output).
#   4. positive control: the same plain clone with the correct pinned mailbox
#      commit runs end to end and writes the four artifacts (proves the
#      documented run works from a plain clone, not just the worktree).
#
# Usage:
#   ./gate-test.sh [<repo-root>]
set -euo pipefail
export LC_ALL=C

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"

MAILBOX_PIN="ca797b86661a501ec52a2206d69280186d3ec42c"
PARENT="$(git -C "$REPO" rev-parse "${MAILBOX_PIN}^")"
TARGET="zcode_docs/artifacts/ZSB-E07/concurrency_index.json"

SCRATCH="$(mktemp -d -t zsb-g05-gate-XXXXXX)"
cleanup() { rm -rf "$SCRATCH"; }
trap cleanup EXIT

CLONE="$SCRATCH/clone"
git clone --quiet --no-local "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX_PIN"

run_join() {
	local mailbox="$1" out="$2"
	"$TOOL_DIR/run.sh" "$CLONE" "$mailbox" "$out"
}

assert_refused() {
	local name="$1" mailbox="$2"
	local out="$SCRATCH/out-$name"
	mkdir -p "$out"
	set +e
	run_join "$mailbox" "$out" >"$SCRATCH/$name.log" 2>&1
	local rc=$?
	set -e
	echo "-- $name: exit $rc"
	tail -1 "$SCRATCH/$name.log"
	[[ "$rc" -ne 0 ]] || { echo "FAIL: $name expected nonzero exit" >&2; exit 1; }
	[[ -z "$(ls -A "$out")" ]] || { echo "FAIL: $name wrote output despite gate failure" >&2; exit 1; }
}

echo "== case 1: tampered input committed at a wrong mailbox commit =="
python3 - "$CLONE/$TARGET" <<'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["goroutines"][0]["callee"] = doc["goroutines"][0]["callee"] + "X"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
git -C "$CLONE" add "$TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet -m "gate-test: tamper input"
TAMPERED="$(git -C "$CLONE" rev-parse HEAD)"
assert_refused tampered "$TAMPERED"
echo "PASS: hash gate rejected tampered input (nonzero exit, no output)"

echo "== case 2: missing input artifact at the mailbox commit =="
git -C "$CLONE" rm --quiet "$TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet -m "gate-test: remove input"
MISSING="$(git -C "$CLONE" rev-parse HEAD)"
assert_refused missing "$MISSING"
echo "PASS: gate rejected missing input (nonzero exit, no output)"

echo "== case 3: wrong mailbox commit with byte-identical input blobs =="
assert_refused wrong_mailbox "$PARENT"
echo "PASS: exact mailbox-commit pin refused a non-pin commit (nonzero exit, no output)"

echo "== case 4 (positive control): correct pinned mailbox on the plain clone =="
OUT="$SCRATCH/out-ok"
mkdir -p "$OUT"
run_join "$MAILBOX_PIN" "$OUT" >/dev/null
for f in callable_facets.json non_callable_sites.json unmatched.json summary.json; do
	[[ -s "$OUT/$f" ]] || { echo "FAIL: $f missing on positive control" >&2; exit 1; }
done
echo "PASS: plain-clone run with the pinned mailbox wrote all four artifacts"

echo "ALL GATE CASES PASS"
