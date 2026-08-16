#!/usr/bin/env bash
# ZSB-K02 negative gate tests: prove the provenance and structural gates fire
# (exit 1, no output, distinctive GATE FAIL fragment) on tampered inputs.
#
# Each case seeds a task-private throwaway git clone (--shared alternates to
# the real object store, never mutated) detached at the frozen mailbox base
# eb03d87a..., applies one targeted tamper, commits it, and runs build.py
# against the tampered HEAD. Cases that target structural gates re-pin the
# tampered input to its new sha256 via --pin so the run reaches the gate
# under test; the digest cases deliberately do NOT re-pin. --pin is used by
# this test harness only, never for real output.
#
# Covered tamper classes (Issue #579 minimum proof):
#   wrong hash        : input-digest, dirty-worktree, wrong-mailbox
#   parse anomaly     : parse-error, duplicate-json-key
#   universe drift    : j01-key-drift, j01-count-drift
#   duplicated record : duplicate-json-key, dup-ref, dup-entrypoint
#   dropped record    : j03-count-drift (stale per-neighborhood count),
#                       helper-count-drift, dropped-neighborhood
#   silent drop       : the stale-count views above (partition gate)
#   ambiguous identity: canonical-position conflict (declaration line
#                       tampered while the 4-field identity still matches)
#   identity drift    : referenced-identifier, ref-file-drift,
#                       entrypoint-kind-drift, package-conflict,
#                       ref-order-drift
#
# The real worktree is never modified; no fixed/global scratch paths.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"

SCRATCH="$(mktemp -d /tmp/zsb-k02-gatetest.XXXXXX)"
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
  git -C "$1" config user.name zsb-k02-gatetest
}

JT=zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json
JH=zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json
J1=zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json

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

def refs():
    for nb in d["neighborhoods"]:
        for r in nb["production_references"]:
            yield nb, r

if mode == "j03-count-drift" or mode == "helper-count-drift":
    # silent drop: remove one reference, leave the per-neighborhood count stale
    for nb, r in refs():
        nb["production_references"].pop()
        done = True
        break
elif mode == "dup-ref":
    # duplicate reference-site identity (count kept consistent and the copy
    # inserted next to the original so the identity-uniqueness gate is what
    # fires, not the order gate)
    for nb, r in refs():
        rl = nb["production_references"]
        i = rl.index(r)
        rl.insert(i + 1, json.loads(json.dumps(r)))
        nb["production_reference_count"] += 1
        done = True
        break
elif mode == "dropped-neighborhood":
    d["neighborhoods"].pop()
    done = True
elif mode == "dup-entrypoint":
    d["neighborhoods"].append(json.loads(json.dumps(d["neighborhoods"][0])))
    d["neighborhood_count"] += 1
    done = True
elif mode == "canonical-position-conflict":
    # attached func reference: 4-field identity still matches a J01 callable,
    # declaration position no longer does -> hard stop, never silent non-join
    for nb, r in refs():
        if r["production_declaration"]["kind"] == "func":
            r["production_declaration"]["declaration_line"] += 1
            done = True
            break
elif mode == "referenced-identifier":
    for nb, r in refs():
        r["source_position_check"]["referenced_identifier"] = "zzzDrift"
        done = True
        break
elif mode == "ref-file-drift":
    # rewrite the file of EVERY reference in the first neighborhood (all
    # references of one neighborhood share its file, so the frozen order is
    # preserved and the missing-blob gate is what fires)
    for r in d["neighborhoods"][0]["production_references"]:
        r["reference"]["file"] = "cmd/xnode/zzz_drift_test.go"
    done = True
elif mode == "entrypoint-kind-drift":
    d["neighborhoods"][0]["entrypoint"]["kind"] = "helper"
    done = True
elif mode == "package-conflict":
    for nb, r in refs():
        r["reference"]["test_package"] += "_x"
        done = True
        break
elif mode == "ref-order-drift":
    for nb, r in refs():
        rl = nb["production_references"]
        if len(rl) >= 2 and rl[0]["reference"]["line"] != rl[1]["reference"]["line"]:
            rl[0], rl[1] = rl[1], rl[0]
            done = True
            break
elif mode == "j01-key-drift":
    k = next(iter(d["callable_neighborhoods"]))
    d["callable_neighborhoods"][k]["canonical"]["position"]["line"] += 1
    done = True
elif mode == "j01-count-drift":
    d["counts"]["by_kind"]["func"] -= 1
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

# text tamper that json.dump cannot express (duplicate object key)
tamper_text() { # tamper_text <case> <fragment> <path> <python-text-mode>
  local case="$1" fragment="$2" path="$3" tmode="$4"
  local r="$SCRATCH/r-$case"
  seed_clone "$r"
  if ! python3 - "$r/$path" "$tmode" <<'PY'
import sys
path, tmode = sys.argv[1], sys.argv[2]
text = open(path, encoding="utf-8").read()
if tmode == "dup-key":
    needle = '"generator": "zcode_docs/tools/ZSB-J01"'
    if text.count(needle) != 1:
        print("dup-key needle not unique", file=sys.stderr); sys.exit(3)
    text = text.replace(
        needle, needle + ', "generator": "zcode_docs/tools/ZSB-J01"', 1)
elif tmode == "parse-error":
    text = "not json at all"
open(path, "w", encoding="utf-8").write(text)
PY
  then
    echo "FAIL $case (text tamper script error)"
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
printf ' ' >> "$SCRATCH/r3/$JT"
commit_tamper "$SCRATCH/r3" digest
expect_gate input-digest "input hash mismatch" "$SCRATCH/r3"

seed_clone "$SCRATCH/r4"
printf ' ' >> "$SCRATCH/r4/$J1"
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

# --- parse gates ------------------------------------------------------------

tamper_text parse-error "does not parse as JSON" "$JT" parse-error
tamper_text duplicate-json-key "duplicate object key" "$J1" dup-key

# --- ZSB-J01 universe gates --------------------------------------------------

tamper j01-key-drift "canonical key rebuild mismatch" "$J1" j01-key-drift
tamper j01-count-drift "counts.by_kind drift" "$J1" j01-count-drift

# --- ZSB-J03 structural gates -------------------------------------------------

tamper j03-count-drift "production_reference_count drift" "$JT" j03-count-drift
tamper helper-count-drift "production_reference_count drift" "$JH" helper-count-drift
tamper dup-ref "duplicate ZSB-J03 test reference-site identity" "$JT" dup-ref
tamper dropped-neighborhood "neighborhood_count drift" "$JT" dropped-neighborhood
tamper dup-entrypoint "duplicate ZSB-J03 test enclosure identity" "$JT" dup-entrypoint
tamper canonical-position-conflict "canonical-position conflict" "$JT" canonical-position-conflict
tamper referenced-identifier "referenced_identifier disagrees" "$JT" referenced-identifier
tamper ref-file-drift "blob missing at" "$JT" ref-file-drift
tamper entrypoint-kind-drift "entrypoint kind rule disagreement" "$JT" entrypoint-kind-drift
tamper package-conflict "reference package identity disagrees" "$JT" package-conflict
tamper ref-order-drift "reference order drift" "$JT" ref-order-drift

echo "----"
echo "gate-test: PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
exit 0
