# Saved Draft compile production composition — C00-F04 / C02-F01

[Issue #1285](https://github.com/wcyws/xui/issues/1285) · [PM tracking #17](https://github.com/wcyws/xui/issues/17). One implementation branch `codex/pm00-draft-compile-composition-1285`, [PR #1286](https://github.com/wcyws/xui/pull/1286), target main. Existing Function enhancement; no count increase. Provider #1284 merged `3788b987ac21ce16236f9c3c74dad3d73f375f1c`; Supervisor explicitly released implementation and PM17 released catalog.

## Worker startup and ownership

恢复本 task 只从实际 assigned cwd 的 `docs/README.md` 唯一启动链进入：USER_REQUIREMENTS → USER_DIALOGUE 索引 → archive/README 索引 → 本 Worker task；再按相关性读取 PM00 README、DELIVERY/GITHUB、PRODUCT/ARCHITECTURE 与本 task 的接口/Reference。恢复事实以当前 Role/Git/GitHub/代码 fresh 核验为准，只在 assigned worktree 工作，不创建替代 worktree、不操作共享 `/work/xui`；PM00 是唯一 owning Role。

PM00 task `01a09c14-7297-7182-9a1e-e853ac2793f9` owns Issue/branch/PR、README/catalog、独立验收、merge 与 Worker lifecycle；本 task 已由 PM 验收收口。Worker 只保留固定提交与允许路径证据，不创建额外 branch/PR、不 push/merge；恢复或追溯问题只向 PM00 回报，冲突链为 Worker→PM00→Supervisor，不直接问用户。普通技术选择沿实际 Reference；业务变化、范围冲突或未授权业务删除交 PM。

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

2026-09-14：PM00 已完成 Worker 启动验收并放行。实际 assigned detached clean 工作树从冻结 `7d6bc9c44aeb42d6a6c7771da26d23cdee975157` 实施；仅使用当前 Linux 用户自有 HOME/CODEX_HOME/config/auth/GH 环境，未操作共享 `/work/xui` 或指定保全资源。

已完成最小生产接线：`BuildController` 复用同一 caller-owned DB/transactor、Draft repository 与 Client repository 构造 `drafts.NewPreviewService`，注入 `httpapi.Services.DraftCompiler`；`BuildRouter` 注册 `POST /api/v1/nodes/{id}/draft/compile` 的既有 `httpdrafts.NewCompileHandler`，保留 PATCH、optional component、API/SPA，并将真实 `route_count` 更新为 18。未改 domain/store/common/handler/compiler/migration/contracts/go.mod/provider/DTO/默认/保存逻辑/Profile，未删除业务。

产品修改仅为：`internal/controller/app/controller.go`、`internal/controller/app/draft_compile_test.go`、`internal/controller/httpapi/router.go`、`internal/controller/httpapi/router_test.go`。新组合测试通过真实迁移 SQLite、真实 Client/Binding、生产 HTTP PATCH 保存 typed Document，再经真实 BuildController→BuildRouter→F06→BuildNodeIR/CompileNode；核对最终 JSON/Config、Core/target/API/raw patch、Client/Binding、Trace，成功与真实 null raw-patch 编译失败均保持完整 Draft 的 version/timestamps/Document 不变，missing Draft 返回 404 且不建行。路由测试核对精确 path ID/context 与 route_count 18。

最小验证：`/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'` 通过；PM 独立验收 fresh 运行 17 项 focused 顶层测试，gofmt、diff-check 与 scope check 均通过。Worker fixed SHA 为 `0807cabd36529919d21dbc8f0b8f40db65f6a853`；PM 集成提交为 `af29b73f9d7a9e6b03029809784748018fec42d8`，产品树分别为 app `3511699b7ebb3f46f9d835ac1c2808e273c65e2b`、httpapi `a80899207a89d3ce1bda54b2b5ea56c80ade526e`。持久验收：[PR #1286 回执](https://github.com/wcyws/xui/pull/1286#issuecomment-5655586117)。无返修、workaround 或授权未完成债；Worker final `3d89c49a50cca89e77243b489d9034d04ba94a0e` 仅整理本任务文档，产品树不变；native completed/error=null、归档前 clean detached 已核验，现已归档，无 Active Worker。PR merge/分支收口由 [tracking #17](https://github.com/wcyws/xui/issues/17) 记录。

Zcode：none（composition root 禁投；复用已登记 Reference，无新增 Reference ID，Reserve #287 新 ID 条件未触发）。
