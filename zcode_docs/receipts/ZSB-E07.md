# ZSB-E07 receipt — Go concurrency primitive index

- **Issue:** wcyws/xui #444 (ZSB-E07) — Go concurrency primitive index
- **Task ID:** `ZSB-E07`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged)
- **Branch:** `zcode/ZSB-E07-go-concurrency-primitive-index`
- **Worktree:** `/work/zcode-wt/E07`
- **Mailbox base (worktree HEAD):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

A mechanical offline navigation index of Go concurrency primitive facts for
the XUI production module: `go` statements with resolved callees, channel
type/make/send/receive/close sites, select statements and cases, and
sync WaitGroup/Mutex/RWMutex/Once/Cond plus sync/atomic call sites, each with
its enclosing top-level declaration. Navigation facts only — **no race,
deadlock, ordering, correctness or performance judgments** are made or
implied. All resolution is by **go/types object identity**
(`Info.Uses`/`Info.Defs`/`Info.Selections`), never text/name matching.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| module path | `github.com/wcyws/xui` |
| go directive | `1.25.0` |
| prod_go_file_count | `83` |
| prod_go_files_sha256 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` |
| go_mod_sha256 | `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf` |
| go_sum_sha256 | `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076` |
| package_count | `26` |
| generated files excluded | `0` |

`prod_go_files_sha256` is the sha256 over the concatenation of
`relpath\n<file-content-sha256>\n` for every production file (sorted);
`go_mod_sha256`/`go_sum_sha256` are the content sha256 of the tracked
`go.mod`/`go.sum`. All three were **recomputed independently** with shell
`git show <commit>:<path> | sha256sum` and match the generator's values
exactly. Inputs: git-tracked production `*.go` plus `go.mod`/`go.sum` at the
source base; excluded `*_test.go`, `vendor/` (none present), generated files
(`// Code generated … DO NOT EDIT.` header, 0 found), and sidecar
`zcode_docs/**`.

## Tool

`zcode_docs/tools/ZSB-E07/` — Go generator (`main.go`, `go.mod`
`module zcode_docs/tools/ZSB-E07`, `go 1.25.0`, `go.sum`, `README.md`,
`run.sh`). Uses `golang.org/x/tools/go/packages` with `NeedName | NeedTypes |
NeedTypesInfo | NeedSyntax | NeedFiles | NeedDeps | NeedImports | NeedModule`,
`Tests:false`, `BuildFlags:[-mod=readonly]`. All Go caches are kept OUTSIDE
the repository (temp dir, or `$ZSB_E07_CACHE_DIR`); dependencies are
downloaded once and the analysis run is fully OFFLINE (`GOPROXY=off`,
`GOFLAGS=-mod=readonly`).

```
./run.sh <frozen-checkout> <source-commit> concurrency_index.json
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E07/main.go` | `a66c8b619e665ddab849acd922772d0ddd54ff110f1506833f64ab05ed72c977` |
| `tools/ZSB-E07/go.mod` | `17aade28b71b9db05a9ca8a579fe769fbedc28406257b4110bea6174d1deb0df` |
| `tools/ZSB-E07/go.sum` | `9040aa480724e94028d020708ab9d7e289a33976f1f1c3a4c9872cdabb1458d3` |
| `tools/ZSB-E07/README.md` | `50f65be0644169aa7fd57d1201b857d1aefd634e27c7b037fb9c8361a0ffc0e6` |
| `tools/ZSB-E07/run.sh` | `453d54c9a08c3c7ea7132b13c9da15c7a43be2a824ad85e93a80fd7ec68317b3` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E07/concurrency_index.json` | 14845 | `7c2b1d756e46b365c4e81d232b49ff913c3b62fc68338aa39f99a41498f22c83` |

JSON shape (keys sorted, two-space indent, trailing newline): stable `meta`
block (task_id, source_base_commit, module_path, go_directive, input hashes,
package list, counts, ast_reconcile, fact/resolution/dynamic models,
exclusions, indexed sync types) plus sorted fact arrays: `goroutines`,
`goroutines_dynamic`, `chan_type_sites`, `chan_makes`, `chan_sends`,
`chan_receives`, `chan_closes`, `selects`, `sync_calls`, `atomic_calls`.
Every fact carries its repo-relative `position` (file/line/column), the
stable enclosing top-level declaration key (`package_path`, `receiver`,
`name`, `kind`) and the nearest enclosing func literal (`inner_func_lit`,
`null` when none).

## Recorded facts (all 17 sites source-checked)

| counts | value |
|---|---|
| go_statement_count | `1` (1 resolved, 0 dynamic) |
| chan_type_site_count | `4` |
| chan_make_count | `2` |
| chan_send_count | `0` |
| chan_receive_count | `3` (1 statement, 2 select_case) |
| chan_close_count | `2` (1 deferred) |
| select_statement_count / select_case_count | `1` / `2` |
| sync_call_count | `3` |
| atomic_call_count | `1` |

Every recorded site was independently source-checked against the frozen
checkout (lines shown verbatim):

- `go` statement — `internal/controller/sshtransport/dial.go:146`
  `go watchHandshakeContext(ctx, raw, stopWatcher, watcherStopped)`; callee
  resolved by object identity to
  `github.com/wcyws/xui/internal/controller/sshtransport.watchHandshakeContext`
  (`callee_kind:"function"`), enclosing `(*Dialer).Dial`.
- channel make — `dial.go:144` `stopWatcher := make(chan struct{})` and
  `dial.go:145` `watcherStopped := make(chan struct{})` (capacity `absent`).
- channel type sites — `dial.go:144`/`145` (`chan struct{}`, context
  `make_arg`) and `dial.go:291` params
  `stop <-chan struct{}` (`recv_only`) / `stopped chan<- struct{}`
  (`send_only`) of `watchHandshakeContext`.
- close — `dial.go:149` `close(stopWatcher)` and `dial.go:292`
  `defer close(stopped)` (recorded `deferred:true`).
- receive — `dial.go:150` `<-watcherStopped` (form `statement`, local var),
  `dial.go:294` `<-ctx.Done()` (select case; channel expr is a method-call
  result — recorded `expr:"other"`, `scope:"unresolved_expr"`, type
  `<-chan struct{}`, not guessed), `dial.go:296` `<-stop` (select case,
  local var `stop`).
- select — `dial.go:293` with 2 receive cases (`dial.go:294`, `dial.go:296`).
- sync — `dial.go:78` `c.closeOnce.Do(func() {…})` → `sync.Once.Do`, receiver
  field `…sshtransport.SSHConnection.closeOnce`, enclosing
  `(*SSHConnection).Close`; `internal/controller/sshtransport/manager.go:52`
  `m.mu.Lock()` and `:55` `m.mu.Unlock()` → `sync.Mutex.Lock`/`Unlock`,
  receiver field `…sshtransport.ConnectionManager.mu`, enclosing
  `(*ConnectionManager).CloseConnection`.
- atomic — `internal/controller/store/core/transactor.go:93`
  `transactorID.Add(1)` → `sync/atomic.Uint64.Add`, receiver package-level var
  `…store/core.transactorID`, enclosing func `nextTransactorID`.

**Name-matching trap excluded by construction:**
`internal/xraymodel/ir/fingerprint.go:290`
`exponent.Add(exponent, big.NewInt(…))` is `math/big.Int.Add`; because sync
site detection resolves the selection to the method object and checks the
receiver type's package path by identity, it is correctly **not** indexed
(`sync_call_count`=3, `atomic_call_count`=1). Likewise `ctx.Done()`
(`context.Context.Done`) and `client.Close()`/`raw.Close()` (non-builtin
`.Close` methods) are not recorded as channel closes.

## Dynamic goroutine callees are explicit

`goroutines_dynamic` is `[]` at this source base: the single production `go`
statement resolves by object identity to a named package function. Had any
callee been a func literal, function variable, method value, interface method
or indirect call, it would be listed there with its mechanical
`callee_kind` and detail — never guessed. `goroutines + goroutines_dynamic`
equals `go_statement_count` by construction and is re-checked in
reconciliation. The classification paths were additionally exercised on a
disposable out-of-repo fixture module (not part of this delivery): 8 `go`
statements split 1 resolved (concrete method with receiver type) / 7 dynamic
(`func_literal` incl. parenthesized, `function_variable` local and
package-level, `function_field`, `interface_method`), with sends, assignment/
range/select receive forms, WaitGroup/Mutex/RWMutex/Once/Cond methods,
atomic package functions and atomic primitive methods all recorded, and
`math/big.Int.Add` excluded — counts reconciled (`match:true` throughout).

## AST and type-resolved counts reconcile

A second, purely syntactic `go/parser` pass (no type information) counts the
syntax-identifiable constructs; the type-resolved walk must agree exactly.
Recorded in `meta.ast_reconcile` (all `match:true`):

| construct | ast | type_resolved |
|---|---|---|
| go_statements | 1 | 1 |
| chan_make_calls | 2 | 2 |
| chan_send_stmts | 0 | 0 |
| chan_receive_exprs | 3 | 3 |
| chan_close_calls | 2 | 2 |
| select_statements | 1 | 1 |
| select_cases | 2 | 2 |

An independent grep of the production tree agrees (`grep -rn '^\s*go '`,
`make(chan`, `\bclose\(`, `<-`, `select {` minus `_test.go`): 1/2/2/3/1 as
above (`fingerprint.go`/`doc.go` arrow matches are comment text and not AST
nodes; `.Close()` methods are not the `close` builtin).

## Stop condition honored

All **26** production packages loaded and type-checked cleanly (0 errors,
`p.Types`/`p.TypesInfo` non-nil for every XUI package); the union of analyzed
production files equals the 83-file input set exactly. Any type-check error,
missing/extra production file, or AST-vs-type-resolved count mismatch makes
the generator exit 1 and write no artifact. `gofmt -l` empty and
`go vet ./...` clean on the generator.

## Provenance gate + mismatch-rejection proof

The generator takes `-source <checkout>` and mandatory `-source-commit <sha>`
and before any analysis verifies (1)
`git -C <source> rev-parse --is-inside-work-tree` == `true`; (2)
`git -C <source> rev-parse HEAD` == `-source-commit` (exact); (3)
`git -C <source> status --porcelain` empty. On any mismatch it exits `1` and
writes **no artifact**. Verified:

| case | command | result |
|---|---|---|
| wrong HEAD | `-source-commit fd5eacae…` on a checkout at `772d0bb…` | exit 1, `HEAD mismatch: …`, **no artifact** |
| dirty tree | `touch DIRTY_MARKER` in the checkout | exit 1, `working tree not clean`, **no artifact** |
| not a work tree | `-source /tmp/e07-notgit` (non-git dir) | exit 1, `not a git repository`, **no artifact** |

The committed artifact was produced on the clean detached checkout
`/work/zcode-wt/src-E` whose HEAD exactly equals the source base (verified
clean immediately before generation and unchanged after); the mailbox-base
worktree `/work/zcode-wt/E07` was never analyzed.

## Determinism / byte-identical proof

Two runs, each with a completely fresh GOCACHE/GOMODCACHE/GOPATH, into two
fresh output directories — run A on the frozen checkout `/work/zcode-wt/src-E`
(HEAD `772d0bb…`), run B on an independent `git clone` + `checkout --detach
772d0bb…` at `/tmp/e07-frozen2` — both fully offline after the one-time
download (`GOPROXY=off`, `-mod=readonly`):

| run | checkout | output sha-256 |
|---|---|---|
| A | `/work/zcode-wt/src-E` | `7c2b1d756e46b365c4e81d232b49ff913c3b62fc68338aa39f99a41498f22c83` |
| B | `/tmp/e07-frozen2` (independent clone) | `7c2b1d756e46b365c4e81d232b49ff913c3b62fc68338aa39f99a41498f22c83` |

`cmp` → **identical**; the committed artifact is byte-identical to both.
Output uses sorted JSON keys, two-space indent, trailing newline, explicit
array sorting (file, line, column, then fact-specific tiebreakers),
repo-relative paths only — no timestamps, host paths or environment-derived
ordering.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E07/main.go
zcode_docs/tools/ZSB-E07/go.mod
zcode_docs/tools/ZSB-E07/go.sum
zcode_docs/tools/ZSB-E07/README.md
zcode_docs/tools/ZSB-E07/run.sh
zcode_docs/artifacts/ZSB-E07/concurrency_index.json
zcode_docs/receipts/ZSB-E07.md
```

`git diff --name-only fd5eacae..HEAD` ⊆ allowlist
(`zcode_docs/{tools,artifacts}/ZSB-E07/**`, `zcode_docs/receipts/ZSB-E07.md`);
`git diff --check` clean. No `main`, `docs/**`, `.github/**`, product code
(`cmd/**`, `internal/**`, `web/**`, root `go.mod`/`go.sum`), migrations, or
another task directory touched. No product dependencies added.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E07/concurrency_index.json     # parses
git diff --check                                                 # clean
git diff --name-only fd5eacae..HEAD                              # allowlist only
sha256sum zcode_docs/artifacts/ZSB-E07/concurrency_index.json    # 7c2b1d75…
( cd zcode_docs/tools/ZSB-E07 && gofmt -l . && go vet ./... )    # clean
./zcode_docs/tools/ZSB-E07/run.sh <checkout> 772d0bb…f413de6 /tmp/out.json
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, or another task directory. No architecture, ownership,
schema/migration, contract, readiness, product-completion, security,
compliance, legal, coverage or priority conclusion; no race/deadlock/ordering/
performance judgment. No labels changed, no PR opened/merged, no `gh`.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
