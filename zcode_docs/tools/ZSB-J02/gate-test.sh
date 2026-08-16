#!/usr/bin/env bash
# ZSB-J02 negative gate tests: prove every stop condition fires with exit 1
# and NO output. Uses only task-private mktemp scratch clones (the real
# worktree is never modified).
#
# Cases:
#  1 input drift (tampered copy committed in a scratch clone) -> hash pin fires
#  2 missing input (git rm in a scratch clone)                 -> loader fires
#  3 unknown mailbox commit                                   -> loader fires
#  4 duplicate key inside an input object namespace           -> parse gate
#  5 duplicate E02 node identity key across list entries      -> duplicate gate
#  6 key-reconstruction failure (spine canonical vs own key)   -> rebuild gate
#  7 missing endpoint (referenced-type identity not a node)    -> endpoint gate
#  8 edge inversion disagreement (reverse view role tampered)  -> inversion gate
#  9 role drift (role outside the E02 recorded vocabulary)     -> role gate
# 10 scope drift (non-docs-only intervening diff recomputed)   -> scope gate
# 11 producer count drift (node_count != parsed size)          -> scope gate
# 12 non-XUI duplicate fact                                   -> duplicate gate
#
# Cases 1-3 run build.py end-to-end and additionally assert the out-dir
# stays empty (no partial output). Cases 4-12 drive the gate code paths
# directly on tampered copies of the real frozen bytes (hash pins fire
# first end-to-end, which is exactly what case 1 proves).
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"
E02_NODES_PATH="zcode_docs/artifacts/ZSB-E02/nodes.json"
E02_REV_PATH="zcode_docs/artifacts/ZSB-E02/referenced_to_type.json"
I02_PATH="zcode_docs/artifacts/ZSB-I02/type_dossiers.json"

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
python3 - "$CLONE1/$E02_NODES_PATH" <<'PY'
import sys
p = sys.argv[1]
with open(p, "rb") as fh:
    raw = fh.read()
tampered = raw.replace(b'"node_count": 584', b'"node_count": 583', 1)
assert tampered != raw, "tamper anchor not found"
with open(p, "wb") as fh:
    fh.write(tampered)
PY
git -C "$CLONE1" add "$E02_NODES_PATH"
git -C "$CLONE1" -c user.name=zsb-j02-gate -c user.email=zsb-j02-gate@invalid \
  commit -qm "tamper: input drift"
TAMPERED_SHA="$(git -C "$CLONE1" rev-parse HEAD)"
OUT1="$SCRATCH/out1"; mkdir -p "$OUT1"
expect_fail "input drift (tampered copy committed)" "$OUT1" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE1" --mailbox "$TAMPERED_SHA" --out-dir "$OUT1"

# --- case 2: missing input ---------------------------------------------------
CLONE2="$SCRATCH/missing"
git clone -q --no-local "$REPO" "$CLONE2"
git -C "$CLONE2" checkout -q --detach "$MAILBOX"
git -C "$CLONE2" rm -q "$E02_REV_PATH"
git -C "$CLONE2" -c user.name=zsb-j02-gate -c user.email=zsb-j02-gate@invalid \
  commit -qm "remove: one frozen input"
MISSING_SHA="$(git -C "$CLONE2" rev-parse HEAD)"
OUT2="$SCRATCH/out2"; mkdir -p "$OUT2"
expect_fail "missing input" "$OUT2" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE2" --mailbox "$MISSING_SHA" --out-dir "$OUT2"

# --- case 3: unknown mailbox commit -----------------------------------------
OUT3="$SCRATCH/out3"; mkdir -p "$OUT3"
expect_fail "unknown mailbox commit" "$OUT3" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" \
  --mailbox 0000000000000000000000000000000000000000 --out-dir "$OUT3"

# --- cases 4-12: gate code paths on tampered copies of the real bytes ------
PYHARNESS="$SCRATCH/harness.py"
cat > "$PYHARNESS" <<'PY'
import copy
import importlib.util
import json
import subprocess
import sys

spec = importlib.util.spec_from_file_location("zsb_j02_build", sys.argv[1])
build = importlib.util.module_from_spec(spec)
spec.loader.exec_module(build)

repo, mailbox, case = sys.argv[2], sys.argv[3], sys.argv[4]

if case == "scope-drift":
    # recompute the producer/source relation against a commit pair whose
    # intervening diff touches product code (19fde47 introduced
    # internal/contracts/bundle/*.go and go.mod)
    try:
        build.scope_compat_gate(
            repo,
            producer_base="19fde47fc024310aeb71dc36b9222d86c64deaa1^",
            source_base="19fde47fc024310aeb71dc36b9222d86c64deaa1")
    except build.GateError as exc:
        assert "not docs-only" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

raw = build.load_pinned_inputs(repo, mailbox)

if case == "duplicate-key":
    # duplicate a dossier key inside the ZSB-I02 dossiers object
    key = b'"github.com/wcyws/xui/cmd/xnode||cmdBootstrap|func|cmd/xnode/bootstrap.go:32:6": {'
    anchor = (b'"github.com/wcyws/xui/cmd/xnode||cmdBootstrap|func|'
              b'cmd/xnode/bootstrap.go:32:6": null,\n    ')
    i02 = raw[build.I02_PATH]
    tampered = i02.replace(key, anchor + key, 1)
    assert tampered != i02
    raw[build.I02_PATH] = tampered
    try:
        build.parse_inputs(raw)
    except build.GateError as exc:
        assert "duplicate key" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

parsed = build.parse_inputs(raw)
DIFF = ("intervening", ["docs/core/STATUS.md", "docs/user/SUPERVISOR_REMINDER.md",
                        "docs/user/USER_DIALOGUE.md"])

if case == "duplicate-node-entry":
    nodes_doc = parsed[build.E02_NODES_PATH]
    nodes_doc["nodes"].append(copy.deepcopy(nodes_doc["nodes"][0]))
    nodes_doc["node_count"] = len(nodes_doc["nodes"])
    try:
        build.validate_and_build(parsed, DIFF[1])
    except build.GateError as exc:
        assert "duplicate node key" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "key-reconstruction":
    dossiers = parsed[build.I02_PATH]["dossiers"]
    key = next(iter(dossiers))
    dossiers[key]["canonical"]["kind"] = "struct"  # key now disagrees
    try:
        build.validate_and_build(parsed, DIFF[1])
    except build.GateError as exc:
        assert "key reconstruction mismatch" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "missing-endpoint":
    fwd = parsed[build.E02_FWD_PATH]["nodes"]
    ref = fwd[0]["referenced"][0]
    ref["type"]["line"] += 1  # identity no longer in the node universe
    try:
        build.validate_and_build(parsed, DIFF[1])
    except build.GateError as exc:
        assert "missing endpoint" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "edge-inversion":
    rev = parsed[build.E02_REV_PATH]["types"]
    rev[0]["referenced_by"][0]["role"] = "embedded"  # forward view keeps old role
    try:
        build.validate_and_build(parsed, DIFF[1])
    except build.GateError as exc:
        assert "edge inversion disagreement" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "role-drift":
    fwd = parsed[build.E02_FWD_PATH]["nodes"]
    fwd[0]["referenced"][0]["role"] = "fieldX"
    try:
        build.validate_and_build(parsed, DIFF[1])
    except build.GateError as exc:
        assert "role drift" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "producer-count-drift":
    parsed[build.E02_NODES_PATH]["node_count"] = 583
    try:
        build.validate_and_build(parsed, DIFF[1])
    except build.GateError as exc:
        assert "scope drift" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

if case == "non-xui-duplicate":
    items = parsed[build.E02_NX_PATH]["items"]
    items.append(copy.deepcopy(items[0]))
    parsed[build.E02_NX_PATH]["reference_count"] = len(items)
    try:
        build.validate_and_build(parsed, DIFF[1])
    except build.GateError as exc:
        assert "duplicate non-XUI fact" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

sys.exit("unknown case")
PY
for case in duplicate-key duplicate-node-entry key-reconstruction \
            missing-endpoint edge-inversion role-drift scope-drift \
            producer-count-drift non-xui-duplicate; do
  OUTX="$SCRATCH/out-$case"; mkdir -p "$OUTX"
  if python3 "$PYHARNESS" "$TOOL_DIR/build.py" "$REPO" "$MAILBOX" "$case" \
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
