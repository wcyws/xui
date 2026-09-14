# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前工作

第二轮总任务[#1303](https://github.com/wcyws/xui/issues/1303)/唯一草稿PR[#1304](https://github.com/wcyws/xui/pull/1304)未完成。PM05/PM17/PM01已合并、最终返回并归档；Reviewer #1307已在原任务恢复并交付#1313，归档回收；PM00 #1310亦已恢复交付#1314并归档回收。PM06/PM07补漏已提交本PR，PM00三项catalog与Xboard报告已修；继续PM09等领域剩余和未读内容；优先复用适用原Role，后续文档集成在原总PR进行。继任已fresh接管并归档前任，按用户最新授权逐个恢复原链并核对实际工作质量，不重复创建；临时串行要求见本轮原文。剩余PM06/07/09及其他领域按实际范围推进，见[STATUS](../core/STATUS.md)。Supervisor可直接在共享 `/work/xui` 接续原文档分支，不需独立worktree。

## 执行要点

- 删除已失效、错误和重复内容；保留用户原文、有效合同与必要证据，同步修复引用，不用标签或搬运旧快照代替清理。
- 本地main收口后与origin/main一致，不再冻结旧checkout；仍明确保全的其他worktree/ref/证据包不动。
- 只管理PM/Reviewer，不接管Worker或产品验收。完成普通技术/文档选择，只有关键产品行为、范围冲突或未授权业务删除才询问用户。
- 按最新turn与最终证据判断任务状态；等待中的任务占原槽，不把idle/timeout当失败，也不据此重复创建。
- 自然调度/等待/收口时核对Zcode公开状态和PM具体回执，不声称后台实时唤醒。
- 察觉上下文开始影响理解时停止新增工作，让已派Role自然返回后持久化交接；不把旧轮停止要求套到新授权。
