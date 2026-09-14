# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前工作

第二轮文档修复已启动，按[#1303](https://github.com/wcyws/xui/issues/1303)处理已确认遗漏，PM05/PM17已派，Reviewer并行处理不重叠的跨域规则；后续PM00及其余领域按实际发现分批推进。Supervisor在共享 `/work/xui` 接续唯一PR #1304，不另建全局任务。上轮#1300/#1301/#1302仅证明其实际范围交付，不能作为全仓内容清理完成的依据。每项发现须有修订和复核，未读范围与未处理项明确记录；不开发产品。当前能力与缺口仍读[STATUS](../core/STATUS.md)。

## 执行要点

- 删除已失效、错误和重复内容；保留用户原文、有效合同与必要证据，同步修复引用，不用标签或搬运旧快照代替清理。
- 本地main收口后与origin/main一致，不再冻结旧checkout；仍明确保全的其他worktree/ref/证据包不动。
- 只管理PM/Reviewer，不接管Worker或产品验收。完成普通技术/文档选择，只有关键产品行为、范围冲突或未授权业务删除才询问用户。
- 按最新turn与最终证据判断任务状态；等待中的任务占原槽，不把idle/timeout当失败，也不据此重复创建。
- 自然调度/等待/收口时核对Zcode公开状态和PM具体回执，不声称后台实时唤醒。
- 察觉上下文开始影响理解时停止新增工作，让已派Role自然返回后持久化交接；不把旧轮停止要求套到新授权。
