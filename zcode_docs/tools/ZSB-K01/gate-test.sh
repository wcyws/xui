#!/usr/bin/env bash
# ZSB-K01 negative gate tests: prove every stop condition fires with exit 1
# and NO output. Uses only task-private mktemp scratch clones (the real
# worktree is never modified; tamper fixtures live only in mktemp dirs,
# never in artifacts/).
#
# Cases:
#  1 input drift (tampered copy committed in a scratch clone) -> hash pin
#  2 missing input (git rm in a scratch clone)                 -> loader
#  3 unknown mailbox commit                                   -> loader
#  4 duplicate key inside an input object namespace           -> parse gate
#  5 duplicate incoming edge record (duplicated record)       -> duplicate gate
#  6 dropped spine record (func-sig record removed)           -> counts gate
#  7 ambiguous identity (shifted position, ledger consistent) -> conflict gate
#  8 silent drop (incoming edge record removed, counts kept)  -> per-record gate
#  9 role drift (role outside the frozen vocabulary)          -> role gate
# 10 site_count drift (site_count != len(sites))              -> sanity gate
# 11 declared counts drift (609 -> 608)                       -> counts gate
# 12 J02 unmatched ledger drift (entry + counts fixed)        -> cross-file gate
# 13 missing endpoint (incoming source key shifted)           -> endpoint gate
# 14 ambiguous target kind (referenced key of kind func)      -> target gate
# 15 J01 canonical/key reconstruction mismatch                -> rebuild gate
#
# Fail-closed harness: `set -euo pipefail` plus `require` abort the whole
# run with exit 1 if ANY setup step (clone/checkout/tamper/commit) fails,
# and a case only PASSes when the observed exit-1 diagnostic names the
# intended case-specific gate (never merely any later GATE FAIL).
#
# Cases 1-3 run build.py end-to-end and additionally assert the out-dir
# stays empty (no partial output). Cases 4-15 drive the gate code paths
# directly on in-memory copies of the real frozen bytes (the hash pins
# fire first end-to-end, which is exactly what case 1 proves).
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"
J02_PATH="zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"

FAILURES=0
note() { printf '%s\n' "$*"; }
require() { # require <desc> <cmd...> -- setup steps are fail-closed
  local desc="$1"; shift
  if ! "$@"; then
    note "SETUP FAIL: $desc"
    note "gate-test.sh: aborting; no case result is trustworthy"
    exit 1
  fi
}
expect_fail() { # expect_fail <case> <expected diagnostic> <out-dir> <cmd...>
  local case_name="$1"; shift
  local marker="$1"; shift
  local out_dir="$1"; shift
  local stderr
  stderr="$(mktemp)"
  if "$@" > /dev/null 2>"$stderr"; then
    note "FAIL [$case_name]: command unexpectedly succeeded"; FAILURES=1; rm -f "$stderr"; return
  fi
  if ! grep -q "GATE FAIL" "$stderr"; then
    note "FAIL [$case_name]: no GATE FAIL diagnostic"; note "$(head -3 "$stderr")"; FAILURES=1; rm -f "$stderr"; return
  fi
  if ! grep -qF -- "$marker" "$stderr"; then
    note "FAIL [$case_name]: GATE FAIL diagnostic is not the intended case gate: $marker"
    note "$(head -3 "$stderr")"; FAILURES=1; rm -f "$stderr"; return
  fi
  if [ -e "$out_dir" ] && [ -n "$(ls -A "$out_dir" 2>/dev/null)" ]; then
    note "FAIL [$case_name]: output written despite gate"; FAILURES=1; rm -f "$stderr"; return
  fi
  note "PASS [$case_name]: exit 1, intended gate fired, no output -- $(head -1 "$stderr" | cut -c1-140)"
  rm -f "$stderr"
}

SCRATCH="$(mktemp -d)"
trap 'rm -rf "$SCRATCH"' EXIT

# --- case 1: input drift (tampered copy committed) -------------------------
CLONE1="$SCRATCH/drift"
require "clone scratch repo (case 1)" git clone -q --no-local "$REPO" "$CLONE1"
require "detach scratch clone at the mailbox commit (case 1)" \
  git -C "$CLONE1" checkout -q --detach "$MAILBOX"
require "tamper type_neighborhoods.json counts (case 1)" \
  python3 - "$CLONE1/$J02_PATH" <<'PY'
import sys
p = sys.argv[1]
with open(p, "rb") as fh:
    raw = fh.read()
tampered = raw.replace(b'"incoming_site_edges_carried": 609',
                       b'"incoming_site_edges_carried": 608', 1)
assert tampered != raw, "tamper anchor not found"
with open(p, "wb") as fh:
    fh.write(tampered)
PY
require "stage tampered input (case 1)" git -C "$CLONE1" add "$J02_PATH"
require "commit tampered input (case 1)" git -C "$CLONE1" \
  -c user.name=zsb-k01-gate -c user.email=zsb-k01-gate@invalid \
  commit -qm "tamper: input drift"
TAMPERED_SHA="$(git -C "$CLONE1" rev-parse HEAD)"
OUT1="$SCRATCH/out1"; mkdir -p "$OUT1"
expect_fail "input drift (tampered copy committed)" \
  "input drift for ZSB-J02 (zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json)" \
  "$OUT1" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE1" --mailbox "$TAMPERED_SHA" --out-dir "$OUT1"

# --- case 2: missing input --------------------------------------------------
CLONE2="$SCRATCH/missing"
require "clone scratch repo (case 2)" git clone -q --no-local "$REPO" "$CLONE2"
require "detach scratch clone at the mailbox commit (case 2)" \
  git -C "$CLONE2" checkout -q --detach "$MAILBOX"
require "remove one frozen input (case 2)" \
  git -C "$CLONE2" rm -q "zcode_docs/artifacts/ZSB-J02/unmatched.json"
require "commit the removal (case 2)" git -C "$CLONE2" \
  -c user.name=zsb-k01-gate -c user.email=zsb-k01-gate@invalid \
  commit -qm "remove: one frozen input"
MISSING_SHA="$(git -C "$CLONE2" rev-parse HEAD)"
OUT2="$SCRATCH/out2"; mkdir -p "$OUT2"
expect_fail "missing input" \
  "zcode_docs/artifacts/ZSB-J02/unmatched.json' does not exist in" \
  "$OUT2" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE2" --mailbox "$MISSING_SHA" --out-dir "$OUT2"

# --- case 3: unknown mailbox commit ----------------------------------------
OUT3="$SCRATCH/out3"; mkdir -p "$OUT3"
expect_fail "unknown mailbox commit" \
  "does not exist in mailbox commit 0000000000000000000000000000000000000000" \
  "$OUT3" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" \
  --mailbox 0000000000000000000000000000000000000000 --out-dir "$OUT3"

# --- cases 4-15: gate code paths on tampered copies of the real bytes -----
PYHARNESS="$SCRATCH/harness.py"
cat > "$PYHARNESS" <<'PY'
import copy
import importlib.util
import json
import sys

spec = importlib.util.spec_from_file_location("zsb_k01_build", sys.argv[1])
build = importlib.util.module_from_spec(spec)
spec.loader.exec_module(build)

repo, mailbox, case = sys.argv[2], sys.argv[3], sys.argv[4]

J01 = build.J01_PATH
J02 = build.J02_PATH
J02U = build.J02_UNMATCHED_PATH

if case == "duplicate-key":
    # duplicate a spine key inside the ZSB-J02 neighborhoods object
    key = (b'"github.com/wcyws/xui/cmd/xnode||cmdBootstrap|func|'
           b'cmd/xnode/bootstrap.go:32:6": {')
    anchor = (b'"github.com/wcyws/xui/cmd/xnode||cmdBootstrap|func|'
              b'cmd/xnode/bootstrap.go:32:6": null,\n    ')
    raw = build.load_pinned_inputs(repo, mailbox)
    j02 = raw[J02]
    tampered = j02.replace(key, anchor + key, 1)
    assert tampered != j02, "tamper anchor not found"
    raw[J02] = tampered
    try:
        build.parse_inputs(raw)
    except build.GateError as exc:
        assert "duplicate key" in str(exc), str(exc)
        print("GATE FAIL (expected):", str(exc)[:120])
        sys.exit(0)
    sys.exit("no gate fired")

raw = build.load_pinned_inputs(repo, mailbox)
parsed = build.parse_inputs(raw)

def expect(marker):
    def deco(fn):
        try:
            fn()
        except build.GateError as exc:
            assert marker in str(exc), "intended %r but got: %s" % (marker, exc)
            print("GATE FAIL (expected):", str(exc)[:120])
            sys.exit(0)
        sys.exit("no gate fired")
    return deco

if case == "duplicate-edge-record":
    # duplicate one incoming record inside a named type's list
    @expect("duplicate edge record")
    def run():
        nb = parsed[J02]["neighborhoods"]
        for v in nb.values():
            inc = v.get("incoming_type_references")
            if inc:
                inc.append(copy.deepcopy(inc[0]))
                break
        build.validate_and_build(parsed)

elif case == "dropped-record":
    # remove a function-signature spine record entirely
    @expect("counts drift: ZSB-J02 declared function_signature_nodes_joined_not_attached")
    def run():
        nb = parsed[J02]["neighborhoods"]
        key = next(k for k, v in nb.items()
                   if v["e02_join"]["status"]
                   == "function_signature_node_joined_not_attached"
                   and v["e02_join"]["outgoing_site_count"] == 0)
        nb.pop(key)
        build.validate_and_build(parsed)

elif case == "position-conflict":
    # shift a function-signature record's declaration position consistently
    # (key, canonical AND the J02 unmatched ledger) -- the identity now
    # shares package/receiver/name/kind with a J01 callable at a different
    # position, which must hard-stop instead of silently not joining
    @expect("canonical-position conflict")
    def run():
        nb = parsed[J02]["neighborhoods"]
        old = ("github.com/wcyws/xui/cmd/xnode||cmdBootstrap|func|"
               "cmd/xnode/bootstrap.go:32:6")
        rec = nb.pop(old)
        rec["canonical"]["position"]["line"] = 33
        new = ("github.com/wcyws/xui/cmd/xnode||cmdBootstrap|func|"
               "cmd/xnode/bootstrap.go:33:6")
        nb[new] = rec
        fs = parsed[J02U]["unmatched"][
            "function_signature_nodes_not_attached"]
        for item in fs:
            if item["declaration_key"] == old:
                item["declaration_key"] = new
                item["carried_under"] = new
        build.validate_and_build(parsed)

elif case == "silent-drop":
    # remove one callable-sourced incoming record but keep every declared
    # count -- the per-record incoming reconciliation must catch the drop
    @expect("per-record count drift")
    def run():
        nb = parsed[J02]["neighborhoods"]
        for v in nb.values():
            inc = v.get("incoming_type_references")
            if inc and inc[0]["source_declaration_key"].split("|")[3] \
                    in ("func", "method"):
                inc.pop(0)
                break
        build.validate_and_build(parsed)

elif case == "role-drift":
    @expect("role drift")
    def run():
        nb = parsed[J02]["neighborhoods"]
        for v in nb.values():
            inc = v.get("incoming_type_references")
            if inc:
                inc[0]["role"] = "fieldX"
                break
        build.validate_and_build(parsed)

elif case == "site-count-drift":
    @expect("site_count drift")
    def run():
        nb = parsed[J02]["neighborhoods"]
        for v in nb.values():
            inc = v.get("incoming_type_references")
            if inc:
                inc[0]["site_count"] += 1
                break
        build.validate_and_build(parsed)

elif case == "counts-drift":
    @expect("counts drift: ZSB-J02 declared incoming_site_edges_carried")
    def run():
        parsed[J02]["counts"]["incoming_site_edges_carried"] = 608
        build.validate_and_build(parsed)

elif case == "ledger-drift":
    # drop one ledger entry AND fix every declared count: the cross-file
    # identity agreement gate must still fire
    @expect("cross-file identity drift")
    def run():
        fs = parsed[J02U]["unmatched"][
            "function_signature_nodes_not_attached"]
        fs.pop()
        c = parsed[J02U]["counts"]
        c["function_signature_nodes_not_attached"] = len(fs)
        c["unmatched_items_total"] = sum(
            c[k] for k in (
                "e02_function_signature_nodes_without_spine_declaration",
                "e02_named_type_nodes_without_spine_declaration",
                "function_signature_nodes_not_attached",
                "non_xui_reference_sources_without_spine_declaration",
                "spine_declarations_without_e02_node"))
        build.validate_and_build(parsed)

elif case == "missing-endpoint":
    @expect("missing endpoint: incoming source declaration")
    def run():
        nb = parsed[J02]["neighborhoods"]
        for v in nb.values():
            inc = v.get("incoming_type_references")
            if inc:
                parts = inc[0]["source_declaration_key"].rsplit(":", 1)
                inc[0]["source_declaration_key"] = "%s:9" % parts[0]
                break
        build.validate_and_build(parsed)

elif case == "target-kind":
    # point an outgoing reference at an existing function-signature key:
    # a callable where only a named type may appear is an ambiguous identity
    @expect("ambiguous identity: outgoing referenced key")
    def run():
        nb = parsed[J02]["neighborhoods"]
        fskey = next(k for k, v in nb.items()
                     if v["e02_join"]["status"]
                     == "function_signature_node_joined_not_attached")
        for v in nb.values():
            out = v.get("outgoing_type_references")
            if out:
                out[0]["referenced_declaration_key"] = fskey
                break
        build.validate_and_build(parsed)

elif case == "j01-key-reconstruction":
    @expect("key reconstruction mismatch")
    def run():
        nb = parsed[J01]["callable_neighborhoods"]
        key = next(iter(nb))
        nb[key]["canonical"]["kind"] = "method"  # key now disagrees
        build.validate_and_build(parsed)

else:
    sys.exit("unknown case")
PY
run_case() { # run_case <case> <expected diagnostic>
  local case_name="$1" marker="$2"
  local out_dir="$SCRATCH/out-$case_name" log="$SCRATCH/log-$case_name"
  mkdir -p "$out_dir"
  if ! python3 "$PYHARNESS" "$TOOL_DIR/build.py" "$REPO" "$MAILBOX" "$case_name" \
       > "$log" 2>&1; then
    note "FAIL [$case_name]: harness did not verify the gate"; FAILURES=1
    sed -n '1,3p' "$log"
    return
  fi
  if ! grep -qF -- "$marker" "$log"; then
    note "FAIL [$case_name]: gate diagnostic is not the intended case gate: $marker"
    FAILURES=1
    sed -n '1,3p' "$log"
    return
  fi
  if [ -n "$(ls -A "$out_dir" 2>/dev/null)" ]; then
    note "FAIL [$case_name]: output written"; FAILURES=1
    return
  fi
  note "PASS [$case_name]: intended gate fired, no output -- $(head -1 "$log" | cut -c1-140)"
}
run_case duplicate-key "duplicate key"
run_case duplicate-edge-record "duplicate edge record"
run_case dropped-record "counts drift: ZSB-J02 declared function_signature_nodes_joined_not_attached"
run_case position-conflict "canonical-position conflict"
run_case silent-drop "per-record count drift"
run_case role-drift "role drift"
run_case site-count-drift "site_count drift"
run_case counts-drift "counts drift: ZSB-J02 declared incoming_site_edges_carried"
run_case ledger-drift "cross-file identity drift"
run_case missing-endpoint "missing endpoint: incoming source declaration"
run_case target-kind "ambiguous identity: outgoing referenced key"
run_case j01-key-reconstruction "key reconstruction mismatch"

if [ "$FAILURES" -ne 0 ]; then
  note "gate-test.sh: FAILURES present"
  exit 1
fi
note "gate-test.sh: all negative gate cases PASS (fail-closed setup; intended gate asserted per case)"
exit 0
