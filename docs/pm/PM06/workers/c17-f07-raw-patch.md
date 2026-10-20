# C17-F07 — ApplyRawPatch

[Function #1227](https://github.com/wcyws/xui/issues/1227) / [PR #1228](https://github.com/wcyws/xui/pull/1228) / [tracking #298](https://github.com/wcyws/xui/issues/298).

User approved the managed identity protection through Supervisor: advanced config cannot add/delete users or change authentication information; use normal central management for those changes. Connection/encryption/routing options remain allowed outside the exact owned Relay objects and selected-entry route contract described below. This compiler function does not own UI work.

## Frozen contract

Concrete signature:

```go
type RawPatchConfig struct {
    Relays []xraymodel.RelayProjection
    JSON any
    APIAddress string
    Inbounds CompiledInbounds
}
func ApplyRawPatch(config RawPatchConfig, patch any) (map[string]any, error)
```

Inbounds must be the same C17-F02 output used to assemble JSON; it supplies the managed identity expectations, not final maps. No output maps are fabricated. Exactly one ir.MergeRawPatch(config.JSON, patch) returns the independent UseNumber tree. Every error returns nil. nil patch means JSON null and fails the object/config requirements. Caller represents missing patch separately and does not call this function for missing patch.

Check final routed xui-api: explicit supplied endpoint, unique reserved inbound, api tag, StatsService/HandlerService; no api.listen alternate mode. Keep required first API rule unconditional (no extra matchers or balancer), and no business outbound using reserved xui-api tag. Reserved API inbound cannot acquire stream/sniffing changes that break the existing plaintext local management connection. The reserved inbound must retain the C17-F06 generated fragment (same host/port, tag, dokodemo-door and settings), with no additional transport/sniffing configuration that changes the management connection. The API rule is first, matches only xui-api without extra conditions, and targets xui-api without a balancer. Preserve unrelated business routing. No new catalog call edges or fallback.

Check final stats object, policy.system four inbound/outbound flags, policy.levels.0 user flags, and the uplink/downlink/online flags of each final actual managed user level (absent level means 0; uint32 wire semantics). Online=true is the [#2075 capability](../../PM09/workers/node-online-observation.md); false/null/removal or a changed actual level without online enabled returns the original field error, without overwriting the patch. Additional policy parameters and correctly enabled levels remain allowed. Existing immutable revisions/Bundles are not rewritten or automatically pushed; this requirement only affects new compilation, not the old global traffic/Apply gate.

Approved identity boundary: final business inbounds must have exactly the same managed tags/protocols/membership as the same C17-F02 input. Each VLESS id or HY2 auth remains paired with its exact stable CoreEmail; additions, removals, credential swaps, email changes, duplicate tags/users or extra unmanaged authentication inbounds fail with a field path. Inbound/client order may change. HY2 retains version 2. Effective Core clients must be checked (Xray accepts clients/users alias, with non-nil clients taking precedence); do not validate an ignored array or permit an alternate spelling of protected JSON fields to bypass checks. Use the smallest direct handling needed for actual Core JSON semantics, not a full schema or security framework.

Preserve supported advanced non-identity fields such as log, ordinary business routes, stream/security, flow, policy timeouts, and changed user level when its actual policy keeps required statistics enabled. For [normal Relay #2143](../../PM11/workers/normal-reality-relay.md), Relays comes from the same trusted snapshot: preserve each exact owned source outbound/landing inbound/Freedom, authentication/REALITY and effective first-match coverage of every selected source entry. A conditional domain/IP/port rule cannot prove complete entry coverage. Conflicts return the precise path and nil; ordinary non-Relay routes retain their prior freedom. Validate final JSON, not stale maps. Inbounds contains the same ordinary/service identity and binding evidence as the compiled JSON. No output maps or full C17-F01 consistency claim is added. The PM fresh-DB conditional-rule counterexample is GREEN after correction; full Relay runtime acceptance remains in the Relay task, separate from the historical acceptance below.

Errors use existing DomainError style with operation compiler.ApplyRawPatch, code xray.compiler.raw_patch_invalid, and context path containing the failed final JSON field; retain helper causes without logging config/credential values. All failures return nil and inputs stay unchanged. No best-effort partial output, silent overwriting or fallback.

Reference: pinned Xray-core 5ca6f4b7d4dc20a881d4330e498892697627ec0c; source copied read-only from registered checkout into /tmp/xui-pm06-c17-f07/reference. API services/direct-listen mode: infra/conf/api.go, app/commander/commander.go. First-match routing: app/router/router.go. Local inbound/stream behavior: infra/conf/xray.go, infra/conf/dokodemo.go. Actual user level and policy: infra/conf/policy.go, app/dispatcher/default.go. VLESS/HY2 clients precedence and credential/email fields: infra/conf/vless.go, infra/conf/hysteria.go, proxy/vless/validator.go. No panel/Core merge replacement; only real ir.MergeRawPatch RFC7396 provider.

Minimal proof: actual compiled API/inbounds/policy/routing/outbounds fixture -> ApplyRawPatch -> canonical JSON; accepted advanced patch retained, required API/stat/identity conflicts return field path and nil, input/result isolation. One official pinned temporary Core config check and reachable Stats/Handler API for an accepted final output is sufficient; no full deployment, old authentication matrix, coverage or attack testing.

## Actual panel template reference

- MHSanaei/3x-ui commit `2730e4d071ae7d05225d44930463fccfa89b630e`, actual read-only clone `/tmp/xui-pm06-c17-f07/3x-ui`: `internal/web/service/config.json` is the embedded template (`setting.go:35`, `GetXrayConfigTemplate`); `xray.go:GetXrayConfig` loads it and reads DB clients (`ListForInbound`) to build credential/email entries and managed inbounds. `ensureAPIServices` adds panel-required services when an API block exists; `ensureStatsPolicy` forces statsUserOnline for every level. `xray_setting.go:SaveXraySetting` validates/stores edited template and `EnsureStatsRouting` moves/inserts API routing first. Adopt template/managed identity separation, preservation of internal API route, and actual-level online capability. Do not copy silent repair, fallback/version bridges, API disable behavior, extra services, ports or latest Core-only tunnel syntax; XUI uses conflicts-as-errors and the pinned Core fragment. The original acceptance below predates #2075's online requirement.
- Xboard commit `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`, registered checkout: `app/Protocols/SingBox.php:loadConfig/buildOutbounds`, `app/Protocols/Clash.php:handle` load subscription templates then inject central user/server data. This is client subscription generation, not a server raw-patch template; adopt only separate template and identity sources.
- 1Panel's registered scope is system management/config execution, not Xray managed-client template construction; no additional 1Panel intake needed here. There is no unresolved product conflict: the reference's repair behavior is a technical difference explicitly rejected by the XUI contract.

## PM independent acceptance

- Accepted implementation `04cc84d909ff4cabdf6e35d70868072fe12054f2`; compiler subtree `926e337bd79695c494c34d79d06b70f626e21bc3` matched the independent acceptance.
- PM read all three added code/test files and the eight-path PR diff, verified the single real helper call, actual effective user lookup, stable credential/email association, nil failures, input isolation, and advanced fields retained. Pre-acceptance corrections covered Core case-insensitive duplicate field handling, actual users alias error paths, required service duplication, and removal of unnecessary restrictions on subsequent business rules. No existing business/fallback/compatibility code was deleted.
- PM independently ran `XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/xraymodel/compiler -run '^TestApplyRawPatch'`: PASS, including the real-Core test (not skipped). Log: `/tmp/xui-pm06-c17-f07/pm-acceptance.log`. Official binary version 26.7.28/5ca6f4b and SHA-256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d` verified by the test. Actual compiled fragments -> ApplyRawPatch -> canonical JSON passed Core configuration check; temporary loopback Core returned xui-api traffic counters and the stable managed VLESS user via HandlerService. gofmt and diff checks passed.
- C17-F07 only validates its required compiler invariants; it is not a complete Xray schema validator. C17-F01 assembles the whole configuration, owns final client/inbound/outbound map consistency and downstream validation, and must pass the same snapshot plus explicit APIAddress. Missing patch is represented by the caller and skips this function; nil passed to this function is JSON null and rejected. No revision/Bundle/Apply, Agent, quota, systemd or established-connection termination claim. No in-scope workaround/debt.
