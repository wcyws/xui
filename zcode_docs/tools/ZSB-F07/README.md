# ZSB-F07 — Go composite-literal construction index

Exact, offline, searchable inventory of **every composite literal** in every
XUI-owned **production** Go file, built with `golang.org/x/tools/go/packages`
and typed by **`go/types` identity** (never text/name matching). Pure
mechanical construction facts — no defaults, completeness, or constructor
preference is ever inferred, and unknowns are never guessed (any unresolved
literal or named type is a hard stop with no artifact).

## What it indexes

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Literals:** every `*ast.CompositeLit` node in a production file, including
  nested literals and literals written without an explicit type (elided type,
  e.g. the inner braces of `[][]int{{1}}` or a keyed map value). Positioned at
  the literal's type expression (or at `{` when the type is elided).
- **Enclosing callable** (ZSB-E02 node convention: `package_path` + `receiver`
  + `name` + `kind` + declaration position): the innermost enclosing `FuncDecl`
  (`func`, or `method` with the base receiver type name, positioned at the
  function name); a `FuncLit` (`func_lit`, name empty, positioned at its `func`
  keyword); or — only for literals outside any function — the enclosing
  package-level `ValueSpec` (`package_init`, name empty).
- **Static type:** `Info.Types[CompositeLit].Type` resolved by `go/types`
  identity. `type_kind` = underlying category (`struct|map|slice|array` — the
  only categories Go permits as composite-literal types); `type_class` =
  `named_xui` (named/alias type declared in the XUI module), `named_external`
  (named type declared outside the module), or `anonymous` (unnamed type);
  `class = type_class + "_" + type_kind`.
- **Named XUI struct literals are first-class records:** each carries the
  canonical named-type identity block (`package_path`, `receiver` `""`, `name`,
  `kind` `alias|struct|map|slice|array`, declaration `file`/`line`/`column`) —
  the ZSB-E02 type / ZSB-E04 struct convention — so later joins stay exact.
  Map/slice/array/anonymous/external literals remain separately classified
  facts (external named types carry `package_path` + `name` + `kind`, no
  invented position; anonymous types carry only the `static_type` string).
- **`static_type` text:** `types.TypeString` rendering with a package-NAME
  qualifier (e.g. `install.InitNodeConfig`, `ssh.ClientConfig`), matching
  ZSB-E02's `type_text` convention.
- **Form:** derived mechanically from the elements only — `keyed` (every
  element is a `KeyValueExpr`), `positional` (none is), `mixed` (both — legal
  only for slice/array literals), or `empty` (no elements); plus
  `element_count`, `keyed_elements`, `positional_elements`. For struct-kind
  literals in keyed form the field names are listed in source order
  (`struct_fields`). Nothing about defaults or missing fields is inferred.

## Determinism / sorting

- Literals sorted by `package_path`, `file`, `line`, `column`.
- `by_type.tsv` rows sorted by `class`, `static_type`, named/external package
  path + name. Count maps serialize via Go's sorted map-key encoding.
- JSON written with indent 2, `SetEscapeHTML(false)`, fixed struct field
  order. No timestamps, host paths, or map-order dependence; repo-relative
  paths only.

## Provenance gate

`-source-commit` and `-mailbox-commit` are both **mandatory**. Before any
analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty;
4. the mailbox commit is a full 40-char lowercase hex SHA and
   `git -C <source> cat-file -e <mailbox-commit>^{commit}` succeeds (the
   accepted mailbox base must exist in the repo object database — the same
   input-existence proof class as the source base).

On any mismatch it exits `1` and writes **no artifact**. Both commits are
recorded in every artifact's provenance (`source_base_commit` and
`mailbox_base_commit` in `composite_literals.json#provenance` and
`summary.json#meta`; `by_type.tsv` carries no provenance block).

## Stop conditions

If any production package fails to load or type-check, any production
package/file is not loaded, a composite literal has no `go/types` record, a
literal's underlying type is not struct/map/slice/array, or a named XUI type's
declaration does not resolve to a production file, the generator stops and
writes no artifact (never name-only resolution, never guessed). A separate,
independent `go/parser.ParseFile` pass recounts composite literals and
keyed/positional elements **per file** and must reconcile exactly with the
enumeration; any mismatch stops the generator and writes no artifact.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> <mailbox-commit-sha> <out-dir>
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_F07_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> -out-dir <dir>
```

## Output (`<out-dir>/`)

- `composite_literals.json` — `provenance` block + `meta_ref` +
  the sorted `literals` array (one record per composite literal).
- `by_type.tsv` — flat per-static-type aggregation: `class`, `type_class`,
  `type_kind`, `static_type`, named/external type identity, `literal_count`,
  keyed/positional/mixed/empty literal counts, keyed/positional element
  counts, `distinct_callables` (always-populated last column, so no row ends
  with trailing whitespace).
- `summary.json` — canonical `meta` (provenance + models + exclusions) plus
  `counts` (total, by class/type_class/type_kind/form, element counts,
  named-XUI/external/anonymous counts, distinct named XUI types, elided types,
  callable-kind counts) and an explicit `reconciliation` block
  (`independent_equals_enumeration`, `per_file_counts_match`,
  `class_sum_equals_total`, `form_sum_equals_total`,
  `callable_kind_sum_equals_total`, `elements_keyed_plus_positional_equals_total`,
  `all_named_xui_types_resolved`, `unresolved_named_types`).
