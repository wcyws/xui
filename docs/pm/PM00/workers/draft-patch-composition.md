# Draft PATCH production composition — C00-F04 / C02-F01

[Issue #1279](https://github.com/wcyws/xui/issues/1279) · [PM tracking #17](https://github.com/wcyws/xui/issues/17)。唯一分支 `codex/pm00-draft-patch-composition-1279`；PM 管理原 PR，Worker 仅在实际 assigned worktree detached 提交，不创建分支/PR、不 push。基线 `99f94bda6361f2997b385eb87db310f10cf60c84`（#1278 MERGED）。本次是既有两个 Function 补强，不新增计数。

## 恢复与归属

恢复只按 [docs/README.md](../../../README.md) 的唯一启动链与 PM 路由，查询 [tracking #17](https://github.com/wcyws/xui/issues/17) 和 [原 PR #1280](https://github.com/wcyws/xui/pull/1280) 的 fresh 状态；本任务不成为下一 Function 的启动指令。PM 独立验收/返修/合并，Worker 只负责允许产品与本任务证据；跨 ownership 给 owner 精确建议。

PM assigned `d4a7/xui`，Worker assigned `3870/xui`，均使用 capi 自有 HOME/CODEX_HOME/config/auth/GH、sudo uid0 和规定模型/权限。Worker 最终 `47160bad533dae49b98b95712a0f78504b1be9ea`，clean detached 后自然 completed/error=null 并归档。共享 `/work/xui`、c002 原 ref 包、`/tmp/xui-pm17-f21-preservation`、`refs/pm17-preserve/pr-*` 及其他指定资源未操作。

既有 PM00 172/165/320 任务只用于比照原始装配证据；本次完整接口与证据均在本文件，旧 Role/分支不恢复。普通技术先查 Reference/同类源码；关键产品选择、路径冲突或业务删除沿 Worker→PM→Supervisor。已完成本身不触发历史搬迁；本接口正被下游消费，保留在领域 current 索引。

## 冻结范围与接口

目标是用户通过真实 Controller `PATCH /api/v1/nodes/{id}/draft` 保存中心配置，得到完整持久 Draft。

- `httpapi.Services` 添加已有 `httpapi/drafts.DraftPatcher` seam。
- `BuildController` 在同一 caller-owned 已迁移 DB 和现有 transactor 上构造 `storedrafts.NewRepository`、`drafts.NewPatchService` 并注入；不改变资源生命周期。
- `BuildRouter` 注册 `httpdrafts.NewPatchHandler(services.DraftPatcher)` 的现有 ServeHTTP；保持路由日志计数、API/SPA 区分和非关键 polling/telemetry 缺失时可启动合同。
- 已合并 provider：`NewPatchHandler(DraftPatcher)*Handler`；`PatchDraft(context.Context,string,drafts.Patch)(drafts.Draft,error)`。JSON 四组 inbounds/outbounds/core/raw_patch 沿 provider DTO；缺省保留、列表完整替换、RawPatch present/value；返回 common envelope 的完整 Draft。F02 读/创建→version+1→保存，新行首次2，空 `{}` 仍递增。F03 caller version 不变；无 CAS/跨调用原子性或节点应用声明。

Worker 允许产品路径仅：

- `internal/controller/app/controller.go`
- `internal/controller/app/controller_test.go` 或同目录新增 `draft_patch_test.go`
- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go` 或同目录新增 `draft_patch_test.go`

Worker 文档仅本文件；PM 另可写 README 与 `FUNCTION_CONTRACTS.md` / `active_function_ownership.csv` 的 C00-F04/C02-F01 精确内容。API_COMMANDS 与调用拓扑不变。其他产品路径、domain/store/HTTP common/handler/go.mod/migration 禁改；生产 migration 2008 已注册。不另写 DTO/保存行为、无需求抽象或防御，不删除业务代码。无 workaround 或授权未完成债。

## 最小验证与 Reference

复用现有 `buildControllerTestDependencies` 或同等最小 fixture 的 OpenControllerDB、ControllerConfig、RunControllerMigrations、真实 SecretCodec。经实际 BuildController→BuildRouter→HTTP PATCH→真实数据库保存，关闭并重开读回完整 Draft；证明实际路径 ID、完整响应与持久值、局部编辑保持未选字段、版本递增。复用现有 optional-component/API/SPA 验证，不重复 F18 全字段错误矩阵或整产品测试。需要 reopen 路径时仅做本测试所需最小 fixture 调整。

推荐 focused 命令：`/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`，随实际新测试名称调整；gofmt、git diff --check。PM 独立复核 exact head/diff、允许路径、调用链/数据流和 fresh focused 命令，核对验收/final/merge 产品树。

Reference `3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`，已有只读缓存 `/tmp/xui-pm06-c17-f07/3x-ui`：`internal/web/controller/xray_setting.go:35-54,142-164`、`internal/web/service/xray_setting.go:27-44`、`internal/web/service/setting.go:347-390`。PM 已实读，Worker 实际复读相关函数；采用 route→service→持久化分层，不采用 global DB、form 编码、template healing、自动 restart/default。XUI 直接沿 Node/Task 现有 Services/BuildController/BuildRouter 组合；无新 Reference ID。

## 状态

2026-09-14：Worker 在 assigned `/home/capi/.codex/worktrees/3870/xui` 的 detached 冻结提交上完成生产接线。`BuildController` 以同一 caller-owned DB/transactor 构造 `storedrafts.NewRepository`→`drafts.NewPatchService` 并注入 `httpapi.Services.DraftPatcher`；`BuildRouter` 注册 `PATCH /api/v1/nodes/{id}/draft`，真实 `route_count` 更新为 17。产品仅修改 `internal/controller/app/controller.go`、同目录 `draft_patch_test.go`、`internal/controller/httpapi/router.go`、`router_test.go`；未改 provider/domain/store/common/handler/go.mod/migration 或其他产品路径。

真实集成测试经 BuildController→BuildRouter→HTTP PATCH→migration/repository 保存，证明首次版本 2、四组完整 Draft 响应、局部 outbounds 清空且未选字段保持、版本 3，并关闭 DB、重开并对完整 Draft（NodeID、版本、Document、时间戳）读回比较。实现提交 `1823e8c995f0affba65176d6204f67b9b6b4fb50`，测试证据收敛提交 `254a47bb03a0bb90b50d1c140f60966cfc04a3ce`；focused `go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`、gofmt、`git diff --check` 均通过。PM 在 assigned d4a7/xui 集成并独立验收 fixed `e9fb388f61dc9b638ab96600033dd77429984bf3`，fresh 相同 focused 命令通过 app 8 / router 7 共15个顶层测试；[验收回执](https://github.com/wcyws/xui/pull/1280#issuecomment-5655134613)。

PM 完整审阅生产 diff、最终测试与精确路径；测试复用已有 PatchDraftRequest、server fixture 并比较完整重开 Draft，无剩余 correctness/scope finding。Worker/PM 验收产品树一致：app `35c839cae61d384fad0d97b5c5488179dda825b2`，httpapi `8c9931788d8e9062367fab42a776b9de8eccb346`；最终文档与 merge 必须保持这两个产品树。原 PR 合并 SHA、分支回收与 final tree 由 [tracking #17](https://github.com/wcyws/xui/issues/17) 记录。无 Active Worker、无 workaround/授权未完成债，不自行启动下一 Function。

跨 owner 后继：PM17 README 的 F18“全局 router/app 留 PM00”与后继接线说明在 #1280 合并后应指向本任务交付；其他 C10/HTTP/Push 缺口保持。Supervisor 的 STATUS/ARCHITECTURE 同轮区分本 PATCH 已装配与其余未接线，不能扩大为整个 Draft/网页/节点应用完成。PM00 不越权修改这些文件。

Zcode: none（composition root 禁投；已登记 3x-ui Reference 复用，#287 新 ID 条件未触发）。
