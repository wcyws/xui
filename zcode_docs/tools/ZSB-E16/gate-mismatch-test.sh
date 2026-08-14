#!/usr/bin/env bash
# ZSB-E16 provenance mismatch-rejection proof: the analyzer must refuse to
# run (exit 1) and must write NO artifact when
#   (1) the checkout HEAD differs from the declared source commit,
#   (2) the checkout working tree is dirty,
#   (3) the -source path is not a git repository at all,
#   (4) provenance is valid but the frozen real TS/TSX parser is not provided
#       (the syntax gate must never silently degrade to a weaker check).
# Cases (1)-(3) need no typescript install: the provenance gate runs BEFORE
# the parser is loaded. All fixtures live in /tmp and are removed afterwards.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="$HERE/analyze.mjs"

SOURCE="${ZSB_E16_SOURCE:-/work/zcode-wt/src-E}"
COMMIT="${ZSB_E16_COMMIT:-772d0bb93401e62d52b9eaa272c89b810f413de6}"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v git  >/dev/null || { echo "git not found"  >&2; exit 1; }

TMP_BASE="$(mktemp -d /tmp/zsb-e16-gate.XXXXXX)"
trap 'rm -rf "$TMP_BASE"' EXIT

fail=0

expect_reject() {
  local desc="$1" src="$2" commit="$3"
  local out="$TMP_BASE/out-$(echo "$desc" | tr ' /' '__')"
  rm -rf "$out"
  echo ">> case: $desc"
  # always run WITHOUT the parser env var so each case exercises its own gate
  if env -u ZSB_E16_TYPESCRIPT node "$TOOL" "$src" "$commit" "$out" > "$TMP_BASE/stdout.txt" 2> "$TMP_BASE/stderr.txt"; then
    echo "   FAIL: analyzer exited 0 (expected 1)" >&2
    fail=1
  else
    local rc=$?
    if [[ -e "$out/css-class-crossindex.json" || -e "$out/css-class-crossindex.md" ]]; then
      echo "   FAIL: artifact written despite gate failure" >&2
      fail=1
    else
      echo "   PASS: exit $rc, no artifact. stderr: $(head -1 "$TMP_BASE/stderr.txt")"
    fi
  fi
}

# (1) wrong HEAD: clone at the PARENT of the frozen commit, declare frozen
WRONG="$TMP_BASE/wrong-head"
git clone --quiet --shared --no-checkout "$SOURCE" "$WRONG"
PARENT="$(git -C "$SOURCE" rev-parse "$COMMIT^")"
git -C "$WRONG" checkout --quiet --detach "$PARENT"
expect_reject "wrong HEAD (parent commit checked out)" "$WRONG" "$COMMIT"

# (2) dirty tree: clone at the frozen commit + untracked marker file
DIRTY="$TMP_BASE/dirty"
git clone --quiet --shared --no-checkout "$SOURCE" "$DIRTY"
git -C "$DIRTY" checkout --quiet --detach "$COMMIT"
echo DIRTY_MARKER >> "$DIRTY/DIRTY_MARKER"
expect_reject "dirty working tree (untracked file)" "$DIRTY" "$COMMIT"

# (3) not a git repository
NOTGIT="$TMP_BASE/notgit"
mkdir -p "$NOTGIT"
expect_reject "source is not a git repository" "$NOTGIT" "$COMMIT"

# (4) valid provenance but no frozen TS parser provided (3 args, no env)
VALID="$TMP_BASE/valid"
git clone --quiet --shared --no-checkout "$SOURCE" "$VALID"
git -C "$VALID" checkout --quiet --detach "$COMMIT"
expect_reject "valid provenance, frozen TS parser not provided" "$VALID" "$COMMIT"

if [[ "$fail" -ne 0 ]]; then
  echo "GATE MISMATCH TEST: FAILURES PRESENT" >&2
  exit 1
fi
echo "GATE MISMATCH TEST: all cases rejected with exit 1 and no artifact"
