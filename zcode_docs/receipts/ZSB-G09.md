# ZSB-G09 receipt — Repository provenance navigation

- Issue: #512 (ZSB-G09)
- Task ID: ZSB-G09
- Branch: `wt/zcode/ZSB-G09-repo-provenance-navigation`
- Mailbox base: `ca797b86661a501ec52a2206d69280186d3ec42c`
- Frozen source base for this task: `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- blocked_by: ZSB-B01 (accepted), ZSB-B07 (accepted), ZSB-B08 (accepted)

> A committed file cannot embed its own commit SHA, so the reviewed delivery
> head and PR are recorded by the Batch Controller in the Issue
> `state=check-pending` line (per protocol: the GitHub Issue is the real-time
> authority). This receipt records only deterministic data.

## What was produced

A deterministic read-only provenance navigator joining the three accepted
upstream snapshots — pure navigation facts, **no new source analysis**, join
keys are **exact stable identities only** (path string, 40-hex commit SHA,
integer PR number). For every tracked path: tree facts + last-touch commit +
exact-sha PR resolution; for every B08 log commit: the verbatim record + the
reverse file navigation + the PR-index cross-check; every absent mapping is
explicit. **No ownership or currentness judgment is made anywhere**: producer
fields (including JSON-null explicit unknowns) are preserved verbatim, the
producers' snapshot anchor is a frozen fact, and the G09 source base is
recorded without comparison.

## Inputs (frozen, read as git blobs AT the mailbox base)

| input | path (repo-relative) | SHA-256 |
|---|---|---|
| ZSB-B01 tracked-tree manifest | `zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv` | `c1400c53e1267294adcb6ec4331fecef6d9fa367334cee326e09d99172a249e5` |
| ZSB-B07 last-touch provenance | `zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv` | `da7835b6dde31be89fe15a6d9eb8de8c9f665168250755ed9e466826550ad6b3` |
| ZSB-B08 commit→PR map | `zcode_docs/artifacts/ZSB-B08/commit_pr_map.json` | `550fe2bf527ee36832ebb40f9adf695cbf559109285be829d5457bd46140f44c` |
| ZSB-B08 PR→commits index | `zcode_docs/artifacts/ZSB-B08/pr_to_commits.json` | `66d8e9b2d3511ef0dfe3929fb834a7c95cb05a9a62d9c3c7d333cfc55d00b782` |
| ZSB-B08 verification | `zcode_docs/artifacts/ZSB-B08/verification.json` | `511f653eaa894600d2f3761f4edd64ba436437faf38c7b628159e82306daeee3` |

All five hashes were verified before any output existed (gate step 5); the
B08 `verification.json` flags (`json_parse_pass: true`,
`path_allowlist_pass: true`, `task_written_files`) are preserved verbatim
inside every artifact's `meta.inputs.zsb_b08_verification.verification`.

## Provenance gate result (before any output; failure exits nonzero, writes nothing)

| check | result |
|---|---|
| `-source` is a git work tree, `HEAD == ca797b8…` exactly, `git status --porcelain` empty | pass |
| all 5 inputs exist as blobs at the mailbox base | pass |
| SHA-256 of each blob equals the frozen Issue #512 constant | pass |
| B01 TSV: header `mode/type/object_sha/size/path`, 5 fields/row, unique paths, path byte order | pass (348 rows) |
| B07 TSV: comment header, declared `path_count=348` and `distinct_last_touch_commits=163` equal actuals | pass (348 rows, 163 shas) |
| B08 commit map: full field sets, unique shas, `short == sha[:12]`, `len(parents) == parent_count`, `merge == (parent_count == 2)`, dates non-increasing | pass (220 records) |
| B08 PR index: numeric keys, well-formed entries, no dup sha per PR | pass (142 PRs) |
| B08 verification flags true | pass |
| anchor identity: `commit_pr_map[0].sha` == B07 declared `source_base` | pass (`f6f51dc66ed19dd08b32d64231741a7752e895d3`) |
| B01 manifest reconstructed exactly by `git ls-tree -r -l` at that anchor | pass (348/348 rows identical) |
| B08 map edge cross-checks (sha↔PR edges, date, short, per-PR sets, PR key sets) | pass (142 entries, 0 disagreements) |

## Join model (never guessed)

| join | key | result |
|---|---|---|
| B01 ↔ B07 | exact path string | 348 matched, 0 either-side-only |
| B07 ↔ B08 | exact commit SHA | 39 rows exact-sha matched; 161 distinct shas absent (explicit) |
| B08 ↔ B08 | exact PR number | 142 edges, both maps agree exactly |

For all 39 exact-sha matches the B07 and B08 subjects of the same commit are
identical strings (verified; the run stops on any disagreement).

## Reconciled totals

| fact | value |
|---|---|
| tracked paths navigated | **348** (= B01 rows = B07 rows = files.json records; every row accounted exactly once) |
| B08 commits navigated | **220** (153 merge / 67 non-merge; order preserved verbatim, newest-first) |
| distinct PRs | **142** (commits with PR 142; commits without PR **78** — the producer's explicit JSON-null unknown; pr_source: 120 merge-pull-request, 18 squash-trailer, 4 merge-pr, 78 null) |
| B07 distinct last-touch commits | **163** — 2 in the B08 log, **161 absent** (explicit in unmatched.json with affected paths) |
| files: last-touch commit in B08 | **39** (both reachable commits carry pr=null, so 0 files resolve to a PR; 39 flagged `unknown_b08_commit_record_pr_null`) |
| files: last-touch commit absent from B08 | **309** (`unknown_no_b08_commit_record`; B08 indexes the first-parent chain only, B07 follows full history) |
| file→commit vs commit→file reverse counts | **39 == 39** (agree; the run stops on violation) |
| B08 commits never a last-touch | **218** (explicit sha list) |
| map edge discrepancies | **0** (PR key sets equal, per-PR commit sets equal, 0 shas outside the commit map) |

## Artifacts

| file | bytes | SHA-256 |
|---|---|---|
| `zcode_docs/artifacts/ZSB-G09/files.json` | 262500 | `117f172bc75ce4d47676bb301d856f580e30a2ab348241697f84a02a6495794c` |
| `zcode_docs/artifacts/ZSB-G09/commits.json` | 173090 | `612a07fc5262248d19e4bfaef925e78d5ee5620b80edfe2b07a8ce5d2b98652c` |
| `zcode_docs/artifacts/ZSB-G09/unmatched.json` | 104537 | `647afa60e5e141a50b62b9a3973b6046d7bfefcc48fd1b66a90370c49797e13f` |
| `zcode_docs/artifacts/ZSB-G09/summary.json` | 8325 | `f77d3bcd01dc608b6f959b2bbce3d49d412736f2464c2573d57f0ea47f8cfb8c` |

All four parse with `jq -e .`; each one's `meta` records the task ID, the
source base `64499df…`, the mailbox base `ca797b8…`, all five input paths
with verified SHA-256 digests, the producer snapshot facts (anchor, counts,
method, verbatim B08 verification), the join models and the judgment
prohibition. Stable 2-space indent, LF endings, sorted lists or preserved
producer order, repo-relative paths, no timestamps / host paths /
environment-derived values. Python 3 stdlib only (`join.py`).

## Tool

`zcode_docs/tools/ZSB-G09/` — `join.py` (gated deterministic join),
`run.sh` (two independent clean clones at the mailbox base, join in each,
`cmp` byte-identity of all four artifacts, copy into `artifacts/ZSB-G09/`,
print SHA-256s; task-private `mktemp -d` scratch with an EXIT trap),
`gate-test.sh` (11 rejection cases), `README.md`.

### Mismatch-rejection proof (all exit nonzero, no output written)

| case | result |
|---|---|
| 1 wrong HEAD (checkout at source base) | exit 1; `HEAD 64499df… != declared mailbox base ca797b8…` |
| 2 missing input (base predates ZSB-B08 artifacts) | exit 1; `input …/ZSB-B01/tracked-tree-manifest.tsv missing at mailbox base 40728969…` |
| 3 dirty tree at mailbox base | exit 1; `working tree … is not clean` |
| 4 hash mismatch (doctored B01 row) | exit 1; `… got 0fd91db0…, expected c1400c53…` |
| 5 malformed JSON (truncated commit_pr_map.json) | exit 1; hash mismatch reported first (frozen-hash gate precedes parsing) |
| 6 malformed TSV (ragged B07 row) | exit 1; hash mismatch reported first |
| 7 doctored B08 PR edge | exit 1; hash mismatch reported first |
| 8 missing required args | exit 2 (usage); no output |
| 9 (deep) ragged B07 row reaching the TSV parser | exit 1; `line 357 has 2 fields, expected 5` |
| 10 (deep) doctored B07 declared `path_count` | exit 1; `declares path_count='347' but carries 348 data rows` |
| 11 (deep) B08 sha moved under a foreign PR | exit 1; `PR 336 has an empty commit list` (post-hash cross-check layer) |

Cases 9–11 run the unmodified `join.py` through `join.main()` with only the
`EXPECTED_SHA256` table patched to the doctored blob digests, proving the
structural/consistency layers behind the frozen-hash check also reject; the
shipped gate itself is never relaxed. All throwaway checkouts and doctored
commits live in the task-private scratch clones; the repo worktree and its
refs are untouched.

## Determinism / two fresh runs

- `./run.sh`: two independent clean clones at the mailbox base produced
  byte-identical output (`cmp` of all four artifacts: empty) and wrote the
  committed artifacts with the SHA-256s above.
- A fresh run from a **plain `git clone --no-local`** checkout of the mailbox
  base (tool copied in, artifacts compared back) reproduced all four files
  byte-identically (`cmp`: empty for each).
- A fresh post-commit rerun of `./run.sh` (clones always detach at the frozen
  mailbox base, so the moved HEAD cannot influence the output) regenerated
  the identical SHA-256s; the worktree stayed clean.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-G09/join.py`
- `zcode_docs/tools/ZSB-G09/run.sh`
- `zcode_docs/tools/ZSB-G09/gate-test.sh`
- `zcode_docs/tools/ZSB-G09/README.md`
- `zcode_docs/artifacts/ZSB-G09/files.json`
- `zcode_docs/artifacts/ZSB-G09/commits.json`
- `zcode_docs/artifacts/ZSB-G09/unmatched.json`
- `zcode_docs/artifacts/ZSB-G09/summary.json`
- `zcode_docs/receipts/ZSB-G09.md`

`git diff --name-only ca797b8` ⊆ allowlist; `git diff --check` clean. No
product code, `main`, `docs/**`, `cmd/**`, `internal/**`, `migrations/**`,
`web/**`, root `go.mod`/`go.sum`, `.github/**` or other task directories
touched. No product dependencies (python3 stdlib only). No GitHub
labels/PRs/pushes/comments.

## Minimum proof

| check | result |
|---|---|
| every B01 tracked path reconciled | true (348/348 joined to a B07 row by exact path) |
| every B07 row reconciled | true (348 = 39 exact-sha B08 joins + 309 explicitly absent) |
| every B08 commit/PR edge reconciled | true (142 edges cross-checked between the two maps; 78 commits with explicit null PR; 0 discrepancies) |
| every B08 verification entry preserved | true (verbatim in every artifact meta) |
| file→commit and commit→file/PR reverse counts agree | true (39 == 39; enforced invariant, run stops on violation) |
| absent mappings explicit | true (161 absent last-touch commits with affected paths, 78 no-PR commits, 218 never-touch commits, 0/0 path-only, 0 edge discrepancies) |
| exact identities only; subjects identical on every exact-sha match | true (39/39) |
| provenance gate rejects mismatch/missing/malformed/doctored, no output | true (11 cases) |
| two fresh isolated runs byte-identical + plain-clone reproduction | true (`cmp` empty) |
| allowlist / `git diff --check` / `jq -e .` parse | true / clean / pass |

## Stop condition

Complete: no blocker remains. All five inputs were present, well-formed and
hash-exact at the mailbox base, every join used exact stable identifiers,
and no guessed join was required.
