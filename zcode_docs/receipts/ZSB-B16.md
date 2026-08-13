# ZSB-B16 — Receipt (issue #355)

Go log-call inventory. Static AST facts only; no code execution, no secrets.
Dynamic values marked dynamic.

## Frozen inputs

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Module: `github.com/wcyws/xui` (go directive `go 1.25.0`)
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Scope: all `*.go` under the module root at the frozen base (149 files).

## Hashes

- Input `go_files_sha256`: `4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6a8b2f68654b33`
- Artifact `zcode_docs/artifacts/ZSB-B16/log_calls.json` sha256:
  `67dc613638d3f82718f4c7c4aecb112ef85b64dbd36bcbd1016fbb48a734c874`

## Output summary (counts)

- Total `log_calls`: 54
  - `event`: 12 (all in production files; 0 in test files)
  - `attr`: 2 (`slog.String`, `slog.Duration`)
  - `logger`: 24 (`slog.New` 8, `slog.Default` 9, `slog.NewTextHandler` 7)
  - `config`: 16 (`slog.SetDefault`, predominantly test-harness setup)
- Field keys: 29 literal, 0 dynamic.
- By event callee: `slog.DebugContext` 5, `slog.InfoContext` 3, `slog.Info` 2, `slog.Debug` 2.

## Detection rules (mechanical, in artifact `meta.detection_rules`)

- Calls recorded when the package identifier resolves to `log/slog` or `log`.
- Categories: event / attr / logger / config (verb lists in README).
- Field keys: attr first-arg; event/`With` alternating key positions after the message; non-literal marked dynamic.

## Verification

- Path allowlist: writes only under `zcode_docs/{tools,artifacts,receipts}/ZSB-B16/**` — OK.
- Artifact parses as JSON — OK.
- Determinism: second run byte-identical (`cmp -s`) — OK.
- `git diff --check` clean — OK.
- No absolute paths, host, timestamps, or env data in artifact.

## Allowed paths written

- `zcode_docs/tools/ZSB-B16/{go.mod,main.go,README.md}`
- `zcode_docs/artifacts/ZSB-B16/log_calls.json`
- `zcode_docs/receipts/ZSB-B16.md`

Exact PR head and `ZCODE_STATUS state=codex-review` are recorded on issue #355
and the PR. This task is not a Codex prerequisite and may be dropped freely.
