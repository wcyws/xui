# ZSB-C01 — Go production symbol reference reverse index

Exact offline reverse index from XUI-owned **production** Go declarations to
their production reference sites, built with the Go parser + `go/types` using
**object identity** (`go/types` `Object`), never text/name matching.

## What it indexes

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Declarations:** every package-level top-level Go declaration whose package
  import path is rooted at the module path. Kinds: `func`, `method`, `type`,
  `var`, `const`. (Methods = concrete methods declared with a receiver. Interface
  methods are part of their interface type declaration and are not indexed
  separately.)
- **Stable declaration key:** `package_path` + `receiver` (base receiver type
  name for methods, empty otherwise) + `name` + `kind`.
- **Reference sites:** for every declaration, each production use that resolves
  by `go/types` object identity (`Info.Uses`) to that declaration object. Each
  site records repo-relative `file`, `line`, `column`, and a mechanically-derived
  `how` tag (`call` | `conversion` | `selector` | `address` | `assign` | `type`
  | `read`; a type conversion is `conversion` whether direct `T(...)` or
  qualified `pkg.T(...)`). References not resolvable by object identity (reflection,
  `//go:linkname`, runtime string lookup, dynamic dispatch to non-indexed
  interface methods, and any reference in test/generated/vendor/sidecar files)
  are excluded by construction and are never guessed.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> references.json references.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_C01_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out references.json -tsv references.tsv
```

## Stop conditions

If any production package fails to type-check, or any production package/file is
not loaded, the generator stops and writes no artifact (no degradation to regex
or source repair).
