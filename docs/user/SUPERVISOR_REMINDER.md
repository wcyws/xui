# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-20 用户要求“自动交接吧”，本轮协调 [#1330](https://github.com/wcyws/xui/issues/1330)。新 Supervisor 在实际 assigned cwd 完成唯一启动链与fresh核验：Astra/medium、完全访问/never、自有环境及GitHub认证；接管基线HEAD=main=origin/main=`ee08b0f3`、工作树干净。前任最新turn自然completed/error=null且无活动工作，接管确认后已归档；[原文及事实](../archive/2026-09-20_USER_SUPERVISOR_AUTO_TAKEOVER.md)。最新默认方式已由用户纠正：除非明确说“手动交接”，一律自动交接。

F06/#1328、F23/#1329与前轮全局#1326均已合并；本轮PM17 C10-F08 [#1333](https://github.com/wcyws/xui/pull/1333)合并`51f8da4e`，8项PM独立定向测试通过。按[Reviewer结论](https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629)再交付PM06 C17-F09 [#1335](https://github.com/wcyws/xui/pull/1335)，合并`d36caf8e`，4项测试与3个错误子例通过。两项验收与merge产品树已核一致；具体边界与证据见STATUS及领域tracking。

本轮PM/Worker/Reviewer均已最终返回、自然完成后归档，相关干净目录和唯一任务分支已回收，无待返回任务。因上下文混合多轮状态，本Supervisor已停止新调度，产品轮文档已沿[#1331](https://github.com/wcyws/xui/pull/1331)收口、[#1330](https://github.com/wcyws/xui/issues/1330)留最终回执。用户最新要求一律自动交接（明确手动除外），本次沿[#1336](https://github.com/wcyws/xui/issues/1336)同步规则并自动启动继任，不让用户复制提示词。新Supervisor实际启动后旧任务结束，继任fresh确认后归档；继续产品主线。

下一轮fresh选择PM10独立A/B策略及资格来源的最小必要前置；四字段collection policy不是完整资格，纯Bundle成功不代表PrepareDeployment/Push/Apply。Reviewer评论列出精确owner/Function与文档待修位置，不重复已交付能力或恢复旧角色。

c002曾在前任最终核验时发现目录缺失，已从校验归档恢复；本轮目录/锁/HEAD及tracked clean已核对。六个preservation refs、旧分支与stack证据包继续保留，禁止广泛prune；不声称目录始终存在。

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
