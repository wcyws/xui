#!/usr/bin/env bash
# ZSB-J04 negative gate proof: every gate must fail closed with exit 1 and
# NO output written.
#
# Case 1 (drift, tampered input on disk): a throwaway clone of the repo with
#   one frozen input artifact byte-modified (uncommitted) must be refused.
# Case 2 (drift, tampered mailbox blob): a throwaway clone where the tampered
#   artifact is COMMITTED and passed as --mailbox must be refused — proving
#   the gate checks the pinned mailbox blob hashes, not just that the file
#   on disk parses.
# Case 3 (drift, missing input file): the input removed from the clone must
#   be refused.
# Case 4 (drift, unknown mailbox commit): a bogus mailbox sha must be
#   refused.
# Case 5 (duplicate exact key): --fault duplicate-key re-inserts a duplicate
#   E15 route declaration with an already-used exact route_key and must be
#   refused by the duplicate exact-key stop condition.
# Case 6 (path drift): --fault path-drift rewrites one E15 navigation module
#   outside the frozen 'src/*' web-relative convention and must be refused.
# Case 7 (position disagreement): --fault position-disagreement shifts one
#   nav site column so no I03 position exists at the exact coordinates and
#   the exact-join gate must refuse (no nearest-node fallback).
# Case 8 (component disagreement): --fault component-disagreement shifts one
#   E15 component_line so it disagrees with the I03 declaring sections.
# Case 9 (dynamic collapse): --fault dynamic-collapse rewrites one dynamic
#   nav site to a literal and drops its dynamic fact; the fact-class
#   preservation gate must refuse.
# Case 10 (accounting): --fault accounting bumps one producer meta.counts
#   value; the count reconciliation gate must refuse.
#
# All scratch dirs are task-private mktemp -d with EXIT-trap cleanup; the
# real worktree is never modified. The clone uses `git clone --shared
# --no-checkout`, which is safe here because the clone is read-only for git
# objects and is deleted on exit.
#
# Usage:
#   ./gate-test.sh [<repo-root>] [<mailbox-commit>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"

CLONE=$(mktemp -d /tmp/zsb-j04-gate-clone-XXXXXX)
OUT=$(mktemp -d /tmp/zsb-j04-gate-out-XXXXXX)
cleanup() { rm -rf "$CLONE" "$OUT"; }
trap cleanup EXIT

TARGET="zcode_docs/artifacts/ZSB-E15/routes.json"

expect_refused() {
  local label="$1"; shift
  set +e
  "$@"
  rc=$?
  set -e
  echo "build exit code: $rc"
  [[ "$rc" -eq 1 ]] || { echo "FAIL ($label): expected exit 1, got $rc" >&2; exit 1; }
  local f
  for f in route_symbol_neighborhoods.json navigation_sites.json unmatched.json summary.json; do
    [[ ! -e "$OUT/$f" ]] || { echo "FAIL ($label): output $f written despite gate failure" >&2; exit 1; }
  done
  echo "PASS ($label): gate fired (exit 1, no output)"
}

git clone --quiet --shared --no-checkout "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"

echo "== case 1: tampered input on disk (uncommitted) =="
python3 - "$CLONE/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["route_declarations"][0]["path"] = "/drifted"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
expect_refused "tampered on disk" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE" --mailbox "$MAILBOX" --out-dir "$OUT"

echo "== case 2: tampered input committed (mailbox arg points at tampered commit) =="
git -C "$CLONE" add "$TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet \
  -m "gate-test: tamper input"
TAMPERED_HEAD="$(git -C "$CLONE" rev-parse HEAD)"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" checkout --quiet "$MAILBOX" -- "$TARGET"
expect_refused "tampered mailbox blob" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE" --mailbox "$TAMPERED_HEAD" --out-dir "$OUT"

echo "== case 3: missing input file =="
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" rm --quiet "$TARGET"
rm -f "$CLONE/$TARGET"
expect_refused "missing input" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE" --mailbox "$MAILBOX" --out-dir "$OUT"

echo "== case 4: unknown mailbox commit =="
git -C "$CLONE" checkout --quiet --detach "$MAILBOX" 2>/dev/null || true
expect_refused "unknown mailbox" \
  python3 "$TOOL_DIR/build.py" --repo "$CLONE" \
    --mailbox 0000000000000000000000000000000000000000 --out-dir "$OUT"

echo "== case 5: duplicate exact key (fault injection after the hash gate) =="
expect_refused "duplicate exact key" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault duplicate-key

echo "== case 6: path drift (fault injection) =="
expect_refused "path drift" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault path-drift

echo "== case 7: position disagreement (fault injection) =="
expect_refused "position disagreement" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault position-disagreement

echo "== case 8: component disagreement (fault injection) =="
expect_refused "component disagreement" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault component-disagreement

echo "== case 9: dynamic collapse (fault injection) =="
expect_refused "dynamic collapse" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault dynamic-collapse

echo "== case 10: accounting (fault injection) =="
expect_refused "accounting" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault accounting

echo "ALL 10 GATE CASES PASS"
