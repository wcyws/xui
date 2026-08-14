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

## Provenance binding (repair of Codex review P2)

The recorded source commit and the scanned tree are never independent. `run.sh`
performs the binding **before** scanning, and the generator refuses missing
provenance:

1. `run.sh <repo-root>` requires an explicit repo-root (the previous hard-coded
   default that pointed at a host-specific checkout was removed — it was the root
   cause of the unbound provenance, since the recorded commit was a constant
   independent of whichever tree was actually scanned).
2. It verifies `<repo-root>` is a git work tree, that `git status --porcelain` is
   empty (clean checkout), and that `rev-parse HEAD` equals the frozen base
   `f6f51dc66ed19dd08b32d64231741a7752e895d3`. Any failure exits non-zero.
3. It passes the **verified** `HEAD` as `-source-base` (single source of truth),
   so the artifact records the commit the runner actually scanned.
4. `gen/main.go` additionally exits non-zero if `-source-base` is empty
   (missing-provenance guard).

Because the scan reads the clean tree at `HEAD == f6f51dc`, the per-file git blob
sha1 anchors recorded in the artifact are exactly the blobs of `f6f51dc` (verified
below), so the artifact can never claim `f6f51dc` while a different tree was read.

## Inputs (read-only, anchored to source base)

The artifact was regenerated on a **clean clone checked out at the exact frozen
tree** `f6f51dc` (a fresh throwaway `git clone` of the repo, then
`git checkout f6f51dc66ed19dd08b32d64231741a7752e895d3`; `status --porcelain`
empty, `rev-parse HEAD == f6f51dc`). It was not scanned against the mutable
working tree.

| path | git blob sha1 | lines |
|---|---|---|
| `cmd/xnode/bootstrap.go` | `180818ca1d2b0ea0b50d0a914bb435a4e693e13e` | 150 |
| `cmd/xnode/version.go`   | `6000fa7a651145993ea9c7a48f61d8ccca783831` | 83 |
| `cmd/xnode/cli_test.go`  | `86d5a090111ea36bc9a9959d18dc59c8c6132a64` (not parsed; excluded as `_test.go`) | — |

Independence proof — the recorded blob sha1s equal `git ls-tree f6f51dc`:

```
$ git ls-tree f6f51dc -- cmd/xnode/bootstrap.go cmd/xnode/version.go
100644 blob 180818ca1d2b0ea0b50d0a914bb435a4e693e13e	cmd/xnode/bootstrap.go
100644 blob 6000fa7a651145993ea9c7a48f61d8ccca783831	cmd/xnode/version.go
$ wc -l cmd/xnode/bootstrap.go cmd/xnode/version.go   # on the f6f51dc checkout
150 cmd/xnode/bootstrap.go
 83 cmd/xnode/version.go
```

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B17/index.json` | `db6431fa72e9f55b3df669b773e3c12e5331d3e96cc63a4447df31b1ae0aa499` |
| `artifacts/ZSB-B17/index.md`  | `9d922356ddf97390fa1214ad365719d967e5eed2dc640b884f8979d9b6a684de` |

## Tool sources

| file | git blob sha1 |
|---|---|
| `tools/ZSB-B17/gen/main.go` | `df4593174de8357023cc8c17016f759a568d8fdd` |
| `tools/ZSB-B17/run.sh`      | `3ed79884461e49da2d2dd8b71968346b110673a6` |

## Minimum proof

Static literal index extracted from the AST (recomputed on `f6f51dc`):

- **6 dispatch cases** in the `run()` switch (`version`, `help`, `detect`, `init`, `bootstrap`, `upgrade`) with aliases for `version` (`-v`, `--version`) and `help` (`-h`, `--help`); each anchored to `cmd/xnode/version.go:54-66`.
- **3 flag sets**: `detect` (literal, `cmd/xnode/bootstrap.go:18`), `upgrade` (literal, `cmd/xnode/bootstrap.go:84`), and one **dynamic-named** set whose name is the `command` parameter of `parseInitConfig` (`cmd/xnode/bootstrap.go:58`); its runtime values `bootstrap|init` are derived from the `cmdInitNamed("init"|"bootstrap", …)` call literals and shared by the `init`/`bootstrap` commands.
- **9 flag registrations** (8 on the shared init/bootstrap set + 1 on `upgrade`), each with name/type/default/usage and `file:line`; e.g. `-node-id` string `""` "authoritative exact Node ID (required)" at `cmd/xnode/bootstrap.go:64`, `-dry-run` bool `false` at `:63`, `-json` bool `false` at `:67`, `upgrade -agent-binary` string `""` at `:85` (runtime-required).
- **Help text** captured as the `printUsage` raw string literal (`cmd/xnode/version.go:74`).
- **Version default** `var xnodeVersion = "0.0.0-dev"` (`cmd/xnode/version.go:30`).

Dynamic / non-literal values are recorded explicitly (not guessed): the
init/bootstrap flagset name is a parameter; `xnodeVersion` is a build-time
constant overridden via `-ldflags`; runtime output (detected environment,
generated node IDs) is intentionally not indexed. No public contract is claimed.

## Mismatch / missing-provenance rejection (fresh-verified)

`./run.sh <root> <out>` exits non-zero with a clear message in every failing case
(all mismatch trees were ephemeral throwaway checkouts, never committed):

| case | input | result |
|---|---|---|
| HEAD mismatch | clean checkout at `c02a51f6` | `run.sh: HEAD (c02a51f6…) != frozen source base (f6f51dc…); checkout f6f51dc… first` → exit 1 |
| dirty tree | `f6f51dc` checkout with one appended line in `cmd/xnode/version.go` | `run.sh: … dirty working tree; require a clean checkout of f6f51dc…` → exit 1 |
| missing provenance | `gen …` invoked without `-source-base` | `gen: -source-base is required (provenance must be bound to the scanned tree)` → exit 2 |
| not a git repo | plain directory (no `.git`) | `run.sh: … is not a git work tree` → exit 1 |

## Determinism (two-run byte-identical)

Two runs of `./run.sh <frozen-root> <out>` — one from the tool directory, one
from an unrelated working directory — into two separate output directories
produce byte-identical files (`diff` empty):

```
$ sha256sum <outA>/index.json <outA>/index.md
db6431fa72e9f55b3df669b773e3c12e5331d3e96cc63a4447df31b1ae0aa499  <outA>/index.json
9d922356ddf97390fa1214ad365719d967e5eed2dc640b884f8979d9b6a684de  <outA>/index.md
$ sha256sum <outB>/index.json <outB>/index.md
db6431fa72e9f55b3df669b773e3c12e5331d3e96cc63a4447df31b1ae0aa499  <outB>/index.json
9d922356ddf97390fa1214ad365719d967e5eed2dc640b884f8979d9b6a684de  <outB>/index.md
```

Both equal the committed artifact sha-256 above. Output is sorted and contains no
timestamps, absolute paths or environment data; source-file line counts use a
`wc -l`-accurate helper (bootstrap.go=150, version.go=83).

## Validation

- **Path allowlist:** `git diff --name-only c02a51f6..HEAD` and `git status -uall` list only `tools/ZSB-B17/gen/main.go` and `tools/ZSB-B17/run.sh`, both under `zcode_docs/tools/ZSB-B17/**`. No other paths touched; no stray build artifacts committed.
- **Artifact parse:** `index.json` is valid JSON (`json.load` ok; meta.source_files blob sha1s/lines match `git ls-tree`/`wc -l`).
- **git diff --check:** clean.
- **gofmt:** `gofmt -l gen/main.go` is empty (clean); the generator builds (`go build ./...`).

## Permanent exclusions honoured

No writes to `main`, `docs/**`, product code, `cmd/**`, `internal/**`, `migrations/**`, `web/**`, `go.mod`/`go.sum`, `.github/**`, Codex/PM branches, or another task directory. No architecture/ownership/schema/contract/readiness/security/coverage/mainline conclusions. Never a Codex prerequisite.

The `head=` recorded below is the **reviewed delivery head**
`c32ff20590a430170870c2ca2c51889a90930c31` — the functional content Codex
reviewed. This commit is a receipt-only correction (it changes no tool or
artifact blob); its own SHA, the **final receipt head**, is reported in the
Issue `ZCODE_STATUS state=check-pending` line.

```
ZCODE_STATUS state=codex-review issue=358 branch=zcode/ZSB-B17-xnode-command-flag-index pr=386 head=c32ff20590a430170870c2ca2c51889a90930c31 blocked_by=none
```
