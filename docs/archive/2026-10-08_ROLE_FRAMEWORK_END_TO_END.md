# Role全生命周期审核与preserve删除

用户授权的独立维护任务[#1937](https://github.com/wcyws/xui/issues/1937)，基线`f6e8a173`。本页保存原文、需求沿革与核验结论；执行只取[DELIVERY](../core/DELIVERY.md)、[WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)、[GITHUB](../core/GITHUB.md)，不建立第二套启动或审核流程。

## 本轮用户原文

> 那就删掉preserve, 因为用不着.  同时请你从头到尾审核一下role框架, 包括mailbox等(工具, 但是隶属于role框架), 整套流程细节优化是否到位了? 一定要深入仔细核验, 可以用agent审核. 我不想每次改来改去, 发现一个问题补一个, 这样很不好

> 你可以查我所有历史的要求, 从而了解我到底需要什么. 不要跑偏

该授权取代此前“保留工具，暂不推广”：删除`preserve`、`verify-preservation`及专属实现/测试/操作说明，不删除既有资源包、工作树、保全ref或完整保全责任。前任引入工具的讨论及当时取舍仍见[原记录](2026-10-08_ROLE_MECHANICAL_SIMPLIFICATION.md)。

## 需求沿革与本轮判断依据

| 原始要求及后续裁决 | 核验重点 |
|---|---|
| [自主交接与防漂移](2026-08-24_USER_DIALOGUE_SUPERVISOR_SELF_HANDOFF_AND_DRIFT.md)、[新任归档旧任](2026-08-26_USER_DIALOGUE_SUPERVISOR_HANDOFF_ARCHIVE_OWNER.md) | 自主准确交接，不扩大为额外管理项目；新任核前任结束后接管归档 |
| [首版mailbox及纳入XUI](2026-09-24_USER_ROLE_MAILBOX.md) | 小工具承担机械通信，稳定原会话、直属管理、摘要/回执、持久待办；不替业务判断、不另建任务平台 |
| [功能优先与职责持续生效](2026-09-27_USER_FUNCTION_FIRST.md) | 以当前目标、完整合同和实际调用链判断；保留独立验收，避免无需求兜底/验证扩张 |
| [框架职责、模型及空闲纠偏](2026-10-02_USER_ROLE_FRAMEWORK.md)、[运行效率](2026-10-03_ROLE_EFFICIENCY.md) | 模型按难度在授权范围选，正常空闲自然结束；比较/已验成果按版本复用，不反复广播或重做 |
| [重要事件推送](2026-10-03_USER_ROLE_EVENT_PUSH.md) | 重要事件持久后唤醒直属上级；普通状态和ack静默；同一提醒合并、原请求去重、暂停保护 |
| [三种账号情形](2026-10-04_USER_ACCOUNT_MIGRATION.md) | 原对话继续、默认整条活动链迁移、明确旧Role一轮收尾分别处理；原身份/成果/暂停及真实终态保持 |
| [交接多轮纠偏](2026-10-04_INDEPENDENT_HANDOFF_MODEL_AUDIT.md) | 取消压缩次数硬限制和Reviewer续任分支；紧密目标预设自然界，周期内本人短查；先安全交回，不新增工具子链硬锁 |
| [启动按需读取](2026-10-05_ROLE_STARTUP_READING.md) | 按动作取完整适用合同，复用未变版本，精简不能丢失必要约束 |
| [继任准备turn纠偏](2026-10-08_USER_HANDOFF_CORRECTION.md)、[收尾等待](2026-10-08_ROLE_CLOSEOUT_SIMPLIFICATION.md) | 继任可首turn完成；必须落实唯一接续输入；最终收尾允许一次短等，超时沿原事项接续 |
| [本轮前续优化](2026-10-08_ROLE_MECHANICAL_SIMPLIFICATION.md)及上方最新删除授权 | 降低实际协作成本；保留有收益的机械收口，移除不需要的保全工具，不把功能数量当优化 |

审阅以这些来源的最新有效含义及当前规范为准；过去的审批、暂停、手动交接或观察范围只约束相应任务，不能泛化成今日全链停令。覆盖与实际修改/验证结果落本Issue；未核实的候选不写成缺陷或已完成修复。
