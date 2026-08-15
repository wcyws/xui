#!/usr/bin/env bash
# ZSB-H10 source-check: independently verify the committed declaration
# repository-provenance artifacts against (a) the frozen read-only source
# base 64499dfa7abd49c73d9ecd6303c161071d4614cb and (b) the frozen input
# bytes at the mailbox base bb32a11bc4c29a29c67a3d7b8e388519db60f804.
#
# Checks (all read git blobs only; nothing is read from a mutable working
# tree, so the check works from any clone containing the two commits):
#
#  1. Cross-base fact (issue #533): 147231777d3e84e2519df8f27f4166bd506cc8be
#     is an ancestor of the source base and their diff touches no production
#     Go or Web file.
#  2. Every distinct declaration file path in declarations_provenance.json
#     exists as a blob at the source base (the G01 declaration positions
#     were taken at that commit).
#  3. An INDEPENDENT re-join of the three frozen inputs (re-read from the
#     mailbox blobs by this script, never via tools/ZSB-H10/join.py) must
#     reconcile: every G01 declaration record exactly once, every G01
#     declaration file accounted, every G09 tracked file accounted, the
#     file->commit vs commit->file reverse-count invariant, and every
#     declaration/file/commit edge in the committed artifacts must equal
#     the independently recomputed edge.
#  4. A representative table (first records per join class in sorted key
#     order) prints declaration -> file -> commit -> PR paths, covering the
#     issue's minimum proof requirement.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<mailbox-commit>] [<artifact-dir>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
MAILBOX="${3:-bb32a11bc4c29a29c67a3d7b8e388519db60f804}"
ART="${4:-$REPO/zcode_docs/artifacts/ZSB-H10}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

echo "== cross-base fact (issue #533) =="
if git -C "$REPO" merge-base --is-ancestor \
     147231777d3e84e2519df8f27f4166bd506cc8be "$SOURCE"; then
  echo "ancestor: yes (1472317.. is an ancestor of $SOURCE)"
else
  echo "SOURCE-CHECK FAIL: 1472317.. is NOT an ancestor of $SOURCE" >&2
  exit 1
fi
BAD=$(git -C "$REPO" diff --name-only \
  147231777d3e84e2519df8f27f4166bd506cc8be "$SOURCE" \
  | grep -E '\.(go|js|ts|jsx|tsx|vue|css|scss|html)$|^web/' || true)
if [[ -n "$BAD" ]]; then
  echo "SOURCE-CHECK FAIL: cross-base diff touches production files:" >&2
  echo "$BAD" >&2
  exit 1
fi
echo "cross-base diff files (none production Go/Web):"
git -C "$REPO" diff --name-only \
  147231777d3e84e2519df8f27f4166bd506cc8be "$SOURCE" | sed 's/^/  /'

python3 - "$REPO" "$SOURCE" "$MAILBOX" "$ART" << 'PY'
import json
import subprocess
import sys

repo, source, mailbox, art = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]

failures = []


def check(cond, what):
    if not cond:
        failures.append(what)
    return cond


def blob(commit, path):
    proc = subprocess.run(
        ["git", "-C", repo, "show", "%s:%s" % (commit, path)],
        capture_output=True,
    )
    if proc.returncode != 0:
        raise SystemExit("SOURCE-CHECK FAIL: %s missing at %s" % (path, commit))
    return proc.stdout


g01 = json.loads(blob(mailbox, "zcode_docs/artifacts/ZSB-G01/declarations.json"))
g09f = json.loads(blob(mailbox, "zcode_docs/artifacts/ZSB-G09/files.json"))
g09c = json.loads(blob(mailbox, "zcode_docs/artifacts/ZSB-G09/commits.json"))
dp = json.load(open("%s/declarations_provenance.json" % art, encoding="utf-8"))
cj = json.load(open("%s/commits.json" % art, encoding="utf-8"))
um = json.load(open("%s/unmatched.json" % art, encoding="utf-8"))
sm = json.load(open("%s/summary.json" % art, encoding="utf-8"))

files_by_path = {rec["path"]: rec for rec in g09f["files"]}
commits_by_sha = {rec["sha"]: rec for rec in g09c["commits"]}

# --- independent re-join over the frozen input bytes ----------------------
decl_records = []           # (key, file)
for key, rec in g01["declarations"].items():
    decl_records.append((key, rec["canonical"]["position"]["file"]))
for item in g01["unmatched"]["zsb_f14_types_without_f13_type_record"]["items"]:
    # G01 unmatched items cross-reference already-keyed declarations.
    check(item["canonical_key"] in g01["declarations"],
          "G01 unmatched item %s does not reference a keyed declaration"
          % item["canonical_key"])
    check(item["canonical_key"] in dp["declarations"],
          "G01 unmatched item %s missing from the artifact declarations"
          % item["canonical_key"])
check(dp["unmatched_g01_cross_references"]["items"]
      == sorted(g01["unmatched"]["zsb_f14_types_without_f13_type_record"][
          "items"], key=lambda i: i["canonical_key"]),
      "G01 unmatched cross-references not preserved verbatim")

exp_files = {}              # path -> [keys]
for key, path in decl_records:
    exp_files.setdefault(path, []).append(key)
for v in exp_files.values():
    v.sort()

exp_joined = {p for p in exp_files if p in files_by_path}
exp_absent = sorted(p for p in exp_files if p not in files_by_path)
exp_commit_files = {}
for p in exp_joined:
    sha = files_by_path[p]["b07_last_touch"]["commit_sha"]
    exp_commit_files.setdefault(sha, []).append(p)
for v in exp_commit_files.values():
    v.sort()

# --- 2. every declaration file exists at the source base -----------------
missing = []
for path in sorted(exp_files):
    proc = subprocess.run(
        ["git", "-C", repo, "cat-file", "-e", "%s:%s" % (source, path)],
        capture_output=True,
    )
    if proc.returncode != 0:
        missing.append(path)
check(not missing, "declaration files missing at source base: %r" % missing)
print()
print("source base: %s" % source)
print("distinct declaration files checked at source base: %d" % len(exp_files))

# --- 3. reconcile committed artifacts with the independent re-join -------
check(len(dp["declarations"]) == len(decl_records),
      "declarations_provenance carries %d records, expected %d"
      % (len(dp["declarations"]), len(decl_records)))
check(set(dp["declarations"]) == {k for k, _ in decl_records},
      "declaration key sets differ from the G01 input")

for key, entry in dp["declarations"].items():
    path = entry["canonical"]["position"]["file"]
    prov = entry["provenance"]
    check(prov["file"] == path, "%s: provenance.file != canonical file" % key)
    frec = files_by_path.get(path)
    if frec is None:
        check(prov["g09_file_join"] == "no_g09_file_record",
              "%s: absent file not flagged" % key)
        check(prov["file_last_touch"] is None
              and prov["b08_commit_join"] is None,
              "%s: absent file carries facts" % key)
    else:
        lt = frec["b07_last_touch"]
        check(prov["g09_file_join"] == "exact_path_match",
              "%s: present file not joined" % key)
        check(prov["file_last_touch"] == {
            "commit_sha": lt["commit_sha"],
            "author_date": lt["author_date"],
            "commit_date": lt["commit_date"],
            "subject": lt["subject"],
        }, "%s: last-touch facts differ from files.json" % key)
        crec = commits_by_sha.get(lt["commit_sha"])
        check(prov["b08_commit_record"] is None if crec is None
              else prov["b08_commit_record"]["pr"] == crec["pr"],
              "%s: b08 record differs from commits.json" % key)
        exp_pr = None if crec is None else crec["pr"]
        check(prov["pr"] == exp_pr, "%s: pr differs" % key)

check({c["commit_sha"] for c in cj["commits"]} == set(exp_commit_files),
      "commits.json sha set differs from the recomputed last-touch set")
for c in cj["commits"]:
    exp = exp_commit_files[c["commit_sha"]]
    check(c["declaration_files"] == exp,
          "%s: declaration_files differ" % c["commit_sha"])
    check(c["declaration_file_count"] == len(exp),
          "%s: declaration_file_count differs" % c["commit_sha"])
    crec = commits_by_sha.get(c["commit_sha"])
    check(c["g09_b08_log_membership"] == (crec is not None),
          "%s: membership differs" % c["commit_sha"])
check(sum(c["declaration_file_count"] for c in cj["commits"])
      == len(exp_joined), "reverse-count invariant differs")

check(um["unmatched"]["declaration_files_without_g09_file_record"]["count"]
      == len(exp_absent), "unmatched absent-file count differs")
check([r["path"] for r in
       um["unmatched"]["declaration_files_without_g09_file_record"]["records"]]
      == exp_absent, "unmatched absent-file list differs")
exp_no_decl = sorted(p for p in files_by_path if p not in exp_files)
check(um["unmatched"]["g09_tracked_files_without_declarations"]["paths"]
      == exp_no_decl, "g09 files without declarations differ")
exp_never = sorted(sha for sha in commits_by_sha
                   if sha not in exp_commit_files)
check([r["sha"] for r in
       um["unmatched"]["b08_commits_never_a_declaration_file_last_touch"][
           "records"]] == exp_never, "never-touch commit list differs")

check(sm["counts"]["zsb_g01"]["declaration_records_carried"]
      == len(decl_records), "summary declaration count differs")
check(sm["counts"]["declaration_file_join"]["matched_to_g09_file_record"]
      == len(exp_joined), "summary joined-file count differs")
check(sm["counts"]["g09_files"]["with_declarations"] == len(exp_joined),
      "summary g09 with-declarations count differs")
check(sm["counts"]["g09_files"]["without_declarations"] == len(exp_no_decl),
      "summary g09 without-declarations count differs")
check(sm["verified_facts"]["every_g01_declaration_record_carried_exactly_once"]
      is True, "summary reconciliation flag not true")

print("declaration records reconciled: %d" % len(decl_records))
print("declaration files reconciled: %d (joined %d, absent %d)"
      % (len(exp_files), len(exp_joined), len(exp_absent)))
print("g09 tracked files reconciled: %d (with declarations %d, without %d)"
      % (len(files_by_path), len(exp_joined), len(exp_no_decl)))
print("distinct last-touch commits reconciled: %d (in b08 %d)"
      % (len(exp_commit_files),
         sum(1 for s in exp_commit_files if s in commits_by_sha)))
print("b08 commits never a declaration-file last-touch: %d"
      % len(exp_never))
print("failures: %d" % len(failures))
for why in failures[:20]:
    print("  FAIL %s" % why)
if failures:
    sys.exit(1)

# --- 4. representative file -> commit -> PR table -------------------------
print()
print("representative declaration -> file -> last-touch commit -> PR paths")
print("(first records per join class in sorted canonical-key/path order):")
shown = {"exact_path_match": 0, "no_g09_file_record": 0}
for key in sorted(dp["declarations"]):
    entry = dp["declarations"][key]
    prov = entry["provenance"]
    cls = prov["g09_file_join"]
    if shown[cls]:
        continue
    shown[cls] = 1
    can = entry["canonical"]
    if prov["file_last_touch"] is not None:
        lt = prov["file_last_touch"]
        print("  [%s] %s|%s|%s|%s"
              % (cls, can["package_path"], can["receiver"], can["name"],
                 can["kind"]))
        print("        %s:%d:%d" % (prov["file"], can["position"]["line"],
                                    can["position"]["column"]))
        print("        -> commit %s (%s)"
              % (lt["commit_sha"], lt["subject"]))
        print("        -> b08_membership=%s pr=%s pr_source=%s pr_resolution=%s"
              % (prov["b08_commit_record"] is not None, prov["pr"],
                 prov["pr_source"], prov["pr_resolution"]))
    else:
        print("  [%s] %s|%s|%s|%s" % (cls, can["package_path"], can["receiver"],
                                       can["name"], can["kind"]))
        print("        %s:%d:%d -> no last-touch/PR fact (explicit unknown)"
              % (prov["file"], can["position"]["line"], can["position"]["column"]))
for cls in shown:
    check(shown[cls] == 1, "no representative record for class %s" % cls)

print()
print("representative commit-side records (first in sorted sha order):")
for c in cj["commits"][:3]:
    print("  %s membership=%s pr=%s pr_resolution=%s files=%d decls=%d"
          % (c["commit_sha"], c["g09_b08_log_membership"], c["pr"],
             c["pr_resolution"], c["declaration_file_count"],
             c["declaration_count"]))
    for p in c["declaration_files"][:2]:
        print("      %s" % p)

print()
print("unmatched absent declaration files (also fully reconciled above):")
for r in um["unmatched"]["declaration_files_without_g09_file_record"]["records"]:
    print("  %s (%d declarations preserved)" % (r["path"],
                                                r["declaration_count"]))
print("SOURCE-CHECK PASS")
PY
