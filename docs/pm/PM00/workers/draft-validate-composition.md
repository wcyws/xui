PM00，tracking #17，Supervisor coordination #1317 / authorization #1318。

增强 C00-F04 BuildController / C02-F01 BuildRouter，不增加 Function 计数。消费已合并 C10-F05 #1320、C02-F19 #1322，基线 554d7702e6a4c482d9aff5cf7cb7932dc7c3b4f1。

复用同一 caller-owned 已迁移 DB/transactor、Draft/Client repositories 构造 NewValidationService，注入 Services.DraftValidator，注册既有 NewValidateHandler 到 POST /api/v1/nodes/{id}/draft/validate。body {}；200 data.valid/findings；配置失败报告保持字段，零report运行失败沿 common。只读、不初始化/保存/applied/编译/Push。保留 GET/PATCH/compile、API/SPA、optional 与资源生命周期。

Worker 产品允许：internal/controller/app/controller.go、同目录 draft_validate_test.go 及必要既有测试；internal/controller/httpapi/router.go、router_test.go。Worker 文档只允许 docs/pm/PM00/workers/draft-validate-composition.md。所有 Role 从 [docs/README](../../../README.md) 唯一启动链进入；Worker 负责自身 task current/证据/交付记录整理，PM 负责 PM00 README、获授权 catalog FUNCTION_CONTRACTS/active_function_ownership 的 C00-F04/C02-F01/C10-F05/C02-F19 装配状态、API_COMMANDS 本 endpoint，以及 PM17 README/F19 task 消费状态。Worker 不改跨 ownership 文档；文档冲突、范围/关键业务冲突沿 Worker→PM→Supervisor 上报。

真实 BuildController→BuildRouter→HTTP F19→F05→迁移SQLite/PM04/BuildNodeIR，证明有效/invalid 报告、Draft及身份不变、缺Draft不插入；复用现有 PATCH/compile fixture。保留路由/context、API/SPA 定向测试。不复制 provider 矩阵，不改 provider/common/DTO/default/Profile/config source，不删除业务流程。无 workaround 或允许未完成债。

PM session 01a0b54a-841c-7d72-92cb-097a10d4e026；本 Worker 为当前正式独立 Worker session，PM 已核验实际 `gpt-5.6-luna/max`、完全访问/never、原 assigned isolated worktree（session-linked；账号中性）和唯一分支，当前已恢复并 active；不创建替代 Worker。一个任务、一个分支、一个产品PR。实际环境路径在 tracking 中留证，repo 文档使用账号中性描述。

Reference：实读缓存 `/tmp/xui-pm06-c17-f07/3x-ui` 的 3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e：`internal/web/controller/xray_setting.go:initRouter`、`getXraySetting`、`geodataValidate`，以及 `internal/web/service/setting.go:GetXrayConfigTemplate`。采用其薄路由→service→持久读取边界；本任务只装配既有 XUI validator/handler，拒绝 healing/default/保存重启副作用。

Zcode: none（composition 不可投递；#287 无新增 Reference ID；#288/#289/#292 UI/export Reserve 与本轮无关）。

## 当前交付

已完成 C00-F04/C02-F01 最小生产接线：`BuildController` 复用 caller-owned `transactor`、Draft repository 与 Client repository 构造 `drafts.NewValidationService`，注入 `Services.DraftValidator`；`BuildRouter` 注册既有 `httpdrafts.NewValidateHandler` 到 `POST /api/v1/nodes/{id}/draft/validate`，路由计数更新为 20。GET/PATCH/compile、API/SPA、optional 组件和资源生命周期未改。

产品/task 修改仅限 `internal/controller/app/controller.go`、`internal/controller/app/draft_validate_test.go`、`internal/controller/httpapi/router.go`、`internal/controller/httpapi/router_test.go` 与本文件。真实 app 测试复用 `buildControllerTestDependencies`、`patchDraftThroughRouter`、`draftCompileDocument`，覆盖迁移 SQLite → BuildController → BuildRouter → HTTP F19 → F05 → PM04 Client/Binding → BuildNodeIR 的 valid/invalid report；两种报告均核对完整 Draft、Client/Binding 身份不变，缺 Draft 返回 404 且不插入。router 测试核对 API/SPA 保留、精确 path/context 单次调用和 `route_count=20`。

已执行：`PATH=/usr/local/go/bin:$PATH go test ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter' -count=1`、定向 valid/invalid/context 测试、`gofmt`、`git diff --check`。产品固定 head 为 `b9e211b51a2d7f25d80388f821d0fb6cde0fe1e5`；唯一产品 PR 为 [#1324](https://github.com/wcyws/xui/pull/1324)，`Closes #1323`、关联 tracking `#17`。后续仅在本文件补录 task/PR 收口元数据，final head 与 product fixed head 的差异仅为本 task 文档；等待 PM 独立验收和收口。无 workaround 或允许未完成债。
