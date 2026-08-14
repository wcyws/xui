# ZSB-E01 receipt — Go direct static call graph

- **Issue:** wcyws/xui #438 (ZSB-E01) — Go direct static call graph
- **Task ID:** `ZSB-E01`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E01-go-direct-call-graph`
- **Worktree:** `/work/zcode-wt/E01`
- **Mailbox base (worktree HEAD before commit):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` (= `origin/zcode/docs-mirror`)
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

A direct static **call graph** of XUI-owned **production** Go calls in both
directions (caller→callee and callee→caller), plus a separate unresolved/dynamic
report. Pure navigation facts — no public-contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
inference. Edges are resolved by **go/types object identity** (`Info.Defs`,
`Info.Uses`, `Info.Selections`, `Info.Instances`), never text/name matching.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| package_count | `26` |
| declaration_count (func + method) | `422` (305 funcs, 117 methods) |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted). It was
recomputed independently with shell + `git show`/`sha256sum` and matches the
generator's value exactly. Inputs: git-tracked production `*.go`, `go.mod`,
`go.sum` at the source base; excluded `*_test.go`, `vendor/` (none present),
generated files (`// Code generated … DO NOT EDIT.` header, 0 found), and
sidecar `zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E01/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E01`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. All Go caches are kept OUTSIDE the
repository (temp dir, or `$ZSB_E01_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out-dir>
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E01/main.go` | `49f47371486b90f7a1ee403375141df94ce0eb182e379e0318f541102f8d23fe` |
| `tools/ZSB-E01/go.mod` | `efe894720d22a8cd5c8febc3b902b90e36423b9d2a2e3b6f0723ff844eb8370d` |
| `tools/ZSB-E01/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E01/README.md` | `d8e99a3046881143028854d8606170f3f9f3d34a822eee35355d275d4fad902c` |
| `tools/ZSB-E01/run.sh` | `4583a44cb8bdf8762ee8e34fb76958a606754fb3fa4b9dec3e222e0223542cfd` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E01/caller_to_callee.json` | 521771 | `85c614f0c1100d2de5f2f9c4cd370494aaac419c87b0c52f5b834d9ac9c88cad` |
| `artifacts/ZSB-E01/callee_to_caller.json` | 536334 | `c474a68be37700708844eee9b288f64c02fc62976b15a20d36bac5b7547feb49` |
| `artifacts/ZSB-E01/unresolved_dynamic.json` | 530086 | `0616b555116b0cb5fb2d87f8c0cccb6302c2ff88e86a71c28c4d7792d210a5a5` |
| `artifacts/ZSB-E01/summary.json` | 5306 | `16e2f2f7459ef83454fb4527303124cb672b40d9e871aa32b8bd195cf317193d` |

Each artifact carries a `provenance` block (task_id, source_base_commit,
module_path, go_directive, generator, prod_go_file_count, prod_go_files_sha256,
package_count) so it is independently verifiable; `summary.json` carries the
canonical `meta` (full models) + reconciled `counts`.

**Shapes:**
- `caller_to_callee.json` — `callers[]`, each `{caller, outgoing_count,
  callees[]}` where each callee group is `{callee, kind, site_count, sites[]}`.
  Caller = nearest enclosing top-level `FuncDecl`; calls inside function
  literals are attributed to the enclosing named function; a call with no
  enclosing top-level `FuncDecl` is attributed to a synthetic per-package caller
  `<package-init>` (`kind:"init"`, not in `declaration_count`).
- `callee_to_caller.json` — `callees[]`, each `{callee, kind, incoming_count,
  callers[]}`.
- `unresolved_dynamic.json` — `items[]`, each `{site, caller, category,
  fun_text, callee_pkg?}` with `category` ∈ {`builtin`,`external`,
  `interface_dispatch`,`func_value`,`other`}.
- `summary.json` — `meta` + `counts`.

Declaration refs use the stable key `package_path + receiver + name + kind`
(receiver = base receiver type name for methods, empty for funcs) plus
repo-relative `file`/`line`/`column` so declarations sharing a stable key
(several `init()` funcs) stay unambiguous. Call sites record the **callee-name**
position (rightmost identifier), so chained calls `a.B().C().D()` record distinct
sites for B/C/D instead of collapsing onto `a`.

## Reconciled counts

```
declaration_count          = 422   (function 305, method 117)
caller_count               = 239   (distinct callers with >=1 resolved edge)
callee_count               = 307   (distinct callees with >=1 resolved edge)
resolved_call_site_count   = 984   (sum of caller outgoing = sum of callee incoming = 984)
resolved_distinct_edge_count = 676
resolved_kind_counts       = {function 639, method 263, generic_instantiation 82}
unresolved_dynamic_count   = 1037
unresolved_category_counts = {builtin 251, external 630, interface_dispatch 122,
                              func_value 34, other 0}
conversion_count           = 108   (CallExprs that are type conversions; excluded)
total_callexpr_count       = 2129
```

Reconciliation (every production `CallExpr` classified exactly once):

```
total_callexpr_count = resolved_call_site_count + unresolved_dynamic_count + conversion_count
2129 = 984 + 1037 + 108            -> match: true
caller outgoing sum = 984 = callee incoming sum = resolved_call_site_count
```

## Object-identity resolution proof

Within a single `packages.Load("./...")` call, cross-package object identity
holds: a `*types.Func` defined in one XUI package and called in another is the
SAME pointer in `Info.Defs` and `Info.Uses`. Declarations come from
`Info.Defs[FuncDecl.Name]` (only top-level `FuncDecl`; interface methods are part
of their interface type declaration and are NOT indexed as declarations). Call
callees come from `Info.Uses[Ident]` or `Info.Selections[SelectorExpr].Obj()`
and are matched against the declared set by POINTER IDENTITY — no name/text
matching. Generic instantiation is signalled by `Info.Instances` (covers both
explicit type arguments and inferred instantiation); a `generic_instantiation`
edge takes precedence over `function`/`method`.

A direct call resolves to an XUI edge iff the callee is a **concrete**
(non-interface) XUI-owned function/method present in the declared set. A call to
any method whose declared receiver type is an interface (whether reached via an
interface-typed value `i.M()` or a concrete struct embedding an interface) is
classified `interface_dispatch` and recorded separately — never resolved.
Type conversions are detected authoritatively via `info.Types[call.Fun].IsType()`
(named, pointer, slice, map, chan, struct, func, and instantiated-generic-type
conversions) and are excluded from the call graph (counted in `summary` only).

Spot-checks against source (file:line shown verbatim):

- **generic instantiation** — `result.AndThen` → `result.Err`
  @ `internal/contracts/result/result.go:132` (`return Err[U](r.Err())`),
  kind `generic_instantiation`; callee `Err[T any]` declared @ `result.go:39`.
- **generic instantiation** — `result.Failure` → `result.Err`
  @ `internal/contracts/result/result.go:44` (`return Err[T](err)`).
- **cross-package method** — `cmd/xnode.cmdDetect` → `install.EnvironmentDetector.Detect`
  @ `cmd/xnode/bootstrap.go:22` (`install.NewEnvironmentDetector().Detect()`); callee declared
  @ `internal/node/install/environment.go:43` (`func (d EnvironmentDetector) Detect()`).
- **cross-package method (pointer receiver)** — `controller/app.OpenControllerDB` →
  `store/core.HealthChecker.Health` @ `internal/controller/app/database.go:79`
  (`storecore.NewHealthChecker(db).Health(ctx)`); callee declared @
  `internal/controller/store/core/health.go:38` (`func (h *HealthChecker) Health(...)`).
- **chained calls record distinct sites** — `controller/app.buildControllerError`
  calls `errors.New` @ `controller.go:131:17`, `DomainError.WithOp` @ `:132:3`,
  `WithContext` @ `:133:3`, `WithWrap` @ `:138:3` (source `return derrors.New(…).WithOp(…).WithContext(…).WithWrap(…)`).
- **interface_dispatch** — `errors.DomainError.Error` @ `internal/contracts/errors/errors.go:139`
  (`e.Err.Error()`) — `Err` is a field of interface type `error` (declared @
  `errors.go:100` `Err error`), so the call dispatches dynamically; recorded as
  `interface_dispatch`, never resolved.
- **external** — `cmd/xnode.cmdDetect` @ `cmd/xnode/bootstrap.go:18` (`flag.NewFlagSet`),
  callee_pkg `flag` (stdlib) — not XUI-owned, recorded as `external`.

Unresolved/dynamic cases (interface dispatch, builtins, external/stdlib,
function-typed values, complex expressions) are recorded SEPARATELY in
`unresolved_dynamic.json` and are never guessed (recorded in `meta.resolution_model`).

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified (binary run with populated offline cache):

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit deadbeef…` on checkout at `772d0bb…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| not a work tree | `-source /tmp/<non-git-dir>` | exit 1, `not a git repository`, **no artifact** |
| dirty tree | `git worktree add --detach … 772d0bb` + untracked file | exit 1, `working tree not clean`, **no artifact** |
| clean | `-source /work/zcode-wt/src-E -source-commit 772d0bb…` | success, artifact produced |

The committed artifact was produced on the clean detached checkout
`/work/zcode-wt/src-E` whose HEAD exactly equals the source base; the
mailbox-base worktree `/work/zcode-wt/E01` was never analyzed.

## Determinism / byte-identical proof

Two fresh out-dirs, each analyzed offline (`GOPROXY=off`, `-mod=readonly`) with
the same populated `GOCACHE`/`GOMODCACHE`/`GOPATH`, plus a third run compared
against the committed artifacts:

| run | output sha-256 (per file) vs committed |
|---|---|
| fresh run A vs B | `caller_to_callee` identical, `callee_to_caller` identical, `unresolved_dynamic` identical, `summary` identical |
| fresh run vs committed | all 4 byte-identical (`cmp` clean) |

All sorting is explicit (edges by caller, callee, site; callers/callees/sites by
declaration-ref / site ordering; kinds/categories by name). Repo-relative paths
only; no timestamps, absolute paths, or map iteration order in any artifact.

## Stop condition honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly (no file missing, no
extra). Independently confirmed: `go vet ./...` on the source module exits 0.
Had any package failed to type-check or any file been missing, the generator
would have stopped and written no artifact (no regex/source-repair degradation).
`go vet`/`gofmt` on the generator: clean.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E01/main.go
zcode_docs/tools/ZSB-E01/go.mod
zcode_docs/tools/ZSB-E01/go.sum
zcode_docs/tools/ZSB-E01/README.md
zcode_docs/tools/ZSB-E01/run.sh
zcode_docs/artifacts/ZSB-E01/caller_to_callee.json
zcode_docs/artifacts/ZSB-E01/callee_to_caller.json
zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json
zcode_docs/artifacts/ZSB-E01/summary.json
zcode_docs/receipts/ZSB-E01.md
```

`git diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E01/**`, `zcode_docs/receipts/ZSB-E01.md`);
`git diff --check fd5eacae…` clean. No `main`, `docs/**`, `.github/**`, product
code (`cmd/**`, `internal/**`, `web/**`, `go.mod`, `go.sum`), migrations, or
another task directory touched.

## Verification commands (re-runnable)

```
./zcode_docs/tools/ZSB-E01/run.sh /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6 /tmp/e01-out
jq -e . zcode_docs/artifacts/ZSB-E01/summary.json           # parses
jq -e . zcode_docs/artifacts/ZSB-E01/caller_to_callee.json   # parses
git -C /work/zcode-wt/E01 diff --check fd5eacae5c1bae9cd1002fca32a75e4f70656ef1   # clean
git -C /work/zcode-wt/E01 diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1   # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E01/summary.json          # 16e2f2f7…
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
provider, schema/migration, security, compliance, coverage or priority
conclusion. No labels changed, no PR opened/merged, no `gh`. No product
dependencies added (generator uses only `golang.org/x/tools`, isolated in its own
`module zcode_docs/tools/ZSB-E01`).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
