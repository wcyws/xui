#!/usr/bin/env bash
# ZSB-E16 orchestrator: run the provenance-gated analyzer TWICE — once against
# the read-only frozen source checkout and once against an independent fresh
# clone of the same commit — into two fresh temp out-dirs, prove the outputs
# are byte-identical, then copy them into the final out-dir.
#
# Nothing is written into the read-only source checkout or into the repo
# except the final artifact files. Clones and temp out-dirs live in /tmp and
# are removed afterwards. No npm/node_modules needed (dependency-free).
#
# Usage:
#   ./run.sh [<source-checkout> [<source-commit> [<out-dir>]]]
# Defaults:
#   source-checkout = /work/zcode-wt/src-E
#   source-commit   = 772d0bb93401e62d52b9eaa272c89b810f413de6
#   out-dir         = <repo-root>/zcode_docs/artifacts/ZSB-E16
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$HERE/../../.." && pwd)"
TOOL="$HERE/analyze.mjs"

SOURCE="${1:-/work/zcode-wt/src-E}"
COMMIT="${2:-772d0bb93401e62d52b9eaa272c89b810f413de6}"
OUT_DIR="${3:-$REPO_ROOT/zcode_docs/artifacts/ZSB-E16}"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v git  >/dev/null || { echo "git not found"  >&2; exit 1; }

TMP_BASE="$(mktemp -d /tmp/zsb-e16-run.XXXXXX)"
CLONE="$TMP_BASE/clone"
OUT_A="$TMP_BASE/outA"
OUT_B="$TMP_BASE/outB"
trap 'rm -rf "$TMP_BASE"' EXIT

echo ">> run A: analyzer against the frozen source checkout $SOURCE"
node "$TOOL" "$SOURCE" "$COMMIT" "$OUT_A" > "$TMP_BASE/runA.info"
cat "$TMP_BASE/runA.info"

echo ">> run B: analyzer against an independent fresh clone at $COMMIT"
git clone --quiet --shared --no-checkout "$SOURCE" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$COMMIT"
node "$TOOL" "$CLONE" "$COMMIT" "$OUT_B" > "$TMP_BASE/runB.info"
cat "$TMP_BASE/runB.info"

echo "================ ZSB-E16 two-run determinism proof ================"
sha_a_json=$(sha256sum "$OUT_A/css-class-crossindex.json" | awk '{print $1}')
sha_b_json=$(sha256sum "$OUT_B/css-class-crossindex.json" | awk '{print $1}')
sha_a_md=$(sha256sum "$OUT_A/css-class-crossindex.md" | awk '{print $1}')
sha_b_md=$(sha256sum "$OUT_B/css-class-crossindex.md" | awk '{print $1}')
echo "run A json sha256: $sha_a_json"
echo "run B json sha256: $sha_b_json"
echo "run A md   sha256: $sha_a_md"
echo "run B md   sha256: $sha_b_md"
if [[ "$sha_a_json" != "$sha_b_json" || "$sha_a_md" != "$sha_b_md" ]]; then
  echo "MISMATCH: outputs not byte-identical" >&2
  exit 1
fi
cmp "$OUT_A/css-class-crossindex.json" "$OUT_B/css-class-crossindex.json"
cmp "$OUT_A/css-class-crossindex.md"   "$OUT_B/css-class-crossindex.md"
echo "MATCH: json and md byte-identical (cmp)"

mkdir -p "$OUT_DIR"
cp "$OUT_A/css-class-crossindex.json" "$OUT_DIR/css-class-crossindex.json"
cp "$OUT_A/css-class-crossindex.md"   "$OUT_DIR/css-class-crossindex.md"
echo "artifacts written: $OUT_DIR/css-class-crossindex.json (+ .md) [$sha_a_json]"
echo "==================================================================="
