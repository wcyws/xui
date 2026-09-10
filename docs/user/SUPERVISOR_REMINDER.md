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
  收敛的问题先交给用户设计。fresh Reviewer 已据此唯一确定 PM16 `C29-F17 TasksPage()`：独立 `/tasks`、
  production 九字段、固定最近 20 条，不扩写 Dashboard/Deployments，不伪造 phases/logs；合同与 catalog 已由
  PR #1136 合入 `main`。
- 当前 Supervisor 已因连续工具参数漂移触发正式换届并冻结新调度；无 PM/Worker 在途。继任者 fresh 接管后
  归档前任并直接创建 PM16 推进 C29-F17，不等待用户再次发送“继续”。
- 任何接管或恢复都必须 fresh 查询 Session、`main/origin/main`、GitHub、catalog、实际代码和 Zcode 公共接口，不能从
  本页直接派发旧建议。
- Zcode 已启用但不阻塞 Codex：每次自然调度和 Function 收口都按
  [`ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md) 核验 PM 回执与 fresh 公开状态，并向用户报告
  发布结果或未发布短原因，不能只转述结论。
- 交接时先整理 current/fresh 事实并创建继任者；创建成功后前任立即停止新增调度和继续执行、保持可见；
  继任者 fresh 接管后直接归档前任。
- 接管、阶段汇报和单项收口都不是停点。只有必须由用户裁决、阻断全部安全推进且 Role 无法恢复的故障、同用户 token 等待、用户明确暂停或正式换届冻结才允许全局暂停；局部 blocker 只冻结冲突链。完整判断见 [`routes/SUPERVISOR.md`](../routes/SUPERVISOR.md#一眼判断)。
