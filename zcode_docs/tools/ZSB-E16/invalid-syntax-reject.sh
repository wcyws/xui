#!/usr/bin/env bash
# ZSB-E16 balanced-invalid-syntax rejection proof (focused, repeatable):
#
#   On a scratch clone of the frozen source base, the lexically balanced but
#   syntactically invalid statement `const = ;` is appended to a tracked .ts
#   file (case 1) and, separately, to a tracked .tsx file (case 2), and the
#   modification is COMMITTED in the scratch clone so the provenance gate
#   (clean tree, HEAD == declared commit) passes. The analyzer must then:
#     - exit nonzero,
#     - report the real TypeScript parser syntactic diagnostic (TS1134
#       "Variable declaration expected.") as a TSX parse failure,
#     - write NO artifact.
#
#   A pre-injection BASELINE run on the same kind of clone at the untouched
#   frozen commit must succeed (exit 0, artifact written), proving the
#   rejection comes from the real-parser syntax gate and nothing else.
#
# The victims are chosen deterministically (first sorted .ts / first sorted
# .tsx under web/src in the frozen tree). All fixtures live under /tmp and are
# removed afterwards; the frozen source checkout is only read (shared clones
# never write to the source's object store). The typescript parser is provided
# by ts-parser.sh in a scratch cache outside the repository.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL="$HERE/analyze.mjs"
# shellcheck source=ts-parser.sh
. "$HERE/ts-parser.sh"

SOURCE="${ZSB_E16_SOURCE:-/work/zcode-wt/src-E}"
COMMIT="${ZSB_E16_COMMIT:-772d0bb93401e62d52b9eaa272c89b810f413de6}"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v git  >/dev/null || { echo "git not found"  >&2; exit 1; }

TS_NM="$(zsb_e16_ts_parser_dir)" || { echo "frozen ts parser setup failed" >&2; exit 1; }
echo ">> frozen TS parser: $TS_NM ($(node -p 'require(process.argv[1]+"/package.json").version' "$TS_NM/typescript"))"

TS_VICTIM="$(git -C "$SOURCE" ls-tree -r --name-only "$COMMIT" -- web/src/ | grep -E '\.ts$'  | sort | head -1)"
TSX_VICTIM="$(git -C "$SOURCE" ls-tree -r --name-only "$COMMIT" -- web/src/ | grep -E '\.tsx$' | sort | head -1)"
[[ -n "$TS_VICTIM" && -n "$TSX_VICTIM" ]] || { echo "no .ts/.tsx victims found under web/src" >&2; exit 1; }
echo ">> victims: .ts=$TS_VICTIM  .tsx=$TSX_VICTIM"

TMP_BASE="$(mktemp -d /tmp/zsb-e16-reject.XXXXXX)"
trap 'rm -rf "$TMP_BASE"' EXIT

fresh_clone_at() { # $1 = dir ; check out the frozen commit
  git clone --quiet --shared --no-checkout "$SOURCE" "$1"
  git -C "$1" checkout --quiet --detach "$COMMIT"
}

fail=0

# ---- baseline: same kind of clone, untouched frozen commit -> must succeed
BASE="$TMP_BASE/base"
BASE_OUT="$TMP_BASE/out-base"
fresh_clone_at "$BASE"
if node "$TOOL" "$BASE" "$COMMIT" "$BASE_OUT" "$TS_NM" >"$TMP_BASE/base.stdout" 2>"$TMP_BASE/base.stderr"; then
  if [[ -f "$BASE_OUT/css-class-crossindex.json" && -f "$BASE_OUT/css-class-crossindex.md" ]]; then
    echo ">> baseline (untouched frozen commit): PASS rc=0, artifact written"
  else
    echo ">> baseline: FAIL rc=0 but artifact missing" >&2
    fail=1
  fi
else
  echo ">> baseline: FAIL rc!=0 on the clean frozen tree: $(head -1 "$TMP_BASE/base.stderr")" >&2
  fail=1
fi

# ---- rejection cases: inject `const = ;`, commit, analyze -> must be rejected
reject_case() { # $1 = label, $2 = victim (repo-relative .ts/.tsx path)
  local label="$1" victim="$2"
  local dir="$TMP_BASE/clone-$label" out="$TMP_BASE/out-$label"
  fresh_clone_at "$dir"
  printf '\nconst = ;\n' >> "$dir/$victim"
  git -C "$dir" add -- "$victim"
  git -C "$dir" -c user.name=zsb-e16-proof -c user.email=zsb-e16-proof@invalid \
    commit --quiet -m "ZSB-E16 proof: inject balanced-invalid statement into $victim"
  local head
  head="$(git -C "$dir" rev-parse HEAD)"

  echo ">> case $label: injected 'const = ;' into $victim (committed as $head)"
  local rc=0
  node "$TOOL" "$dir" "$head" "$out" "$TS_NM" >"$TMP_BASE/$label.stdout" 2>"$TMP_BASE/$label.stderr" || rc=$?
  if [[ "$rc" -eq 0 ]]; then
    echo "   FAIL: analyzer exited 0 (expected nonzero)" >&2
    fail=1
    return
  fi
  if [[ -e "$out/css-class-crossindex.json" || -e "$out/css-class-crossindex.md" ]]; then
    echo "   FAIL: artifact written despite the syntax failure" >&2
    fail=1
    return
  fi
  if ! grep -q "TSX parse failure" "$TMP_BASE/$label.stderr"; then
    echo "   FAIL: rejection is not reported as a TSX parse failure" >&2
    fail=1
    return
  fi
  if ! grep -q "TS1134" "$TMP_BASE/$label.stderr"; then
    echo "   FAIL: real-parser diagnostic TS1134 not reported" >&2
    fail=1
    return
  fi
  echo "   PASS: exit $rc, no artifact, real-parser diagnostic: $(grep -m1 -o 'TS1134[^ ]* .*' "$TMP_BASE/$label.stderr" | head -c 100)"
}

reject_case tsx "$TSX_VICTIM"
reject_case ts  "$TS_VICTIM"

if [[ "$fail" -ne 0 ]]; then
  echo "INVALID-SYNTAX REJECT TEST: FAILURES PRESENT" >&2
  exit 1
fi
echo "INVALID-SYNTAX REJECT TEST: baseline ok; both injections rejected with nonzero exit, TS1134 reported, no artifact written"
