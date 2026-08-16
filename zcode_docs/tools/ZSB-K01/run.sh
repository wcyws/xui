#!/usr/bin/env bash
# ZSB-K01 reproducer: run the frozen-input cross-neighborhood join, write
# callable_to_types.json + type_to_callables.json + unmatched.json +
# summary.json into <out-dir> (default: the repo's committed artifact
# directory), and re-verify the result with the independent checks.
#
# Pure python3 stdlib join over the three accepted inputs (ZSB-J01
# callable_neighborhoods.json; ZSB-J02 type_neighborhoods.json and
# unmatched.json); no Go toolchain, no network, no writes outside
# <out-dir>. Inputs are read from the pinned mailbox commit's git blobs,
# never from a mutable working tree. Run twice into two fresh mktemp dirs
# and compare sha256s to prove byte-identical determinism (see
# zcode_docs/receipts/ZSB-K01.md).
#
# Usage:
#   ./run.sh [<repo-root>] [<mailbox-commit>] [<out-dir>]
#
# Example:
#   ./run.sh /work/zcode-wt/K01 eb03d87ab816e15115adffad8e271519542c1aab /tmp/out
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"
OUT_DIR="${3:-$REPO/zcode_docs/artifacts/ZSB-K01}"
SOURCE_BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

# clean build (the artifact directory is regenerated in full)
python3 "$TOOL_DIR/build.py" --repo "$REPO" --mailbox "$MAILBOX" --out-dir "$OUT_DIR"

sha256sum "$OUT_DIR/callable_to_types.json" "$OUT_DIR/type_to_callables.json" \
          "$OUT_DIR/unmatched.json" "$OUT_DIR/summary.json"

# JSON well-formedness
for f in callable_to_types type_to_callables unmatched summary; do
  python3 -m json.tool "$OUT_DIR/$f.json" > /dev/null
done

# independent verification of the built artifacts (separate code path)
python3 "$TOOL_DIR/verify.py" --repo "$REPO" --mailbox "$MAILBOX" \
        --artifacts "$OUT_DIR"

# representative frozen-source position checks at the read-only source base
bash "$TOOL_DIR/source-check.sh" "$REPO" "$SOURCE_BASE" "$OUT_DIR"

echo "run.sh: OK"
