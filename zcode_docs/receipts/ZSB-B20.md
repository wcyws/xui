# ZSB-B20 receipt — Go compile-only package matrix

- **Issue:** https://github.com/wcyws/xui/issues/357 · **Task:** `ZSB-B20` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable

`tools/ZSB-B20/gen/main.go` — a deterministic, stdlib-only generator that resolves the
package set via `go list ./...`, then for each package runs `go test -run '^$'` (no tests
execute) with fresh temp `GOCACHE`/`GOMODCACHE` outside the repo and `-mod=readonly` (so
go.mod/go.sum are never modified). It records, per package: command, exit code, go version,
stdout/stderr hashes (raw and timing-normalized). Failures are recorded raw and never gate
anything. `tools/ZSB-B20/run.sh` builds the generator and writes `matrix.json` + `matrix.md`.

## Inputs (read-only, anchored to source base)

| path | git blob sha1 |
|---|---|
| `go.mod` | `76cdcbd3e4c3633ccb6d10cd93fea1f218666169` |
| `go.sum` | `0aacdab14534f51600c6d4619ff12883706a9a44` |
| full package set | 26 packages resolved by `go list ./...` at source base |

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-B20/matrix.json` | `752c3f7f3c15251928bf8e17faa27e3920ec0d7c5e2131f6f22feaa1f8019500` |
| `artifacts/ZSB-B20/matrix.md`  | `19e5d52ab73c77989dda40a92a815eb6cac4961ff89d702f955f3bc8a570a03d` |

## Tool sources

| file | git blob sha1 |
|---|---|
| `tools/ZSB-B20/gen/main.go` | `aad4a14b14c753041e7b493a66d06457ed662df4` |
| `tools/ZSB-B20/run.sh`      | `5128e3a65d1dd777055d674544da3a5aaad1504f` |

## Minimum proof

Point-in-time compile-only receipt at source base `f6f51dc`, toolchain `go1.25.0 linux/amd64`:

- **26 packages** resolved; **26 pass (exit 0)**, **0 fail**, **26 with empty stderr** (all compiled cleanly).
- Per-package command/exit/go-version/stdout-stderr hashes recorded in `matrix.json`.
- Package set spans `cmd/xnode`, `internal/{contracts,controller,node,xraymodel}/**`, `migrations/{controller,node}/**`.
- No race/coverage/full-test runs (`-run '^$'` only; no `-race`/`-cover`).

## Validation

- **Determinism:** two runs compared on stable keys — **0 mismatches** on exit code, `stderr_sha256`, and `stdout_norm_sha256` (→ `STABLE_OK`). `go test` prints elapsed-time strings (e.g. `0.123s`) to stdout, so the raw `stdout_sha256` differs on 14/26 packages across runs; this is the documented point-in-time nature, and the normalized hash (`[0-9]+s → Ns`) is the stable per-package key. The generator itself is deterministic given the same environment.
- **Read-only:** run with `-mod=readonly` and fresh temp caches outside the repo; `git status` of `go.mod`/`go.sum` clean afterward.
- **Path allowlist:** all 4 committed files under `zcode_docs/{tools,artifacts}/ZSB-B20/**`; nothing else touched.
- **Artifact parse:** `matrix.json` valid JSON.
- **git diff --check:** clean. **gofmt:** clean.

## Permanent exclusions honoured

No writes to `main`, `docs/**`, product code, `cmd/**`, `internal/**`, `migrations/**`, `web/**`, `go.mod`/`go.sum`, `.github/**`, Codex/PM branches, or another task directory. No architecture/ownership/schema/contract/readiness/security/coverage/mainline conclusions. Failures (none here) would never gate Codex. Never a Codex prerequisite.

```
ZCODE_STATUS state=codex-review issue=357 branch=zcode/ZSB-B20-go-compile-package-matrix pr=<pending> head=<pending> blocked_by=none
```
