#!/bin/sh
# ZSB-K04 negative gates: every case must exit 1 with NO output written.
# Cases: missing input; hash drift; J01 key drift (canonical field rebuild);
# J01 record dropped (declared count disagrees with the rebuilt universe);
# duplicated record (raw duplicate J05 path key in the JSON bytes);
# J05 count drift (one path record dropped, declared count untouched);
# self-consistent silent drop (J05 path removed AND its declared counts
# fixed up; only the cross-producer provenance gate can catch it);
# near-miss trailing slash; near-miss letter case (both must NOT join);
# J05 producer-view drift (G09 present flag flipped).
# All scratch dirs are task-private mktemp -d with EXIT-trap cleanup; the real
# worktree is never modified.
set -u
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)
SCRATCH=$(mktemp -d /tmp/zsb-k04-gate.XXXXXX)
trap 'rm -rf "$SCRATCH"' EXIT
PASS=0
FAIL=0

# Inputs are read from an --in dir mirror so the real worktree stays untouched.
J01="$REPO/zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json"
J05="$REPO/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"

fresh_inputs() {
  rm -rf "$SCRATCH/in" "$SCRATCH/out"
  mkdir -p "$SCRATCH/in/zcode_docs/artifacts/ZSB-J01" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05"
  cp "$J01" "$SCRATCH/in/zcode_docs/artifacts/ZSB-J01/"
  cp "$J05" "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/"
}

expect_fail() { # $1 = case name, $2 = required stderr fragment, $3 = extra flags
  name=$1; frag=$2; extra=${3:-}
  rm -rf "$SCRATCH/out"
  set +e
  err=$(python3 "$SCRIPT_DIR/build.py" --repo "$SCRATCH/in" --out "$SCRATCH/out" \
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
rm "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"
expect_fail "missing input" "missing input"

# 2. hash drift (byte appended; still valid JSON -> only the pin can catch it)
fresh_inputs
printf ' ' >> "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"
expect_fail "hash drift" "hash mismatch"

# 3. key drift: J01 canonical field no longer rebuilds the dict key
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = sorted(d["callable_neighborhoods"])[0]
d["callable_neighborhoods"][k]["canonical"]["position"]["line"] += 1  # key not updated
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "key drift (field/key rebuild)" "key rebuild mismatch" --unsafe-skip-hash-pins

# 4. dropped record: one J01 callable removed, declared count untouched
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = sorted(d["callable_neighborhoods"])[0]
del d["callable_neighborhoods"][k]
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "dropped J01 record (declared count drift)" "callable count drift" --unsafe-skip-hash-pins

# 5. duplicated record: raw duplicate J05 path key in the JSON bytes
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
items = sorted(d["paths"].items())
k0, v0 = items[0]
parts = [json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True)]
parts.append(", " + json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True))  # duplicate
for k, v in items[1:]:
    parts.append(", " + json.dumps(k) + ": " + json.dumps(v, sort_keys=True))
text = ('{\n  "checks": ' + json.dumps(d["checks"], sort_keys=True) + ',\n'
        '  "counts": ' + json.dumps(d["counts"], sort_keys=True) + ',\n'
        '  "meta": ' + json.dumps(d["meta"], sort_keys=True) + ',\n'
        '  "paths": {' + "".join(parts) + '}\n}\n')
open(p, "w").write(text)
PY
expect_fail "duplicated J05 path key" "duplicate object key" --unsafe-skip-hash-pins

# 6. J05 count drift: one path record dropped, declared counts untouched
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = sorted(d["paths"])[-1]
del d["paths"][k]                      # counts.union_paths still says 585
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "dropped J05 path (declared count drift)" "paths count drift" --unsafe-skip-hash-pins

# 7. self-consistent silent drop: a joined path removed AND every declared
#    J05 count fixed up; only the J01<->J05 cross-producer provenance gate
#    (the callables in that file declare g09_file_join=exact_path_match)
#    can catch the vanished path
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = "cmd/xnode/bootstrap.go"
rec = d["paths"].pop(k)
d["counts"]["union_paths"] -= 1
d["counts"]["union_by_producer_view"]["ZSB-G09"] -= 1
if rec["producers"]["ZSB-I04"]["present"]:
    d["counts"]["union_by_producer_view"]["ZSB-I04"] -= 1
if rec["producers"]["ZSB-I05"]["present"]:
    d["counts"]["union_by_producer_view"]["ZSB-I05"] -= 1
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "silent drop (self-consistent J05 count fix-up)" \
  "cross-producer G09 join disagreement" --unsafe-skip-hash-pins

# 8. near-miss: trailing slash added to a joined J05 path key (must NOT join)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = "cmd/xnode/bootstrap.go"
d["paths"][k + "/"] = d["paths"].pop(k)  # exact key gone; near-miss only
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "near-miss path (trailing slash must not join)" "near-miss" --unsafe-skip-hash-pins

# 9. near-miss: letter case of a joined J05 path key uppercased (must NOT join)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = "cmd/xnode/bootstrap.go"
d["paths"][k.upper()] = d["paths"].pop(k)
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "near-miss path (letter case must not join)" "near-miss" --unsafe-skip-hash-pins

# 10. J05 producer-view drift: a G09 present flag flipped to false
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05/path_history_lineage.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = "cmd/xnode/bootstrap.go"
d["paths"][k]["producers"]["ZSB-G09"]["present"] = False
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "J05 producer-view drift (G09 present flipped)" \
  "union_by_producer_view drift" --unsafe-skip-hash-pins

# 11. cross-producer provenance disagreement: J01 file_last_touch tampered on
#     a joined callable (self-consistent inside J01; only the J01<->J05
#     agreement gate can catch it)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = sorted(d["callable_neighborhoods"])[0]
prov = d["callable_neighborhoods"][k]["i01_dossier"]["provenance_facts"]["provenance"]
if prov["file_last_touch"]:
    prov["file_last_touch"]["commit_sha"] = \
        "0" * 39 + prov["file_last_touch"]["commit_sha"][-1]
else:
    sys.exit("first record has no file_last_touch; pick another")
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "cross-producer file_last_touch disagreement" \
  "cross-producer file_last_touch disagreement" --unsafe-skip-hash-pins

echo "gate-test.sh: $PASS PASS, $FAIL FAIL"
[ "$FAIL" -eq 0 ]
