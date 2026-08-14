#!/usr/bin/env bash
# ZSB-E16 orchestrator: provide the frozen real TS/TSX parser (typescript,
# exact version+integrity pinned by web/package-lock.json at the frozen source
# base — installed into a scratch cache OUTSIDE the repository, never
# committed), then run the provenance-gated analyzer TWICE — once against the
# read-only frozen source checkout and once against an independent fresh clone
# of the same commit — into two fresh temp out-dirs, prove the outputs are
# byte-identical, then copy them into the final out-dir.
#
# Nothing is written into the read-only source checkout or into the repo
# except the final artifact files. Clones, the parser scratch cache (default
# /tmp/zsb-e16-ts-cache, override ZSB_E16_TS_CACHE) and temp out-dirs live
# outside the repo and are not committed; no product dependency is added.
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
# shellcheck source=ts-parser.sh
. "$HERE/ts-parser.sh"

SOURCE="${1:-/work/zcode-wt/src-E}"
COMMIT="${2:-772d0bb93401e62d52b9eaa272c89b810f413de6}"
OUT_DIR="${3:-$REPO_ROOT/zcode_docs/artifacts/ZSB-E16}"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v git  >/dev/null || { echo "git not found"  >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }

TS_NM="$(zsb_e16_ts_parser_dir)" || { echo "frozen ts parser setup failed" >&2; exit 1; }
echo ">> frozen TS/TSX parser (scratch, outside the repo): $TS_NM"
echo ">>   $(node -p '"typescript " + require(process.argv[1] + "/package.json").version' "$TS_NM/typescript") (pinned by web/package-lock.json at $COMMIT)"

TMP_BASE="$(mktemp -d /tmp/zsb-e16-run.XXXXXX)"
CLONE="$TMP_BASE/clone"
OUT_A="$TMP_BASE/outA"
OUT_B="$TMP_BASE/outB"
trap 'rm -rf "$TMP_BASE"' EXIT

echo ">> run A: analyzer against the frozen source checkout $SOURCE"
node "$TOOL" "$SOURCE" "$COMMIT" "$OUT_A" "$TS_NM" > "$TMP_BASE/runA.info"
cat "$TMP_BASE/runA.info"

echo ">> run B: analyzer against an independent fresh clone at $COMMIT"
git clone --quiet --shared --no-checkout "$SOURCE" "$CLONE"
git -C "$CLONE" checkout --quiet --detach "$COMMIT"
node "$TOOL" "$CLONE" "$COMMIT" "$OUT_B" "$TS_NM" > "$TMP_BASE/runB.info"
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
