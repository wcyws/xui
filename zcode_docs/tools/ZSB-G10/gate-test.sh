#!/usr/bin/env bash
# ZSB-G10 provenance gate mismatch-rejection proof.
#
# Case 1 (tampered JSON input on disk): a throwaway plain clone
#   (git clone --no-local) of the repo with one frozen input artifact
#   byte-modified (uncommitted) must be refused (exit 1, no output).
# Case 2 (wrong mailbox-base content committed at HEAD): a throwaway clone
#   where the tampered input artifact is COMMITTED must also be refused
#   (exit 1, no output) -- proving the gate checks the frozen hashes, not
#   merely that the file parses.
# Case 3 (missing input): the frozen input removed from the clone must be
#   refused (exit 1, no output).
# Case 4 (tampered TSV input on disk): one cell of a frozen B03 TSV changed
#   must be refused (exit 1, no output).
# Case 5 (mailbox base not an ancestor): a clone whose HEAD is an orphan
#   commit carrying byte-identical inputs (no tampering at all) must still
#   be refused -- proving the mailbox-commit check itself is enforced,
#   independent of the hash checks.
#
# Both clones live under a task-private mktemp -d scratch removed by an EXIT
# trap; the real worktree is never modified. No discovered command is
# executed: the tampered bytes are data edits inside input artifacts only.
#
# Usage:
#   ./gate-test.sh [<repo-root>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"

SCRATCH="$(mktemp -d /tmp/g10-gate-XXXXXX)"
cleanup() { rm -rf "$SCRATCH"; }
trap cleanup EXIT

OUT="$SCRATCH/out"
mkdir -p "$OUT"

JSON_TARGET="zcode_docs/artifacts/ZSB-B17/index.json"
TSV_TARGET="zcode_docs/artifacts/ZSB-B03/shebang-files.tsv"

fresh_clone() {
  local dest="$1"
  rm -rf "$dest"
  git clone --quiet --no-local "$REPO" "$dest"
  git -C "$dest" checkout --quiet --detach HEAD
}

run_gen() {
  python3 "$TOOL_DIR/generate.py" --repo "$CLONE" --out-dir "$OUT"
}

expect_refusal() {
  local label="$1"
  set +e
  run_gen
  local rc=$?
  set -e
  echo "generate exit code: $rc"
  [[ "$rc" -eq 1 ]] || { echo "FAIL ($label): expected exit 1, got $rc" >&2; exit 1; }
  local produced=0
  for f in commands.json scripts.json unmatched.json summary.json; do
    [[ -e "$OUT/$f" ]] && { produced=1; echo "FAIL ($label): $OUT/$f written despite gate failure" >&2; exit 1; }
  done
  [[ "$produced" -eq 0 ]] || { echo "FAIL ($label): output written" >&2; exit 1; }
  echo "PASS ($label): gate refused (exit 1, no output)"
}

CLONE="$SCRATCH/case1"
echo "== case 1: tampered JSON input on disk (uncommitted) =="
fresh_clone "$CLONE"
python3 - "$CLONE/$JSON_TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["commands"][0]["name"] = doc["commands"][0]["name"] + "X"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
expect_refusal "case 1"

CLONE="$SCRATCH/case2"
echo "== case 2: tampered JSON input committed at HEAD =="
fresh_clone "$CLONE"
python3 - "$CLONE/$JSON_TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["commands"][0]["name"] = doc["commands"][0]["name"] + "X"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
git -C "$CLONE" add "$JSON_TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet -m "gate-test: tamper input"
expect_refusal "case 2"

CLONE="$SCRATCH/case3"
echo "== case 3: missing input file =="
fresh_clone "$CLONE"
rm -f "$CLONE/$JSON_TARGET"
expect_refusal "case 3"

CLONE="$SCRATCH/case4"
echo "== case 4: tampered TSV input on disk (cell edit) =="
fresh_clone "$CLONE"
python3 - "$CLONE/$TSV_TARGET" << 'PY'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as fh:
    lines = fh.read().splitlines()
rows = [l.split("\t") for l in lines]
rows[1][3] = "#!/usr/bin/env dash"
with open(path, "w", encoding="utf-8") as fh:
    fh.write("\n".join("\t".join(r) for r in rows) + "\n")
PY
expect_refusal "case 4"

CLONE="$SCRATCH/case5"
echo "== case 5: mailbox base not an ancestor of HEAD (inputs byte-identical) =="
fresh_clone "$CLONE"
git -C "$CLONE" checkout --quiet --orphan g10-orphan
git -C "$CLONE" add -A
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet -m "gate-test: orphan history"
expect_refusal "case 5"

echo "ALL GATE CASES PASS"
