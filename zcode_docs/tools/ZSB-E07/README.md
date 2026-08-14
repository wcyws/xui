# ZSB-E07 — Go concurrency primitive index

Mechanical offline navigation index of Go concurrency primitive facts for the
XUI production module, built with the Go parser + `go/types` using **object
identity** (`Info.Uses` / `Info.Defs` / `Info.Selections`), never text/name
matching. Navigation facts only — **no race, deadlock, ordering, correctness or
performance judgments** are made or implied.

## What it indexes

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **`go` statements:** each with its enclosing top-level declaration and its
  resolved callee. Callees resolved by object identity to a named function or a
  concrete method are listed in `goroutines`; every other callee (func literal,
  function variable, method value, interface method, indirect call) is listed
  explicitly in `goroutines_dynamic` — never guessed.
- **Channels:** every channel type site (`ast.ChanType`: direction, type
  string, mechanical context `make_arg`/`param`/`result`/`receiver`/`var`/
  `field`/`typespec`/`composite`/`other`), every `make(chan …)` (capacity form:
  `absent`/`int_literal`/`expression`), every send, every receive
  (form: `statement`/`assignment`/`select_case`/`range`/`expression`; `for
  range ch` over a channel is recorded with form `range`), and every
  `close(ch)` (with `deferred` flag). Channel operand expressions are described
  mechanically: how written (`ident`/`selector`/`other`), the object they
  resolve to by identity (package-level key, field key, local name) or
  `null`, the object scope, and the channel type string.
- **Selects:** each `select` statement with its case list (`send`/`receive`/
  `default` per case) and the case channel operand.
- **sync / sync-atomic call sites:** `sync.WaitGroup`, `sync.Mutex`,
  `sync.RWMutex`, `sync.Once`, `sync.Cond` method calls, plus `sync/atomic`
  package functions and `sync/atomic` primitive type methods
  (`Int32/Int64/Uint32/Uint64/Uintptr/Bool/Pointer/Value`). Detection is by
  resolving the selection to the method object and checking the **receiver
  type's package path and type name by identity** — e.g. `math/big.Int.Add`
  is never matched. Each site records the callee (e.g. `sync.Once.Do`,
  `sync/atomic.Uint64.Add`), the receiver operand description, and the
  enclosing declaration.
- **Enclosing declaration:** stable key `package_path` + `receiver` (base
  receiver type name for methods, empty otherwise) + `name` + `kind`
  (`func`/`method`/`var`/`const`/`type`); the nearest enclosing func literal is
  recorded separately (`inner_func_lit`).

## Reconciliation (minimum proof)

A second, purely syntactic `go/parser` pass counts `go` statements, send
statements, receive expressions, `make(chan …)` calls, `close(…)` calls,
`select` statements and cases. These AST counts must equal the type-resolved
counts exactly; on any mismatch the generator stops and writes no artifact.
`meta.ast_reconcile` records both counts and the `match` flag for each pair.
`goroutines + goroutines_dynamic` always equals the `go` statement count.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> concurrency_index.json
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E07_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -out concurrency_index.json
```

## Determinism

Output JSON uses sorted keys, two-space indent and a trailing newline; every
array is explicitly sorted (file, line, column, then fact-specific
tiebreakers); only repo-relative paths are recorded — no timestamps, host
paths or environment-derived ordering. Two fresh runs over the same frozen
checkout are byte-identical.

## Stop conditions

Stop on any parse/type-check failure of a production package, on any missing
or extra production file, or on an AST vs type-resolved count mismatch: in
every case the generator exits `1` and writes no artifact (no degradation to
regex or source repair).
