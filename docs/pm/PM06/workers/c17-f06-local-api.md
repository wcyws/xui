# C17-F06 — Compile explicit local API fragments

PM06 / [Function #1215](https://github.com/wcyws/xui/issues/1215) / [product PR #1216](https://github.com/wcyws/xui/pull/1216) / [tracking #298](https://github.com/wcyws/xui/issues/298).

## Delivered contract

```go
func CompileLocalAPI(address string) (CompiledLocalAPI, error)
type CompiledLocalAPI struct {
    API map[string]any
    Inbound map[string]any
    Rule map[string]any
}
```

Explicit loopback host:port, without default: IPv4/IPv6 loopback or case-insensitive localhost, numeric port 1..65535. Address semantics match the existing Agent validator; localhost is rendered lower-case for official Xray inbound parsing. Missing/malformed/non-loopback address or invalid port returns a descriptive error and zero CompiledLocalAPI. String input is unchanged. No DNS, environment, DB, SSH or Core lifecycle operation.

API has internal tag `xui-api` and exactly StatsService/HandlerService. Inbound uses the supplied host/port, TCP dokodemo-door and the same tag; its settings.address is the loopback host. Rule matches inboundTag `[xui-api]` to outboundTag `xui-api`, type field. The same tag is valid in Xray's separate inbound/outbound namespaces. api.listen is omitted because this contract uses the routed inbound mode.

## Integration and lifecycle evidence

- PM/integrator `01a09968-9414-7fa2-a64a-15f21d6d2724`, assigned `/home/capi/.codex/worktrees/6f98/xui`; Supervisor `01a09948-5140-7d81-b776-dc265f309646`.
- Unique formal Worker `01a0996a-8ad8-7011-b327-0b82f8819f26`, assigned `/home/capi/.codex/worktrees/601b/xui`. Native create/list/read confirmed an independently visible, recoverable active task; no display omission this time. Worker naturally returned its final evidence; native wait confirmed completed/idle without error, then PM archived the task. Worktree/branch reclamation and merge facts are recorded in tracking #298.
- PM Astra medium and Worker Luna max, danger-full-access/approval never independently verified from actual rollout contexts. capi own HOME `/home/capi`, CODEX_HOME `/home/capi/.codex`, config/auth ownership, GitHub wcyws verified without secrets. Worker corrected its initial PATH sudo misreport with `/usr/bin/sudo -n id -u` returning 0; PM sudo also passed.
- Actual product baseline `4a1d734671086d8c9fd8a0c7414992034ada4b30`, frozen bootstrap `6084cea99100ccf72885e04de72a359160337c6d`; unique branch `codex/pm06-c17-f06-local-api`. Fresh main `6aa62a44` introduced only Supervisor status/reminder changes and was merged before PM acceptance; it did not change this product baseline.
- Detached Worker implementation `5592d8e532b9c0ca79fd2028d15a8ca53f82cac9` integrated as `c7461e88`. PM accepted head `5404a31c7be1f239d4ddf469edc3ca2dce72b964`, compiler subtree `751f07b1b6428c2887e4c0ab00b31793a26830ef`; Worker and PM compiler trees match.
- Exactly three code files added: `internal/xraymodel/compiler/local_api.go`, `local_api_test.go`, `local_api_integration_test.go`. Same product PR updates this task, PM06 README and only C17-F06 in FUNCTION_CONTRACTS/active_function_ownership. No ownership/call-edge, go.mod, IR/schema, other compiler, Agent, Bundle or migration changes; no business deletion.

## Reference and choices

PM and Worker directly read official Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c`, stored under `/tmp/xui-pm06-c17-f06/reference`:

- `infra/conf/api.go`: StatsService and HandlerService registration.
- `infra/conf/xray.go`: explicit IP/localhost inbound listen semantics.
- `infra/conf/dokodemo.go`: TCP network and address configuration.
- `app/commander/commander.go`, `outbound.go`: without api.listen, Commander installs the API outbound and receives routed connections.
- `app/stats/command/command.go`: actual QueryStats/GetStats counter responses.
- `app/proxyman/command/command.go`: GetInboundUsers and AlterInbound user management.

Adopted the real routed API chain; rejected api.listen direct binding because it bypasses the required inbound/rule combination. No Logger/Reflection/extra services or user configuration options. Existing C17-F02 evidence is indexed by PM06 README and used only for actual compiler APIs/test helpers, not old Role instructions. No historical migration needed.

## Independent PM acceptance

PM read all added code/tests and the seven-path final diff. Requested and verified removal of redundant string/fragment assertions, an unused helper return, a one-line formatting wrapper and an unnecessary outbound conversion. These were new test simplifications; no existing business behavior was removed.

PM independently verified official release binary `/tmp/xui-pm06-c17-f02/core/xray`: version `26.7.28 / 5ca6f4b / go1.26.5`, SHA-256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`, then ran in assigned `6f98/xui`:

```sh
PATH=/home/capi/.local/go1.27.1/bin:$PATH \
XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray \
go test -count=1 -v ./internal/xraymodel/compiler -run '^TestCompileLocalAPI'
/home/capi/.local/go1.27.1/bin/gofmt -l internal/xraymodel/compiler/local_api*.go
git diff --check
```

All targeted tests passed; formatting/diff checks were empty. Log `/tmp/xui-pm06-c17-f06/pm-acceptance.log`. Unit tests cover exact IPv4/IPv6/localhost fragments and invalid address zero products. The integration test verifies the official binary version/hash, then `xray run -test` and a temporary running Core.

The integration inserts this function's actual API/Inbound/Rule alongside actual CompileInbounds, CompileOutbounds, CompileMinimalRouting, CompilePolicyStats and RenderCanonicalJSON output. Only the unavailable total-config assembly is a fixture. API binds explicit `127.0.0.2:dynamic-port`; existing StatsProvider returns real `inbound>>>xui-api>>>traffic` counters with reset=false. HandlerService lists the single compiled VLESS user; existing UserProvider.RemoveVLESSUser removes it and the next list is empty. No replacement handwritten business JSON, fake API or previous three-inbound traffic matrix.

Worker also recorded compiler/xraymodel tests, vet/race and focused real-Core checks. Its auxiliary Standards/Spec review found no contract defect or scope expansion; the old detached README/task status observations are corrected by the PM current above. The optional XRAY_BINARY skip is explicit, and PM acceptance supplied and verified the official binary; no claimed real-Core run was skipped. Address validation stays local to this pure compiler rather than creating an unrequested cross-layer shared helper. Those do not substitute for the independent PM run above. Final PR/merge tree equality is recorded in tracking #298 and PR #1216 closeout.

## Downstream and limitations

No workaround or in-scope debt. Future C17-F01 must reserve `xui-api` against business tags, prepend the API rule to business rules, and verify the required fragments and maps after raw patch. It must use the caller's explicit Core API address; it cannot infer a default port from this function.

This delivery does not implement complete CompileNode/C17-F01, qualification, quota/N06-F05, Agent injection, Bundle/Apply, revision confirmation or deployment. Real-Core validation used one temporary Linux process and one VLESS user; no existing-connection termination claim. IPv6/localhost are covered at fragment level, while the real API invocation uses IPv4 `127.0.0.2`.

PM06 README indexes this evidence; no cross-owner canonical change is required. Global current/archive and formal Supervisor handoff belong to Supervisor. Shared `/work/xui`, old worktrees and backups were preserved. No next Function is dispatched; PM finishes clean detached and waits for Supervisor archival. Recovery follows only docs/README.md unique startup chain; this file retains contract and evidence, not another startup policy.
