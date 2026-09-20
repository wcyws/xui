# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-19 用户手动指定新 Supervisor；本轮协调 [#1325](https://github.com/wcyws/xui/issues/1325)。已完成唯一启动链和相关产品/架构阅读，fresh 核验接管基线 main=origin/main=`398d2c75`、tracked clean、capi 自有环境、Astra/medium、完全访问/never。前任最新 turn 正常完成且无待返回 PM，接管确认后已归档；保全资源继续保留。

上轮 #1317/#1318、PM17 校验服务 #1320、HTTP #1322 与 PM00 生产装配 #1324 均已合并收口，校验完整证据和边界见 STATUS。旧暂停只约束前任，本轮继续产品主线；不重复 GET/PATCH/validate/compile，不恢复已交付角色，不自动创建另一 Supervisor。

[Reviewer 依赖结论](https://github.com/wcyws/xui/issues/1325#issuecomment-5740303066)已收口。C10-F06/#1328同次整体返回与C01-F23/#1329不可变版本持久化均已合并，分别17项/26项PM独立验收通过且merge产品树一致。9月20日用户“继续”恢复的是原F23 PM，未创建替代角色。旧#209保全关闭，原branch/ref/后续stack保持；F06摘要的F23/F08阶段歧义由全局#1326同步。下一候选仅C10-F08，不重复已有功能或先开完整Push。

本 Supervisor因上下文累积已停止新增调度；当前PM已返回最终包并自然完成归档，干净目录已回收，无待返回任务。全局文档沿[#1326](https://github.com/wcyws/xui/pull/1326)交付并提供手动接续材料，终态见[#1325](https://github.com/wcyws/xui/issues/1325)，不自动创建继任；下一轮fresh恢复产品主线，不沿用此轮停止要求。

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
