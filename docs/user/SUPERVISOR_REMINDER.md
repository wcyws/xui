# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前工作

第二轮总任务[#1303](https://github.com/wcyws/xui/issues/1303)/唯一草稿PR[#1304](https://github.com/wcyws/xui/pull/1304)仍未完成。前任保全的Reviewer/PM00已复用原任务交付#1313/#1314；PM06/PM07/PM04/PM13补漏均复用原PM，PM09已完成本领域修订。后续补漏统一在原总分支集成，尚未merge总PR。原Reviewer已完成最后40份PM08/10/16，既定113份清单无未读；PM02指定领域待办已修，另两项共享catalog交Reviewer；PM03及新发现PM08/10/16领域待办仍须owner串行修正。按用户最新关注点，当前优先复核全局组织/框架/Role/用户要求/文档规则一致性，再继续领域修订。详见[STATUS](../core/STATUS.md)与[续批范围报告](../core/REVIEW_2026-09-14_ROUND2_BATCH2.md)。继任继续原链，不恢复已完成产品任务；Supervisor可在共享 `/work/xui` 工作。

## 执行要点

- 删除已失效、错误和重复内容；保留用户原文、有效合同与必要证据，同步修复引用，不用标签或搬运旧快照代替清理。
- 本地main收口后与origin/main一致，不再冻结旧checkout；仍明确保全的其他worktree/ref/证据包不动。
- 只管理PM/Reviewer，不接管Worker或产品验收。完成普通技术/文档选择，只有关键产品行为、范围冲突或未授权业务删除才询问用户。
- 按最新turn与最终证据判断任务状态；等待中的任务占原槽，不把idle/timeout当失败，也不据此重复创建。
- 自然调度/等待/收口时核对Zcode公开状态和PM具体回执，不声称后台实时唤醒。
- 察觉上下文开始影响理解时停止新增工作，让已派Role自然返回后持久化交接；不把旧轮停止要求套到新授权。
