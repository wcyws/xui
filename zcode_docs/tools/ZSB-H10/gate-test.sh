#!/usr/bin/env bash
# ZSB-H10 provenance gate mismatch-rejection proof.
#
# Case 1 (tampered input on disk): a throwaway clone of the repo with one
#   frozen input artifact byte-modified (uncommitted) must be refused
#   (exit 1, no output).
# Case 2 (wrong mailbox-base content at HEAD): a throwaway clone where the
#   tampered input artifact is COMMITTED must also be refused (exit 1, no
#   output) — proving the gate checks the frozen mailbox blob hashes, not
#   just that the file on disk parses.
# Case 3 (missing input file): the input removed from the clone must be
#   refused (exit 1, no output).
# Case 4 (unknown mailbox commit): a bogus mailbox sha must be refused
#   (exit 1, no output).
#
# All scratch dirs are task-private mktemp -d with EXIT-trap cleanup; the
# real worktree is never modified. The clone uses shared object access via
# `git clone --shared --no-checkout`, which is safe here because the clone
# is read-only for git objects and is deleted on exit.
#
# Usage:
#   ./gate-test.sh [<repo-root>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"

CLONE=$(mktemp -d /tmp/zsb-h10-gate-clone-XXXXXX)
OUT=$(mktemp -d /tmp/zsb-h10-gate-out-XXXXXX)
cleanup() { rm -rf "$CLONE" "$OUT"; }
trap cleanup EXIT

TARGET="zcode_docs/artifacts/ZSB-G09/files.json"
MAILBOX="bb32a11bc4c29a29c67a3d7b8e388519db60f804"

git clone --quiet --shared --no-checkout "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"

run_join() {
  python3 "$TOOL_DIR/join.py" --repo "$CLONE" --mailbox "$MAILBOX" \
    --out-dir "$OUT"
}

echo "== case 1: tampered input on disk (uncommitted) =="
python3 - "$CLONE/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["files"][0]["b07_last_touch"]["commit_sha"] = (
    "0" * 39 + "1")
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
set +e
run_join
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
[[ ! -e "$OUT/declarations_provenance.json" && ! -e "$OUT/commits.json" \
   && ! -e "$OUT/unmatched.json" && ! -e "$OUT/summary.json" ]] || {
  echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected tampered input (exit 1, no output)"

echo "== case 2: tampered input committed (mailbox arg points at tampered commit) =="
git -C "$CLONE" add "$TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet \
  -m "gate-test: tamper input"
TAMPERED_HEAD="$(git -C "$CLONE" rev-parse HEAD)"
# Move the clone back to the clean mailbox base so the working tree is clean
# and the ONLY tampered bytes are the blobs of TAMPERED_HEAD: this exercises
# the pinned-blob hash check itself, not the working-tree check.
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" checkout --quiet "$MAILBOX" -- "$TARGET"
set +e
python3 "$TOOL_DIR/join.py" --repo "$CLONE" --mailbox "$TAMPERED_HEAD" \
  --out-dir "$OUT"
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
[[ ! -e "$OUT/declarations_provenance.json" && ! -e "$OUT/commits.json" \
   && ! -e "$OUT/unmatched.json" && ! -e "$OUT/summary.json" ]] || {
  echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected tampered mailbox blob (exit 1, no output)"

echo "== case 3: missing input file =="
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" rm --quiet "$TARGET"
rm -f "$CLONE/$TARGET"
set +e
run_join
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
[[ ! -e "$OUT/declarations_provenance.json" && ! -e "$OUT/commits.json" \
   && ! -e "$OUT/unmatched.json" && ! -e "$OUT/summary.json" ]] || {
  echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected missing input (exit 1, no output)"

echo "== case 4: unknown mailbox commit =="
git -C "$CLONE" checkout --quiet --detach "$MAILBOX" 2>/dev/null || true
set +e
python3 "$TOOL_DIR/join.py" --repo "$CLONE" \
  --mailbox 0000000000000000000000000000000000000000 --out-dir "$OUT"
rc=$?
set -e
echo "join exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
[[ ! -e "$OUT/declarations_provenance.json" && ! -e "$OUT/commits.json" \
   && ! -e "$OUT/unmatched.json" && ! -e "$OUT/summary.json" ]] || {
  echo "FAIL: output written despite gate failure" >&2; exit 1; }
echo "PASS: gate rejected unknown mailbox commit (exit 1, no output)"

echo "ALL GATE CASES PASS"
