#!/usr/bin/env bash
# ZSB-J03 negative gate tests: prove the provenance and structural gates fire
# (exit 1, no output, distinctive GATE FAIL fragment) on tampered inputs.
#
# Each case seeds a task-private throwaway git clone (--shared alternates to
# the real object store, never mutated) detached at the frozen mailbox base,
# applies one targeted tamper, commits it, and runs build.py against the
# tampered HEAD. Cases that target structural gates re-pin the tampered
# input to its new sha256 via --pin so the run reaches the gate under test;
# the digest cases deliberately do NOT re-pin. --pin is used by this test
# harness only, never for real output.
#
# The real worktree is never modified; no fixed/global scratch paths.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"

SCRATCH="$(mktemp -d /tmp/zsb-j03-gatetest.XXXXXX)"
trap 'rm -rf "$SCRATCH"' EXIT

PASS=0; FAIL=0

expect_gate() { # expect_gate <case> <expected-fragment> <repo> [pin args...]
  local case="$1" fragment="$2" repo="$3"; shift 3
  local out="$SCRATCH/out-$case"
  mkdir -p "$out"
  local stderr rc files
  stderr="$(python3 "$TOOL_DIR/build.py" --repo "$repo" --mailbox HEAD \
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

seed_clone() { # seed_clone <dir>
  git clone --quiet --shared --no-checkout "$REPO" "$1" >/dev/null 2>&1
  git -C "$1" checkout --quiet --detach "$MAILBOX"
  git -C "$1" config user.email t@t
  git -C "$1" config user.name zsb-j03-gatetest
}

E03=zcode_docs/artifacts/ZSB-E03/test_references.json
E11=zcode_docs/artifacts/ZSB-E11/test_topology.json
HH=zcode_docs/artifacts/ZSB-H06/helpers.json

pin_args() { # pin_args <repo> <path> -> --pin path=sha
  printf '%s--pin %s=%s' '' "$2" \
    "$(git -C "$1" show "HEAD:$2" | sha256sum | cut -d' ' -f1)"
}

commit_tamper() { # commit_tamper <repo> <msg>
  git -C "$1" add -A
  git -C "$1" commit -qm "$2"
}

# tamper <case> <fragment> <input-path> <mode>
# Applies one JSON surgery to <input-path> inside a fresh seed clone,
# commits it, re-pins it and expects the named gate fragment.
tamper() {
  local case="$1" fragment="$2" path="$3" mode="$4"
  local r="$SCRATCH/r-$case"
  seed_clone "$r"
  if ! python3 - "$r/$path" "$mode" <<'PY'
import json, sys
path, mode = sys.argv[1], sys.argv[2]
d = json.load(open(path))
done = False

def each_ref():
    for dec in d["declarations"]:
        for r in dec["references"]:
            yield dec, r

if mode == "count-drift":
    # silent drop: remove one reference, keep per-declaration and per-file
    # views consistent, leave meta.test_reference_count stale
    for dec, r in each_ref():
        dropped = dec["references"].pop()
        dec["test_reference_count"] -= 1
        for tf in d["test_files"]:
            if tf["file"] == dropped["file"]:
                tf["production_reference_count"] -= 1
        done = True
        break
elif mode == "dup-ref":
    # duplicate reference identity under another declaration
    src = None
    for dec, r in each_ref():
        src = (dec, dict(r))
        break
    for dec, r in each_ref():
        if dec is not src[0] and dec["references"]:
            dec["references"].append(src[1])
            dec["test_reference_count"] += 1
            d["meta"]["test_reference_count"] += 1
            for tf in d["test_files"]:
                if tf["file"] == src[1]["file"]:
                    tf["production_reference_count"] += 1
            done = True
            break
elif mode == "path-drift":
    for dec, r in each_ref():
        r["file"] = "cmd/xnode/zzz_drift_test.go"
        done = True
        break
elif mode == "package-conflict":
    for dec, r in each_ref():
        if r["test_kind"] == "external":
            r["test_package"] = r["package_under_test"]
            done = True
            break
elif mode == "enclosure-disagreement":
    for dec, r in each_ref():
        if r["enclosing_function_kind"] == "test":
            r["enclosing_function"] = r["enclosing_function"] + "X"
            done = True
            break
elif mode == "subtest-name":
    for dec, r in each_ref():
        if r["file"].endswith("store/core/transactor_test.go") and \
           r["enclosing_function_kind"] == "test":
            r["enclosing_function"] = "begin"  # a t.Run literal name
            done = True
            break
elif mode == "unattributable":
    # keep the reference's own file (package identity stays valid) and move
    # its position to that file's first package_top_level reference site,
    # which lies inside no top-level function extent
    ptl = None
    for dec, r in each_ref():
        if r["enclosing_function_kind"] == "package_top_level":
            ptl = (r["file"], r["line"], r["column"])
            break
    if ptl:
        for dec, r in each_ref():
            if r["file"] == ptl[0] and \
               r["enclosing_function_kind"] == "test":
                r["line"], r["column"] = ptl[1], ptl[2]
                done = True
                break
elif mode == "e11-entry-line":
    d["entrypoints"][0]["line"] += 1
    done = True
elif mode == "h06-helper-line":
    d["helpers"][0]["line"] += 1
    done = True
elif mode == "e11-site-col":
    d["run_fuzz_sites"][0]["column"] += 1
    done = True

if not done:
    print(f"tamper mode {mode} matched nothing", file=sys.stderr)
    sys.exit(3)
json.dump(d, open(path, "w"))
PY
  then
    echo "FAIL $case (tamper script error)"
    FAIL=$((FAIL+1))
    return
  fi
  commit_tamper "$r" "$case"
  # shellcheck disable=SC2046
  expect_gate "$case" "$fragment" "$r" $(pin_args "$r" "$path")
}

# --- provenance cases ------------------------------------------------------

mkdir -p "$SCRATCH/notgit"
expect_gate not-git "is not a git work tree" "$SCRATCH/notgit"

seed_clone "$SCRATCH/r2"
out="$SCRATCH/out-wrong-mailbox"; mkdir -p "$out"
stderr="$(python3 "$TOOL_DIR/build.py" --repo "$SCRATCH/r2" \
            --mailbox 64499dfa7abd49c73d9ecd6303c161071d4614cb \
            --out-dir "$out" 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 1 ] && [ "$(ls -A "$out" | wc -l)" -eq 0 ] && \
   printf '%s' "$stderr" | grep -q "GATE FAIL" && \
   printf '%s' "$stderr" | grep -q "blob missing at"; then
  echo "PASS wrong-mailbox -> exit 1, no output, 'blob missing at'"
  PASS=$((PASS+1))
else
  echo "FAIL wrong-mailbox rc=$rc stderr=$stderr"; FAIL=$((FAIL+1))
fi

seed_clone "$SCRATCH/r3"
printf ' ' >> "$SCRATCH/r3/$E03"
commit_tamper "$SCRATCH/r3" digest
expect_gate input-digest "input hash mismatch" "$SCRATCH/r3"

seed_clone "$SCRATCH/r4"
printf ' ' >> "$SCRATCH/r4/$HH"
out="$SCRATCH/out-dirty"; mkdir -p "$out"
stderr="$(python3 "$TOOL_DIR/build.py" --repo "$SCRATCH/r4" \
            --mailbox "$MAILBOX" --out-dir "$out" 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 1 ] && [ "$(ls -A "$out" | wc -l)" -eq 0 ] && \
   printf '%s' "$stderr" | grep -q "GATE FAIL" && \
   printf '%s' "$stderr" | grep -q "working-tree input"; then
  echo "PASS dirty-worktree -> exit 1, no output, 'working-tree input'"
  PASS=$((PASS+1))
else
  echo "FAIL dirty-worktree rc=$rc stderr=$stderr"; FAIL=$((FAIL+1))
fi

# --- structural cases ------------------------------------------------------

tamper count-drift "E03 meta test_reference_count" "$E03" count-drift
tamper dup-ref "duplicate E03 reference identity" "$E03" dup-ref
tamper path-drift "reference path outside the frozen test scope" "$E03" path-drift
tamper package-conflict "package derivation conflict" "$E03" package-conflict
tamper enclosure-disagreement "enclosure identity disagreement" "$E03" enclosure-disagreement
tamper subtest-name "enclosure identity disagreement" "$E03" subtest-name
tamper unattributable "resolves to no top-level function" "$E03" unattributable
tamper e11-entry-line "H06/E11 entrypoint identity sets disagree" "$E11" e11-entry-line
tamper h06-helper-line "helper declared-name position mismatch" "$HH" h06-helper-line
tamper e11-site-col "run/fuzz site position check failed" "$E11" e11-site-col

echo "----"
echo "gate-test: PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
exit 0
