# ZSB-K06 receipt — Go test topology repository-path history navigation (issue #583)

- Task ID: `ZSB-K06` (batch control #577, Batch K)
- Issue: wcyws/xui #583
- Branch: `zcode/ZSB-K06-test-path-history` (worktree `/work/zcode-wt/K06`)
- Mailbox/input base: `eb03d87ab816e15115adffad8e271519542c1aab` (verified = exact worktree HEAD at task start; this task adds exactly one commit on top, whose sha is reported in the task return and visible as the branch tip)
- Read-only source base (context only, never modified): `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- Output contract: deterministic `test_path_history.json`,
  `helper_path_history.json`, `referenced_production_paths.json`,
  `unmatched.json`, `summary.json`. Joins are exact byte-equal
  repository-relative path lookups only — (a) each ZSB-J03 test
  neighborhood by its `entrypoint.file`, (b) each ZSB-J03 helper
  neighborhood by its `helper.file`, (c) each distinct production
  `declaration_file` recorded in the J03 producers' reference records —
  against the `paths` keys of the frozen ZSB-J05 artifact. J03 topology,
  run/fuzz sites, lifecycle facts and the attached ZSB-J05 path history
  records are preserved verbatim (canonical-dump equality gated in-build
  and re-checked by an independent verifier). Files or paths without an
  exact ZSB-J05 record appear in `unmatched.json` with explicit reasons.
  Navigation only — no test quality, coverage, causality or change-risk
  claim.

## Inputs (sha256 verified against the task contract before any use)

| input | sha256 | status |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json` | `7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json` | `32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json` | `be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a` | verified, pinned in build.py |

Inputs are read as git blobs at the mailbox base `eb03d87a` (never from a
mutable working tree); parse is strict (any duplicate JSON object key is a
hard stop); when HEAD == mailbox the on-disk inputs must carry the pinned
bytes too.

## Gates run (every one passed; any failure exits 1 with no output)

Build-time (`zcode_docs/tools/ZSB-K06/build.py`, all before any output
byte):

1. repo/mailbox provenance: git work tree; mailbox commit present; all
   three input blobs SHA-256-equal to the frozen pins; duplicate-JSON-key
   detection at parse time; dirty-worktree detection at HEAD == mailbox;
2. key universes rebuilt from each record's own fields and required to
   agree exactly with the inputs' own counts and the frozen constants:
   418 test neighborhoods (`neighborhood_count` == list size == 418; 418
   unique `entrypoint_id`s, each == `package_path.name`; 69 distinct
   entrypoint files), 2848 test-neighborhood production reference sites
   (per-record `production_reference_count` == list size), 145 helper
   neighborhoods (145 unique helper identities; 46 distinct helper
   files), 257 helper-neighborhood reference sites, 70 distinct
   production declaration files (disjoint from the 70-file `*_test.go`
   scope), 585 ZSB-J05 path keys (`counts.union_paths` == object size ==
   585; every record carries exactly the ZSB-G09/ZSB-I04/ZSB-I05
   producer blocks); enclosure agreement for all 3105 references
   (reference file/enclosing function/kind == its entrypoint/helper
   record); run/fuzz and lifecycle site counts re-derived;
3. frozen-source check inside the build: all 140 J03-side paths exist as
   blobs at `64499dfa`;
4. exact-partition accounting with no silent drop and no duplicate
   attach: test 418 = 418 joined + 0 unmatched; helper 145 = 145 + 0;
   production paths 70 = 70 + 0; reference sites 3105 = 3105 on joined
   paths + 0 on unmatched (2848 test + 257 helper by source); output
   identity sets equal the frozen input universes;
5. verbatim preservation: every output J03 neighborhood canonical-dump
   equals its frozen input record; every attached ZSB-J05 record
   canonical-dump equals the frozen `paths` entry; output round-trip
   strict-parses byte-stably.

Negative gates (`gate-test.sh`, tamper fixtures in throwaway temp dirs
via `--override`/`--repin`, never in artifacts/; all exit 1 with no
output and a distinctive GATE FAIL message): not-git; wrong-mailbox
(blob missing at 64499dfa); input-digest (tampered byte, no repin);
dirty-worktree (shared clone at the mailbox base); duplicate test
neighborhood (self-consistent totals) -> duplicate entrypoint identity;
dropped test neighborhood with adjusted count -> frozen-total drift;
dropped test neighborhood with stale count -> `neighborhood_count`
drift; `production_reference_count` drift; near-miss entrypoint file
(`cmd/xnode/CLI_test.go`) -> reference file disagreement; duplicate
helper neighborhood -> duplicate helper identity; dropped ZSB-J05 path
(self-consistent counts) -> J05 paths universe drift; raw duplicate
JSON object key in the J05 bytes -> duplicate object key; behavioral
near-miss case: renaming the J05 key `cmd/xnode/cli_test.go` to
`cli_test.gox` makes the build succeed with exactly the 8 test + 3
helper neighborhoods of that file unmatched with explicit reasons, the
near-miss key never joins; clean control build writes all 5 outputs —
14 PASS, 0 FAIL.

Frozen-source checks (`source-check.sh` at `64499dfa`, via
`git cat-file`): 140 joined-scope paths exist; 136 blob identities equal
the ZSB-J05 ZSB-G09 `b01_tree.object_sha` (the 4 remaining joined paths
carry no G09 record); 60 sampled entrypoint + 21 sampled helper
declared-name tokens (every 7th in frozen order) match at their recorded
positions — 0 failures.

Independent verification (`verify.py`, separate code path from
build.py): 28/28 checks pass — canonical byte form of all 5 artifacts;
meta pins; independent rebuild of the 418/145/70 key universes, joined
sets and unmatched sets; verbatim J03 records; byte-equal attached J05
records; per-source site accounting; summary counts equal the
independent rebuild; partitions joined + unmatched == totals.

Determinism: two isolated fresh builds (`/tmp/zsb-k06-iso1`,
`/tmp/zsb-k06-iso2`) are byte-identical to each other (cmp per file) and
to the committed artifacts (cmp per file); `verify.py --rebuild`
re-proves the same.

## Committed artifacts

| file | bytes | sha256 |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-K06/test_path_history.json` | 5766678 | `b6440c31da5265454a9ca32dec70a1502c4ac813237bbf37b22ad542019623a1` |
| `zcode_docs/artifacts/ZSB-K06/helper_path_history.json` | 1382772 | `5d584fe3284d8a4dc2f41827ee99c5dbcbc105266c885dd6840105acb09663b1` |
| `zcode_docs/artifacts/ZSB-K06/referenced_production_paths.json` | 470436 | `a99eff5cabeb94fc0bda569cd3a04739c5dbf7de1ecb824dd2f05c8be99bd447` |
| `zcode_docs/artifacts/ZSB-K06/unmatched.json` | 3464 | `09bfdc10f5aad2328ff7e413a8d7bef67dfb7ff77a61b01203b0165c4f99c056` |
| `zcode_docs/artifacts/ZSB-K06/summary.json` | 6201 | `5ea5f87f230970a325647751a5a1b95c5dbc99fde1e91e94c1cbfcb82368f0f6` |

Join results: all 418 test neighborhoods, all 145 helper neighborhoods
and all 70 production reference paths join an exact ZSB-J05 record
(0 unmatched in the frozen data; the unmatched structure and reasons are
proven live by the gate-test near-miss case); 140 of the 585 ZSB-J05
paths are joined (445 never joined by this task).

Tools: `zcode_docs/tools/ZSB-K06/{build.py,run.sh,gate-test.sh,source-check.sh,verify.py,README.md}`
(Python 3 stdlib only; no timestamps, host paths or environment data).

## Verification commands and results

```
./zcode_docs/tools/ZSB-K06/run.sh /work/zcode-wt/K06
  # build -> 418+0 / 145+0 / 70+0 / 3105 sites / 140 of 585 J05 paths
  # source-check OK: 140 paths, 136 blob identities, 60+21 sampled tokens
  # verify.py: VERIFY OK (all checks)
  # gate-test: PASS=14 FAIL=0
python3 zcode_docs/tools/ZSB-K06/verify.py --repo /work/zcode-wt/K06 \
    --mailbox eb03d87ab816e15115adffad8e271519542c1aab \
    --artifacts zcode_docs/artifacts/ZSB-K06 --rebuild   # VERIFY OK
# two isolated builds byte-identical to each other and to the artifacts
git diff --check        # clean
git status --porcelain  # only zcode_docs/{tools,artifacts}/ZSB-K06 and
                        # zcode_docs/receipts/ZSB-K06.md
```

## Stop conditions

None triggered: no input hash mismatch, no duplicate key, no key-universe
or count drift, no near-miss join, no unaccounted record, no verbatim
preservation failure. 0 unmatched records exist in the frozen data — the
explicit-reason unmatched structure is still emitted and is exercised by
the negative near-miss gate. Remains: none for this task; the 445 ZSB-J05
paths outside the Go test topology scope are out of scope by contract.
