# C17-F07 — ApplyRawPatch

[Function #1227](https://github.com/wcyws/xui/issues/1227) / [PR #1228](https://github.com/wcyws/xui/pull/1228) / [tracking #298](https://github.com/wcyws/xui/issues/298). Unique branch `codex/pm06-c17-f07-1227`.

PM06 assigned /home/capi/.codex/worktrees/0bd4/xui, Session 01a09a0a-0245-70c1-b317-604bc26ee636. Initial baseline aa6da6a4; pre-creation duplicate Function Issue/PR/branch search empty. Final Worker and PM acceptance evidence is below. User approved the managed identity protection through Supervisor: advanced config cannot add/delete users or change authentication information; use normal central management for those changes. Connection/encryption/routing options remain allowed. No new UI work is included.

## Frozen contract

Concrete signature:

```go
type RawPatchConfig struct {
    JSON any
    APIAddress string
    Inbounds CompiledInbounds
}
func ApplyRawPatch(config RawPatchConfig, patch any) (map[string]any, error)
```

Inbounds must be the same C17-F02 output used to assemble JSON; it supplies the managed identity expectations, not final maps. No output maps are fabricated. Exactly one ir.MergeRawPatch(config.JSON, patch) returns the independent UseNumber tree. Every error returns nil. nil patch means JSON null and fails the object/config requirements. Caller represents missing patch separately and does not call this function for missing patch.

Check final routed xui-api: explicit supplied endpoint, unique reserved inbound, api tag, StatsService/HandlerService; no api.listen alternate mode. Keep required first API rule unconditional (no extra matchers or balancer), and no business outbound using reserved xui-api tag. Reserved API inbound cannot acquire stream/sniffing changes that break the existing plaintext local management connection. The reserved inbound must retain the C17-F06 generated fragment (same host/port, tag, dokodemo-door and settings), with no additional transport/sniffing configuration that changes the management connection. The API rule is first, matches only xui-api without extra conditions, and targets xui-api without a balancer. Preserve unrelated business routing. No new catalog call edges or fallback.

Check final stats object, policy.system four inbound/outbound flags, policy.levels.0 user flags, and the uplink/downlink flags of each final actual managed user level (absent level means 0; uint32 wire semantics). Additional policy parameters and correctly enabled levels remain allowed.

Approved identity boundary: final business inbounds must have exactly the same managed tags/protocols/membership as the same C17-F02 input. Each VLESS id or HY2 auth remains paired with its exact stable CoreEmail; additions, removals, credential swaps, email changes, duplicate tags/users or extra unmanaged authentication inbounds fail with a field path. Inbound/client order may change. HY2 retains version 2. Effective Core clients must be checked (Xray accepts clients/users alias, with non-nil clients taking precedence); do not validate an ignored array or permit an alternate spelling of protected JSON fields to bypass checks. Use the smallest direct handling needed for actual Core JSON semantics, not a full schema or security framework.

Preserve supported advanced non-identity fields such as log, business route, stream/security, flow, policy timeouts, and changed user level when its actual policy keeps required statistics enabled. Validate final JSON, not stale maps. Inbounds input is from the same compiled snapshot, including JSON and identity/binding evidence; validate its relationship with final managed users rather than treating maps as a final output. No output maps and no full C17-F01 consistency claim.

Errors use existing DomainError style with operation compiler.ApplyRawPatch, code xray.compiler.raw_patch_invalid, and context path containing the failed final JSON field; retain helper causes without logging config/credential values. All failures return nil and inputs stay unchanged. No best-effort partial output, silent overwriting or fallback.

Reference: pinned Xray-core 5ca6f4b7d4dc20a881d4330e498892697627ec0c; source copied read-only from registered checkout into /tmp/xui-pm06-c17-f07/reference. API services/direct-listen mode: infra/conf/api.go, app/commander/commander.go. First-match routing: app/router/router.go. Local inbound/stream behavior: infra/conf/xray.go, infra/conf/dokodemo.go. Actual user level and policy: infra/conf/policy.go, app/dispatcher/default.go. VLESS/HY2 clients precedence and credential/email fields: infra/conf/vless.go, infra/conf/hysteria.go, proxy/vless/validator.go. No panel/Core merge replacement; only real ir.MergeRawPatch RFC7396 provider.

Minimal proof: actual compiled API/inbounds/policy/routing/outbounds fixture -> ApplyRawPatch -> canonical JSON; accepted advanced patch retained, required API/stat/identity conflicts return field path and nil, input/result isolation. One official pinned temporary Core config check and reachable Stats/Handler API for an accepted final output is sufficient; no full deployment, old authentication matrix, coverage or attack testing.

## Paths and documentation responsibility

Only new function implementation and minimal tests under internal/xraymodel/compiler; Worker may update only this task document. PM owns docs/pm/PM06/README.md and authorized C17-F07 catalog/Reference changes. No other product/global documents, helper, Agent, Bundle, go.mod or migrations. No business/fallback/compatibility deletion without Supervisor obtaining user approval.

Worker startup follows assigned cwd docs/README.md -> USER_REQUIREMENTS -> USER_DIALOGUE topic index -> archive index -> this task as Worker route/current. PM startup additionally follows routes/PM_INDEX.md -> PM06 README. Read DELIVERY/GITHUB, direct C11-F07 provider and C17-F02/F05/F06 interfaces as needed. No old queue/Review/handoff intake. Stage updates replace stale task state and preserve useful technical evidence; cross-owner index/history changes go to PM. Conflict chain Worker -> PM06 -> Supervisor; do not invent product rules.

Full C17-F01 assembly, final maps, Agent/Bundle/Apply, quota and systemd deployment are excluded. Existing business behavior is not deleted. No fallback or in-scope debt authorized.

## Actual panel template reference

- MHSanaei/3x-ui commit `2730e4d071ae7d05225d44930463fccfa89b630e`, actual read-only clone `/tmp/xui-pm06-c17-f07/3x-ui`: `internal/web/service/config.json` is the embedded template (`setting.go:35`, `GetXrayConfigTemplate`); `xray.go:GetXrayConfig` loads it and reads DB clients (`ListForInbound`) to build credential/email entries and managed inbounds. `ensureAPIServices` adds panel-required services when an API block exists; `ensureStatsPolicy` forces the panel-specific statsUserOnline for every level. `xray_setting.go:SaveXraySetting` validates/stores edited template and `EnsureStatsRouting` moves/inserts API routing first. Adopt template/managed identity separation and preservation of internal API route. Do not copy silent repair, statsUserOnline requirement, fallback/version bridges, API disable behavior, extra services, ports or latest Core-only tunnel syntax; XUI uses its approved conflicts-as-errors and pinned Core fragment.
- Xboard commit `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`, registered checkout: `app/Protocols/SingBox.php:loadConfig/buildOutbounds`, `app/Protocols/Clash.php:handle` load subscription templates then inject central user/server data. This is client subscription generation, not a server raw-patch template; adopt only separate template and identity sources.
- 1Panel's registered scope is system management/config execution, not Xray managed-client template construction; no additional 1Panel intake needed here. There is no unresolved product conflict: the reference's repair behavior is a technical difference explicitly rejected by the XUI contract.

## Worker current handoff (2026-09-13)

- This Worker used the assigned cwd `/home/capi/.codex/worktrees/e0fe/xui`, the formal Worker session, and detached bootstrap `51a79411bfa1cf1b2396749a3550e7fe8c7d7619`. No branch, push, or PR was created.
- Added only `internal/xraymodel/compiler/apply_raw_patch.go`, `internal/xraymodel/compiler/apply_raw_patch_test.go`, and `internal/xraymodel/compiler/apply_raw_patch_integration_test.go`. This document is the only documentation path changed by the Worker.
- Data flow is compiled API/inbound/policy/routing/outbound JSON plus compiled identity bindings -> exactly one `ir.MergeRawPatch(config.JSON, patch)` -> independent `UseNumber` final tree -> final API, first-rule, reserved-outbound, effective-client, stable identity, and statistics checks. Nil patch is JSON null and failures return nil. Core `clients` precedence over `users` is respected. Duplicate case-fold spellings of protected fields and duplicate required services are rejected with field paths. Final maps, full C17-F01 assembly, and deployment remain out of scope.
- Targeted proof passed with `/home/capi/.local/go1.27.1/bin/go test ./internal/xraymodel/compiler -run '^TestApplyRawPatch' -count=1 -v`, including advanced business log/connection/routing/policy preservation, nil/error paths, API service duplicate rejection, actual-level statistics, email/member/HY2-auth protection, effective-user alias behavior, and case-fold conflict isolation. The pinned-Core test remains available through `XRAY_BINARY` and covers `run -test`, StatsService, and HandlerService against the accepted output; it was intentionally not repeated for this final service-count-only correction.
- PM06 independently reviews, integrates, commits/merges into `codex/pm06-c17-f07-1227`, and reclaims this Worker after receiving the detached commit below. No Function expansion is requested or delivered.

## PM independent acceptance and lifecycle

- Worker `01a09a36-356d-7f20-8d11-819cab4c1d0e`, assigned `e0fe/xui`: actual Luna/max/danger-full-access/never, capi own HOME/CODEX_HOME/config/auth and GitHub, sudo UID0, Go1.27.1 verified; independent native list/read confirmed Active/recoverable startup. It naturally returned final commit `5af0da605a417761b6bf74f8459d8e06ae950500`; native wait confirmed completed/idle without error. PM archived it after the natural return. No Active or pending-return Worker remains.
- PM cherry-picked that single detached commit as `04cc84d909ff4cabdf6e35d70868072fe12054f2` on the original branch. Worker and independent PM acceptance compiler subtree are identical: `926e337bd79695c494c34d79d06b70f626e21bc3`. Main documentation updates through `2578d6a5` were integrated; no product ownership changed.
- PM read all three added code/test files and the eight-path PR diff, verified the single real helper call, actual effective user lookup, stable credential/email association, nil failures, input isolation, and advanced fields retained. Pre-acceptance corrections covered Core case-insensitive duplicate field handling, actual users alias error paths, required service duplication, and removal of unnecessary restrictions on subsequent business rules. No existing business/fallback/compatibility code was deleted.
- In PM assigned `0bd4/xui`, independently ran `XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/xraymodel/compiler -run '^TestApplyRawPatch'`: PASS, including the real-Core test (not skipped). Log: `/tmp/xui-pm06-c17-f07/pm-acceptance.log`. Official binary version 26.7.28/5ca6f4b and SHA-256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d` verified by the test. Actual compiled fragments -> ApplyRawPatch -> canonical JSON passed Core configuration check; temporary loopback Core returned xui-api traffic counters and the stable managed VLESS user via HandlerService. gofmt and diff checks passed.
- C17-F07 only validates its required compiler invariants; it is not a complete Xray schema validator. C17-F01 still assembles the whole configuration, owns final client/inbound/outbound map consistency and downstream validation, and must pass the same snapshot plus explicit APIAddress. Missing patch is represented by the caller and skips this function; nil passed to this function is JSON null and rejected. No revision/Bundle/Apply, Agent, quota, systemd or established-connection termination claim. No in-scope workaround/debt.
- Final PR/merge identity and post-merge clean Worker worktree/branch reclamation are recorded in tracking #298; PM owns that lifecycle and Supervisor owns PM archival. Original shared workspaces and all historical resources are preserved.
