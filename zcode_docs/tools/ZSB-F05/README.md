# ZSB-F05 — Go constant + resolved-use index

Index of XUI-owned **production** Go **constant declarations** and their
**resolved use sites**, built with `golang.org/x/tools/go/packages` +
`go/types` using **object identity** (`go/types` `Object`), never text/name
matching. Separates untyped/typed, literal/computed, and unresolved/dynamic
facts.

## What it records

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Declarations:** every `*types.Const` defined in a production constant
  declaration (`types.Info.Defs` over each `ValueSpec` name of a const
  `GenDecl`) — package-level **and** function-local constants. Blank names
  define no object and are not counted.
- **Per declaration:** package path, name, repo-relative position, scope
  (`package_level` / `local` with enclosing function ref), const-block facts
  (`group`/`single`, block line, `spec_index`, `spec_count`, `iota_value` —
  the iota of a spec equals its 0-based spec index), `uses_iota` (detected by
  pointer identity to the `types.Universe` iota constant, never by name),
  typed/untyped with `type` (package-NAME qualified) and `basic_kind`,
  `value_kind` + `value_exact` (go/constant Kind / ExactString of the
  go/types-computed `Const.Val()`), and `expr_kind` (`literal` = a single
  BasicLit with parentheses unwrapped, `implicit_repeat` = omitted expression
  list, `computed` = anything else) with verbatim `expr_text`.
- **Use sites:** every production `Ident` whose `types.Info.Uses` entry is a
  `*types.Const` is classified exactly once. A **resolved use site** is one
  whose object is pointer-identical to a declared production constant; it
  records site position, `context` (`func` = inside a top-level `FuncDecl`
  with its ref — function literals attribute to the enclosing named function;
  `const_init` / `var_init` / `type_expr` = package-level initializer;
  `other` = none expected), attached to the constant's record.
- **Unresolved/dynamic:** constant-object uses that do NOT resolve to a
  declared production constant, categorized mechanically and disjointly:
  `universe` (object pointer-identical to `types.Universe` `true`/`false`/
  `iota`) and `external` (a `*types.Const` of a non-production package, e.g.
  stdlib `time.Second`, with full `name_text` like `time.Second`). Recorded
  SEPARATELY in `unresolved_dynamic.json`; **never guessed**.

Cross-package/cross-file resolution holds within one `packages.Load("./...")`
call: declarations come from `Info.Defs`, uses from `Info.Uses`, matched by
POINTER IDENTITY.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**. `-mailbox-base` is
also mandatory and recorded in every artifact's provenance block.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> <mailbox-base-sha> <out-dir>
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`, then runs the **independent reconciliation check** (see
below), which must pass. To reuse a populated cache across runs set
`ZSB_F05_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -mailbox-base <sha> -out <out-dir>
go run ./independent_check -source <frozen-checkout> -source-commit <sha> -artifacts <out-dir>
```

## Independent check (`independent_check/`)

A second pass that reconciles the artifacts **without** `go/packages` or
`go/types`: it parses the same production files with `go/parser` (stdlib
only), independently counts const blocks/specs/names, and recomputes constant
values from the AST with `go/constant` using its own mini-evaluator (literals,
identifier references incl. lazy cross-file package-level resolution, iota as
spec index with correct implicit-repeat re-evaluation, unary/binary/shift
operators, basic-type conversions). It exits non-zero unless the analyzer's
declaration count, block count, exact declaration position set and every
independently evaluated value match. Values it cannot resolve from source
alone (e.g. `time.Second`) are reported as explicit skips — never guessed.

## Output (`<out-dir>/`)

- `constants.json` — declarations sorted by (package_path, file, line, column,
  name); each with block/type/value/expression facts and sorted resolved use
  sites.
- `constants.tsv` — flat one-row-per-constant table (same ordering); tabs and
  newlines inside free-text fields are escaped so each record is one line.
- `unresolved_dynamic.json` — sorted external/universe constant-object uses.
- `summary.json` — canonical `meta` (provenance + full input list with
  per-file sha256 + models) plus reconciled `counts`.

Determinism: repo-relative stable paths, explicit sorting everywhere, fixed
JSON (indent 2, trailing newline). No timestamps, host paths, or map iteration
order in any artifact.

## Stop conditions

If any production package fails to type-check, any production package/file is
not loaded, or object identity cannot be preserved, the generator stops and
writes **no artifact** (no degradation to regex or source repair). Same for the
independent check on any reconciliation mismatch.
