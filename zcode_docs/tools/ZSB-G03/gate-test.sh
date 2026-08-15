#!/usr/bin/env bash
# ZSB-G03 provenance gate mismatch-rejection proof.
#
# Case 1 (tampered input on disk): a throwaway clone of the repo with one
#   frozen input artifact byte-modified (uncommitted) must be refused
#   (exit 1, no output).
# Case 2 (wrong content committed at HEAD): the same tampered input COMMITTED
#   at HEAD must also be refused (exit 1, no output) — the gate checks the
#   frozen hashes against the on-disk bytes AND against the blobs at the
#   frozen mailbox-base commit, not merely that the file parses.
# Case 3 (mailbox-base commit absent): a depth-1 shallow clone of the task
#   branch (branch tip only; the mailbox-base commit object is not present)
#   must be refused (exit 1, no output) even though both input files on disk
#   are byte-identical to the frozen values — proving the exact-mailbox-
#   commit requirement. Skipped with a reason when the current HEAD IS the
#   mailbox base (run after the ZSB-G03 commit for the full proof).
# Case 4 (missing input file): a clone with one frozen input removed must be
#   refused (exit 1, no output).
#
# All scratch directories are task-private mktemp -d directories removed by
# the EXIT trap; the real worktree is never modified.
#
# Usage:
#   ./gate-test.sh [<repo-root>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="ca797b86661a501ec52a2206d69280186d3ec42c"

SCRATCH="$(mktemp -d)"
cleanup() { rm -rf "$SCRATCH"; }
trap cleanup EXIT

CLONE="$SCRATCH/clone"
OUT="$SCRATCH/out"
TARGET="zcode_docs/artifacts/ZSB-F03/interfaces.json"

git clone --quiet --no-local "$REPO" "$CLONE" 2>/dev/null || git clone --quiet --shared "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach HEAD

run_join() {
  python3 "$TOOL_DIR/join.py" --repo "$CLONE" --out-dir "$OUT"
}

assert_refused() {
  local label="$1"
  set +e
  run_join
  local rc=$?
  set -e
  echo "join exit code: $rc"
  [[ "$rc" -eq 1 ]] || { echo "FAIL ($label): expected exit 1, got $rc" >&2; exit 1; }
  local produced=0
  for f in interfaces.json test_only.json mismatches.json summary.json; do
    [[ -e "$OUT/$f" ]] && { produced=1; break; }
  done
  [[ "$produced" -eq 0 ]] || { echo "FAIL ($label): output written despite gate failure" >&2; exit 1; }
  echo "PASS ($label): gate refused (exit 1, no output)"
}

echo "== case 1: tampered input on disk (uncommitted) =="
python3 - "$CLONE/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["satisfaction_pairs"][0]["form"] = "tampered"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
assert_refused "case 1"

echo "== case 2: tampered input committed at HEAD =="
rm -rf "$OUT"
git -C "$CLONE" add "$TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet -m "gate-test: tamper input at HEAD"
assert_refused "case 2"

echo "== case 3: mailbox-base commit absent (shallow clone) =="
HEAD_SHA="$(git -C "$REPO" rev-parse HEAD)"
BRANCH="$(git -C "$REPO" branch --show-current)"
rm -rf "$OUT"
if [[ "$HEAD_SHA" != "$MAILBOX" && -n "$BRANCH" ]]; then
  SHALLOW="$SCRATCH/shallow"
  git clone --quiet --depth 1 --branch "$BRANCH" --no-local "$REPO" "$SHALLOW" 2>/dev/null \
    || git clone --quiet --depth 1 --branch "$BRANCH" "$REPO" "$SHALLOW"
  CLONE_SAVED="$CLONE"
  CLONE="$SHALLOW"
  assert_refused "case 3"
  CLONE="$CLONE_SAVED"
else
  echo "SKIP (case 3): HEAD is the mailbox base / detached; rerun after the ZSB-G03 commit"
fi

echo "== case 4: missing input file =="
rm -rf "$OUT"
git -C "$CLONE" rm --quiet "$TARGET"
rm -f "$CLONE/$TARGET"
assert_refused "case 4"

echo "ALL GATE CASES PASS"
