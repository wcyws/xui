#!/usr/bin/env bash
# ZSB-K06 negative gate tests: prove the provenance and structural gates
# FIRE on tampered inputs (exit 1, no output, distinctive GATE FAIL
# fragment), and that a near-miss repository path NEVER joins (behavioral
# case: the tampered build must succeed and route the affected records to
# unmatched.json with explicit reasons).
#
# Tampered inputs live ONLY in task-private throwaway temp dirs, are fed
# through build.py's --override PATH=FILE / --repin PATH=SHA256 hooks
# (which exist ONLY for this harness, never for real output), and are
# re-pinned to their tampered sha256 so the run reaches the gate under
# test. The digest case deliberately does NOT re-pin. The real worktree
# is never modified; no fixed/global scratch paths.
#
# Usage: gate-test.sh [<repo-checkout>] [<mailbox-commit>]
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"

TEST_ART="zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json"
HELPER_ART="zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json"
J05_ART="zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"

SCRATCH="$(mktemp -d /tmp/zsb-k06-gatetest.XXXXXX)"
trap 'rm -rf "$SCRATCH"' EXIT

PASS=0; FAIL=0

expect_gate() { # expect_gate <case> <expected-fragment> [extra args...]
  local case="$1" fragment="$2"; shift 2
  local out="$SCRATCH/out-$case"
  mkdir -p "$out"
  local stderr rc files
  stderr="$(python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
              --out-dir "$out" "$@" 2>&1 >/dev/null)"; rc=$?
  files="$(ls -A "$out" | wc -l)"
  if [ "$rc" -eq 1 ] && [ "$files" -eq 0 ] && \
     printf '%s' "$stderr" | grep -q "GATE FAIL" && \
     printf '%s' "$stderr" | grep -q "$fragment"; then
    echo "PASS $case -> exit 1, no output, gate message matches '$fragment'"
    PASS=$((PASS+1))
  else
    echo "FAIL $case rc=$rc files=$files stderr=$stderr"
    FAIL=$((FAIL+1))
  fi
}

extract() { # extract <artifact-path> <temp-name>
  git -C "$REPO" cat-file "blob" "$MAILBOX:$1" >"$SCRATCH/$2"
}

# Tamper one input with a python surgery and expect the named gate.
# tamper <case> <fragment> <artifact> <temp-name> <mode>
tamper() {
  local case="$1" fragment="$2" artifact="$3" tmp="$4" mode="$5"
  extract "$artifact" "$tmp"
  if ! MODE="$mode" python3 - "$SCRATCH/$tmp" "$artifact" <<'PY'
import json, os, sys
path, artifact = sys.argv[1], sys.argv[2]
mode = os.environ["MODE"]
if mode == "dup-test-neighborhood":
    # keep the totals self-consistent (418) so the run reaches the
    # duplicate-identity gate: replace the last record with a copy of the
    # first
    d = json.load(open(path))
    d["neighborhoods"][-1] = d["neighborhoods"][0]
elif mode == "drop-test-consistent":
    d = json.load(open(path))
    d["neighborhoods"].pop()
    d["neighborhood_count"] -= 1
elif mode == "drop-test-stale-count":
    d = json.load(open(path))
    d["neighborhoods"].pop()
elif mode == "prod-count-drift":
    d = json.load(open(path))
    d["neighborhoods"][0]["production_reference_count"] += 1
elif mode == "near-miss-entry-file":
    # case near-miss that passes the clean-path and *_test.go sanity
    # checks; the frozen references still name cmd/xnode/cli_test.go, so
    # the enclosure agreement gate must fire
    d = json.load(open(path))
    d["neighborhoods"][0]["entrypoint"]["file"] = \
        "cmd/xnode/CLI_test.go"
elif mode == "dup-helper-neighborhood":
    d = json.load(open(path))
    d["neighborhoods"][-1] = d["neighborhoods"][0]
elif mode == "j05-drop-path":
    d = json.load(open(path))
    del d["paths"]["cmd/xnode/cli_test.go"]
    d["counts"]["union_paths"] -= 1
    json.dump(d, open(path, "w"), sort_keys=True, indent=2)
    sys.exit(0)
else:
    sys.exit(3)
json.dump(d, open(path, "w"), sort_keys=True, indent=2)
PY
  then
    echo "FAIL $case (tamper script error)"
    FAIL=$((FAIL+1))
    return
  fi
  local newhash
  newhash="$(sha256sum "$SCRATCH/$tmp" | cut -d' ' -f1)"
  expect_gate "$case" "$fragment" \
      --override "$artifact=$SCRATCH/$tmp" --repin "$artifact=$newhash"
}

# --- provenance cases ------------------------------------------------------

out="$SCRATCH/out-notgit"; mkdir -p "$out" "$SCRATCH/notgit"
stderr="$(python3 "$TOOL_DIR/build.py" --repo "$SCRATCH/notgit" \
            --mailbox "$MAILBOX" --out-dir "$out" 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 1 ] && [ "$(ls -A "$out" | wc -l)" -eq 0 ] && \
   printf '%s' "$stderr" | grep -q "GATE FAIL" && \
   printf '%s' "$stderr" | grep -q "not a git work tree"; then
  echo "PASS not-git -> exit 1, no output, 'not a git work tree'"
  PASS=$((PASS+1))
else
  echo "FAIL not-git rc=$rc stderr=$stderr"; FAIL=$((FAIL+1))
fi

expect_gate wrong-mailbox "blob missing at" --mailbox \
    "64499dfa7abd49c73d9ecd6303c161071d4614cb"

extract "$J05_ART" j05-digest.json
printf ' ' >>"$SCRATCH/j05-digest.json"
expect_gate input-digest "input hash mismatch" \
    --override "$J05_ART=$SCRATCH/j05-digest.json"

# dirty working tree at the mailbox base (shared throwaway clone)
git clone --quiet --shared --no-checkout "$REPO" \
    "$SCRATCH/dirtyclone" >/dev/null 2>&1
git -C "$SCRATCH/dirtyclone" checkout --quiet --detach "$MAILBOX"
printf ' ' >>"$SCRATCH/dirtyclone/$J05_ART"
out="$SCRATCH/out-dirty"; mkdir -p "$out"
stderr="$(python3 "$TOOL_DIR/build.py" --repo "$SCRATCH/dirtyclone" \
            --mailbox "$MAILBOX" --out-dir "$out" 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 1 ] && [ "$(ls -A "$out" | wc -l)" -eq 0 ] && \
   printf '%s' "$stderr" | grep -q "GATE FAIL" && \
   printf '%s' "$stderr" | grep -q "working-tree input"; then
  echo "PASS dirty-worktree -> exit 1, no output, 'working-tree input'"
  PASS=$((PASS+1))
else
  echo "FAIL dirty-worktree rc=$rc stderr=$stderr"; FAIL=$((FAIL+1))
fi

# --- structural cases (re-pinned so the run reaches the gate) --------------

tamper dup-test-neighborhood "duplicate entrypoint identity" \
    "$TEST_ART" t1.json dup-test-neighborhood
tamper drop-test-consistent "test neighborhood total drift" \
    "$TEST_ART" t2.json drop-test-consistent
tamper drop-test-stale-count "test neighborhood_count drift" \
    "$TEST_ART" t3.json drop-test-stale-count
tamper prod-count-drift "production_reference_count drift" \
    "$TEST_ART" t4.json prod-count-drift
tamper near-miss-entry-file "reference file disagreement" \
    "$TEST_ART" t5.json near-miss-entry-file
tamper dup-helper-neighborhood "duplicate helper identity" \
    "$HELPER_ART" t6.json dup-helper-neighborhood
tamper j05-drop-path "J05 paths universe drift" \
    "$J05_ART" t7.json j05-drop-path

# duplicate JSON object key in the raw J05 bytes (text-level surgery)
extract "$J05_ART" j05-dupkey.json
if MODE=x python3 - "$SCRATCH/j05-dupkey.json" <<'PY'
import json, sys
path = sys.argv[1]
raw = open(path).read()
anchor = '  "paths": {\n'
if raw.count(anchor) != 1:
    sys.exit(3)
d = json.loads(raw)
first_key = next(iter(sorted(d["paths"])))
compact = json.dumps(d["paths"][first_key], sort_keys=True,
                     separators=(",", ":"))
open(path, "w").write(raw.replace(
    anchor,
    anchor + '    "%s": %s,\n' % (first_key, compact), 1))
PY
then
  newhash="$(sha256sum "$SCRATCH/j05-dupkey.json" | cut -d' ' -f1)"
  expect_gate j05-duplicate-key "duplicate object key" \
      --override "$J05_ART=$SCRATCH/j05-dupkey.json" \
      --repin "$J05_ART=$newhash"
else
  echo "FAIL j05-duplicate-key (surgery error)"; FAIL=$((FAIL+1))
fi

# --- behavioral case: a near-miss J05 path key must NOT join ---------------
# Renaming the J05 key for cmd/xnode/cli_test.go (cli_test.go ->
# cli_test.gox) must succeed the build and route exactly the cli_test.go
# neighborhoods to unmatched.json with explicit reasons; the near-miss key
# must never appear as joined.
tamper_out="$SCRATCH/out-near-miss"
mkdir -p "$tamper_out"
extract "$J05_ART" j05-nearmiss.json
python3 - "$SCRATCH/j05-nearmiss.json" <<'PY'
import json, sys
d = json.load(open(sys.argv[1]))
rec = d["paths"].pop("cmd/xnode/cli_test.go")
d["paths"]["cmd/xnode/cli_test.gox"] = rec
d["counts"]["union_paths"] = len(d["paths"])
json.dump(d, open(sys.argv[1], "w"), sort_keys=True, indent=2)
PY
newhash="$(sha256sum "$SCRATCH/j05-nearmiss.json" | cut -d' ' -f1)"
exp_test=$(git -C "$REPO" cat-file "blob" "$MAILBOX:$TEST_ART" | python3 -c \
    'import json,sys; d=json.load(sys.stdin); print(sum(1 for n in d["neighborhoods"] if n["entrypoint"]["file"]=="cmd/xnode/cli_test.go"))')
exp_helper=$(git -C "$REPO" cat-file "blob" "$MAILBOX:$HELPER_ART" | python3 -c \
    'import json,sys; d=json.load(sys.stdin); print(sum(1 for n in d["neighborhoods"] if n["helper"]["file"]=="cmd/xnode/cli_test.go"))')
if python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
     --out-dir "$tamper_out" \
     --override "$J05_ART=$SCRATCH/j05-nearmiss.json" \
     --repin "$J05_ART=$newhash" >/dev/null 2>"$SCRATCH/err-nearmiss"; then
  if MODE=check ET="$exp_test" EH="$exp_helper" python3 - "$tamper_out" <<'PY'
import json, os, sys
out = sys.argv[1]
exp_test, exp_helper = int(os.environ["ET"]), int(os.environ["EH"])
u = json.load(open(os.path.join(out, "unmatched.json")))
t = json.load(open(os.path.join(out, "test_path_history.json")))
h = json.load(open(os.path.join(out, "helper_path_history.json")))
p = json.load(open(os.path.join(out, "referenced_production_paths.json")))
s = json.load(open(os.path.join(out, "summary.json")))
assert u["counts"]["test_entrypoint_file"] == exp_test, u["counts"]
assert u["counts"]["helper_file"] == exp_helper, u["counts"]
assert u["counts"]["production_reference_path"] == 0, u["counts"]
assert u["unmatched_count"] == exp_test + exp_helper
assert all(r["path"] == "cmd/xnode/cli_test.go" for r in u["unmatched"])
assert all("no ZSB-J05 paths key" in r["reason"] for r in u["unmatched"])
assert t["joined_count"] == 418 - exp_test, t["joined_count"]
assert h["joined_count"] == 145 - exp_helper, h["joined_count"]
assert p["joined_count"] == 70, p["joined_count"]
joined_paths = {n["path_history_navigation"]["path"]
                for n in t["neighborhoods"] + h["neighborhoods"]}
joined_paths |= {r["path"] for r in p["paths"]}
assert "cmd/xnode/cli_test.gox" not in joined_paths
assert "cmd/xnode/cli_test.go" not in joined_paths
sc = s["counts"]
assert sc["j03_test_neighborhoods"]["joined"] + \
       sc["j03_test_neighborhoods"]["unmatched"] == 418
assert sc["j03_helper_neighborhoods"]["joined"] + \
       sc["j03_helper_neighborhoods"]["unmatched"] == 145
PY
  then
    echo "PASS near-miss-j05-key -> build succeeds, $exp_test test + " \
         "$exp_helper helper records unmatched with reasons, " \
         "cli_test.gox never joins"
    PASS=$((PASS+1))
  else
    echo "FAIL near-miss-j05-key (near-miss joined or wrong accounting)"
    FAIL=$((FAIL+1))
  fi
else
  echo "FAIL near-miss-j05-key (build rejected a legitimate unmatched " \
       "case): $(head -c 200 "$SCRATCH/err-nearmiss")"
  FAIL=$((FAIL+1))
fi

# --- control: clean build must succeed and write all five outputs ----------

out="$SCRATCH/out-control"; mkdir -p "$out"
if python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
     --out-dir "$out" >/dev/null 2>"$SCRATCH/err-control" && \
   [ "$(ls -1 "$out" | wc -l)" -eq 5 ]; then
  echo "PASS clean-control -> 5 outputs written"
  PASS=$((PASS+1))
else
  echo "FAIL clean-control: $(head -c 200 "$SCRATCH/err-control")"
  FAIL=$((FAIL+1))
fi

echo "----"
echo "gate-test: PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
exit 0
