# ZSB-B12 — Go Test/Benchmark/Fuzz/Example inventory

Read-only inventory of Go test-suite functions declared in tracked `*_test.go`
files at a frozen git source-base commit.

## What it emits

`test_inventory.csv` — one row per top-level function declaration whose name
matches the `go test` prefix rule, with columns:

| column | meaning |
|---|---|
| `kind` | `Test` / `Benchmark` / `Fuzz` / `Example` |
| `name` | declared function name (verbatim) |
| `file` | repo-relative `*_test.go` path |
| `line` | 1-based line of the `func` keyword |

`run_report.json` — commit, input description, file/row/kind counts, parse
errors (if any), and the sha-256 of the CSV.

## Classification rule

A package-level function (no receiver) is classified when its name has one of
the prefixes `Test`, `Benchmark`, `Fuzz`, `Example` and the character after the
prefix is absent or not an ASCII lowercase letter — exactly the rule
`go help testfunc` documents. Every match is emitted as its own row; duplicate
and dynamic facts are preserved (no de-duplication, no execution).

## Determinism

- Input is fixed by the commit: `git -C <repo> ls-tree -r --name-only <commit>`
  filtered to `*_test.go`, content read via `git cat-file blob <commit>:<path>`.
- Output rows are sorted by `(file, line, kind, name)`; CSV uses LF endings.
- No timestamps, absolute paths, environment data, or working-tree reads.
- Build once (`go build`), run from any cwd: byte-identical output.

## Usage

```bash
go build -o zsb-b12 .                       # from this directory
./zsb-b12 -repo <git-dir> -commit <sha> -out <artifacts-dir>
```

`-repo` may be `/work/xui`, the sidecar worktree, or any git directory whose
object store contains the commit.
