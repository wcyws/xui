# ZSB-E06 receipt — Go context lifecycle surface index

- **Issue:** wcyws/xui #443 (ZSB-E06) — Go context lifecycle surface index
- **Task ID:** `ZSB-E06`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E06-go-context-lifecycle-surface-index`
- **Worktree:** `/work/zcode-wt/E06`
- **Mailbox base (worktree HEAD pre-commit):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

An exact offline navigation index of the `context.Context` lifecycle surface
across XUI-owned **production** Go code. Pure navigation facts — no leak,
readiness, ownership, cancellation-correctness, coverage or priority inference.
`context.Context` is resolved by **exact type identity** to the standard-library
`context.Context` named interface, and the `context` package functions/methods
are resolved by **`*types.Func` object identity** (`Info.Uses`/`Info.Selections`),
never text/name matching.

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
| signature_count | `51` |
| context_param_count | `51` |
| context_result_count | `1` |
| constructor_call_count | `6` |
| cancel_binding_count | `0` |
| cancel_call_count | `0` |
| value_producer_count | `1` |
| value_consumer_count | `1` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted). It was
recomputed independently with shell + `git show <sha>:<path> | sha256sum`
(preserving exact blob bytes) and matches the generator's value exactly. Inputs:
git-tracked production `*.go`, `go.mod`, `go.sum` at the source base; excluded
`*_test.go`, `vendor/` (none present), generated files
(`// Code generated … DO NOT EDIT.` header, 0 found), and sidecar
`zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E06/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E06`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. `context.Context`, the package
functions `Background/TODO/WithCancel/WithTimeout/WithDeadline/WithoutCancel/
AfterFunc/WithValue`, and the `Value` interface method are resolved once from
the loaded `context` dependency package by object identity; every later
comparison is pointer-identical to those objects. All Go caches are kept OUTSIDE
the repository (temp dir, or `$ZSB_E06_CACHE_DIR`).

```
./run.sh <frozen-checkout> <source-commit> <out.json> [out.tsv]
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E06/main.go` | `44fd95585bef642b73452f9630bbf513005c44ba169490f35ba13693cb429b73` |
| `tools/ZSB-E06/go.mod` | `d4e7eb119ba573399ae1f6b425be656ce6c9c8457abfe6547d68af2b4f20e0a7` |
| `tools/ZSB-E06/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E06/README.md` | `d45f013cf34c28c40a8258475693fb9f05f089ccbe2dd2e9919d00b94ce1d9e6` |
| `tools/ZSB-E06/run.sh` | `c4830fc60d6fd2d49562cdbcda9fe0472123c349b609c7c676d19c6d34c55dfa` |

`gofmt -l` clean; `go vet .` clean.

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E06/context-surface.json` | 36915 | `3c73eb8ce03b8ef71803ed2627bffe6f2f12485debc499c9e88d07ef7abef148` |
| `artifacts/ZSB-E06/context-surface.tsv` | 12505 | `42751e496077e37bbdc2c47f3b9a2a77ec15529a7cafc915954f8770b463e3ff` |

JSON shape: stable `meta` block (task_id, source_base_commit, module_path,
go_directive, prod_go_file_count, prod_go_files_sha256, package_count, the seven
surface counts, context_resolution_model, constructor_set, resolution_scope,
signature_model, cancel_model, value_model, out_of_scope, exclusions) plus four
sorted arrays:

- `signatures` — package-level functions (`func`), concrete methods (`method`),
  and explicitly-declared interface methods (`interface_method`) whose param or
  result list contains a value of type `context.Context`. Each carries the stable
  key (`package_path`, `kind`, `receiver`, `interface_type`, `name`), its
  declaration position, and sorted `context_params`/`context_results` lists of
  `{index, name, file, line, column}`. Kind breakdown: `func` 14, `method` 21,
  `interface_method` 16.
- `constructor_calls` — `{function, package_path, file, line, column}` for each
  `context.Background/TODO/WithCancel/WithTimeout/WithDeadline/WithoutCancel/
  AfterFunc` call. All 6 production sites are `context.Background()`.
- `cancel_functions` — `{source_constructor, binding_kind, binding_name,
  package_path, binding_*, call_sites[]}`. Empty: production calls no
  cancel-returning constructor.
- `value_sites` — `{role, package_path, file, line, column, key_type, key_*}`.
  One producer (`context.WithValue` at `request_id.go:33`) and one consumer
  (`ctx.Value` at `request_id.go:44`), both keyed by
  `github.com/wcyws/xui/internal/controller/httpapi/common.requestIDKey`.

TSV is a flat view across the four arrays. `jq -e .` parses the JSON.

## Count reconciliation (independently source-checked)

Signature, constructor, and value counts reconcile with independent `grep` over
the 83 production files at the source base:

| surface | generator | independent grep |
|---|---|---|
| `context.Background(` calls | 6 | 6 (`migrations.go:29`, `request_id.go:31`, `response.go:55`, `transactor.go:35`, `state.go:53`, `test_config.go:96`) |
| `context.WithValue(` producers | 1 | 1 (`request_id.go:33`) |
| `ctx.Value(` consumers | 1 | 1 (`request_id.go:44`) |
| `WithCancel/WithTimeout/WithDeadline/WithoutCancel/AfterFunc/TODO` | 0 | 0 (none in production) |
| signatures w/ `context.Context` | 51 | 51 explicit production signatures (functions, concrete methods, interface methods) |

Representative context propagation chain (positions shown verbatim from the
frozen source, all source-checked):

- `internal/controller/httpapi/credentials/handler.go:33` — interface method
  `GetCredential(context.Context, string) (domaincredentials.CredentialView, error)`
  (interface `CredentialReader`).
- `internal/controller/credentials/reader.go:33` — concrete method
  `func (r *CredentialReader) GetCredential(ctx context.Context, credentialID string) (CredentialView, error)`.
- `internal/controller/store/credentials/get.go:32` — concrete method
  `func (r *Repository) Get(ctx context.Context, credentialID string) (credential.SSHCredential, error)`.

Request-id value-key chain (source-checked):

- `internal/controller/httpapi/common/request_id.go:29` —
  `func WithRequestID(ctx context.Context, id string) context.Context` (accepts +
  returns `context.Context`).
- `request_id.go:33` — `return context.WithValue(ctx, requestIDKey{}, id)`
  (producer; key type `common.requestIDKey`).
- `request_id.go:44` — `v, _ := ctx.Value(requestIDKey{}).(string)` (consumer;
  same key type).

## Determinism / byte-identical proof (two independent fresh out-dirs)

Two runs, each with its own `GOCACHE`/`GOMODCACHE`/`GOPATH` (populated once then
`GOPROXY=off -mod=readonly`), into separate fresh output directories:

| run | cache | output sha-256 (context-surface.json) |
|---|---|---|
| A | `/tmp/tmp.xHHvQpmmTp/cache` | `3c73eb8ce03b8ef71803ed2627bffe6f2f12485debc499c9e88d07ef7abef148` |
| B | `/tmp/tmp.2clcicRbZH/cache` | `3c73eb8ce03b8ef71803ed2627bffe6f2f12485debc499c9e88d07ef7abef148` |

`cmp` of both `context-surface.json` → **identical**; `cmp` of both
`context-surface.tsv` → **identical** (`42751e49…`). All sorting is explicit
(signatures by `package_path, kind, receiver, interface_type, name,
declaration_*`; constructor calls by `function, file, line, column`; value sites
by `role, file, line, column`; cancel call sites by `file, line, column`). No
timestamps, absolute paths, host paths, or map order in any artifact;
repo-relative paths only.

## Type-identity resolution proof

The standard `context` package is located among the loaded dependency packages
(`p.Imports["context"]`) and its symbols resolved once by object identity:
`Context` as a `*types.TypeName` (a parameter/result is context-bearing iff its
`*types.Named.Obj()` is pointer-equal to it — stronger than `Identical`, and a
higher-order type like `func(context.Context)` is **not** matched); the package
functions as `*types.Func` matched through `Info.Uses`; the `Value` interface
method taken off `context.Context.Underlying().(*types.Interface)` and matched
through `Info.Selections` (so `ctx.Value(...)` on any value whose method set
provides the `context.Context.Value` method resolves, while
`result.Result.Value()` etc. do **not** — different method object).

Spot-checks against source (file:line shown verbatim):

- constructor call → `internal/node/state/core/state.go:53`
  (`ctx := context.Background()`).
- value producer → `request_id.go:33` (`return context.WithValue(ctx, requestIDKey{}, id)`),
  key type `github.com/wcyws/xui/internal/controller/httpapi/common.requestIDKey`.
- value consumer → `request_id.go:44` (`v, _ := ctx.Value(requestIDKey{}).(string)`),
  same key type.
- signature accepting + returning → `request_id.go:29`
  (`func WithRequestID(ctx context.Context, id string) context.Context`).

Unresolved/dynamic cases (reflection, `//go:linkname`, runtime string lookup,
dynamic dispatch not resolving to the `context` package objects, and any
reference in test/generated/vendor/sidecar files) are excluded by construction
and are never guessed (recorded in `meta.context_resolution_model` and
`meta.resolution_scope`).

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit fd5eacae…` on a checkout at `772d0bb9…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | clone at `772d0bb9…` + append to `internal/contracts/errors/doc.go` | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/…/notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on the clean detached read-only checkout
`/work/zcode-wt/src-E` (HEAD exactly equals the source base); the mailbox-base
worktree `/work/zcode-wt/E06` was never analyzed.

## Stop conditions honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly (no file missing, no
extra). Independently confirmed: `go build ./...` exit 0, `go vet ./...` exit 0
on the source checkout. The `context` package and every required symbol
(`Context`, the seven constructors, `WithValue`, the `Value` method) resolved by
object identity — no inference. `go vet .` on the generator: clean.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E06/main.go
zcode_docs/tools/ZSB-E06/go.mod
zcode_docs/tools/ZSB-E06/go.sum
zcode_docs/tools/ZSB-E06/README.md
zcode_docs/tools/ZSB-E06/run.sh
zcode_docs/artifacts/ZSB-E06/context-surface.json
zcode_docs/artifacts/ZSB-E06/context-surface.tsv
zcode_docs/receipts/ZSB-E06.md
```

`git diff --name-only fd5eacae..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E06/**`, `zcode_docs/receipts/ZSB-E06.md`).
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, `go.mod`, `go.sum`), migrations, or another
task directory touched.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E06/context-surface.json   # parses
git diff --check                                              # clean
git diff --name-only fd5eacae..HEAD                           # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E06/context-surface.json  # 3c73eb8c…
gofmt -l zcode_docs/tools/ZSB-E06                             # empty
( cd zcode_docs/tools/ZSB-E06 && go vet . )                   # clean
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM
branches, or another task directory. No public contract, readiness, ownership,
schema/migration, security, compliance, coverage or priority conclusion; no
leak or missing-cancellation inference. No labels changed, no PR opened/merged,
no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
