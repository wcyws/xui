# ZSB-B14 receipt — Go directive inventory

- **Issue:** <https://github.com/wcyws/xui/issues/352> · **Task:** `ZSB-B14` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable

`tools/ZSB-B14/main.go` (+ `go.mod`, `README.md`) — inventories Go compiler/build
directives (`//go:<name>` line comments) across tracked `*.go` files at the
frozen source-base commit.

Output columns (`artifacts/ZSB-B14/directives.csv`):
`directive,file,line,arguments`.

## Detection rule

Comments are parsed with `go/parser`. A `//` line comment is recorded when it
matches `//go:<name>` with no space between `//` and `go:` and `<name>` starting
with a letter — the form the Go toolchain recognizes. The `directive` field is
`go:<name>`; `arguments` is the raw text following the directive on that line,
trimmed, captured verbatim. Directives are never executed and never interpreted.

## Input

- Tracked `*.go` files enumerated by
  `git -C <repo> ls-tree -r --name-only f6f51dc` filtered to `*.go`.
- Content read via `git cat-file blob f6f51dc:<path>` — working tree never read.

## Determinism / cwd-independence proof

Binary built once (`go build`), then run from two unrelated cwds:

| cwd | go files | directives | `directives.csv` sha-256 |
|---|---|---|---|
| `/tmp` | 149 | 0 | `66c5abf1046b27a315efa82012a4b463ead5e29bab61dabed4d96a8a8142520c` |
| `/root` | 149 | 0 | `66c5abf1046b27a315efa82012a4b463ead5e29bab61dabed4d96a8a8142520c` |

`diff -r` of the two output directories: identical. No timestamps, absolute
paths, or environment data in any artifact.

## Scanner correctness proof (synthetic fixture)

Because the frozen base has zero directives, the scanner was also validated on a
throwaway git fixture:

| fixture line | emitted row |
|---|---|
| `//go:build linux` | `go:build,d.go,1,linux` |
| `//go:generate go run gen.go` | `go:generate,d.go,5,go run gen.go` |
| `//go:embed assets/*.tmpl` | `go:embed,d.go,6,assets/*.tmpl` |
| `//go:linkname now timeNow` | `go:linkname,d.go,9,now timeNow` |
| `// go:embed ignored.go` (space) | — (not a directive) |
| `// and a plain comment` | — |
| `//goinline` (no colon) | — |

All four recognized directives are captured with their raw arguments; the
non-directive comments are correctly ignored.

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B14/directives.csv` | `66c5abf1046b27a315efa82012a4b463ead5e29bab61dabed4d96a8a8142520c` |
| `artifacts/ZSB-B14/run_report.json` | `9abb635258326b86c42c61480491cf70c3c70ee19b62041da414b0ee229c6075` |

## Minimum proof

- 149 tracked `*.go` files scanned; **0 directives** (run_report.json).
  Independent `git grep '//go:'` at f6f51dc confirms zero matches across all
  `*.go` files.
- CSV parses: header only, zero data rows; zero parse errors.
- Two cwd runs byte-identical (sha-256 above).
- Scanner correctness demonstrated on a synthetic fixture (table above).
- Path allowlist satisfied: writes only under
  `zcode_docs/{tools,artifacts}/ZSB-B14/**` and this receipt.
- `git diff --check`: clean.

## Permanent exclusions honored

No modification of `main`, `docs/**`, product code, migrations, dependencies,
workflows, Codex/PM branches, or another task directory. No directive executed
or interpreted. No architecture/ownership/schema/contract/readiness/completion/
security/compliance/legal/coverage/priority conclusions.

```
ZCODE_STATUS state=codex-review issue=352 branch=zcode/ZSB-B14-directive-inventory pr=<pending> head=<pending> blocked_by=none
```
