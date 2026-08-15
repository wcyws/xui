# ZSB-H06 receipt — Go test-to-callable navigation (exact identity join)

- **Issue:** wcyws/xui #530 (ZSB-H06) — Go test-to-callable navigation
- **Task ID:** `ZSB-H06`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H06-test-to-callable`
- **Worktree:** `/work/zcode-wt/ZSB-H06`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-G04 tests.json/helpers.json and ZSB-G01
  declarations.json (all three present and hash-frozen at the mailbox base;
  nothing else consumed — no other H task, no G08, no live output)

## Value

One disposable offline navigation bundle linking every emitted Go test
entrypoint and helper call position of the accepted ZSB-G04 bundle to the
exact production declaration identities of the accepted ZSB-G01 lookup,
plus package-scope navigation counts (per-package declaration counts and
the ZSB-F13 test-reference aggregates preserved via ZSB-G01). Pure
mechanical join of frozen producer facts (python3 stdlib only, no Go
compilation, no network) — no coverage, adequacy, quality, ownership or
architecture conclusion is drawn.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-G04 | `zcode_docs/artifacts/ZSB-G04/tests.json` | `aa2fc0ef63b4f64b46a2b7b0ed5c6dc323cb007930111198c08c00d5747eb2fc` |
| ZSB-G04 | `zcode_docs/artifacts/ZSB-G04/helpers.json` | `eef96c3eeecc009b3b47af62fe3667c3a6f8ff94bb7aca9fe2cd10f052532a7a` |
| ZSB-G01 | `zcode_docs/artifacts/ZSB-G01/declarations.json` | `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2` |

Cross-base fact (Issue #530, recomputed by the tool, not trusted): the
earlier F source base `147231777d3e84e2519df8f27f4166bd506cc8be` (ZSB-F09
via G04) is an ancestor of `64499df…` and their diff touches **no `.go`
file and no `web` path** (only 3 `docs/*.md` files). The scoped `*_test.go`
hash (70 files, recipe `relpath\n<file-sha256>\n`) is byte-identical at
every declared producer base (`772d0bb` E11, `1472317` F09) and at the
frozen source base `64499df`, so every test-side position is
source-checkable at `64499df`.

## Fixed rules (mechanical; no name-only joins)

- Exact identity join: a test-side record links a ZSB-G01 declaration ONLY
  on `(file, line, column, name)` — the recorded declared-name position
  for entrypoints/helpers; the recorded call position plus invoked method
  name for call positions. Name-only, package-only or similarity joins are
  never performed (e.g. the production method
  `internal/node/install ExecRunner.Run` name-collides with 5 `t.Run`
  subtest calls in that package's internal tests and stays unjoined).
- Frozen-input outcome: **0 exact-identity links** — all 563 declared
  test-side records (418 entrypoints + 145 helpers) and all 408 call
  positions (132 run/fuzz + 91 test lifecycle + 185 helper lifecycle) sit
  in `*_test.go` files, while the ZSB-G01 lookup keys production
  declarations (its single `*_test.go` record, the `testingT` interface,
  collides with no test-side name). Every record is preserved verbatim
  with an explicit `declaration_link` section (`test_only_…` status);
  nothing dropped, nothing guessed.
- Reverse join: all 836 declaration identities looked up in the test-side
  identity set; forward/reverse partitions both universes exactly.
- Package-scope navigation (clearly separated from the identity join):
  production package under test per record (internal → package_path;
  external → trailing `_test` stripped; helper → the uniform gate-enforced
  `package_under_test` of its lifecycle sites), resolved against ZSB-G01
  declaration package_paths with per-package counts and the ZSB-F13
  `test_reference_count` aggregates — count-level facts only (ZSB-F13
  publishes no per-test edges), never identity links, no coverage meaning.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H06/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts (all four parse; every `meta` records task ID `ZSB-H06`,
  source base `64499df…`, mailbox base `bb32a11…` and all three input
  paths + sha256 pins):
  - `zcode_docs/artifacts/ZSB-H06/tests.json`
    sha256 `3632805073da9f55fb4b69f98f278964209d2940cfa184b3aeb223b7b868df37`
  - `zcode_docs/artifacts/ZSB-H06/helpers.json`
    sha256 `b5b2b29b6af5317fac76570436333ac14b4198e9f71e6987163db86ae744e798`
  - `zcode_docs/artifacts/ZSB-H06/unmatched.json`
    sha256 `1d951e9ae2fb3289e4bd490ee49327dddd308ff2f3b40ea5764422028668d732`
  - `zcode_docs/artifacts/ZSB-H06/summary.json`
    sha256 `f75836ad072d80698f67690c44bb2e83e4052d5431b065703cc245ad97ed6a3a`

## Result facts (joined from the frozen inputs)

- test-side records reconciled: **971 / 971** — 418 entrypoints
  (408 test + 10 example; 258 internal / 160 external test packages), 145
  helpers, 132 typed run/fuzz subtest sites, 91 test lifecycle sites, 185
  helper lifecycle call positions
- forward exact-identity links: **0** (all 971 preserved verbatim as
  test-only with identity evidence; `join_failures` gate-enforced empty)
- reverse: **836 / 836** declarations without a test-side identity
  counterpart (0 matched); forward total == reverse matched == 0
- package resolution: **24** distinct production packages under test
  (**32** derivations; one package may be under test from both an internal
  and an external test package), all 24 resolve in the declarations lookup
- ZSB-F13 navigation facts preserved (count-level, via ZSB-G01):
  **379 / 836** declarations with `test_reference_count > 0`, **3259**
  total test references — recorded as counts only, never identity links
- preserved verbatim from G04: producer classifications, `helper_model`
  anchors (E11 helper_function_count 351, top_level_function_count 769),
  statuses (`no_lifecycle_sites` ×361, `not_derivable_from_inputs` ×145),
  unknown-runtime facts (5 dynamic-receiver sites, 87 dynamic subtest
  names); the 1 non-testing `Run` call and 2 lookalike declarations are
  NOT re-emitted (derivable only from G04's unmatched.json, which is not a
  frozen input of this task — never guessed)

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H06/source-check.sh` fetches each referenced file
once from the `64499df` git blobs and verifies **1807 positions across 144
files with 0 failures**: 418 entrypoint declared-name positions, 132
subtest run/fuzz call positions (selector must end `.Run`/`.Fuzz`), 91
test lifecycle method-token positions, 145 helper declared-name positions,
185 helper call positions, and all 836 reverse declaration declared-name
positions; every unmatched/unknown record position (418 test-only
entrypoints, 145 test-only helpers, 408 test-only call positions, 5
dynamic-receiver sites, 87 dynamic-name run sites) is re-verified inside
those classes. Representative rows (from the script output):

| class | record (abridged) | position | source line at `64499df` |
|---|---|---|---|
| table-test entrypoint | `cmd/xnode.TestRun_InitAndBootstrap…` | `cmd/xnode/cli_test.go:83:6` | `func TestRun_InitAndBootstrapJSONShareOneInitResultPrinter(t *testing.T) {` |
| subtest site (literal) | `app_test.TestRunControllerMigrations…` | `internal/controller/app/migrations_test.go:113:2` | `t.Run("nil context preserves invalid error and does not write", …` |
| subtest site (dynamic) | `cmd/xnode.TestRun_InitAndBootstrap…` | `cmd/xnode/cli_test.go:85:3` | `t.Run(command, func(t *testing.T) {` |
| external example | `result_test.ExampleResult_success` | `internal/contracts/result/example_test.go:25:6` | `func ExampleResult_success() {` |
| helper | `cmd/xnode::runRealCLI` | `cmd/xnode/cli_test.go:243:6` | `func runRealCLI(t *testing.T, binary string, args ...string) …` |
| helper call position | `runRealCLI .Helper` | `cmd/xnode/cli_test.go:244:4` | `t.Helper()` |
| dynamic-receiver unmatched site | `newMemFS .Helper` | `internal/node/install/fakes_test.go:30:4` | `t.Helper()` |
| name-colliding-but-unjoined method | `install\|ExecRunner\|Run\|method` | `internal/node/install/runner.go:25:19` | `func (ExecRunner) Run(name string, args ...string) error {` |
| only `*_test.go` declaration | `install\|\|testingT\|interface` | `internal/node/install/fakes_test.go:145:6` | `type testingT interface {` |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| wrong mailbox pin | join.py invoked with `64499df` as mailbox | exit 1, `GATE FAIL: mailbox commit … != frozen pin bb32a11…`, no output |
| missing input blobs | run.sh with mailbox `64499df` (predates artifacts) | exit 1, `GATE FAIL: input missing …`, no output |
| tampered input hash | one byte flipped in extracted `tests.json` | exit 1, `GATE FAIL: input hash mismatch …`, no output |
| not a work tree | run.sh against a non-git dir | exit 1, `GATE FAIL: … is not a git work tree`, no output |
| tampered on-disk input at mailbox HEAD | throwaway clone detached at `bb32a11`, `helpers.json` byte-modified | exit 1, `GATE FAIL: working-tree input … hashes to 945fa6fe…, pinned eef96c3e…`, no output |

All clones/scratch dirs are task-private `mktemp -d` with EXIT-trap
cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | result |
|---|---|
| fresh isolated run A (`mktemp -d`) | sha256s: tests `36328050…`, helpers `b5b2b29b…`, unmatched `1d951e9a…`, summary `f75836ad…` |
| fresh isolated run B (after A) | `cmp` PASS vs run A for all four files |
| committed artifacts | `cmp` PASS vs run A for all four files |

## Stop condition honored

All three frozen inputs were present, parsed, and hash-identical to the
pins on disk and as `bb32a11` blobs; the identity model is stable and
joinable on both sides (no ambiguous declaration identities, no
package-derivation disagreements, forward/reverse partitions exact), so no
blocker was hit and every artifact was written. Had any gate failed,
`join.py` exits 1 and writes nothing (proven by the five negative tests).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H06/README.md
zcode_docs/tools/ZSB-H06/gate-test.sh
zcode_docs/tools/ZSB-H06/join.py
zcode_docs/tools/ZSB-H06/run.sh
zcode_docs/tools/ZSB-H06/source-check.sh
zcode_docs/artifacts/ZSB-H06/tests.json
zcode_docs/artifacts/ZSB-H06/helpers.json
zcode_docs/artifacts/ZSB-H06/unmatched.json
zcode_docs/artifacts/ZSB-H06/summary.json
zcode_docs/receipts/ZSB-H06.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code, `.github/**`, another task
directory, or Codex HOME touched. No product dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H06/tests.json     > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H06/helpers.json   > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H06/unmatched.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H06/summary.json   > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H06/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H06/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H06/gate-test.sh      # 5 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H06/source-check.sh   # 1807/1807 positions verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the bundle states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.
