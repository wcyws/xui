# ZSB-E05 — Go interface declaration and method-set catalog

Exact offline catalog of named Go interfaces in the frozen XUI checkout:
declaration positions, test-only flag, explicit methods, embedded interface /
type elements and fully expanded method sets — built with `go/packages` +
`go/types` using **object identity** (`go/types` `Object` pointers), never
text/name matching.

## What it catalogs

- **Inputs:** git-tracked production `*.go` AND `*_test.go` files plus
  `go.mod`/`go.sum` at the frozen source-base commit. **Excluded:** `vendor/`,
  sidecar content (`zcode_docs/`), generated files (header line matching
  `^// Code generated .* DO NOT EDIT\.$`), untracked files, and type aliases
  (`type X = …` is not a named declaration).
- **Interfaces:** every named, non-alias interface type declaration whose
  package import path is rooted at the module path, loaded with
  `packages.Config{Tests: true}` so test-declared interfaces are included.
  One representative variant per package path (the fullest: production +
  internal `_test.go` files) is enumerated, so every interface appears exactly
  once. Key: `package_path` + `name` — duplicate interface names in different
  packages remain distinct entries.
- **test_only:** true iff the declaring file ends in `_test.go`.
- **Explicit methods:** each method declared directly in the interface literal,
  with its `go/types` signature (`types.TypeString`, fully qualified).
- **Embedded elements:** each embedded element resolved by `Info.Uses` object
  identity to a `*types.TypeName` edge (target package, name, XUI-owned or
  external, interface vs type element, `~`/union decomposition for type-set
  elements). An element that cannot be resolved exactly is a stop condition.
- **Expanded method set:** computed with `types.NewMethodSet` on the named
  interface type and cross-checked against
  `types.Interface.Complete().NumMethods()`. Every expanded method records
  `origin` (`explicit` on this interface | `embedded`), `declared_by` (the
  declaring interface, found by deterministic depth-first traversal of
  embedded elements in declaration order) and `via` (the embedding chain).
  Origin and declarer attribution use `*types.Func` **object identity**.
- **Not recorded:** implementers, usage sites, ownership, providers or
  consumers. The catalog is complete on its own, including interfaces with
  zero discovered implementers.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> interfaces.json interfaces.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E05_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out interfaces.json -tsv interfaces.tsv
```

## Determinism

All ordering is explicit (interfaces by `package_path, name`; methods/edges by
declaration position; expanded sets by name); JSON is emitted with sorted keys,
indent 2 and a trailing newline; paths are repo-relative; no timestamps, host
paths or map iteration order leak into the artifact. Two fresh runs on the same
frozen checkout are byte-identical.

## Stop conditions

If any XUI package variant fails to type-check, any input file is not analyzed,
the `types.NewMethodSet` and `types.Interface.Complete()` method counts
disagree, or an embedded interface element (or expanded method) cannot be
attributed exactly by object identity, the generator stops and writes no
artifact (no degradation to regex or name matching).
