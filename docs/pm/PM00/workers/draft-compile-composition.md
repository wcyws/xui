# Saved Draft compile production composition — C00-F04 / C02-F01

[Issue #1285](https://github.com/wcyws/xui/issues/1285) · [PM tracking #17](https://github.com/wcyws/xui/issues/17). One implementation branch `codex/pm00-draft-compile-composition-1285`, one PM-managed PR, target main. Existing Function enhancement; no count increase. Provider #1284 merged `3788b987ac21ce16236f9c3c74dad3d73f375f1c`; Supervisor explicitly released implementation and PM17 released catalog.

## Worker startup and ownership

Follow the assigned cwd `docs/README.md` unique chain: USER_REQUIREMENTS → USER_DIALOGUE index → archive/README index → this Worker route/task; then relevant PM00 README, DELIVERY/GITHUB and PRODUCT/ARCHITECTURE. Verify actual Luna/max/danger-full-access/never, current user's HOME/CODEX_HOME/config/auth ownership, sudo uid0, GitHub identity and assigned cwd without exposing secrets. Only use assigned worktree; no replacement worktree or shared `/work/xui` operations. Return startup facts to PM00 and wait for PM startup acceptance before implementation.

PM00 task `01a09c14-7297-7182-9a1e-e853ac2793f9` owns issue/branch/PR, README/catalog, independent acceptance, merge and Worker lifecycle. Worker implements and commits on detached frozen task head; no extra branch/PR, push or merge. Only one Active Worker. Worker reports to PM00, PM00 to Supervisor; no direct user questions. Ordinary technical choices follow actual Reference; business changes, scope conflicts or unauthorized business deletion go to PM.

Worker allowed product files exactly:

- `internal/controller/app/controller.go`
- `internal/controller/app/draft_compile_test.go`
- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`

Worker documentation only this task. PM additionally may modify `docs/pm/PM00/README.md` and C00-F04/C02-F01 exact fields of `docs/catalog/active_function_ownership.csv` and `FUNCTION_CONTRACTS.md`. Supervisor additionally authorized PM-only C02-F20 production-consumption status in `docs/catalog/API_COMMANDS.md`; HTTP contract and all other API sections stay unchanged. No other files, domain/store/common/handler/compiler/migration/contracts/go.mod, PM17 README or call edges. Keep prior PATCH code. No business deletion.

Stage current/evidence updates by replacing stale state, preserving still useful interfaces and verification. Give PM exact index/history/cross-owner gaps; do not edit them yourself. Historical reading only PM00 draft-patch-composition and PM17 F06/F20 task interface/Reference sections as needed; no old Role revival. Preserve all shared/named resources, c002 original ref/package, `/tmp/xui-pm17-f21-preservation`, `refs/pm17-preserve/pr-*` and paused old stacks. Worker does not read/manage/wait for Zcode.

## Contract and minimal implementation

`BuildController` already constructs one `transactor`, `draftRepository`, `clientRepository` over caller-owned migrated DB. Reuse them in `drafts.NewPreviewService(transactor, draftRepository, clientRepository)`, inject through `httpapi.Services.DraftCompiler` typed as existing `httpdrafts.DraftCompiler`, register `httpdrafts.NewCompileHandler(services.DraftCompiler)` for `POST /api/v1/nodes/{id}/draft/compile`; update real route_count 17→18 and relevant comments.

PM17 interface is `CompilePreview(context.Context,string)(compiler.CompiledNode,error)`; constructor `NewCompileHandler(DraftCompiler) *CompileHandler`. Reuse `CompileDraftResponse` (12 snake_case fields, final JSON as RawMessage, original nested provider types). Client sends `{}`. Existing decoder accepts null/unknown fields without input override. Core/target/API/patch come only from saved Document. Bad JSON 400, missing Draft 404, remaining errors through existing common mapping, including private codes 500. No new DTO, projection/compiler/save behavior, Profile provider, defaults/override or resource lifecycle changes. Preview is read-only, no creation/version/applied/Push. Preserve optional polling/telemetry and API/SPA behavior.

## Minimal evidence and Reference

One focused real composition test should create actual migrated SQLite state and real Client/Binding, use existing production HTTP PATCH to save a self-contained typed Document, then real BuildController→BuildRouter→POST→F06→BuildNodeIR/CompileNode. Verify readable final JSON, matching Config, expected persistent identity and API/target/raw patch, meaningful Trace pointer into final JSON. Compare complete saved Draft including version/timestamps/Document after success and representative real compiler failure; close/reopen to prove persistence unchanged. Missing Draft stays absent, bad JSON follows existing errors. Reuse existing PATCH fixture/helpers where suitable and keep tests small; do not copy F06/F20 matrices or full Core checks.

Add minimal router method/path/context service-dispatch proof as needed. Run `/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`, gofmt and diff-check. Existing TestBuildController includes optional dependencies and TestBuildRouter checks API/SPA/log count. No unrelated/full-product testing.

Actual Reference read: `3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`, cache `/tmp/xui-pm06-c17-f07/3x-ui`, `internal/web/controller/xray_setting.go:77–137`, `internal/web/controller/server.go:332–338`; adopt real service boundary and JSON transport, reject healing/default/restart. Re-read pertinent functions; use existing XUI composition style. No new Reference ID.

## Current

2026-09-14：PM00 已完成 Worker 启动验收并放行。实际 assigned `/home/capi/.codex/worktrees/215d/xui`，从冻结 `7d6bc9c44aeb42d6a6c7771da26d23cdee975157` detached clean 实施；仅使用当前用户 capi 自有环境，未操作共享 `/work/xui` 或指定保全资源。

已完成最小生产接线：`BuildController` 复用同一 caller-owned DB/transactor、Draft repository 与 Client repository 构造 `drafts.NewPreviewService`，注入 `httpapi.Services.DraftCompiler`；`BuildRouter` 注册 `POST /api/v1/nodes/{id}/draft/compile` 的既有 `httpdrafts.NewCompileHandler`，保留 PATCH、optional component、API/SPA，并将真实 `route_count` 更新为 18。未改 domain/store/common/handler/compiler/migration/contracts/go.mod/provider/DTO/默认/保存逻辑/Profile，未删除业务。

产品修改仅为：`internal/controller/app/controller.go`、`internal/controller/app/draft_compile_test.go`、`internal/controller/httpapi/router.go`、`internal/controller/httpapi/router_test.go`。新组合测试通过真实迁移 SQLite、真实 Client/Binding、生产 HTTP PATCH 保存 typed Document，再经真实 BuildController→BuildRouter→F06→BuildNodeIR/CompileNode；核对最终 JSON/Config、Core/target/API/raw patch、Client/Binding、Trace，成功与真实 null raw-patch 编译失败均保持完整 Draft 的 version/timestamps/Document 不变，missing Draft 返回 404 且不建行。路由测试核对精确 path ID/context 与 route_count 18。

最小验证：`/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'` 通过；gofmt 与 `git diff --check` 通过。当前待办仅为 detached commit、PM 独立验收和最终文档/PR 收口；无 workaround 或授权未完成债。

Zcode：none（composition root 禁投；复用已登记 Reference，无新增 Reference ID，Reserve #287 新 ID 条件未触发）。
