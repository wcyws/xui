#!/usr/bin/env bash
# ZSB-K05 frozen-source checks at the read-only source base 64499dfa
# (issue #582 frozen contract), via `git cat-file` only:
#   1. every joined declaration file exists at 64499dfa;
#   2. every joined named-type declaration resolves: the declared line is
#      inside the frozen blob and the declared name token occurs on it;
#   3. every excluded function-signature record's declaration file also
#      exists at 64499dfa (the records are listed, not joined).
# Representative and exhaustive over the frozen join output; exit 1 on any
# mismatch. No worktree file is read for the source bytes.
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE_BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"
ART="$REPO/zcode_docs/artifacts/ZSB-K05/type_path_history.json"
UNM="$REPO/zcode_docs/artifacts/ZSB-K05/unmatched.json"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }
git -C "$REPO" cat-file -e "$SOURCE_BASE^{commit}"

python3 - "$REPO" "$SOURCE_BASE" "$ART" "$UNM" <<'PY'
import json, subprocess, sys

repo, base, art_path, unm_path = sys.argv[1:5]

def blob(path):
    r = subprocess.run(["git", "-C", repo, "cat-file", "blob",
                        "%s:%s" % (base, path)], capture_output=True)
    return r.stdout.decode("utf-8", "replace") if r.returncode == 0 else None

art = json.load(open(art_path, encoding="utf-8"))
unm = json.load(open(unm_path, encoding="utf-8"))

fails = []
checked_files = set()
lines_checked = 0
name_checked = 0

# 1 + 2: joined named-type declarations (all of them; the join universe)
for key, entry in sorted(art["types"].items()):
    c = entry["canonical"]
    pos = c["position"]
    f = pos["file"]
    if f not in checked_files:
        checked_files.add(f)
    text = blob(f)
    if text is None:
        fails.append("missing at %s: %s (declaration %s)" % (base, f, key))
        continue
    lines = text.splitlines()
    if not (1 <= pos["line"] <= len(lines)):
        fails.append("line out of range at %s: %s:%d (declaration %s)"
                     % (base, f, pos["line"], key))
        continue
    lines_checked += 1
    if c["name"] in lines[pos["line"] - 1]:
        name_checked += 1
    else:
        fails.append("name %r not on %s:%d (declaration %s): %r"
                     % (c["name"], f, pos["line"], key,
                        lines[pos["line"] - 1][:100]))

# 3: excluded function-signature records' declaration files exist
fs_files = 0
for item in unm["unmatched"]["function_signature_records_excluded"]:
    f = item["declaration_file"]
    if f in checked_files:
        continue
    checked_files.add(f)
    if blob(f) is None:
        fails.append("missing at %s: %s (excluded record %s)"
                     % (base, f, item["declaration_key"]))
    else:
        fs_files += 1

print("source-check: %d distinct declaration files verified present at %s"
      % (len(checked_files), base))
print("source-check: %d joined declarations line-resolved, %d name-token "
      "verified on the frozen line" % (lines_checked, name_checked))
print("source-check: %d additional excluded-record files verified present"
      % fs_files)
if fails:
    for f in fails[:20]:
        print("SOURCE CHECK FAIL: " + f)
    print("source-check: %d failure(s)" % len(fails))
    sys.exit(1)
print("source-check: OK")
PY
