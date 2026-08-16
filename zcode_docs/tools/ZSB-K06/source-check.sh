#!/usr/bin/env bash
# ZSB-K06 frozen-source checks (Issue #583).
#
# Verifies, entirely from read-only git objects, that the repository
# paths joined by this task are real frozen source files:
#   1. every distinct J03-side path (test entrypoint files, helper files,
#      production declaration files -- 140 paths total, rebuilt from the
#      frozen input bytes at the mailbox base) exists as a blob at the
#      frozen source base 64499dfa7abd49c73d9ecd6303c161071d4614cb;
#   2. for every joined path whose ZSB-J05 ZSB-G09 record is present,
#      the git blob sha1 at the frozen source base equals the G09
#      b01_tree object_sha recorded in the frozen J05 bytes;
#   3. sampled declaration identity checks: for a deterministic sample
#      of the J03 test entrypoints and helpers (every 7th of the frozen
#      sort order), the declared-name token at the recorded (line,
#      column) inside the frozen source blob equals the recorded name.
#
# Exit 0 only if every check passes; exit 1 on the first mismatch.
#
# Usage: source-check.sh [<repo-checkout>] [<mailbox-commit>]
set -uo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$SCRIPT_DIR/../../.." && pwd)}"
MAILBOX="${2:-eb03d87ab816e15115adffad8e271519542c1aab}"
SOURCE_BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"

python3 - "$REPO" "$MAILBOX" "$SOURCE_BASE" <<'PY'
import json
import subprocess
import sys

repo, mailbox, source_base = sys.argv[1], sys.argv[2], sys.argv[3]

fails = 0


def note(ok, msg):
    global fails
    print("%-72s %s" % (msg, "PASS" if ok else "FAIL"))
    if not ok:
        fails += 1


def blob(commit, path):
    p = subprocess.run(["git", "-C", repo, "cat-file", "blob",
                        "%s:%s" % (commit, path)], capture_output=True)
    if p.returncode != 0:
        return None
    return p.stdout


tests = json.loads(blob(mailbox,
                        "zcode_docs/artifacts/ZSB-J03/"
                        "test_reference_neighborhoods.json"))
helpers = json.loads(blob(mailbox,
                          "zcode_docs/artifacts/ZSB-J03/"
                          "helper_reference_neighborhoods.json"))
j05 = json.loads(blob(mailbox,
                      "zcode_docs/artifacts/ZSB-J05/"
                      "path_history_lineage.json"))
if tests is None or helpers is None or j05 is None:
    print("SOURCE-CHECK FAIL: frozen input blob missing at %s" % mailbox)
    sys.exit(1)

test_files = {n["entrypoint"]["file"] for n in tests["neighborhoods"]}
helper_files = {n["helper"]["file"] for n in helpers["neighborhoods"]}
prod_files = {r["production_declaration"]["declaration_file"]
              for n in tests["neighborhoods"] + helpers["neighborhoods"]
              for r in n["production_references"]}
universe = sorted(test_files | helper_files | prod_files)

# 1. blob existence at the frozen source base
missing = [p for p in universe if blob(source_base, p) is None]
note(not missing,
     "existence: %d joined-scope paths exist at %s"
     % (len(universe), source_base[:7]))
for p in missing:
    print("  missing at source base: %s" % p)

# 2. blob identity == J05 ZSB-G09 b01_tree object_sha where present
checked = 0
bad = []
for p in universe:
    g09 = j05["paths"][p]["producers"]["ZSB-G09"]
    if not g09["present"]:
        continue
    want = g09["record"]["b01_tree"]["object_sha"]
    got = subprocess.run(["git", "-C", repo, "rev-parse",
                          "%s:%s" % (source_base, p)],
                         capture_output=True, text=True).stdout.strip()
    checked += 1
    if got != want:
        bad.append((p, want, got))
note(not bad,
     "blob identity: %d paths equal the J05 G09 b01_tree object_sha"
     % checked)
for p, want, got in bad:
    print("  blob sha disagreement: %s want %s got %s" % (p, want, got))

# 3. sampled declared-name token checks (every 7th in the frozen order)
def token_check(records, kind):
    sampled = records[::7]
    bad = []
    for rec in sampled:
        name = rec["name"]
        line, col = rec["line"], rec["column"]
        data = blob(source_base, rec["file"])
        if data is None:
            bad.append((rec["file"], line, col, name, "blob missing"))
            continue
        text_line = data.decode("utf-8").split("\n")[line - 1]
        got = text_line[col - 1:col - 1 + len(name)]
        if got != name:
            bad.append((rec["file"], line, col, name, got))
    return sampled, bad

eps = sorted((n["entrypoint"] for n in tests["neighborhoods"]),
             key=lambda e: (e["file"], e["line"], e["column"], e["name"]))
hps = sorted((n["helper"] for n in helpers["neighborhoods"]),
             key=lambda h: (h["file"], h["line"], h["column"], h["name"]))
sampled_eps, bad_eps = token_check(eps, "entrypoint")
sampled_hps, bad_hps = token_check(hps, "helper")
note(not bad_eps,
     "sampled entrypoint declared-name tokens: %d checked at %s"
     % (len(sampled_eps), source_base[:7]))
for b in bad_eps:
    print("  entrypoint token mismatch: %r" % (b,))
note(not bad_hps,
     "sampled helper declared-name tokens: %d checked at %s"
     % (len(sampled_hps), source_base[:7]))
for b in bad_hps:
    print("  helper token mismatch: %r" % (b,))

print()
if fails:
    print("SOURCE-CHECK FAILED: %d check(s)" % fails)
    sys.exit(1)
print("SOURCE-CHECK OK: %d paths, %d blob identities, %d+%d sampled "
      "declared-name tokens verified at %s"
      % (len(universe), checked, len(sampled_eps), len(sampled_hps),
         source_base))
PY
rc=$?
[ "$rc" -eq 0 ] || echo "source-check: exit 1" >&2
exit $rc
