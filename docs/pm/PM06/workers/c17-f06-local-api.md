# C17-F06 — Compile explicit local API fragments

PM06 / [Function #1215](https://github.com/wcyws/xui/issues/1215) / [tracking #298](https://github.com/wcyws/xui/issues/298).

## Frozen task and startup

Follow docs/README.md unique startup chain; Worker route/current is this file. Read USER_REQUIREMENTS, USER_DIALOGUE topic index, archive index, then this task and directed code/contract. Historical evidence only as needed: c17-f02-stable-identities.md for existing compiler APIs and test helpers; never resume old roles. Report conflicts Worker → PM06 → Supervisor; do not invent business meaning.

PM/integrator `01a09968-9414-7fa2-a64a-15f21d6d2724`, assigned `/home/capi/.codex/worktrees/6f98/xui`; Supervisor `01a09948-5140-7d81-b776-dc265f309646`. Actual baseline `4a1d734671086d8c9fd8a0c7414992034ada4b30`. One branch `codex/pm06-c17-f06-local-api`, one product PR. Worker commits detached in its own assigned worktree; PM alone integrates/pushes this branch and manages PR/canonical.

PM fresh verified capi own HOME/CODEX_HOME/config/auth ownership, Astra medium, danger-full-access/never, sudo and GitHub wcyws; native task list active/read recoverable. Worker must fresh verify its own capi environment, Luna max, full access/never, sudo, GitHub, assigned clean worktree and exact bootstrap before editing; report evidence without secrets. Do not modify shared /work/xui or other worktrees/backups.

## Contract

```go
func CompileLocalAPI(address string) (CompiledLocalAPI, error)
type CompiledLocalAPI struct {
    API map[string]any
    Inbound map[string]any
    Rule map[string]any
}
```

Explicit host:port, no default: loopback IPs (IPv4/IPv6) or case-insensitive localhost, numeric port 1..65535. Match existing Agent address semantics; normalize localhost only to the spelling official inbound configuration accepts. No DNS/environment/DB reads. Missing/malformed/non-loopback/bad port => descriptive compile error and zero result. Input unchanged.

Fixed internal tag `xui-api` for API outbound and inbound (separate Xray namespaces); Rule matches inboundTag [xui-api] to outboundTag xui-api, type field. API has tag and exactly StatsService/HandlerService; omit api.listen because using routed inbound mode. Inbound listens on supplied host/port using dokodemo-door, TCP, settings.address loopback. Final caller reserves this tag against business tags and inserts API Rule before business rules; collision/final patch checking belongs to future C17-F01, not this function. No new configuration options or abstract layers.

## Paths and responsibility

Worker may add only internal/xraymodel/compiler/local_api.go, local_api_test.go, local_api_integration_test.go and update this task evidence. PM owns README and only C17-F06 signature/output/minimal verification in docs/catalog/FUNCTION_CONTRACTS.md and active_function_ownership.csv. No go.mod, IR/schema, other compiler implementations, Agent, Bundle, migrations, other-owner current or call edges.

Worker stages/commits its paths and records actual code flow/Reference/tests here, then returns implementation SHA and concise evidence. No PR/push/tracking edits by Worker; PM is sole canonical/branch integrator. Keep task current concise at milestones; preserve useful evidence, remove stale task instructions at completion. No history migration currently needed; any relevant migration requires matching index update by owner. Cross-owner gaps go to PM with precise paths. No business/fallback/restore deletion authorized.

## Reference and verification

PM directly read pinned official Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` under `/tmp/xui-pm06-c17-f06/reference`: infra/conf/api.go (service selection), infra/conf/xray.go (inbound listen), infra/conf/dokodemo.go (TCP forward config), app/commander/commander.go and outbound.go (routed API mode), app/stats/command/command.go (QueryStats/GetStats), app/proxyman/command/command.go (GetInboundUsers/AlterInbound). Adopt routed API fragments; reject api.listen direct binding because it bypasses required inbound/rule contract. No Logger/Reflection/extra service.

Minimum tests: explicit IPv4, IPv6, localhost and invalid required input zero results; assert actual API/inbound/rule fields. Real official Xray 26.7.28 temporary process must load this output and delivered CompileInbounds/CompileOutbounds/CompileMinimalRouting/CompilePolicyStats/RenderCanonicalJSON output with only total assembly fixture. Reuse existing helpers where suitable; one business VLESS inbound/user enough. Access actual StatsService counter(s) and HandlerService user list, remove that user via existing provider, confirm list after removal. Prove endpoint binding; no previous three-inbound authentication matrix. Binary `/tmp/xui-pm06-c17-f02/core/xray` can be reused after version/hash verification (sha256 64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d). Go `/home/capi/.local/go1.27.1/bin`.

No complete C17-F01, quota, qualification, Agent, Apply/Bundle or deployment claims. No workaround or in-scope debt. PM independently reviews/runs relevant tests and checks accepted compiler subtree against final PR and merge; then archives naturally completed Worker and reclaims clean temporary worktree/branch.

## Worker implementation evidence (2026-09-13)

`internal/xraymodel/compiler/local_api.go` implements `CompileLocalAPI(address)` with the existing Agent loopback host:port rules, lower-case `localhost` normalization for official inbound parsing, and zero output on invalid input. It returns only the fixed `xui-api` API (`StatsService`, `HandlerService`), TCP `dokodemo-door` inbound, and routed field rule; it has no DB, environment, SSH, Core lifecycle, default port, or fallback path.

Added focused unit coverage in `local_api_test.go` for `127.0.0.2`, IPv6, case-insensitive localhost, port boundaries, exact fragments, and invalid zero-result inputs. Added optional real-Core coverage in `local_api_integration_test.go`: dynamic `127.0.0.2` endpoint, existing typed inbound/outbound/routing/policy compilers plus `RenderCanonicalJSON`, official Xray `26.7.28 / 5ca6f4b`, SHA-256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`, real Stats counter, Handler user list, and post-`RemoveVLESSUser` empty list.

Worker evidence (PM acceptance remains independent):

```sh
PATH=/home/capi/.local/go1.27.1/bin:$PATH go test ./internal/xraymodel/compiler -count=1
PATH=/home/capi/.local/go1.27.1/bin:$PATH go test ./internal/xraymodel/... -count=1
PATH=/home/capi/.local/go1.27.1/bin:$PATH XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray \
  go test ./internal/xraymodel/compiler -run '^TestCompileLocalAPIThroughPinnedXray$' -count=1 -v
```
