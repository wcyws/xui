# PM16 — Web Application & Operations UI

- 范围：16 Functions / 38 Points；tracking [#5](https://github.com/wcyws/xui/issues/5)；Wave 1 建壳，后续按真实 API 分阶段实现。
- 负责：`web/` SPA、API client 和各功能页面。
- 不负责：后端业务规则、Xray JSON 拼装、用 mock 冒充 production 状态。

## Current

- Active task/Worker：C29-F02 `NodesPage()` persisted-node-list production consumer；正式 task/session `01a05501-f455-7113-875b-32dc9d6dbb2e`（host `remote-ssh-codex-managed:wcyws`，`gpt-5.6-luna` / `max`，Ready for PM review）；Issue [#1008](https://github.com/wcyws/xui/issues/1008)，branch `pm16/c29-f02-nodes-page`，task [`workers/c29-f02-nodes-page.md`](workers/c29-f02-nodes-page.md)。
- production `ApiProvider` 默认使用同源 REST；Dashboard 只消费真实 summary readiness/provenance/freshness。其他尚无 provider 的方法明确返回 unavailable；mock 仅可显式注入 dev/test/demo。
- production build 将 `web/dist` 编译期嵌入 `xpanel-controller`，运行时不读取外置 dist。部署页当前只读展示真实 task history，不提供 mutation control。
- 节点卡、总体流量、最近任务及其他操作页面等待各自真实 API；C29-F10 只完成只读 task-history 子集。没有真实合同前不恢复 production mock，也不静态指定下一 Function。

完成的 Session、SHA、测试矩阵、依赖审计和分支回收只查 Worker、Git 与 GitHub；它们不进入 PM current。
