#!/usr/bin/env bash
# ZSB-F02 orchestrator: provenance gate self-tests (tamper + missing input),
# two independent runs of the pure join, byte-identity proof, then install
# into zcode_docs/artifacts/ZSB-F02 and zcode_docs/receipts/ZSB-F02.md.
#
# Nothing outside the ZSB-F02 allowlist is ever written.
#
# Usage:  ./run.sh
set -euo pipefail

REPO=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
TOOL="$REPO/zcode_docs/tools/ZSB-F02/join.py"
ART="$REPO/zcode_docs/artifacts/ZSB-F02"
RECEIPT="$REPO/zcode_docs/receipts/ZSB-F02.md"
MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

TMP_ROOT=$(mktemp -d)
trap 'rm -rf "$TMP_ROOT"' EXIT

# --- preconditions ----------------------------------------------------------
# The frozen-input proof is the pinned-hash gate inside join.py (pins taken at
# the mailbox base); the HEAD check is informational so the orchestrator stays
# re-runnable after the task commit lands on top of the mailbox base.
head_sha=$(git -C "$REPO" rev-parse HEAD)
if [[ "$head_sha" == "$MAILBOX_BASE" ]]; then
  echo "HEAD == mailbox base $MAILBOX_BASE (pre-commit run)"
else
  echo "note: HEAD $head_sha != mailbox base $MAILBOX_BASE (frozen inputs are still hash-gated)"
fi
git -C "$REPO" diff --quiet || { echo "FATAL: working tree has tracked modifications" >&2; exit 1; }
git -C "$REPO" diff --cached --quiet || { echo "FATAL: index dirty" >&2; exit 1; }

# --- gate self-test 1: tampered input must fail with NO output -------------
TAMPER="$TMP_ROOT/tampered"
mkdir -p "$TAMPER/zcode_docs/artifacts"
for t in ZSB-A01 ZSB-A02 ZSB-A03 ZSB-A07 ZSB-B08 ZSB-B33 ZSB-B34; do
  cp -r "$REPO/zcode_docs/artifacts/$t" "$TAMPER/zcode_docs/artifacts/"
done
printf ' ' >> "$TAMPER/zcode_docs/artifacts/ZSB-A02/summary.json"
if python3 "$TOOL" --root "$TAMPER" --out "$TAMPER/out" --receipt "$TAMPER/r.md" >/dev/null 2>&1; then
  echo "FATAL: gate accepted a tampered input" >&2; exit 1
fi
if [[ -d "$TAMPER/out" && -n "$(ls -A "$TAMPER/out" 2>/dev/null)" ]]; then
  echo "FATAL: gate produced output despite tampered input" >&2; exit 1
fi
echo "gate self-test 1 (tampered input -> nonzero, no output): PASS"

# --- gate self-test 2: missing input must fail with NO output --------------
MISSING="$TMP_ROOT/missing"
cp -r "$TAMPER" "$MISSING"
printf '' > "$MISSING/zcode_docs/artifacts/ZSB-B33/refs.json"
if python3 "$TOOL" --root "$MISSING" --out "$MISSING/out" --receipt "$MISSING/r.md" >/dev/null 2>&1; then
  echo "FATAL: gate accepted a truncated input" >&2; exit 1
fi
if [[ -d "$MISSING/out" && -n "$(ls -A "$MISSING/out" 2>/dev/null)" ]]; then
  echo "FATAL: gate produced output despite truncated input" >&2; exit 1
fi
echo "gate self-test 2 (truncated input -> nonzero, no output): PASS"

# --- two independent runs ---------------------------------------------------
run_once() {
  local out="$1" receipt="$2"
  python3 "$TOOL" --root "$REPO" --out "$out" --receipt "$receipt" >/dev/null
}
run_once "$TMP_ROOT/run1" "$TMP_ROOT/receipt1.md"
run_once "$TMP_ROOT/run2" "$TMP_ROOT/receipt2.md"

if ! diff -r "$TMP_ROOT/run1" "$TMP_ROOT/run2" >/dev/null; then
  echo "FATAL: two runs are not byte-identical" >&2; exit 1
fi
if ! cmp -s "$TMP_ROOT/receipt1.md" "$TMP_ROOT/receipt2.md"; then
  echo "FATAL: receipts of the two runs differ" >&2; exit 1
fi
echo "two-run byte-identity: PASS"
for f in functions.json functions.tsv summary.json; do
  echo "  $f  $(sha256sum "$TMP_ROOT/run1/$f" | awk '{print $1}')"
done

# --- install ----------------------------------------------------------------
mkdir -p "$ART" "$(dirname "$RECEIPT")"
cp "$TMP_ROOT/run1/functions.json" "$TMP_ROOT/run1/functions.tsv" "$TMP_ROOT/run1/summary.json" "$ART/"
cp "$TMP_ROOT/receipt1.md" "$RECEIPT"
echo "installed: $ART/{functions.json,functions.tsv,summary.json} + $RECEIPT"

# --- allowlist guard ---------------------------------------------------------
bad=$(git -C "$REPO" status --porcelain | awk '{print $2}' \
  | grep -Ev '^zcode_docs/(artifacts|tools)/ZSB-F02/|^zcode_docs/receipts/ZSB-F02\.md$' || true)
if [[ -n "$bad" ]]; then
  echo "FATAL: paths outside the ZSB-F02 allowlist changed:" >&2
  echo "$bad" >&2
  exit 1
fi
echo "allowlist guard: PASS (only zcode_docs/{tools,artifacts,receipts}/ZSB-F02/** touched)"
