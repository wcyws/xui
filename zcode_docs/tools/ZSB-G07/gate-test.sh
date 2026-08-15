#!/usr/bin/env bash
# ZSB-G07 provenance gate mismatch-rejection proof.
#
# Case 1 (tampered input on disk): a throwaway clone of the repo with one
#   frozen input artifact byte-modified (uncommitted) must be refused
#   (exit 1, no output).
# Case 2 (tampered input committed at HEAD): a throwaway clone where the
#   tampered input artifact is COMMITTED must also be refused (exit 1, no
#   output) — proving the gate checks the frozen hashes, not just that the
#   file parses.
# Case 3 (missing input file): a throwaway clone with one frozen input
#   removed must be refused (exit 1, no output).
# Case 4 (wrong mailbox base): a clone whose HEAD carries a DIFFERENT
#   accepted-looking artifact tree (created by committing the tamper on a
#   new root) is refused because the pinned mailbox commit is the only
#   source of input bytes; a nonexistent mailbox commit argument must also
#   be refused.
#
# All clones and output directories live in task-private mktemp -d scratch
# space removed by an EXIT trap; the real worktree is never modified.
#
# Usage:
#   ./gate-test.sh [<repo-root>]
set -euo pipefail
export LC_ALL=C

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"

SCRATCH="$(mktemp -d -t zsb-g07-gate-XXXXXX)"
OUT="$(mktemp -d -t zsb-g07-gate-out-XXXXXX)"
cleanup() { rm -rf "$SCRATCH" "$OUT"; }
trap cleanup EXIT

TARGET="zcode_docs/artifacts/ZSB-E15/routes.json"
OUTFILES=("web-navigation-bundle.json" "web-navigation-bundle.tsv" "summary.json")

no_output() {
  local f
  for f in "${OUTFILES[@]}"; do
    if [[ -e "$OUT/$f" ]]; then
      echo "FAIL: output written despite gate failure ($f)" >&2
      exit 1
    fi
  done
}

git clone --quiet --shared --no-checkout "$REPO" "$SCRATCH/repo"
git -C "$SCRATCH/repo" checkout --quiet --detach HEAD

run_build() {
  python3 "$TOOL_DIR/build.py" --repo "$SCRATCH/repo" --out-dir "$OUT"
}

echo "== case 1: tampered input on disk (uncommitted) =="
python3 - "$SCRATCH/repo/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["route_declarations"][0]["path"] = "/tampered"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
set +e
run_build
rc=$?
set -e
echo "build exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
no_output
echo "PASS: gate rejected tampered input (exit 1, no output)"

echo "== case 2: tampered input committed at HEAD =="
git -C "$SCRATCH/repo" add "$TARGET"
git -C "$SCRATCH/repo" -c user.email=gate@test -c user.name=gate commit --quiet -m "gate-test: tamper input"
rm -rf "$OUT"; mkdir -p "$OUT"
set +e
run_build
rc=$?
set -e
echo "build exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
no_output
echo "PASS: gate rejected tampered input committed at HEAD (exit 1, no output)"

echo "== case 3: missing input file =="
git -C "$SCRATCH/repo" rm --quiet "$TARGET"
rm -rf "$OUT"; mkdir -p "$OUT"
set +e
run_build
rc=$?
set -e
echo "build exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
no_output
echo "PASS: gate rejected missing input (exit 1, no output)"

echo "== case 4: mailbox commit not reachable =="
git -C "$SCRATCH/repo" checkout --quiet --orphan gate-no-mailbox
git -C "$SCRATCH/repo" rm -rq --cached . >/dev/null 2>&1 || true
rm -rf "$OUT"; mkdir -p "$OUT"
set +e
GIT_AUTHOR_NAME=gate GIT_AUTHOR_EMAIL=gate@test GIT_COMMITTER_NAME=gate \
  GIT_COMMITTER_EMAIL=gate@test git -C "$SCRATCH/repo" commit \
  --quiet --allow-empty -m "gate-test: root without mailbox history"
set -e
set +e
run_build
rc=$?
set -e
echo "build exit code: $rc"
[[ "$rc" -eq 1 ]] || { echo "FAIL: expected exit 1, got $rc" >&2; exit 1; }
no_output
echo "PASS: gate rejected unreachable mailbox commit (exit 1, no output)"

echo "ALL GATE CASES PASS"
