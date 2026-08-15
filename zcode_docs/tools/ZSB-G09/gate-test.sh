#!/usr/bin/env bash
# ZSB-G09 provenance mismatch-rejection proof.
#
# Every case must exit NONZERO and write NO output directory/artifact:
#   1. wrong HEAD      — checkout at a different commit than -mailbox-base
#   2. missing input   — a mailbox base that predates one of the five frozen
#                        input artifacts
#   3. dirty tree      — mailbox base checkout with a modified tracked file
#   4. hash mismatch   — input exists and parses but one byte differs from
#                        the frozen Issue #512 SHA-256 (doctored B01 row)
#   5. malformed JSON  — truncated ZSB-B08 commit_pr_map.json
#   6. malformed TSV   — ragged ZSB-B07 row (wrong field count)
#   7. join integrity  — doctored pr_to_commits.json edge (a sha listed
#                        under a PR the commit map does not declare for it)
#   8. missing args    — no -mailbox-base/-source-base supplied
#
# All throwaway checkouts and doctored commits live in a task-private
# mktemp -d scratch (shared-object-store clones); the real repo worktree and
# its refs are never touched.
#
# Usage: ./gate-test.sh [repo-root]
# Env:   ZSB_G09_GATE_TMP  scratch dir (default $(mktemp -d), removed on EXIT)
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT=${1:-"$(cd "$TOOL_DIR/../../.." && pwd)"}

MAILBOX_BASE=ca797b86661a501ec52a2206d69280186d3ec42c
SOURCE_BASE=64499dfa7abd49c73d9ecd6303c161071d4614cb

B01_PATH=zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv
B07_PATH=zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv
CPM_PATH=zcode_docs/artifacts/ZSB-B08/commit_pr_map.json
P2C_PATH=zcode_docs/artifacts/ZSB-B08/pr_to_commits.json
VER_PATH=zcode_docs/artifacts/ZSB-B08/verification.json

TMP=${ZSB_G09_GATE_TMP:-$(mktemp -d)}
cleanup() { rm -rf "$TMP"; }
trap cleanup EXIT

clone_at() {
  local dir=$1 sha=$2
  rm -rf "$dir"
  git clone --quiet --shared --no-checkout "$REPO_ROOT" "$dir"
  git -C "$dir" checkout --quiet --detach "$sha"
}

commit_doctored() { # commit_doctored <clone-dir> <msg>
  git -C "$1" -c user.name=g09gate -c user.email=g09gate@example.invalid \
    commit --quiet -am "$2 (throwaway)"
  git -C "$1" rev-parse HEAD
}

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

echo "== case 2: missing input at declared mailbox base (pre-ZSB-B08 commit) =="
# the last of the five inputs to land; its parent cannot carry all inputs
LATEST_INTRO=$(for p in "$B01_PATH" "$B07_PATH" "$CPM_PATH" "$P2C_PATH" "$VER_PATH"; do
  git -C "$REPO_ROOT" log --format=%H -1 --diff-filter=A -- "$p"
done | sort -u | while read -r sha; do
  printf '%s %s\n' "$(git -C "$REPO_ROOT" log -1 --format=%cI "$sha")" "$sha"
done | sort | tail -1 | cut -d' ' -f2)
PRE_INPUTS=$(git -C "$REPO_ROOT" rev-parse "${LATEST_INTRO}^")
git -C "$REPO_ROOT" cat-file -e "${PRE_INPUTS}:${VER_PATH}" 2>/dev/null \
  && { echo "setup: $VER_PATH unexpectedly exists at $PRE_INPUTS" >&2; exit 1; }
clone_at "$TMP/preinputs" "$PRE_INPUTS"
expect_fail "missing input" "$TMP/out2" \
  join "$TMP/preinputs" "$PRE_INPUTS" "$SOURCE_BASE" "$TMP/out2"

echo "== case 3: dirty tree at the mailbox base =="
clone_at "$TMP/dirty" "$MAILBOX_BASE"
echo x >> "$TMP/dirty/go.sum"
expect_fail "dirty tree" "$TMP/out3" \
  join "$TMP/dirty" "$MAILBOX_BASE" "$SOURCE_BASE" "$TMP/out3"

echo "== case 4: input hash mismatch (extra doctored B01 row) =="
clone_at "$TMP/doctored" "$MAILBOX_BASE"
printf '100644\tblob\t%s\t1\tzsb-g09-doctor.txt\n' \
  "0000000000000000000000000000000000000001" \
  >> "$TMP/doctored/$B01_PATH"
DOCTORED=$(commit_doctored "$TMP/doctored" "gate-test: doctored B01 manifest")
expect_fail "hash mismatch" "$TMP/out4" \
  join "$TMP/doctored" "$DOCTORED" "$SOURCE_BASE" "$TMP/out4"

echo "== case 5: malformed JSON (truncated commit_pr_map.json) =="
clone_at "$TMP/malformed" "$MAILBOX_BASE"
head -c 2000 "$TMP/malformed/$CPM_PATH" > "$TMP/malformed/tmp" && \
  mv "$TMP/malformed/tmp" "$TMP/malformed/$CPM_PATH"
MALFORMED=$(commit_doctored "$TMP/malformed" "gate-test: truncated B08 commit map")
expect_fail "malformed JSON" "$TMP/out5" \
  join "$TMP/malformed" "$MALFORMED" "$SOURCE_BASE" "$TMP/out5"

echo "== case 6: malformed TSV (ragged B07 row) =="
clone_at "$TMP/ragged" "$MAILBOX_BASE"
printf 'cmd/xnode/ragged.go\tdeadbeef\n' >> "$TMP/ragged/$B07_PATH"
RAGGED=$(commit_doctored "$TMP/ragged" "gate-test: ragged B07 row")
expect_fail "malformed TSV" "$TMP/out6" \
  join "$TMP/ragged" "$RAGGED" "$SOURCE_BASE" "$TMP/out6"

echo "== case 7: inconsistent B08 PR edge (sha moved to a foreign PR) =="
clone_at "$TMP/edges" "$MAILBOX_BASE"
python3 - "$TMP/edges/$P2C_PATH" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
# move the newest commit of PR 336 under PR 100 -> contradicts commit_pr_map
sha = d["336"][0]["sha"]
d["100"].append(d["336"].pop(0))
open(p, "w").write(json.dumps(d, indent=2) + "\n")
sys.stderr.write("moved %s from PR 336 to PR 100\n" % sha)
PY
EDGES=$(commit_doctored "$TMP/edges" "gate-test: doctored B08 PR edge")
expect_fail "join integrity" "$TMP/out7" \
  join "$TMP/edges" "$EDGES" "$SOURCE_BASE" "$TMP/out7"

echo "== case 8: missing required args =="
expect_fail "missing args" "$TMP/out8" \
  python3 "$TOOL_DIR/join.py" -source "$TMP/dirty" -out "$TMP/out8"

# Cases 9-11 exercise the DEEP gate layers (TSV/JSON structure parsing, B08
# edge cross-checks) that sit AFTER the frozen-hash check.  Because Issue
# #512 pins every input SHA-256, any mutated input is already rejected at
# the hash gate (cases 4-7); to still PROVE the deeper layers reject, these
# cases run the unmodified join.py through join.main() with only the
# EXPECTED_SHA256 table patched to the doctored blob digests.  Every other
# check (workspace, parse, consistency, reconciliation) runs fully live.
deep_join() { # deep_join <clone-dir> <path-to-patch> <out>
  local dir=$1 patch_path=$2 out=$3
  python3 - "$TOOL_DIR/join.py" "$dir" "$patch_path" "$out" <<'PY'
import hashlib, sys, os
tool, source, patch_path, out = sys.argv[1:5]
sys.path.insert(0, os.path.dirname(tool))
import join  # noqa: E402
with open(os.path.join(source, patch_path), "rb") as fh:
    join.EXPECTED_SHA256[patch_path] = hashlib.sha256(fh.read()).hexdigest()
sys.argv = ["join.py", "-source", source,
            "-mailbox-base", join.git(source, "rev-parse", "HEAD").strip().decode(),
            "-source-base", join.SOURCE_BASE, "-out", out]
join.main()
PY
}

echo "== case 9 (deep): ragged B07 row rejected by the TSV parser =="
clone_at "$TMP/deep7" "$MAILBOX_BASE"
printf 'cmd/xnode/ragged.go\tdeadbeef\n' >> "$TMP/deep7/$B07_PATH"
DEEP7=$(commit_doctored "$TMP/deep7" "gate-test: ragged B07 row (deep)")
expect_fail "ragged B07 TSV (deep)" "$TMP/out9" \
  deep_join "$TMP/deep7" "$B07_PATH" "$TMP/out9"

echo "== case 10 (deep): doctored declared B07 path_count rejected =="
clone_at "$TMP/deep8" "$MAILBOX_BASE"
sed -i 's/^# path_count=348$/# path_count=347/' "$TMP/deep8/$B07_PATH"
DEEP8=$(commit_doctored "$TMP/deep8" "gate-test: wrong B07 path_count (deep)")
expect_fail "B07 declared count (deep)" "$TMP/out10" \
  deep_join "$TMP/deep8" "$B07_PATH" "$TMP/out10"

echo "== case 11 (deep): inconsistent B08 PR edge rejected by the cross-check =="
clone_at "$TMP/deep9" "$MAILBOX_BASE"
python3 - "$TMP/deep9/$P2C_PATH" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
sha = d["336"][0]["sha"]
d["100"].append(d["336"].pop(0))
open(p, "w").write(json.dumps(d, indent=2) + "\n")
sys.stderr.write("moved %s from PR 336 to PR 100\n" % sha)
PY
DEEP9=$(commit_doctored "$TMP/deep9" "gate-test: doctored B08 PR edge (deep)")
expect_fail "B08 PR edge (deep)" "$TMP/out11" \
  deep_join "$TMP/deep9" "$P2C_PATH" "$TMP/out11"

if [[ $FAILS -ne 0 ]]; then
  echo "gate-test: $FAILS case(s) FAILED" >&2
  exit 1
fi
echo "gate-test: all rejection cases behaved correctly (nonzero exit, no output)"
