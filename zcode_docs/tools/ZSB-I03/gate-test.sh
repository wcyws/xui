#!/usr/bin/env bash
# ZSB-I03 negative gate proof: every gate must fail closed with exit 1 and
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
#   record with an already-used exact key inside one family (in-memory fault
#   injection after the hash gate) and must be refused by the duplicate
#   exact-key stop condition.
# Case 6 (producer identity disagreement): --fault identity-disagreement
#   mutates one ZSB-H09 canonical declaration line so it disagrees with the
#   ZSB-H07 declaration line and the G07 declaring sections (in-memory fault
#   injection) and must be refused by the identity-agreement gate.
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
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"

CLONE=$(mktemp -d /tmp/zsb-i03-gate-clone-XXXXXX)
OUT=$(mktemp -d /tmp/zsb-i03-gate-out-XXXXXX)
cleanup() { rm -rf "$CLONE" "$OUT"; }
trap cleanup EXIT

TARGET="zcode_docs/artifacts/ZSB-H09/web_props.json"

expect_refused() {
  local label="$1"; shift
  set +e
  "$@"
  rc=$?
  set -e
  echo "join exit code: $rc"
  [[ "$rc" -eq 1 ]] || { echo "FAIL ($label): expected exit 1, got $rc" >&2; exit 1; }
  [[ ! -e "$OUT/web_symbol_dossier.json" && ! -e "$OUT/unmatched.json" && ! -e "$OUT/summary.json" ]] || {
    echo "FAIL ($label): output written despite gate failure" >&2; exit 1; }
  echo "PASS ($label): gate fired (exit 1, no output)"
}

git clone --quiet --shared --no-checkout "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"

echo "== case 1: tampered input on disk (uncommitted) =="
python3 - "$CLONE/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
key = sorted(doc["components"])[0]
doc["components"][key]["canonical"]["name"] += "X"
with open(path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2, sort_keys=True)
PY
expect_refused "tampered on disk" \
  python3 "$TOOL_DIR/join.py" --repo "$CLONE" --mailbox "$MAILBOX" --out-dir "$OUT"

echo "== case 2: tampered input committed (mailbox arg points at tampered commit) =="
git -C "$CLONE" add "$TARGET"
git -C "$CLONE" -c user.email=gate@test -c user.name=gate commit --quiet \
  -m "gate-test: tamper input"
TAMPERED_HEAD="$(git -C "$CLONE" rev-parse HEAD)"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" checkout --quiet "$MAILBOX" -- "$TARGET"
expect_refused "tampered mailbox blob" \
  python3 "$TOOL_DIR/join.py" --repo "$CLONE" --mailbox "$TAMPERED_HEAD" --out-dir "$OUT"

echo "== case 3: missing input file =="
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"
git -C "$CLONE" rm --quiet "$TARGET"
rm -f "$CLONE/$TARGET"
expect_refused "missing input" \
  python3 "$TOOL_DIR/join.py" --repo "$CLONE" --mailbox "$MAILBOX" --out-dir "$OUT"

echo "== case 4: unknown mailbox commit =="
git -C "$CLONE" checkout --quiet --detach "$MAILBOX" 2>/dev/null || true
expect_refused "unknown mailbox" \
  python3 "$TOOL_DIR/join.py" --repo "$CLONE" \
    --mailbox 0000000000000000000000000000000000000000 --out-dir "$OUT"

echo "== case 5: duplicate exact key (fault injection after the hash gate) =="
expect_refused "duplicate exact key" \
  python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault duplicate-key

echo "== case 6: producer identity disagreement (fault injection) =="
expect_refused "identity disagreement" \
  python3 "$TOOL_DIR/join.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault identity-disagreement

echo "ALL 6 GATE CASES PASS"
