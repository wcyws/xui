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

- 用户再次指出 Supervisor 总在汇报后自动停顿，已触发正式换届。继任者接管后必须把阶段汇报与结束当前
  turn 区分开：只要仍有已派 Role 或可安全推进的下一动作，就继续 bounded wait/调度，绝不等待用户再说
  “继续”。当前 Reviewer 已返回精确 STOP：Task-list Web adoption 缺新的 active Function ownership、唯一
  首个页面和九字段 wire 显示合同；见 STATUS 当前工作锁。
- 任何接管或恢复都必须 fresh 查询 Session、`main/origin/main`、GitHub、catalog、实际代码和 Zcode 公共接口，不能从
  本页直接派发旧建议。
- Zcode 已启用但不阻塞 Codex：每次自然调度和 Function 收口都按
  [`ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md) 核验 PM 回执与 fresh 公开状态，并向用户报告
  发布结果或未发布短原因，不能只转述结论。
- 交接时先整理 current/fresh 事实并创建继任者；创建成功后前任立即停止新增调度和继续执行、保持可见；
  继任者 fresh 接管后直接归档前任。
- 2026-09-09 隔离污染后的正式换届与 clean fresh 全局复核已完成；前任和新 Reviewer 均已归档，无 PM/Worker
  在途。全局没有可改派的其他 dependency-closed leaf；用户已冻结 C02-F11 PATCH 为 `alias`、`host`、
  `ssh_port`、`credential_id`，显式 JSON `null` 必须拒绝，字段缺失才表示不修改。命名已对照 Xray、
  sing-box 与同类面板主源，并确认代理字段不适用于节点 SSH 管理；合同见
  [`PRODUCT.md`](../core/PRODUCT.md#node-修改合同)。C02-F11 已由 PR #1132 接入 production PATCH、C03-F02、
  SQLite 与条件连接清理，Issue/PM/Worker/branch/worktree 全部收口；下一项只从 fresh main 全局比较选择。
- 接管、阶段汇报和单项收口都不是停点。只有必须由用户裁决、阻断全部安全推进且 Role 无法恢复的故障、同用户 token 等待、用户明确暂停或正式换届冻结才允许全局暂停；局部 blocker 只冻结冲突链。完整判断见 [`routes/SUPERVISOR.md`](../routes/SUPERVISOR.md#一眼判断)。
- 换届、PM09 `C28-F04 GetRecentTasks(limit)` 与 PM00 `C02-F76 HandleListTasks(w,r)` 已收口；通用
  `GET /api/v1/tasks?limit=N` 已闭合至真实 SQLite，Dashboard 可复用该接口，但 Dashboard UI 尚未实现，
  也没有 PM09 专用 endpoint。下一项只从 fresh `origin/main`、Role、GitHub、code、catalog、依赖、冲突与
  Zcode 全局比较后选择，不沿用本轮候选。C28-F01 仍缺可信 persisted Snapshot provider，不得借已交付的
  Task seam 改写 readiness-only Summary 合同。
- PM02 `C03-F02 UpdateNode(nodeID, patch)` 已按用户裁决通过 PR #1126 收口：public service seam 与真实
  SQLite persistence 已闭合，连接资料实际变化才清理旧 pooled SSH，close 失败不推翻成功保存；HTTP consumer
  C02-F11 已通过 PR #1132 接入 production HTTP，字段、显式 JSON `null`、非法值、unknown fields、持久化
  与连接清理语义均按 PRODUCT 闭合。
