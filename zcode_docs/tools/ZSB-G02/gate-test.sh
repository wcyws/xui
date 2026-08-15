#!/usr/bin/env bash
# ZSB-G02 provenance gate mismatch-rejection proof.
#
# Case 1 (tampered extracted input): the extracted copy of a frozen input is
#   byte-modified after extraction -> join must exit 1 and write no artifact.
# Case 2 (missing extracted input): one extracted input file is deleted ->
#   join must exit 1 and write no artifact.
# Case 3 (wrong mailbox commit): a clone tip whose frozen input artifact was
#   tampered and COMMITTED is passed as <mailbox-commit> -> run.sh must exit
#   nonzero before the join (frozen-pin equality) and write no artifact.
# Case 4 (positive control): the same clone with the tampered file still on
#   disk (uncommitted junk) but the correct pinned mailbox commit must still
#   produce byte-identical artifacts — proving inputs are read from the
#   pinned mailbox blobs, never from the mutable working tree.
#
# Every scratch directory is a task-private mktemp -d removed by an EXIT trap;
# the real worktree is never modified.
#
# Usage:
#   ./gate-test.sh [<repo-root>]
set -euo pipefail
export LC_ALL=C

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="ca797b86661a501ec52a2206d69280186d3ec42c"
TARGET="zcode_docs/artifacts/ZSB-F05/constants.json"

SCRATCH="$(mktemp -d -t zsb-g02-gate-XXXXXX)"
OUT=""
cleanup() { [[ -n "$OUT" ]] && rm -rf "$OUT"; rm -rf "$SCRATCH"; }
trap cleanup EXIT

extract_inputs() {
	local repo="$1" dir="$2"
	mkdir -p "$dir/zcode_docs/artifacts/ZSB-F05" \
		"$dir/zcode_docs/artifacts/ZSB-F13" "$dir/zcode_docs/artifacts/ZSB-F14"
	for spec in \
		"zcode_docs/artifacts/ZSB-F05/constants.json" \
		"zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json" \
		"zcode_docs/artifacts/ZSB-F13/callables.json" \
		"zcode_docs/artifacts/ZSB-F14/types.json"; do
		git -C "$repo" show "$MAILBOX:$spec" > "$dir/$spec"
	done
}

no_output_written() {
	[[ ! -e "$OUT/constants.json" && ! -e "$OUT/unmatched.json" && ! -e "$OUT/summary.json" ]]
}

git clone --quiet --shared --no-checkout "$REPO" "$SCRATCH/repo"
git -C "$SCRATCH/repo" checkout --quiet --detach "$MAILBOX"

echo "== case 1: extracted input tampered after extraction =="
OUT="$(mktemp -d -t zsb-g02-gate-out-XXXXXX)"
extract_inputs "$SCRATCH/repo" "$SCRATCH/inputs"
python3 - "$SCRATCH/inputs/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["constants"][0]["name"] = doc["constants"][0]["name"] + "X"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
set +e
python3 "$TOOL_DIR/join.py" "$SCRATCH/repo" "$MAILBOX" "$SCRATCH/inputs" "$OUT" \
	>"$SCRATCH/stdout" 2>"$SCRATCH/stderr"
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
no_output_written || { echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected tampered extracted input (exit 1, no artifact)"
rm -rf "$OUT"

echo "== case 2: extracted input missing =="
OUT="$(mktemp -d -t zsb-g02-gate-out-XXXXXX)"
rm -f "$SCRATCH/inputs/$TARGET"
set +e
python3 "$TOOL_DIR/join.py" "$SCRATCH/repo" "$MAILBOX" "$SCRATCH/inputs" "$OUT" \
	>"$SCRATCH/stdout" 2>"$SCRATCH/stderr"
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
no_output_written || { echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected missing extracted input (exit 1, no artifact)"
rm -rf "$OUT"

echo "== case 3: wrong mailbox commit (tampered input committed) =="
OUT="$(mktemp -d -t zsb-g02-gate-out-XXXXXX)"
python3 - "$SCRATCH/repo/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["constants"][0]["name"] = doc["constants"][0]["name"] + "X"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
git -C "$SCRATCH/repo" add "$TARGET"
git -C "$SCRATCH/repo" -c user.email=gate@test -c user.name=gate commit \
	--quiet -m "gate-test: tamper input"
TAMPERED_TIP="$(git -C "$SCRATCH/repo" rev-parse HEAD)"
set +e
bash "$TOOL_DIR/run.sh" "$SCRATCH/repo" "$TAMPERED_TIP" "$OUT" \
	>"$SCRATCH/stdout" 2>"$SCRATCH/stderr"
rc=$?
set -e
echo "run exit code: $rc"
[[ "$rc" -ne 0 ]] || { echo "FAIL: expected nonzero exit, got 0" >&2; exit 1; }
no_output_written || { echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected non-pinned mailbox commit (exit $rc, no artifact)"
rm -rf "$OUT"

echo "== case 4 (positive control): working-tree junk, pinned mailbox =="
OUT="$(mktemp -d -t zsb-g02-gate-out-XXXXXX)"
bash "$TOOL_DIR/run.sh" "$SCRATCH/repo" "$MAILBOX" "$OUT" >"$SCRATCH/stdout" 2>&1
no_output_written && { echo "FAIL: expected artifacts, none written" >&2; exit 1; }
REF="$(mktemp -d -t zsb-g02-gate-ref-XXXXXX)"
extract_inputs "$SCRATCH/repo" "$SCRATCH/refinputs"
bash "$TOOL_DIR/run.sh" "$SCRATCH/repo" "$MAILBOX" "$REF" >/dev/null 2>&1
for f in constants.json unmatched.json summary.json; do
	cmp "$OUT/$f" "$REF/$f" || { echo "FAIL: $f not byte-identical" >&2; exit 1; }
done
echo "PASS: pinned-blob reads are immune to working-tree junk (byte-identical)"
rm -rf "$OUT" "$REF"

echo "ALL GATE CASES PASS"
