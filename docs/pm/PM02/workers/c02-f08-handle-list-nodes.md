# C02-F08 — HandleListNodes

任务：冻结实现 `C02-F08 HandleListNodes` 与不可分离的 production route/composition。

目标：让 bodyless `GET /api/v1/nodes` 经统一 API envelope 返回真实 SQLite 中的持久 Node 列表。

包含的 Function IDs：`C02-F08`。不可分离 integration 只接现有 `C03-F05 -> C01-F10 -> SQLite`。

基线与分支：`5b557ff5b2588d519b027582eab6397bdccff27c`；`pm02/c02-f08-handle-list-nodes`。

输入/输出与调用接口：无业务 body、filter、query；恰好一次调用
`ListNodes(r.Context(), nodes.NodeFilter{})`。成功 `data` 必须是 non-nil `[]NodeSummary`，保持 provider 的 ID
升序，只允许 wire 字段 `id/alias/host/ssh_port/credential_id/created_at/updated_at`。

真实链路：`HTTP -> C02-F08 -> C03-F05 -> C01-F10 -> SQLite`。`BuildController` 从现有
`nodeRepository` 构造 `NodeListReader` 并注入 `httpapi.Services`；router 注册 `GET /api/v1/nodes`。

允许修改的 PM02 路径：

- `internal/controller/httpapi/nodes/handler.go`
- `internal/controller/httpapi/nodes/handler_test.go`
- `internal/controller/httpapi/nodes/handler_integration_test.go`
- `docs/pm/PM02/README.md`
- 本文件

Supervisor 为本任务显式授权的 PM00 exact paths：

- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/controller_test.go`

若编译或真实 composition 需要第五处 PM00 路径，立即停止并报告 PM，不自行扩权。

需要保持的错误行为：不调用 `C02-F02 DecodeJSON`；使用现有 C02-F03 mapping。C03-F05 error/cancel cause
原样可追踪；missing dependency 返回 `UNAVAILABLE` 且 context event 为 `API_NODE_LIST`；writer failure 沿
现有 `errors.Join` 语义同时保留 primary 与 writer cause。

禁止：其他 PM00 路径、`store/nodes`、C03-F05、migrations、PM01/PM03、Bootstrap、Web、Snapshot/telemetry、
core/catalog/STATUS、filter/sort/retry/fallback、相邻 Function；禁止伪造 online/health/latency/region/Xray version。

完成证据：typed 七字段/顺序/non-nil empty；exact-once/context/error/cancel/writer failure；router GET；
BuildController 真实 SQLite integration；dynamic persisted-row negative control；focused/race、gofmt、diff check、
exact-path audit。

GitHub：PM tracking #38；Function Issue #1004；draft PR #1005。

明确允许但尚未完成的技术债及退出条件：无。Catalog 的 C02-F02/body/filter/Snapshot edge 漂移不在本产品 PR
修改，继续交 Supervisor/未来获授权 catalog integration。

文档整理：Ready handoff 前把本文件更新为 exact head、changed paths、验证和遗留项；PM README 只维护当前
Active/完成能力，不堆积流水。

## Ready handoff evidence

- Exact implementation head: `0b43fc4d2c624118da91759c9a85ccf03eb7f04e`。
- Changed paths: `internal/controller/httpapi/nodes/handler.go`、
  `internal/controller/httpapi/nodes/handler_test.go`、
  `internal/controller/httpapi/nodes/handler_integration_test.go`、
  `internal/controller/httpapi/router.go`、`internal/controller/httpapi/router_test.go`、
  `internal/controller/app/controller.go`、`internal/controller/app/controller_test.go`、
  `docs/pm/PM02/README.md`、`docs/pm/PM02/workers/c02-f08-handle-list-nodes.md`。
- Call chain: `GET /api/v1/nodes` → `httpapi.nodes.HandleListNodes` →
  `NodeListReader.ListNodes(ctx, nodes.NodeFilter{})` → C03-F05 → C01-F10 SQLite。
- Verification passed: focused `go test ./internal/controller/httpapi/nodes ./internal/controller/httpapi ./internal/controller/app`;
  focused `go test -race ./internal/controller/httpapi/nodes ./internal/controller/httpapi ./internal/controller/app`;
  repository `go test ./...`; `gofmt -d`; `git diff --check`; exact-path audit。
- Remaining: no work remains inside the frozen C02-F08 contract. Catalog C02-F02 body/filter/Snapshot edge drift remains
  explicitly outside this product PR and is handed to Supervisor/future catalog integration. Draft PR #1005 remains
  unmerged for PM closeout.

## PM acceptance

- PM independently reviewed Worker handoff head `99465c9592e9fa9cf981482d8f354e3faf49deb1`; Standards 0 / Spec 0。
- Fresh PM checks passed: focused tests, focused race, full `go test ./...`, gofmt, diff check, exact nine-path audit and
  live PR mergeability. No fifth PM00 path, product conflict, fallback or authorized debt was introduced。
- Worker Session `01a054e9-0228-7522-b6ae-2c7311064b2c` completed its turn; PM owns merge and lifecycle cleanup。

上下文规则：遵守 `docs/README.md` 唯一启动链。Worker 不读取公共 PM 启动链或历史；本任务不需要历史。

Active gate：Worker 第一条报告必须给出 session ID、`gpt-5.6-luna/max`、真实用户/uid、HOME/CODEX_HOME、
unrestricted/approval disabled、`sudo -n id`、cwd/worktree、branch、HEAD/baseline、GitHub `wcyws` auth 和 clean
status；不得进入或修改 `/work/xui` 或任何其他 Role worktree。启动失败时停止，不自行创建替代 Worker，
不向用户求批，只报 PM。

文档冲突：无；若发现新产品冲突、current 漂移或路径授权不足，保持 blocked 并精确上报 PM，不自行猜测。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。
