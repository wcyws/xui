# ZSB-B14 — Go directive inventory

Read-only inventory of Go compiler/build directives (`//go:<name>` line
comments such as `go:generate`, `go:embed`, `go:linkname`, `go:build`,
`go:inline`, …) across tracked Go files at a frozen git source-base commit.

## What it emits

`directives.csv` — one row per directive occurrence:

| column | meaning |
|---|---|
| `directive` | directive name, e.g. `go:embed` |
| `file` | repo-relative `*.go` path |
| `line` | 1-based line of the `//go:` comment |
| `arguments` | raw text following the directive on that line (trimmed) |

`run_report.json` — commit, input description, file/total counts, per-directive
counts, parse errors (if any), and the sha-256 of the CSV.

## Detection rule

Comments are parsed with `go/parser`. A `//` line comment is a directive when
its text matches `//go:<name>` with **no space** between `//` and `go:` and
`<name>` beginning with a letter — exactly the form the Go toolchain recognizes.
`// go:embed` (space), `//goinline` (no colon), block `/* */` comments and
ordinary comments are not directives. Arguments are captured verbatim and never
interpreted or executed.

## Determinism

- Input is fixed by the commit: `git -C <repo> ls-tree -r --name-only <commit>`
  filtered to `*.go`, content read via `git cat-file blob <commit>:<path>`.
- Output rows are sorted by `(file, line, directive)`; CSV uses LF endings.
- No timestamps, absolute paths, environment data, or working-tree reads.
- Build once (`go build`), run from any cwd: byte-identical output.

## Usage

```bash
go build -o zsb-b14 .                       # from this directory
./zsb-b14 -repo <git-dir> -commit <sha> -out <artifacts-dir>
```
