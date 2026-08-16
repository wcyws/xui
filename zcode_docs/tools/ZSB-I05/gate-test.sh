#!/usr/bin/env bash
# ZSB-I05 negative provenance proofs: every rejection class must exit 1 and
# write NO output. All cases run inside a task-private throwaway
# `git clone --shared --no-checkout` (read-only for the source worktree;
# the real worktree is never modified) under a mktemp -d scratch removed on
# exit. The final case proves two-run byte-identity from the real worktree.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$TOOL_DIR/../../.." && pwd)"
MAILBOX="4c1132bbde7e53c1d1a878986e899f23442e7c33"
SRC_BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"
PY="$TOOL_DIR/refresh.py"

FAILURES=0
note() { printf '%s\n' "$*"; }
expect_fail() { # name, repo, mailbox, out-dir
  local name="$1" repo="$2" mbox="$3" out="$4"
  if python3 "$PY" --repo "$repo" --mailbox-commit "$mbox" --out "$out" \
      >/dev/null 2>"$out.err"; then
    note "FAIL (expected exit 1, got 0): $name"; FAILURES=$((FAILURES+1))
  elif [ -e "$out/accepted_lineage_refresh.json" ] || [ -e "$out/summary.json" ]; then
    note "FAIL (output written despite gate failure): $name"; FAILURES=$((FAILURES+1))
  else
    note "PASS: $name -- $(head -n1 "$out.err")"
  fi
}

SCRATCH="$(mktemp -d)"
trap 'rm -rf "$SCRATCH"' EXIT
CLONE="$SCRATCH/clone"
git clone --quiet --shared --no-checkout "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" config user.email "gate-test@example.invalid"
git -C "$CLONE" config user.name "gate-test"

# 1. unknown mailbox commit
expect_fail "unknown mailbox commit" "$CLONE" "${MAILBOX%????????????????????????????????????????}000000000000" "$SCRATCH/out1"

# 2. tampered frozen input committed at the mailbox head
git -C "$CLONE" checkout --quiet -b tampered
printf '\n' >> "$(git -C "$CLONE" rev-parse --show-toplevel)/zcode_docs/artifacts/ZSB-H12/accepted_lineage_refresh.json"
git -C "$CLONE" add zcode_docs/artifacts/ZSB-H12/accepted_lineage_refresh.json
git -C "$CLONE" commit --quiet -m "tamper"
expect_fail "tampered frozen input (committed)" "$CLONE" "$(git -C "$CLONE" rev-parse HEAD)" "$SCRATCH/out2"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" branch -D tampered >/dev/null
git -C "$CLONE" reset --quiet --hard "$MAILBOX"

# 3. missing frozen input
git -C "$CLONE" checkout --quiet -b missing
git -C "$CLONE" rm --quiet zcode_docs/artifacts/ZSB-H12/reverse_consumers.json
git -C "$CLONE" commit --quiet -m "remove input"
expect_fail "missing frozen input" "$CLONE" "$(git -C "$CLONE" rev-parse HEAD)" "$SCRATCH/out3"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" branch -D missing >/dev/null
git -C "$CLONE" reset --quiet --hard "$MAILBOX"

# 4. dirty worktree outside self outputs
printf 'x' >> "$CLONE/zcode_docs/artifacts/ZSB-A01/summary.json"
expect_fail "dirty worktree outside self outputs" "$CLONE" "$MAILBOX" "$SCRATCH/out4"
git -C "$CLONE" checkout --quiet -- zcode_docs/artifacts/ZSB-A01/summary.json

# 5. accepted scan path drifted between mailbox commit and HEAD
git -C "$CLONE" checkout --quiet -b drifted
printf '\n' >> "$CLONE/zcode_docs/artifacts/ZSB-A01/summary.json"
git -C "$CLONE" add zcode_docs/artifacts/ZSB-A01/summary.json
git -C "$CLONE" commit --quiet -m "drift"
expect_fail "accepted input drift mailbox->HEAD" "$CLONE" "$MAILBOX" "$SCRATCH/out5"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" branch -D drifted >/dev/null
git -C "$CLONE" reset --quiet --hard "$MAILBOX"

# 6. positive control + determinism: two fresh isolated runs byte-identical
A="$SCRATCH/runA"; B="$SCRATCH/runB"
if python3 "$PY" --repo "$REPO" --mailbox-commit "$MAILBOX" --out "$A" >/dev/null &&
   python3 "$PY" --repo "$REPO" --mailbox-commit "$MAILBOX" --out "$B" >/dev/null; then
  if cmp -s "$A/accepted_lineage_refresh.json" "$B/accepted_lineage_refresh.json" &&
     cmp -s "$A/reverse_consumers.json" "$B/reverse_consumers.json" &&
     cmp -s "$A/summary.json" "$B/summary.json"; then
    note "PASS: two fresh isolated runs byte-identical"
  else
    note "FAIL: two fresh isolated runs differ"; FAILURES=$((FAILURES+1))
  fi
else
  note "FAIL: positive control run failed on the real worktree"; FAILURES=$((FAILURES+1))
fi

if [ "$FAILURES" -eq 0 ]; then
  note "gate-test.sh: ALL CASES PASS"
  exit 0
fi
note "gate-test.sh: $FAILURES FAILURE(S)"
exit 1
