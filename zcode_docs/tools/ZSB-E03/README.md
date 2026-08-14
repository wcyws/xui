# ZSB-E03 — Go production-symbol test reference index

Exact offline index from XUI-owned **production** Go declarations to their
**test** reference sites, built with ONE `go/packages` load with tests enabled
and `go/types` **object identity** (`Info.Uses`), never text/name matching.
Complements ZSB-C01 (the production-only reference index).

## What it indexes

- **Inputs:** git-tracked production `*.go` and `*_test.go` files plus `go.mod`
  and `go.sum` at the frozen source-base commit. **Excluded from both:**
  `vendor/` (none present) and sidecar content (`zcode_docs/`). Generated
  files (header line matching `^// Code generated .* DO NOT EDIT\.$`) are
  excluded from the production set (0 found at the frozen base).
- **Declarations:** every package-level top-level Go declaration whose package
  import path is rooted at the module path. Kinds: `func`, `method`, `type`,
  `var`, `const`. (Methods = concrete methods declared with a receiver.
  Interface methods are part of their interface type declaration and are not
  indexed separately.)
- **Stable declaration key:** `package_path` + `receiver` (base receiver type
  name for methods, empty otherwise) + `name` + `kind`, with the declaration
  position kept alongside (it only ever separates distinct blank-identifier
  declarations).
- **Test reference sites:** for every declaration, each use in a `*_test.go`
  file that resolves by `go/types` object identity (`Info.Uses`) to that
  declaration object. The single load enables `Tests`, so each test file is
  type-checked exactly once in its compiled variant: internal test files in
  the `path [path.test]` variant, external (`package foo_test`) files in the
  `path_test [path.test]` variant. Production declaration objects are
  enumerated from the production files of every variant in the same load, so
  every test use matches by pointer identity. Each site records repo-relative
  `file`, `line`, `column`, a mechanically-derived `role` tag
  (`call` | `conversion` | `selector` | `address` | `assign` | `type` |
  `read`), `test_kind` (`internal` | `external`, from the test file's package
  clause and asserted against the compiled variant), `test_package`,
  `package_under_test`, and the `enclosing_function` with a mechanical kind
  (`test`/`benchmark`/`fuzz`/`example` by name prefix, else `helper`, or
  `package_top_level` outside every top-level function).
- **Unresolved facts are recorded separately, never guessed:** test-file
  identifier uses whose `Info.Uses` object is not a production declaration of
  the module (test-local declarations, stdlib/third-party objects, blank
  identifier, fields/methods recorded only in `Info.Selections`, reflection,
  `//go:linkname`, runtime string lookup) are excluded from the index by
  construction and counted per file in `test_files[].unresolved_use_count`.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> test_references.json test_references.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E03_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out test_references.json -tsv test_references.tsv
```

## Stop conditions

If any production or test package/variant fails to load or type-check, or any
input production/test file is not analyzed exactly once, or the internal vs
external attribution cannot be asserted against a loaded production package,
the generator stops and writes no artifact (no degradation to regex or
name-matching heuristics).
