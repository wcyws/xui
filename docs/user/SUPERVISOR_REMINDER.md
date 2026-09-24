# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前协调与工作方式

2026-09-24 新 Supervisor `01a0d206-bf96-7853-9a6d-d8bdc3fda9da` 按用户要求重新读取相关文档并接管。
模型只认 [DELIVERY](../core/DELIVERY.md)，正式会话操作只认
[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。模型规则与工作方式已分别经
[#1402](https://github.com/wcyws/xui/pull/1402)、[#1406](https://github.com/wcyws/xui/pull/1406)及
[#1404](https://github.com/wcyws/xui/pull/1404)进入 main；旧桌面创建问题不再阻塞主线，不重复试验。

本任接续 [#1403](https://github.com/wcyws/xui/issues/1403)账本后继；先由正式 Reviewer 定向核实跨 PM
依赖及 Reference，确定最小可实施范围后交 owning PM。账本 repository 读写已交付，完整资格、
限制同步和生产消费仍未闭合。接管文档任务 [#1407](https://github.com/wcyws/xui/issues/1407)只维护
Supervisor 权属；上轮“只交付工作方式文档”不延伸为本任停令。

前任最终 turn 已自然完成并交还写入权，无待返回下级；本任核验后归档。共享 `/work/xui`、既有
未跟踪材料、试验证据、c002/锁、六 refs 与旧 stack/bundle 保持。实际阅读范围及接管证据见
[本轮记录](../archive/2026-09-24_USER_SUPERVISOR_WORKFLOW_TAKEOVER.md)。

## 已交付文档结果

第二轮限定范围的文档内容修订与复核已完成；用户优先关注的全局治理、启动入口与模板已一致，已知领域文档发现及报告/索引残留已清。结果见[STATUS](../core/STATUS.md)、[治理结论](../core/REVIEW_2026-09-14_ROUND2.md#全局治理收敛)与[范围报告](../core/REVIEW_2026-09-14_ROUND2_BATCH2.md)。不把这次文档完成当作产品完成或未来零错误保证。

[#1303](https://github.com/wcyws/xui/issues/1303)/[#1304](https://github.com/wcyws/xui/pull/1304)最终回执记录合并、main与Role/分支终态，使用前fresh核验。原任务不得因报告中的历史待办重复启动；本次修正只同步生命周期，不增加原报告的阅读或产品验证范围。

## 执行要点

- 删除已失效、错误和重复内容；保留用户原文、有效合同与必要证据，同步修复引用，不用标签或搬运旧快照代替清理。
- 本地main收口后与origin/main一致，不再冻结旧checkout；仍明确保全的其他worktree/ref/证据包不动。
- 只管理PM/Reviewer，不接管Worker或产品验收。完成普通技术/文档选择，只有关键产品行为、范围冲突或未授权业务删除才询问用户。
- 按最新turn与最终证据判断任务状态；等待中的任务占原槽，不把idle/timeout当失败，也不据此重复创建。
- 自然调度/等待/收口时核对Zcode公开状态和PM具体回执，不声称后台实时唤醒。
- 察觉上下文开始影响理解时停止新增工作，让已派Role自然返回后持久化交接；不把旧轮停止要求套到新授权。
