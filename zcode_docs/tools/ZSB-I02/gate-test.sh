#!/usr/bin/env bash
# ZSB-I02 negative gate tests: prove every stop condition fires with exit 1
# and NO output. Uses only task-private mktemp scratch clones (the real
# worktree is never modified).
#
# Cases:
#  1 input drift (tampered copy committed in a scratch clone) -> hash pin fires
#  2 missing input (git rm in a scratch clone)                 -> loader fires
#  3 unknown mailbox commit                                   -> loader fires
#  4 duplicate key inside an input object namespace           -> parse gate
#  5 canonical-position conflict (same key, different position across inputs):
#    5a method receiver_type_declaration fact vs the ZSB-H10 spine
#    5b joined satisfaction-pair type-side fact vs the ZSB-H10 spine
#  6 key-reconstruction failure (canonical block disagrees with its own key)
#
# Cases 1-3 run join.py end-to-end and additionally assert the out-dir stays
# empty (no partial output). Cases 4-6 drive the gate code paths directly on
# tampered copies of the real frozen bytes (hash pins fire first end-to-end,
# which is exactly what case 1 proves).
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"
H02_PATH="zcode_docs/artifacts/ZSB-H02/construction_sites.json"
H10_PATH="zcode_docs/artifacts/ZSB-H10/declarations_provenance.json"

FAILURES=0
note() { printf '%s\n' "$*"; }
expect_fail() { # expect_fail <case> <out-dir> <cmd...>
  local case_name="$1"; shift
  local out_dir="$1"; shift
  local stderr
  stderr="$(mktemp)"
  if "$@" > /dev/null 2>"$stderr"; then
    note "FAIL [$case_name]: command unexpectedly succeeded"; FAILURES=1; return
  fi
  if ! grep -q "GATE FAIL" "$stderr"; then
    note "FAIL [$case_name]: no GATE FAIL diagnostic"; note "$(head -3 "$stderr")"; FAILURES=1; return
  fi
  if [ -e "$out_dir" ] && [ -n "$(ls -A "$out_dir" 2>/dev/null)" ]; then
    note "FAIL [$case_name]: output written despite gate"; FAILURES=1; return
  fi
  note "PASS [$case_name]: exit 1, no output -- $(head -1 "$stderr" | cut -c1-140)"
  rm -f "$stderr"
}

SCRATCH="$(mktemp -d)"
trap 'rm -rf "$SCRATCH"' EXIT

# --- case 1: input drift (tampered copy committed) -------------------------
CLONE1="$SCRATCH/drift"
git clone -q --no-local "$REPO" "$CLONE1"
git -C "$CLONE1" checkout -q --detach "$MAILBOX"
python3 - "$CLONE1/$H02_PATH" <<'PY'
import sys
p = sys.argv[1]
with open(p, "rb") as fh:
    raw = fh.read()
tampered = raw.replace(b'"static_type": "install.InitNodeConfig"',
                       b'"static_type": "install.InitNodeConfigX"', 1)
assert tampered != raw, "tamper anchor not found"
with open(p, "wb") as fh:
    fh.write(tampered)
PY
git -C "$CLONE1" add "$H02_PATH"
git -C "$CLONE1" -c user.name=zsb-i02-gate -c user.email=zsb-i02-gate@invalid \
  commit -qm "tamper: input drift"
TAMPERED_SHA="$(git -C "$CLONE1" rev-parse HEAD)"
OUT1="$SCRATCH/out1"; mkdir -p "$OUT1"
expect_fail "input drift (tampered copy committed)" "$OUT1" \
  python3 "$TOOL_DIR/join.py" --repo "$CLONE1" --mailbox "$TAMPERED_SHA" --out-dir "$OUT1"

# --- case 2: missing input ---------------------------------------------------
CLONE2="$SCRATCH/missing"
git clone -q --no-local "$REPO" "$CLONE2"
git -C "$CLONE2" checkout -q --detach "$MAILBOX"
git -C "$CLONE2" rm -q "$H10_PATH"
git -C "$CLONE2" -c user.name=zsb-i02-gate -c user.email=zsb-i02-gate@invalid \
  commit -qm "remove: one frozen input"
MISSING_SHA="$(git -C "$CLONE2" rev-parse HEAD)"
OUT2="$SCRATCH/out2"; mkdir -p "$OUT2"
expect_fail "missing input" "$OUT2" \
  python3 "$TOOL_DIR/join.py" --repo "$CLONE2" --mailbox "$MISSING_SHA" --out-dir "$OUT2"

# --- case 3: unknown mailbox commit -----------------------------------------
OUT3="$SCRATCH/out3"; mkdir -p "$OUT3"
expect_fail "unknown mailbox commit" "$OUT3" \
  python3 "$TOOL_DIR/join.py" --repo "$REPO" \
  --mailbox 0000000000000000000000000000000000000000 --out-dir "$OUT3"

# --- cases 4-6: gate code paths on tampered copies of the real bytes --------
PYHARNESS="$SCRATCH/harness.py"
cat > "$PYHARNESS" <<'PY'
import importlib.util
import json
import subprocess
import sys

spec = importlib.util.spec_from_file_location("zsb_i02_join", sys.argv[1])
join = importlib.util.module_from_spec(spec)
spec.loader.exec_module(join)

repo, mailbox, case = sys.argv[2], sys.argv[3], sys.argv[4]
raw = join.load_pinned_inputs(repo, mailbox)

if case == "duplicate-key":
    # duplicate a site key inside the construction_sites object
    key = b'"cmd/xnode/bootstrap.go:69:10": {'
    anchor = b'"cmd/xnode/bootstrap.go:69:10": null,\n    '
    tampered = raw["zcode_docs/artifacts/ZSB-H02/construction_sites.json"].replace(
        key, anchor + key, 1)
    assert tampered != raw["zcode_docs/artifacts/ZSB-H02/construction_sites.json"]
    raw["zcode_docs/artifacts/ZSB-H02/construction_sites.json"] = tampered
    try:
        join.parse_inputs(raw)
    except join.GateError as exc:
        assert "duplicate key" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "position-conflict":
    # same canonical receiver-type key, differing position across inputs:
    # tamper only the H05 method's receiver_type_declaration position fact
    parsed = join.parse_inputs(raw)
    h05m = parsed["zcode_docs/artifacts/ZSB-H05/methods.json"]
    key = next(iter(h05m["methods"]))
    h05m["methods"][key]["receiver_type_declaration"]["position"]["line"] += 1
    try:
        join.validate_and_build(parsed)
    except join.GateError as exc:
        assert "canonical-position conflict" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "pair-side-position-conflict":
    # same canonical type-side key, differing position across inputs:
    # tamper only a joined satisfaction-pair type-side position fact
    parsed = join.parse_inputs(raw)
    h05i = parsed["zcode_docs/artifacts/ZSB-H05/interfaces.json"]
    done = False
    for rec in h05i["interfaces"].values():
        for pair in rec["satisfaction_pairs"]:
            side = pair["type_side"]["zsb_g01_declaration"]
            if side["joined"]:
                side["position"]["line"] += 1
                done = True
                break
        if done:
            break
    assert done
    try:
        join.validate_and_build(parsed)
    except join.GateError as exc:
        assert "canonical-position conflict" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "key-reconstruction":
    parsed = join.parse_inputs(raw)
    h10 = parsed["zcode_docs/artifacts/ZSB-H10/declarations_provenance.json"]
    key = next(iter(h10["declarations"]))
    h10["declarations"][key]["canonical"]["kind"] = "struct"  # key now disagrees
    try:
        join.validate_and_build(parsed)
    except join.GateError as exc:
        assert "key reconstruction mismatch" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

sys.exit("unknown case")
PY
for case in duplicate-key position-conflict pair-side-position-conflict key-reconstruction; do
  OUTX="$SCRATCH/out-$case"; mkdir -p "$OUTX"
  if python3 "$PYHARNESS" "$TOOL_DIR/join.py" "$REPO" "$MAILBOX" "$case" \
       > "$SCRATCH/log-$case" 2>&1; then
    if [ -n "$(ls -A "$OUTX" 2>/dev/null)" ]; then
      note "FAIL [$case]: output written"; FAILURES=1
    else
      note "PASS [$case]: gate fired, no output -- $(head -1 "$SCRATCH/log-$case" | cut -c1-140)"
    fi
  else
    note "FAIL [$case]: harness did not verify the gate"; FAILURES=1
    sed -n '1,3p' "$SCRATCH/log-$case"
  fi
done

if [ "$FAILURES" -ne 0 ]; then
  note "gate-test.sh: FAILURES present"
  exit 1
fi
note "gate-test.sh: all negative gate cases PASS"
exit 0
