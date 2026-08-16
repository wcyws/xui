#!/usr/bin/env bash
# ZSB-K03 negative gate tests: prove the provenance and structural gates fire
# (exit 1, no output, distinctive GATE FAIL fragment) on tampered inputs.
#
# Each case seeds a task-private throwaway git clone (--shared alternates to
# the real object store, never mutated) detached at the frozen mailbox base,
# applies one targeted tamper, commits it, and runs build.py against the
# tampered HEAD. Cases that target structural gates re-pin the tampered
# input to its new sha256 via --pin so the run reaches the gate under test;
# the digest cases deliberately do NOT re-pin. --pin is used by this test
# harness only, never for real output.
#
# The real worktree is never modified; no fixed/global scratch paths.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"

SCRATCH="$(mktemp -d /tmp/zsb-k03-gatetest.XXXXXX)"
trap 'rm -rf "$SCRATCH"' EXIT

PASS=0; FAIL=0

expect_gate() { # expect_gate <case> <expected-fragment> <repo> [pin args...]
  local case="$1" fragment="$2" repo="$3"; shift 3
  local out="$SCRATCH/out-$case"
  mkdir -p "$out"
  local stderr rc files
  stderr="$(python3 "$TOOL_DIR/build.py" --repo "$repo" --mailbox HEAD \
              --out-dir "$out" "$@" 2>&1 >/dev/null)"; rc=$?
  files="$(ls -A "$out" | wc -l)"
  if [ "$rc" -eq 1 ] && [ "$files" -eq 0 ] && \
     printf '%s' "$stderr" | grep -q "GATE FAIL" && \
     printf '%s' "$stderr" | grep -q "$fragment"; then
    echo "PASS $case -> exit 1, no output, gate message matches '$fragment'"
    PASS=$((PASS+1))
  else
    echo "FAIL $case rc=$rc files=$files stderr=$stderr"
    FAIL=$((FAIL+1))
  fi
}

seed_clone() { # seed_clone <dir>
  git clone --quiet --shared --no-checkout "$REPO" "$1" >/dev/null 2>&1
  git -C "$1" checkout --quiet --detach "$MAILBOX"
  git -C "$1" config user.email t@t
  git -C "$1" config user.name zsb-k03-gatetest
}

JT=zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json
JH=zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json
J2=zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json

pin_args() { # pin_args <repo> <path> -> --pin path=sha
  printf '%s--pin %s=%s' '' "$2" \
    "$(git -C "$1" show "HEAD:$2" | sha256sum | cut -d' ' -f1)"
}

commit_tamper() { # commit_tamper <repo> <msg>
  git -C "$1" add -A
  git -C "$1" commit -qm "$2"
}

# tamper <case> <fragment> <input-path> <mode>
# Applies one JSON surgery to <input-path> inside a fresh seed clone,
# commits it, re-pins it and expects the named gate fragment.
tamper() {
  local case="$1" fragment="$2" path="$3" mode="$4"
  local r="$SCRATCH/r-$case"
  seed_clone "$r"
  if ! python3 - "$r/$JT" "$r/$JH" "$r/$J2" "$r/$path" "$mode" <<'PY'
import copy, json, sys
jt_path, jh_path, j2_path, path, mode = sys.argv[1:6]
d = json.load(open(path))
jt = json.load(open(jt_path)) if path != jt_path else d
j2 = json.load(open(j2_path)) if path != j2_path else d
done = False

def refs():
    for nb in jt["neighborhoods"]:
        for pr in nb["production_references"]:
            yield nb, pr

if mode == "count-drift":
    # silent drop: remove one reference, keep the per-enclosure count stale
    for nb, pr in refs():
        nb["production_references"].pop()
        done = True
        break
elif mode == "dup-site":
    # duplicate reference site identity under another enclosure, counts kept
    # consistent so only the site-identity gate can catch it
    src = None
    for nb, pr in refs():
        src = (nb, copy.deepcopy(pr))
        break
    for nb, pr in refs():
        if nb is not src[0] and nb is not jt["neighborhoods"][0]:
            nb["production_references"].append(copy.deepcopy(src[1]))
            nb["production_reference_count"] += 1
            done = True
            break
elif mode == "order-drift":
    jt["neighborhoods"].reverse()
    done = True
elif mode == "neighborhood-count-drift":
    jt["neighborhood_count"] += 1
    done = True
elif mode == "receiver-on-type":
    for nb, pr in refs():
        if pr["production_declaration"]["kind"] == "type":
            pr["production_declaration"]["receiver"] = "Bogus"
            done = True
            break
elif mode == "kind-conflict":
    # retarget a declared-type reference at the exact identity of a J02
    # func record: producer identity disagreement, hard stop
    func = None
    for key, rec in j2["neighborhoods"].items():
        if rec["canonical"]["kind"] == "func":
            func = rec["canonical"]
            break
    for nb, pr in refs():
        if pr["production_declaration"]["kind"] == "type":
            pd = pr["production_declaration"]
            pd["package_path"] = func["package_path"]
            pd["name"] = func["name"]
            pd["receiver"] = func["receiver"]
            pd["declaration_file"] = func["position"]["file"]
            pd["declaration_line"] = func["position"]["line"]
            pd["declaration_column"] = func["position"]["column"]
            done = True
            break
elif mode == "ambiguous-j02":
    # a second named-type record at an identity that J03 type references
    # cite: ambiguous named-type identity, hard stop
    named_kinds = ("alias", "basic", "interface", "signature", "struct",
                   "map", "slice", "array", "pointer", "chan")
    cited = set()
    for nb, pr in refs():
        pd = pr["production_declaration"]
        if pd["kind"] == "type":
            cited.add((pd["package_path"], pd["name"], pd["declaration_file"],
                       pd["declaration_line"], pd["declaration_column"]))
    target_key = target_rec = None
    for key, rec in j2["neighborhoods"].items():
        c = rec["canonical"]
        p = c["position"]
        if c["kind"] in named_kinds and (c["package_path"], c["name"],
                                         p["file"], p["line"],
                                         p["column"]) in cited:
            target_key, target_rec = key, rec
            break
    if target_rec is not None:
        c = target_rec["canonical"]
        alt_kind = "struct" if c["kind"] != "struct" else "interface"
        clone = copy.deepcopy(target_rec)
        clone["canonical"]["kind"] = alt_kind
        clone["e02_join"]["status"] = "no_e02_node"
        p = c["position"]
        alt_key = "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"],
                                            c["name"], alt_kind, p["file"],
                                            p["line"], p["column"])
        j2["neighborhoods"][alt_key] = clone
        j2["counts"]["spine_declarations"] += 1
        j2["counts"]["spine_declarations_without_e02_node"] += 1
        done = True
elif mode == "j02-key-drift":
    for key, rec in j2["neighborhoods"].items():
        rec["canonical"]["position"]["line"] += 1
        done = True
        break
elif mode == "j02-counts-drift":
    j2["counts"]["named_type_neighborhoods_attached"] += 1
    done = True
elif mode == "j02-srcpos":
    # move an UNREFERENCED named-type declaration (and its rebuilt key) to a
    # bogus position: only the frozen-source position gate can catch it
    named_kinds = ("alias", "basic", "interface", "signature", "struct",
                   "map", "slice", "array", "pointer", "chan")
    cited = set()
    for nb, pr in refs():
        pd = pr["production_declaration"]
        if pd["kind"] == "type":
            cited.add((pd["package_path"], pd["name"], pd["declaration_file"],
                       pd["declaration_line"], pd["declaration_column"]))
    for key, rec in list(j2["neighborhoods"].items()):
        c = rec["canonical"]
        p = c["position"]
        if c["kind"] in named_kinds and (c["package_path"], c["name"],
                                         p["file"], p["line"],
                                         p["column"]) not in cited:
            p["line"] = 1
            new_key = "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"],
                                                c["receiver"], c["name"],
                                                c["kind"], p["file"],
                                                p["line"], p["column"])
            del j2["neighborhoods"][key]
            j2["neighborhoods"][new_key] = rec
            done = True
            break

if not done:
    print(f"tamper mode {mode} matched nothing", file=sys.stderr)
    sys.exit(3)
json.dump(d, open(path, "w"))
PY
  then
    echo "FAIL $case (tamper script error)"
    FAIL=$((FAIL+1))
    return
  fi
  commit_tamper "$r" "$case"
  # shellcheck disable=SC2046
  expect_gate "$case" "$fragment" "$r" $(pin_args "$r" "$path")
}

# --- provenance cases ------------------------------------------------------

mkdir -p "$SCRATCH/notgit"
expect_gate not-git "is not a git work tree" "$SCRATCH/notgit"

seed_clone "$SCRATCH/r2"
out="$SCRATCH/out-wrong-mailbox"; mkdir -p "$out"
stderr="$(python3 "$TOOL_DIR/build.py" --repo "$SCRATCH/r2" \
            --mailbox 64499dfa7abd49c73d9ecd6303c161071d4614cb \
            --out-dir "$out" 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 1 ] && [ "$(ls -A "$out" | wc -l)" -eq 0 ] && \
   printf '%s' "$stderr" | grep -q "GATE FAIL" && \
   printf '%s' "$stderr" | grep -q "blob missing at"; then
  echo "PASS wrong-mailbox -> exit 1, no output, 'blob missing at'"
  PASS=$((PASS+1))
else
  echo "FAIL wrong-mailbox rc=$rc stderr=$stderr"; FAIL=$((FAIL+1))
fi

seed_clone "$SCRATCH/r3"
printf ' ' >> "$SCRATCH/r3/$J2"
commit_tamper "$SCRATCH/r3" digest
expect_gate input-digest "input hash mismatch" "$SCRATCH/r3"

seed_clone "$SCRATCH/r4"
printf ' ' >> "$SCRATCH/r4/$JT"
out="$SCRATCH/out-dirty"; mkdir -p "$out"
stderr="$(python3 "$TOOL_DIR/build.py" --repo "$SCRATCH/r4" \
            --mailbox "$MAILBOX" --out-dir "$out" 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 1 ] && [ "$(ls -A "$out" | wc -l)" -eq 0 ] && \
   printf '%s' "$stderr" | grep -q "GATE FAIL" && \
   printf '%s' "$stderr" | grep -q "working-tree input"; then
  echo "PASS dirty-worktree -> exit 1, no output, 'working-tree input'"
  PASS=$((PASS+1))
else
  echo "FAIL dirty-worktree rc=$rc stderr=$stderr"; FAIL=$((FAIL+1))
fi

# duplicate JSON object key in the raw input bytes (parse-time detection):
# textual surgery, then re-pin so the parse gate is the one that fires
r="$SCRATCH/r-dupkey"
seed_clone "$r"
python3 - "$r/$J2" <<'PY'
import sys
path = sys.argv[1]
raw = open(path, encoding="utf-8").read()
needle = '  "generator": "zcode_docs/tools/ZSB-J02",'
assert raw.count(needle) == 1, "dup-key surgery anchor not unique"
dup = '  "determinism": "tampered duplicate key",\n'
open(path, "w", encoding="utf-8").write(
    raw.replace(needle, dup + needle, 1))
PY
commit_tamper "$r" dup-json-key
# shellcheck disable=SC2046
expect_gate dup-json-key "duplicate JSON object key" "$r" \
  $(pin_args "$r" "$J2")

# --- structural cases ------------------------------------------------------

tamper count-drift "production_reference_count drift" "$JT" count-drift
tamper dup-site "duplicate reference site identity" "$JT" dup-site
tamper order-drift "neighborhood list order drift" "$JT" order-drift
tamper neighborhood-count-drift "neighborhood_count drift" "$JT" neighborhood-count-drift
tamper receiver-on-type "reference carries a receiver" "$JT" receiver-on-type
tamper kind-conflict "identity disagreement" "$JT" kind-conflict
tamper ambiguous-j02 "ambiguous J02 named-type identity" "$J2" ambiguous-j02
tamper j02-key-drift "does not rebuild to its dict key" "$J2" j02-key-drift
tamper j02-counts-drift "counts block drift" "$J2" j02-counts-drift
tamper j02-srcpos "named-type declaration position check failed" "$J2" j02-srcpos

echo "----"
echo "gate-test: PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
exit 0
