#!/usr/bin/env bash
# ZSB-F04 orchestrator: provenance-gate the three accepted input artifacts,
# build the explorer dataset twice, prove byte-identical output, install the
# generated files next to the hand-written static page, then run the offline
# assertions (no-network grep + headless node exercise of the same query
# functions the page uses).
#
# Nothing outside zcode_docs/{tools,artifacts,receipts}/ZSB-F04 is written.
# Usage: ./run.sh
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
REPO=$(git -C "$SCRIPT_DIR" rev-parse --show-toplevel)
ARTIFACT_DIR="$REPO/zcode_docs/artifacts/ZSB-F04"
TOOL_DIR="$SCRIPT_DIR"

MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee
SOURCE_BASE=147231777d3e84e2519df8f27f4166bd506cc8be

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }
command -v node    >/dev/null || { echo "node not found"    >&2; exit 1; }

# sanity: the mailbox base must be an ancestor of HEAD (run on the final tree)
if ! git -C "$REPO" merge-base --is-ancestor "$MAILBOX_BASE" HEAD; then
  echo "mailbox base $MAILBOX_BASE is not an ancestor of HEAD" >&2
  exit 1
fi

tmp_a=$(mktemp -d)
tmp_b=$(mktemp -d)
trap 'rm -rf "$tmp_a" "$tmp_b"' EXIT

echo ">> run 1: provenance-gated build -> $tmp_a"
python3 "$TOOL_DIR/build_data.py" -repo "$REPO" -source-commit "$SOURCE_BASE" -out "$tmp_a"

echo ">> run 2: provenance-gated build -> $tmp_b"
python3 "$TOOL_DIR/build_data.py" -repo "$REPO" -source-commit "$SOURCE_BASE" -out "$tmp_b"

echo ">> two-run byte-identity proof (data.js, summary.json)"
sha_a_data=$(sha256sum "$tmp_a/data.js"     | awk '{print $1}')
sha_b_data=$(sha256sum "$tmp_b/data.js"     | awk '{print $1}')
sha_a_sum=$(sha256sum "$tmp_a/summary.json" | awk '{print $1}')
sha_b_sum=$(sha256sum "$tmp_b/summary.json" | awk '{print $1}')
echo "run1 data.js     sha256: $sha_a_data"
echo "run2 data.js     sha256: $sha_b_data"
echo "run1 summary.json sha256: $sha_a_sum"
echo "run2 summary.json sha256: $sha_b_sum"
if [[ "$sha_a_data" != "$sha_b_data" || "$sha_a_sum" != "$sha_b_sum" ]]; then
  echo "MISMATCH: generated output NOT byte-identical" >&2
  exit 1
fi
echo "MATCH: byte-identical"

echo ">> installing generated files into $ARTIFACT_DIR"
cp "$tmp_a/data.js" "$ARTIFACT_DIR/data.js"
cp "$tmp_a/summary.json" "$ARTIFACT_DIR/summary.json"

echo ">> no-network assertion over generated assets (must be zero matches)"
net_status=0
for token in 'http://' 'https://' 'fetch(' 'XMLHttpRequest' 'WebSocket' 'importmap' 'integrity='; do
  files=$(grep -R -F -l -- "$token" "$ARTIFACT_DIR" 2>/dev/null || true)
  if [[ -n "$files" ]]; then
    echo "FAIL: token '$token' found in:" >&2
    echo "$files" >&2
    grep -R -F -n -- "$token" "$ARTIFACT_DIR" >&2 || true
    net_status=1
  else
    echo "PASS  zero matches for '$token'"
  fi
done
[[ "$net_status" -eq 0 ]] || exit 1

echo ">> headless exercise of the page query logic (same functions the browser runs)"
node "$TOOL_DIR/verify.mjs" "$ARTIFACT_DIR" "$REPO"

echo ">> artifact parse checks"
python3 -m json.tool "$ARTIFACT_DIR/summary.json" >/dev/null && echo "PASS  summary.json parses"
node -e "
const fs = require('fs');
(0, eval)(fs.readFileSync(process.argv[1], 'utf8'));
const d = globalThis.ZSB_F04_DATA;
if (!d || d.goSymbols.length !== 835 || d.tsExports.length !== 114 || d.interfaceSatisfaction.length !== 126) {
  console.error('FAIL: data.js sanity counts'); process.exit(1);
}
console.log('PASS  data.js evaluates; go=835 ts=114 iface=126');
" "$ARTIFACT_DIR/data.js"

echo "================ ZSB-F04 run complete ================"
sha256sum "$ARTIFACT_DIR"/index.html "$ARTIFACT_DIR"/explorer.css \
  "$ARTIFACT_DIR"/explorer.js "$ARTIFACT_DIR"/data.js "$ARTIFACT_DIR"/summary.json
echo "======================================================"
