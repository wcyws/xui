# ZSB-B15 — Receipt (issue #353)

Go error-surface index. Static AST facts only; no error-contract judgment.

## Frozen inputs

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Module: `github.com/wcyws/xui` (go directive `go 1.25.0`)
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Scope: all `*.go` under the module root at the frozen base (149 files).
  No `vendor/` at the frozen base; `reference_projects/` has no `.go` files.

## Hashes

- Input `go_files_sha256` (sha256 over sorted `relpath\n<file-sha256>\n`):
  `4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6a8b2f68654b33`
- Artifact `zcode_docs/artifacts/ZSB-B15/error_surface.json` sha256:
  `52afd97a12d93b15d1604f871b14168aceffb1ddd57866154c592b213c92c38d`

## Output summary (counts)

- `errors_new_calls`: 258 (168 stdlib `errors`; 90 project `internal/contracts/errors`)
- `fmt_errorf_calls`: 47 (12 with `%w` in a literal format; 0 non-literal format)
- `unwrap_methods`: 9
- `exported_error_decls.types`: 8 (e.g. `DomainError`, `APIError`, `MappedError`, `MigrationError`, `BundleTargetValidationError`, `BundleInspectError`, `TestConfigError`)
- `exported_error_decls.vars`: 19 (sentinel `Err*` error vars)

## Detection rules (mechanical, documented in artifact `meta.detection_rules`)

- `errors_new`: `<pkg>.New` where `pkg` resolves to import path `errors` or ending `/errors`.
- `fmt_errorf`: `<fmt>.Errorf`; `%w` counted only for literal string formats.
- `unwrap`: any `FuncDecl` named `Unwrap`.
- `exported type`: exported type whose name ends in `Error` or whose type expr is exactly builtin `error`.
- `exported var`: exported var whose name starts with `Err`, or type is `error`/ends `Error`, or init is an error-constructor call.

## Verification

- Path allowlist: writes only under `zcode_docs/{tools,artifacts,receipts}/ZSB-B15/**` — OK.
- Artifact parses as JSON (`python3 json.load`) — OK.
- Determinism: second run byte-identical (`cmp -s`) — OK.
- `git diff --check` clean — OK (see commit).
- No absolute paths, host, timestamps, or env data in artifact.

## Allowed paths written

- `zcode_docs/tools/ZSB-B15/go.mod`
- `zcode_docs/tools/ZSB-B15/main.go`
- `zcode_docs/tools/ZSB-B15/README.md`
- `zcode_docs/artifacts/ZSB-B15/error_surface.json`
- `zcode_docs/receipts/ZSB-B15.md`

Exact PR head and `ZCODE_STATUS state=codex-review` are recorded on issue #353
and the PR. This task is not a Codex prerequisite and may be dropped freely.
