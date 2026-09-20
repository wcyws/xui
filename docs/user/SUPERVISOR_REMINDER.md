# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-20 用户要求“自动交接吧”，本轮协调 [#1330](https://github.com/wcyws/xui/issues/1330)。新 Supervisor 在实际 assigned cwd 完成唯一启动链与fresh核验：Astra/medium、完全访问/never、自有环境及GitHub认证；接管基线HEAD=main=origin/main=`ee08b0f3`、工作树干净。前任最新turn自然completed/error=null且无活动工作，接管确认后已归档；[原文及事实](../archive/2026-09-20_USER_SUPERVISOR_AUTO_TAKEOVER.md)。旧手动接续/停止调度状态已被本次授权替代，不自动创建第三个Supervisor。

F06/#1328、F23/#1329与前轮全局#1326均已合并；本轮正式PM17沿#1332交付C10-F08，产品[#1333](https://github.com/wcyws/xui/pull/1333)已合并`51f8da4e`。8项PM独立定向测试通过、验收与merge产品树一致；PM/Worker均自然完成后归档，本项分支和干净目录已回收，终态见#1330/#1253。服务生成ID并保存同次整体，不代表节点applied；[Reviewer结论](https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629)已收口，现接续正式PM06 C17-F09纯Bundle组装；完整策略来源和消费仍缺，不能宣称PrepareDeployment完成，不恢复完成角色或先开完整Push。

c002曾在前任最终核验时发现目录缺失，已从校验归档恢复；本轮目录/锁/HEAD及tracked clean已核对。六个preservation refs、旧分支与stack证据包继续保留，禁止广泛prune；不声称目录始终存在。

本Supervisor因多轮状态开始混合已停止新增调度；仅等待已派PM06完成#1334/#1335并返回最终包，再fresh收口与提供完整手动接续材料。不催促或中断PM/Worker；这是本轮上下文保护，不是用户永久停止主线要求。本次明确禁止自动创建第三个Supervisor，后继需由用户指定。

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
