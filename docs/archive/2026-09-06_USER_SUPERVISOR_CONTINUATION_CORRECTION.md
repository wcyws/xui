# 2026-09-06 用户对 Supervisor 连续执行与换届的再次纠正

## 原始表达

> 你的文档没告诉你什么时候该停什么时候不该停?

> 你怎么又停了?  交不交接?

> 怎么又停了? 我白说那么多?

## 当轮语境

Supervisor 已完成接管、Reviewer/PM 调度和 C25-F01 收口，但两次在阶段汇报后结束当前执行，没有继续按
`routes/SUPERVISOR.md` 的停点规则监控下一 Role 生命周期。用户指出这不是允许停点，并要求发生职责漂移后
执行正式换届。

继任 Supervisor 随后再次在回答 Zcode 状态查询后结束当前执行，用户再次指出同一连续执行漂移；因此本次
按现行规则立即冻结新增调度，允许既有 PM 链自然返回，完成持久化后再次正式换届。

## 当前有效含义

- 接管确认、状态查询、Reviewer/PM/Function 收口和创建下一 Role 都不是停点；没有 current 明确停因时，
  Supervisor 必须继续 bounded wait、核验和调度，不等待用户再次提醒。
- 用户指出一次职责或连续执行漂移即触发正式换届：冻结新调度，让已分配 Role 自然返回，持久化 fresh
  状态后创建继任 Supervisor。
- 本轮已分配 Reviewer 返回后冻结 PM 派发；其 PM14/C27-F01 建议只作继任者 fresh 核验对象，不是跨换届
  自动授权。

现行规则仍以 `USER_REQUIREMENTS.md`、`DELIVERY.md`、`routes/SUPERVISOR.md` 和 fresh 事实为准。
