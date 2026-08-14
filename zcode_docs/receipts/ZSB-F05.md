# ZSB-F05 receipt — Go constant + resolved-use index

- **Issue:** wcyws/xui #478 (ZSB-F05) — Go constant and resolved-use index
- **Task ID:** `ZSB-F05`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-F05-go-constant-resolved-use`
- **Worktree:** `/work/zcode-wt/F05`
- **Mailbox base (worktree HEAD before commit):** `3ec596f13d83687e4157691b767dabb9d5fd3dee` (= `origin/zcode/docs-mirror`)
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none

## Value

An index of XUI-owned **production** Go **constant declarations** (package-level
and function-local) with exact values, types, const-block/iota positions and
**every resolved production use site**, plus a separate unresolved/dynamic
report for constant-object uses that do not resolve to a production declaration
(external constants, universe `true`/`false`/`iota`). Pure navigation facts —
no public-contract, readiness, ownership, provider, schema/migration, security,
compliance, coverage, priority or dead-code inference. All resolution is by
**go/types object identity** (`Info.Defs`, `Info.Uses`, pointer match against
the universe iota/true/false constants), never text/name matching.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base (PR target / worktree HEAD) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` (153 tracked `*.go` − 70 `*_test.go` − 0 `zcode_docs/*.go`) |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| go.mod / go.sum sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` / `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count | `26` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted); it was
recomputed independently with `git ls-tree` + `git show` + `sha256sum` and
matches the generator's value exactly. The full input list (83 production
files + `go.mod` + `go.sum`, each with its sha256, 85 entries) is recorded in
`summary.json#meta.inputs`. Excluded: `*_test.go`, `vendor/` (none present),
generated files (`// Code generated … DO NOT EDIT.` header, 0 found), sidecar
`zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-F05/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-F05`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`) plus `independent_check/main.go` (stdlib-only second pass, same
module). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. All Go caches are kept OUTSIDE the
repository (temp dir, or `$ZSB_F05_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <mailbox-base-commit> <out-dir>
```

`run.sh` downloads module deps once, runs the generator offline
(`GOPROXY=off`, `-mod=readonly`), then runs the independent reconciliation
check (must pass, else non-zero exit).

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F05/main.go` | `1594b0c6bd42422751861b3ff1078c6823f7649f312bacc14c9e289ae7a703de` |
| `tools/ZSB-F05/independent_check/main.go` | `36d796bd8e4dd05b4d04051be09eab928d35ccf841754d0f43178de0f216f08c` |
| `tools/ZSB-F05/go.mod` | `d4f80b0ce4cf361c814d7c5c2efc6c9ae603b9b1ccc4541d1fb6c745930c5c40` |
| `tools/ZSB-F05/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-F05/README.md` | `caa0b15ef54d49369533716ba9ecb7bd21f8448f7c8c3318b8d8b4e45a70b92c` |
| `tools/ZSB-F05/run.sh` | `fb383907e38e39c7655124471dd2bda1af722093325c8467a2266dbfd4011138` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F05/constants.json` | 391444 | `3365bea69a51b38561cbb1717c1f2fbff5bce043fa4f511746d4b9b3c1fb6071` |
| `artifacts/ZSB-F05/constants.tsv` | 58958 | `69dd615a62d4790d4bd887b4865c8275226ad3bbe8aac832714b3f977c6024a6` |
| `artifacts/ZSB-F05/unresolved_dynamic.json` | 95665 | `6105022d96e03c086c39bc4e64e03f1b67d2a0405fb8dc7de4f9f4509f4db66f` |
| `artifacts/ZSB-F05/summary.json` | 19077 | `fed9be3b51c224682d2f0ed6a0b546bc70db315bfbaf930d6c2506690e96b645` |

Each artifact carries a `provenance` block (task_id, source_base_commit,
**mailbox_base_commit**, module_path, go_directive, generator,
prod_go_file_count, prod_go_files_sha256, package_count) so it is
independently verifiable; `summary.json` carries the canonical `meta` (full
input list + models) + reconciled `counts`.

**Shapes:**
- `constants.json` — `constants[]`, each `{package_path, name, file, line,
  column, scope (package_level|local + enclosing_function), block {kind
  group|single, file, line, spec_index, spec_count}, iota_value (== spec_index),
  uses_iota, typed, type, basic_kind, value_kind, value_exact, expr_kind
  (literal|computed|implicit_repeat), expr_text, use_count, uses[]}`; each use
  is `{file, line, column, context (func|const_init|var_init|type_expr|other),
  function}`.
- `constants.tsv` — flat one-row-per-constant table (header + 227 rows, 20
  columns, same ordering; tabs/newlines in free-text fields escaped).
- `unresolved_dynamic.json` — `items[]`, each `{site, category
  (external|universe), name_text, const_pkg?, const_name}`.
- `summary.json` — `meta` + `counts`.

## Reconciled counts

```
declaration_count          = 227   (package_level 219, local 8)
const_block_count          = 83    (group 54, single 29; iota blocks 1)
typed / untyped            = 110 / 117   (value kinds: Int 15, String 212)
expr_kind                  = literal 221, computed 4, implicit_repeat 2
iota_using_declarations    = 1     (unvisited; visiting/visited implicit_repeat)
resolved_use_site_count    = 433   (func 410, var_init 22, const_init 1,
                                    type_expr 0, other 0)
used / unused constants    = 210 / 17
unresolved constant-object uses = 166 (external 91, universe 75:
                                    true 38, false 36, iota 1)
total_const_object_use_count    = 599 = 433 + 91 + 75
```

Every production `Ident` whose `types.Info.Uses` entry is a `*types.Const` is
classified exactly once (resolved / external / universe); the identity above is
emitted in `summary.json#counts`.

## Independent reconciliation (minimum proof)

**1. Independent AST declaration/block counts** —
`independent_check` (go/parser only, no go/packages, no go/types) re-counts
from the same frozen checkout: 83 const blocks (54 grouped, 29 single), 227
value specs, 227 names (0 blank), 1 iota block — all equal to the artifact
counts (`declaration_count_match: true`, `block_count_match: true`), and the
exact declaration position set `file:line:col:name` is set-identical to
`constants.json` (`position_set_match: true`).

**2. go/constant value reconcile** — the same check re-computes constant values
from the parsed AST with its own go/constant mini-evaluator (literals,
identifier references incl. lazy cross-file package-level resolution, iota =
spec index with correct implicit-repeat re-evaluation, unary/binary/shift
operators, basic-type conversions): **225/227 evaluated, 225 match, 0
mismatches**; the 2 remaining are explicit skips, never guessed
(`stateDBBusyTimeout = 5 * time.Second` — external `time.Second`;
`stateDBBusyTimeoutMS = int64(stateDBBusyTimeout / time.Millisecond)` —
depends on the former). Representative hand spot-checks (source line vs
emitted `value_exact`):

- `internal/controller/httpapi/common/decode.go:14` `const MaxJSONBody int64 = 1 << 20` → `1048576` (computed, typed int64)
- `internal/node/install/agent_install.go:108` `const mode0755 os.FileMode = 0o755` → `493` (literal, typed os.FileMode)
- `internal/contracts/bundle/bundle.go:15` `const SchemaVersionV1 = "bundle.xui/v1"` → `"bundle.xui/v1"` (literal, untyped string)

**3. Representative iota / typed-string / cross-file use sites** (file:line
shown verbatim from the frozen checkout):

- **iota block** — `internal/xraymodel/ir/validate.go:290-293`
  `const ( unvisited = uint8(iota); visiting; visited )` inside
  `detectDependencyCycles` (declared @ `validate.go:264`): emitted
  `spec_index/iota_value` 0/1/2, values `0/1/2`, `uses_iota` true only for
  `unvisited`, `expr_kind` computed (`uint8(iota)`) then implicit_repeat ×2.
  Emitted use sites verified against source: `visiting` @ `:300` (`state[id] = visiting`)
  and `:306` (`case visiting:`), `visited` @ `:316` (`state[id] = visited`),
  `unvisited` @ `:319` (`if state[id] == unvisited {`) — all context `func`
  with the enclosing function ref.
- **typed string** — `KindXrayConfig` declared @
  `internal/contracts/bundle/bundle.go:47` (`KindXrayConfig Kind = "xray-config"`,
  typed `bundle.Kind`, value `"xray-config"`); use @ `bundle.go:199:17`
  (`if c := b.find(KindXrayConfig); c != nil {`).
- **cross-file use** — `SchemaVersionV1` declared @
  `internal/contracts/bundle/bundle.go:15`; use @
  `internal/node/deploy/bundle_target.go:110:38`
  (`if manifest.SchemaVersion != bundle.SchemaVersionV1 {`) — cross-PACKAGE
  object identity within one load.
- **var_init context** — `CodeInternal` declared @
  `internal/contracts/errors/errors.go:30`, used @ `errors.go:55:35`
  (`ErrInternal = &DomainError{Code: CodeInternal, …}`, package-level var initializer).
- **external (unresolved/dynamic)** — `time.Second` @
  `internal/node/state/core/state.go:27:34` (`Second` selector name) inside
  the const initializer `stateDBBusyTimeout = 5 * time.Second`, context
  `const_init`, category `external`, `name_text` `time.Second` — recorded
  separately, never resolved.

**4. All production packages type-check** — the generator stops non-zero on any
XUI package error / unloaded package / analyzed-file ≠ input-file-set mismatch;
all 26 packages loaded cleanly (0 errors) and the analyzed file set equals the
83-file input set exactly.

**5. Provenance gate + mismatch-rejection proof** — the generator takes
`-source`, mandatory `-source-commit`, mandatory `-mailbox-base` and before any
analysis verifies (1) `git -C <source> rev-parse --is-inside-work-tree` ==
`true`; (2) `git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified (binary run with populated offline cache):

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit deadbeef…` on checkout at `1472317…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| not a work tree | `-source /tmp/<non-git-dir>` | exit 1, `not a git repository`, **no artifact** |
| dirty tree | detached worktree at `1472317…` + untracked file | exit 1, `working tree not clean`, **no artifact** |
| clean | `-source /tmp/f05-src -source-commit 1472317…` | success, artifacts produced |

The committed artifacts were produced on the clean detached checkout
`/tmp/f05-src` whose HEAD exactly equals the source base; the mailbox-base
worktree `/work/zcode-wt/F05` was never analyzed.

**6. Allowlist / parse / hash checks** —
`git diff --name-only 3ec596f13d83687e4157691b767dabb9d5fd3dee` ⊆
`zcode_docs/tools/ZSB-F05/**`, `zcode_docs/artifacts/ZSB-F05/**`,
`zcode_docs/receipts/ZSB-F05.md`; `git diff --check` clean; all three JSON
artifacts parse (`jq -e .`); `constants.tsv` is 228 lines × 20 columns
(1 header + 227 records, every row same column count); artifact sha256s above.

## Determinism / byte-identical proof

Three fresh `run.sh` executions (generator + independent check, offline
`GOPROXY=off` `-mod=readonly`, shared populated `$ZSB_F05_CACHE_DIR`):

| comparison | result |
|---|---|
| fresh run A vs fresh run B | all 4 artifacts byte-identical (`cmp` clean) |
| fresh run C vs committed artifacts | all 4 byte-identical (`cmp` clean) |

All sorting is explicit (declarations by package_path/file/line/column/name;
uses and unresolved items by file/line/column then category/name); JSON is
fixed (indent 2, trailing newline); repo-relative paths only; no timestamps,
host paths, or map iteration order in any artifact.

## Stop conditions honored

All 26 production packages loaded and type-checked cleanly; every constant use
resolved via `types.Info.Uses` object identity — no text/name matching was
needed anywhere (iota detection itself is object identity against
`types.Universe.Lookup("iota")`). Had any package failed to type-check, any
file been missing, or any fact required text matching, the generator would
have stopped and written no artifact. `go vet ./...` and `gofmt` on the
generator + independent check: clean.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F05/main.go
zcode_docs/tools/ZSB-F05/independent_check/main.go
zcode_docs/tools/ZSB-F05/go.mod
zcode_docs/tools/ZSB-F05/go.sum
zcode_docs/tools/ZSB-F05/README.md
zcode_docs/tools/ZSB-F05/run.sh
zcode_docs/artifacts/ZSB-F05/constants.json
zcode_docs/artifacts/ZSB-F05/constants.tsv
zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json
zcode_docs/artifacts/ZSB-F05/summary.json
zcode_docs/receipts/ZSB-F05.md
```

No `main`, `docs/**`, `.github/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, `go.mod`, `go.sum`), another task directory, or any
other path touched.

## Verification commands (re-runnable)

```
./zcode_docs/tools/ZSB-F05/run.sh /tmp/f05-src 147231777d3e84e2519df8f27f4166bd506cc8be 3ec596f13d83687e4157691b767dabb9d5fd3dee /tmp/f05-verify
jq -e . zcode_docs/artifacts/ZSB-F05/constants.json        # parses
jq -e . zcode_docs/artifacts/ZSB-F05/summary.json          # parses
cmp /tmp/f05-verify/constants.json zcode_docs/artifacts/ZSB-F05/constants.json   # byte-identical
git -C /work/zcode-wt/F05 diff --check 3ec596f13d83687e4157691b767dabb9d5fd3dee  # clean
git -C /work/zcode-wt/F05 diff --name-only 3ec596f13d83687e4157691b767dabb9d5fd3dee  # allowlist only
sha256sum zcode_docs/artifacts/ZSB-F05/summary.json        # fed9be3b…
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage, priority or
dead-code conclusion. No labels changed, no PR opened/merged, no `gh`. No
product dependencies added (generator uses only `golang.org/x/tools`, isolated
in its own `module zcode_docs/tools/ZSB-F05`; `independent_check` is stdlib-only).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
