# C07-F02 Probe Bootstrap Environment

## Task

- PM: PM03
- Function: `C07-F02 ProbeBootstrapEnvironment`
- Worker issue: [#983](https://github.com/wcyws/xui/issues/983)
- PM tracking: [#269](https://github.com/wcyws/xui/issues/269)
- Base: `origin/main@9c5e4ce47694f11b599992f2a206aa0889346aa7`

## Goal and interface

Connect the delivered C05-F04 SSH command runner to the one-click bootstrap chain through:

```go
ProbeBootstrapEnvironment(ctx context.Context, nodeID string) (install.EnvironmentReport, error)
```

Reuse the stable `internal/node/install/types.go` `EnvironmentReport`. Do not create a DTO or modify PM01 types.

Provider chain: `C07-F02 -> C05-F04 Run -> C05-F02 GetConnection -> persisted Node/Auth/HostKey -> C05-F01 Dial`.
The planned direct consumer is C07-F09 `RunOneClickBootstrap`; downstream targets are C02-F15 and C26-F06. These upper bootstrap functions are not implemented.

## Frozen behavior

Through C05-F04 `Run`, with `nil` stdin, execute exactly and in order:

1. `cat /etc/os-release`
2. `uname -r`
3. `uname -m`
4. `if [ -d /run/systemd/system ]; then printf '%s\n' run; elif command -v systemctl >/dev/null 2>&1; then printf '%s\n' path; else printf '%s\n' none; fi`
5. `id -u`

Populate:

- `OS` and `OSVersion` from `ID` and `VERSION_ID`; keep PM01 `OSFamily` semantics, while support eligibility recognizes only exact `ID=debian`.
- `Kernel` from `uname -r`.
- Normalize `x86_64 -> amd64`, `aarch64 -> arm64`, ARM variants to `arm`, i386 variants to `386`, and everything else to `unknown`.
- Systemd probe values `run`, `path`, and `none` map to the existing two-level availability report; unit dir is `/etc/systemd/system`.
- `Paths = install.Layout{}.Paths()` without remote probing or creation.
- `IsRoot` is true only for `id -u == 0`; `DetectedAt` is controller current UTC.

Only Debian 12 and 13 succeed. Other OS/version returns a filled report plus `bootstrap.environment_unsupported`. Known `amd64`, `arm64`, `arm`, and `386` are not rejected here; `unknown` is rejected with the same unsupported code. This is detection, not artifact eligibility: PRODUCT supports only amd64/arm64; the pending C07-F03 node-side download chain must reject other architectures before download/install/execute. The catalog disk/memory/port probe targets remain valid but are not implemented by these five commands.

Run or parse failure returns `bootstrap.environment_probe_failed` with the cause preserved. Error context contains only `event`, `phase`, and `node_id`. Cancellation or deadline is returned unchanged and stops all later commands. Do not expose full command, stdout, stderr, os-release source, or credentials. No success log is required.

Side effects are limited to a possible first connection/publish in the existing pool and one read-only SSH session per command. Do not write remote files, DB, or state.

## Proof required

- exact commands/order and `nil` stdin;
- Debian 12/13; all four known architecture classes;
- unsupported OS/version and unknown architecture with filled report;
- malformed output; Run failure; cancellation/deadline stop; safe diagnostics;
- at least one real `ConnectionManager.Run` plus in-process SSH integration through persisted providers/pool to the probe report, proving no remote write;
- `go test -count=1 ./internal/controller/bootstrap ./internal/controller/sshtransport ./internal/node/install`;
- changed Go files produce no output from `gofmt -l`;
- `git diff --check`.

## Worker handoff evidence

- Implementation is limited to `internal/controller/bootstrap/environment.go` and its focused tests in `environment_test.go`; PM01 types and C05 transport files are unchanged.
- Implementation commit: `26a15ce7364afea20a62370322c35e80f707f25e`; unique PR: [#984](https://github.com/wcyws/xui/pull/984), accepted and merged to `main` from `pm03/c07-f02-probe-bootstrap-environment`.
- Relative to the frozen HEAD, the Worker diff is limited to environment.go, environment_test.go and this evidence file. The PR comparison also shows the inherited `docs/pm/PM03/README.md` change from the freeze commit; this Worker did not modify that PM-owned file.
- The probe calls the five frozen commands in order with nil stdin, maps Debian 12/13 and all four known architecture classes, returns filled reports for unsupported environments, and preserves safe failure/cancellation semantics.
- Fresh verification on 2026-08-31: `go test -count=1 ./internal/controller/bootstrap ./internal/controller/sshtransport ./internal/node/install` passed; `go test -race -count=1 ./internal/controller/bootstrap` passed; `gofmt -l` on both changed Go files was empty; `git diff --check` passed.
- The integration test uses persisted Node/auth/host-key providers, a real `ConnectionManager.Run`, and an in-process SSH server; it observed one pooled handshake, five exact sessions, and zero remote writes.
- PM03 independently reviewed fixed Worker head `f126141faf04b463d61621d4b30ec8f6b30d240b` and reran the required three-package test, changed-Go formatting check, and diff check before merge; no review finding remained.

The original five-command leaf recorded no unfinished debt; the wider target and missing upper composition are distinguished above.

验证仅对应所列原交付版本；本轮为文档修复，未重跑产品测试。当前状态与入口见 [PM README](../README.md)。
