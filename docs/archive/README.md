# XUI 历史与原始证据索引

`docs/archive/` 是非默认读取的历史与原始证据库，保存与当前工作关联弱/无关联、被替代、失效、过时、
短期不再消费或需要保留原貌的要求、状态、裁决和快照。已完成不是独立归档条件；进入 archive 不等于
内容全部失效，其中可能仍有有效产品事实或可复核证据，
但不得直接当作 live 状态。只有追溯具体裁决、Function、commit、Issue/PR、Role 生命周期、恢复残留或解决
事实冲突时，才按本索引精确读取，并以用户最新裁决和 fresh 代码/Git/GitHub/Role 事实校验。

本文件是文件级历史清单的唯一维护位置。`docs/user/USER_DIALOGUE.md` 只提供专题导航，不重复清单。

## 返回 current 链

- 唯一入口：[`../README.md`](../README.md)
- 当前用户要求：[`../user/USER_REQUIREMENTS.md`](../user/USER_REQUIREMENTS.md)
- 当前产品合同：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 高层状态与最近观察：[`../core/STATUS.md`](../core/STATUS.md)
- Role 路由：[`../routes/SUPERVISOR.md`](../routes/SUPERVISOR.md)、
  [`../routes/REVIEWER.md`](../routes/REVIEWER.md)、[`../routes/PM_INDEX.md`](../routes/PM_INDEX.md)

读取历史后必须回到对应 current 文档和 fresh 客观事实；历史文件不能成为第二启动入口。

## 2026-08-20 用户表达与历史分层

- [`2026-08-20_USER_DIALOGUE_DOCUMENT_REORGANIZATION.md`](2026-08-20_USER_DIALOGUE_DOCUMENT_REORGANIZATION.md)：
  本轮 AGENTS 全局准则，以及文档范围、所有 Role 文档责任、sing-box/最小测试等纠正的逐字原文；核对
  本轮文档规则时读取。
- [`2026-08-20_USER_DIALOGUE_FULL_PRE_HISTORY_SPLIT.md`](2026-08-20_USER_DIALOGUE_FULL_PRE_HISTORY_SPLIT.md)：
  历史分层前完整用户要求与对话；追溯早期用户纠正、旧 Zcode 批次或核对 current 摘要遗漏时读取。
- [`2026-08-20_SUPERVISOR_REMINDER_FULL_PRE_HISTORY_SPLIT.md`](2026-08-20_SUPERVISOR_REMINDER_FULL_PRE_HISTORY_SPLIT.md)：
  分层前完整 Supervisor 摘要；追溯旧 Supervisor task、handoff freeze、旧队列或旧产品快照时读取。
- [`2026-08-20_STATUS_FULL_PRE_HISTORY_SPLIT.md`](2026-08-20_STATUS_FULL_PRE_HISTORY_SPLIT.md)：
  分层前完整状态与交付时间线；追溯旧 Function、PR/Issue、验证证据、Role 生命周期或历史 blocker 时读取。
- [`2026-08-20_SUPERVISOR_BEHAVIOR_CORRECTIONS.md`](2026-08-20_SUPERVISOR_BEHAVIOR_CORRECTIONS.md)：
  关键词 `Supervisor轻量`、`原始对话索引`、`相关性归档`、`Zcode大Worker`；核对这些用户原始措辞时读取。
- [`2026-08-20_USER_DIALOGUE_POST_HISTORY_SPLIT.md`](2026-08-20_USER_DIALOGUE_POST_HISTORY_SPLIT.md)：
  关键词 `HTTP/HTTPS独立`、`SecretCodec密钥迁移`、`embedded SPA`、`证书未裁决`、`文档优先`；核对
  历史分层后的 Controller startup 裁决和文档要求时读取。

## 2026-08-23 Role 环境纠偏与 Supervisor 交接

- [`2026-08-23_USER_DIALOGUE_ROLE_ENVIRONMENT_CLARIFICATION.md`](2026-08-23_USER_DIALOGUE_ROLE_ENVIRONMENT_CLARIFICATION.md)：
  关键词 `root级权限`、`Linux用户`、`项目Role`、`自己的环境`、`Supervisor交接`；核对正式 Role 的环境
  含义或本次交接触发原因时读取。
- [`2026-08-23_USER_DIALOGUE_FRESH_SUPERVISOR_CONTINUOUS_DELIVERY.md`](2026-08-23_USER_DIALOGUE_FRESH_SUPERVISOR_CONTINUOUS_DELIVERY.md)：
  关键词 `fresh Supervisor`、`持续推进`、`Supervisor边界`、`防漂移`、`50/541`、`PR #659`；核对本次
  Supervisor 接管、普通 Function 自主派遣、历史线索与停止条件时读取。
- [`2026-08-23_USER_DIALOGUE_REFERENCE_FIRST_AGENT_CONFIG.md`](2026-08-23_USER_DIALOGUE_REFERENCE_FIRST_AGENT_CONFIG.md)：
  关键词 `参考项目`、`xboard`、`v2-node`、`sing-box一键脚本`、`N01-F02`、`Agent配置`；核对产品合同缺口
  应先做同类项目调查、再让用户裁决的纠正及本次结论时读取。
- [`2026-08-23_USER_DIALOGUE_CORE_REUSE_AND_ADAPTER.md`](2026-08-23_USER_DIALOGUE_CORE_REUSE_AND_ADAPTER.md)：
  关键词 `官方core`、`外围`、`选1`、`core.api_address`、`Xray`、`sing-box`、`Core Adapter`；核对官方
  二进制复用、Agent 配置最终裁决、P0 Xray-only 与未来 sing-box 最小接入边界时读取。
- [`2026-08-23_USER_DIALOGUE_SUPERVISOR_CONTEXT_HANDOFF.md`](2026-08-23_USER_DIALOGUE_SUPERVISOR_CONTEXT_HANDOFF.md)：
  关键词 `接近被污染`、`收尾这轮`、`交接提示词`；核对本 Supervisor 停止新调度并正式交接的触发原因。
- [`2026-08-23_USER_DIALOGUE_CONTINUOUS_EXECUTION_AND_CLOSEOUT.md`](2026-08-23_USER_DIALOGUE_CONTINUOUS_EXECUTION_AND_CLOSEOUT.md)：
  关键词 `停下来只有两种情况`、`本轮完成收尾交接`、`不要催促`、`等待完成`；核对 Supervisor 不得停在
  计划/中间汇报，以及用户要求等待当前工作自然完成后停止新调度并正式交接的原始表达。

## 2026-08-24 Traffic counter 回退裁决

- [`2026-08-24_USER_DIALOGUE_TRAFFIC_COUNTER_RESET_DELTA.md`](2026-08-24_USER_DIALOGUE_TRAFFIC_COUNTER_RESET_DELTA.md)：
  关键词 `意外导致流量清零`、`加上之前统计到的流量`、`N05-F03`、`ComputeDelta`；核对 Xray 原始 counter
  意外回退时保留历史累计并把清零后当前读数作为新增流量，以及用户主动 cycle reset 的独立边界。
- [`2026-08-24_USER_DIALOGUE_NODE_USAGE_MODES.md`](2026-08-24_USER_DIALOGUE_NODE_USAGE_MODES.md)：
  关键词 `MAX(in&out)`、`SUM`、`outbound`、`VPS结点`；核对 node usage 必须按每台 VPS/Node 独立配置三种
  计量模式，以及中心 UI 必填、默认 IN+OUT、节点缺失/非法配置直接失败且不做 fallback 的裁决。
- [`2026-08-24_USER_DIALOGUE_SUPERVISOR_CLOSEOUT_AFTER_PM.md`](2026-08-24_USER_DIALOGUE_SUPERVISOR_CLOSEOUT_AFTER_PM.md)：
  关键词 `等待当前PM完成后交接`、`不要催促`、`N05-F03`；核对当时停止新调度并等待 PM 的历史触发；
  不作为 current 通用交接条件，最新触发语义见本节的 continuity/handoff-trigger 专题。
- [`2026-08-24_USER_DIALOGUE_SUPERVISOR_SELF_HANDOFF_AND_DRIFT.md`](2026-08-24_USER_DIALOGUE_SUPERVISOR_SELF_HANDOFF_AND_DRIFT.md)：
  关键词 `启动新的supervisor`、`归档自己`、`污染`、`漂移抑制`、`PM`、`reviewer`；核对 Supervisor
  主动识别上下文问题、通信后职责自检，以及确认新 Supervisor 接管后自行归档或由用户手动归档的要求。
- [`2026-08-24_USER_DIALOGUE_SUPERVISOR_AUTOMATIC_HANDOFF_AND_TRAFFIC_TERMINOLOGY.md`](2026-08-24_USER_DIALOGUE_SUPERVISOR_AUTOMATIC_HANDOFF_AND_TRAFFIC_TERMINOLOGY.md)：
  关键词 `计费功能`、`Supervisor交接`、`不要我每次提醒`、`不要一直往里堆`、`每个role`、`索引`；核对
  流量计量/商业计费边界、Supervisor 自动换届，以及所有 Role 尤其 PM/Reviewer 必须有效整理、去重并同步
  索引，不能让要求停留在提示词或空话中的最新纠正。
- [`2026-08-24_USER_DIALOGUE_MULTI_USER_ENVIRONMENT_CORRECTION.md`](2026-08-24_USER_DIALOGUE_MULTI_USER_ENVIRONMENT_CORRECTION.md)：
  关键词 `多位linux用户`、`root权限`、`自己用户环境`、`账号锁`；核对多人共同开发时 root 只是权限能力、
  各用户继续使用自己的环境且不得扩大解释为同一账号锁的纠正。
- [`2026-08-24_USER_DIALOGUE_SUPERVISOR_CONTINUITY_HANDOFF_TRIGGER.md`](2026-08-24_USER_DIALOGUE_SUPERVISOR_CONTINUITY_HANDOFF_TRIGGER.md)：
  关键词 `怎么又停了`、`持续监控`、`PM完成本轮`、`污染理解`、`交接触发器`；核对 Supervisor 不得以
  阶段汇报或 PM/Function 完成为停点，收口后必须继续推进；察觉污染可能影响理解时先冻结新调度，不打断
  活动 PM/Worker，等待 PM 返回后再交接，以及正式交接必须优先保证 current 文档正确、不能依赖易丢失的
  口头提示。

## 2026-08-25 同用户交接纠正

- [`2026-08-25_USER_DIALOGUE_SAME_USER_HANDOFF.md`](2026-08-25_USER_DIALOGUE_SAME_USER_HANDOFF.md)：
  关键词 `启动错用户`、`最小补丁`、`先处理好文档再交接`、`无token`；核对同一 Role/任务链默认保持
  创建者当前 Linux 用户、token/usage 不得成为跨用户 fallback，以及本轮必须先修正文档再正式交接。

## 2026-08-26 N08-F03 收口后交接

- [`2026-08-26_USER_DIALOGUE_N08_F03_CLOSEOUT_HANDOFF.md`](2026-08-26_USER_DIALOGUE_N08_F03_CLOSEOUT_HANDOFF.md)：
  关键词 `怎么又停了`、`恢复一下`、`这次完成后交接`、`PM返回了`；核对 Supervisor 接管后持续推进、
  只恢复同一 N08-F03 任务链，以及该 lifecycle 完成后冻结新调度并正式换届的本轮原始要求。

## 2026-08-28 Reviewer 收口后的自动交接

- [`2026-08-28_USER_DIALOGUE_REVIEWER_CLOSEOUT_AUTO_HANDOFF.md`](2026-08-28_USER_DIALOGUE_REVIEWER_CLOSEOUT_AUTO_HANDOFF.md)：
  关键词 `Reviewer返回`、`交接提示词`、`不要自动交接`、`自动交接`；核对用户先要求只提供提示词、随后
  明确覆盖为自动创建继任 Supervisor 的本轮纠正。
- [`2026-08-28_USER_DIALOGUE_SUPERVISOR_NO_MANUAL_CONTINUE.md`](2026-08-28_USER_DIALOGUE_SUPERVISOR_NO_MANUAL_CONTINUE.md)：
  关键词 `不要老停下来`、`继续`、`准备交接`、`自动化`、`刚刚交接完成`、`重大决策或故障`；核对继任
  Supervisor 完成接管后必须自动续跑、不得等待用户手动启动下一步，以及允许暂停的最小条件。

## 2026-08-27 PM09 current/history 整理

- [`2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md`](2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md)：
  关键词 `PM09`、`C22-F01`、`C28-F01`、`C02-F58`、`#621`、`#625`、`#626`、`#628`、`#630`、`#632`；
  追溯已交付 Dashboard read-side 与 polling/provider availability 合同、ownership 和当时 baseline 时读取；
  不作为 N10-F03 current task 或旧 PM09/Worker 恢复入口。

## 2026-08-29 PM01 current/history 整理

- [`2026-08-29_PM01_CURRENT_PRE_V5_ASSERTION_CORRECTION.md`](2026-08-29_PM01_CURRENT_PRE_V5_ASSERTION_CORRECTION.md)：
  PM01 在 production migration v5 consumer assertions correction 启动前的完整 current 快照；关键词
  `PM01`、`N03-F02`、`#817/#818/#819`、`N02-F01`、prior Worker lifecycle。仅在追溯既有 PM01 能力、
  accepted/merge SHA、旧 Worker/branch/worktree 回收或历史 adjudication 时读取；本轮 active 状态、v5
  provider contract 与测试事实必须回到 `docs/pm/PM01/README.md`、当前 Worker task 和 fresh 代码/GitHub。

## 2026-08-29 PM09 current/history 整理

- [`2026-08-29_PM09_CURRENT_PRE_V5_ASSERTION_CORRECTION.md`](2026-08-29_PM09_CURRENT_PRE_V5_ASSERTION_CORRECTION.md)：
  PM09 在 N10-F03 production migration v5 consumer assertion correction 启动前的已交付能力与 lifecycle
  快照；关键词 `PM09`、`N10-F03`、`#806/#807`、旧 Worker、core v1 + slots v4。仅在追溯首次实现、旧
  Issue/PR 或资源回收时读取；本次 active correction、v1→v5 provider contract 与测试事实必须回到
  `docs/pm/PM09/README.md`、当前 Worker task 和 fresh 代码/GitHub。

## 2026-08-29 PM04 C01-F11 启动前 current 整理

- [`2026-08-29_PM04_PRE_C01_F11.md`](2026-08-29_PM04_PRE_C01_F11.md)：PM04 从“未启动”进入新的 Codex
  C01-F11 lifecycle 前的 current 快照；关键词 `PM04`、`C01-F11`、`C09-F08`、`N05-F01`、
  `GlobalClient`、`stable client_id`。仅用于追溯旧代码观察和 blocker；Active Worker、Issue/PR、baseline、
  current 合同与下一步必须回到 `docs/pm/PM04/README.md` 和 fresh 事实。

## 2026-08-29 PM04 C01-F18 启动前 current 整理

- [`2026-08-29_PM04_PRE_C01_F18.md`](2026-08-29_PM04_PRE_C01_F18.md)：PM04 从已闭环 C01-F11/C01-F16
  进入 C01-F18 lifecycle 前的 current 证据；关键词 `PM04`、`C01-F11`、`C01-F16`、`#831/#834`、
  `#836/#837`、`NodeClientBinding`、migration `2004`、旧 Worker 回收。仅用于追溯已交付 provider、旧
  Issue/PR、SHA 与资源回收；C01-F18 Active Worker、#838、branch/PR、baseline、合同和下一步必须回到
  `docs/pm/PM04/README.md`、本轮 Worker task 与 fresh 代码/GitHub。

## 2026-08-29 PM04 C01-F12 启动前 current 整理

- [`2026-08-29_PM04_PRE_C01_F12.md`](2026-08-29_PM04_PRE_C01_F12.md)：PM04 从已闭环
  C01-F11/C01-F16/C01-F18 进入 C01-F12 lifecycle 前的 current 证据；关键词 `PM04`、`C01-F12`、
  `C01-F18`、`#838/#840/#841`、`GlobalClient`、`CLIENT_REPO_GET`。仅用于追溯旧 Worker、已交付 binding
  provider、SHA 与资源回收；C01-F12 Active Worker、#842、branch/PR、baseline、合同和下一步必须回到
  `docs/pm/PM04/README.md`、本轮 Worker task 与 fresh 代码/GitHub。

## 2026-08-30 Supervisor 接管、权限与连续执行纠正

- [`2026-08-30_USER_DIALOGUE_SUPERVISOR_TAKEOVER_CONTINUITY.md`](2026-08-30_USER_DIALOGUE_SUPERVISOR_TAKEOVER_CONTINUITY.md)：
  关键词 `你是supervisor`、`Root账号权限`、`继续接替`、`不该停`、`不要我每次提醒`、`准备交接`；保存本轮关于接替
  旧 Supervisor、root 是当前用户权限能力、Supervisor 不越级、接管/阶段汇报/单 Function 收口不停顿，以及
  发生上下文或理解漂移时主动冻结新调度、等待活动 PM 返回、持久化并换届，以及 token/额度失败不归档、
  不记项目 blocker、等待用户重置；用户发送“继续”即表示同用户额度恢复并直接续跑原 Session 的逐字原文。current 规则仍以
  `USER_REQUIREMENTS.md`、Supervisor route、`DELIVERY.md` 与 fresh Role/Git/GitHub 事实为准。

## 2026-08-30 C14-F07 gRPC surface 裁决

- [`2026-08-30_USER_DIALOGUE_C14_F07_GRPC_SURFACE.md`](2026-08-30_USER_DIALOGUE_C14_F07_GRPC_SURFACE.md)：
  关键词 `C14-F07`、`gRPC`、`八字段`、`serviceName`、`idle_timeout`、`user_agent`；保存用户在三字段与
  pinned Xray-core 八字段方案之间选择完整八字段 surface 的原始回复与解释上下文。current 产品合同见
  `docs/core/PRODUCT.md`。

## 2026-08-30 PM04 C09-F08 启动前 current 整理

- [`2026-08-30_PM04_PRE_C09_F08.md`](2026-08-30_PM04_PRE_C09_F08.md)：PM04 从已闭环
  C01-F11/C01-F16/C01-F18/C01-F12 进入 C09-F08 lifecycle 前的 current 证据；关键词 `PM04`、
  `C09-F08`、`#842/#843`、`ClientRepo.Get`、`NodeClientView`。仅用于追溯 C01-F12 Worker、SHA、验证与
  资源回收；C09-F08 Active Worker、Function Issue/PR、baseline、合同和下一步必须回到
  `docs/pm/PM04/README.md`、本轮 Worker task 与 fresh 代码/GitHub。

## 2026-08-30 PM06 C17-F08 启动前 current 整理

- [`2026-08-30_PM06_PRE_C17_F08.md`](2026-08-30_PM06_PRE_C17_F08.md)：PM06 从旧 C14-F01/C14-F03/C15-F06
  lifecycle 进入 C17-F08 前的历史摘要；关键词 `PM06`、`C17-F08`、`C14-F03`、`C15-F06`、
  `#298/#306/#337/#338`、旧 Worker 回收。仅用于追溯已交付能力、旧 SHA/验证和历史环境；C17-F08 Active
  Worker、#851、产品 branch/PR、baseline、合同与下一步必须回到 `docs/pm/PM06/README.md`、本轮 Worker task
  与 fresh 代码/GitHub。

## 2026-08-30 PM06 C17-F04 启动前 current 整理

- [`2026-08-30_PM06_PRE_C17_F04.md`](2026-08-30_PM06_PRE_C17_F04.md)：PM06 从已闭环 C17-F08
  进入 C17-F04 前的 lifecycle 与依赖证据；关键词 `PM06`、`C17-F04`、`C17-F08`、`#851/#852/#853`、
  `CompileMinimalRouting`、`RenderCanonicalJSON`。仅用于追溯旧 Worker、SHA、验证和回收；C17-F04 的
  Active Worker、#854、branch/PR、合同和下一步必须回到 `docs/pm/PM06/README.md`、本轮 Worker task 与
  fresh 代码/GitHub。

## 2026-08-30 PM06 C15-F01 启动前 current 整理

- [`2026-08-30_PM06_PRE_C15_F01.md`](2026-08-30_PM06_PRE_C15_F01.md)：PM06 从已闭环 C17-F08/C17-F04
  进入 C15-F01 前的近期 provider 与 lifecycle 证据；关键词 `PM06`、`C15-F01`、`C17-F08`、`C17-F04`、
  `#854/#855/#856`、`CompileMinimalRouting`、`RenderCanonicalJSON`。仅用于追溯已交付 provider、旧 Worker、
  SHA、验证和资源回收；C15-F01 Active Worker、#857、branch/PR、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh 代码/GitHub。

## 2026-08-30 PM06 C14-F05 启动前 current 整理

- [`2026-08-30_PM06_PRE_C14_F05.md`](2026-08-30_PM06_PRE_C14_F05.md)：PM06 从已闭环 C15-F01
  进入 C14-F05 前的 lifecycle 与既有 Transport provider 证据；关键词 `PM06`、`C14-F05`、
  `C14-F01`、`C14-F03`、`#857/#858/#859`、`RenderXHTTPSettings`。仅用于追溯旧 Worker、SHA、验证与
  资源回收；C14-F05 Active Worker、Function Issue/PR、branch、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C14-F08 启动前 current 整理

- [`2026-08-30_PM06_PRE_C14_F08.md`](2026-08-30_PM06_PRE_C14_F08.md)：PM06 从已闭环 C14-F05
  进入 C14-F08 前的 renderer、lifecycle 与 baseline 证据；关键词 `PM06`、`C14-F08`、`C14-F05`、
  `#869/#870`、`RenderHysteriaSettings`。仅用于追溯旧 Worker、SHA、验证与资源回收；C14-F08 Active
  Worker、Function Issue/PR、branch、合同和下一步必须回到 `docs/pm/PM06/README.md`、本轮 Worker task 与
  fresh GitHub/Session 事实。

## 2026-08-30 PM06 C14-F04 启动前 current 整理

- [`2026-08-30_PM06_PRE_C14_F04.md`](2026-08-30_PM06_PRE_C14_F04.md)：PM06 从已闭环 C14-F08
  进入 C14-F04 前的 renderer、lifecycle 与 baseline 证据；关键词 `PM06`、`C14-F04`、`C14-F08`、
  `#873/#874/#878`、`RenderRawSettings`。仅用于追溯旧 Worker、SHA、验证与回收；C14-F04 Active Worker、
  branch/PR、合同和下一步必须回到 `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C14-F06 启动前 current 整理

- [`2026-08-30_PM06_PRE_C14_F06.md`](2026-08-30_PM06_PRE_C14_F06.md)：PM06 从已闭环 C14-F04
  进入 C14-F06 前的 renderer、provider、lifecycle 与 pinned Xray-core wire 证据；关键词 `PM06`、
  `C14-F06`、`C14-F04`、`#878/#879`、`RenderWebSocketSettings`。仅用于追溯旧 Worker、SHA、验证、回收与
  五字段来源；C14-F06 Active Worker、#882、branch/PR、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C14-F07 启动前 current 整理

- [`2026-08-30_PM06_PRE_C14_F07.md`](2026-08-30_PM06_PRE_C14_F07.md)：PM06 从已闭环 C14-F06
  进入 C14-F07 前的 renderer、provider、lifecycle 与 pinned Xray-core 八字段证据；关键词 `PM06`、
  `C14-F07`、`C14-F06`、`#882/#883/#884/#889`、`RenderGRPCSettings`。仅用于追溯旧 Worker、SHA、验证、
  回收与八字段来源；C14-F07 Active Worker、branch/PR、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C15-F02 启动前 current 整理

- [`2026-08-30_PM06_PRE_C15_F02.md`](2026-08-30_PM06_PRE_C15_F02.md)：PM06 从已闭环 C14-F07 进入
  C15-F02 前的 security/transport/IR provider 与 lifecycle 证据；关键词 `PM06`、`C15-F02`、`C14-F07`、
  `#889/#890/#893`、`ValidateSecurity`、`codex/pm06-c15-f06-seed`。仅用于追溯旧 Worker、SHA、验证、回收与
  冻结组合矩阵来源；C15-F02 Active Worker、branch/PR、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C15-F04 启动前 current 整理

- [`2026-08-30_PM06_PRE_C15_F04.md`](2026-08-30_PM06_PRE_C15_F04.md)：PM06 从已闭环 C15-F02 进入
  C15-F04 前的 validator、lifecycle、baseline 与 pinned Xray-core REALITY surface 证据；关键词 `PM06`、
  `C15-F04`、`C15-F02`、`#893/#894/#895/#896/#897`、`RenderRealitySettings`、`REALITY`。仅用于追溯旧
  Worker、SHA、验证、回收与字段来源；C15-F04 Active Worker、branch/PR、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C15-F08 启动前 current 整理

- [`2026-08-30_PM06_PRE_C15_F08.md`](2026-08-30_PM06_PRE_C15_F08.md)：PM06 从已闭环 C15-F04 进入
  C15-F08 前的 REALITY renderer、lifecycle 与 baseline 证据；关键词 `PM06`、`C15-F08`、`C15-F04`、
  `#897/#898/#899/#900`、`RenderRealitySettings`、`RenderVLESSEncryption`。仅用于追溯旧 Worker、SHA、
  验证和回收；C15-F08 Active Worker、#901、branch/PR、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C16-F05 启动前 current 整理

- [`2026-08-30_PM06_PRE_C16_F05.md`](2026-08-30_PM06_PRE_C16_F05.md)：PM06 从已闭环 C15-F08 进入
  C16-F05 前的 provider、lifecycle、baseline 与边界证据；关键词 `PM06`、`C16-F05`、`C15-F08`、
  `#901/#902/#905`、`ValidateFinalMask`、`FinalMaskConfig`。仅用于追溯旧 Worker、SHA、验证与回收；
  C16-F05 Active Worker、Function Issue/PR、branch、合同和下一步必须回到 `docs/pm/PM06/README.md`、
  本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C16-F06 启动前 current 整理

- [`2026-08-30_PM06_PRE_C16_F06.md`](2026-08-30_PM06_PRE_C16_F06.md)：PM06 从已闭环 C16-F05 进入
  C16-F06 前的 typed FinalMask provider、lifecycle、baseline 与冻结渲染边界证据；关键词 `PM06`、
  `C16-F06`、`C16-F05`、`#906/#907/#928`、`RenderFinalMask`、`FinalMaskConfig`。仅用于追溯旧 Worker、
  SHA、验证、回收与直接 provider；C16-F06 Active Worker、branch/PR、合同和下一步必须回到
  `docs/pm/PM06/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C16-F09 启动前 current 整理

- [`2026-08-30_PM06_PRE_C16_F09.md`](2026-08-30_PM06_PRE_C16_F09.md)：PM06 从已闭环 C16-F06 进入
  C16-F09 前的 typed FinalMask provider、lifecycle、验证与回收证据；关键词 `PM06`、`C16-F09`、
  `C16-F06`、`#928/#929/#930`、`RenderFinalMask`。仅用于追溯旧 Worker、SHA、验证与直接 provider；
  C16-F09 Active Worker、branch/PR、合同、catalog 冲突和下一步必须回到 `docs/pm/PM06/README.md`、
  本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM06 C16-F07 启动前 current 整理

- [`2026-08-30_PM06_PRE_C16_F07.md`](2026-08-30_PM06_PRE_C16_F07.md)：PM06 从已闭环 C16-F09 进入
  C16-F07 前的 typed Mux/XUDP provider、lifecycle、catalog 修正与 baseline 证据；关键词 `PM06`、
  `C16-F07`、`C16-F09`、`#948/#949/#951/#952`、`RenderMux`、`ValidateXMUX`。仅用于追溯旧 Worker、SHA、
  验证和回收；C16-F07 Active Worker、branch/PR、合同和下一步必须回到 `docs/pm/PM06/README.md`、
  本轮 Worker task与 fresh GitHub/Session 事实。

## 2026-08-30 Supervisor C14-F07 收口后换届

- [`2026-08-30_SUPERVISOR_PRE_HANDOFF_C14_F07.md`](2026-08-30_SUPERVISOR_PRE_HANDOFF_C14_F07.md)：记录
  C14-F07 高层 lifecycle、#889/#890、产品 main、Role/branch/worktree 回收和因上下文压缩触发的正式
  Supervisor 换届；当前下一步仍须回到 `docs/core/STATUS.md` 与 fresh 事实。

## 2026-08-30 Supervisor C15-F08 收口后换届

- [`2026-08-30_SUPERVISOR_PRE_HANDOFF_C15_F08.md`](2026-08-30_SUPERVISOR_PRE_HANDOFF_C15_F08.md)：记录
  本 Supervisor 接管后的 C15-F02/F04/F08 高层 lifecycle、当前 main、Role/branch/worktree 回收、C15-F03
  未裁决冲突和主动换届；下一步仍须回到 `docs/core/STATUS.md` 与 fresh 事实。

## 2026-08-30 Supervisor C13-F11 收口后换届

- [`2026-08-30_SUPERVISOR_PRE_HANDOFF_C13_F11.md`](2026-08-30_SUPERVISOR_PRE_HANDOFF_C13_F11.md)：记录
  本 Supervisor 接管后的 C16-F05、C13-F12、C13-F05、C13-F11 lifecycle、当前 main、Role/branch 回收、
  C13-F06/C15-F03 未决冲突和主动换届；下一步仍须回到 `docs/core/STATUS.md` 与 fresh 事实。

## 2026-08-30 Supervisor C13-F07 收口后换届

- [`2026-08-30_SUPERVISOR_PRE_HANDOFF_C13_F07.md`](2026-08-30_SUPERVISOR_PRE_HANDOFF_C13_F07.md)：记录
  本 Supervisor fresh 接管、token/额度 lifecycle 裁决、异常空回合 Reviewer、C16-F06/C13-F07 产品与
  closeout lifecycle、Role/branch/worktree 回收和因多轮通信触发的主动换届；下一步仍须回到
  `docs/core/STATUS.md` 与 fresh 事实。

## 2026-08-30 Supervisor C16-F09 收口后换届

- [`2026-08-30_SUPERVISOR_PRE_HANDOFF_C16_F09.md`](2026-08-30_SUPERVISOR_PRE_HANDOFF_C16_F09.md)：记录
  本 Supervisor fresh 接管后的 C13-F08/F09/F10、C16-F09 lifecycle、Role/branch/worktree 回收、C13-F06/
  C15-F03 未决项、C16-F09 → C17-F02 catalog caller-edge 冲突和因多轮通信触发的主动换届；下一步仍须回到
  `docs/core/STATUS.md` 与 fresh 事实。
- [`2026-08-30_REVIEWER_C16_F09_CATALOG_AND_NEXT_LEAF.md`](2026-08-30_REVIEWER_C16_F09_CATALOG_AND_NEXT_LEAF.md)：
  记录 pinned Xray-core 下 C16-F09 只属于 outbound 的 catalog 修正、fresh ready-leaf 比较与唯一
  选择 PM06 C16-F07 的 baseline、允许路径、直接依赖、最小 DoD、排除项和去重证据。

## 2026-08-30 Zcode 自然异步、Codex 非阻塞协作

- [`2026-08-30_USER_DIALOGUE_ZCODE_ASYNC_NONBLOCKING.md`](2026-08-30_USER_DIALOGUE_ZCODE_ASYNC_NONBLOCKING.md)：
  关键词 `Codex两小时/Zcode十五分钟`、`一个Supervisor`、`发现后提Issue并跳过`、`异步返回`、
  `不冲突/不block Codex`、`自然化/自动化/异步化`、`PM必读协议`、`全局文档审核`、`精简不漂移`；核对
  Zcode 投递性价比、唯一 Supervisor、PM 自然投递、Codex 主线优先、异步回收和文档单一权威链的用户
  原始表达时读取。
- 旧 Zcode 评审、批次与提示词统一从 [`zcode/README.md`](zcode/README.md) 精确定位。

## 2026-08-30 C16-F07 自然收口后暂停

- [`2026-08-30_USER_DIALOGUE_PAUSE_AFTER_C16_F07.md`](2026-08-30_USER_DIALOGUE_PAUSE_AFTER_C16_F07.md)：
  保存用户要求“本轮自然停止后暂停一下”的原始表达；用于说明 C16-F07 完整收口后暂停新调度，恢复时仍以
  current 与 fresh 事实重新判断下一项。

## 2026-08-30 PM05 C12-F08 启动前 current 整理

- [`2026-08-30_PM05_PRE_C12_F08.md`](2026-08-30_PM05_PRE_C12_F08.md)：PM05 从已完成 Neutral IR
  foundation 进入 C12-F08 前的能力、旧 Worker 与 blocker 快照；关键词 `PM05`、`C12-F08`、`C11-F01/F02/F03/F05`、
  `#22/#25/#30`、`BuildNodeIR`。仅用于追溯既有 IR 能力和旧 lifecycle；C12-F08 Active Worker、#860、
  branch/PR、baseline、合同和下一步必须回到 `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh 事实。

## 2026-08-30 PM05 C12-F09 启动前 current 整理

- [`2026-08-30_PM05_PRE_C12_F09.md`](2026-08-30_PM05_PRE_C12_F09.md)：PM05 从已闭环
  C12-F08 进入 C12-F09 前的 provider、lifecycle 与 baseline 证据；关键词 `PM05`、`C12-F09`、
  `C12-F08`、`#860/#861/#862`、`ValidateInboundCombination`、`BuildVLESSInboundIR`。仅用于追溯旧 Worker、
  SHA、验证与资源回收；C12-F09 Active Worker、Function Issue/PR、branch、合同和下一步必须回到
  `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM05 C12-F10 启动前 current 整理

- [`2026-08-30_PM05_PRE_C12_F10.md`](2026-08-30_PM05_PRE_C12_F10.md)：PM05 从已闭环
  C12-F08/C12-F09 进入 C12-F10 前的 typed inbound provider、lifecycle 与 baseline 证据；关键词 `PM05`、
  `C12-F10`、`C12-F08`、`C12-F09`、`#860/#861/#862`、`#863/#864/#865`、`InboundIR`。仅用于追溯旧
  Worker、SHA、验证与资源回收；C12-F10 Active Worker、Function Issue/PR、branch、合同和下一步必须回到
  `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM05 C13-F12 启动前 current 整理

- [`2026-08-30_PM05_PRE_C13_F12.md`](2026-08-30_PM05_PRE_C13_F12.md)：PM05 从已闭环
  C12-F08/C12-F09/C12-F10 进入 C13-F12 前的 typed inbound、FinalMask provider、lifecycle 与 baseline
  证据；关键词 `PM05`、`C13-F12`、`C12-F10`、`C16-F05`、`#866/#867/#868`、`#906/#907/#908`、
  `ValidateOutboundCombination`。仅用于追溯旧 Worker、SHA、验证与资源回收；C13-F12 Active Worker、
  Function Issue/PR、branch、合同和下一步必须回到 `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh
  GitHub/Session 事实。

## 2026-08-30 PM05 C13-F05 启动前 current 整理

- [`2026-08-30_PM05_PRE_C13_F05.md`](2026-08-30_PM05_PRE_C13_F05.md)：PM05 从已闭环 C13-F12 进入
  C13-F05 前的 outbound validator、lifecycle 与 baseline 证据；关键词 `PM05`、`C13-F05`、`C13-F12`、
  `#910/#911/#912/#914`、`ValidateOutboundCombination`、`BuildFreedomOutboundIR`。仅用于追溯旧 Worker、
  SHA、验证、资源回收与 frozen standalone 组合；C13-F05 Active Worker、Function Issue/PR、branch、合同和
  下一步必须回到 `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM05 C13-F11 启动前 current 整理

- [`2026-08-30_PM05_PRE_C13_F11.md`](2026-08-30_PM05_PRE_C13_F11.md)：PM05 从已闭环 C13-F05 进入
  C13-F11 前的 Freedom builder、outbound validator、lifecycle、baseline 与 pinned Blackhole response 证据；
  关键词 `PM05`、`C13-F11`、`C13-F05`、`#915/#916/#917/#919`、`BuildBlackholeOutboundIR`、`none/http`。
  仅用于追溯旧 Worker、SHA、验证、资源回收与启动前 Reference；C13-F11 Active Worker、#920、branch/PR、
  合同和下一步必须回到 `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM05 C13-F07 启动前 current 整理

- [`2026-08-30_PM05_PRE_C13_F07.md`](2026-08-30_PM05_PRE_C13_F07.md)：PM05 从已闭环 C13-F11 进入
  C13-F07 前的 outbound builder/validator、FinalMask provider、lifecycle 与 baseline 证据；关键词 `PM05`、
  `C13-F07`、`C13-F11`、`C13-F12`、`C16-F06`、`#920/#921/#922/#929/#930/#932/#933/#934`、
  `BuildHysteria2OutboundIR`。仅用于追溯旧 Worker、SHA、验证、回收与直接 provider；C13-F07 Active Worker、
  branch/PR、合同和下一步必须回到 `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM05 C13-F08 启动前 current 整理

- [`2026-08-30_PM05_PRE_C13_F08.md`](2026-08-30_PM05_PRE_C13_F08.md)：PM05 从已闭环 C13-F07 进入
  C13-F08 前的 outbound provider、lifecycle、baseline 与 pinned WireGuard Reference 证据；关键词 `PM05`、
  `C13-F08`、`C13-F07`、`C13-F12`、`#933/#934/#935/#938/#939`、`BuildWireGuardOutboundIR`。仅用于追溯
  旧 Worker、SHA、验证、回收与启动前 Reference；C13-F08 Active Worker、branch/PR、合同和下一步必须回到
  `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM05 C13-F09 启动前 current 整理

- [`2026-08-30_PM05_PRE_C13_F09.md`](2026-08-30_PM05_PRE_C13_F09.md)：PM05 从已闭环 C13-F08 进入
  C13-F09 前的 SOCKS provider、lifecycle、baseline 与 pinned Xray-core Reference 证据；关键词 `PM05`、
  `C13-F09`、`C13-F08`、`#939/#940/#942`、`BuildSocksOutboundIR`、`SocksClientConfig`。仅用于追溯旧
  Worker、SHA、验证、回收与单 endpoint/auth/level 来源；C13-F09 Active Worker、branch/PR、合同和下一步
  必须回到 `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## 2026-08-30 PM05 C13-F10 启动前 current 整理

- [`2026-08-30_PM05_PRE_C13_F10.md`](2026-08-30_PM05_PRE_C13_F10.md)：PM05 从已闭环 C13-F09 进入
  C13-F10 前的 HTTP provider、lifecycle、baseline 与 pinned Xray-core Reference 证据；关键词 `PM05`、
  `C13-F10`、`C13-F09`、`#942/#943/#945`、`BuildHTTPOutboundIR`、`HTTPClientConfig`。仅用于追溯旧 Worker、
  SHA、验证、回收与单 endpoint/auth/level 来源；C13-F10 Active Worker、branch/PR、合同和下一步必须回到
  `docs/pm/PM05/README.md`、本轮 Worker task 与 fresh GitHub/Session 事实。

## `docs/core/REVIEW_*.md` 模式化索引

这些 Reviewer 报告保留在 `docs/core/`，不移动，也不属于默认 current intake。先用文件名中的日期和
Function/主题关键词筛选，再打开精确文件；例如查 `C01-F61` 只读取匹配该 Function 的报告，不通读同日
或全部 Reviewer 文件。

- `REVIEW_2026-08-07.md`：初始 Repository Intake、P0 架构与 ownership 基线。
- `REVIEW_2026-08-08_WAVE2_*.md`：Wave 2 next-slice/stage 裁决；按 `N03-F01`、`N03-F05`、`N08-F02`
  等 Function 关键词读取。
- `REVIEW_2026-08-09_ROLE_SESSION_CONVERGENCE.md`：正式 Role/Session 与交付规则的历史收敛证据。
- `REVIEW_2026-08-09_WAVE2_STAGE_*.md`：Wave 2 Function 合同、ownership、API/call-edge 裁决；按
  `C00-F03`、`C01-F06/F57/F58`、`C02-F73/F74`、`C04-F01/F02/F04/F05/F09`、`N00-F01`、`N08-F01`
  等精确关键词读取。
- `REVIEW_2026-08-11_C*.md`：Controller startup、SSH transport/pool、NodeSnapshot dependency seams；按
  `C00-F04/F05`、`C05-F01/F02`、`C22-F01` 读取。
- `REVIEW_2026-08-11_PM02_*.md`：PM02 SQLite FK 与 credential HTTP 合同；按 `C01-F61` 或 `C02-F75` 读取。
- `REVIEW_2026-08-13_C05_F02_POST_C01_F07.md`：C01-F07 后的 SSH trust/pool lifecycle 复核。
- `REVIEW_2026-08-16_N02_F01_LISTEN_UNIX_SOCKET.md`：N02-F01 Unix socket listener 合同与边界。
- `REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md`：N05-F01 cross-PM client/Xray stat identity、
  policy-first collector、independent cycle delta 与最小 `TrafficCollectReport` canonical 合同；按 `N05-F01`、
  `TrafficCollectReport`、`C09-F08`、`N03-F10/F12/F24` 追溯。产品实现与 live blocker 仍须回到 PM04/PM10
  current 和 fresh code/GitHub 核验。
- `REVIEW_2026-08-29_C09_F08_PROVIDER_CONTRACT.md`：C09-F08 在冻结 C01-F18 binding output 之外必须复用
  C01-F12 GlobalClient Get 的 provider/call-edge 收敛；按 `C09-F08`、`C01-F12`、`NodeClientView`、`C23-F09`
  追溯。live 实现与 blocker 仍须回到 PM04/PM10 current、active catalog 和 fresh code/GitHub 核验。
- `REVIEW_2026-08-30_C17_COMPILER_IDENTITY_MAP_PROVIDER.md`：C17-F01 `CompiledNode` 作为 compiler-applied
  client/inbound/outbound identity/tag maps 唯一 provider、C23-F09 consumer edge、typed seam 与 PM06 下一条
  C17-F08 最小 Function 的阶段收敛；按 `C17-F01`、`AppliedIdentityMaps`、`C23-F09`、`C17-F08` 追溯。
  产品实现与 live blocker 仍须回到 PM06/PM10 current、active catalog 和 fresh code/GitHub 核验。

覆盖性规则：新增任何 `docs/core/REVIEW_*.md` 时，必须在本节加入日期/主题模式或精确条目；读取时先按
`REVIEW_<YYYY-MM-DD>_*<Function-or-topic>*` 搜索，再依据标题和检查范围确认命中，禁止按目录全量读取。
可从仓库根目录使用 `rg --files docs/core | rg 'REVIEW_<日期>.*<Function或主题>'` 定位候选文件。

## 其他旧阶段入口

- [`../core/READINESS.md`](../core/READINESS.md)：早期 Reviewer 沙盘；仅追溯初始 readiness 裁决时读取。

## 维护规则

1. current 文件保留当前直接相关或近期仍会消费的要求、事实、依赖证据、阻塞和下一步；内容已完成但
   仍是当前能力、近期依赖或产品基线时继续留在 current。
2. 只有关联弱/无关联、被替代、失效、过时或短期不再消费的内容才无损进入历史；归档不自动判定全部失效。
3. 迁入历史时保留原文和证据，不删除用户要求、Function/接口、commit/Issue/PR、验证、阻塞或技术债。
4. 迁移或创建历史文件的 Role 必须同步在本索引写明范围、关键词和读取条件；禁止无索引堆放或在其他
   导航重复文件清单。跨出允许路径时向 owning Role 提交精确索引更新，由 owning Role 在收口前完成。
5. 历史内容重新相关时，先 fresh 验证，再把仍有效结论提炼回 current 文件；不能复制旧“当前”快照。
6. 归档是按相关性进行的增量维护，不是每轮通读、全量分离或重建摘要。
