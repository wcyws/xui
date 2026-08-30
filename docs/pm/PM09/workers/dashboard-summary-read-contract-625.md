# C28-F01/C02-F58 — Dashboard summary read-side contract

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：落盘第一条诚实的 Dashboard read-side service/HTTP contract。

目标：让 PM16 后续能实现 real REST client；没有可信 PM09 provider/read model 时严格返回现有 common HTTP 503 `UNAVAILABLE`，不得返回空 snapshot、fixture、fake online 或 placeholder success。

包含的 Function IDs：`C28-F01`、`C02-F58`（最小不可分离 service DTO/reader seam + HTTP handler contract）。

Baseline：`2cd54aa0bdd5b55f3ce5c9a7b3f2bc9f0ba7c3fd`。

GitHub：PM09 tracking #621（provider boundary，已关闭）；本 Worker Issue #625；只创建一个 PR。

## 冻结合同

- Contract IDs：`PM09-DASHBOARD-SUMMARY-HTTP`、`PM09-DASHBOARD-SUMMARY-DTO`、`PM09-DASHBOARD-STATE-MACHINE`、`PM09-DASHBOARD-READER-SEAM`、`PM16-DASHBOARD-REST-HANDOFF`。
- Method/path：`GET /api/v1/dashboard/summary`。本 Worker 不 wiring router；PM00 后续在 shared `Services`/`BuildRouter` 中 wiring。
- Domain package：`internal/controller/dashboard`。
- HTTP package：`internal/controller/httpapi/dashboard`。
- Reader seam：`GetDashboardSummary(context.Context) (Summary, error)`。
- Handler：`NewSummaryHandler(reader)`；`(*SummaryHandler).HandleDashboardSummary(http.ResponseWriter, *http.Request) error`。
- Success data fields only：
  - `state`: `ready | not_ready`；
  - `generated_at`: 可信 read model 的生成时间；
  - `source.kind`: 首版唯一合法值 `persisted_node_snapshots`；
  - `source.observed_at`: 本次 aggregate 所含 snapshot 中最老的真实 observation time，作为保守 freshness。
- 使用 Go `time.Time`，wire 为标准 RFC3339/RFC3339Nano JSON 时间；不要增加另一种时间编码。
- `offline` 是未来 C22-F02 的单节点/read-model 输入态；至少一个真实 offline 节点使可信聚合为 `not_ready`，但本 DTO 不伪造 node list/count，也不把 offline 作为 top-level state。
- `ready`/`not_ready` 使用现有 common success envelope、HTTP 200。
- nil/typed-nil reader、provider missing、init fail、provider-wide runtime fail、global read-model fail、缺失或不可信 provenance 均为 domain `CodeUnavailable`，用现有 `common.WriteAPIResultContext` 输出 HTTP 503：`{"ok":false,"request_id":"...","error":{"code":"UNAVAILABLE","message":"..."}}`。不得建立第二套错误 envelope。
- service 返回的 domain error 必须保持为 handler 返回 cause；writer error 与 service cause 的组合沿现有 handler 风格处理。
- 当前没有真实来源，禁止加入 `node_total`、`node_online`、`node_degraded`、`node_offline`、`inbound_total`、`running_tasks`、`recent_failures`、traffic、certificate、slot、client 或 quota 字段。

## 允许路径

- `internal/controller/dashboard/**`
- `internal/controller/httpapi/dashboard/**`
- `docs/pm/PM09/README.md`
- `docs/pm/PM09/workers/dashboard-summary-read-contract-625.md`

## 最小 oracle

- focused Go tests prove exact success DTO/envelope and request context propagation；
- nil 与 typed-nil reader -> 503 `UNAVAILABLE`；
- reader `CodeUnavailable` -> preserve cause + 503 `UNAVAILABLE`；
- no route registration and no production provider/no-op/fake；
- `gofmt`、`go test` focused packages、`git diff --check`、strict allowlist。

## 不在本任务处理

PM00 router/composition/HTTP lifecycle；PM16 Web/REST implementation；polling timer、SSH、snapshot collection/parser/store/migration、retry/backoff；Node/task/traffic aggregate；任何 protected global docs；N02、PM06、N08-F03、Zcode。

可达性边界：本 Worker 只落未来 PM00 router 可真实消费的 service DTO/reader seam 与 handler；在 PM00 wiring 和 concrete HTTP lifecycle 完成前，endpoint 不可用户访问，不得宣称 read side 已完成。
