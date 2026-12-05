# C29-F01 Dashboard REST消费接口

生产 ApiProvider 默认用同源 `restApiClient` 消费 `GET /api/v1/dashboard/summary`。浏览器的 mock 仅用于显式 dev/test/demo 注入。其他 Dashboard 读取见 [WEB API](../WEB.md#api-boundary)。

`200` 信封要求 `ok:true`、非空 `request_id`、`ready|not_ready`、RFC3339 时间及 `persisted_node_snapshots` 来源。浏览器消费 `state/generatedAt/source.kind/source.observedAt`，显示「已就绪」或「未就绪」及原时间、来源。

有效的 `503 UNAVAILABLE` 信封表示当前拿不到可信就绪汇总。页面说明本次读取结果，提示管理员结合下方已有节点管理状态与观测时间核对。原安全错误文字、错误码和请求标识可按需打开。真实 fetch 拒绝继续显示无法连接，非法 JSON、状态或信封继续显示响应格式无效。汇总失败本身不提供节点归因、数量或任何全局就绪结论；节点健康卡、已保存观测和用量、逐入口探针与在线身份覆盖各按原来源和时间展示。

实现沿 `web/src/api/restApiClient.ts`、`web/src/pages/DashboardPage.tsx` 与 ErrorBlock，继续使用原汇总 provider、DTO 及各自独立 GET。汇总来源和可信条件取 [PRODUCT](../../../core/PRODUCT.md#dashboard-persisted-snapshot-readiness) 与 [PM09 原接口](../../PM09/workers/dashboard-summary-read-contract-625.md)。

版本与证明见 [原 REST 接入 #630](https://github.com/wcyws/xui/pull/630) 和 [本轮展示 #2394](dashboard-command-display-2394.md)。
