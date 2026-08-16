#!/usr/bin/env bash
# ZSB-K07 negative gate proof: every fail-closed gate must exit 1 with NO
# output written; the near-miss gate must prove non-join (exit 0 with the
# near-miss path's records landing in unmatched.json).
#
# Case 1 (wrong hash, tampered input on disk): a throwaway clone of the repo
#   with one frozen input artifact byte-modified (uncommitted) must be
#   refused.
# Case 2 (wrong hash, tampered mailbox blob): a throwaway clone where the
#   tampered artifact is COMMITTED and passed as --mailbox must be refused —
#   proving the gate checks the pinned mailbox blob hashes, not just that
#   the file on disk parses.
# Case 3 (missing input file): the input removed from the clone must be
#   refused.
# Case 4 (unknown mailbox commit): a bogus mailbox sha must be refused.
# Case 5 (duplicated key in the raw JSON bytes): --fault duplicate-key must
#   be refused by the parse-time duplicate-object-key stop condition.
# Case 6 (key drift): --fault key-drift shifts one neighborhood line so the
#   route_key no longer rebuilds from the record's own fields; refused.
# Case 7 (normalization drift): --fault normalization-drift rewrites one
#   normalized_module outside the frozen 'web/' prefix rule; refused.
# Case 8 (duplicated record): --fault duplicate-record re-inserts one
#   router import binding; refused by the duplicate exact-identity stop.
# Case 9 (dropped record): --fault dropped-record removes one dynamic fact;
#   refused by the dangling dynamic_fact_keys reference stop.
# Case 10 (un-normalized near-miss path must NOT join): --fault near-miss
#   renames the J05 key 'web/src/App.tsx' to the one-byte near-miss
#   'web/src/App.tsz'. The build must SUCCEED, the near-miss key must never
#   appear joined, 'web/src/App.tsx' must not join either, and every
#   App.tsx-module record must land in unmatched.json with a reason. Any
#   joined near-miss (fuzzy fallback) fails this gate.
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
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"

CLONE=$(mktemp -d /tmp/zsb-k07-gate-clone-XXXXXX)
OUT=$(mktemp -d /tmp/zsb-k07-gate-out-XXXXXX)
NEARMISS=$(mktemp -d /tmp/zsb-k07-gate-nearmiss-XXXXXX)
cleanup() { rm -rf "$CLONE" "$OUT" "$NEARMISS"; }
trap cleanup EXIT

TARGET="zcode_docs/artifacts/ZSB-J04/navigation_sites.json"

expect_refused() {
  local label="$1"; shift
  set +e
  "$@"
  rc=$?
  set -e
  echo "build exit code: $rc"
  [[ "$rc" -eq 1 ]] || { echo "FAIL ($label): expected exit 1, got $rc" >&2; exit 1; }
  local f
  for f in route_path_history.json navigation_path_history.json unmatched.json summary.json; do
    [[ ! -e "$OUT/$f" ]] || { echo "FAIL ($label): output $f written despite gate failure" >&2; exit 1; }
  done
  echo "PASS ($label): gate fired (exit 1, no output)"
}

git clone --quiet --shared --no-checkout "$REPO" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$MAILBOX"

echo "== case 1: tampered input on disk (uncommitted, wrong hash) =="
python3 - "$CLONE/$TARGET" << 'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path, encoding="utf-8"))
doc["sites"]["src/AppShell.tsx:34:15"]["line"] = 99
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

echo "== case 5: duplicate object key in the raw JSON bytes =="
expect_refused "duplicate object key" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault duplicate-key

echo "== case 6: key drift (route_key no longer rebuilds) =="
expect_refused "key drift" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault key-drift

echo "== case 7: normalization drift (outside the frozen 'web/' rule) =="
expect_refused "normalization drift" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault normalization-drift

echo "== case 8: duplicated record (router import binding) =="
expect_refused "duplicate record" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault duplicate-record

echo "== case 9: dropped record (dynamic fact removed) =="
expect_refused "dropped record" \
  python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
    --out-dir "$OUT" --fault dropped-record

echo "== case 10: un-normalized near-miss path must NOT join =="
set +e
python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" \
  --out-dir "$NEARMISS" --fault near-miss
rc=$?
set -e
if [ "$rc" -ne 0 ]; then
  echo "FAIL (near-miss): expected the near-miss build to succeed with the records unmatched, got exit $rc" >&2
  exit 1
fi
python3 - "$NEARMISS" << 'PY'
import json, sys
out = sys.argv[1]
route = json.load(open(out + "/route_path_history.json"))
nav = json.load(open(out + "/navigation_path_history.json"))
unmatched = json.load(open(out + "/unmatched.json"))
summary = json.load(open(out + "/summary.json"))

joined_route_paths = set(route["path_history_records"])
joined_nav_paths = set(nav["path_history_records"])
blob = json.dumps(route) + json.dumps(nav)
problems = []
if "web/src/App.tsz" in blob:
    problems.append("the near-miss key web/src/App.tsz appears in a joined artifact")
if "web/src/App.tsx" in joined_route_paths or "web/src/App.tsx" in joined_nav_paths:
    problems.append("web/src/App.tsx still joined after its key was tampered")
route_unmatched = [e for e in unmatched["route_symbol_without_j05_path_history"]]
nav_unmatched = [e for e in unmatched["navigation_without_j05_path_history"]]
if len(route_unmatched) != 14:
    problems.append("expected 14 route-side unmatched (13 neighborhoods + 1 route table), got %d" % len(route_unmatched))
if len(nav_unmatched) != 5:
    problems.append("expected 5 navigation-side unmatched (App.tsx records), got %d" % len(nav_unmatched))
app_modules = {"src/App.tsx", "web/src/App.tsx"}
for entry in route_unmatched + nav_unmatched:
    rec = entry["record"]
    if rec.get("module") not in app_modules:
        problems.append("unmatched entry outside the tampered module: %r" % rec.get("module"))
    if not entry.get("k07_unmatched_reason"):
        problems.append("unmatched entry without an explicit reason")
rc = summary["join_counts"]["route_symbol_side"]
nc = summary["join_counts"]["navigation_side"]
if rc["neighborhoods_joined"] != 0 or rc["route_tables_joined"] != 0:
    problems.append("route-side joined counts not zero under the near-miss")
if nc["router_imports_unmatched"] + nc["router_import_statements_unmatched"] \
        + nc["router_symbol_usage_sites_unmatched"] != 5:
    problems.append("navigation-side unmatched attach count is not 5")
if problems:
    print("FAIL (near-miss): %s" % "; ".join(problems), file=sys.stderr)
    sys.exit(1)
print("near-miss proof: 0 joined App.tsx records, %d route-side + %d navigation-side unmatched, near-miss key never joined"
      % (len(route_unmatched), len(nav_unmatched)))
PY

echo "ALL 10 GATE CASES PASS"
