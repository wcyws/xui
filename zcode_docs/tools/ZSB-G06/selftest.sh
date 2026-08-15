#!/usr/bin/env bash
# ZSB-G06 — fixture self-test (task-private scratch only; nothing committed).
#
#  A. unit fixtures (import lineage.py): the frozen-input consistency checks
#     reject meta disagreement, count disagreement, a registry-vs-freshness
#     ledger disagreement, a wrong compared main head, a frozen-input hash
#     mismatch and a missing frozen input;
#  B. repo-level provenance-gate rejection (throwaway --shared --no-checkout
#     clone, read-only for the source worktree): each failure class must
#     exit non-zero with NO output written:
#       1. wrong mailbox commit (an ancestor that predates the Batch F tree)
#       2. tampered frozen input committed at HEAD (frozen-hash mismatch)
#       3. missing frozen input committed at HEAD
#       4. dirty worktree outside self outputs (exact mailbox commit)
#  C. two-run byte-identity over the real repo into two scratch dirs.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "${SCRIPT_DIR}/../../.." && pwd)"
SCRATCH="$(mktemp -d -t zsb-g06-selftest.XXXXXX)"
PASS=0
FAIL=0
cleanup() { rm -rf "${SCRATCH}"; }
trap cleanup EXIT

say()  { printf '%s\n' "$*"; }
ok()   { PASS=$((PASS+1)); say "PASS: $*"; }
bad()  { FAIL=$((FAIL+1)); say "FAIL: $*"; }

# ---------------------------------------------------------------- A. unit
say "== A. frozen-input consistency fixtures (same checks the build uses) =="
python3 -B - "${SCRIPT_DIR}" <<'PY'
import hashlib, importlib.util, json, sys
script_dir = sys.argv[1]
spec = importlib.util.spec_from_file_location("lineage", script_dir + "/lineage.py")
lin = importlib.util.module_from_spec(spec); spec.loader.exec_module(lin)

META = {
    "task_id": "ZSB-F01",
    "mailbox_base": "3ec596f13d83687e4157691b767dabb9d5fd3dee",
    "main_head_compared": lin.SOURCE_BASE,
    "input_files": [
        {"path": "zcode_docs/artifacts/ZSB-T01/a.json", "sha256": "0" * 64},
        {"path": "zcode_docs/receipts/ZSB-T01.md", "sha256": "1" * 64},
    ],
    "input_file_count": 2,
    "artifact_file_count": 1,
    "receipt_file_count": 1,
    "inputs_sha256": "x",
    "counts": {"rows": 1, "declared_inputs": 1},
}
ROW = {
    "path": "zcode_docs/artifacts/ZSB-T01/a.json",
    "sha256": "0" * 64,
    "provenance": {"declared_input_count": 1, "declared_inputs": [
        {"declared_path": "p", "hash_kind": "sha256", "declared_hash": "2" * 64,
         "source_base": "3" * 40, "resolved_repo_path": "p",
         "container": "meta.input_files"},
    ]},
}
CMP = {
    "artifact": "zcode_docs/artifacts/ZSB-T01/a.json",
    "declared_path": "p", "hash_kind": "sha256", "declared_hash": "2" * 64,
    "source_base": "3" * 40, "resolved_repo_path": "p",
}

def fixtures():
    return (
        {"meta": json.loads(json.dumps(META)), "rows": [json.loads(json.dumps(ROW))]},
        {"meta": json.loads(json.dumps(META)), "comparisons": [dict(CMP)]},
    )

def expect_reject(name, fn):
    try:
        fn()
    except lin.GateError:
        return True
    print("NOT REJECTED: %s" % name)
    return False

results = []

def case_meta_disagreement():
    reg, fre = fixtures()
    reg["meta"]["input_file_count"] = 9
    lin.check_f01_consistency(reg, fre)
results.append(expect_reject("meta-disagreement", case_meta_disagreement))

def case_count_disagreement():
    reg, fre = fixtures()
    fre["comparisons"] = []
    lin.check_f01_consistency(reg, fre)
results.append(expect_reject("count-disagreement", case_count_disagreement))

def case_ledger_disagreement():
    reg, fre = fixtures()
    fre["comparisons"][0]["resolved_repo_path"] = "other"
    lin.check_f01_consistency(reg, fre)
results.append(expect_reject("ledger-disagreement", case_ledger_disagreement))

def case_wrong_main_head():
    reg, fre = fixtures()
    reg["meta"]["main_head_compared"] = "4" * 40
    fre["meta"]["main_head_compared"] = "4" * 40
    lin.check_f01_consistency(reg, fre)
results.append(expect_reject("wrong-main-head", case_wrong_main_head))

class FakeTrees:
    """Smallest stand-in for Trees: one commit, one path, one blob."""
    def __init__(self, tree, blob):
        self._tree, self._blob = tree, blob
    def tree(self, commit):
        return self._tree
    def blob(self, oid):
        return self._blob
    def sha256(self, oid):
        return hashlib.sha256(self._blob).hexdigest()

def case_frozen_hash_mismatch():
    good = json.dumps(fixtures()[0], sort_keys=True).encode()
    trees = FakeTrees({lin.F01_REGISTRY_PATH: "oid"}, good + b"x")
    lin.load_f01_inputs(None, trees, "M")
results.append(expect_reject("frozen-input-hash-mismatch", case_frozen_hash_mismatch))

def case_frozen_input_missing():
    good = json.dumps(fixtures()[0], sort_keys=True).encode()
    trees = FakeTrees({}, good)  # registry path absent at the mailbox commit
    lin.load_f01_inputs(None, trees, "M")
results.append(expect_reject("frozen-input-missing", case_frozen_input_missing))

sys.exit(0 if all(results) and len(results) == 6 else 1)
PY
if [ $? -eq 0 ]; then
  ok "meta/count/ledger/main-head disagreements + hash mismatch + missing input all rejected"
else
  bad "unit consistency fixtures"
fi

# ---------------------------------------------------------------- B. gate
say "== B. repo-level provenance-gate rejection (exit non-zero, NO output) =="
MAILBOX="ca797b86661a501ec52a2206d69280186d3ec42c"
CLONE="${SCRATCH}/clone"
git clone --quiet --shared --no-checkout "${REPO}" "${CLONE}"
git -C "${CLONE}" checkout --quiet --detach HEAD

run_tool() {  # run_tool <repo> <mailbox-commit> <out-dir>
  python3 "${SCRIPT_DIR}/lineage.py" --repo "$1" \
    --mailbox-commit "$2" --out "$3" >/dev/null 2>&1
}

reject_case() {  # reject_case <name> <repo> <mailbox-commit>
  local name="$1" repo="$2" mcommit="$3"
  local out="${SCRATCH}/out-$(printf '%s' "$name" | tr ' ' '-')"
  mkdir -p "${out}"
  run_tool "${repo}" "${mcommit}" "${out}"
  local rc=$?
  local nfiles
  nfiles=$(find "${out}" -type f | wc -l)
  if [ "${rc}" -ne 0 ] && [ "${nfiles}" -eq 0 ]; then
    ok "gate rejects: ${name} (rc=${rc}, output files=0)"
  else
    bad "gate rejects: ${name} (rc=${rc}, output files=${nfiles})"
  fi
}

# 1. wrong mailbox commit: the mailbox commit's parent predates the accepted
#    Batch F tree -> non-self drift between it and HEAD must be rejected
WRONG_BASE="$(git -C "${CLONE}" rev-parse "${MAILBOX}^")"
reject_case "wrong-mailbox-commit" "${CLONE}" "${WRONG_BASE}"

# 2. tampered frozen input committed at HEAD, passed as the mailbox commit:
#    the frozen sha256 check must reject it even though the repo is otherwise
#    clean and self-consistent
printf '\n' >> "${CLONE}/zcode_docs/artifacts/ZSB-F01/registry.json"
git -C "${CLONE}" add zcode_docs/artifacts/ZSB-F01/registry.json
git -C "${CLONE}" -c user.email=g@t -c user.name=g commit --quiet -m "tamper registry"
reject_case "tampered-frozen-input" "${CLONE}" "$(git -C "${CLONE}" rev-parse HEAD)"

# 3. missing frozen input committed at HEAD, passed as the mailbox commit
git -C "${CLONE}" rm --quiet zcode_docs/artifacts/ZSB-F01/freshness.json
git -C "${CLONE}" -c user.email=g@t -c user.name=g commit --quiet -m "drop freshness"
reject_case "missing-frozen-input" "${CLONE}" "$(git -C "${CLONE}" rev-parse HEAD)"

# 4. dirty worktree outside self outputs, exact mailbox commit
git -C "${CLONE}" checkout --quiet --detach "${MAILBOX}"
printf 'dirt\n' >> "${CLONE}/zcode_docs/receipts/ZSB-F01.md"
reject_case "dirty-worktree" "${CLONE}" "${MAILBOX}"
git -C "${CLONE}" checkout --quiet -- zcode_docs/receipts/ZSB-F01.md

# ---------------------------------------------------------------- C. identity
say "== C. two-run byte-identity (real repo, scratch outputs) =="
if "${SCRIPT_DIR}/run.sh" "${SCRATCH}/runA" >/dev/null 2>&1 \
   && "${SCRIPT_DIR}/run.sh" "${SCRATCH}/runB" >/dev/null 2>&1; then
  same=0
  for f in accepted_delta.json lineage.json reverse_consumers.json summary.json; do
    if cmp -s "${SCRATCH}/runA/${f}" "${SCRATCH}/runB/${f}"; then
      same=$((same+1))
    fi
  done
  if [ "${same}" -eq 4 ]; then
    ok "two fresh runs byte-identical (4/4 outputs, cmp)"
  else
    bad "byte-identity (${same}/4)"
  fi
else
  bad "real-repo runs did not complete"
fi

say "----"
say "selftest: PASS=${PASS} FAIL=${FAIL} (scratch removed: ${SCRATCH})"
[ "${FAIL}" -eq 0 ]
