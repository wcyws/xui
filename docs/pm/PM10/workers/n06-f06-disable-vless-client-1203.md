# N06-F06 DisableVLESSClient — #1203

[Function Issue](https://github.com/wcyws/xui/issues/1203) · [PM10 tracking](https://github.com/wcyws/xui/issues/715). Supervisor `01a09913-773d-70f0-be5a-dd40a7e23fc1`; PM `01a09936-0748-7d20-91fd-e366f6b84ff7`, assigned `/home/capi/.codex/worktrees/a878/xui`. Fresh branch baseline `914a6fd27463deacc187a09e58bda627d10c08c3`; unique branch `codex/pm10-n06-f06-1203`, [PR #1205](https://github.com/wcyws/xui/pull/1205). Worker independently reported capi UID 1002, own HOME/CODEX_HOME/gh wcyws, sudo UID 0 and verified Go1.27.1; clean branch at freeze before implementation. Worker `01a09938-0417-7ba0-ac53-6bde32750ce3`, assigned `/home/capi/.codex/worktrees/0e3d/xui`; formal list active, actual turn context `gpt-5.6-luna`/`max`, `danger-full-access`/approval `never`. Frozen task commit `333b1d9c`. PM hands the branch to Worker while detached; Worker commits/pushes and detaches for PM acceptance.

PM verified capi UID 1002, own HOME `/home/capi`, CODEX_HOME `/home/capi/.codex`, own config/auth/gh credentials (GitHub wcyws; no secrets exposed), actual `gpt-6-astra`/`medium`, `danger-full-access`/approval `never`, sudo UID 0, Go `/home/capi/.local/go1.27.1/bin/go` version go1.27.1. Worker must fresh verify its own model `gpt-5.6-luna`/`max`, user/environment/access and assigned worktree before implementation. Do not switch or modify shared `/work/xui` or another Role worktree.

## Frozen interface and semantics

Only N06-F06. Package `quota` exposes:

```go
type VLESSClientBinding struct {
    Email string
    InboundTags []string
}
func DisableVLESSClient(ctx context.Context, provider *xray.UserProvider, binding VLESSClientBinding) error
```

Caller supplies the exact authentication email and actual VLESS inbound tags from the running configuration, plus `xray.NewUserProvider(explicitLoopbackEndpoint)`. Email is the Core authentication lookup key, not an inferred display email or client ID. One client may be in multiple supplied inbounds. Pass email, tags and context unchanged to concrete `RemoveVLESSUser` in supplied order; return the first failure with `%w` and failing tag context. Stop on error; earlier successful removals remain, later targets are not attempted, no rollback/retry. Reject an empty inbound list because no explicit disable target was provided; do not otherwise add speculative validation/frameworks. Successful return means all supplied removals succeeded, not global restriction/Apply success.

PM inspected `internal/controller/clients/types.go` and `list_node_clients.go`: center binding holds ClientID/InboundIDs, with the read view pairing XrayUserStatIdentity. `internal/contracts/trafficpolicy/trafficpolicy.go` has independent client and inbound identities, no binding, credentials or eligibility. The existing VLESS builder (`internal/xraymodel/inbound/vless.go`) reads `ClientRef.Email` for the client and `compiler/inbounds.go` emits that exact `ClientIR.Email` as Core `email`; no verified composition joins this to collection identities. Thus this leaf accepts explicit caller targets and does not fabricate a Node mapping, choose display-email/stat-identity equivalence or expand schema. N06-F05 caller, qualification, production target derivation and Agent composition remain future work.

Only authentication users are removed. Established connections are not promised terminated; the product's all-user restriction contract remains unchanged. No restart/fallback, business-code deletion, policy/ledger/Bundle/runtime-state/center/Agent/enable/restore changes. No unknown/no-op success provider.

## Exclusive allowed paths

Worker may add only:
- `internal/node/quota/disable_vless_client.go`
- `internal/node/quota/disable_vless_client_test.go`
- `internal/node/quota/disable_vless_client_integration_test.go`

PM is this slice's sole documentation integrator: Worker returns exact evidence for this task and posts Function Issue/PR facts, without editing docs. PM maintains this task and `docs/pm/PM10/README.md`, only N06-F06 in `FUNCTION_CONTRACTS.md` and ownership CSV, and small reference_manifest evidence. No go.mod/go.sum or xray provider changes. Existing N06-F06→N04-F08 edge is correct and unchanged. Report cross-owner documentation needs precisely to PM; PM08 README/global status belong to owning Roles.

## Actual Reference and minimal proof

PM read pinned official Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` (v26.7.28): `app/proxyman/command/command.go:55-100`, `proxy/vless/inbound/inbound.go:244-247`, `proxy/vless/validator.go:34-57`. Adopt tag-specific HandlerService operation, actual email lookup/delete and real errors; reject CLI status as removal proof and any assumption of established-connection termination. Worker reads these relevant actual source portions too.

Inherit provider authentication/wire evidence [PM08 #1200](https://github.com/wcyws/xui/pull/1200) and [fixed provider task](../../PM08/workers/n04-f08-remove-vless-user-1199.md), precisely received at [#715 comment](https://github.com/wcyws/xui/issues/715#issuecomment-5651349710). Official binary `/home/capi/.codex/task-artifacts/xui-n04-f08-1199/xray`, SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`; verify before reuse. No need to repeat PM08 authentication matrix.

Minimum consumer integration: isolated pinned Core with three VLESS inbounds and target/control identities; call N06-F06 through real N04-F08 for two explicit inbounds; inspect actual Core user lists before/after to prove both requested removals, retained control users and untouched third inbound. A short opt-in XRAY_BINARY test may inspect official `api inbounduser` JSON; it must call Go N06-F06 to remove. Focused local gRPC tests through the same concrete provider prove exact ordered request/context, failure/cancellation/cause preservation, and stop-after-error; no fake service success can replace real Core evidence. Use bounded local test startup/cleanup. PM independently runs `XRAY_BINARY=... /home/capi/.local/go1.27.1/bin/go test ./internal/node/quota -count=1 -v` at final head, reviews diff/paths and formatting. No systemd/production deployment claim.

## Documentation and lifecycle

Unique startup chain: docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/task → scoped catalog/code; read DELIVERY/GITHUB. Only expand PM08 task, the linked receiver comment and Reviewer #41 comment 5651222086 if needed; no historical queues or Zcode. Worker reports interface, changed paths/dataflow, source provenance, exact commands/results, model/environment/baseline/commit/PR and limitations; PM integrates current/evidence and indexes only relevant history. Conflicts go Worker → PM → Supervisor; ordinary technical/environment choices stay local. No workaround; authorized undelivered scope is N06-F05/qualification/production composition/full restriction and Apply.

Worker creates the only PR linked to #1203 and #715, commits/pushes, then detaches its clean assigned worktree and returns handoff. PM reviews/requests repairs on the same branch, independently accepts/merges, closes Issue, deletes remote task branch, archives Worker and reclaims clean Worker worktree/local branch. PM remains clean/detached for Supervisor archival. Final lifecycle URLs belong in tracking after merge.

## Cross-owner handoff

After this PR merges, Supervisor/owning PM08 should refresh the stale “N06-F06 unimplemented” consumer observation in `docs/catalog/FUNCTION_CONTRACTS.md` N04-F08 Caller/actor, its N04-F08 ownership CSV row and PM08 current README. PM10 authorization covers only its N06-F06 catalog row, so those paths/sections remain untouched here. Correct statement: N06-F06 directly consumes the real provider; N06-F05 and production Agent composition still do not call this leaf. PM08 task #1199 remains fixed provider-proof history, not a reactivated Role.

## PM independent acceptance

PM independently reviewed Worker product commit `e7c32325` from freeze `333b1d9c`: exactly the three allowed product files, 33-line production implementation; no xray provider, go.mod/go.sum, policy/state/Agent edits or business deletion. Context/email/tags pass unchanged into concrete N04-F08, `%w` preserves the failed provider error, ordered first-error stop leaves prior successful removals in place. Empty targets fail before a provider call.

Verified binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`, version Xray 26.7.28 / 5ca6f4b. PM ran independently in assigned a878 worktree:

```sh
XRAY_BINARY=/home/capi/.codex/task-artifacts/xui-n04-f08-1199/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/quota -count=1 -timeout=30s -v
```

PASS: pinned real Core before/after lists for three VLESS inbounds; target removed from both requested inbounds, control retained and third inbound unchanged. Four focused concrete-provider cases pass: exact ordered targets/email, first RPC failure with `errors.Is`/gRPC code and unattempted later target, in-flight cancellation, and empty-target rejection. Actual log `/home/capi/.codex/task-artifacts/xui-n06-f06-1203/pm-quota-tests.log`. Provider authentication behavior is inherited from PM08 #1200; this consumer does not repeat that matrix or claim systemd/production Agent/full restriction/Apply coverage. Catalog review confirms only N06-F06 changed and Function count is unchanged; direct call edge already existed and is preserved.

Worker returned final clean detached head `e7c32325d63411751c1458e5673ce85f2dd84d1c`, independently confirmed by PM with exact remote PR head and assigned worktree status. Only the three allowed product files changed from frozen task commit. PM accepted with no required repairs; subsequent PM edits are only the five authorized documentation files. Origin/main additions since baseline affect only Supervisor current documents, without changing the accepted product tree. Final merge/closed-Issue/Worker archival and remote/local branch/worktree cleanup are recorded in tracking #715 after merge; PM itself remains for Supervisor archival.

Worker turn completed normally and PM archived formal task `01a09938-0417-7ba0-ac53-6bde32750ce3`; no Active Worker or pending repairs. Its clean temporary worktree is ready for post-merge reclamation.
