# C17-F07 — ApplyRawPatch

[Function #1227](https://github.com/wcyws/xui/issues/1227) / [tracking #298](https://github.com/wcyws/xui/issues/298). Unique branch `codex/pm06-c17-f07-1227`.

PM06 assigned /home/capi/.codex/worktrees/0bd4/xui, Session 01a09a0a-0245-70c1-b317-604bc26ee636. Baseline aa6da6a4; clean worktree; pre-creation duplicate Function Issue/PR/branch search empty; no Worker yet. Product identity boundary is awaiting an explicit user decision through Supervisor; it is not frozen or approved.

Proposed signature (identity policy pending Supervisor):

```go
type RawPatchConfig struct {
    JSON any
    APIAddress string
    Inbounds CompiledInbounds
}
func ApplyRawPatch(config RawPatchConfig, patch any) (map[string]any, error)
```

Inbounds must be the same C17-F02 output used to assemble JSON; it supplies the managed identity expectations, not final maps. No output maps are fabricated. Exactly one ir.MergeRawPatch(config.JSON, patch) returns the independent UseNumber tree. Every error returns nil. nil patch means JSON null and fails the object/config requirements. Caller represents missing patch separately and does not call this function for missing patch.

Check final routed xui-api: explicit supplied endpoint, unique reserved inbound, api tag, StatsService/HandlerService; no api.listen alternate mode. Keep required first API rule unconditional (no extra matchers or balancer), and no business outbound using reserved xui-api tag. Reserved API inbound cannot acquire stream/sniffing changes that break the existing plaintext local management connection. Detailed representation can use expected C17-F06 fragment, without new catalog call edges or fallback.

Check final stats object, policy.system four inbound/outbound flags, policy.levels.0 user flags, and the uplink/downlink flags of each final actual managed user level (absent level means 0; uint32 wire semantics). Additional policy parameters and correctly enabled levels remain allowed.

Pending product boundary: how much identity mutation raw patch may make. Proposed protection is managed inbound tag/protocol/members and UUID/auth to CoreEmail association from same compiled input, while accepting changes to unrelated supported advanced fields and ordering. No full C17-F01 output/map consistency claim.

Reference: pinned Xray-core 5ca6f4b7d4dc20a881d4330e498892697627ec0c; source copied read-only from registered checkout into /tmp/xui-pm06-c17-f07/reference. API services/direct-listen mode: infra/conf/api.go, app/commander/commander.go. First-match routing: app/router/router.go. Local inbound/stream behavior: infra/conf/xray.go, infra/conf/dokodemo.go. Actual user level and policy: infra/conf/policy.go, app/dispatcher/default.go. VLESS/HY2 clients precedence and credential/email fields: infra/conf/vless.go, infra/conf/hysteria.go, proxy/vless/validator.go. No panel/Core merge replacement; only real ir.MergeRawPatch RFC7396 provider.

Minimal proof: actual compiled API/inbounds/policy/routing/outbounds fixture -> ApplyRawPatch -> canonical JSON; accepted advanced patch retained, required API/stat/identity conflicts return field path and nil, input/result isolation. One official pinned temporary Core config check and reachable Stats/Handler API for an accepted final output is sufficient; no full deployment, old authentication matrix, coverage or attack testing.

## Paths and documentation responsibility

Only new function implementation and minimal tests under internal/xraymodel/compiler; Worker may update only this task document. PM owns docs/pm/PM06/README.md and authorized C17-F07 catalog/Reference changes. No other product/global documents, helper, Agent, Bundle, go.mod or migrations. No business/fallback/compatibility deletion without Supervisor obtaining user approval.

Worker startup follows assigned cwd docs/README.md -> USER_REQUIREMENTS -> USER_DIALOGUE topic index -> archive index -> this task as Worker route/current. PM startup additionally follows routes/PM_INDEX.md -> PM06 README. Read DELIVERY/GITHUB, direct C11-F07 provider and C17-F02/F05/F06 interfaces as needed. No old queue/Review/handoff intake. Stage updates replace stale task state and preserve useful technical evidence; cross-owner index/history changes go to PM. Conflict chain Worker -> PM06 -> Supervisor; do not invent product rules.

Full C17-F01 assembly, final maps, Agent/Bundle/Apply, quota and systemd deployment are excluded. Existing business behavior is not deleted. No fallback or in-scope debt authorized.
