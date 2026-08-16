#!/usr/bin/env bash
# ZSB-K07 reproducer: run the frozen-input provenance-gated join and write
# route_path_history.json + navigation_path_history.json + unmatched.json +
# summary.json into <out-dir> (default: the repo's committed artifact
# directory), then prove the negative gates and re-verify the committed
# artifacts independently (hashes, accounting, determinism).
#
# Pure python3 stdlib join over the four accepted inputs (ZSB-J04
# route_symbol_neighborhoods.json / navigation_sites.json / unmatched.json,
# ZSB-J05 path_history_lineage.json); no JS/TS toolchain, no build, no
# network, no writes outside <out-dir> (and the gate-test scratch dirs).
# Inputs are read from the pinned mailbox commit's git blobs, never from a
# mutable working tree. Determinism is proved twice: by verify.py (two
# fresh isolated rebuilds byte-compared against the committed artifacts)
# and again below with an explicit pair of mktemp dirs.
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/K07 eb03d87ab816e15115adffad8e271519542c1aab /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-K07}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

echo "== clean build into $OUT_DIR =="
python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

for f in route_path_history.json navigation_path_history.json \
         unmatched.json summary.json; do
  python3 -m json.tool "$OUT_DIR/$f" > /dev/null
done
sha256sum "$OUT_DIR/route_path_history.json" \
          "$OUT_DIR/navigation_path_history.json" \
          "$OUT_DIR/unmatched.json" \
          "$OUT_DIR/summary.json"

echo "== negative gates =="
bash "$TOOL_DIR/gate-test.sh" "$REPO" "$MAILBOX"

echo "== independent verification of the committed artifacts =="
python3 "$TOOL_DIR/verify.py" --repo "$REPO" --mailbox "$MAILBOX" \
        --artifacts "$OUT_DIR"

echo "== explicit two-isolated-build determinism proof =="
ISO1=$(mktemp -d /tmp/zsb-k07-iso1-XXXXXX)
ISO2=$(mktemp -d /tmp/zsb-k07-iso2-XXXXXX)
trap 'rm -rf "$ISO1" "$ISO2"' EXIT
python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$ISO1"
python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$ISO2"
for f in route_path_history.json navigation_path_history.json \
         unmatched.json summary.json; do
  cmp "$ISO1/$f" "$ISO2/$f"
  cmp "$ISO1/$f" "$OUT_DIR/$f"
done
echo "run.sh: OK (build + gates + verify + determinism)"
