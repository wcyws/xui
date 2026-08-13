# ZSB-B18 — Receipt (issue #356)

Go source-test pairing map. Mechanical production-file/symbol to nearby-test
navigation; empty stays empty; no coverage judgment.

## Frozen inputs

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Module: `github.com/wcyws/xui` (go directive `go 1.25.0`)
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Scope: all `*.go` under the module root at the frozen base (149 files).

## Hashes

- Input `go_files_sha256`: `4ea8044c0c13f179c61e1281542fc2b9134e7d6407eea7aa1a6a8b2f68654b33`
- Artifact `zcode_docs/artifacts/ZSB-B18/source_test_pairing.json` sha256:
  `e775c588e62d93394850265ec1e44b9c34d0ba1ba8eed78146162ff64a78f5cb`

## Output summary (counts)

- Packages (dirs with `.go`): 26
- Production files: 81; Test files: 68
- Production symbols: 808; referenced by name token in a nearby test: 398
- `production_files_without_tests`: 3
  (`migrations/controller/core/doc.go`, `migrations/controller/core/metadata.go`,
  `migrations/node/core/metadata.go`)
- `test_only_files`: 0

## Detection rules (mechanical, in artifact `meta.detection_rules`)

- Pairing: a production file's nearby tests = all `*_test.go` in the same directory.
- Symbols: top-level `func`, `method` (+receiver type), `type`, `var`, `const`.
- Reference: name token appears as any `ast.Ident` (incl. selector names) in a
  test file; incidental matches possible; no coverage judgment.

## Verification

- Path allowlist: writes only under `zcode_docs/{tools,artifacts,receipts}/ZSB-B18/**` — OK.
- Artifact parses as JSON; no `null` array fields — OK.
- Determinism: second run byte-identical (`cmp -s`) — OK.
- `git diff --check` clean — OK.
- No absolute paths, host, timestamps, or env data in artifact.

## Allowed paths written

- `zcode_docs/tools/ZSB-B18/{go.mod,main.go,README.md}`
- `zcode_docs/artifacts/ZSB-B18/source_test_pairing.json`
- `zcode_docs/receipts/ZSB-B18.md`

Exact PR head and `ZCODE_STATUS state=codex-review` are recorded on issue #356
and the PR. This task is not a Codex prerequisite and may be dropped freely.
