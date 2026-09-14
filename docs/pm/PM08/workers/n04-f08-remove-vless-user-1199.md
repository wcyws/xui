# N04-F08 RemoveVLESSUser — #1199

## Frozen task

- Owner/integrating PM08; Function **only N04-F08**. [Issue #1199](https://github.com/wcyws/xui/issues/1199), [tracking #41](https://github.com/wcyws/xui/issues/41), [Reviewer decision](https://github.com/wcyws/xui/issues/41#issuecomment-5651222086).

交付基线：观察 `45333d46fba84ad1b3307121c017ae4b855380d9`；实际分支父提交 `cb2ab109a6e982956a8b99a750d41ae169ab5614`，冻结 `4097201b7d20ee59f3678e9f142e17531ee901e2`。

启动按 [docs/README 唯一链](../../../README.md#唯一启动链)及 [PM/Worker 路由](../../../routes/PM_INDEX.md)执行；按相关性读取本任务与直接依赖。模型、权限、实际 assigned cwd、自有配置认证和 Git/GitHub 生命周期统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)及 [GITHUB](../../../core/GITHUB.md)核验，不沿用旧账号、目录或 Session 指令。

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

## Implementation and verification (2026-09-13)

- `UserProvider` dials the explicit endpoint with the same local insecure gRPC style as `StatsProvider`, sends one `HandlerService.AlterInbound` request containing the official full-name `RemoveUserOperation`, and wraps each actual dial/encode/RPC cause with `%w`. There is no pre-query, CLI removal, retry, restart, fallback, or production caller.
- The allowed minimal protocol surface was generated from `internal/node/xray/handler/serial/typed_message.proto` and `internal/node/xray/handler/command/command.proto`: `TypedMessage`, `RemoveUserOperation`, `AlterInboundRequest/Response`, and `HandlerService.AlterInbound`. The generated service path is `/xray.app.proxyman.command.HandlerService/AlterInbound` and the operation type is `xray.app.proxyman.command.RemoveUserOperation`.
- Reference verification used official Xray source commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` (`v26.7.28`), including the pinned command/typed-message definitions, `AlterInbound`, `RemoveUserOperation`, VLESS `RemoveUser`, and validator deletion semantics. The supplied official release binary reports `Xray 26.7.28 ... 5ca6f4b`; binary SHA256 is `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`. PM recorded the matching official release zip/GitHub asset digest `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`.
- The opt-in integration test starts that official binary locally with `HandlerService`, an API inbound, and two explicit VLESS users. Before removal, both users complete a loopback TCP echo payload round-trip. The test removes only the target through the Go provider, checks the official `api inbounduser` list, proves a fresh target authentication/round-trip fails without reaching the loopback destination, and proves the control user's fresh round-trip still returns the exact payload. Unknown tag and unknown email calls preserve and log the exact Core causes `app/proxyman/command: failed to get handler: missing-inbound > app/proxyman/inbound: handler not found: missing-inbound` and `proxy/vless: User missing-user@example.test not found.`; assertions also require a non-nil unwrap, both wrapped/unwrapped `codes.Unknown`, and the exact cause text. Seam tests cover exact wire fields, an RPC status cause, `%w` preservation, and context cancellation.
- Pinned Xray's default Freedom rules block private targets, so the test-only `direct` outbound has an explicit `finalRules` allow for TCP `127.0.0.0/8`; this is required solely for the local echo proof and does not alter the production provider. The process cleanup kills Xray, waits for `Wait` to finish, then reads captured logs.

Reproducible minimum commands (Go 1.27.1):

```text
go test ./internal/node/xray -run 'TestUserProviderRemoveVLESSUser|TestRemoveVLESSUserAgainstPinnedXray' -count=1 -v
XRAY_BINARY=/home/capi/.codex/task-artifacts/xui-n04-f08-1199/xray go test ./internal/node/xray -run '^TestRemoveVLESSUserAgainstPinnedXray$' -count=1 -v
```

Focused seam and pinned-Core runs passed on this Worker. The opt-in Core run printed the pinned version and the two actual unknown-operation causes above. No systemd or production node deployment was used. This feature removes an authentication user only; it does not promise established connections are disconnected, does not close the all-user restriction/quota/Apply chain, and does not implement N06-F06.

Worker implementation commits are `b48ef93a` (provider, protocol surface, seam/integration tests, and initial evidence) and `b3bd0bef` (exact Core-cause assertions, no-destination target proof, cleanup signal, and baseline clarification). The single PR is [#1200](https://github.com/wcyws/xui/pull/1200), linked to [#1199](https://github.com/wcyws/xui/issues/1199) and [tracking #41](https://github.com/wcyws/xui/issues/41); it was pushed from `codex/pm08-n04-f08-1199` at `b3bd0bef` before this task-record handoff update. PM independently reruns the final branch head and owns acceptance/merge. Worker handoff commit `e54792ed60fbed718a6cb2a53d7dec62023cbbad` was pushed and independently confirmed clean/detached in `5759/xui`; PM resumed the same implementation branch. No merge or branch deletion was performed by Worker.

## PM independent acceptance and consumer handoff

PM independently reviewed final Worker head `e54792ed` and ran the complete xray package with the official binary at product commit `b3bd0bef`; `git diff b3bd0bef..e54792ed -- internal/node/xray` is empty. Command:

```text
XRAY_BINARY=/home/capi/.codex/task-artifacts/xui-n04-f08-1199/xray go test ./internal/node/xray/... -count=1 -v
```

PASS (including the real Core test, two-user data flow, missing tag/user exact cause and cancellation); gofmt and diff checks passed. Actual log is `/home/capi/.codex/task-artifacts/xui-n04-f08-1199/pm-xray-tests-final.log`; durable [PM acceptance](https://github.com/wcyws/xui/pull/1200#issuecomment-5651335873) records the command and observed causes. Eight product files plus this Worker task were the entire Worker delta from freeze. PM's later commit only integrates authorized documentation; no product behavior was changed after acceptance.

PM synchronized its README, only N04-F08 in the contract and ownership CSV, and only xray-core reference evidence. N06-F06→N04-F08 is the unchanged contract edge; no production consumer exists. [PM10 #715](https://github.com/wcyws/xui/issues/715) receives provider/limits after merge. Entire-node restriction, existing connection termination, policy/ledger/composition and full Apply are separate work, with the existing all-user product requirement retained. No business code was deleted and no workaround/debt added.

Worker completed its authorized scope and PM archived task `01a0991c-24d0-75c1-9853-3579eddab91e`; there is no Active Worker. PM owns clean worktree/unique-branch cleanup after merge. Final PR merge, Issue closure and lifecycle evidence are recorded in [tracking #41](https://github.com/wcyws/xui/issues/41). This task remains the current interface and reproduction reference for the future consumer; it does not reactivate the completed Worker.
