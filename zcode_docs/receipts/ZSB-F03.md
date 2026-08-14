# ZSB-F03 receipt — Go interface implementer-use dossier (pure join)

- Issue: #476 (ZSB-F03)
- Task ID: ZSB-F03
- Branch: `zcode/ZSB-F03-interface-implementer-dossier`
- Mailbox base: `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- Frozen source base for this batch: `147231777d3e84e2519df8f27f4166bd506cc8be`
- blocked_by: ZSB-C01 (accepted), ZSB-C02 (accepted)

> A committed file cannot embed its own commit SHA, so the reviewed delivery
> head and PR are recorded by the Batch Controller in the Issue
> `state=check-pending` line (per protocol: the GitHub Issue is the real-time
> authority). This receipt records only deterministic data.

## What was produced

A deterministic join of the two accepted upstream artifacts into an interface
implementer-use dossier — pure navigation facts, **no new source analysis**.
For every production interface declaration, every accepted value/pointer
satisfaction pair, and the exact production reference sites for the interface
and the satisfying named type. **No provider / implementer-of-record /
required-implementation classification is emitted anywhere**; `form`
(value/pointer), `test_only`, `kind`, method-set renderings (ZSB-C02) and
`how` tags + reference sites (ZSB-C01) are preserved verbatim.

## Inputs (frozen, read as git blobs AT the mailbox base)

| input | path (repo-relative) | SHA-256 |
|---|---|---|
| ZSB-C01 references | `zcode_docs/artifacts/ZSB-C01/references.json` | `58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162` |
| ZSB-C02 satisfaction matrix | `zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json` | `d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337` |

## Base/hash compatibility (provenance gate result)

| fact | ZSB-C01 | ZSB-C02 | F03 source base (recomputed) | compatible |
|---|---|---|---|---|
| declared `source_base_commit` | `7eb22808a8b23309b3a0672a36fb3e179f7bdccf` | `7eb22808a8b23309b3a0672a36fb3e179f7bdccf` | — | yes |
| scoped prod Go input hash | `400464d5…016e8` | `400464d5…016e8` | `400464d5…016e8` | yes |
| prod Go file count | 83 | 83 | 83 | yes |

The scoped hash was independently recomputed from git blobs at
`147231777…` with ZSB-C01's production selection (tracked `*.go`, excluding
`*_test.go`, `vendor/`, `zcode_docs/`, generated files — 0 found):
`400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` over 83
files. The Go source analyzed by both producers is byte-identical to the F03
frozen source base, so the join is valid. No stop condition was hit.

## Join key (never name-only)

Symbol key = exact (package import path, declared name) from ZSB-C02 endpoint
objects, resolved against ZSB-C01 records keyed
`(package_path, receiver="", name, kind="type")`. Reflexive interface pairs
resolve to one symbol. `TxRunner` is declared in two packages → two distinct
symbols. Declaration file/line recorded by both producers must agree for
every matched symbol (verified for all 45; the run stops on any
disagreement). A duplicate key under the join is an ambiguity that stops the
run. (C01's only duplicate declaration key — the blank identifier `_` var in
`internal/contracts/bundle` — is kind=var and never joined.)

## Reconciled totals

| fact | value |
|---|---|
| production interface declarations (dossiers) | **26** (`TxRunner` ×2 packages; 25 distinct names; 1 test-only interface symbol `testingT` additionally joined via pairs) |
| satisfaction pairs reconciled | **126** (all ZSB-C02 records, order preserved) |
| — by form | value **39** / pointer **87** (survives the join verbatim per pair) |
| — by context | production **63** (37 value / 26 pointer) / test-only **63** (2 value / 61 pointer) |
| joined symbols | **95** (interface 27, struct 66, basic 2) |
| symbol keys resolved to ZSB-C01 | **45 matched** / **50 unmatched** (all 50 flagged `test_only` by ZSB-C02, i.e. declared in `*_test.go` files; explicit `reason_code`, zero sites, never guessed) |
| pairs by endpoint resolution | 63 both matched / 62 interface-matched + type-unmatched / 1 both unmatched (`testingT` pair) |
| production reference sites joined | **293** total — 84 on the 26 interfaces + 209 on matched non-interface types; `how` tags: `type` 202, `selector` 91 (verbatim) |
| matched symbols with zero reference sites | 0 |

## Representative source-checks (dossier facts vs input artifacts)

- **Multi-satisfier** — `TxRunner` (`internal/controller/store/nodes`,
  repository.go:43): 13 pairs (2 value / 11 pointer) over 13 distinct types
  (1 production `Transactor` pointer-form, reflexive value-form self-pairs of
  both `TxRunner` declarations, 11 test-file runner fakes in pointer form);
  2 C01 sites preserved verbatim (`repository.go:51:5`, `repository.go:56:35`,
  both `how=type`). `nodeStateHandle` (`internal/node/install`): 15 pairs
  (1 value / 14 pointer). `Clock`: 5 pairs (3 value / 2 pointer) over 3
  distinct types — a type satisfying in both forms keeps two distinct pairs.
- **Zero-use** — no joined symbol that resolves to ZSB-C01 has zero reference
  sites (min 1: `fmtStringer`, 1 site). The zero-production-use class is the
  50 unmatched test-only endpoints, e.g. `testingT`
  (`internal/node/install/fakes_test.go:145`, the only test-only interface):
  `resolution=unmatched`, `reason_code=
  no_c01_production_declaration_record`, `reference_count=0` — exactly
  matching ZSB-C01, which indexes production declarations only. `fakeSSHConn`
  (`internal/controller/sshtransport/dial_test.go:374`, a test helper in a
  production package) is likewise unmatched with zero sites.

## Artifact

- `zcode_docs/artifacts/ZSB-F03/interfaces.json` — 404087 bytes,
  SHA-256 `f7bec316e8f6f4dd7fa3ba08cf826af082059b0ecf5999a549feb2e767c8d78e`
  (`meta` + `symbols[95]` + `interfaces[26]` + `satisfaction_pairs[126]`).
- `zcode_docs/artifacts/ZSB-F03/summary.json` — 31294 bytes,
  SHA-256 `22710549317bdcb8145593acd01f30407ef3b359d2888504b9dd5c11503ead57`
  (provenance + counts + 26 interface summaries + 50 unmatched symbols +
  verified facts).

Both parse with `jq -e .`; stable 2-space indent, LF endings, sorted
lists, repo-relative paths, no timestamps / absolute paths / host names /
environment-derived values. Python 3 stdlib only (`join.py`).

## Tool

`zcode_docs/tools/ZSB-F03/` — `join.py` (gated deterministic join),
`run.sh` (two independent clean clones at the mailbox base, join in each,
`cmp` byte-identity, copy artifacts, print hashes), `gate-test.sh`
(6 rejection cases), `README.md`.

### Provenance gate (before any output; failure exits nonzero, writes nothing)

1. `-source` is a git work tree; 2. `HEAD == -mailbox-base` exactly;
3. `git status --porcelain` empty; 4. both inputs exist as blobs at the
mailbox base; 5. both parse and declare the expected producer meta;
6. both declare the same `source_base_commit` and the same scoped
`prod_go_files_sha256` over 83 files; 7. that hash is independently
recomputed from blobs at `-source-base` and must match. The join additionally
stops unless the interface count is 26, the pair count is 126, every symbol
key is unambiguous, and ZSB-C02's record order equals its documented sort.

### Mismatch-rejection proof (all exit nonzero, no output written)

| case | result |
|---|---|
| wrong HEAD (checkout at source base) | exit 1; `HEAD 1472317… != declared mailbox base 3ec596f…` |
| missing input (base predates artifacts) | exit 1; `input …/ZSB-C01/references.json missing at mailbox base 2da78db…` |
| dirty tree at mailbox base | exit 1; `working tree … is not clean` |
| doctored C02 Go input hash | exit 1; `declared scoped Go input hashes differ: …400464d5… vs 0000…` |
| malformed (truncated) C01 JSON | exit 1; `… is malformed JSON` |
| missing required args | exit 2 (usage); no output |

## Determinism / two fresh runs

Two independent clean clones at the mailbox base produced byte-identical
output (`cmp` of both `interfaces.json` and `summary.json`: empty). A fresh
rerun on the final tree (post-commit) regenerated files with the identical
SHA-256s above; the worktree remained clean.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-F03/join.py`
- `zcode_docs/tools/ZSB-F03/run.sh`
- `zcode_docs/tools/ZSB-F03/gate-test.sh`
- `zcode_docs/tools/ZSB-F03/README.md`
- `zcode_docs/artifacts/ZSB-F03/interfaces.json`
- `zcode_docs/artifacts/ZSB-F03/summary.json`
- `zcode_docs/receipts/ZSB-F03.md`

`git diff --name-only` ⊆ allowlist; no TSV emitted (no ragged rows possible);
`git diff --check` clean. No product code, `main`, `docs/**`, `cmd/**`,
`internal/**`, `migrations/**`, `web/**`, `go.mod`/`go.sum`, `.github/**` or
other task directories touched. No GitHub labels/PRs/pushes/comments.

## Minimum proof

| check | result |
|---|---|
| C01/C02 declare same source base + Go input hash; recomputed at `1472317…` matches | true |
| 26 production interface declarations reconciled | true |
| all 126 satisfaction pairs reconciled (order, form, test_only, method sets verbatim) | true |
| every joined symbol key resolves to C01 or explicit unmatched | true (45/50) |
| value/pointer distinctions survive the join | true (39/87; per-pair `form` preserved) |
| representative zero-use + multi-satisfier source-checks | true (see above) |
| provenance gate rejects mismatch/missing/malformed, no output | true (6 cases) |
| two fresh runs byte-identical | true (`cmp` empty) |
| allowlist / `git diff --check` | true / clean |

## Stop condition

Complete: no blocker remains. No ambiguous symbol key, no name-only join, and
input bases/hashes compatible throughout.
