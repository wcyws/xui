# Draft PATCH production composition — C00-F04 / C02-F01

[Issue #1279](https://github.com/wcyws/xui/issues/1279) · [PM tracking #17](https://github.com/wcyws/xui/issues/17)。唯一分支 `codex/pm00-draft-patch-composition-1279`；PM 管理原 PR，Worker 仅在实际 assigned worktree detached 提交，不创建分支/PR、不 push。基线 `99f94bda6361f2997b385eb87db310f10cf60c84`（#1278 MERGED）。本次是既有两个 Function 补强，不新增计数。

## Worker route/current

唯一启动链：实际 assigned cwd 的 `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md` 索引 → `docs/archive/README.md` 索引 → 本任务（Worker route/current）→ PM00 README、完整 DELIVERY/GITHUB、相关 PRODUCT/ARCHITECTURE、精确 catalog 与代码。重新核验 Session Luna/max/danger-full-access/never、当前用户自己的 HOME/CODEX_HOME/config/auth/GH ownership、sudo 和 GitHub；不输出密钥。先向 PM00 回启动短包，PM 核验实际 materialized 和环境后实施。

只在 create_thread 实际 assigned cwd 工作，不手工另建替代 worktree，不操作共享 `/work/xui` 或其他 Role 树。保全共享 HEAD06ccb0e3/dirty/index、c002 原 ref 包、`/tmp/xui-pm17-f21-preservation`、`refs/pm17-preserve/pr-*` 及历任指定资源。Worker 不读取、管理或等待 Zcode。

每阶段及收口整理本任务 current、接口和验证证据，直接替换失效状态，保留有效合同；需要领域/全局索引或历史迁移时给 PM 精确建议。PM 负责 README/tracking/catalog 和原 PR 的验收、返修、合并/回收。历史仅展开 PM00 的 `c00-f04-build-controller-172.md`、`c02-f01-build-router-165.md`、`c02-f01-c00-f04-node-create-composition-320.md` 技术证据，以及 PM17 `c02-f18-patch-draft-http.md` / README 的下游接线；不恢复历史 Role/stack。普通技术先实际读 Reference 与本仓同类装配，自主采用最短路径；关键产品选择、路径冲突或未授权业务删除沿 Worker→PM00→Supervisor。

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

真实集成测试经 BuildController→BuildRouter→HTTP PATCH→migration/repository 保存，证明首次版本 2、四组完整 Draft 响应、局部 outbounds 清空且未选字段保持、版本 3，并关闭 DB、重开并对完整 Draft（NodeID、版本、Document、时间戳）读回比较。实现提交 `1823e8c995f0affba65176d6204f67b9b6b4fb50`，测试证据收敛提交 `254a47bb03a0bb90b50d1c140f60966cfc04a3ce`；focused `go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`、gofmt、`git diff --check` 均通过。PM 继续按原 PR 做 fixed-head 验收、集成与生命周期收口。
