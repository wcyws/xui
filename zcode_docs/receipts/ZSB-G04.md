# ZSB-G04 receipt — Go test lifecycle navigation

- **Issue:** wcyws/xui #508 (ZSB-G04) — Go test lifecycle navigation
- **Task ID:** `ZSB-G04`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no GitHub writes)
- **Branch:** `wt/zcode/ZSB-G04-go-test-lifecycle-navigation`
- **Worktree:** `/work/zcode-wt/G04`
- **Mailbox base (worktree starting HEAD, PR target base):** `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Declared batch source base (recorded in artifacts):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** none

## Value

One deterministic **navigation bundle** (`tests.json`, `helpers.json`,
`unmatched.json`, `summary.json`) unifying the accepted Go test topology
with the accepted test resource-lifecycle facts, joined by **exact stable
identity only** (`(file, name)` + the identical declared `(line, column)`
of the same top-level function declaration — never name-only matching):

| bundle section | producer |
|---|---|
| all **418** entrypoints verbatim (408 test / 10 example / 0 benchmark / 0 fuzz), `run_fuzz_sites` children (132 typed `t.Run`, 87 dynamic + 45 literal names), `lifecycle` enclosure + verbatim sites | ZSB-E11 + ZSB-F09 |
| **145** helper enclosures verbatim with their 185 lifecycle sites, explicit `not_derivable_from_inputs` entrypoint attribution | ZSB-F09 |
| explicit unmatched/unknown records (361 / 145 / 185 / 5 / 87 / 1 / 2 / 0 — see counts) + gate-enforced-empty `join_failures` | both |
| counts + full per-artifact reconciliation + recomputed source-base compatibility evidence | both |

Every joined fact carries its producer artifact path + SHA-256 + declared
source base (per-record `provenance` objects; full pins in `meta.inputs`).
Pure join: **no Go compilation, no source re-analysis, no
leak/quality/coverage/completion conclusion added.**

## Frozen inputs (verified at mailbox base BEFORE any output)

| input | sha-256 (pinned, verified as blob of `ca797b8…`) |
|---|---|
| `zcode_docs/artifacts/ZSB-E11/test_topology.json` | `63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59` |
| `zcode_docs/artifacts/ZSB-F09/test_lifecycle.json` | `7d610de78ebb867eb8be58635b9f987b4d8eab0d93ec52473c3fd08387da8186` |

## Source-base / scoped-input compatibility (Issue stop condition) — COMPATIBLE

The two producers declare **distinct** source base commits (ZSB-E11
`772d0bb93401e62d52b9eaa272c89b810f413de6`, ZSB-F09
`147231777d3e84e2519df8f27f4166bd506cc8be`). The join is permitted because
compatibility is **recomputed, not trusted**: both enumerate the identical
70 tracked `*_test.go` inputs with identical per-file sha256 (E11
`meta.input_files` == F09 `test_files`), declare the identical aggregate
scoped hash, and `join.py` independently recomputes the scoped hash (the
producers' recipe: sha256 over `relpath\n<file-sha256>\n`) **from the
frozen git object store at every declared base and at the batch source
base**:

| base | recomputed test-Go hash (70 files) | result |
|---|---|---|
| `772d0bb…` (E11) | `5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5` | MATCH (== shared declared) |
| `1472317…` (F09) | `5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5` | MATCH (== shared declared) |
| `64499df…` (batch base) | `5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5` | MATCH |

`module_path`, `go_directive`, `test_go_file_count` (70) are identical
across both metas; F09-only scopes verified at its base: `go.mod`
`57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf`,
`go.sum` `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076`.
Cross-producer count anchor: E11 `entrypoint_counts.total` == F09
`test_entrypoint_function_count` == **418**. Also independently confirmed
with plain shell (`git ls-tree`/`git show` + `sha256sum`, no producer
code). The analyzed bases are separate commits (not ancestors of the
mailbox base, which carries the frozen artifacts themselves); any hash or
meta disagreement is a hard stop with no output (see mismatch proofs).

## Tool

`zcode_docs/tools/ZSB-G04/` — `run.sh <repo> <mailbox-commit> <out-dir>`
(gate: work tree; mailbox commit == frozen pin; clean tree when
`HEAD` == mailbox; both inputs extracted **from the pinned blobs** into a
private `mktemp -d` scratch with an EXIT trap and hash-checked), `join.py`
(python3 stdlib only; all meta-compatibility, identity and count gates;
writes only after every gate passes), `gate-test.sh` (mismatch-rejection
proofs), `README.md`. Inputs are always read from the pinned mailbox
blobs, so the tool re-runs byte-identically even after this task's commit
lands on top of the mailbox base. Proof runs execute from fresh
`git clone --no-local` clones in `/tmp` checked out clean at the mailbox
base (nothing registered in or written to the task worktree or the main
checkout).

```
./zcode_docs/tools/ZSB-G04/run.sh /tmp/g04-clone-b ca797b86661a501ec52a2206d69280186d3ec42c <out-dir>
./zcode_docs/tools/ZSB-G04/gate-test.sh /tmp/g04-clone-b ca797b86661a501ec52a2206d69280186d3ec42c
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-G04/join.py` | `2d8f2e5973e85f62db587f47f7100c73563824963082edc2b4058b0b976ad143` |
| `tools/ZSB-G04/run.sh` | `93e7715cda52597f015c768a49a07fa5a64a04b9ca30a102600b0608ad206f9a` |
| `tools/ZSB-G04/gate-test.sh` | `ce07046449376d3e90b61c3bf167699f10acca74373756fa928b6822e4f442a5` |
| `tools/ZSB-G04/README.md` | `f44651912016b9b5ad71606fb1b30a25f7545bf1675725ba3ae25b15f8faec7b` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-G04/tests.json` | 835064 | `aa2fc0ef63b4f64b46a2b7b0ed5c6dc323cb007930111198c08c00d5747eb2fc` |
| `artifacts/ZSB-G04/helpers.json` | 365786 | `eef96c3eeecc009b3b47af62fe3667c3a6f8ff94bb7aca9fe2cd10f052532a7a` |
| `artifacts/ZSB-G04/unmatched.json` | 337287 | `81985b9bda1ba55999945c85a5e381d565065f0a7a0e582a90cb885552ccd5e7` |
| `artifacts/ZSB-G04/summary.json` | 12090 | `b6e763547c1e471cc0d74faff841a97323319c01d38819f28be2f19f87d2c7c8` |

Identical stable `meta` in all four files (task id, batch source base
`64499df…`, mailbox base `ca797b8…`, both input hashes + declared bases,
full source-base compatibility evidence, join model); recursively sorted
keys, indent 2, trailing newline; no timestamps, host paths or environment
ordering.

## Counts (machine-enforced gates, all PASS)

| fact | count |
|---|---|
| E11 entrypoints reconciled (test / example / benchmark / fuzz) | **418** (408 / 10 / 0 / 0) |
| E11 run/fuzz children (Run / Fuzz; dynamic / literal names) | **132** (132 Run, 0 Fuzz; 87 dynamic + 45 literal) |
| E11 entrypoints with run/fuzz children | 91 |
| F09 lifecycle sites (resolved / dynamic_receiver / lookalike) | **276** (271 / 5 / 0) |
| F09 sites by method (Helper / TempDir / Cleanup / Setenv / Parallel) | 154 / 82 / 40 / 0 / 0 |
| F09 enclosures (test / helper) | **202** (57 / 145) |
| test enclosures matched to entrypoints **exactly** (`(file, name, line, column)`, kind=test both sides) | **57** (0 without match, 0 ambiguous, 0 helper collisions) |
| sites attributed to entrypoints / helpers only (partition of 276) | **91 + 185 = 276** |
| subtest-closure lifecycle sites (each in an entrypoint with ≥1 E11 run child) | 15 across 8 entrypoints |
| entrypoints with lifecycle enclosure / without | 57 / **361** |
| entrypoints with both run children and lifecycle sites | 11 |
| unmatched: entrypoints w/o lifecycle / helper enclosures / helper-enclosed sites | 361 / 145 / 185 |
| unknown preserved: dynamic-receiver sites / dynamic-name run sites | 5 / 87 |
| preserved not joined: non-testing Run calls / lookalike declarations / unresolved facts | 1 / 2 / 0 |
| join failures (gate-enforced empty) | **0** |

## Minimum proof — results (Issue #508)

- **All 418 E11 entrypoints reconciled with all 276 F09 lifecycle records**
  (independent second checker, not the tool): every entrypoint appears
  exactly once in `tests.json` with all E11 fields verbatim; every one of
  the 276 lifecycle sites appears exactly once across
  `tests.json`+`helpers.json` (multiset equality, including classifications
  271 resolved + 5 dynamic_receiver); every one of the 132 run/fuzz sites
  appears exactly once under its entrypoint with
  `run_fuzz_site_count == len(run_fuzz_sites)` — PASS.
- **Every lifecycle site maps exactly or remains unmatched:** 57 test
  enclosures join 57 entrypoints on the identical declared position; 91
  sites map to entrypoints; 185 helper-enclosed sites remain unmatched to
  any entrypoint as explicit records (the inputs publish no
  helper→entrypoint edge for lifecycle sites; E11
  `helper_enclosed_site_count = 0`); 0 join failures — PASS.
- **Parent/child counts agree:** E11 per-entrypoint run-children recomputed
  == declared for all 418 (sum 132); F09 per-enclosure and per-test-file
  `site_count`/`by_method`/classification counts recomputed == declared for
  all 202 enclosures and 70 files (sum 276); matched-enclosure site sum ==
  91 == sites attributed to entrypoints; partition 91 + 185 == 276; all 15
  `subtest_closure` sites sit in entrypoints E11 records with
  `run_fuzz_site_count ≥ 1` — PASS.
- **Run/fuzz classifications preserved:** benchmark/fuzz entrypoint counts
  (0/0), Run/Fuzz split (132/0), name kinds (87 dynamic + 45 literal, names
  never guessed) carried verbatim; the one non-testing `Run` call
  (`exec.Cmd.Run`, `cli_test.go:249`) preserved in
  `unmatched.json#preserved_not_joined`, never a subtest — PASS.
- **Representative dossier source-checked:** `TestRun_InitAndBootstrapJSONShareOneInitResultPrinter` (`cmd/xnode/cli_test.go:83:6`) — E11 child `t.Run` at `:85` (name_kind `dynamic`, `name_expr "command"`), F09 enclosure at `83:6` (TempDir 1), F09 site `t.TempDir()` at `:90:14` (`func_literal`, `subtest_closure: true`) — byte-equal to the producer records; `t.Helper()` sites of `internal/node/install/fakes_test.go` helper `newMemFS` (`:30:4`, `dynamic_receiver` on local `testingT`, runtime target unknown) preserved in `helpers.json` + `unmatched.json` — EXACT PASS.
- **Provenance gate + mismatch-rejection proofs (all exit nonzero, 0 output
  files, `gate-test.sh`):** wrong mailbox pin (batch source base
  `64499df…` != frozen pin `ca797b8…`); missing input blobs (mailbox
  commit predates the artifacts); tampered input (one flipped byte → hash
  mismatch `625bfcab…` != pin); non-worktree repo. The deeper
  meta/count/join gates (e.g. scoped-hash disagreement, positional join
  failure) are unreachable by construction for pinned inputs (a lying
  artifact cannot pass the pinned-hash gate) and are enforced on every run
  for all bases/keys.

## Determinism / byte-identical proof

| run | output sha-256 (`tests` / `helpers` / `unmatched` / `summary`) |
|---|---|
| proof run 1 (fresh `git clone --no-local` at `ca797b8…`) | `aa2fc0ef…eb2fc` / `eef96c3e…2532a7a` / `81985b9b…ccd5e7` / `b6e76354…87d2c7c8` |
| proof run 2 (second fresh clone, isolated scratch) | identical (`cmp` PASS on all four) |
| earlier trial run (third clone) | identical (`cmp` PASS on all four) |
| committed artifact | `aa2fc0ef…eb2fc` / `eef96c3e…2532a7a` / `81985b9b…ccd5e7` / `b6e76354…87d2c7c8` |

All scratch private (`mktemp -d` + EXIT trap); no fixed/global `/tmp`
paths in the tool; artifacts parse as JSON (`python3 -m json.tool`).

## Stop condition honored

Both artifacts' scoped test-Go inputs are provably identical (recomputed
at both declared bases and the batch base from the frozen object store);
every F09 test enclosure joins exactly one E11 entrypoint at the identical
declared position with zero collisions, so the join is by exact stable
identity everywhere — no blocker, no name-only matching, nothing fudged.
Had any gate failed, `join.py`/`run.sh` would exit nonzero and write
nothing (proven above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-G04/join.py
zcode_docs/tools/ZSB-G04/run.sh
zcode_docs/tools/ZSB-G04/gate-test.sh
zcode_docs/tools/ZSB-G04/README.md
zcode_docs/artifacts/ZSB-G04/tests.json
zcode_docs/artifacts/ZSB-G04/helpers.json
zcode_docs/artifacts/ZSB-G04/unmatched.json
zcode_docs/artifacts/ZSB-G04/summary.json
zcode_docs/receipts/ZSB-G04.md
```

`git diff --name-only ca797b8…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`), repo-root `go.mod`/`go.sum`, `.github/**`, or
another task directory touched. All clones/scratch external to the repo
(`/tmp`, removed after proof).

## Verification commands (re-runnable)

```sh
git clone --no-local <repo> /tmp/g04-clone && \
  git -C /tmp/g04-clone checkout --detach ca797b86661a501ec52a2206d69280186d3ec42c
zcode_docs/tools/ZSB-G04/run.sh /tmp/g04-clone \
  ca797b86661a501ec52a2206d69280186d3ec42c /tmp/g04-out
zcode_docs/tools/ZSB-G04/gate-test.sh /tmp/g04-clone \
  ca797b86661a501ec52a2206d69280186d3ec42c
for f in tests helpers unmatched summary; do
  cmp /tmp/g04-out/$f.json zcode_docs/artifacts/ZSB-G04/$f.json && echo "$f OK"
done
```
