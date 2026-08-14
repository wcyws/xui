# ZSB-B20 — Go compile-only package matrix

- **Task:** `ZSB-B20` (Issue #357)
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Provenance:** Bound to source_base: verified -src is a clean git work tree with HEAD == f6f51dc66ed19dd08b32d64231741a7752e895d3 before compilation (fails fast on missing/dirty/mismatched provenance).
- **Point-in-time receipt.** Per package: `go test -run '^$'` (no tests executed).

## Environment

- `go version go1.25.0 linux/amd64`
- `go1.25.0`
- go.mod blob sha1: `76cdcbd3e4c3633ccb6d10cd93fea1f218666169`
- go.sum blob sha1: `0aacdab14534f51600c6d4619ff12883706a9a44`
- list command: `/usr/local/bin/go list ./...  (cwd: <src>; GOFLAGS=-mod=readonly; caches=temp)`
- test template: `/usr/local/bin/go test -run '^$' <pkg>  (cwd: <src>; GOFLAGS=-mod=readonly; caches=temp)`
- cache policy: fresh temp GOCACHE and GOMODCACHE per generator invocation, outside the repo; removed afterward
- mod policy: GOFLAGS=-mod=readonly so go.mod/go.sum are never modified

## Summary

- total packages: 26
- pass (exit 0): 26
- fail (exit != 0): 0
- packages with empty stderr: 26

## Per-package matrix

| import path | exit | result | stderr sha-256 | stdout norm sha-256 | stdout bytes |
|---|---|---|---|---|---|
| `github.com/wcyws/xui/cmd/xnode` | 0 | pass | `e3b0c44298fc…` | `a2ced31ad32c…` | 61 |
| `github.com/wcyws/xui/internal/contracts/bundle` | 0 | pass | `e3b0c44298fc…` | `91ff8db30075…` | 77 |
| `github.com/wcyws/xui/internal/contracts/errors` | 0 | pass | `e3b0c44298fc…` | `eeaf8396f6c3…` | 77 |
| `github.com/wcyws/xui/internal/contracts/result` | 0 | pass | `e3b0c44298fc…` | `5c56844be46f…` | 77 |
| `github.com/wcyws/xui/internal/controller/app` | 0 | pass | `e3b0c44298fc…` | `08266ee3a4da…` | 75 |
| `github.com/wcyws/xui/internal/controller/credentials` | 0 | pass | `e3b0c44298fc…` | `48dff6147a56…` | 83 |
| `github.com/wcyws/xui/internal/controller/httpapi` | 0 | pass | `e3b0c44298fc…` | `7743a3e9041a…` | 79 |
| `github.com/wcyws/xui/internal/controller/httpapi/common` | 0 | pass | `e3b0c44298fc…` | `bec3b1058cf2…` | 86 |
| `github.com/wcyws/xui/internal/controller/httpapi/credentials` | 0 | pass | `e3b0c44298fc…` | `a19b002c9f65…` | 91 |
| `github.com/wcyws/xui/internal/controller/httpapi/nodes` | 0 | pass | `e3b0c44298fc…` | `b8b14e9efeb3…` | 85 |
| `github.com/wcyws/xui/internal/controller/nodes` | 0 | pass | `e3b0c44298fc…` | `9c04c5cb3475…` | 77 |
| `github.com/wcyws/xui/internal/controller/sshtransport` | 0 | pass | `e3b0c44298fc…` | `5fc782ad6b20…` | 84 |
| `github.com/wcyws/xui/internal/controller/store/core` | 0 | pass | `e3b0c44298fc…` | `5609f7016457…` | 82 |
| `github.com/wcyws/xui/internal/controller/store/credentials` | 0 | pass | `e3b0c44298fc…` | `eec1855f0c80…` | 89 |
| `github.com/wcyws/xui/internal/controller/store/nodes` | 0 | pass | `e3b0c44298fc…` | `ac2aee44d5ab…` | 83 |
| `github.com/wcyws/xui/internal/node/deploy` | 0 | pass | `e3b0c44298fc…` | `950289047eb4…` | 72 |
| `github.com/wcyws/xui/internal/node/install` | 0 | pass | `e3b0c44298fc…` | `6a5cea46a336…` | 73 |
| `github.com/wcyws/xui/internal/node/state/core` | 0 | pass | `e3b0c44298fc…` | `f297440709e0…` | 76 |
| `github.com/wcyws/xui/internal/node/xray` | 0 | pass | `e3b0c44298fc…` | `cf93cfc813a0…` | 70 |
| `github.com/wcyws/xui/internal/xraymodel/ir` | 0 | pass | `e3b0c44298fc…` | `6650fac28810…` | 73 |
| `github.com/wcyws/xui/internal/xraymodel/security` | 0 | pass | `e3b0c44298fc…` | `9547bcca41bd…` | 79 |
| `github.com/wcyws/xui/internal/xraymodel/transport` | 0 | pass | `e3b0c44298fc…` | `90ec67e696fa…` | 80 |
| `github.com/wcyws/xui/migrations/controller/core` | 0 | pass | `e3b0c44298fc…` | `b0af7cba2c6c…` | 69 |
| `github.com/wcyws/xui/migrations/controller/credentials` | 0 | pass | `e3b0c44298fc…` | `a4d3d2a17bbd…` | 85 |
| `github.com/wcyws/xui/migrations/controller/nodes` | 0 | pass | `e3b0c44298fc…` | `fa00469580b2…` | 79 |
| `github.com/wcyws/xui/migrations/node/core` | 0 | pass | `e3b0c44298fc…` | `412e6dedb7d5…` | 63 |

## Failures

None — all packages compiled (exit 0).

## Determinism

Exit codes and stderr (compile diagnostics) are stable across reruns. Raw stdout carries non-deterministic elapsed-time strings (e.g. 0.123s); stdout_norm_sha256 normalizes those ([0-9]+s -> Ns) and is the stable per-package comparison key.

Stable comparison keys per package: exit code, `stderr_sha256`, `stdout_norm_sha256`. Raw `stdout_sha256` varies with timing and is recorded for information only.
