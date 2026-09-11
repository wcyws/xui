# XUI 历史索引

Archive 不是启动必读，也不是第二套 current。只有当前摘要不足、需要核对用户原话、恢复明确残留或解决
事实冲突时，才从这里按日期、专题、Function ID 或 Issue/PR 找一份相关记录。读取后必须回到 current
canonical 和 fresh 事实。

## 用户原始表达

- 2026-08-20：文档重组、Supervisor 行为纠正。
  - [`2026-08-20_USER_DIALOGUE_DOCUMENT_REORGANIZATION.md`](2026-08-20_USER_DIALOGUE_DOCUMENT_REORGANIZATION.md)
  - [`2026-08-20_SUPERVISOR_BEHAVIOR_CORRECTIONS.md`](2026-08-20_SUPERVISOR_BEHAVIOR_CORRECTIONS.md)
  - 只有短记录不足、必须核对更早用户原话时，才查 [`历史分层前完整快照`](2026-08-20_USER_DIALOGUE_FULL_PRE_HISTORY_SPLIT.md) 或 [`分层后原始表达`](2026-08-20_USER_DIALOGUE_POST_HISTORY_SPLIT.md)；不得通读作为启动上下文。
- 2026-08-23：连续执行、正式 Role/环境、Supervisor 接管、Reference、Core/Agent 边界。
  - 使用文件名中的 `CONTINUOUS_EXECUTION`、`FRESH_SUPERVISOR`、`ROLE_ENVIRONMENT`、
    `SUPERVISOR_CONTEXT_HANDOFF`、`REFERENCE_FIRST_AGENT_CONFIG`、`CORE_REUSE_AND_ADAPTER` 定位。
- 2026-08-24：Supervisor 换届/防漂移、多用户纠正、traffic counter、Node usage mode。
  - 使用文件名中的 `SUPERVISOR`、`MULTI_USER`、`TRAFFIC_COUNTER`、`NODE_USAGE_MODES` 定位。
- 2026-08-25 至 2026-08-28：同用户交接、N08-F03 收口、接管后自动继续。
  - 使用日期和 `SAME_USER_HANDOFF`、`N08_F03`、`REVIEWER_CLOSEOUT`、`NO_MANUAL_CONTINUE` 定位。
- 2026-08-30：Supervisor 接管连续性与最新换届归档裁决、C14-F07 gRPC surface、Zcode 异步协作、文档治理和 SSH host key 自动记忆。
  - 使用文件名中的 `SUPERVISOR_TAKEOVER`、`C14_F07`、`ZCODE_ASYNC`、`PAUSE_AFTER_C16_F07` 定位。
  - 本轮文档治理、SSH 与最新 Supervisor 换届原话：[`2026-08-30_USER_DOCUMENT_GOVERNANCE_AND_SSH_HOST_KEY.md`](2026-08-30_USER_DOCUMENT_GOVERNANCE_AND_SSH_HOST_KEY.md#同日最新-supervisor-换届裁决)。
- 2026-08-31：入口用户身份与系统内部 relay transport credential 分离。
  - 最新原话：[`2026-08-31_USER_RELAY_ENTRY_IDENTITY.md`](2026-08-31_USER_RELAY_ENTRY_IDENTITY.md)。
- 2026-08-31：VPS 节点自下载与执行前校验。
  - 最新原话：[`2026-08-31_USER_NODE_SELF_DOWNLOAD.md`](2026-08-31_USER_NODE_SELF_DOWNLOAD.md)。
- 2026-09-01：解除换届暂停，并授权当前及后续继任 Supervisor 在既有明确裁决点外自动连续推进。
  - 最新原话：[`2026-09-01_USER_AUTONOMOUS_CONTINUATION.md`](2026-09-01_USER_AUTONOMOUS_CONTINUATION.md)。
- 2026-09-06：Supervisor 应主动核对并汇报 Zcode live 队列与 Reserve 解锁情况，不等待用户重复提醒。
  - 最新原话：[`2026-09-06_USER_ZCODE_UNLOCK_VISIBILITY.md`](2026-09-06_USER_ZCODE_UNLOCK_VISIBILITY.md)。
- 2026-09-06：Supervisor 再次把阶段汇报当停点后，用户要求立即恢复连续执行并正式换届。
  - 最新原话：[`2026-09-06_USER_SUPERVISOR_CONTINUATION_CORRECTION.md`](2026-09-06_USER_SUPERVISOR_CONTINUATION_CORRECTION.md)。
- 2026-09-08：Task 历史列表的 HTTP/UI adoption 选择 PM00 通用 API，不新增 Dashboard 专用 endpoint。
  - 最新原话：[`2026-09-08_USER_TASK_LIST_API_OWNERSHIP.md`](2026-09-08_USER_TASK_LIST_API_OWNERSHIP.md)。
- 2026-09-08：Node 修改只在连接资料实际变化时清理旧 SSH；空 patch invalid，清理失败不推翻已成功保存。
  - 最新原话：[`2026-09-08_USER_NODE_UPDATE_CONTRACT.md`](2026-09-08_USER_NODE_UPDATE_CONTRACT.md)。
- 2026-09-09：Node PATCH 字段名先核对其他项目、不得自行编造，并区分 Xray/sing-box 代理字段与 SSH 管理字段。
  - 最新原话：[`2026-09-09_USER_NODE_PATCH_FIELD_NAMING.md`](2026-09-09_USER_NODE_PATCH_FIELD_NAMING.md)。
- 2026-09-09：用户再次纠正 Supervisor 不得在阶段汇报后自动停顿或等待重复提醒。
  - 最新原话：[`2026-09-09_USER_NO_AUTOMATIC_STOP.md`](2026-09-09_USER_NO_AUTOMATIC_STOP.md)。
- 2026-09-11：Dashboard 无可信节点快照必须为 unavailable；普通事实语义先查 Xboard、1Panel 等 Reference，
  不把可自行收敛的小事交给用户。
  - 最新原话：[`2026-09-11_USER_REFERENCE_FIRST_UNAVAILABLE.md`](2026-09-11_USER_REFERENCE_FIRST_UNAVAILABLE.md)。
- 2026-09-11：独立 worktree 约束项目工作，不禁止读取 `/etc/conf/codex/skills` 等机器级公共工具。
  - 最新原话：[`2026-09-11_USER_WORKTREE_TOOL_SCOPE.md`](2026-09-11_USER_WORKTREE_TOOL_SCOPE.md)。

## 已落实合同的历史证据

- [`2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md`](2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md)：
  PM09 dashboard polling 合同形成时的证据；当前行为仍须核对 PM09 current 和代码。
- `docs/core/REVIEW_<日期>_<Function或主题>.md`：阶段性评审历史。只有仍需追溯来源时按 Function ID 或主题
  搜索并读取一份；它们不定义 current，与 owning current 或代码冲突时不得执行。只有确认内容错误或已
  无追溯价值才删除，否则保留历史标识供来源追溯。

## 维护规则

1. 已经落实且仍需追溯当时用户裁决、合同来源或关键证据的内容，才进入 archive。
2. 完全作废、错误且无追溯价值的文档直接删除；不要为了“历史完整”创建 archive、索引或路由占位。
3. Git/Issue/PR 已足以恢复的普通进度、pre-task 快照、handoff 流水和重复摘要不进入 archive。
4. current 只保留现在仍会消费的职责、合同、阻塞、依赖和下一步；同一事实只在 owning canonical 展开。
5. 每个 Role 在日常启动、关键节点和收口时整理自己的文档；发现重复、失效、坏链接或无用历史立即处理，
   不等待 Supervisor 大扫除。
6. 新增历史证据时优先使用现有日期/专题分组；只有出现新的稳定专题才增加一行索引，禁止恢复逐文件
   长说明。
7. 用户原始表达是独立证据类别，可在 current 已落实后继续保留；它只用于核对原话，不覆盖 current。
