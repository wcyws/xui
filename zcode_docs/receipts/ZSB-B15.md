# ZSB-B15 — Receipt (issue #353)

Go error-surface index. Static AST facts only; no error-contract judgment.

This revision repairs the Codex `CODEX_ZCODE_REVIEW` finding (verdict
`changes-requested` on head `ceb0d506`): provenance is now bound to the actual
input — `-source` and `-source-commit` are verified against each other before
generation, so the scanned tree can never differ from the declared frozen base.

## Frozen inputs

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Module: `github.com/wcyws/xui` (go directive `go 1.25.0`)
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Scope: all `*.go` under the module root at the frozen base (149 files).
  No `vendor/` at the frozen base; `reference_projects/` has no `.go` files.
- Source is read via a clean checkout of the exact commit
  (`git worktree add --detach <frozen-checkout> f6f51dc...`), never the working
  repo. Product code is untouched.

## Provenance binding (the repair)

`main.go` now calls `verifyProvenance(sourceRoot, sourceCommit)` before any
scan. It requires, failing hard otherwise:

1. `git -C <source> rev-parse --is-inside-work-tree` → `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`; and
3. `git -C <source> status --porcelain` is empty (clean working tree).

`-source-commit` is now mandatory (empty → usage, exit 2). At the frozen base
no `.go` files are gitignored (`.gitignore` ignores only `/reference_projects/*`
and `.serena/`, neither containing `.go`), so a clean tree means the walked
file set equals the committed set exactly. The gate runs before any output is
written, so a rejected scan produces no artifact.

## Hashes

- Input `go_files_sha256` (sha256 over sorted `relpath\n<file-sha256>\n`):
  `4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6e8b2f68654b33`
- Artifact `zcode_docs/artifacts/ZSB-B15/error_surface.json` sha256:
  `52afd97a12d93b15d1604f871b14168aceffb1ddd57866154c592b213c92c38d`

Both unchanged from the prior head: the repair adds a verification gate only;
the scan/parse/emit path is byte-for-byte identical, so the recomputed facts
for `f6f51dc` stand.

## Output summary (counts, recomputed on the frozen tree)

- `errors_new_calls`: 258 (168 stdlib `errors`; 90 project
  `github.com/wcyws/xui/internal/contracts/errors`)
- `fmt_errorf_calls`: 47 (12 with `%w` in a literal format; 0 non-literal format)
- `unwrap_methods`: 9
- `exported_error_decls.types`: 8 (e.g. `DomainError`, `APIError`,
  `MappedError`, `MigrationError`, `BundleTargetValidationError`,
  `BundleInspectError`, `TestConfigError`)
- `exported_error_decls.vars`: 19 (sentinel `Err*` error vars)

Stdout: `ZSB-B15 files=149 errors_new=258 fmt_errorf=47 unwrap=9 types=8
vars=19 input_sha256=4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6e8b2f68654b33`

## Detection rules (mechanical, documented in artifact `meta.detection_rules`)

- `errors_new`: `<pkg>.New` where `pkg` resolves to import path `errors` or ending `/errors`.
- `fmt_errorf`: `<fmt>.Errorf`; `%w` counted only for literal string formats.
- `unwrap`: any `FuncDecl` named `Unwrap`.
- `exported type`: exported type whose name ends in `Error` or whose type expr is exactly builtin `error`.
- `exported var`: exported var whose name starts with `Err`, or type is `error`/ends `Error`, or init is an error-constructor call.

## Verification

Fresh run against a clean checkout of `f6f51dc` (a throwaway
`git worktree add --detach <frozen-checkout> f6f51dc66ed19dd08b32d64231741a7752e895d3`
outside the repo; verified `HEAD=f6f51dc...` and `git status --porcelain` empty):

```
cd zcode_docs/tools/ZSB-B15
go run . -source <frozen-checkout> \
  -out ../../artifacts/ZSB-B15/error_surface.json \
  -source-commit f6f51dc66ed19dd08b32d64231741a7752e895d3
```

- Build: `go build ./...` clean; `go vet ./...` clean.
- Path allowlist (`git diff --name-only ceb0d506..HEAD`): only
  `zcode_docs/{tools,artifacts,receipts}/ZSB-B15/**` — OK.
- `git diff --check` clean — OK.
- Artifact parses as JSON (`python3 json.load`, 149 files, counts above) — OK.
- No absolute paths, host, timestamps, or env data in artifact.

### Reproducibility (two runs, byte-identical)

Run 1 wrote the repo artifact; run 2 wrote an independent copy in a separate
output path. `cmp -s` reported identical; all three sha256 values match:

```
52afd97a12d93b15d1604f871b14168aceffb1ddd57866154c592b213c92c38d  error_surface.json   (run 1, repo artifact)
52afd97a12d93b15d1604f871b14168aceffb1ddd57866154c592b213c92c38d  run2 independent copy
52afd97a12d93b15d1604f871b14168aceffb1ddd57866154c592b213c92c38d  run1 saved copy
```

### Mismatch rejection (mismatch trees constructed outside the repo, never inside)

| Case | Tree | Result |
| --- | --- | --- |
| dirty tracked file | `HEAD=f6f51dc`, `internal/contracts/errors/errors.go` modified | `provenance: working tree not clean; must exactly match commit f6f51dc...: M internal/contracts/errors/errors.go` → exit 1 |
| wrong HEAD | `HEAD=1365cf828...` (parent of frozen) | `provenance: HEAD 1365cf828... does not match declared source-commit f6f51dc...` → exit 1 |
| missing commit | `-source-commit` omitted | `usage: zsb-b15-gen ...` → exit 2 |
| non-git dir | a plain directory with no `.git` | `provenance: <source> is not a git work tree ...` → exit 1 |

No output artifact is written in any rejected case (the gate runs before any
scan/write). This proves a caller cannot scan a different/dirty tree while the
artifact claims the frozen base `f6f51dc`.

## Allowed paths written

- `zcode_docs/tools/ZSB-B15/go.mod`
- `zcode_docs/tools/ZSB-B15/main.go`
- `zcode_docs/tools/ZSB-B15/README.md`
- `zcode_docs/artifacts/ZSB-B15/error_surface.json`
- `zcode_docs/receipts/ZSB-B15.md`

Exact PR head and `ZCODE_STATUS state=codex-review` are recorded on issue #353
and the PR. This task is not a Codex prerequisite and may be dropped freely.
