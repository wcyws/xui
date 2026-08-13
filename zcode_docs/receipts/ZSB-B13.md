# ZSB-B13 receipt — Go build-constraint inventory

- **Issue:** <https://github.com/wcyws/xui/issues/354> · **Task:** `ZSB-B13` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable

`tools/ZSB-B13/main.go` (+ `go.mod`, `README.md`) — inventories `//go:build`
constraints on tracked `*.go` files at the frozen source-base commit.

Output columns (`artifacts/ZSB-B13/build_constraints.csv`): `file,constraint`
(empty `constraint` = unconstrained). Both constrained and unconstrained files
are listed.

## Extraction rule (go/build semantics)

Constraint extraction mirrors `go/build.parseFileHeader`: scan the file's
leading run of `//` line-comments and blank lines (ending at the first
non-blank, non-`//` line, i.e. the package clause) and take the first
`//go:build` line found there — identified with
`go/build/constraint.IsGoBuild`. This honors a constraint separated from the
package clause by a doc comment, and errors on multiple `//go:build` lines, as
go/build does. Constraints are reported verbatim and **never evaluated**; no
GOOS/GOARCH/compatibility decision is made.

## Input

- Tracked `*.go` files enumerated by
  `git -C <repo> ls-tree -r --name-only f6f51dc` filtered to `*.go`.
- Content read via `git cat-file blob f6f51dc:<path>` — working tree never read.

## Determinism / cwd-independence proof

Binary built once (`go build`), then run from two unrelated cwds:

| cwd | go files | constrained | `build_constraints.csv` sha-256 |
|---|---|---|---|
| `/tmp` | 149 | 0 | `9591017e9b1a8dd72ed20c482bf4fa1a47c7e77406bc9129fda240632d5bc817` |
| `/root` | 149 | 0 | `9591017e9b1a8dd72ed20c482bf4fa1a47c7e77406bc9129fda240632d5bc817` |

`diff -r` of the two output directories: identical. No timestamps, absolute
paths, or environment data in any artifact.

## Extractor correctness proof (synthetic fixture)

Because the frozen base has zero constraints, the extractor was also validated
against a throwaway git fixture (`//go:build` cases go/build accepts/rejects):

| fixture file | header | emitted constraint |
|---|---|---|
| `constrained.go` | `//go:build linux && amd64` then blank, then package | `linux && amd64` |
| `notwin.go` | `//go:build !windows`, blank, doc comment, package | `!windows` (caught despite doc comment between) |
| `unconstrained.go` | no constraint | (empty) |
| `multi.go` | two `//go:build` lines | (empty) + `parse_errors: ["multi.go: multiple //go:build comments"]` |

This matches go/build: a constraint in the leading comment run is honored even
when a package doc comment follows, and multiple `//go:build` lines are an error.

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B13/build_constraints.csv` | `9591017e9b1a8dd72ed20c482bf4fa1a47c7e77406bc9129fda240632d5bc817` |
| `artifacts/ZSB-B13/run_report.json` | `c93a4ce7c91b89a616d0d8b2932917a80e63ae68e861eaf9169c99d4148a88aa` |

## Minimum proof

- 149 tracked `*.go` files inventoried; **0 constrained, 149 unconstrained**
  (run_report.json). Independent `git grep '//go:build'` at f6f51dc confirms
  zero matches.
- CSV parses: header + 149 two-column rows; zero parse errors.
- Two cwd runs byte-identical (sha-256 above).
- Extractor correctness demonstrated on a synthetic fixture (table above).
- Path allowlist satisfied: writes only under
  `zcode_docs/{tools,artifacts}/ZSB-B13/**` and this receipt.
- `git diff --check`: clean.

## Permanent exclusions honored

No modification of `main`, `docs/**`, product code, migrations, dependencies,
workflows, Codex/PM branches, or another task directory. No constraint
evaluation or compatibility decision. No architecture/ownership/schema/
contract/readiness/completion/security/compliance/legal/coverage/priority
conclusions.

```
ZCODE_STATUS state=codex-review issue=354 branch=zcode/ZSB-B13-build-constraint-inventory pr=<pending> head=<pending> blocked_by=none
```
