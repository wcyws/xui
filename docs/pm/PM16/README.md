# PM16 — Web Application & Operations UI

- 范围：16 Functions / 38 Points；tracking [#5](https://github.com/wcyws/xui/issues/5)；Wave 1 建壳，后续按真实 API 分阶段实现。
- 负责：`web/` SPA、API client 和各功能页面。
- 不负责：后端业务规则、Xray JSON 拼装、用 mock 冒充 production 状态。

## Current

- Active task/Worker：无。
- 已完成：C29-F17 `TasksPage()` 由 [PR #1140](https://github.com/wcyws/xui/pull/1140) 交付独立
  `/tasks` production consumer，固定消费 PM00 `C02-F76` 的 `GET /api/v1/tasks?limit=20` 九字段 wire；列表、
  完整详情、loading/error 与刷新恢复均不使用 mock fallback、假分页或派生 Task 语义。C29-F02
  `NodesPage()` persisted-node-list production consumer 已由 [PR #1009](https://github.com/wcyws/xui/pull/1009)
  交付；C29-F13 由 [PR #1095](https://github.com/wcyws/xui/pull/1095) 交付 production `SystemPage` 的
  persisted Node 显式选择与 available-kernel 只读展示，含只读 Refresh、loading/empty/error 状态；使用
  同源 REST，无 mock fallback 或操作按钮。
- production `ApiProvider` 默认使用同源 REST；Dashboard 只消费真实 summary readiness/provenance/freshness。其他尚无 provider 的方法明确返回 unavailable；mock 仅可显式注入 dev/test/demo。
- production build 将 `web/dist` 编译期嵌入 `xpanel-controller`，运行时不读取外置 dist。Deployments 保留
  既有 rich Task 只读 UI，但其 production rich Task provider 仍 unavailable；C29-F17 不重解释该页面语义。
- 节点卡、总体流量及其他操作页面等待各自真实 API；C29-F10 只完成 Deployments 只读 task-history 子集，
  C29-F17 已实现通用独立 Tasks 页面。没有真实合同前不恢复 production mock，也不静态指定后续 Function。

完成的 Session、SHA、测试矩阵、依赖审计和分支回收只查 Worker、Git 与 GitHub；它们不进入 PM current。
