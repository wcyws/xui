# ZSB-H10 receipt — Go declaration repository-provenance navigation

- **Issue:** wcyws/xui #533 (ZSB-H10) — Go declaration repository-provenance
  navigation
- **Task ID:** `ZSB-H10`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/merged/pushed, no `gh` mutations, no sub-agents)
- **Branch:** `zcode/ZSB-H10-declaration-provenance`
- **Worktree:** `/work/zcode-wt/ZSB-H10`
- **Mailbox base (worktree start / frozen input base):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-G01 and ZSB-G09 artifacts (all three present
  and hash-frozen at the mailbox base; nothing else consumed — no G08, no
  other H task, no live output, no mutable branch state)

> A committed file cannot embed its own commit SHA, so the reviewed delivery
> head and PR are recorded by the Batch Controller in the Issue
> `state=check-pending` line (per protocol: the GitHub Issue is the real-time
> authority). This receipt records only deterministic data.

## Value

One offline declaration repository-provenance lookup: every accepted ZSB-G01
Go declaration record (canonical identity, sources, record keys,
classifications, G01 navigation facts, all preserved verbatim) with the
exact declaration file path attached to the mechanical ZSB-G09 file
last-touch commit and commit→PR facts. Joins use exact stable identities
only (repo-relative path string, 40-hex commit sha, verbatim integer/null
PR); every absent mapping is explicit. **No ownership, freshness, blame,
priority, authorship-responsibility or currentness judgment is made
anywhere** — last-touch facts are mechanical git-log facts frozen by the
producers and are never interpreted.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-G01 | `zcode_docs/artifacts/ZSB-G01/declarations.json` | `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/files.json` | `117f172bc75ce4d47676bb301d856f580e30a2ab348241697f84a02a6495794c` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/commits.json` | `612a07fc5262248d19e4bfaef925e78d5ee5620b80edfe2b07a8ce5d2b98652c` |

Cross-base fact (issue #533, re-verified live before the joins by
`source-check.sh`): `147231777d3e84e2519df8f27f4166bd506cc8be` is an
ancestor of `64499df` and their diff touches only
`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md` — no production Go or Web file.

## Provenance gate result (before any output; failure exits 1, writes nothing)

| check | result |
|---|---|
| `--repo` is a git work tree; mailbox `bb32a11…` resolves exactly | pass |
| checkout at mailbox base ⇒ all 3 on-disk inputs hash to their pins | pass |
| all 3 inputs exist as blobs at the mailbox base; blob sha256 == frozen pin | pass |
| all 3 inputs parse as JSON | pass |
| G01: canonical-key rebuild for all 836 keyed declarations + 1 unmatched item; `counts.declarations_keyed` reconciles; unmatched items cross-reference keyed records | pass |
| G09 files.json: 348 records, unique paths, well-formed b07/b08 blocks; `meta.counts.files.total` reconciles | pass |
| G09 commits.json: 220 records, unique 40-hex shas, pr int-or-null; `meta.counts.b08_commits` reconciles; reverse navigation counts agree | pass |
| cross-input: one sha never appears with differing dates/subject across files.json | pass |
| cross-input: every `exact_sha_match` has its sha in commits.json with identical pr/pr_source/subject; every `no_b08_commit_record` sha is absent from commits.json (39 joins checked) | pass |
| reverse navigation: every commit's listed last-touch path points back at that commit in files.json | pass |

## Join model (never guessed)

| hop | key | result |
|---|---|---|
| G01 declaration → G09 file | exact repo-relative path string (`canonical.position.file` ↔ `files.json` path) | 73 files matched; 2 declaration files absent (explicit `no_g09_file_record`) |
| file → last-touch commit | ZSB-G09 `b07_last_touch` block copied verbatim | 45 distinct shas across the 73 joined files |
| commit → B08 record/PR | exact 40-hex sha in ZSB-G09 `commits.json`; pr/pr_source verbatim (JSON null = producer's explicit unknown) | 0 of the 45 in the B08 log ⇒ 0 declarations resolve to a PR |

Enforced invariants (run stops, exit 1, no output): files.json vs
commits.json pr/pr_source/subject disagreement on an exact-sha join;
`no_b08_commit_record` whose sha exists in commits.json (or the reverse);
differing author/commit dates or subject for one sha across files.json;
file→commit vs commit→file reverse-count disagreement; a declaration file
listed under two commits; duplicate declaration key after re-keying.

## Reconciled totals

| fact | value |
|---|---|
| G01 declaration records carried (each exactly once) | **836** (809 in files with a G09 record; 27 with the explicit file unknown) |
| G01 unmatched type cross-references preserved verbatim | **1** (`testingT`, already keyed from ZSB-F14; never double-counted) |
| distinct declaration files | **75** (73 joined; 2 absent: `internal/controller/store/nodes/delete.go` with 11 declarations, `internal/xraymodel/transport/validation.go` with 16) |
| G09 tracked files accounted | **348** = 73 with declarations + 275 without (76 of them `.go`) |
| distinct last-touch commits of declaration files | **45** (0 in the B08 log, 45 explicit `unknown_no_b08_commit_record`) |
| B08 commits accounted | **220** = 0 joined + 220 preserved as never a declaration-file last-touch |
| declarations with a resolved PR | **0** (809 `unknown_no_b08_commit_record` + 27 `unknown_no_g09_file_record`) |
| dropped records / guessed joins / duplicate keys | **0 / 0 / 0** |
| G01 non-declaration classifications accounted | 6 `<package-init>` callers, 422 signature nodes, 13 anonymous structs (no declaration position; never keyed; counts preserved) |

## Artifacts

| file | bytes | sha256 |
|---|---|---|
| `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json` | 1502237 | `d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d` |
| `zcode_docs/artifacts/ZSB-H10/commits.json` | 39493 | `59445d3a4921249b6ff20c495ead2cd20c93e28e231e0ef4c802312ab926ee62` |
| `zcode_docs/artifacts/ZSB-H10/unmatched.json` | 106997 | `824e22b16b8992a798fa0cd99a5e1ab6b54b132c10fcf12299d18a1410a31989` |
| `zcode_docs/artifacts/ZSB-H10/summary.json` | 6511 | `d0193806d6076e9a68229844804b96bb7a7abc6310cb92a825e3a0d4cde154a2` |

All four parse (`python3 json.load`); each one's `meta` records the task ID
`ZSB-H10`, the source base `64499df…`, the mailbox base `bb32a11…`, all
three input paths with verified SHA-256 digests plus producer-declared
facts, the join models, the cross-base fact and the judgment prohibition.
Stable 2-space indent, LF endings, sorted object keys, arrays sorted by
exact identity keys (canonical key / path / sha), repo-relative paths only,
no timestamps / host paths / environment-derived values. Python 3 stdlib
only; no Go compilation; no network.

## Tool

`zcode_docs/tools/ZSB-H10/` — `join.py` (gated deterministic join), `run.sh`
(reproducer wrapper printing output sha256s), `gate-test.sh` (4 rejection
cases), `source-check.sh` (cross-base fact + source-base blob existence +
independent re-join reconciliation + representative table), `README.md`.

### Mismatch-rejection proof (all exit 1, no output written)

| case | result |
|---|---|
| 1 tampered input on disk (uncommitted, clone at mailbox base) | exit 1; working-tree hash mismatch reported |
| 2 tampered input committed, `--mailbox` at the tampered commit | exit 1; pinned blob hash mismatch reported |
| 3 missing input file | exit 1; working tree at mailbox base missing input |
| 4 unknown mailbox commit | exit 1; commit not found |

All throwaway clones live in task-private `mktemp -d` scratch with an EXIT
trap; the real worktree and its refs are untouched.

## Determinism / two fresh runs

- Two fresh isolated runs into two `mktemp -d` out-dirs: all four artifacts
  `cmp`-empty against each other AND against the committed artifacts.
- A fresh run from a **plain `git clone --no-local`** checkout of the mailbox
  base (tool copied in, artifacts compared back) reproduced all four files
  byte-identically (`cmp` empty for each).
- Post-commit rerun of `./run.sh` regenerates the identical sha256s above.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-H10/README.md`
- `zcode_docs/tools/ZSB-H10/gate-test.sh`
- `zcode_docs/tools/ZSB-H10/join.py`
- `zcode_docs/tools/ZSB-H10/run.sh`
- `zcode_docs/tools/ZSB-H10/source-check.sh`
- `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json`
- `zcode_docs/artifacts/ZSB-H10/commits.json`
- `zcode_docs/artifacts/ZSB-H10/unmatched.json`
- `zcode_docs/artifacts/ZSB-H10/summary.json`
- `zcode_docs/receipts/ZSB-H10.md`

`git diff --name-only bb32a11` ⊆ allowlist; `git diff --check` clean. No
product code, `main`, `docs/**`, `.github/**`, `cmd/**`, `internal/**`,
`web/**`, root `go.mod`/`go.sum` or other task directories touched. No
product dependencies (python3 stdlib only). No GitHub
labels/PRs/pushes/comments.

## Minimum proof

| check | result |
|---|---|
| every G01 declaration file reconciled | true (75 = 73 exact-path joined + 2 explicitly absent; all 75 verified to exist as blobs at `64499df`) |
| every G01 declaration record reconciled | true (836 carried exactly once; 0 dropped; the 1 unmatched cross-reference resolves to a keyed record) |
| every joined G09 file/commit edge reconciled | true (348 files = 73 + 275; 45 last-touch commits cover exactly 73 files; reverse-count invariant enforced) |
| representative file→commit→PR paths independently verified | true (source-check.sh re-joins the frozen input blobs without `join.py` and compares every declaration/file/commit edge + all summary counts; prints one representative record per join class) |
| absent mappings explicit | true (2 declaration files + 27 declarations, 275 G09 files, 45 absent last-touch commits, 220 never-touch B08 commits) |
| provenance gate rejects tampered/committed-tampered/missing/unknown-mailbox, no output | true (4 cases) |
| two fresh isolated runs byte-identical + plain-clone reproduction | true (`cmp` empty) |
| allowlist / `git diff --check` / JSON parse | true / clean / pass |

## Stop condition

Complete: no blocker remains. All three inputs were present, well-formed
and hash-exact at the mailbox base, every join used exact stable
identifiers, and no guessed join was required.
