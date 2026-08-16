#!/usr/bin/env bash
# Reproducible entrypoint for ZSB-K06 (Go test topology repository-path
# history navigation; Issue #583).
#
# Usage:
#   run.sh [<repo-checkout>] [<mailbox-commit>] [<out-dir>]
#
# Defaults regenerate the committed artifacts in this work tree, then run
# the frozen-source checks, the negative gate tests and the independent
# verifier. Every gate runs BEFORE any committed artifact is written; on
# mismatch the build exits 1 and writes nothing.
#
# Provenance (all inside build.py, which runs BEFORE any output byte is
# written; on mismatch exit 1 and NOTHING is written):
#   1. <repo-checkout> is a git work tree and <mailbox-commit> exists.
#   2. All three frozen input blobs (ZSB-J03 test/helper neighborhoods,
#      ZSB-J05 path history lineage) are present at <mailbox-commit> with
#      SHA-256 equal to the frozen pins; strict parse rejects any
#      duplicate JSON object key; when HEAD == <mailbox-commit> the
#      on-disk inputs must carry the pinned bytes too.
#   3. The key universes (418 test neighborhoods / 69 test files / 2848
#      test reference sites; 145 helper neighborhoods / 46 helper files /
#      257 helper reference sites; 70 production declaration files; 585
#      J05 path keys) are rebuilt from each record's own fields and must
#      agree exactly with the inputs' own counts and the frozen constants.
#   4. Every J03-side path exists as a blob at the frozen source base
#      64499dfa7abd49c73d9ecd6303c161071d4614cb.
#   5. Joins are byte-equal repository-relative path lookups only;
#      joined + unmatched == totals per category with no silent drop and
#      no duplicate attach; J03 records and attached J05 path records are
#      preserved verbatim.
set -euo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$SCRIPT_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-K06}"

if [[ "$#" -gt 3 ]]; then
  echo "usage: $0 [<repo-checkout>] [<mailbox-commit>] [<out-dir>]" >&2
  exit 2
fi

# clean build: remove only this task's own output names first
mkdir -p "$OUT_DIR"
rm -f "$OUT_DIR/test_path_history.json" \
      "$OUT_DIR/helper_path_history.json" \
      "$OUT_DIR/referenced_production_paths.json" \
      "$OUT_DIR/unmatched.json" \
      "$OUT_DIR/summary.json"

python3 "$SCRIPT_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT_DIR"

echo "---- source-check (frozen source base 64499dfa)"
"$SCRIPT_DIR/source-check.sh" "$REPO" "$MAILBOX"

echo "---- verify (independent re-check of the committed artifacts)"
python3 "$SCRIPT_DIR/verify.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --artifacts "$OUT_DIR"

echo "---- gate-test (negative cases on tampered copies)"
"$SCRIPT_DIR/gate-test.sh" "$REPO" "$MAILBOX"

sha256sum "$OUT_DIR/test_path_history.json" \
          "$OUT_DIR/helper_path_history.json" \
          "$OUT_DIR/referenced_production_paths.json" \
          "$OUT_DIR/unmatched.json" \
          "$OUT_DIR/summary.json"
