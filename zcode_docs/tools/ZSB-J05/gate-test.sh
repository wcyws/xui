#!/usr/bin/env bash
# ZSB-J05 gate tests: prove the provenance gates FIRE on tampered inputs.
#
# Every case below feeds deliberately wrong content through build.py's
# --override PATH=FILE / --repin PATH=SHA256 hooks (which exist ONLY here)
# and asserts a non-zero exit with no output written. The final case is a
# clean control build that must succeed.
#
# Usage: ./gate-test.sh [<repo-root>] [<input-base-commit>]
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
INPUT_BASE="${2:-f1bb635d31e3da06173821511014686e59c4bbea}"

G09F="zcode_docs/artifacts/ZSB-G09/files.json"
G09C="zcode_docs/artifacts/ZSB-G09/commits.json"
I05L="zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json"
I05R="zcode_docs/artifacts/ZSB-I05/reverse_consumers.json"
I04P="zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
fails=0

expect_reject() { # name, extra-args...
  local name="$1"; shift
  local out="$TMP/out-$name"
  rm -rf "$out"
  if python3 "$TOOL_DIR/build.py" --repo "$REPO" --input-base "$INPUT_BASE" \
       --out "$out" "$@" >/dev/null 2>"$TMP/err-$name"; then
    echo "FAIL (accepted tampered input): $name"; fails=$((fails+1))
  elif [ -e "$out" ]; then
    echo "FAIL (wrote output despite gate): $name"; fails=$((fails+1))
  else
    echo "pass (rejected, no output): $name :: $(head -c 160 "$TMP/err-$name")"
  fi
}

extract() { git -C "$REPO" cat-file "blob" "$INPUT_BASE:$1" >"$TMP/$2"; }

# 1. hash mismatch: a single flipped byte in the I04 input
extract "$I04P" i04.json
python3 - "$TMP/i04.json" <<'PY'
import sys
p=sys.argv[1]; s=open(p).read()
open(p,"w").write(s.replace('"task_id": "ZSB-I04"','"task_id": "ZSB-I04" ',1))
PY
expect_reject hash-mismatch --override "$I04P=$TMP/i04.json"

# 2. duplicate exact path: G09 files row duplicated (re-pinned to pass hash)
extract "$G09F" g09f.json
python3 - "$TMP/g09f.json" <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p))
d["files"].append(dict(d["files"][0]))
json.dump(d,open(p,"w"),sort_keys=True)
PY
NEWHASH="$(sha256sum "$TMP/g09f.json" | cut -d' ' -f1)"
expect_reject duplicate-path --override "$G09F=$TMP/g09f.json" --repin "$G09F=$NEWHASH"

# 3. commit subject disagreement: I04 H10 last-touch subject tampered
extract "$I04P" i04b.json
python3 - "$TMP/i04b.json" <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p))
for e in d["paths"]["cmd/xnode/version.go"]["producers"]["ZSB-H10"].get("declarations",{}).values():
    flt=e.get("provenance",{}).get("file_last_touch")
    if flt: flt["subject"]="tampered subject"
json.dump(d,open(p,"w"),sort_keys=True)
PY
NEWHASH="$(sha256sum "$TMP/i04b.json" | cut -d' ' -f1)"
expect_reject subject-disagreement --override "$I04P=$TMP/i04b.json" --repin "$I04P=$NEWHASH"

# 4. inversion imbalance: one consumer edge removed from reverse_consumers
extract "$I05R" i05r.json
python3 - "$TMP/i05r.json" <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p))
i0=d["inputs"][0]
i0["consumers"].pop()
i0["consumer_count"]-=1
d["counts"]["reverse_edges"]-=1
json.dump(d,open(p,"w"),sort_keys=True)
PY
NEWHASH="$(sha256sum "$TMP/i05r.json" | cut -d' ' -f1)"
expect_reject inversion-imbalance --override "$I05R=$TMP/i05r.json" --repin "$I05R=$NEWHASH"

# 5. accounting: one G09 commit record dropped (unaccounted/commit count)
extract "$G09C" g09c.json
python3 - "$TMP/g09c.json" <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p))
d["commits"].pop()
d["meta"]["counts"]["b08_commits"]-=1
json.dump(d,open(p,"w"),sort_keys=True)
PY
NEWHASH="$(sha256sum "$TMP/g09c.json" | cut -d' ' -f1)"
expect_reject unaccounted-record --override "$G09C=$TMP/g09c.json" --repin "$G09C=$NEWHASH"

# 6. base mismatch: I05 lineage declares a different source base
extract "$I05L" i05l.json
python3 - "$TMP/i05l.json" <<'PY'
import json,sys
p=sys.argv[1]; d=json.load(open(p))
d["meta"]["source_base_commit"]="0000000000000000000000000000000000000000"
json.dump(d,open(p,"w"),sort_keys=True)
PY
NEWHASH="$(sha256sum "$TMP/i05l.json" | cut -d' ' -f1)"
expect_reject base-mismatch --override "$I05L=$TMP/i05l.json" --repin "$I05L=$NEWHASH"

# 7. control: clean build must succeed and write all five outputs
OUT="$TMP/out-control"
if python3 "$TOOL_DIR/build.py" --repo "$REPO" --input-base "$INPUT_BASE" \
     --out "$OUT" >/dev/null 2>"$TMP/err-control" \
   && [ "$(ls -1 "$OUT" | wc -l)" -eq 5 ]; then
  echo "pass (clean control build): 5 outputs written"
else
  echo "FAIL (clean control build rejected): $(head -c 160 "$TMP/err-control")"
  fails=$((fails+1))
fi

if [ "$fails" -eq 0 ]; then
  echo "gate-test: ALL CASES PASS"
  exit 0
fi
echo "gate-test: $fails FAILURES"
exit 1
