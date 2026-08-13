# ZSB-B19 receipt — Go module dependency graph

- **Issue:** https://github.com/wcyws/xui/issues/359 · **Task:** `ZSB-B19` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable

`tools/ZSB-B19/gen/main.go` — a deterministic, stdlib-only generator that hand-parses
`go.mod` (`golang.org/x/mod/modfile` is not a project dependency and go.mod/go.sum must
not be modified), records root/go-directive/direct/indirect/replace/exclude plus the
go.sum anchor, then runs `go list -m -json all` with caches kept in temp dirs outside
the repo and `-mod=readonly` (go.mod/go.sum never modified). Only environment-independent
module fields are recorded (Path, Version, Time, Indirect, Main, GoVersion, Sum);
`Dir`/`GoMod`/`GoModSum` cache paths are deliberately excluded for determinism.
`tools/ZSB-B19/run.sh` builds the generator and writes `depgraph.json` + `depgraph.md`.

## Inputs (read-only, anchored to source base)

| path | git blob sha1 |
|---|---|
| `go.mod`  | `76cdcbd3e4c3633ccb6d10cd93fea1f218666169` |
| `go.sum`  | `0aacdab14534f51600c6d4619ff12883706a9a44` (53 lines) |

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B19/depgraph.json` | `5deaf02d3643498154ac49e101337667472de9a58359955156d97fa38711cac2` |
| `artifacts/ZSB-B19/depgraph.md`  | `432527ad452a6f531fa0fe784d0268f3075e76320bda676990a010167d972475` |

## Tool sources

| file | git blob sha1 |
|---|---|
| `tools/ZSB-B19/gen/main.go` | `441636baef590a46f903e0ec89f756b23d8d8efd` |
| `tools/ZSB-B19/run.sh`      | `fb2b8c08283f88dcce5934a1734a3d65c3c1835e` |

## Minimum proof

Module graph at source base `f6f51dc`:

- **Root:** `github.com/wcyws/xui`, go directive `1.25.0`, no `toolchain` directive.
- **Direct (2, from go.mod):** `golang.org/x/crypto v0.53.0`, `modernc.org/sqlite v1.54.0`.
- **Indirect declared in go.mod (9):** `github.com/dustin/go-humanize v1.0.1`, `github.com/google/uuid v1.6.0`, `github.com/mattn/go-isatty v0.0.20`, `github.com/ncruces/go-strftime v1.0.0`, `github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec`, `golang.org/x/sys v0.46.0`, `modernc.org/libc v1.74.1`, `modernc.org/mathutil v1.7.1`, `modernc.org/memory v1.11.0`.
- **Replace:** none. **Exclude:** none.
- **Full resolved graph:** 30 modules via `go list -m -json all` (1 main + 2 direct + 27 transitive indirect), each with Path/Version/Time/Indirect/Main/GoVersion/Sum.

### Verification (go.mod vs `go list -m -json all`)

- root path match: **yes**
- go version match: **yes**
- direct set match: **yes** (go.mod direct count 2 == resolved direct count 2)
- go.mod indirect (9) covered by resolved graph: **yes** (resolved indirect count 27; the 9 declared are a subset of the full transitive closure)
- no license, vulnerability, or upgrade analysis (out of scope).

## Validation

- **Determinism:** three runs (repo root, repeat, and an unrelated temp cwd) produce byte-identical `depgraph.json`/`depgraph.md` (`diff` empty → `DET_OK`). Output sorted; only stable module fields recorded; no timestamps/abs paths/cache paths.
- **Read-only:** `go list` run with `-mod=readonly` and temp `GOMODCACHE`/`GOCACHE`; `git status` of `go.mod`/`go.sum` clean afterward.
- **Path allowlist:** all 4 committed files under `zcode_docs/{tools,artifacts}/ZSB-B19/**`; nothing else touched.
- **Artifact parse:** `depgraph.json` valid JSON.
- **git diff --check:** clean. **gofmt:** clean.

## Permanent exclusions honoured

No writes to `main`, `docs/**`, product code, `cmd/**`, `internal/**`, `migrations/**`, `web/**`, `go.mod`/`go.sum`, `.github/**`, Codex/PM branches, or another task directory. No architecture/ownership/schema/contract/readiness/security/coverage/mainline conclusions. Never a Codex prerequisite.

```
ZCODE_STATUS state=codex-review issue=359 branch=zcode/ZSB-B19-go-module-dependency-graph pr=<pending> head=<pending> blocked_by=none
```
