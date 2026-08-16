# ZSB-K06 tools — Go test topology repository-path history navigation

Issue wcyws/xui #583. Deterministic pure-stdlib join (python3 only; no Go
toolchain, no network) navigating every ZSB-J03 test/helper neighborhood
and every producer-recorded production reference file to its ZSB-J05
repository path history record by exact repository-relative path
equality. Navigation facts only — no test quality, coverage, causality,
change-risk or completeness claim.

## Files

| file | role |
|---|---|
| `build.py` | the deterministic build; every gate runs BEFORE any output byte is written; on failure exit 1, no output |
| `run.sh` | clean build into `artifacts/ZSB-K06` + source-check + verify + gate-test |
| `gate-test.sh` | 14 negative/behavioral cases proving the gates fire on tampered inputs and that a near-miss path never joins |
| `source-check.sh` | frozen-source checks at `64499dfa` (existence, blob identity, sampled declared-name tokens) |
| `verify.py` | independent re-check of the committed artifacts (key universes, exact joins, verbatim records, accounting, canonical form, optional determinism rebuild) |

## Frozen pins

| pin | value |
|---|---|
| mailbox base | `eb03d87ab816e15115adffad8e271519542c1aab` |
| frozen source base | `64499dfa7abd49c73d9ecd6303c161071d4614cb` |
| `ZSB-J03/test_reference_neighborhoods.json` | `7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858` |
| `ZSB-J03/helper_reference_neighborhoods.json` | `32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80` |
| `ZSB-J05/path_history_lineage.json` | `be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a` |

Inputs are read as git blobs at the mailbox base (never from a mutable
working tree), SHA-256-verified before any use, and strict-parsed (any
duplicate JSON object key anywhere is a hard stop). When the checkout
sits at the mailbox base, the on-disk inputs must carry the pinned bytes
too.

## Join rule (exact identity only)

A ZSB-J03 record joins a ZSB-J05 path record iff the record's
repository-relative path string is BYTE-EQUAL to a `paths` key of the
frozen ZSB-J05 artifact:

1. **(a) test files** — each of the 418 test neighborhoods joins by its
   `entrypoint.file` (69 distinct `*_test.go` files);
2. **(b) helper files** — each of the 145 helper neighborhoods joins by
   its `helper.file` (46 distinct `*_test.go` files);
3. **(c) production reference files** — each of the 70 distinct
   production `declaration_file` paths recorded in the J03 producers'
   `production_references` joins by exact path.

No basename, prefix, case-folding, normalization or similarity join
exists in this task; a near-miss path (e.g. `cmd/xnode/CLI_test.go`,
`cmd/xnode/cli_test.gox`) never joins and lands in `unmatched.json` with
an explicit reason. Every J03 neighborhood (enclosure identity proof,
entrypoint/helper record, package identity, run/fuzz topology,
lifecycle facts, production references) and every attached ZSB-J05 path
record is preserved verbatim (canonical-dump equality is gated inside
the build and re-checked independently by `verify.py`).

## Build-time gates (all before any output; exit 1, no output)

1. repo is a git work tree; mailbox commit exists; all three input blobs
   present with pinned SHA-256; strict parse (duplicate object keys are
   a hard stop); dirty-worktree detection at HEAD == mailbox;
2. key universes rebuilt from each record's own fields and required to
   agree exactly with the inputs' own counts AND the frozen constants:
   418 test neighborhoods / 69 test files / 2848 test reference sites,
   145 helper neighborhoods / 46 helper files / 257 helper sites,
   70 distinct production declaration files (disjoint from the 70-file
   `*_test.go` scope), 585 J05 path keys (`counts.union_paths` == object
   size); per-record count agreement (`production_reference_count`,
   `run_fuzz_site_count`, lifecycle/helper-facts site counts); enclosure
   agreement (reference file/enclosing function/kind == entrypoint or
   helper record); `entrypoint_id == package_path.name`; clean
   repo-relative path sanity;
3. every J03-side path exists as a blob at the frozen source base
   `64499dfa`;
4. exact-partition accounting per category (joined + unmatched ==
   totals), output identity sets equal the frozen input universes (no
   silent drop, no duplicate attach), reference-site accounting (3105 =
   2848 test + 257 helper sites), verbatim preservation of every J03
   record and every attached J05 record;
5. output round-trip: every artifact strict-parses back to its exact
   serialization.

## Outputs

| artifact | content |
|---|---|
| `test_path_history.json` | 418 test neighborhoods: frozen J03 record verbatim + exact-path joined ZSB-J05 path history record |
| `helper_path_history.json` | 145 helper neighborhoods: same |
| `referenced_production_paths.json` | 70 distinct production declaration files: joined ZSB-J05 record + navigation attribution (verbatim declarations, per-source site counts, referencing entrypoint ids and helper identities) |
| `unmatched.json` | any neighborhood or production path with no byte-equal ZSB-J05 key, each with an explicit reason and frozen producer evidence (0 records in the frozen data; structure proven by the gate-test near-miss case) |
| `summary.json` | counts per category joined vs unmatched, input hashes, gate ledger |

Accounting: test 418 = 418 joined + 0 unmatched; helper 145 = 145 + 0;
production paths 70 = 70 + 0; reference sites 3105 = 3105 on joined
paths + 0 on unmatched; 140 of the 585 ZSB-J05 paths are joined by this
task (70 test scope + 70 production, disjoint).

## Usage

```
./run.sh                                   # clean build + source-check + verify + gate-test
./gate-test.sh                             # 14 cases, all must PASS
./source-check.sh                          # frozen-source checks at 64499dfa
python3 verify.py --repo <repo> --mailbox <commit> --artifacts <dir> --rebuild
python3 build.py --repo <repo> --mailbox <commit> --out-dir <dir>
```

`--override PATH=FILE` / `--repin PATH=SHA256` overrides exist for the
negative harness ONLY and are never used for real output.
