#!/usr/bin/env bash
# ZSB-G03 reproducer: run the frozen-input provenance-gated cross-index and
# write interfaces.json + test_only.json + mismatches.json + summary.json
# into <out-dir> (default: the repo's committed artifact directory).
#
# Pure python3 stdlib join over the two accepted mailbox artifacts
# (ZSB-F03 interfaces.json, ZSB-F14 types.json); no Go toolchain, no
# network, no writes outside <out-dir>. Run twice into two fresh
# directories and compare sha256s to prove byte-identical determinism
# (see zcode_docs/receipts/ZSB-G03.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/G03 ./g03-run1
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
OUT_DIR="${2:-$REPO/zcode_docs/artifacts/ZSB-G03}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 "$TOOL_DIR/join.py" --repo "$REPO" --out-dir "$OUT_DIR"

# artifact parse self-check (json.tool re-reads every emitted file)
for f in interfaces.json test_only.json mismatches.json summary.json; do
  python3 -m json.tool "$OUT_DIR/$f" >/dev/null
done

sha256sum "$OUT_DIR/interfaces.json" "$OUT_DIR/test_only.json" \
  "$OUT_DIR/mismatches.json" "$OUT_DIR/summary.json"
