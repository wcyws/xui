# PM00 Worker brief — dashboard summary shared-router wiring (#627)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：消费已合入 PM09 dashboard read-side seam，完成最小 shared router wiring。

目标：把 `internal/controller/dashboard.SummaryReader` 从 `app.Dependencies` 注入 `httpapi.Services`，并在 `BuildRouter` 注册 exact `GET /api/v1/dashboard/summary`。无 provider 时真实返回 common `503 UNAVAILABLE`；可信 `ready` / `not_ready` reader 透传 PM09 `200` DTO。

包含的 Function IDs：PM00 shared composition `C02-F01` + `C00-F04`；仅消费已合入 PM09 `C28-F01` + `C02-F58`，不修改其实现。

输入/输出与调用接口：

- 输入：`app.Dependencies.DashboardSummaryReader controllerdashboard.SummaryReader`（optional，允许 nil/typed-nil）。
- 传递：`BuildController -> httpapi.Services.DashboardSummaryReader -> BuildRouter`。
- 路由：`GET /api/v1/dashboard/summary`。
- handler：`dashboard.NewSummaryHandler(reader).HandleDashboardSummary(w, r) error`，只用现有标准库 `http.HandlerFunc` 形状适配；handler 已自行写 common envelope，禁止发明第二套 adapter。
- 输出：nil/typed-nil/unavailable/untrusted 为现有 common `503 UNAVAILABLE`；可信 `ready|not_ready` 为现有 PM09 `200` DTO。

主要代码路径（严格 allowlist）：

- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/controller_test.go`
- `docs/pm/PM00/workers/dashboard-summary-router-wiring-627.md`

需要保持的错误/日志行为：handler error 在 common envelope 写出后才返回；router 可忽略该 error，但不得重复写响应。`HTTP_ROUTER_BUILT` 仍只记录一次，route count 精确增加一。reader 不得成为 startup hard dependency。polling 继续 optional。

TDD 公共 seams 与最小验证：

1. `BuildRouter(...).ServeHTTP`：先 RED，再 GREEN，证明 route 存在；nil 与 typed-nil 各自 `503 UNAVAILABLE`；可信 `ready` 与 `not_ready` 各自 `200` 且 DTO/provenance 保持；既有 credential 和 Node routes 不破坏。
2. `BuildController`：nil 与 typed-nil dashboard reader 均构造成功；无 polling 仍构造成功；注入值原样进入 `Controller.Services`。
3. focused：`go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1` 与 `go test ./internal/controller/app -run '^TestBuildController$' -count=1`。
4. 完成前：`gofmt`、`git diff --check`、strict allowlist、`go test ./... -count=1`。

GitHub：PM tracking #17；唯一实现 Issue #627；PR 只创建一个并关联 `Closes #627` 与 `Refs #17`。

Reference：无。现有 main 代码和 PM09 merged contract 足够。

不在本任务处理：PM09 provider/store/snapshot/polling 实现；fake/no-op/mock/empty Summary；Web/PM16 client；concrete HTTPServer；cmd；Start/Shutdown；C00-F05/F06 external cancel/wait handle；任何 lifecycle/config/retry/state machine/新抽象。不得声称 endpoint 用户可达。

交接：PM16 可在未来 production client 消费该 exact route，并同时处理 `503 unavailable` 与 `200 not_ready`；下一 PM00 server/lifecycle slice 仍须独立闭合 concrete listener/cmd/Start/Shutdown 和既有 C00-F05/F06 blocker。

## Worker delivery evidence

- RED head: `fd9f989376f488a8b0971ffa7a7f3cb700340a8b` — test-only changes; both focused commands failed before production wiring existed.
- GREEN head: `8e0569fe93817ed63e5d15d39d5c06a5fe34fb5a` — minimal wiring and route registration; both focused commands passed.
- Call chain: `Dependencies.DashboardSummaryReader -> BuildController -> Services.DashboardSummaryReader -> BuildRouter -> GET /api/v1/dashboard/summary -> http.HandlerFunc -> dashboardhttp.NewSummaryHandler(reader).HandleDashboardSummary(w, r)`.
- Changed implementation/test paths: `internal/controller/httpapi/router.go`, `internal/controller/httpapi/router_test.go`, `internal/controller/app/controller.go`, `internal/controller/app/controller_test.go`.
- `gofmt`, `git diff --check`, strict allowlist, and both focused commands passed. `go test ./... -count=1` passed for all other packages but has the pre-existing root-only `internal/node/ipc/common` `permission_probe` failure; that package is unchanged by this task.
