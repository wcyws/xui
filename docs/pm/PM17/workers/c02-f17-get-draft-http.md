# C02-F17 — HandleGetDraft HTTP adapter

[Function #1292](https://github.com/wcyws/xui/issues/1292) / [tracking #1253](https://github.com/wcyws/xui/issues/1253)。唯一分支 `codex/pm17-c02-f17-1292`，基线 `129fa143b5b0a9c4ba473d995d1c38a183ea7bbc`。PM 负责唯一 PR、验收、合并和生命周期收口；Worker 只在实际 assigned detached worktree 提交，不建分支、不 push、不建 PR。

## Worker route/current

本 Worker 已从 assigned cwd 严格读取 `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md` 索引 → `docs/archive/README.md` 索引 → 本 task；并按需读取 PM17 README、`DELIVERY.md`、`GITHUB.md`、C02-F17/F01 current contract、F01 task、现有 Draft HTTP adapter 与实际 Reference。当前用户 `capi` 自有 HOME/CODEX_HOME、配置/认证 ownership、`sudo -n` 与 GitHub 身份已 fresh 核验，未输出凭据。

默认 Worker 模型仍是 Luna/max；本 task 的首次 Luna 调用因 token model-group 403 未 materialize，用户随后明确授权同一 Worker 以 Terra/max 恢复。一次 Terra relay 断流后，用户再次授权仅恢复同一 worktree/任务链；不创建替代 Worker、不切换任务或模型。恢复时该 task 文件、产品改动、Worker 提交和 PR 均不存在，Issue #1292 OPEN。

仅允许新增或修改：

- `internal/controller/httpapi/drafts/get.go`
- `internal/controller/httpapi/drafts/get_test.go`
- 本 task 文件

不得修改 router/app、domain/store/common、migration、`go.mod`、PM17 README 或其他文档。共享 `/work/xui`、其他 Role worktree 与既有保全资源仅可只读核验。Worker 不读取、管理或等待 Zcode。需要改变产品语义、允许路径或删除业务代码时，沿 Worker → PM17 → Supervisor 上报。

## 冻结实现合同

实现 `GET /api/v1/nodes/{id}/draft` 的独立 HTTP adapter，不注册全局路由。提供 `NewGetHandler(DraftReader) *GetHandler`、`ServeHTTP` 与 `HandleGetDraft(http.ResponseWriter, *http.Request) error`；`DraftReader` 只暴露一次 `GetOrCreateDraft(context.Context, string) (drafts.DraftView, error)`。

`HandleGetDraft` 只读取 `r.Context()` 与 `r.PathValue("id")`，原样调用 C10-F01 一次。成功时用 `common.WriteAPIResultContext` 写 common Result envelope，data 直接为 provider 的 `drafts.DraftView`：顶层 JSON 固定 `draft`、`node_clients`，持久 Draft、绑定顺序和身份视图保持 provider 原值。F01 的缺行初始化、非原子 F21/F08 边界均由真实 service 承担；adapter 不构造 repository/transaction/service；F01 可能初始化缺失 Draft，F08 失败仍保留初始化，不默认配置，不过滤/写回身份，不保存、编译、Push 或推进 applied。

provider error 使用现有 common domain mapping；直接 handler 方法同时保留 provider 和 response-writer cause。`API_DRAFT_GET` 仅为事件标识，不新增公共错误码。没有 body DTO、router wiring、app composition 或额外校验。

`docs/catalog/FUNCTION_CONTRACTS.md` 的 C02-F17 Calls 行仍机械列出 `C02-F02`，但 C02-F02 是 JSON body decoder；当前用户冻结的是无 body GET，且现有 bodyless GET handler 只调用 reader 与 C02-F03。最新用户接口和 HTTP 语义优先，因此本片不为 GET 增加 DTO/DecodeJSON。catalog 不在 Worker 允许路径内；PM17 验收时应在该精确行移除 C02-F02，记录这是 catalog 修正而非本 adapter 的未完成实现。

最小验证：通过本地 request/ServeMux 证明原 context/path 只传一次、common 成功 envelope 直接包含 `draft`/`node_clients` 与 request ID、domain error 映射，以及 provider/writer cause 保留。运行 `gofmt`、`git diff --check` 与 `/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/httpapi/drafts`；不重验既有 Function 或全仓测试。

## Reference 与采用

实际阅读 MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/controller/xray_setting.go` 读取 handler：采用 handler 将持久配置读取结果直接交给 HTTP 响应、错误立即返回的边界。XUI 采用现有标准库 handler/common envelope 和独立 C10-F01 服务，不采用该参考中的 form 输入、默认值、DB healing 或运行 Core 重启。无新 Reference ID 或 pin 变更。

## 实施与验证（2026-09-14）

已新增 `internal/controller/httpapi/drafts/get.go` 与 `get_test.go`。`NewGetHandler` 注入一个窄 `DraftReader`，`HandleGetDraft` 对原 request context/path ID 只调用 `GetOrCreateDraft` 一次；成功直接写入 `DraftView` 的 common envelope，失败走现有 domain mapping，并在 writer 同时失败时保留两条 cause。没有构造 repository/service、读取 body、改写 Draft/NodeClients 或加入 router/app wiring。

新增测试覆盖：完整 `draft`/`node_clients` 成功 data 与 request ID、标准库 `GET /api/v1/nodes/{id}/draft` 通过真实 C10-F01 `GetService` 的一次 F21/F08 读取链、NOT_FOUND common mapping、provider/writer cause 同时可观察。验证已通过：

`/home/capi/.local/go1.27.1/bin/gofmt -w internal/controller/httpapi/drafts/get.go internal/controller/httpapi/drafts/get_test.go`

`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/httpapi/drafts`

只新增本 task 与两个批准代码文件；`git diff --check` 通过。未运行无关全仓测试；未改 router/app、domain/store/common、migration 或 `go.mod`，未删除业务代码、未创建 PR/push。Worker Session 已 materialized；首个 turn 因 Luna 403 失败，Terra turn 曾 relay 断流后在同一任务恢复成功。Issue #1292 在提交前仍为 OPEN，PM17 取得本 Worker exact detached commit 后负责唯一 PR、独立验收、合并和 lifecycle 收口。
