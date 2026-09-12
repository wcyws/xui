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
- PM00 `C06-F08 RetryTask(taskID)` 已由 PR #1165 合入并完整收口：从 failed Task 的原始
  `kind/node_id/payload` 创建新 queued Task，旧 Task 不变，不自动执行、不增加 wire 字段；Issue、PM00、
  Worker、branch 和 Worker worktree 均已收口。当前 Supervisor 在完整 Reviewer/PM 生命周期后主动换届；
  继任者 fresh 接管并归档前任后，再创建唯一全局 Reviewer。C07-F03 catalog、PM05/PM13 current 与 NodeIR
  注释漂移仍由 owning Role 单独收敛，不继承为下一 Worker 的附带任务。
- 独立 worktree 约束项目工作；`/etc/conf/codex/skills/**` 等机器级公共工具可正常只读使用，不得把路径
  隔离扩大成工具禁用。其他 Role worktree、未提交 diff 和个人认证/token/memory 仍不可读取。
- 用户已裁决没有配置节点或没有可信 Snapshot 必须为 `unavailable`，并要求普通事实语义先查 Xboard、
  1Panel 等成熟 Reference 后自行收敛，不把可验证的小事交给用户。persisted repository、C28-F01 reader
  与 production Snapshot migration/composition 均已完成；Task/C06-F09 未接回 summary。
- 任何接管或恢复都必须 fresh 查询 Session、`main/origin/main`、GitHub、catalog、实际代码和 Zcode 公共接口，不能从
  本页直接派发旧建议。
- Zcode 已启用但不阻塞 Codex：每次自然调度和 Function 收口都按
  [`ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md) 核验 PM 回执与 fresh 公开状态，并向用户报告
  发布结果或未发布短原因，不能只转述结论。
- 交接时先整理 current/fresh 事实并创建继任者；创建成功后前任立即停止新增调度和继续执行、保持可见；
  继任者 fresh 接管后直接归档前任。
- 接管、阶段汇报和单项收口都不是停点。只有必须由用户裁决、阻断全部安全推进且 Role 无法恢复的故障、同用户 token 等待、用户明确暂停或正式换届冻结才允许全局暂停；局部 blocker 只冻结冲突链。完整判断见 [`routes/SUPERVISOR.md`](../routes/SUPERVISOR.md#一眼判断)。
