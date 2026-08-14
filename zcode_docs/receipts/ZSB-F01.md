# ZSB-F01 receipt — Accepted artifact registry and freshness ledger

- **Issue:** wcyws/xui #474 (ZSB-F01) — Accepted artifact registry and freshness ledger
- **Task ID:** `ZSB-F01`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh`)
- **Branch:** `zcode/ZSB-F01-artifact-registry-freshness` (single commit on top of the mailbox base, not pushed)
- **Worktree:** `/work/zcode-wt/F01`
- **Mailbox base (worktree HEAD / PR target):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Current main HEAD compared by freshness:** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
  (verified `git rev-parse origin/main` in the worktree == recorded value;
  `run.sh` asserts equality and aborts on drift; the compared head is the
  recorded constant, also recorded in both artifacts' `meta`)
- **blocked_by:** none

## Value

One registry row per accepted artifact file plus a freshness ledger over the
inputs each artifact itself declares — pure data processing, statuses only,
**no validity / readiness / dead-code / priority judgement anywhere**:

- **registry** (`registry.json` / `registry.tsv`): 228 rows, one per git-tracked
  `zcode_docs/artifacts/**` blob at the mailbox base — producer ID parsed from
  the path, path / sha256 / size, the source base embedded in the artifact's
  own meta/provenance, and the per-file declared input paths + hashes.
- **freshness ledger** (`freshness.json`): for each declared input, the exact
  referenced blob at the declared source base vs **the same path at current
  main HEAD `64499df…`** → `unchanged` / `changed` / `missing` / `unknown`.

## Frozen inputs

| input | value |
|---|---|
| mailbox base (accepted input set) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| accepted input definition | every git-tracked blob under `zcode_docs/artifacts/**` + `zcode_docs/receipts/**` at the mailbox base (`git ls-tree`, object store only) |
| artifact files hashed | 228 |
| receipt files hashed | 69 (68 receipts + `README.md`) |
| total inputs hashed | 297 |
| input_sha256 | `0b517a60eeec526065f826af188805f05b25e37bb0ba2feb5156318646b9540d` |
| main HEAD compared | `64499dfa7abd49c73d9ecd6303c161071d4614cb` |
| distinct embedded source bases found | 5: `eb893340…` (A01-A11), `8a6fb357…` (A12), `f6f51dc6…` (B-series), `7eb22808…` (C01-C03), `772d0bb9…` (E01-E15) |
| runtime | `python3` stdlib only (no product dependencies, no npm, no network) |

`input_sha256` is the sha256 over sorted `path\n<sha256>\n` records
(repo-relative). It was **recomputed independently** with shell
`git ls-tree` + `git show` + `sha256sum` (no tool code) and matches the
artifact value exactly.

Accepted-vs-unaccepted separation is mechanical and total: the input set is
exactly `git ls-tree` at the mailbox base for the two scan prefixes. (Note,
recorded as a fact: the Issue text's parenthetical enumeration named
A01-A12/B01-B36/C01-C03/E01-E09; the frozen rule it states — *all git-tracked
`zcode_docs/artifacts/**` and `zcode_docs/receipts/**` at the mailbox base* —
also includes the merged-at-base E10-E12/E14/E15 and R01/R05, so all 228
tracked artifact files are registered.)

## Tool

`zcode_docs/tools/ZSB-F01/` — `registry.py` (implementation, importable for
the fixture test), `run.sh [out-dir]` (asserts `origin/main` == recorded main
head, then builds; the in-tool gate asserts the mailbox lineage, so the build
re-runs byte-identically after this task's own commit), `selftest.sh`
(fixtures + gate-rejection proof + two-run byte-identity), `README.md`
(rules). Reads use only `git ls-tree` / `cat-file` / `rev-parse` / `status` /
`diff` / `merge-base` against the object store; the working tree is never a
source of truth.

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F01/registry.py` | `e4c262225492cdaf2d4c32d2fb15f43f6ad95655874b532a588ce62fba087fcc` |
| `tools/ZSB-F01/run.sh` | `9a6c5171f70d71fbc5ff98966c39b568844a48e5e7b9012c760fa1e8ad45be37` |
| `tools/ZSB-F01/selftest.sh` | `86041b0720ae0828c096464abfee7f3cb604493282d15c7a5e7263195609d66c` |
| `tools/ZSB-F01/README.md` | `8f442e79928b5b9dc4503f91c99a040480bf46b7e201da65ad45a589d34a83f5` |

Provenance parsing is a fixed allow-list (documented in the README + artifact
`meta.provenance_parse_rules`): base keys `source_base` / `source_base_commit`
/ `source_commit` / `base_commit` / `commit` in `<root>`/`meta`/`provenance`/
`meta.provenance`; `# source_base=<sha>` header in text files; declared-input
containers `input_files` / `source_files` and `entries` in a file named
`provenance.json`. Declared paths resolve against their frozen base by trying
root candidates `""`, `web/`, `zcode_docs/` in that order and keeping the
unique candidate whose blob hash equals the declared hash (no verifying
candidate fails the gate; several verifying candidates are recorded
`unknown`). Aggregate-only hashes, body data tables and free text are **not**
input declarations — the file is recorded `base_only` / `none` and its
freshness is `unknown`. Intent is never derived.

## Artifacts

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F01/registry.json` | 408581 | `1a903e483020b60aed477cbe2614da8be21f52d56e70375deafbf342d8fb4ba1` |
| `artifacts/ZSB-F01/registry.tsv` | 38021 | `3bfe75613818406df8c7b1ef190d38c9248ba1046316d44fbfcf8dc4ed45c5fa` |
| `artifacts/ZSB-F01/freshness.json` | 351010 | `c9fe4174b1eb9e393858d9d46ffdc1c2a816bda689b8c22ec69a3d9471115579` |

`registry.tsv`: 12 fixed columns, 228 data rows + header; fields can never
contain tab/newline, rows never end in a tab (enforced in-tool; re-checked
below). All JSON sorted recursively, indent 2, trailing newline; no
timestamps, host paths or environment-derived values.

## Minimum proof — results

**Row reconciliation (enforced in-tool, exit 1 on mismatch):**

| fact | value |
|---|---|
| rows (one per accepted artifact file) | 228 |
| `git ls-tree -r` artifact files at mailbox base | 228 (set-equal, verified independently) |
| rows whose sha256/size re-verified independently via `git show` | 228/228 match |
| producers | 67 (A01-A12, B01-B36, C01-C03, E01-E12+E14+E15, R01, R05) |
| inputs hashed (artifacts + receipts) | 297 |

**Provenance parse coverage (explicit, not judged):**

| provenance status | files |
|---|---|
| `parsed` (source base + per-file declared inputs) | 7 (A12, B17, C03, E11, E12, E14, E15) |
| `base_only` (source base, aggregate-only inputs) | 64 |
| `none` (no recognised provenance tokens) | 157 |
| `ambiguous` (several distinct embedded bases) | 0 |

**Freshness over declared inputs (424 comparisons):**

| status | count | detail |
|---|---|---|
| `unchanged` | 191 | B17 (2), C03 (30), E11 (70), E12 (30), E14 (30), E15 (29) — product blobs identical at base and main HEAD |
| `changed` | 0 | no declared product input differs between its base and main HEAD |
| `missing` | 233 | all of A12's declared `zcode_docs/**` inputs — `zcode_docs/` has 0 tracked files at main HEAD `64499df…` (recorded in `meta.main_head_zcode_docs_tracked_files`) |
| `unknown` | 0 | every parsed declared input resolved uniquely at its frozen base |

File-level rollup: 6 `unchanged`, 1 `missing` (A12), 0 `changed`, 0 `mixed`,
221 `unknown` (no comparable declared inputs). Every declared input was
hash-verified at its exact frozen base before any comparison (all 424 verify;
zero mismatches).

**Status-class fixtures (`selftest.sh` part A, scratch `/tmp` repo, NOT
committed)** — the same production entry point
`registry.classify_declared_input` is driven directly:

| fixture | expected | got |
|---|---|---|
| `keep.txt` (same blob at base and head) | `unchanged` | `unchanged` |
| `mod.txt` (different blob at head) | `changed` | `changed` |
| `gone.txt` (deleted at head) | `missing` | `missing` |
| unparseable provenance spec (`None`) | `unknown` | `unknown` |
| `dup.txt` (two verifying roots: `dup.txt` and `web/dup.txt`) | `unknown` | `unknown` |

The real-data `unknown` class also fires naturally: 221 artifact files are
recorded `unknown` in `freshness.json` (`unknown_provenance_files`).

**Provenance-gate rejection (`selftest.sh` part B — each exits 1 with 0 output
files):**

| case | result |
|---|---|
| HEAD not descended from the declared mailbox base | rc=1, no output |
| declared mailbox base predates the artifact set (scan-prefix diff outside self outputs) | rc=1, no output |
| dirty worktree (tracked file modified outside self outputs) | rc=1, no output |
| declared input hash mismatch at frozen base | rc=1, no output |
| declared input missing at frozen base | rc=1, no output |
| malformed artifact JSON | rc=1, no output |
| malformed container shape (`input_files` entry without valid path/hash) | rc=1, no output |

Additionally enforced in-tool: every scanned path's HEAD/index blob equals its
pinned mailbox-base blob (no dirty source), main-HEAD commit object existence,
and row-set reconciliation with `git ls-tree`.

## Determinism / byte-identity

Every proof run — including runs **after** this task's own commit landed on
top of the mailbox base — produced byte-identical output:

```
run.sh /tmp/f01-final-a ; run.sh /tmp/f01-final-b ; cmp → 3/3 identical
selftest.sh part C (two further runs, post-commit)        → 3/3 identical
run.sh /tmp/f01-r (post gate refactor, re-verify)         → 3/3 identical
```

All sorting explicit; JSON `sort_keys=True`; no wall-clock, host paths, or
environment reads. Scratch dirs and `__pycache__` removed (selftest runs
`python3 -B`).

## Stop condition honored

Accepted-vs-unaccepted separation is mechanical (ls-tree at the mailbox
base); every declared input resolved uniquely; zero ambiguous provenance
files. No stop condition triggered. Facts that could not be stated
mechanically are recorded `unknown`, never derived.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F01/README.md
zcode_docs/tools/ZSB-F01/registry.py
zcode_docs/tools/ZSB-F01/run.sh
zcode_docs/tools/ZSB-F01/selftest.sh
zcode_docs/artifacts/ZSB-F01/registry.json
zcode_docs/artifacts/ZSB-F01/registry.tsv
zcode_docs/artifacts/ZSB-F01/freshness.json
zcode_docs/receipts/ZSB-F01.md
```

`git diff --name-only 3ec596f…HEAD` ⊆ allowlist; `git diff --check` clean;
`git status --porcelain` clean after commit. No `main`, `docs/**`,
`cmd/**`, `internal/**`, `migrations/**`, `web/**`, `go.mod`, `go.sum`,
`.github/**`, another task directory, `/root/.codex` or `/work/codex-env`
touched. Nothing pushed.

## Verification commands (re-runnable)

```
zcode_docs/tools/ZSB-F01/run.sh /tmp/f01-verify        # rebuilds byte-identically
zcode_docs/tools/ZSB-F01/selftest.sh                   # 9/9 PASS
python3 -m json.tool zcode_docs/artifacts/ZSB-F01/registry.json  > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-F01/freshness.json > /dev/null
awk -F'\t' 'NF!=12{print "ragged:"NR} END{print "rows="NR}' \
  zcode_docs/artifacts/ZSB-F01/registry.tsv            # rows=229, no ragged
grep -P '\t$' zcode_docs/artifacts/ZSB-F01/registry.tsv | wc -l   # 0
git diff --check                                       # clean
git diff --name-only 3ec596f..HEAD                     # allowlist only
```

## Permanent exclusions honored

No product code, dependency, workflow, migration, schema or contract change.
No architecture, ownership, readiness, security, compliance, coverage,
validity or priority conclusion — the ledger reports blob-identity statuses
only. No labels changed, no PR opened/merged, no push, no `gh`, no sub-agents.

```
ZCODE_STATUS state=check-pending issue=474 branch=zcode/ZSB-F01-artifact-registry-freshness blocked_by=none
```
