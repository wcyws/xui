# ZSB-E08 — Go timer/ticker and duration-use index

Exact offline index of Go **time-behavior facts** for the XUI production module:
resolved `time`-package calls (timers, tickers, sleeps, clocks, conversions,
parsing, formatting) and `time.Duration` declarations/usages, built with the Go
parser + `go/types` using **object identity**, never text/name matching.

## What it indexes

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **`time_calls`:** every production call whose callee identifier resolves via
  `Info.Uses` to an object belonging to the canonical `*types.Package` instance
  for stdlib `time` — package functions (`time.Now`, `time.Since`,
  `time.NewTimer`, `time.NewTicker`, `time.Sleep`, `time.ParseDuration`, …),
  methods (`(time.Time).UTC`, `(time.Duration).Milliseconds`, …) and
  conversions (`time.Duration(x)`). Each record carries the resolved callee,
  `call_kind` (`call`|`conversion`), a mechanical `behavior` tag, repo-relative
  `file`/`line`/`column`, `enclosing` declaration, bounded call text, evaluated
  arguments, result types, and `duration_typed` (true when the call expression's
  own static type is exactly `time.Duration`).
- **`duration_declarations`:** every declared object whose type is
  `types.Identical` to the canonical `time.Duration` type — consts, vars,
  struct fields, params, results. Each carries the value-expression text and an
  `evaluation` from **go/constant** (`*types.Const.Val()` for consts,
  `Info.Types[expr].Value` for var initializers); anything without a constant
  value is recorded as `dynamic`.
- **`duration_uses`:** three disjoint kinds —
  `object_use` (an identifier/selector resolving by object identity to a
  duration-typed object, or to a `time` duration constant such as
  `time.Second`), `value` (a **maximal** expression site of static type exactly
  `time.Duration`, i.e. one whose immediate AST parent is not itself a
  duration-typed expression), and `type_ref` (a reference to the canonical
  `time.Duration` `TypeName`).
- **`unresolved`:** any `time`-package selector with no `go/types` binding.
  Recorded separately and never guessed.

### Count reconciliation (asserted at generation time)

```
maximal Duration-typed expression sites
    == duration_uses kind=value  +  time_calls with duration_typed=true
```

A duration-typed `time` call is counted in `time_calls` only; every other
maximal duration expression is counted in `duration_uses` only. The generator
fails closed if the identity does not hold.

## Object-identity resolution

The canonical `*types.Package` for stdlib `time` is located **once** by walking
the import graph of the same `packages.Load("./...")` call that type-checks the
module, and exactly one distinct instance is required (asserted — a second
instance would break identity). A call is a time call iff the callee object's
`Pkg()` **is** that instance (pointer equality). Duration facts use
`types.Identical` against `timePkg.Scope().Lookup("Duration").Type()`, so a
named type defined *from* `time.Duration` is a distinct type and is not a
Duration fact. Constant values come from `go/constant` only.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> time-index.json time-index.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E08_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out time-index.json -tsv time-index.tsv
```

## Determinism

Output JSON has 2-space indentation, alphabetically sorted object keys at every
level, and a trailing newline. All paths are repo-relative; all arrays are
explicitly sorted (`file`, `line`, `column`, then stable tiebreakers). No
timestamps, host paths, absolute paths, or map iteration order influence the
artifact. Two fresh runs produce byte-identical output.

## Stop conditions

If any production package fails to type-check, any production package/file is
not loaded, the stdlib `time` package cannot be located uniquely, or the count
reconciliation identity fails, the generator stops and writes no artifact (no
degradation to regex or source repair).
