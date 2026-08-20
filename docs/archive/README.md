# XUI 历史文档索引

`docs/archive/` 只保存已完成、被替代、失效或过时的要求、状态、裁决和快照。它不是启动入口，任何 Role
不得默认通读。只有追溯具体旧 task/commit/Issue/PR、解决 current 文档中的事实冲突、恢复残留或审计
某次裁决时，才按本索引精确读取相关文件。

## 2026-08-20 历史分层基线

- [`2026-08-20_USER_DIALOGUE_FULL_PRE_HISTORY_SPLIT.md`](2026-08-20_USER_DIALOGUE_FULL_PRE_HISTORY_SPLIT.md)：
  分层前完整用户要求与对话；仅在追溯历史用户纠正、旧 Zcode 批次或验证当前要求是否遗漏时读取。
- [`2026-08-20_SUPERVISOR_REMINDER_FULL_PRE_HISTORY_SPLIT.md`](2026-08-20_SUPERVISOR_REMINDER_FULL_PRE_HISTORY_SPLIT.md)：
  分层前完整 Supervisor 摘要；仅在追溯旧 Supervisor task、handoff freeze、旧队列或旧产品快照时读取。
- [`2026-08-20_STATUS_FULL_PRE_HISTORY_SPLIT.md`](2026-08-20_STATUS_FULL_PRE_HISTORY_SPLIT.md)：
  分层前完整状态与交付时间线；仅在追溯旧 Function、PR/Issue、验证证据、Role 生命周期或历史 blocker 时读取。
- [`2026-08-20_SUPERVISOR_BEHAVIOR_CORRECTIONS.md`](2026-08-20_SUPERVISOR_BEHAVIOR_CORRECTIONS.md)：
  关键词 `Supervisor轻量`、`原始对话索引`、`相关性归档`、`Zcode大Worker`；仅在核对这四项用户原始
  措辞或 current 摘要是否偏移时读取。
- [`2026-08-20_USER_DIALOGUE_POST_HISTORY_SPLIT.md`](2026-08-20_USER_DIALOGUE_POST_HISTORY_SPLIT.md)：
  关键词 `HTTP/HTTPS独立`、`SecretCodec密钥迁移`、`embedded SPA`、`证书未裁决`、`文档优先`、
  `文档问题反馈用户`；仅在核对这些最新裁决的原始表达或 current 摘要是否遗漏时读取。

## 旧阶段分析索引

以下文件仍在 `docs/core/` 保存，但不属于默认 current intake：

- [`../core/READINESS.md`](../core/READINESS.md)：早期 Reviewer 沙盘；仅追溯初始 readiness 裁决时读取。
- [`../core/REVIEW_2026-08-07.md`](../core/REVIEW_2026-08-07.md)：Repository Intake 与 P0 裁决；仅追溯
  初始代码/波次基线时读取。
- [`../core/REVIEW_2026-08-13_ZCODE_STACKS.md`](../core/REVIEW_2026-08-13_ZCODE_STACKS.md)：历史 Zcode
  repository stacks intake；仅核对对应旧 stack 时读取。
- [`../core/REVIEW_2026-08-13_ZCODE_SIDECAR_BACKLOG.md`](../core/REVIEW_2026-08-13_ZCODE_SIDECAR_BACKLOG.md)：
  历史 sidecar backlog/Reserve；仅追溯旧候选来源，不作为 live 队列。
- [`../core/REVIEW_2026-08-16_ZCODE_SCALE_STRATEGY.md`](../core/REVIEW_2026-08-16_ZCODE_SCALE_STRATEGY.md)：
  历史扩容/验收方案；仅处理对应协议演进或审计时读取。

## 维护规则

1. current 文件保留与当前工作直接相关或近期仍会消费的要求、事实、依赖证据、阻塞和下一步。
2. 与当前工作关联弱/无关联、被替代或短期不再消费时主动归档；不是每次状态变化都机械迁移。
3. 迁入历史时保留原文和证据，不删除用户要求、Function/接口、commit/Issue/PR、验证、阻塞或技术债。
4. 每个历史文件必须在本索引写明内容范围、对象/关键词和读取条件；禁止无索引堆放。以后工作重新相关
   时按索引精确恢复，不重新猜测。
5. Role 收口时检查相关性并整理自己的权属文档，再返回上级；不得把“持续追加、以后再整理”当成交接。
6. 历史内容需要重新生效时，先用 fresh 代码/Git/GitHub验证，再把仍有效结论提炼回 current 文件；
   不能直接复制旧“当前”快照。
7. 归档是相关性下降时的增量维护，不是每轮通读全部文档后重新分离。已有索引可直接复用；没有具体追溯
   目标时不打开历史文件，避免重复 token 消耗。
