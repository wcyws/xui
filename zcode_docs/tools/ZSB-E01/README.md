# ZSB-E01 — Go direct static call graph

Direct static **call graph** of XUI-owned **production** Go calls, built with
`golang.org/x/tools/go/packages` + `go/types` using **object identity**
(`go/types` `Object`), never text/name matching. Produces both directions
(caller→callee and callee→caller) plus a separate unresolved/dynamic report.

## What it records

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Declarations:** every production `FuncDecl` — package-level funcs and
  concrete methods (declared with a receiver). Interface methods are part of
  their interface type declaration and are **not** indexed as declarations
  (calls to them are reported as `interface_dispatch`).
- **Stable declaration key:** `package_path` + `receiver` (base receiver type
  name for methods, empty otherwise) + `name` + `kind`. Declaration refs also
  carry repo-relative `file`/`line`/`column` so multiple declarations sharing a
  stable key (e.g. several `init()` funcs) stay unambiguous.
- **Caller:** the nearest enclosing top-level `FuncDecl` of a call site (calls
  inside function literals are attributed to the enclosing named function). A
  call with no enclosing top-level `FuncDecl` (package-level var/const
  initializer or a top-level func literal) is attributed to a synthetic
  per-package caller `<package-init>` with `kind:"init"` (not counted in
  `declaration_count`).
- **Resolved edges:** every direct `CallExpr` whose callee resolves by
  `go/types` object identity to a declared, concrete, XUI-owned function or
  method. Callee kind is classified mechanically into exactly one of
  `function` (package-level func), `method` (concrete method with receiver), or
  `generic_instantiation` (callee is a generic func/method instantiated at the
  site — signalled by `Info.Instances` or explicit type arguments; takes
  precedence over `function`/`method`).
- **Unresolved/dynamic:** every other `CallExpr`, categorized mechanically and
  disjointly: `builtin` (`*types.Builtin`), `external` (callee `*types.Func`
  not XUI-owned, e.g. stdlib), `interface_dispatch` (callee is a method whose
  declared receiver type is an interface), `func_value` (`*types.Var` of
  function type or a complex/indirect expression), `other`. **Never guessed.**
- **Type conversions** (`CallExpr.Fun` resolves to a `*types.TypeName`) are
  **not** calls and are excluded from the graph; their count is recorded in
  `summary.json` for reconciliation.

Resolution is by pointer identity within a single `packages.Load("./...")`
call: declarations come from `Info.Defs`; call callees come from
`Info.Uses` (Ident) and `Info.Selections` (SelectorExpr); generic
instantiation from `Info.Instances`. Cross-package object identity holds
within the same load. References not resolvable this way are excluded by
construction and never guessed.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> <out-dir>
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E01_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -out <out-dir>
```

## Output (`<out-dir>/`)

- `caller_to_callee.json` — callers sorted by declaration ref; each lists
  sorted outgoing callees (with `kind`) and sorted call sites.
- `callee_to_caller.json` — callees sorted by declaration ref; each lists
  sorted incoming callers and sorted call sites.
- `unresolved_dynamic.json` — sorted unresolved/dynamic call sites with
  `category`, verbatim `fun_text` (AST-derived), and `callee_pkg`.
- `summary.json` — canonical `meta` (provenance + models) plus reconciled
  `counts`.

Determinism: repo-relative stable paths, explicit sorting everywhere (callers,
callees, sites, kinds), fixed JSON (indent 2, sorted struct fields, trailing
newline). No timestamps, host paths, or map iteration order in any artifact.

## Stop conditions

If any production package fails to type-check, any production package/file is
not loaded, or object identity cannot be preserved, the generator stops and
writes **no artifact** (no degradation to regex or source repair).
