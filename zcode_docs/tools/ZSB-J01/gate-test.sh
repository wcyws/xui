#!/bin/sh
# ZSB-J01 negative gates: every case must exit 1 with NO output written.
# Cases: missing input, hash drift, key drift (canonical field rebuild),
# canonical-position conflict (E03 declaration position tampered),
# forward/reverse inversion disagreement (site dropped on the reverse side),
# unaccounted producer record (E03 test_reference_count tampered),
# duplicate canonical key in the raw JSON bytes.
# All scratch dirs are task-private mktemp -d with EXIT-trap cleanup; the real
# worktree is never modified.
set -u
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)
SCRATCH=$(mktemp -d /tmp/zsb-j01-gate.XXXXXX)
trap 'rm -rf "$SCRATCH"' EXIT
PASS=0
FAIL=0

# Inputs are read from an --in dir mirror so the real worktree stays untouched.
I01="$REPO/zcode_docs/artifacts/ZSB-I01/callable_dossiers.json"
FWD="$REPO/zcode_docs/artifacts/ZSB-E01/caller_to_callee.json"
REV="$REPO/zcode_docs/artifacts/ZSB-E01/callee_to_caller.json"
UNR="$REPO/zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json"
E03="$REPO/zcode_docs/artifacts/ZSB-E03/test_references.json"
G05="$REPO/zcode_docs/artifacts/ZSB-G05/callable_facets.json"
G05N="$REPO/zcode_docs/artifacts/ZSB-G05/non_callable_sites.json"

fresh_inputs() {
  rm -rf "$SCRATCH/in" "$SCRATCH/out"
  mkdir -p "$SCRATCH/in/zcode_docs/artifacts/ZSB-I01" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-E01" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-E03" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-G05"
  cp "$I01" "$SCRATCH/in/zcode_docs/artifacts/ZSB-I01/"
  cp "$FWD" "$REV" "$UNR" "$SCRATCH/in/zcode_docs/artifacts/ZSB-E01/"
  cp "$E03" "$SCRATCH/in/zcode_docs/artifacts/ZSB-E03/"
  cp "$G05" "$G05N" "$SCRATCH/in/zcode_docs/artifacts/ZSB-G05/"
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
rm "$SCRATCH/in/zcode_docs/artifacts/ZSB-E01/callee_to_caller.json"
expect_fail "missing input" "missing input"

# 2. hash drift (byte appended; still valid JSON -> only the pin can catch it)
fresh_inputs
printf ' ' >> "$SCRATCH/in/zcode_docs/artifacts/ZSB-G05/callable_facets.json"
expect_fail "hash drift" "hash mismatch"

# 3. key drift: I01 canonical field no longer rebuilds the dict key
#    (--unsafe-skip-hash-pins lets the deeper gate be reached on a tampered copy)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-I01/callable_dossiers.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
k = sorted(d["callable_dossiers"])[0]
d["callable_dossiers"][k]["canonical"]["position"]["line"] += 1  # key not updated
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "key drift (field/key rebuild)" "key rebuild mismatch" --unsafe-skip-hash-pins

# 4. canonical-position conflict: E03 declaration line tampered on a joined
#    func/method declaration (same 4-field identity, different position)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-I01/callable_dossiers.json" \
         "$SCRATCH/in/zcode_docs/artifacts/ZSB-E03/test_references.json" <<'PY'
import json, sys
i01, e03p = sys.argv[1], sys.argv[2]
spine = json.load(open(i01))["callable_dossiers"]
k = sorted(spine)[0]
c = spine[k]["canonical"]
d = json.load(open(e03p))
for rec in d["declarations"]:
    if (rec["package_path"], rec["receiver"], rec["name"], rec["kind"]) == \
       (c["package_path"], c["receiver"], c["name"], c["kind"]):
        rec["declaration_line"] += 1  # same identity, different position
        break
json.dump(d, open(e03p, "w"), sort_keys=True, indent=2)
PY
expect_fail "canonical-position conflict (E03 declaration position)" \
  "canonical-position conflict" --unsafe-skip-hash-pins

# 5. forward/reverse inversion disagreement: one site dropped from the reverse
#    side of an edge that has multiple sites (counts adjusted so the reverse
#    record stays internally consistent; only the inversion gate can catch it)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-E01/callee_to_caller.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
for rec in d["callees"]:
    for cr in rec["callers"]:
        if cr["site_count"] > 1:
            cr["sites"] = cr["sites"][:-1]
            cr["site_count"] -= 1
            rec["incoming_count"] -= 1
            json.dump(d, open(p, "w"), sort_keys=True, indent=2)
            sys.exit(0)
sys.exit("no multi-site edge found")
PY
expect_fail "forward/reverse inversion disagreement (reverse site dropped)" \
  "forward/reverse site lists disagree" --unsafe-skip-hash-pins

# 6. unaccounted producer record: E03 test_reference_count disagrees with the
#    references array (a reference site would be silently lost)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-E03/test_references.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
for rec in d["declarations"]:
    if rec["test_reference_count"] > 0:
        rec["test_reference_count"] += 1
        break
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "unaccounted record (E03 reference count)" \
  "test_reference_count" --unsafe-skip-hash-pins

# 7. duplicate canonical key in the raw JSON bytes (valid JSON, parse-time gate)
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-I01/callable_dossiers.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
items = sorted(d["callable_dossiers"].items())
k0, v0 = items[0]
parts = [json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True)]
parts.append(", " + json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True))  # duplicate
for k, v in items[1:]:
    parts.append(", " + json.dumps(k) + ": " + json.dumps(v, sort_keys=True))
text = ('{\n  "callable_dossiers": {' + "".join(parts) + '},\n'
        '  "counts": ' + json.dumps(d["counts"], sort_keys=True) + ',\n'
        '  "meta": ' + json.dumps(d["meta"], sort_keys=True) + '\n}\n')
open(p, "w").write(text)
PY
expect_fail "duplicate canonical key" "duplicate object key" --unsafe-skip-hash-pins

# 8. E01 unresolved accounting: producer-declared unresolved_count drift
fresh_inputs
python3 - "$SCRATCH/in/zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
d["unresolved_count"] += 1
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "unaccounted record (E01 unresolved_count drift)" \
  "unresolved_count" --unsafe-skip-hash-pins

echo "gate-test.sh: $PASS PASS, $FAIL FAIL"
[ "$FAIL" -eq 0 ]
