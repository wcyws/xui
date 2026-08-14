# ZSB-E06 — Go context lifecycle surface index

Exact offline navigation index of the `context.Context` lifecycle surface across
XUI-owned **production** Go code, built with `go/packages` + `go/types` using
**object identity** (the standard-library `context.Context` named interface and
the `context` package functions resolved by import path + `*types.Func` /
`*types.TypeName` identity), never name/text matching. Records navigation facts
only; it draws no leak, readiness, ownership, or cancellation-correctness
conclusions.

## What it indexes

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Signatures:** every package-level function (`func`), concrete method
  declared with a receiver (`method`), and method explicitly declared inside an
  interface type (`interface_method`) whose parameter or result list contains a
  value whose type **IS** `context.Context` (exact type identity). Each context
  parameter/result records its 0-based `index`, name (when named), and source
  position. A higher-order type such as `func(context.Context)` is **not**
  counted as accepting `context.Context`. Embedded interface methods (inherited
  method sets) are excluded — only explicitly written signatures are recorded.
- **Constructor calls:** production call sites of the `context` package-level
  functions `Background`, `TODO`, `WithCancel`, `WithTimeout`, `WithDeadline`,
  `WithoutCancel`, `AfterFunc`, resolved by `*types.Func` object identity.
- **Cancel functions:** bindings of the `CancelFunc` returned by
  `WithCancel`/`WithTimeout`/`WithDeadline` (assignment targets, including a
  discarded `_`), and direct call sites of the bound local identifier
  (`binding_kind` ∈ {`assign`,`discarded`}). Escaped cancel funcs (stored in
  fields, passed to other scopes) are not statically resolvable and are not
  guessed.
- **Value key/get sites:** `context.WithValue` producer sites and `ctx.Value`
  consumer sites whose key argument's type is statically resolvable, recorded
  as a fully-qualified type-identity string for the key. Consumer sites resolve
  through `Info.Selections` to the `context.Context.Value` method on any value
  whose method set provides it.

Unresolved/dynamic facts (reflection, `//go:linkname`, runtime string lookup,
dynamic dispatch that does not resolve to the `context` package objects, and any
reference in test/generated/vendor/sidecar files) are excluded by construction
and are never guessed. `context.Done/Err/Deadline` method reads are out of scope.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> context-surface.json context-surface.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E06_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out context-surface.json -tsv context-surface.tsv
```

## Stop conditions

If the `context` package or any of its symbols (`Context` type, the constructor
functions, `WithValue`, the `Value` method) cannot be resolved by object
identity, or any production package fails to type-check or fails to load, the
generator stops and writes no artifact. It never infers leaks or missing
cancellation.
