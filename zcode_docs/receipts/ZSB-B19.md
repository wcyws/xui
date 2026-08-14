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

**Provenance binding (repair 2026-08-14):** the runner takes an explicit
`<repo-root>` (no default) and the generator verifies, before anything is read
or generated, that `-src` is a clean git checkout whose HEAD is exactly the
declared frozen source base. Missing `-source-base` or any HEAD/working-tree
mismatch fails hard, so the recorded `meta.source_base` is always the commit
that was actually scanned.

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
| `tools/ZSB-B19/gen/main.go` | `2e02c0bf25ed03babb4a530e9a9c78a0c6b96851` |
| `tools/ZSB-B19/run.sh`      | `6b21caf5508dba36e66e451eaa45f9e898b1dbf9` |

## Provenance binding proofs (2026-08-14)

All negative paths fail hard before generation; no artifacts are written on failure.

- **Frozen checkout:** `git worktree add --detach /tmp/zsb19-frozen f6f51dc66ed19dd08b32d64231741a7752e895d3` → `rev-parse HEAD` = `f6f51dc66ed19dd08b32d64231741a7752e895d3`, `status --porcelain` empty (tree `d3677e864c5cd72f5dfe90991f3e3f1ca3dca829`).
- **Missing repo-root:** `./run.sh` → usage on stderr, exit 2.
- **Missing provenance:** `gen -src <tree> -out <dir>` without `-source-base` → `gen: -src, -out and -source-base are required`, exit 2.
- **HEAD mismatch:** `./run.sh /tmp/zsb19-mismatch` (clean checkout of `657f5bd9c864d167b13af8750383b3a05c9e281e`) → `gen: provenance mismatch: HEAD of /tmp/zsb19-mismatch is 657f5bd9c864d167b13af8750383b3a05c9e281e, declared source base f6f51dc66ed19dd08b32d64231741a7752e895d3`, exit 1.
- **Dirty tree:** `./run.sh /tmp/zsb19-dirty` (checkout of `f6f51dc` + stray untracked file) → `gen: provenance mismatch: /tmp/zsb19-dirty is not a clean checkout of f6f51dc66ed19dd08b32d64231741a7752e895d3`, exit 1.
- Mismatch/dirty test trees were constructed under `/tmp` only and removed afterwards.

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

- **Regeneration on the exact frozen tree:** `./run.sh /tmp/zsb19-frozen` (fresh temp `GOMODCACHE`/`GOCACHE` under `/tmp` per run) → `root=github.com/wcyws/xui direct=2 indirect=9 all=30 replace=0 exclude=0 direct_match=true`; artifact sha-256 unchanged (`5deaf02d…` / `432527ad…`), values recomputed, not copied.
- **Determinism (two runs on the exact frozen tree):** `./run.sh /tmp/zsb19-frozen` and `./run.sh /tmp/zsb19-frozen /tmp/zsb19-run2out` produce byte-identical artifacts (`cmp` empty, sha-256 equal → `DET_OK`). Output sorted; only stable module fields recorded; no timestamps/abs paths/cache paths.
- **Read-only:** `go list` run with `-mod=readonly` and temp `GOMODCACHE`/`GOCACHE`; `git -C /tmp/zsb19-frozen status --porcelain` still empty after both runs (`go.mod`/`go.sum` untouched).
- **Path allowlist:** all committed task files under `zcode_docs/{tools,artifacts}/ZSB-B19/**` plus this receipt; nothing else touched.
- **Artifact parse:** `depgraph.json` valid JSON.
- **git diff --check:** clean. **gofmt:** clean.

## Permanent exclusions honoured

No writes to `main`, `docs/**`, product code, `cmd/**`, `internal/**`, `migrations/**`, `web/**`, `go.mod`/`go.sum`, `.github/**`, Codex/PM branches, or another task directory. No architecture/ownership/schema/contract/readiness/security/coverage/mainline conclusions. Never a Codex prerequisite.

The `head=` recorded below is the reviewed delivery head `fff635dfcb33f1f11ff5123dc70f831e120721a8` — the functional content Codex reviewed. This commit is a receipt-only correction; its own SHA (the final receipt head) is reported in the Issue `ZCODE_STATUS state=check-pending` line, and it changes no tool or artifact blob.

```
ZCODE_STATUS state=codex-review issue=359 branch=zcode/ZSB-B19-go-module-dependency-graph pr=396 head=fff635dfcb33f1f11ff5123dc70f831e120721a8 blocked_by=none
```
