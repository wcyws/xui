# PM16 — Web Application & Operations UI

- 范围：16 Functions / 38 Points；tracking [#5](https://github.com/wcyws/xui/issues/5)；Wave 1 建壳，后续按真实 API 分阶段实现。
- 负责：`web/` SPA、API client 和各功能页面。
- 不负责：后端业务规则、Xray JSON 拼装、用 mock 冒充 production 状态。

## Current

- Active task：[C29-F17 `TasksPage()` #1138](https://github.com/wcyws/xui/issues/1138)；基线
  `475b92ab462b30a25b079b42bd1d51684dbec574` (`origin/main`)；唯一正式 Worker
  `01a08bd3-b274-7322-97fc-dd7ee28f3be8` (`gpt-5.6-luna/max`) 已通过 fresh gate，在独立 worktree
  `/root/.codex/worktrees/224c/xui` 实现唯一分支 `pm16/c29-f17-tasks-page`。
- 实现边界：仅在 `web/` 既有 app/router/API/types/tasks 页面与最小样式、测试、package seam 内实现独立
  `/tasks` production consumer，并维护本 README 与唯一 Worker task 文件；不修改 backend、C02-F76、
  Dashboard 或 Deployments 产品语义。
- 依赖与下一步：消费 PM00 `C02-F76 HandleListTasks` 的固定
  `GET /api/v1/tasks?limit=20` 九字段 wire；创建并核验唯一 C29-F17 Worker，随后由 PM16 验收、合并和收口。
- 已完成：C29-F02 `NodesPage()` persisted-node-list production consumer 已由 [PR #1009](https://github.com/wcyws/xui/pull/1009) 交付；C29-F13 由 [PR #1095](https://github.com/wcyws/xui/pull/1095) 交付 production `SystemPage` 的 persisted Node 显式选择与 available-kernel 只读展示，含只读 Refresh、loading/empty/error 状态；使用同源 REST，无 mock fallback 或操作按钮。
- production `ApiProvider` 默认使用同源 REST；Dashboard 只消费真实 summary readiness/provenance/freshness。其他尚无 provider 的方法明确返回 unavailable；mock 仅可显式注入 dev/test/demo。
- production build 将 `web/dist` 编译期嵌入 `xpanel-controller`，运行时不读取外置 dist。部署页当前只读展示真实 task history，不提供 mutation control。
- 节点卡、总体流量及其他操作页面等待各自真实 API；C29-F10 只完成 Deployments 只读 task-history 子集，
  C29-F17 当前实现通用独立 Tasks 页面。没有真实合同前不恢复 production mock，也不静态指定后续 Function。

完成的 Session、SHA、测试矩阵、依赖审计和分支回收只查 Worker、Git 与 GitHub；它们不进入 PM current。
