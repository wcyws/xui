# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前协调与工作方式

2026-09-24 本任务 `01a0d17f-4794-7db0-8352-911e629097b3` 已完成独立会话/工作树实测，用户接受该方式并指定先同步规则。唯一文档任务 [#1405](https://github.com/wcyws/xui/issues/1405)；正式操作见 [CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)，模型矩阵已由 [#1402](https://github.com/wcyws/xui/pull/1402)交付，仍以 DELIVERY 为准。

PM→Worker→PM 的两轮执行已自然完成，两个试验会话/工作树保留作证据，不再派新试验。当前方式不依赖桌面创建工具；桌面缓存滞后时直接读 App Server。用户不要求继续定位旧客户端故障；原错误不再阻塞采用已验证路径，原文与证据见 [本轮记录](../archive/2026-09-24_USER_ROLE_WORKFLOW.md)。

既有账本后继 [#1403](https://github.com/wcyws/xui/issues/1403)/[文档 PR #1404](https://github.com/wcyws/xui/pull/1404)保留原任务归属，后继按新规则接续，精确文档取得/集成回执见 #1405；本轮只交付工作方式文档，不启动产品后继，不把试验 PM 当作产品 PM。共享 `/work/xui`、c002/锁、六 refs、旧 stack/bundle 及其他明确保全资源保持；不恢复已交付产品或已结束 Role。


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
