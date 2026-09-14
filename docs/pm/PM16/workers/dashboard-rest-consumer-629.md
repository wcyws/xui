# C29-F01 Dashboard REST消费接口

production ApiProvider 默认同源 restApiClient；本 Dashboard 子集消费 GET /api/v1/dashboard/summary。当前 provider 已接通四条 GET，见 [WEB API boundary](../WEB.md#api-boundary)，不能把本任务的历史范围当作整个 provider 的现状。mock 仅显式 dev/test/demo 注入。

200 envelope要求ok=true、非空request_id、ready|not_ready、RFC3339时间与persisted_node_snapshots来源，snake_case转browser state/generatedAt/source.kind/source.observedAt。可信not_ready显示Not ready，不能当失败。503/UNAVAILABLE、network/unreachable、非法响应显示Dashboard unavailable且无summary数据。

Dashboard 不显示无真实来源的 node/task/traffic counts；不调用 tasks API。Nodes/System/普通 Tasks 已由各自任务接通 REST；Deployments 的 rich Task 与 Xray config provider 仍 unavailable，不由本 Dashboard 子集提供。

实现路径 `web/src/api/restApiClient.ts`、context.tsx、types.ts、`web/src/pages/DashboardPage.tsx`；PR #630记录npm typecheck/build与受控浏览器ready/not_ready/503三态通过，其他页面无新增请求。此为C29-F01 bounded subset，不代表完整Dashboard。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
