# ZSB-B17 receipt — xnode static command and flag index

- **Issue:** https://github.com/wcyws/xui/issues/358 · **Task:** `ZSB-B17` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable

`tools/ZSB-B17/gen/main.go` — a deterministic `go/parser` + `go/ast` generator that
parses `cmd/xnode` (non-test) read-only and records command dispatch, aliases,
flag registrations, defaults, usage strings, help text and the version default
with repo-relative `file:line` anchors. It executes nothing, writes nothing to
the source tree, and reads source via the AST only. `tools/ZSB-B17/run.sh` builds
the stdlib-only generator and writes `index.json` + `index.md` into the artifacts
directory.

## Inputs (read-only, anchored to source base)

| path | git blob sha1 |
|---|---|
| `cmd/xnode/bootstrap.go` | `180818ca1d2b0ea0b50d0a914bb435a4e693e13e` |
| `cmd/xnode/version.go`   | `6000fa7a651145993ea9c7a48f61d8ccca783831` |
| `cmd/xnode/cli_test.go`  | `86d5a090111ea36bc9a9959d18dc59c8c6132a64` (not parsed; excluded as `_test.go`) |

The generator was verified against the working tree, which is byte-identical to
`f6f51dc` for these paths (`git diff f6f51dc HEAD -- cmd/xnode go.mod go.sum` is empty).

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B17/index.json` | `db6431fa72e9f55b3df669b773e3c12e5331d3e96cc63a4447df31b1ae0aa499` |
| `artifacts/ZSB-B17/index.md`  | `9d922356ddf97390fa1214ad365719d967e5eed2dc640b884f8979d9b6a684de` |

## Tool sources

| file | git blob sha1 |
|---|---|
| `tools/ZSB-B17/gen/main.go` | `0a83575c1f7bfbe127ae931d6d86216f3ff02d47` |
| `tools/ZSB-B17/run.sh`      | `8275503fda6b83dc4d757c108a74a6c2ca60779f` |

## Minimum proof

Static literal index extracted from the AST:

- **6 dispatch cases** in the `run()` switch (`version`, `help`, `detect`, `init`, `bootstrap`, `upgrade`) with aliases for `version` (`-v`, `--version`) and `help` (`-h`, `--help`); each anchored to `cmd/xnode/version.go:54-66`.
- **3 flag sets**: `detect` (literal, `cmd/xnode/bootstrap.go:18`), `upgrade` (literal, `cmd/xnode/bootstrap.go:84`), and one **dynamic-named** set whose name is the `command` parameter of `parseInitConfig` (`cmd/xnode/bootstrap.go:58`); its runtime values `bootstrap|init` are derived from the `cmdInitNamed("init"|"bootstrap", …)` call literals and shared by the `init`/`bootstrap` commands.
- **9 flag registrations** (8 on the shared init/bootstrap set + 1 on `upgrade`), each with name/type/default/usage and `file:line`; e.g. `-node-id` string `""` "authoritative exact Node ID (required)" at `cmd/xnode/bootstrap.go:64`, `-dry-run` bool `false` at `:63`, `-json` bool `false` at `:67`, `upgrade -agent-binary` string `""` at `:85` (runtime-required).
- **Help text** captured as the `printUsage` raw string literal (`cmd/xnode/version.go:74`).
- **Version default** `var xnodeVersion = "0.0.0-dev"` (`cmd/xnode/version.go:30`).

Dynamic / non-literal values are recorded explicitly (not guessed): the
init/bootstrap flagset name is a parameter; `xnodeVersion` is a build-time
constant overridden via `-ldflags`; runtime output (detected environment,
generated node IDs) is intentionally not indexed. No public contract is claimed.

## Validation

- **Determinism:** two consecutive runs + a run from an unrelated temp cwd produce byte-identical `index.json`/`index.md` (`diff` empty → `DET_OK`). Output is sorted and contains no timestamps, absolute paths or environment data. Source-file line counts use a `wc -l`-accurate helper (bootstrap.go=150, version.go=83).
- **Path allowlist:** all 4 committed files are under `zcode_docs/tools/ZSB-B17/**` or `zcode_docs/artifacts/ZSB-B17/**` (verified via `git status -uall`); no other paths touched.
- **Artifact parse:** `index.json` is valid JSON (`json.load` ok).
- **git diff --check:** clean.
- **gofmt:** generator is `gofmt`-clean; building the gofmt'd source reproduces the committed artifact hashes exactly.

## Permanent exclusions honoured

No writes to `main`, `docs/**`, product code, `cmd/**`, `internal/**`, `migrations/**`, `web/**`, `go.mod`/`go.sum`, `.github/**`, Codex/PM branches, or another task directory. No architecture/ownership/schema/contract/readiness/security/coverage/mainline conclusions. Never a Codex prerequisite.

```
ZCODE_STATUS state=codex-review issue=358 branch=zcode/ZSB-B17-xnode-command-flag-index pr=<pending> head=<pending> blocked_by=none
```
