#!/usr/bin/env bash
# ZSB-F03 provenance mismatch-rejection proof.
#
# Every case must exit NONZERO and write NO output directory/artifact:
#   1. wrong HEAD     — checkout at a different commit than -mailbox-base
#   2. missing input  — mailbox base predates the input artifacts (here: the
#                       last mainline commit before the ZSB-C02 artifact landed)
#   3. dirty tree     — mailbox base checkout with a modified tracked file
#   4. corrupted      — input exists, parses, but declares an incompatible
#                       scoped Go input hash (doctored ZSB-C02 meta)
#   5. malformed      — input blob is not valid JSON (truncated ZSB-C01)
#   6. missing args   — no -mailbox-base/-source-base supplied
#
# All throwaway checkouts and doctored commits live in /tmp clones (shared
# object store); the real repo worktree and its refs are never touched.
#
# Usage: ./gate-test.sh [repo-root]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT=${1:-"$(cd "$TOOL_DIR/../../.." && pwd)"}

MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee
SOURCE_BASE=147231777d3e84e2519df8f27f4166bd506cc8be
C01_PATH=zcode_docs/artifacts/ZSB-C01/references.json
C02_PATH=zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json

TMP=${ZSB_F03_GATE_TMP:-$(mktemp -d)}
cleanup() { rm -rf "$TMP"; }
trap cleanup EXIT

clone_at() {
  local dir=$1 sha=$2
  rm -rf "$dir"
  git clone --quiet --shared --no-checkout "$REPO_ROOT" "$dir"
  git -C "$dir" checkout --quiet --detach "$sha"
}

# the last commit before the C02 artifact existed
INTRODUCED=$(git -C "$REPO_ROOT" log --format=%H -1 --diff-filter=A -- "$C02_PATH")
PRE_C02=$(git -C "$REPO_ROOT" rev-parse "${INTRODUCED}^")
git -C "$REPO_ROOT" cat-file -e "${PRE_C02}:${C02_PATH}" 2>/dev/null \
  && { echo "setup: $C02_PATH unexpectedly exists at $PRE_C02" >&2; exit 1; }

FAILS=0

expect_fail() {
  local label=$1 out=$2; shift 2
  set +e
  "$@" >/dev/null 2>"$TMP/stderr.txt"
  local rc=$?
  set -e
  if [[ -e "$out" ]]; then
    echo "FAIL [$label]: output was written despite rejection: $out" >&2
    FAILS=$((FAILS+1))
  elif [[ $rc -eq 0 ]]; then
    echo "FAIL [$label]: exited 0, expected nonzero" >&2
    FAILS=$((FAILS+1))
  else
    echo "PASS [$label]: exit $rc, no output ($(head -n1 "$TMP/stderr.txt"))"
  fi
}

join() { # join <source> <mailbox-base> <source-base> <out>
  python3 "$TOOL_DIR/join.py" -source "$1" -mailbox-base "$2" -source-base "$3" -out "$4"
}

echo "== case 1: wrong HEAD (checkout at source base, mailbox base declared) =="
clone_at "$TMP/wronghead" "$SOURCE_BASE"
expect_fail "wrong HEAD" "$TMP/out1" \
  join "$TMP/wronghead" "$MAILBOX_BASE" "$SOURCE_BASE" "$TMP/out1"

echo "== case 2: missing input at declared mailbox base (pre-C02 commit) =="
clone_at "$TMP/prec02" "$PRE_C02"
expect_fail "missing input" "$TMP/out2" \
  join "$TMP/prec02" "$PRE_C02" "$SOURCE_BASE" "$TMP/out2"

echo "== case 3: dirty tree at the mailbox base =="
clone_at "$TMP/dirty" "$MAILBOX_BASE"
echo x >> "$TMP/dirty/go.sum"
expect_fail "dirty tree" "$TMP/out3" \
  join "$TMP/dirty" "$MAILBOX_BASE" "$SOURCE_BASE" "$TMP/out3"

echo "== case 4: input declares incompatible scoped Go input hash =="
clone_at "$TMP/doctored" "$MAILBOX_BASE"
python3 - "$TMP/doctored/$C02_PATH" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
d["meta"]["inputs"]["prod_go_files_sha256"] = "0" * 64
open(p, "w").write(json.dumps(d, indent=2) + "\n")
PY
git -C "$TMP/doctored" -c user.name=f03gate -c user.email=f03gate@example.invalid \
  commit --quiet -am "gate-test: doctored C02 input hash (throwaway)"
DOCTORED=$(git -C "$TMP/doctored" rev-parse HEAD)
expect_fail "incompatible hash" "$TMP/out4" \
  join "$TMP/doctored" "$DOCTORED" "$SOURCE_BASE" "$TMP/out4"

echo "== case 5: malformed input JSON (truncated references.json) =="
clone_at "$TMP/malformed" "$MAILBOX_BASE"
head -c 2000 "$TMP/malformed/$C01_PATH" > "$TMP/malformed/tmp" && \
  mv "$TMP/malformed/tmp" "$TMP/malformed/$C01_PATH"
git -C "$TMP/malformed" -c user.name=f03gate -c user.email=f03gate@example.invalid \
  commit --quiet -am "gate-test: truncated C01 input (throwaway)"
MALFORMED=$(git -C "$TMP/malformed" rev-parse HEAD)
expect_fail "malformed JSON" "$TMP/out5" \
  join "$TMP/malformed" "$MALFORMED" "$SOURCE_BASE" "$TMP/out5"

echo "== case 6: missing required args =="
expect_fail "missing args" "$TMP/out6" \
  python3 "$TOOL_DIR/join.py" -source "$TMP/dirty" -out "$TMP/out6"

if [[ $FAILS -ne 0 ]]; then
  echo "gate-test: $FAILS case(s) FAILED" >&2
  exit 1
fi
echo "gate-test: all rejection cases behaved correctly (nonzero exit, no output)"
