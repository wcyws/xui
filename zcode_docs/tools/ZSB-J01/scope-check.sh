#!/bin/sh
# ZSB-J01 base and source-scope verification (issue #566 frozen contract).
# Recomputes, instead of trusting, every base relationship the inputs rely on:
#   1. the earlier producer base 772d0bb9 exists and is an ANCESTOR of the
#      frozen read-only source base 64499dfa;
#   2. the intervening diff is docs-only (docs/** and nothing else);
#   3. byte-scope compatibility: every production .go file (and every file
#      outside docs/) is byte-identical between the two bases, so the
#      ZSB-E01/ZSB-E03 producer scans read the same bytes the frozen source
#      base holds;
#   4. the producer-declared source bases in the frozen inputs match the
#      expectations (E01/E03 -> 772d0bb9, I01/G05 -> 64499dfa);
#   5. the declared Go module path agrees with go.mod at the source base.
# Any failure -> nonzero exit.
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO=${1:-$(CDPATH= cd -- "$SCRIPT_DIR/../../.." && pwd)}
SRC=64499dfa7abd49c73d9ecd6303c161071d4614cb
PROD=772d0bb93401e62d52b9eaa272c89b810f413de6

# 1. existence + ancestry (recomputed, never trusted from the issue text)
git -C "$REPO" cat-file -e "$SRC^{commit}"
git -C "$REPO" cat-file -e "$PROD^{commit}"
git -C "$REPO" merge-base --is-ancestor "$PROD" "$SRC"
echo "scope-check: $PROD is an ancestor of $SRC"

# 2. intervening diff is docs-only
DIFF_PATHS=$(git -C "$REPO" diff --name-only "$PROD" "$SRC")
echo "$DIFF_PATHS" | sed 's/^/  intervening: /'
NON_DOCS=$(echo "$DIFF_PATHS" | grep -v '^docs/' || true)
if [ -n "$NON_DOCS" ]; then
  echo "scope-check: FAIL non-docs paths changed between producer and source base:"
  echo "$NON_DOCS"
  exit 1
fi
echo "scope-check: intervening diff is docs-only"

# 3. byte-scope compatibility outside docs/ (incl. every production .go file)
GO_DIFF=$(git -C "$REPO" diff --name-only "$PROD" "$SRC" -- '*.go' | wc -l)
ANY_DIFF=$(git -C "$REPO" diff --name-only "$PROD" "$SRC" -- ':(exclude)docs' | wc -l)
[ "$GO_DIFF" -eq 0 ] || { echo "scope-check: FAIL $GO_DIFF .go files differ"; exit 1; }
[ "$ANY_DIFF" -eq 0 ] || { echo "scope-check: FAIL $ANY_DIFF non-docs files differ"; exit 1; }
echo "scope-check: 0 files differ outside docs/ (byte-identical producer source scope)"

# 4. producer-declared source bases inside the frozen inputs + module path
python3 - "$REPO" "$SRC" "$PROD" <<'PY'
import json
import subprocess
import sys

repo, src, prod = sys.argv[1], sys.argv[2], sys.argv[3]
A = repo + "/zcode_docs/artifacts/"

def load(path):
    with open(path, "rb") as f:
        return json.loads(f.read().decode("utf-8"))

expect = [
    ("ZSB-I01", A + "ZSB-I01/callable_dossiers.json", src, "meta"),
    ("ZSB-E01", A + "ZSB-E01/caller_to_callee.json", prod, "provenance"),
    ("ZSB-E01", A + "ZSB-E01/callee_to_caller.json", prod, "provenance"),
    ("ZSB-E01", A + "ZSB-E01/unresolved_dynamic.json", prod, "provenance"),
    ("ZSB-E03", A + "ZSB-E03/test_references.json", prod, "meta"),
    ("ZSB-G05", A + "ZSB-G05/callable_facets.json", src, "meta"),
    ("ZSB-G05", A + "ZSB-G05/non_callable_sites.json", src, "meta"),
]
for task, path, base, block in expect:
    doc = load(path)
    got = doc[block]["source_base_commit"]
    if got != base:
        sys.stderr.write("scope-check: FAIL %s %s declares %s, expected %s\n"
                         % (task, path.rsplit("/", 1)[1], got, base))
        sys.exit(1)
    print("scope-check: %s %s source_base_commit = %s OK"
          % (task, path.rsplit("/", 1)[1], base[:7]))

fwd = load(A + "ZSB-E01/caller_to_callee.json")
gomod = subprocess.run(
    ["git", "-C", repo, "cat-file", "blob", src + ":go.mod"],
    capture_output=True, check=True).stdout.decode("utf-8")
declared = [l.split()[1] for l in gomod.splitlines()
            if l.startswith("module ")]
if declared != [fwd["provenance"]["module_path"]]:
    sys.stderr.write("scope-check: FAIL go.mod module %r != E01 module_path %r\n"
                     % (declared, fwd["provenance"]["module_path"]))
    sys.exit(1)
print("scope-check: go.mod module path at %s agrees with the producer scan (%s)"
      % (src[:7], declared[0]))
PY

echo "scope-check: OK"
