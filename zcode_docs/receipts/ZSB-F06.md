# ZSB-F06 receipt — Go callable signature catalog

- **Issue:** wcyws/xui #479 (ZSB-F06) — Go callable signature catalog
- **Task ID:** `ZSB-F06`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh`)
- **Branch:** `zcode/ZSB-F06-go-callable-signature-catalog`
- **Worktree:** `/work/zcode-wt/F06`
- **Mailbox base (worktree HEAD before commit):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Read-only frozen SOURCE base (analyzed):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none

## Value

Complete catalog of every XUI-owned **production** Go callable signature —
exported AND unexported — each with canonical key, package, repo-relative
path/line/column, exported flag, receiver value/pointer form, type parameters,
ordered parameters/results (including unnamed fields), variadic flag, and a
full stable signature string. Built with `golang.org/x/tools/go/packages` +
`go/types` object identity (`Info.Defs`), never text/name matching. Pure
signature facts — no call-graph, reachability, ownership, architecture or
priority inference.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `147231777d3e84e2519df8f27f4166bd506cc8be` |
| mailbox base (PR target / worktree HEAD) | `3ec596f13d83687e4157691b767dabb9d5fd3dee` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` (153 git-tracked `*.go` − 70 `*_test.go`) |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| input file list | 85 files (83 production `*.go` + `go.mod` + `go.sum`), each with sha256, in `summary.json#meta.inputs` |
| package_count | `26` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted). It was
recomputed INDEPENDENTLY with shell + `git show <commit>:<path>` + `sha256sum`
and matches the generator's value exactly. Per-file input hashes were
spot-checked independently (`go.mod`, `go.sum`, `internal/contracts/result/result.go`,
`cmd/xnode/bootstrap.go`) — all match `summary.json#meta.inputs`. Inputs:
git-tracked production `*.go`, `go.mod`, `go.sum` at the source base;
excluded `*_test.go`, `vendor/` (none present), generated files
(`// Code generated … DO NOT EDIT.` header, 0 found), sidecar `zcode_docs/**`,
and blank `func _` declarations (0 found).

## Tool

`zcode_docs/tools/ZSB-F06/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-F06`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. All Go caches are kept OUTSIDE
the repository (temp dir, or `$ZSB_F06_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out-dir> [--ast-reconcile]
```

`--ast-reconcile` additionally runs the second, independent pass
(`-mode astcount`): a pure `go/parser` FuncDecl count (no go/types, no shared
enumeration code) reconciled per-file and in total against the emitted
`callables.json` rows; mismatch exits nonzero.

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F06/main.go` | `006c17eb1b2cc5ad2aa15b025bf34b10db97c4c43af711ab8cc1e732473f4838` |
| `tools/ZSB-F06/go.mod` | `05aadc14adbe08328a84b2226b7dc334479287f67fc91d4ee93a4f96e749259e` |
| `tools/ZSB-F06/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-F06/README.md` | `a942015b144ef71a0cfd2c0d2c5c351d1d2a5e66e110f83a7bf7ee6600763652` |
| `tools/ZSB-F06/run.sh` | `2d09689391e8183dc8b548eb46ebe89c445e34aa5c52d57aa17d72e7817179a0` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F06/callables.json` | 414212 | `50065f406e4cfbe835235bf34b4aab717bb95d86cc0655348c4eb64d1f11ffd0` |
| `artifacts/ZSB-F06/callables.tsv` | 136162 | `618896032229da0c6a11258d44e80ae6961c167c4510ddde41a48c9b4ad2b1eb` |
| `artifacts/ZSB-F06/summary.json` | 18861 | `c2fb85368abb03c54e316d0ea5c408169fd6f4a1fd411a880ed378fb6640a194` |

Each artifact carries a `provenance` block (task_id, source_base_commit,
module_path, go_directive, generator, prod_go_file_count, prod_go_files_sha256,
package_count) so it is independently verifiable; `summary.json` carries the
canonical `meta` (full models + 85-file input list with per-file sha256) +
reconciled `counts`.

**Shapes:**
- `callables.json` — `provenance`, `meta_ref`, `callable_count`, sorted
  `callables[]` (sorted by canonical key, then file/line/column). Each record:
  `key`, `package_path`, `receiver` (base name, pointer/type-arg syntax
  stripped — the E01/C01 convention), `name`, `kind` (`func`|`method`),
  `file`/`line`/`column` (position of the name identifier), `exported`,
  `receiver_form` (`none`|`value`|`pointer`), `receiver_name` ("" when
  unnamed), `receiver_type` (full go/types receiver type string, "" for
  funcs), `receiver_type_params` (receiver type-parameter names), `type_params`
  (own, ordered, with constraints), `params`/`results` (ordered; `name` ""
  = unnamed; last param rendered `...T` when variadic), `variadic`,
  `signature`.
- `callables.tsv` — one row per callable (same order), columns
  `key, package_path, receiver, name, kind, receiver_form, exported, file,
  line, column, variadic, type_param_count, param_count, result_count,
  signature` (423 lines = header + 422 rows, all 15 columns).
- `summary.json` — `meta` + `counts`.

**Canonical key** (single string, exact-join with the mailbox declaration
model of ZSB-E01/ZSB-C01 `package_path + receiver + name + kind`):

```
func:                  github.com/wcyws/xui/internal/contracts/result.Err
value-receiver method: github.com/wcyws/xui/internal/contracts/result.(Result).Get
pointer-receiver:      github.com/wcyws/xui/internal/controller/store/core.(*HealthChecker).Health
```

i.e. `package.Symbol` / `(T).Method` / `(*T).Method`, receiver base name with
pointer and type-argument syntax stripped (generic receiver `Result[T]` →
`(Result)`), matching the E01/C01 `receiver` field which is also emitted flat
on every record. **Join proof:** of the 365 distinct declaration refs in the
accepted `ZSB-E01/caller_to_callee.json` (callers + callees), 363 are real
declarations and ALL 363 exist in F06 with the identical
`(package_path, receiver, name, kind)` quadruple; the 2 leftovers are E01's
documented synthetic `<package-init>` callers (kind `init`, explicitly not
declarations). 59 F06 callables never appear in an E01 resolved edge —
expected (unreferenced-by-resolved-calls is not absence).

**Signature string:** rendered from the go/types `*types.Signature`:
`func [recv] Name[TypeParams](params) results`; every named type qualified by
its FULL package path; variadic last param `...T`; receiver name omitted when
absent/blank; single unnamed result unparenthesized; unnamed params/results
rendered as the bare type. The structured fields carry the same facts without
parsing the string.

## Reconciled counts

```
callable_count       = 422   (function 305, method 117)
receiver forms       = {pointer 73, value 44}
exported             = 173   unexported = 249
variadic             = 14
generic              = 17    (10 funcs with own type params, 7 methods on generic receivers)
unnamed params       = 0     unnamed results = 458
total params         = 646   total results   = 463  (sum of TSV param/result columns)
blank 'func _' excl. = 0
unresolved_receivers = []    (explicit empty; non-empty would be a hard stop)
duplicate_keys       = []    (explicit empty; non-empty would be a hard stop)
```

Reconciliations (all fresh on the final tree):

1. **Independent AST count (second pass, pure `go/parser`):** 422 FuncDecls in
   83 production files == 422 `callables.json` rows, per-file and in total
   (`run.sh … --ast-reconcile` → `astcount reconciled: 422 == 422`).
2. **Totals cross-check:** sum of TSV `param_count` = 646 and `result_count` =
   463 match a one-off independent `go/parser` count (`total_params=646
   total_results=463 unnamed_params=0 unnamed_results=458 unnamed_receivers=13`).
   The 13 unnamed receivers correspond to the 13 method records with empty
   `receiver_name` (artifact total empty `receiver_name` = 318 = 305 funcs
   with `receiver_form:"none"` + 13 unnamed method receivers).
3. **Unnamed params = 0:** every one of the 646 parameters in production code
   is named (go/types `Var.Name() != ""`); independently confirmed by the
   one-off parser pass. NOT an omission — the fact is explicit.
4. **Every receiver/type resolves via go/types:** all 117 method receivers and
   all 422 declaration objects resolved through `Info.Defs` → `*types.Func` →
   `*types.Signature` (`unresolved_receivers` empty, would hard-stop otherwise).

## Representative source-checks (file:line verbatim vs emitted record)

| case | source (file:line) | emitted record |
|---|---|---|
| free function, generic, unnamed single result | `internal/contracts/result/result.go:39` `func Err[T any](err error) Result[T] {` | key `…/result.Err`, type_params `[{T any}]`, results `[{"" Result[T]}]`, signature `func Err[T any](err error) github.com/wcyws/xui/internal/contracts/result.Result[T]` |
| pointer method, multi-result | `internal/controller/store/core/health.go:38` `func (h *HealthChecker) Health(ctx context.Context) (DBHealth, error) {` | key `…/core.(*HealthChecker).Health`, form `pointer`, 2 results (both unnamed), signature `func (h *github.com/…/core.HealthChecker) Health(ctx context.Context) (github.com/…/core.DBHealth, error)` |
| value-receiver method on GENERIC receiver | `internal/contracts/result/result.go:82` `func (r Result[T]) Get() (T, bool) {` | key `…/result.(Result).Get`, form `value`, receiver_type `…/result.Result[T]`, receiver_type_params `["T"]`, results `[{"" T},{"" bool}]` |
| VARIADIC + UNNAMED receiver | `internal/node/install/runner.go:35` `func (ExecRunner) Output(name string, args ...string) ([]byte, error) {` | key `…/install.(ExecRunner).Output`, `receiver_name:""`, variadic `true`, params `[{name string},{args ...string}]` |
| unexported free function | `cmd/xnode/bootstrap.go:32` `func cmdBootstrap(args []string) error { return cmdInitNamed("bootstrap", args) }` | key `…/cmd/xnode.cmdBootstrap`, exported `false`, column `6`, signature `func cmdBootstrap(args []string) error` |
| unnamed parameter | **none exists** — `unnamed_param_count = 0` (see reconciliation 3) | explicit empty fact; nearest substitutes checked above: unnamed results (e.g. `Err`) and unnamed receiver (`ExecRunner`) |

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified (binary run with populated offline cache):

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit deadbeef…` on checkout at `1472317…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| not a work tree | `-source /tmp/f06-nongit` (plain dir) | exit 1, `not a git repository`, **no artifact** |
| dirty tree | `git worktree add --detach /tmp/f06-dirty 1472317…` + untracked file | exit 1, `working tree not clean`, **no artifact** (throwaway worktree removed after) |
| clean | `-source /tmp/f06-src -source-commit 1472317…` | success, artifact produced |

The committed artifact was produced on the clean detached scratch checkout
`/tmp/f06-src` whose HEAD exactly equals the source base; the mailbox-base
worktree `/work/zcode-wt/F06` was never analyzed.

## Determinism / byte-identical proof

Two fresh out-dirs, each generated + AST-reconciled offline (`GOPROXY=off`,
`-mod=readonly`) with the same populated `GOCACHE`/`GOMODCACHE`/`GOPATH`
(`ZSB_F06_CACHE_DIR`), then compared against the committed artifacts:

| comparison | result |
|---|---|
| fresh run A vs fresh run B | `callables.json`, `callables.tsv`, `summary.json` all byte-identical (`cmp` clean) |
| fresh run vs committed | all 3 byte-identical (`cmp` clean); sha256 `50065f40…`, `61889603…`, `c2fb8536…` |

All sorting is explicit (records by canonical key, then file/line/column;
packages, inputs, counts keys by name). Repo-relative paths only; no
timestamps, absolute paths, or map iteration order in any artifact.

## Stop condition honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly (no file missing, no
extra); 0 unresolved receivers; 0 duplicate canonical keys; blank `func _`
declarations: 0. Independently confirmed: `go vet ./...` on the source module
exits 0. Had any package failed to type-check, any receiver failed to resolve,
or any key duplicated, the generator would have stopped and written no
artifact (no regex/source-repair degradation). `gofmt -l` clean and
`go vet` clean on the generator.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F06/main.go
zcode_docs/tools/ZSB-F06/go.mod
zcode_docs/tools/ZSB-F06/go.sum
zcode_docs/tools/ZSB-F06/README.md
zcode_docs/tools/ZSB-F06/run.sh
zcode_docs/artifacts/ZSB-F06/callables.json
zcode_docs/artifacts/ZSB-F06/callables.tsv
zcode_docs/artifacts/ZSB-F06/summary.json
zcode_docs/receipts/ZSB-F06.md
```

`git diff --name-only 3ec596f13d83687e4157691b767dabb9d5fd3dee` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-F06/**`, `zcode_docs/receipts/ZSB-F06.md`);
`git diff --check 3ec596f…` clean. No `main`, `docs/**`, `.github/**`, product
code (`cmd/**`, `internal/**`, `migrations/**`, `web/**`), root `go.mod`/
`go.sum`, or another task directory touched.

## Verification commands (re-runnable)

```
./zcode_docs/tools/ZSB-F06/run.sh /tmp/f06-src 147231777d3e84e2519df8f27f4166bd506cc8be /tmp/f06-out --ast-reconcile
jq -e . zcode_docs/artifacts/ZSB-F06/callables.json   # parses
jq -e . zcode_docs/artifacts/ZSB-F06/summary.json     # parses
awk -F'\t' 'NR>1 && NF!=15{bad=1} END{exit bad}' zcode_docs/artifacts/ZSB-F06/callables.tsv
git -C /work/zcode-wt/F06 diff --check 3ec596f13d83687e4157691b767dabb9d5fd3dee    # clean
git -C /work/zcode-wt/F06 diff --name-only 3ec596f13d83687e4157691b767dabb9d5fd3dee  # allowlist only
sha256sum zcode_docs/artifacts/ZSB-F06/summary.json   # c2fb8536…
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No architecture/ownership/product/
dead-code/priority conclusion. No labels changed, no PR opened/merged, no
push, no `gh`. No product dependencies added (generator uses only
`golang.org/x/tools`, isolated in its own `module zcode_docs/tools/ZSB-F06`).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
