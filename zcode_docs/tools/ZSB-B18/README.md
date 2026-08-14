# ZSB-B18 — Go source-test pairing map generator

Static AST generator for issue #356 (Task `ZSB-B18`). It produces a
mechanical production-file/symbol to nearby-test navigation map from the
frozen source base using only `go/parser` + `go/ast` (no type checking, no
execution, no network).

## What it records

For each directory containing `.go` files (a package location):

- the production (non `_test.go`) files and their package name(s);
- the test (`*_test.go`) files with their package name (white-box `foo` vs
  black-box `foo_test`);
- for each production file, the nearby test files (= all `_test.go` in the same
  directory) and, for each top-level symbol declared in that production file
  (`func`, `method` with receiver type, `type`, `var`, `const`), whether the
  symbol's name token appears as any identifier reference in a nearby test
  file, with the list of referencing test files.

Plus directory-level rollups: `production_files_without_tests` (production
files whose directory has no `_test.go`) and `test_only_files` (test files in a
directory with no production files).

## Reference rule (mechanical, no coverage judgment)

A symbol is "referenced" in a test file iff its name token appears as any
`ast.Ident` in that test file (standalone identifiers and selector names, e.g.
`x.Encode(...)` contributes `Encode`). This is name-token navigation: incidental
matches on generic names are possible and are reported as-is. Empty results
stay empty; no coverage percentage or adequacy judgment is made.

## Determinism

- Input `.go` files grouped by directory in sorted order; symbols sorted by
  `(line, name)`; packages and rollups sorted.
- No timestamps, absolute paths, host, or environment data are written.
- A rerun produces a byte-identical artifact (verified: `cmp` identical).

## Provenance binding

Before scanning, the generator verifies that `-source` is a git work tree whose
`HEAD` equals `-source-commit` exactly and whose working tree is clean. This
binds the declared commit to the actual scanned tree, so the artifact can never
claim `f6f51dc…` while a different tree was read. Any of the following is a hard
error (exit 1, no artifact written):

- `-source` is not a git work tree;
- `HEAD` of `-source` != `-source-commit`;
- the working tree is dirty (modified/tracked/untracked files);
- `-source-commit` is empty.

The frozen base is therefore read as a clean checkout at the exact commit.

## Run

```
cd zcode_docs/tools/ZSB-B18
go run . \
  -source <clean-checkout-at-f6f51dc> \
  -out ../../artifacts/ZSB-B18/source_test_pairing.json \
  -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
```

`-source` must be a clean checkout whose `HEAD` is `f6f51dc66ed19dd08b32d64231741a7752e895d3`
(e.g. `git worktree add --detach <dir> f6f51dc66ed19dd08b32d64231741a7752e895d3`).

Output: `zcode_docs/artifacts/ZSB-B18/source_test_pairing.json`.
