# ZSB-K05 receipt — Go type repository-path history navigation (issue #582)

- **Issue:** wcyws/xui #582 (ZSB-K05, batch control #577, batch K) — Go
  type repository-path history navigation
- **Task ID:** `ZSB-K05`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched,
  no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-K05-type-path-history`
- **Worktree:** `/work/zcode-wt/K05` (verified `HEAD` = frozen mailbox/
  input base `eb03d87ab816e15115adffad8e271519542c1aab` at start; one
  clean commit on top of it at the end — exact head reported by the task
  worker in the issue thread)
- **Read-only source base (frozen contract):**
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` (never modified; used only
  by `source-check.sh` via `git cat-file`)
- **blocked_by:** the two accepted frozen inputs below (nothing else
  consumed)

## Value

One offline, deterministic navigation join between the accepted ZSB-J02
declaration-spine type neighborhoods and the accepted ZSB-J05 repository
path-history lineage: each Go named-type declaration record is joined to
its repository path history by BYTE-EQUAL repository-relative path
equality only (the record's `canonical.position.file` vs a J05 `paths`
key). The J02 dependency roles/sites and the J05 path history are
retained verbatim on every joined record; function-signature records and
the non-XUI count facts stay separately accounted, each listed exactly
once with a reason. Navigation only — no layering, ownership, risk or
change-impact inference anywhere in tool or outputs; no basename, case,
prefix, similarity or normalized join exists, and a near-miss path is a
hard stop.

## Output contract (deterministic)

`zcode_docs/artifacts/ZSB-K05/{type_path_history.json, path_types.json,
unmatched.json, summary.json}` — sorted JSON keys, identity-sorted
arrays, indent 2, trailing newline; byte-identical across fresh runs.

## Frozen inputs (sha256 verified against the issue #582 pins before any use)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-J02 | `zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json` | `7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847` |
| ZSB-J05 | `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json` | `be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a` |

Both are pinned in `zcode_docs/tools/ZSB-K05/build.py` and re-pinned in
`verify.py`; the build reads them as worktree files at the mailbox base
bytes and exits 1 on any hash drift or parse anomaly (duplicate object
keys rejected at parse time).

## Headline numbers

- J02 side: 836 spine records = 414 named-type records (alias 2, basic
  10, const 219, interface 27, signature 7, struct 117, var 32; 162
  named_type_attached + 252 no_e02_node) + 422 function-signature
  records (kinds func/method), across 70 named-type / 68 function-
  signature distinct declaration files;
- join: all 414 named-type records joined by exact byte-equal path
  (70 distinct paths); 0 unjoined; 0 near-miss collisions;
- J05 side: 585 paths = 70 with joined named-type declarations + 5 with
  function-signature records only (32 excluded records) + 510 without
  any J02 declaration record;
- separately accounted: 422 excluded function-signature records (390 on
  joined paths + 32 on fs-only paths + 0 without a J05 path), non-XUI
  count facts 1110 = 365 on named-type records + 745 on excluded records
  (== ZSB-J02 `counts.non_xui_reference_facts`).

## Gates run (every one passed; any failure exits 1 with no output)

Build-time (`zcode_docs/tools/ZSB-K05/build.py`): input pins + strict
parse; J02 key-universe rebuild from each canonical block with the
status/kind dichotomy and count cross-checks; J05 path-universe rebuild
(union, producer-view combinations, G09/I04/I05 view counts, consumer
uniqueness and declared-path relation); byte-equality join with
duplicate-attach prevention and normalized-path near-miss collision scan
(both directions); full accounting closures on records, paths, per-path
function-signature records and non-XUI counts.

Negative gates (`gate-test.sh`, set -euo pipefail, all exit 1 with no
output written, tamper fixtures in task-private mktemp dirs): missing
input; hash drift; duplicate canonical key in raw JSON bytes; J02 key
drift; dropped J02 record; J02 status-count drift; J02 non-XUI count
drift; dropped J05 path record; duplicated I05 consumer record;
near-miss case-folded declaration path must NOT join (normalized path
collision); malformed `./`-prefixed declaration path — **11 PASS,
0 FAIL**.

Frozen-source checks (`source-check.sh` at `64499dfa`, `git cat-file`
only): 75 distinct declaration files present; all 414 joined named-type
declarations line-resolved with the declared name token verified on the
frozen line; 5 additional excluded-record files present — **0
failures**.

Independent verification (`verify.py --repo /work/zcode-wt/K05`):
29/29 PASS — input pins re-verified, J02 universe rebuilt independently,
join re-derived by set algebra, verbatim retention of path history /
role-site lists / canonical blocks / non-XUI counts, one-to-one
accounting on both sides, summary reconciliation, and byte-identical
re-serialization of all four committed artifacts.

Determinism: two isolated fresh builds (`mktemp -d`) are byte-identical
to each other and to the committed artifacts (4/4 files `cmp`-identical).

## Committed artifacts

| file | bytes | sha256 |
|---|---|---|
| `zcode_docs/artifacts/ZSB-K05/type_path_history.json` | 1611076 | `cd0649bba05afbccb46016eba033a89bdeb1996a35a2a599f8661eb3d9d24adb` |
| `zcode_docs/artifacts/ZSB-K05/path_types.json` | 89490 | `d42cf4cb5c052805dbc63cb0fba32bef6a678178fc99e40435e7df08aeace88f` |
| `zcode_docs/artifacts/ZSB-K05/unmatched.json` | 366046 | `c67343768c3a677507d260694116a48fbf913a600d700652fe46fb7945dbd489` |
| `zcode_docs/artifacts/ZSB-K05/summary.json` | 6832 | `21029ae80901e7c8412d807046f6761267d9ed15e198855aaa96a429ce526ae7` |

Tools: `zcode_docs/tools/ZSB-K05/{README.md,build.py,run.sh,gate-test.sh,
source-check.sh,verify.py}` (Python 3 stdlib only; no timestamps, host
paths or environment data).

## Verification commands

```
./zcode_docs/tools/ZSB-K05/run.sh                                   # OK
./zcode_docs/tools/ZSB-K05/gate-test.sh                             # 11 PASS, 0 FAIL
./zcode_docs/tools/ZSB-K05/source-check.sh                          # OK (414+75 checks)
python3 zcode_docs/tools/ZSB-K05/verify.py --repo /work/zcode-wt/K05 # VERIFY OK (29/29)
git diff --check                                                    # clean
git status --porcelain                                              # only allowed paths
```

## Stop conditions

None triggered: no base/hash/scope mismatch, no duplicate key, no
key-rebuild drift, no count disagreement, no near-miss collision, no
unaccounted record. Every input fact is either joined by exact path
equality or explicitly listed as excluded/unmatched with a reason;
nothing was guessed. Navigation only — no layering, ownership, risk or
change-impact conclusion is made by this task.

## Remains

Nothing for ZSB-K05 itself. Recorded, not resolved (by contract, not a
blocker): the itemized non-XUI reference facts live in the frozen
ZSB-J02 `non_xui_references.json`, which is not a K05 input, so K05
carries only the per-record counts verbatim; and 510 J05 paths carry no
ZSB-J02 declaration record at all (non-Go or non-declaration files) —
listed explicitly in `unmatched.json`.
