# Supervisor 当前提醒

完成 [`docs/README.md`](../README.md) 的唯一启动链后使用本页。这里仅保留 Supervisor 最容易遗漏的当前
消费点，不复制产品合同、交接流程、Function 流水或 Git/GitHub 证据。

## 必读指针

- 用户原则与当前例外：[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)
- Supervisor 职责和换届：[`../routes/SUPERVISOR.md`](../routes/SUPERVISOR.md)
- Role 生命周期与文档责任：[`../core/DELIVERY.md`](../core/DELIVERY.md)
- 当前阶段、活动 Role、阻塞和下一步：[`../core/STATUS.md`](../core/STATUS.md)
- 产品合同与未决项：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- GitHub 生命周期：[`../core/GITHUB.md`](../core/GITHUB.md)

## 当前消费点

- 用户明确纠正：遇到产品合同缺口应先使用 1Panel、Xboard 等已登记 Reference 调查，不得把可以从成熟项目
  收敛的问题先交给用户设计。该流程确定的 PM16 `C29-F17 TasksPage()` 已由 PR #1140 合入 `main`：独立
  `/tasks` 固定消费 `GET /api/v1/tasks?limit=20` 的 production 九字段，不扩写 Dashboard/Deployments，不
  伪造 phases/logs、百分比或假分页；Issue #1138、Worker、branch 和 worktree 已收口。
- 当前无 Active PM/Worker。唯一 Reviewer `01a08c10-a2e9-7332-9ef1-3b969f0d6bf0` 正从 fresh
  `origin/main`、Role/GitHub/branch/code/catalog/Zcode 做全局比较与排重，只返回一个 dependency-closed
  real-value leaf 或精确 stop reason，不能从旧候选、旧计数或已完成 C29-F17 继续推断。
- Supervisor `01a08bf6-1d04-74c1-8043-5788ff6a6c15` 已完成 C29-F17 收口与 Reviewer 启动，但随后一次
  `wait_threads` 编排调用出现明确参数/脚本语法漂移；已冻结新增调度并触发正式换届。继任 Supervisor fresh
  接管后直接归档本 Supervisor，继续 bounded wait 现有 Reviewer，不重建、不打断或改派 Reviewer。
- 任何接管或恢复都必须 fresh 查询 Session、`main/origin/main`、GitHub、catalog、实际代码和 Zcode 公共接口，不能从
  本页直接派发旧建议。
- Zcode 已启用但不阻塞 Codex：每次自然调度和 Function 收口都按
  [`ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md) 核验 PM 回执与 fresh 公开状态，并向用户报告
  发布结果或未发布短原因，不能只转述结论。
- 交接时先整理 current/fresh 事实并创建继任者；创建成功后前任立即停止新增调度和继续执行、保持可见；
  继任者 fresh 接管后直接归档前任。
- 接管、阶段汇报和单项收口都不是停点。只有必须由用户裁决、阻断全部安全推进且 Role 无法恢复的故障、同用户 token 等待、用户明确暂停或正式换届冻结才允许全局暂停；局部 blocker 只冻结冲突链。完整判断见 [`routes/SUPERVISOR.md`](../routes/SUPERVISOR.md#一眼判断)。
