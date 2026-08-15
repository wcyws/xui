#!/usr/bin/env bash
# ZSB-F14 provenance gate mismatch-rejection proof.
#
# Case 1 (tampered input on disk): a throwaway clone of the repo with one
#   frozen input artifact byte-modified (uncommitted) must be refused
#   (exit 1, no output).
# Case 2 (wrong mailbox-base content at HEAD): a throwaway clone where the
#   tampered input artifact is COMMITTED must also be refused (exit 1, no
#   output) — proving the gate checks the frozen hashes, not just that the
#   file parses.
#
# Both clones live in /tmp; the real worktree is never modified.
#
# Usage:
#   ./gate-test.sh [<repo-root>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"

CLONE=$(mktemp -d /tmp/f14-gate-XXXXXX)
OUT=$(mktemp -d /tmp/f14-gate-out-XXXXXX)
cleanup() { rm -rf "$CLONE" "$OUT"; }
trap cleanup EXIT

TARGET="zcode_docs/artifacts/ZSB-E04/structs.json"

git clone --quiet --shared --no-checkout "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach HEAD

run_join() {
  python3 "$TOOL_DIR/join.py" --repo "$CLONE" --out-dir "$OUT"
}

echo "== case 1: tampered input on disk (uncommitted) =="
python3 - "$CLONE/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["structs"][0]["name"] = doc["structs"][0]["name"] + "X"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
set +e
run_join
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
[[ ! -e "$OUT/types.json" && ! -e "$OUT/summary.json" ]] || {
  echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected tampered input (exit 1, no output)"

echo "== case 2: tampered input committed at HEAD =="
git -C "$CLONE" add "$TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet -m "gate-test: tamper input"
set +e
run_join
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
[[ ! -e "$OUT/types.json" && ! -e "$OUT/summary.json" ]] || {
  echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected wrong mailbox-base content at HEAD (exit 1, no output)"

echo "== case 3: missing input file =="
git -C "$CLONE" rm --quiet "$TARGET"
rm -f "$CLONE/$TARGET"
set +e
run_join
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
[[ ! -e "$OUT/types.json" && ! -e "$OUT/summary.json" ]] || {
  echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected missing input (exit 1, no output)"

echo "ALL GATE CASES PASS"
