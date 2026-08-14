# ZSB-B15 — Go error-surface index generator

Static AST generator for issue #353 (Task `ZSB-B15`). It indexes the Go
error surface of the frozen source base using only `go/parser` + `go/ast`
(no type checking, no execution, no network).

## What it records (syntax facts only, no error-contract judgment)

- `errors_new_calls` — every `CallExpr` whose callee is `<pkg>.New` where
  `<pkg>` resolves (via the file's import map) to import path `errors` or any
  path ending in `/errors`. Captures both stdlib `errors.New` and the project's
  `internal/contracts/errors` constructors (`errors.New` / `derrors.New`).
  The resolved `import_path` distinguishes them.
- `fmt_errorf_calls` — every `<fmt>.Errorf` call. `%w` is counted only when the
  format argument is a string literal (`has_wrap_percent_w` is `null` for
  non-literal formats).
- `unwrap_methods` — every `FuncDecl` named `Unwrap` (function or method).
- `exported_error_decls.types` — exported type declarations whose name has
  suffix `Error` (e.g. `DomainError`, `APIError`) or whose type expression is
  exactly the builtin identifier `error`.
- `exported_error_decls.vars` — exported var declarations where the name starts
  with `Err`, the type is `error`/a plain identifier ending `Error`, or the
  initializer is an error-constructor call.

Each record carries repo-relative `file`, `line`, `package`, and the resolved
`import_path` / `callee`.

## Determinism

- Input `.go` files are walked in lexicographic order; all output slices are
  sorted by `(file, line)` before marshalling.
- No timestamps, absolute paths, host, or environment data are written.
- A rerun produces a byte-identical artifact (verified: `cmp` identical).

## Provenance

`-source` and `-source-commit` are not independent. Before any scan, the tool
verifies that `-source` is a git work tree whose `HEAD` exactly equals
`-source-commit` and whose working tree is clean
(`git status --porcelain` empty). Generation fails hard on:

- `HEAD` != declared commit (different checkout),
- a dirty working tree (modified, staged, or untracked files),
- a missing `-source-commit`, or
- a non-git directory.

This guarantees the bytes scanned from disk are exactly the committed frozen
tree, so the artifact cannot claim a frozen base while a different tree was
scanned. At the frozen base no `.go` files are gitignored, so a clean tree
means the walked file set equals the committed set exactly.

## Run

```
cd zcode_docs/tools/ZSB-B15
go run . \
  -source <clean-frozen-source-checkout> \
  -out ../../artifacts/ZSB-B15/error_surface.json \
  -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
```

`<clean-frozen-source-checkout>` must be a clean checkout of
`f6f51dc66ed19dd08b32d64231741a7752e895d3` (e.g. `git worktree add --detach
<path> f6f51dc...`).

Output: `zcode_docs/artifacts/ZSB-B15/error_surface.json`.
