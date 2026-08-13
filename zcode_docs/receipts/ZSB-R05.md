# ZSB-R05 receipt

- Issue: wcyws/xui#290 — [Zcode Sidecar][ZSB-R05] Snapshot safe xnode help/version outputs
- Task ID: `ZSB-R05`
- Role: Zcode/GLM sidecar PM/Worker (not a Codex Role)
- Branch: `zcode/ZSB-R05-xnode-snap`
- PR target base: `zcode/docs-mirror` @ `40728969c4d274e71e6dc9d476c44ee0ae5f341e`
- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`

## Runtime readiness

- whoami: `root`; HOME: `/root` (independent; never touches Codex HOME/credentials)
- cwd: `/work/xui`; clean working tree
- Go: `go1.25.0 linux/amd64`
- gh: authenticated as `wcyws` with `repo` scope
- `docs/core/ZCODE_COLLABORATION.md`, Issue #290 read
- Exclusions honored: no modification of `main`, `docs/**`, `cmd/**`, product code,
  migrations, deps, workflows, Codex/PM branches, or another sidecar dir

## Build provenance

| field | value |
|---|---|
| source commit | `f6f51dc66ed19dd08b32d64231741a7752e895d3` |
| build entry point | `./cmd/xnode` (package `main`) |
| go version | `go1.25.0 linux/amd64` |
| build command | `GOCACHE=/root/r05-gocache GOPATH=/root/r05-gopath CGO_ENABLED=0 go build -trimpath -o /root/r05-build/xnode ./cmd/xnode` |
| binary sha-256 | `a0f5e6a39e5b13fb52fb01a7c9ccec07b093b76805bfeea6fbbc026a2eee045e` |

The binary, Go caches and all temp files live outside the repository
(`/root/r05-build`, `/root/r05-gocache`, `/root/r05-gopath`). The binary is NOT
committed.

## Executed invocations (read-only allowlist only)

Only these were run. `init`, `upgrade`, `detect` and every other stateful path
were NEVER executed.

| argv | exit | stdout sha-256 | stdout bytes | stderr sha-256 | stderr bytes |
|---|---|---|---|---|---|
| `xnode help`      | 0 | `0b6c162c83b4206033066351727308a65a3339d7a9c7a172ae243b5df40b2c7c` | 407 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | 0 |
| `xnode -h`        | 0 | `0b6c162c83b4206033066351727308a65a3339d7a9c7a172ae243b5df40b2c7c` | 407 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | 0 |
| `xnode --help`    | 0 | `0b6c162c83b4206033066351727308a65a3339d7a9c7a172ae243b5df40b2c7c` | 407 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | 0 |
| `xnode version`   | 0 | `33e7d3fe20c5fb9e336db5ab7374267d8b598149f0e0a30f5004f7440504914b` |  16 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | 0 |
| `xnode -v`        | 0 | `33e7d3fe20c5fb9e336db5ab7374267d8b598149f0e0a30f5004f7440504914b` |  16 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | 0 |
| `xnode --version` | 0 | `33e7d3fe20c5fb9e336db5ab7374267d8b598149f0e0a30f5004f7440504914b` |  16 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | 0 |

## Determinism proof

Two consecutive runs of each invocation were captured. All six pairs are
byte-identical across stdout, stderr and exit code (`RESULT=all_runs_byte_identical`).

## Verification

- Path allowlist: only files under `zcode_docs/artifacts/ZSB-R05/xnode/**`
  and this receipt `zcode_docs/receipts/ZSB-R05.md` are added.
- `git diff --check 40728969...HEAD` is empty (no whitespace/errors, no out-of-tree edits).
- `manifest.json` parses as valid JSON; all six invocations `deterministic: true`.

## Captured output (verbatim)

`xnode version` / `-v` / `--version` stdout:
```
xnode 0.0.0-dev
```

`xnode help` / `-h` / `--help` stdout:
```
usage: xnode <command> [flags]

commands:
  version                print the xnode version
  detect                 detect and print the node environment (read-only)
  init                   initialize the node and persist its exact identity
  bootstrap              compatibility alias for init
  upgrade                atomically upgrade the installed agent binary
  help                   show this help
```
