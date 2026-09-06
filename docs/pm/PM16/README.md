# PM16 — Web Application & Operations UI

- 范围：16 Functions / 38 Points；tracking [#5](https://github.com/wcyws/xui/issues/5)；Wave 1 建壳，后续按真实 API 分阶段实现。
- 负责：`web/` SPA、API client 和各功能页面。
- 不负责：后端业务规则、Xray JSON 拼装、用 mock 冒充 production 状态。

## Current

- Ready：C29-F13 `SystemPage(nodeID)` 可用内核只读展示，[Issue #1094](https://github.com/wcyws/xui/issues/1094)，branch `pm16/C29-F13-system-page`，task [`workers/c29-f13-system-page.md`](workers/c29-f13-system-page.md)，实现 commit `af4a0b1cfda5ef89dffcd4c10feb9bf43c46a9d9`，PR [#1095](https://github.com/wcyws/xui/pull/1095) 当前 OPEN，待 PM 合并验收。本任务只接入已交付的 persisted Node list 与 production kernel-list REST，不包含安装、升级、重启、命令执行、轮询、retry 或 mock fallback。
- 已完成：C29-F02 `NodesPage()` persisted-node-list production consumer 已由 [PR #1009](https://github.com/wcyws/xui/pull/1009) 交付；production `NodesPage` 现消费真实七字段节点列表。
- production `ApiProvider` 默认使用同源 REST；Dashboard 只消费真实 summary readiness/provenance/freshness。其他尚无 provider 的方法明确返回 unavailable；mock 仅可显式注入 dev/test/demo。
- production build 将 `web/dist` 编译期嵌入 `xpanel-controller`，运行时不读取外置 dist。部署页当前只读展示真实 task history，不提供 mutation control。
- 节点卡、总体流量、最近任务及其他操作页面等待各自真实 API；C29-F10 只完成只读 task-history 子集。没有真实合同前不恢复 production mock，也不静态指定下一 Function。

完成的 Session、SHA、测试矩阵、依赖审计和分支回收只查 Worker、Git 与 GitHub；它们不进入 PM current。
