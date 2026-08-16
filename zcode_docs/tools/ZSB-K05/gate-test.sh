#!/usr/bin/env bash
# ZSB-K05 negative gates: every case must exit 1 with NO output written.
# Cases: missing input; hash drift; duplicate canonical key in the raw JSON
# bytes; J02 key drift (canonical field no longer rebuilds the dict key);
# J02 dropped record (spine/status count disagreement); J02 status-count
# drift; J02 non-XUI count drift; J05 dropped path record (union count
# mismatch); J05 duplicated consumer record; near-miss declaration path
# (case-folded) must NOT join silently; malformed (./-prefixed) declaration
# path. All scratch dirs are task-private mktemp -d with EXIT-trap cleanup;
# the real worktree is never modified; tamper fixtures live only in $SCRATCH.
set -uo pipefail

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)
SCRATCH=$(mktemp -d /tmp/zsb-k05-gate.XXXXXX)
trap 'rm -rf "$SCRATCH"' EXIT
PASS=0
FAIL=0

J02_REL="zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"
J05_REL="zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"
J02="$REPO/$J02_REL"
J05="$REPO/$J05_REL"

fresh_inputs() {
  rm -rf "$SCRATCH/in" "$SCRATCH/out"
  mkdir -p "$SCRATCH/in/zcode_docs/artifacts/ZSB-J02" \
           "$SCRATCH/in/zcode_docs/artifacts/ZSB-J05"
  cp "$J02" "$SCRATCH/in/$J02_REL"
  cp "$J05" "$SCRATCH/in/$J05_REL"
}

expect_fail() { # $1 = case name, $2 = required stderr fragment, $3 = extra flags
  name=$1; frag=$2; extra=${3:-}
  rm -rf "$SCRATCH/out"
  set +e
  err=$(python3 "$SCRIPT_DIR/build.py" --repo "$SCRATCH/in" --out-dir "$SCRATCH/out" \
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
rm "$SCRATCH/in/$J05_REL"
expect_fail "missing input" "missing input"

# 2. hash drift (byte appended; still valid JSON -> only the pin can catch it)
fresh_inputs
printf ' ' >> "$SCRATCH/in/$J02_REL"
expect_fail "hash drift" "hash mismatch"

# 3. duplicate canonical key in the raw JSON bytes (valid JSON, parse-time gate)
fresh_inputs
python3 - "$SCRATCH/in/$J02_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
items = sorted(d["neighborhoods"].items())
k0, v0 = items[0]
parts = [json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True)]
parts.append(", " + json.dumps(k0) + ": " + json.dumps(v0, sort_keys=True))  # duplicate
for k, v in items[1:]:
    parts.append(", " + json.dumps(k) + ": " + json.dumps(v, sort_keys=True))
out = []
for top_k, top_v in sorted(d.items()):
    if top_k == "neighborhoods":
        body = "{" + "".join(parts) + "}"
    else:
        body = json.dumps(top_v, sort_keys=True)
    out.append('  "%s": %s' % (top_k, body))
open(p, "w").write("{\n" + ",\n".join(out) + "\n}\n")
PY
expect_fail "duplicate canonical key" "duplicate object key" --unsafe-skip-hash-pins

# 4. key drift: a named-type canonical field no longer rebuilds the dict key
fresh_inputs
python3 - "$SCRATCH/in/$J02_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
nb = d["neighborhoods"]
for k in sorted(nb):
    if nb[k]["canonical"]["kind"] not in ("func", "method"):
        nb[k]["canonical"]["position"]["line"] += 1  # key not updated
        break
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "key drift (field/key rebuild)" "key rebuild mismatch" --unsafe-skip-hash-pins

# 5. dropped record: one no_e02_node spine entry deleted (a record would be
#    silently lost; the input's own counts must disagree)
fresh_inputs
python3 - "$SCRATCH/in/$J02_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
nb = d["neighborhoods"]
for k in sorted(nb):
    if nb[k]["e02_join"]["status"] == "no_e02_node":
        del nb[k]
        break
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "dropped record (spine/status count disagreement)" \
  "count disagreement" --unsafe-skip-hash-pins

# 6. unaccounted record class: producer-declared attached count drift
fresh_inputs
python3 - "$SCRATCH/in/$J02_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
d["counts"]["named_type_neighborhoods_attached"] += 1
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "status-count drift" "count disagreement" --unsafe-skip-hash-pins

# 7. non-XUI count drift: a per-record fact total would no longer close
fresh_inputs
python3 - "$SCRATCH/in/$J02_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
for k, v in sorted(d["neighborhoods"].items()):
    if v.get("non_xui_reference_count"):
        v["non_xui_reference_count"] += 1
        break
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "non-XUI count drift" "count disagreement" --unsafe-skip-hash-pins

# 8. dropped J05 path record: the path universe no longer matches its own
#    declared union count (and a joined type would silently lose its path)
fresh_inputs
python3 - "$SCRATCH/in/$J05_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
for k in sorted(d["paths"]):
    if k.endswith(".go") and k.startswith("internal/"):
        del d["paths"][k]
        break
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "dropped J05 path record" "count mismatch" --unsafe-skip-hash-pins

# 9. duplicated record: an I05 consumer edge duplicated (counts adjusted so
#    only the duplicate-record gate can catch it)
fresh_inputs
python3 - "$SCRATCH/in/$J05_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
for k in sorted(d["paths"]):
    prod = d["paths"][k]["producers"]["ZSB-I05"]
    if prod.get("present") and prod.get("consumers"):
        prod["consumers"].append(prod["consumers"][0])
        prod["consumer_count"] = len(prod["consumers"])
        break
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "duplicated I05 consumer record" "duplicate consumer record" \
  --unsafe-skip-hash-pins

# 10. near-miss path must NOT join: a joined declaration path case-folded
#     (key + canonical field rewritten consistently, so rebuild passes) is
#     a hard stop, never a silent join and never a silent non-join
fresh_inputs
python3 - "$SCRATCH/in/$J02_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
nb = d["neighborhoods"]
target_key = None
for k in sorted(nb):
    if nb[k]["canonical"]["kind"] not in ("func", "method"):
        f = nb[k]["canonical"]["position"]["file"]
        head, base = f.rsplit("/", 1)
        folded = head + "/" + base[0].upper() + base[1:]
        if folded != f:
            rec = nb[k]
            rec["canonical"]["position"]["file"] = folded
            stem, pos_field = k.rsplit("|", 1)
            pos_bits = pos_field.split(":")
            pos_bits[0] = folded
            del nb[k]
            nb[stem + "|" + ":".join(pos_bits)] = rec
            target_key = k
            break
assert target_key is not None
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "near-miss case-folded declaration path" \
  "normalized path collision" --unsafe-skip-hash-pins

# 11. malformed declaration path: './'-prefixed (key + field consistent, so
#     the format gate -- not the rebuild gate -- must catch it)
fresh_inputs
python3 - "$SCRATCH/in/$J02_REL" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
nb = d["neighborhoods"]
for k in sorted(nb):
    if nb[k]["canonical"]["kind"] not in ("func", "method"):
        rec = nb[k]
        f = rec["canonical"]["position"]["file"]
        dotted = "./" + f
        rec["canonical"]["position"]["file"] = dotted
        stem, pos_field = k.rsplit("|", 1)
        pos_bits = pos_field.split(":")
        pos_bits[0] = dotted
        del nb[k]
        nb[stem + "|" + ":".join(pos_bits)] = rec
        break
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
expect_fail "malformed (./-prefixed) declaration path" \
  "not repository-relative" --unsafe-skip-hash-pins

echo "gate-test.sh: $PASS PASS, $FAIL FAIL"
[ "$FAIL" -eq 0 ]
