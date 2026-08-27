# PM09 Dashboard 与 Polling 已交付合同历史

本文件保存 2026-08-20 已交付的 PM09 Dashboard read-side 与 polling/provider 合同边界。它们不是
N10-F03 `CollectSlotSnapshot()` 的 current task，也不构成恢复旧 PM09/Worker 的依据；仅在追溯 Issue #621、
#625、PR #626/#628/#630/#632 或解决相关合同冲突时读取。

## C28-F01/C02-F58 Dashboard summary read-side

- Issue #625 / PR #626 冻结 `PM09-DASHBOARD-SUMMARY-HTTP`、`PM09-DASHBOARD-SUMMARY-DTO`、
  `PM09-DASHBOARD-STATE-MACHINE`、`PM09-DASHBOARD-READER-SEAM` 与 `PM16-DASHBOARD-REST-HANDOFF`。
- Exact route 为 `GET /api/v1/dashboard/summary`。可信 `ready`/`not_ready` 使用既有 success envelope 和 HTTP
  200；`data` 只含 `state`、`generated_at` 与 `source.kind/source.observed_at` provenance，首版唯一 source
  kind 为 `persisted_node_snapshots`。
- `offline` 只作为未来单节点/read-model 输入并汇总为 `not_ready`，不是 top-level DTO state。missing/typed-nil
  reader、provider/read-model failure 或缺少可信 provenance 均为 domain `CodeUnavailable`，映射 HTTP 503 /
  `UNAVAILABLE`；不得用 empty/fake success 代替。
- 固定 seams：`dashboard.SummaryReader.GetDashboardSummary(context.Context) (dashboard.Summary, error)`、
  `httpapi/dashboard.NewSummaryHandler(reader)`、`(*SummaryHandler).HandleDashboardSummary(...) error`。
- PR #628 注册 shared route，PR #630 接入 production Web consumer，PR #632 接入 concrete HTTP lifecycle。
  PM00 保留 composition、HTTP lifecycle、cancel/wait/resource ownership；PM16 不增加 mock fallback/retry。

## C22-F01 polling/provider availability

- Issue #621 冻结 `C22-F01-PROVIDER-SEAM`、`PM09-READINESS-SOURCE` 与 `PM09-CONSUMER-CONTRACT`；它是
  已关闭 Function Issue，不是长期 PM tracking。
- seam 精确为 `ScheduleNodePolling(context.Context) error`。context 为 caller-owned；返回值只报告同步
  初始化/注册。`nil` 不表示已有 snapshot、节点 online、telemetry fresh 或 dashboard ready，也不转移 lifecycle
  ownership。
- provider missing 或初始化失败不阻止 Controller/HTTP/API/SPA 启动；read side 诚实为 unavailable，初始化
  error 保留原始 cause。未来单节点 runtime poll failure 对应真实 offline/not-ready；provider-wide failure 导致
  read model 不可信时同样 unavailable。本合同不定义 recovery、timer、retry、backoff 或 full polling。
- readiness 只能来自 PM09-owned provider/read-model state 与真实 persisted snapshot provenance/freshness。
  `not_ready` 必须对应真实状态；unavailable 不得被 empty snapshot、mock/no-op 或 fake ready 替代。
- PM09 owned C22-F01 orchestration contract、未来 C22-F02 runtime state、C22-F03 parser、C22-F04/C01-F35
  persistence/readiness source；PM00 owns composition/HTTP lifecycle，PM16 owns production consumer/UI，PM03
  owns SSH。本合同不冻结 NodeSnapshot 字段、JSON、schema 或额外 lifecycle handle。
- 当时 baseline：PM00 #619/PR #620/merge `36f172102f5708af395dfb2aa67b6e25a46fba82` 提供 consumer
  seam 与 `CodeUnavailable` mapping；当时尚无 PM09 provider、NodeSnapshot 或 snapshot store/parser。

## 当前读取规则

上述合同仍是对应已交付能力的历史证据，但不再占用 PM09 README current task 区。若它们重新成为直接
依赖，先 fresh 核验代码/GitHub，再把仍有效结论提炼回 PM09 current；不得从本历史文件恢复旧动态状态。
