#!/usr/bin/env bash
# ZSB-F01 — fixture self-test (scratch only; nothing here is committed).
#
#  A. status-class fixtures: unchanged / changed / missing / unknown proven by
#     driving the SAME comparison entry point (registry.classify_declared_input)
#     against a scratch git repo built for the purpose;
#  B. provenance-gate rejection: each failure class must exit non-zero with NO
#     output written;
#  C. two-run byte-identity over the real repo into scratch dirs.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "${SCRIPT_DIR}/../../.." && pwd)"
SCRATCH="$(mktemp -d /tmp/zsb-f01-selftest.XXXXXX)"
PASS=0
FAIL=0

say()  { printf '%s\n' "$*"; }
ok()   { PASS=$((PASS+1)); say "PASS: $*"; }
bad()  { FAIL=$((FAIL+1)); say "FAIL: $*"; }

# ---------------------------------------------------------------- scratch repo
# Scratch repository with three commits:
#   S  source base:  keep.txt / mod.txt(v1) / gone.txt / dup.txt / web/dup.txt
#   M  mailbox base: zcode_docs artifacts + receipts pinned at S via probe.json
#   H  main head:    keep.txt same, mod.txt(v2) changed, gone.txt deleted
mkrepo() {  # mkrepo <dir> <probe-path>
  local dir="$1" probe="$2"
  git init -q "${dir}"
  git -C "${dir}" config user.email t@t
  git -C "${dir}" config user.name t
  (
    cd "${dir}"
    printf 'same-content\n' > keep.txt
    printf 'mod-v1\n'       > mod.txt
    printf 'gone-v1\n'      > gone.txt
    printf 'dup\n'          > dup.txt
    mkdir -p web            && printf 'dup\n' > web/dup.txt
    mkdir -p zcode_docs/artifacts/ZSB-T01 zcode_docs/receipts
    printf '# ZSB-T01 receipt\n' > zcode_docs/receipts/ZSB-T01.md
    git add -A && git commit -qm S
    S="$(git rev-parse HEAD)"

    python3 - "${S}" "${probe}" <<'PY'
import hashlib, json, os, subprocess, sys
repo, s, probe = os.getcwd(), sys.argv[1], sys.argv[2]
def sha(path):
    return hashlib.sha256(subprocess.check_output(
        ["git", "-C", repo, "show", s + ":" + path])).hexdigest()
spec = {
    "meta": {
        "task_id": "ZSB-T01",
        "source_base_commit": s,
        "input_files": [
            {"path": "keep.txt", "sha256": sha("keep.txt")},
            {"path": "mod.txt",  "sha256": sha("mod.txt")},
            {"path": "gone.txt", "sha256": sha("gone.txt")},
        ],
    },
    "rows": [],
}
open(probe, "w").write(json.dumps(spec, indent=2, sort_keys=True) + "\n")
PY
    cp "${probe}" zcode_docs/artifacts/ZSB-T01/probe.json
    git add -A && git commit -qm M

    printf 'mod-v2\n' > mod.txt
    git rm -q gone.txt
    git add -A && git commit -qm H
  )
}

# ---------------------------------------------------------------- A: statuses
say "== A. status-class fixtures (same comparison function) =="
mkrepo "${SCRATCH}/good" "${SCRATCH}/probe-good.json"
# -B: never write __pycache__ next to the tool source
python3 -B - "${SCRIPT_DIR}" "${SCRATCH}/good" <<'PY'
import hashlib, importlib.util, json, subprocess, sys
script_dir, repo = sys.argv[1], sys.argv[2]
spec = importlib.util.spec_from_file_location("registry", script_dir + "/registry.py")
reg = importlib.util.module_from_spec(spec); spec.loader.exec_module(reg)
def git(*a):
    return subprocess.check_output(["git", "-C", repo, *a])
base = git("rev-parse", "HEAD~2").decode().strip()
head = git("rev-parse", "HEAD").decode().strip()
def mk(path):
    data = git("show", base + ":" + path)
    return {"path_key": "path", "declared_path": path, "hash_kind": "sha256",
            "declared_hash": hashlib.sha256(data).hexdigest(),
            "entry_source_base": base}
cases = {
    "unchanged": (mk("keep.txt"), "unchanged"),
    "changed":   (mk("mod.txt"),  "changed"),
    "missing":   (mk("gone.txt"), "missing"),
    "unknown-unparseable": (None, "unknown"),
    "unknown-ambiguous-roots": (mk("dup.txt"), "unknown"),
}
results = {name: reg.classify_declared_input(repo, head, c)["status"]
           for name, (c, _want) in cases.items()}
print(json.dumps(results, indent=2, sort_keys=True))
bad = [n for n, (c, want) in cases.items() if results[n] != want]
sys.exit(1 if bad else 0)
PY
if [ $? -eq 0 ]; then
  ok "unchanged / changed / missing / unknown (unparseable + ambiguous roots) all fire"
else
  bad "status-class fixtures"
fi

# ---------------------------------------------------------------- B: gate
say "== B. provenance-gate rejection (exit non-zero, NO output) =="
slug() { printf '%s' "$1" | tr ' ' '-'; }

gate_run() {  # gate_run <name> <dir> -> sets rc/out count
  GATE_OUT="${SCRATCH}/out-$(slug "$1")"
  mkdir -p "${GATE_OUT}"
  python3 "${SCRIPT_DIR}/registry.py" --repo "$2" \
    --mailbox-base "$(git -C "$2" rev-parse HEAD)" \
    --main-head "$(git -C "$2" rev-parse HEAD)" --out "${GATE_OUT}" >/dev/null 2>&1
  GATE_RC=$?
  GATE_FILES=$(find "${GATE_OUT}" -type f | wc -l)
}

gate_committed() {  # gate_committed <name> <python-mutation-on-probe.json>
  local name="$1" mutation="$2"
  local dir="${SCRATCH}/c-$(slug "$1")"
  mkrepo "${dir}" "${SCRATCH}/probe-$(slug "$1").json"
  python3 -c "
import json
p = '${dir}/zcode_docs/artifacts/ZSB-T01/probe.json'
d = json.load(open(p))
${mutation}
open(p, 'w').write(json.dumps(d, indent=2, sort_keys=True) + '\n')
"
  git -C "${dir}" add -A && git -C "${dir}" commit -qm break >/dev/null
  gate_run "${name}" "${dir}"
  if [ "${GATE_RC}" -ne 0 ] && [ "${GATE_FILES}" -eq 0 ]; then
    ok "gate rejects: ${name} (rc=${GATE_RC}, output files=0)"
  else
    bad "gate rejects: ${name} (rc=${GATE_RC}, output files=${GATE_FILES})"
  fi
}

gate_committed "declared-hash-mismatch" \
  "d['meta']['input_files'][0]['sha256'] = '0' * 64"
gate_committed "missing-declared-input" \
  "d['meta']['input_files'][0]['path'] = 'no/such/file.txt'"
gate_committed "malformed-container-shape" \
  "d['meta']['input_files'] = [{'path': 123, 'sha256': '0' * 64}]"

# malformed JSON (committed, since the object store at HEAD is what is parsed)
dir="${SCRATCH}/c-malformed-json"
mkrepo "${dir}" "${SCRATCH}/probe-malformed-json.json"
printf '{oops' > "${dir}/zcode_docs/artifacts/ZSB-T01/probe.json"
git -C "${dir}" add -A && git -C "${dir}" commit -qm break >/dev/null
gate_run "malformed-artifact-json" "${dir}"
if [ "${GATE_RC}" -ne 0 ] && [ "${GATE_FILES}" -eq 0 ]; then
  ok "gate rejects: malformed artifact JSON (rc=${GATE_RC}, output files=0)"
else
  bad "gate rejects: malformed artifact JSON (rc=${GATE_RC}, files=${GATE_FILES})"
fi

# dirty worktree (mutation left uncommitted)
dir="${SCRATCH}/c-dirty"
mkrepo "${dir}" "${SCRATCH}/probe-dirty.json"
printf 'x\n' >> "${dir}/zcode_docs/receipts/ZSB-T01.md"
gate_run "dirty-worktree" "${dir}"
if [ "${GATE_RC}" -ne 0 ] && [ "${GATE_FILES}" -eq 0 ]; then
  ok "gate rejects: dirty worktree outside self outputs (rc=${GATE_RC}, output files=0)"
else
  bad "gate rejects: dirty worktree (rc=${GATE_RC}, files=${GATE_FILES})"
fi

# declared mailbox base predates the artifact set: the scan-prefix diff
# between it and HEAD contains non-self paths -> frozen inputs modified
dir="${SCRATCH}/c-stale-base"
mkrepo "${dir}" "${SCRATCH}/probe-stale-base.json"
GATE_OUT="${SCRATCH}/out-stale-base"; mkdir -p "${GATE_OUT}"
python3 "${SCRIPT_DIR}/registry.py" --repo "${dir}" \
  --mailbox-base "$(git -C "${dir}" rev-parse HEAD~2)" \
  --main-head "$(git -C "${dir}" rev-parse HEAD)" --out "${GATE_OUT}" >/dev/null 2>&1
rc=$?; nfiles=$(find "${GATE_OUT}" -type f | wc -l)
if [ "${rc}" -ne 0 ] && [ "${nfiles}" -eq 0 ]; then
  ok "gate rejects: declared base predates the artifact set (rc=${rc}, output files=0)"
else
  bad "declared base predates the artifact set (rc=${rc}, files=${nfiles})"
fi

# HEAD on a lineage that does not contain the declared mailbox base
dir="${SCRATCH}/c-wrong-lineage"
mkrepo "${dir}" "${SCRATCH}/probe-wrong-lineage.json"
M_BASE="$(git -C "${dir}" rev-parse HEAD~1)"
(
  cd "${dir}"
  git checkout -q --orphan lone
  git rm -rq --cached . >/dev/null 2>&1 || true
  git clean -qxfd
  printf 'lone\n' > lone.txt
  git add lone.txt && git commit -qm lone
)
GATE_OUT="${SCRATCH}/out-wrong-lineage"; mkdir -p "${GATE_OUT}"
python3 "${SCRIPT_DIR}/registry.py" --repo "${dir}" \
  --mailbox-base "${M_BASE}" \
  --main-head "$(git -C "${dir}" rev-parse HEAD)" --out "${GATE_OUT}" >/dev/null 2>&1
rc=$?; nfiles=$(find "${GATE_OUT}" -type f | wc -l)
if [ "${rc}" -ne 0 ] && [ "${nfiles}" -eq 0 ]; then
  ok "gate rejects: HEAD not descended from declared mailbox base (rc=${rc}, output files=0)"
else
  bad "HEAD not descended from declared mailbox base (rc=${rc}, files=${nfiles})"
fi

# ---------------------------------------------------------------- C: identity
say "== C. two-run byte-identity (real repo, scratch outputs) =="
if "${SCRIPT_DIR}/run.sh" "${SCRATCH}/runA" >/dev/null 2>&1 \
   && "${SCRIPT_DIR}/run.sh" "${SCRATCH}/runB" >/dev/null 2>&1; then
  same=0
  for f in registry.json registry.tsv freshness.json; do
    if cmp -s "${SCRATCH}/runA/${f}" "${SCRATCH}/runB/${f}"; then
      same=$((same+1))
    fi
  done
  if [ "${same}" -eq 3 ]; then
    ok "two fresh runs byte-identical (3/3 outputs, cmp)"
  else
    bad "byte-identity (${same}/3)"
  fi
else
  bad "real-repo runs did not complete"
fi

say "----"
say "selftest: PASS=${PASS} FAIL=${FAIL} (scratch removed: ${SCRATCH})"
rm -rf "${SCRATCH}"
[ "${FAIL}" -eq 0 ]
