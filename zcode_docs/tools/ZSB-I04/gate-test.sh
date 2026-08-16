#!/usr/bin/env bash
# ZSB-I04 negative gate tests: prove the provenance gates fire (exit 1, no
# output) on tampered inputs. Each case builds a throwaway git repo in a
# task-private mktemp dir holding (possibly tampered) copies of the three
# frozen inputs at their repo layout, then runs join.py against it.
#
# Cases that target structural gates (duplicate key, path drift, cross-
# producer collision, count drift, inversion drift) re-pin the tampered
# input to its new sha256 via --pin so the run reaches the gate under test;
# the digest case deliberately does NOT re-pin. --pin is used by this test
# harness only, never for real output.
#
# The real worktree is never modified; no fixed/global scratch paths.
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"

SCRATCH="$(mktemp -d /tmp/zsb-i04-gatetest.XXXXXX)"
trap 'rm -rf "$SCRATCH"' EXIT

PASS=0; FAIL=0
note() { echo "$1"; }
expect_gate() { # expect_gate <case> <expected-fragment> <repo> [pin args...]
  local case="$1" fragment="$2" repo="$3"; shift 3
  local out="$SCRATCH/out-$case"
  mkdir -p "$out"
  local stderr rc files
  stderr="$(python3 "$TOOL_DIR/join.py" --repo "$repo" --mailbox HEAD \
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

# fresh tamper repo seeded with the frozen input bytes from the mailbox
seed_repo() { # seed_repo <dir>
  mkdir -p "$1"
  ( cd "$1" && git init -q && git config user.email t@t && git config user.name t )
  for p in \
    zcode_docs/artifacts/ZSB-G08/docs_navigation.json \
    zcode_docs/artifacts/ZSB-H10/declarations_provenance.json \
    zcode_docs/artifacts/ZSB-H11/commands_provenance.json
  do
    mkdir -p "$1/$(dirname "$p")"
    git -C "$REPO" show "$MAILBOX:$p" > "$1/$p"
  done
  ( cd "$1" && git add -A && git commit -qm inputs )
}

sha() { sha256sum "$1" | cut -d' ' -f1; }

# ---- case 1: digest tamper (no re-pin) ----
R="$SCRATCH/r-digest"; seed_repo "$R"
python3 - "$R/zcode_docs/artifacts/ZSB-H11/commands_provenance.json" <<'PY'
import sys
p = sys.argv[1]
b = open(p, "rb").read()
open(p, "wb").write(b.replace(b'"binary": "xnode"', b'"binary": "xnodf"', 1))
PY
( cd "$R" && git add -A && git commit -qm tamper )
expect_gate "digest-tamper" "hash mismatch for zcode_docs/artifacts/ZSB-H11/commands_provenance.json" "$R"

# ---- case 2: duplicate JSON object key (re-pinned) ----
R="$SCRATCH/r-dupkey"; seed_repo "$R"
python3 - "$R/zcode_docs/artifacts/ZSB-H11/commands_provenance.json" <<'PY'
import sys
p = sys.argv[1]
b = open(p, "rb").read()
open(p, "wb").write(b.replace(b'"binary": "xnode",', b'"binary": "xnode",\n  "binary": "xnode",', 1))
PY
PIN=(--pin "zcode_docs/artifacts/ZSB-H11/commands_provenance.json=$(sha "$R/zcode_docs/artifacts/ZSB-H11/commands_provenance.json")")
( cd "$R" && git add -A && git commit -qm tamper )
expect_gate "duplicate-object-key" "duplicate object key" "$R" "${PIN[@]}"

# ---- case 3: path drift (files key != record path; re-pinned) ----
R="$SCRATCH/r-drift"; seed_repo "$R"
python3 - "$R/zcode_docs/artifacts/ZSB-H11/commands_provenance.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
d["files"]["cmd/xnode/version.go"]["path"] = "cmd/xnode/Version.go"  # case drift
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
PIN=(--pin "zcode_docs/artifacts/ZSB-H11/commands_provenance.json=$(sha "$R/zcode_docs/artifacts/ZSB-H11/commands_provenance.json")")
( cd "$R" && git add -A && git commit -qm tamper )
expect_gate "path-drift-key-vs-record" "does not equal record path" "$R" "${PIN[@]}"

# ---- case 4: cross-producer exact-path collision (re-pinned) ----
R="$SCRATCH/r-collision"; seed_repo "$R"
python3 - "$R/zcode_docs/artifacts/ZSB-H10/declarations_provenance.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
# change the last-touch sha consistently for EVERY declaration of one file so
# the intra-H10 variance gate passes and only the cross-producer conflict fires
for k, v in d["declarations"].items():
    if v["canonical"]["position"]["file"] == "cmd/xnode/bootstrap.go":
        v["provenance"]["file_last_touch"]["commit_sha"] = \
            "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
PIN=(--pin "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json=$(sha "$R/zcode_docs/artifacts/ZSB-H10/declarations_provenance.json")")
( cd "$R" && git add -A && git commit -qm tamper )
expect_gate "cross-producer-collision" "conflicting exact-path fact at cmd/xnode/bootstrap.go" "$R" "${PIN[@]}"

# ---- case 5: producer count drift (re-pinned) ----
R="$SCRATCH/r-count"; seed_repo "$R"
python3 - "$R/zcode_docs/artifacts/ZSB-G08/docs_navigation.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
d["counts"]["paths_indexed"] = d["counts"]["paths_indexed"] + 1
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
PIN=(--pin "zcode_docs/artifacts/ZSB-G08/docs_navigation.json=$(sha "$R/zcode_docs/artifacts/ZSB-G08/docs_navigation.json")")
( cd "$R" && git add -A && git commit -qm tamper )
expect_gate "producer-count-drift" "paths_indexed disagrees" "$R" "${PIN[@]}"

# ---- case 6: internal inversion drift (re-pinned) ----
R="$SCRATCH/r-inversion"; seed_repo "$R"
python3 - "$R/zcode_docs/artifacts/ZSB-G08/docs_navigation.json" <<'PY'
import json, sys
p = sys.argv[1]
d = json.load(open(p))
fr = d["functions"]["N00-F01"]
n = len(fr["mention_lines"]["cmd/xnode/version.go"])
del fr["mention_lines"]["cmd/xnode/version.go"]
# keep the function's own counts consistent so the run reaches the
# functions<->paths inversion gate itself
fr["source_comment_mention_count"] -= n
json.dump(d, open(p, "w"), sort_keys=True, indent=2)
PY
PIN=(--pin "zcode_docs/artifacts/ZSB-G08/docs_navigation.json=$(sha "$R/zcode_docs/artifacts/ZSB-G08/docs_navigation.json")")
( cd "$R" && git add -A && git commit -qm tamper )
expect_gate "inversion-drift" "inversion broken" "$R" "${PIN[@]}"

# ---- case 7: missing input ----
R="$SCRATCH/r-missing"; seed_repo "$R"
rm "$R/zcode_docs/artifacts/ZSB-H11/commands_provenance.json"
( cd "$R" && git add -A && git commit -qm remove )
expect_gate "missing-input" "missing from mailbox commit" "$R"

echo "gate-test: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
