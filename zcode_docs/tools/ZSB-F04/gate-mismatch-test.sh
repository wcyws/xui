#!/usr/bin/env bash
# ZSB-F04 provenance mismatch-rejection proof.
#
# Proves build_data.py's gate refuses (exit 1, NO output written) when:
#   1. -source-commit does not exist in the repository;
#   2. -source-commit exists but its product tree differs from the upstream
#      source base every input artifact declares (repo root commit);
#   3. a working-tree input artifact is tampered with (byte appended) even
#      though -source-commit is correct.
#
# The tamper case runs in a throwaway detached worktree so the real worktree
# is never modified. Usage: ./gate-mismatch-test.sh
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
REPO=$(git -C "$SCRIPT_DIR" rev-parse --show-toplevel)
TOOL="$SCRIPT_DIR/build_data.py"
SOURCE_BASE=147231777d3e84e2519df8f27f4166bd506cc8be
BAD_COMMIT=0000000000000000000000000000000000000000
OLD_COMMIT=$(git rev-list --max-parents=0 HEAD | tail -1)
TAMPER_DIR=/tmp/f04-gate-tamper
INPUT_PATH=zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json

status=0

run_case() {
  local label="$1"; shift
  local out
  out=$(mktemp -d)
  if "$@" -out "$out" 2>"$out/err"; then
    echo "FAIL  $label: gate unexpectedly succeeded" >&2
    status=1
  elif [[ -f "$out/data.js" || -f "$out/summary.json" ]]; then
    echo "FAIL  $label: output written despite rejection" >&2
    status=1
  else
    echo "PASS  $label: rejected (exit nonzero, no output): $(head -1 "$out/err")"
  fi
  rm -rf "$out"
}

echo ">> case 1: nonexistent source commit"
run_case "case 1" python3 "$TOOL" -repo "$REPO" -source-commit "$BAD_COMMIT"

echo ">> case 2: source commit with differing product tree ($OLD_COMMIT)"
run_case "case 2" python3 "$TOOL" -repo "$REPO" -source-commit "$OLD_COMMIT"

echo ">> case 3: tampered working-tree input (in throwaway detached worktree)"
git -C "$REPO" worktree remove --force "$TAMPER_DIR" 2>/dev/null || true
git -C "$REPO" worktree add --detach "$TAMPER_DIR" HEAD >/dev/null
printf '\n<!-- tampered -->\n' >> "$TAMPER_DIR/$INPUT_PATH"
run_case "case 3" python3 "$TOOL" -repo "$TAMPER_DIR" -source-commit "$SOURCE_BASE"
git -C "$REPO" worktree remove --force "$TAMPER_DIR"

[[ "$status" -eq 0 ]] || exit 1
echo "gate-mismatch-test.sh: ALL CASES PASSED"
