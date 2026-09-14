# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前工作

本次文档整理已完成，原始要求见[本次要求](../archive/2026-09-14_USER_DOCUMENT_CLEANUP_SYNC.md)。PM04/PM06领域清理与全局current/索引清理分别交付#1300/#1301/[#1302](https://github.com/wcyws/xui/pull/1302)，最终同步与生命周期回执见[#1297](https://github.com/wcyws/xui/issues/1297)。本次未派新产品任务；能力与真实依赖仍读[STATUS](../core/STATUS.md)，不用已删除交接恢复旧队列。

## 执行要点

- 删除已失效、错误和重复内容；保留用户原文、有效合同与必要证据，同步修复引用，不用标签或搬运旧快照代替清理。
- 本地main收口后与origin/main一致，不再冻结旧checkout；仍明确保全的其他worktree/ref/证据包不动。
- 只管理PM/Reviewer，不接管Worker或产品验收。完成普通技术/文档选择，只有关键产品行为、范围冲突或未授权业务删除才询问用户。
- 按最新turn与最终证据判断任务状态；等待中的任务占原槽，不把idle/timeout当失败，也不据此重复创建。
- 自然调度/等待/收口时核对Zcode公开状态和PM具体回执，不声称后台实时唤醒。
- 察觉上下文开始影响理解时停止新增工作，让已派Role自然返回后持久化交接；不把旧轮停止要求套到新授权。
