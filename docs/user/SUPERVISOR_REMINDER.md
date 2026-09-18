# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-18 新 Supervisor 已按唯一入口读取相关 current、治理报告和前任最终回执，fresh 核对 #1304 已合并、#1303 已关闭、共享 main 与 origin/main 一致。前任已正常完成并归档，没有待返回的已指派 PM；保全资源继续保留。本次 [#1315](https://github.com/wcyws/xui/issues/1315)修正全局报告残留的“待合并/待补索引”，同步原话、要求、提醒与状态。产品后继范围已向用户澄清，尚未派遣新的产品任务。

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
