# ZSB-B13 — Go build-constraint inventory

Read-only inventory of `//go:build` constraints on tracked Go files at a frozen
git source-base commit.

## What it emits

`build_constraints.csv` — one row per tracked `*.go` file, listing both
constrained and unconstrained files:

| column | meaning |
|---|---|
| `file` | repo-relative `*.go` path |
| `constraint` | raw `//go:build` expression text go/build applies (empty = unconstrained) |

`run_report.json` — commit, input description, file/constrained counts, the
distinct constraints and how many files use each, parse errors (if any), and the
sha-256 of the CSV.

## Extraction rule

The constraint is extracted with the same algorithm `go/build` uses
(`go/build.parseFileHeader`): the file's leading run of `//` line-comments and
blank lines is scanned until the first non-blank, non-`//` line (typically the
`package` clause). The first `//go:build` line found in that run — identified
with `go/build/constraint.IsGoBuild` — is the constraint go/build applies. This
correctly honors a constraint separated from the package clause by a doc comment
(and errors on multiple `//go:build` lines, as go/build does).

Constraints are reported verbatim; they are **never evaluated**. No GOOS/GOARCH
or compatibility decision is made.

## Determinism

- Input is fixed by the commit: `git -C <repo> ls-tree -r --name-only <commit>`
  filtered to `*.go`, content read via `git cat-file blob <commit>:<path>`.
- Output rows are sorted by `file`; CSV uses LF endings.
- No timestamps, absolute paths, environment data, or working-tree reads.
- Build once (`go build`), run from any cwd: byte-identical output.

## Usage

```bash
go build -o zsb-b13 .                       # from this directory
./zsb-b13 -repo <git-dir> -commit <sha> -out <artifacts-dir>
```
