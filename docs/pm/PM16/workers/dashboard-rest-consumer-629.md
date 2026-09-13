# C29-F01 Dashboard REST消费接口

production ApiProvider默认同源restApiClient，唯一已接通请求为GET /api/v1/dashboard/summary；其他ApiClient方法委托unavailableApiClient。mock仅显式dev/test/demo注入。

200 envelope要求ok=true、非空request_id、ready|not_ready、RFC3339时间与persisted_node_snapshots来源，snake_case转browser state/generatedAt/source.kind/source.observedAt。可信not_ready显示Not ready，不能当失败。503/UNAVAILABLE、network/unreachable、非法响应显示Dashboard unavailable且无summary数据。

Dashboard不显示无真实来源的node/task/traffic counts；不调用tasks API。Nodes/Deployments/Xray不因该接口接通而获得真实REST能力。

实现路径 `web/src/api/restApiClient.ts`、context.tsx、types.ts、`web/src/pages/DashboardPage.tsx`；PR #630记录npm typecheck/build与受控浏览器ready/not_ready/503三态通过，其他页面无新增请求。此为C29-F01 bounded subset，不代表完整Dashboard。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
