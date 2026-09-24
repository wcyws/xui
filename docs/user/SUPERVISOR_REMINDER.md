# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-24 本任 `01a0d130-2963-7610-a746-499389b1ba29` 已从实际 `/work/xui` 完成唯一启动链与[前轮完整交接记录](../archive/2026-09-21_USER_LEDGER_CONTINUATION.md)读取，fresh核对[#1397最终包](https://github.com/wcyws/xui/issues/1397#issuecomment-5770412404)。实际Astra/high、完全访问/never、自有环境和fetch均已核；接管基线main/origin/main为0f67f4f1且干净。

前任最新turn自然completed/error=null、无待返回工作，已处于归档状态；原Reviewer/PM也已归档，无活动下级，不重复恢复或归档。共享`/work/xui`永不回收；c002/锁、六refs、旧stack/bundle继续保全。目录整理和账本读写子片均已合并，不重做。

模型规则优先项[#1401](https://github.com/wcyws/xui/issues/1401)/[#1402](https://github.com/wcyws/xui/pull/1402)已完成合并：Supervisor Astra/high、Worker Sol/high、Reviewer/PM及其余获准Codex辅助角色Sol/max，12份Worker入口及PM模板同步，21份文档进入main。唯一矩阵见[DELIVERY](../core/DELIVERY.md#role-模型与-session-生命周期)，[本轮原文/验证](../archive/2026-09-24_USER_ROLE_MODELS_TAKEOVER.md)保留。之后按授权继续[#1403](https://github.com/wcyws/xui/issues/1403)账本读写后的最小跨域依赖判断，旧轮手动收尾不构成本轮停令。


原Reviewer工作树创建及用户重启后的一次授权重试均报`Codex app-server is not available`；第二请求`client-new-thread:d2d81c4e-f804-4460-9dc5-3e7f3cd321d8`也按用户确认记失败，不记Active或正常排队。远端只读WebSocket握手/initialize/thread-read成功；fresh `codex app-server daemon version`确认running、CLI和app-server均0.156.1。官方0.156.1补丁主要新增模型，0.156.0涉及daemon/worktree调整，现有启动接口仍受支持；尚无证据确认本次是版本回归。待桌面版本与失败时连接日志定位客户端主机绑定/连接状态，不重复创建。完整原文和调查证据见[本轮记录](../archive/2026-09-24_USER_ROLE_MODELS_TAKEOVER.md#cli-01561兼容性调查)，[#1403](https://github.com/wcyws/xui/issues/1403)/Draft[#1404](https://github.com/wcyws/xui/pull/1404)未收口。模型优先项已完成，产品后继尚未启动。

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
