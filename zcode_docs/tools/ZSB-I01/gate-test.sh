#!/bin/sh
# ZSB-I01 negative gates: every case must exit 1 with NO output written.
# Cases: missing input, hash drift, key drift (field rebuild), identity
# disagreement (renamed canonical key), duplicate canonical key.
# All scratch dirs are task-private mktemp -d with EXIT-trap cleanup; the real
# worktree is never modified.
set -u
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)
SCRATCH=$(mktemp -d /tmp/zsb-i01-gate.XXXXXX)
trap 'rm -rf "$SCRATCH"' EXIT
PASS=0
FAIL=0

# Inputs are read from an --in dir mirror so the real worktree stays untouched.
H01="$REPO/zcode_docs/artifacts/ZSB-H01/callable_signatures.json"
H03="$REPO/zcode_docs/artifacts/ZSB-H03/error_sites.json"
H04="$REPO/zcode_docs/artifacts/ZSB-H04/constant_uses.json"
H10="$REPO/zcode_docs/artifacts/ZSB-H10/declarations_provenance.json"

fresh_inputs() {
  rm -rf "$SCRATCH/in" "$SCRATCH/out"
  mkdir -p "$SCRATCH/in/zcode_docs/artifacts/ZSB-H01" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-H03" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-H04" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-H10"
  cp "$H01" "$SCRATCH/in/zcode_docs/artifacts/ZSB-H01/"
  cp "$H03" "$SCRATCH/in/zcode_docs/artifacts/ZSB-H03/"
  cp "$H04" "$SCRATCH/in/zcode_docs/artifacts/ZSB-H04/"
  cp "$H10" "$SCRATCH/in/zcode_docs/artifacts/ZSB-H10/"
}

expect_fail() { # $1 = case name, $2 = required stderr fragment, $3 = extra flags
  name=$1; frag=$2; extra=${3:-}
  rm -rf "$SCRATCH/out"
  set +e
  err=$(python3 "$SCRIPT_DIR/join.py" --repo "$SCRATCH/in" --out "$SCRATCH/out" \
        $extra 2>&1 >/dev/null)
  rc=$?
  set -e
  if [ "$rc" -eq 1 ] && printf '%s' "$err" | grep -q "GATE FAIL" \
     && printf '%s' "$err" | grep -q "$frag" && [ ! -e "$SCRATCH/out" ]; then
    echo "PASS  $name  (exit 1, no output; stderr: $(printf '%s' "$err" | head -1))"
    PASS=$((PASS+1))
  else
    echo "FAIL  $name  (rc=$rc; stderr: $err; out exists: $([ -e "$SCRATCH/out" ] && echo yes || echo no))"
    FAIL=$((FAIL+1))
  fi
}

set -e

# 1. missing input
fresh_inputs
rm "$SCRATCH/in/zcode_docs/artifacts/ZSB-H03/error_sites.json"
expect_fail "missing input" "missing input"

# 2. hash drift (byte appended; still valid JSON -> only the pin can catch it)
fresh_inputs
printf ' ' >> "$SCRATCH/in/zcode_docs/artifacts/ZSB-H04/constant_uses.json"
expect_fail "hash drift" "hash mismatch"

# 3. key drift: canonical field no longer rebuilds the dict key
#    (--unsafe-skip-hash-pins lets the deeper gate be reached on a tampered copy)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-H01/callable_signatures.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = sorted(d["callable_signatures"])[0]
d["callable_signatures"][k]["canonical"]["position"]["line"] += 1  # key not updated
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "key drift (field/key rebuild)" "key rebuild mismatch" --unsafe-skip-hash-pins

# 4. identity disagreement: H01 key renamed consistently, so internal rebuilds
#    pass but the ZSB-H10 callable universe no longer agrees
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-H01/callable_signatures.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = sorted(d["callable_signatures"])[0]
rec = d["callable_signatures"].pop(k)
rec["canonical"]["name"] = rec["canonical"]["name"] + "Drift"
c = rec["canonical"]; pos = c["position"]
nk = "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"], c["name"], c["kind"],
                               pos["file"], pos["line"], pos["column"])
d["callable_signatures"][nk] = rec
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "identity disagreement (renamed canonical key)" \
  "callable-kind key set disagrees with the ZSB-H01 universe" --unsafe-skip-hash-pins

# 5. duplicate canonical key in the raw JSON bytes (valid JSON, parse-time gate)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-H01/callable_signatures.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
items = sorted(d["callable_signatures"].items())
k0, v0 = items[0]
parts = [json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True)]
parts.append(", " + json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True))  # duplicate key
for k, v in items[1:]:
    parts.append(", " + json.dumps(k) + ": " + json.dumps(v, sort_keys=True))
text = ('{\n  "callable_signatures": {' + "".join(parts) + '},\n'
        '  "counts": ' + json.dumps(d["counts"], sort_keys=True) + ',\n'
        '  "meta": ' + json.dumps(d["meta"], sort_keys=True) + '\n}\n')
open(p, "w").write(text)
PY
expect_fail "duplicate canonical key" "duplicate object key" --unsafe-skip-hash-pins

echo "gate-test.sh: $PASS PASS, $FAIL FAIL"
[ "$FAIL" -eq 0 ]
