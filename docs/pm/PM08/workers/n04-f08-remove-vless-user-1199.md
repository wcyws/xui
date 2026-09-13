# N04-F08 RemoveVLESSUser — #1199

## Frozen task

- Owner/integrating PM08; Function **only N04-F08**. [Issue #1199](https://github.com/wcyws/xui/issues/1199), [tracking #41](https://github.com/wcyws/xui/issues/41), [Reviewer decision](https://github.com/wcyws/xui/issues/41#issuecomment-5651222086).
- Supervisor `01a09913-773d-70f0-be5a-dd40a7e23fc1`; PM `01a0991a-20ca-7d72-b726-4887611ce0fa`, assigned `/home/capi/.codex/worktrees/6f49/xui`. Worker ID/cwd and startup evidence are recorded below after creation.
- Fresh baseline `45333d46fba84ad1b3307121c017ae4b855380d9`; **unique implementation branch `codex/pm08-n04-f08-1199`**, one PR. PM hands this branch to Worker after freezing; PM stays detached during Worker edits. Worker commits/pushes then detaches at handoff; PM resumes same branch for independent acceptance/integration.
- PM verified capi own `/home/capi` and `/home/capi/.codex`, capi-owned config/auth and own gh credentials (`wcyws`), actual session `gpt-6-astra`/`medium`, `danger-full-access`/approval `never`, `sudo -n id` UID 0, `/home/capi/.local/go1.27.1/bin/go version` go1.27.1. Worker must independently verify its current Linux user's own environment, model `gpt-5.6-luna`/`max`, permissions and assigned cwd without exposing secrets or borrowing another user's environment.

## Interface and boundary

`NewUserProvider(endpoint string) *UserProvider` and `(*UserProvider).RemoveVLESSUser(ctx context.Context, inboundTag, email string) error`. Endpoint is explicit loopback host:port supplied by caller, with no default/config/env/CLI fallback. Follow `StatsProvider` dial/context/insecure local gRPC style. Direct call to `/xray.app.proxyman.command.HandlerService/AlterInbound`, operation type `xray.app.proxyman.command.RemoveUserOperation`. Return actual errors wrapped with `%w`; missing user/tag, canceled context and unavailable RPC are errors. No speculative pre-query, retry or success normalization.

Pinned Xray owns email lookup/normalization and actual user deletion. Only authentication user is removed; established connections are not promised disconnected. The product's all-user restriction requirement remains unchanged and requires later independent closure. Contract consumer N06-F06 is **not implemented and has no production call here**; do not implement it or claim quota/Apply closure.

## Allowed Worker paths (exclusive)

- `internal/node/xray/remove_vless_user.go`
- `internal/node/xray/remove_vless_user_test.go`
- `internal/node/xray/remove_vless_user_integration_test.go`
- `internal/node/xray/handler/command/command.proto`
- `internal/node/xray/handler/command/command.pb.go`
- `internal/node/xray/handler/command/command_grpc.pb.go`
- `internal/node/xray/handler/serial/typed_message.proto`
- `internal/node/xray/handler/serial/typed_message.pb.go`
- This task file only for docs.

Keep protocol surface minimal: TypedMessage, RemoveUserOperation, AlterInbound request/response/service; test-only Core querying may use official CLI with inspected response, never CLI remove success as proof. No go.mod/go.sum changes or unrelated generated protocol. Temporary binaries/source can reside outside tracked files or ignored reference_projects; record provenance and reproducible invocation.

PM alone may integrate PM08 README, N04-F08 section in FUNCTION_CONTRACTS.md and same CSV row, and xray-core evidence in reference_manifest.yaml. Existing N06-F06→N04-F08 edge must be checked, no change if correct. No PM10 README/state/policy, Bundle, composition, running-state writer, start/stop/recovery or global current edits. No business-code/DB/physical-config deletion; no restart/fallback.

## Reference and proof

Read pinned official Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` (`v26.7.28`): `app/proxyman/command/command.proto`, `command.go`, `common/serial/typed_message.proto`, `main/commands/all/api/inbound_user_remove.go`, `proxy/vless/inbound/inbound.go`, `proxy/vless/validator.go`. PM read all relevant paths before freezing. Adopt exact wire/API/validator semantics; reject official rmu CLI's printing failures and continuing as acceptance, and do not copy unrelated Core business/connection lifecycle.

Minimum proof: official pinned Xray temporary local process enabling HandlerService with two explicit VLESS users; both fresh authentications work before removal; call new Go provider to remove target; inspect Core user list and demonstrate a new target authentication fails while the other still succeeds. Unknown user/tag and RPC failure preserve real error/cause. A few focused seam tests may verify wire/context/cause but cannot replace real Core evidence. Use local isolated ports/processes; no systemd required; smoke is not production node deployment. PM independently reruns proof at exact PR head and reviews paths/dataflow.

## Documentation and handoff

Unique startup chain: docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/task → relevant code/catalog; read DELIVERY/GITHUB. Only expand the linked Reviewer comment for task history. Maintain this task's interface, reference, commands/results, exact Worker/model/environment/baseline/commit/PR and limits. Report cross-owner documentation needs to PM; no invented product decisions. No separate historical report is needed while evidence is still consumed. Worker updates Function Issue/PR; PM maintains tracking/current and later archives Worker/reclaims clean worktree. Conflicts: Worker → PM → Supervisor; ordinary technical/environment decisions remain local. Workaround/debt: none.

## Execution evidence

Pending native Worker creation and verification.
