# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-22 本任 `01a0c1d7-92f4-7252-aaf5-bc37dbb27343` 已完成本轮接管及PM10账本读侧交付。实际 `/work/xui`、Astra/medium、完全访问、自有环境与fetch均已核；前任自然归档，共享根保留。全局链 [#1397](https://github.com/wcyws/xui/issues/1397)/[#1398](https://github.com/wcyws/xui/pull/1398)，[完整委派、用户手动收尾原文及证据](../archive/2026-09-21_USER_LEDGER_CONTINUATION.md)。

目录整理沿前任[#1393](https://github.com/wcyws/xui/issues/1393#issuecomment-5754695475)完成，本任未重复搬迁。镜像与固定工具留项目内；其他项目及指定c002/锁/六refs/旧stack/bundle保持。

PM10 [#1400](https://github.com/wcyws/xui/pull/1400)已合并，#1399关闭：读取中心历史/B周期及各节点已入账水位，缺usage与零水位如实区分。[独立验收](https://github.com/wcyws/xui/pull/1400#issuecomment-5770360685)2 PASS/0 SKIP/0.161s，[最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5770381584)完整。只交repository子片，不计完整F05/3点；F12资格/绑定provider/节点持久限制执行回报、生产Agent与SSH/polling/store、PM07 applied仍独立。

额度中断后沿原PM/Worker恢复，一次最小返修修正读写标识不一致，无替代Role。原Worker由PM自然归档并回收8044/产品分支；PM latest自然completed/error=null后由Supervisor原生归档回核、clean cd2a定向回收。Reviewer自然归档及1196回收已完成，无活动下级、待返回或返修。

文档即时取得闭环：owner c9bea277→PM7349c810→Worker5c287a6e六blob一致，PM与Supervisor各自核验；最终领域文档亦在merge前取得。后续全局终态仅本任整理，相关Role已结束。用户明确本轮结束后手动交接，现不再调度、不自动创建继任，保留本任务可见，提供完整提示由用户开启下一轮。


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
