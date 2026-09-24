# XUI 文档入口

所有新 Codex/Agent 会话从实际分配 cwd 的本入口开始。先识别角色，再沿对应路由读取；不要递归加载整个 `docs/`。
目录与 Role 权限以 [DELIVERY](core/DELIVERY.md#role-模型与-session-生命周期) 为准；assigned cwd 不等于必需隔离 worktree。
创建者按 [Codex Role 操作方式](core/CODEX_ROLE_WORKFLOW.md)预分配工作树并通过 App Server 创建/管理独立会话；不依赖桌面自动创建入口。
本地 main 与远端保持同步，更新方式按 GITHUB；存在尚未交付修改时先确认归属，不从陈旧 checkout 推断当前状态。
Supervisor 可以在实际分配的共享 cwd 协调及交付自身文档，产品修改由 PM/Worker 在各自 assigned 工作区完成。

项目资料以 `/work/xui/` 为根，文档集中在 `docs/`；`/work` 是多项目父目录，不在其中散放XUI资料。
本机保全镜像工作树归入项目 `.worktrees/`，旧示例固定工具/验证样例归入 `.local/zsb-r06/`，布局及镜像保全边界见[目录记录](archive/2026-09-21_USER_DIRECTORY_TAKEOVER.md#已执行目录迁移)；它们不是另一套 current 文档入口。
涉及在工作任务的文档更新必须及时传达并取得，按 [DELIVERY](core/DELIVERY.md#文档与完成责任) 和 [GITHUB](core/GITHUB.md#相关文档的及时同步) 执行，不等收口才同步。

## 唯一启动链

所有正式 Role 每次新建或恢复都只按以下顺序启动，其他文档不得另建或改写启动链：

1. 读本文件；
2. 读 [`user/USER_REQUIREMENTS.md`](user/USER_REQUIREMENTS.md) 当前有效要求；
3. 读 [`user/USER_DIALOGUE.md`](user/USER_DIALOGUE.md) 原始对话索引，不默认展开原文；
4. 读 [`archive/README.md`](archive/README.md) 历史索引，不默认展开历史；
5. 进入下表对应的 Role route；
6. 读取该 route 指定的 Role 专属 current 文档；
7. 重新查询当前 Session/Role、Git、GitHub 和实际代码事实，再开始判断或执行。

## 正式 Role 多用户环境

XUI 可由多个 Linux 用户共同开发；所有参与用户都以 root 级权限开发，同时各自使用自己的 HOME、Codex
HOME、配置、认证和 token。`root` 表示权限能力，不要求用户名或有效 UID 为 `root`，也不要求后续 Role
沿用某个用户账号。新建、恢复、替换或 handoff Reviewer/PM/Worker 时，只核对该 Role 使用其当前 Linux
用户自己的环境并具备所需权限，不借用或混用其他用户环境。

索引目标只在当前任务相关、摘要不足、追溯明确证据或解决事实冲突时精确读取；禁止默认通读历史、
`docs/` 或全部 Function。启动后的 Role/Session、职责、并发和交付规则统一以
[`core/DELIVERY.md`](core/DELIVERY.md) 为准，GitHub 生命周期以 [`core/GITHUB.md`](core/GITHUB.md) 为准。

## 权威顺序

产品行为、优先级和职责边界按以下顺序裁决：

1. 用户最新明确裁决；
2. `USER_REQUIREMENTS.md`、`PRODUCT.md`、`DELIVERY.md` 等对应 current canonical；
3. 领域 current 文档；
4. `source/`、`archive/` 和历史记录，仅作为追溯证据。

代码是否已实现、Git/GitHub 状态和正式 Role/Session 是否活动属于客观运行事实，必须 fresh 查询；
`STATUS.md` 和历史快照只提供最近观察。fresh 客观事实用于修正过时状态，不得反向改写用户产品裁决或
以“代码目前如此”为由发明产品合同。

已清理的旧规划不再作为执行入口；具体修订与剩余残留见 [REVIEW_PROGRESS](core/REVIEW_PROGRESS.md) 及对应 owner 报告。有效细节以当前产品、字段与函数合同为准，旧文字不得覆盖 current canonical。

详细保存与读取规则见 [`archive/README.md`](archive/README.md)；当前有效完整含义见
[`user/USER_REQUIREMENTS.md`](user/USER_REQUIREMENTS.md)。

## 角色路由

| 角色 | 下一份文档 | Role 专属 current |
|---|---|---|
| Supervisor | [`routes/SUPERVISOR.md`](routes/SUPERVISOR.md) | `user/SUPERVISOR_REMINDER.md`、`core/STATUS.md` |
| Reviewer | [`routes/REVIEWER.md`](routes/REVIEWER.md) | 本次任务点名的 core/catalog/PM current 文档 |
| PM | [`routes/PM_INDEX.md`](routes/PM_INDEX.md) | 自己的 `docs/pm/<PM>/README.md` 和 live tracking Issue/PR |
| Worker | PM 提供的 `docs/pm/<PM>/workers/<task>.md` | 自己的任务文件、目标代码和关联 Issue/PR |

Reviewer 不是长期审批层，也不是每个 PM 的第二角色。PM 自己审阅 Worker。

## 文档分层

- `user/`：`SUPERVISOR_REMINDER.md` 是日常短摘要，`USER_REQUIREMENTS.md` 是当前有效要求的主题压缩，
  `USER_DIALOGUE.md` 只索引按需读取的原始对话数据。
- `core/`：当前产品、架构、开发划分、Reference 和状态；带日期的 Reviewer 报告按 archive 索引读取。
- `routes/`：角色入口。
- `pm/`：18 个领域工作包；每个 PM 默认只读自己的 README。
- `catalog/`：当前 Function ID、完整合同、API/命令、调用关系、PM ownership 和 Reference Manifest，供 Reviewer/PM 按需查询。
- `source/README.md`：旧规划迁移导航；有效字段进入 `core/CONFIG_FIELDS.md`，有效函数合同进入 `catalog/FUNCTION_CONTRACTS.md`，失效旧规划已删除。
- `archive/`：非默认历史与原始证据库，内容不等于全部失效；通过
  [`archive/README.md`](archive/README.md) 按需精确追溯，任何 Role 都不得在默认 intake 中通读。
- 根目录 `reference_projects/`：外部参考源码；不是 XUI 产品代码，也不提交到 XUI Git。

## 当前状态

高层 current 状态读 [`core/STATUS.md`](core/STATUS.md)，并在使用前按唯一启动链查询 fresh 事实。旧
Reviewer 沙盘、Repository Intake、旧队列和扩容方案均为按需证据，通过
[`archive/README.md`](archive/README.md) 的索引定位，不进入启动上下文。

## 文档与实现约定

1. 用户重要要求在同一轮增量合并到 `user/USER_REQUIREMENTS.md` 并同步 Supervisor 摘要和真实状态；
   原始表达只进入 `USER_DIALOGUE.md` 索引指向的历史数据。任何 Role 不默认通读原始对话。
2. 所有 Role 都对文档整理负责：在自己的 ownership 和允许路径内维护 current、route/index、历史迁移与
   交接；发现跨 ownership 问题时提交精确位置和所需修改给 owning Role，不得静默忽略，也不得借文档
   责任扩大修改权限。具体分工见 [`core/DELIVERY.md`](core/DELIVERY.md#文档与完成责任)，归档语义只认
   [`archive/README.md`](archive/README.md#维护规则)。
3. Supervisor 创建 Reviewer/PM、PM 创建 Worker 时，必须显式提醒下级承担文档整理责任和上述正式 Role
   多用户环境要求；启动提示清单
   统一按 [`core/DELIVERY.md`](core/DELIVERY.md#role-模型与-session-生命周期) 执行，不在各入口重复定义。
4. 文档说明是主要协作机制，不设置脚本式硬 gate；工具只能作为可选便利，不能替代模型判断。
5. 实现细节按 [`USER_REQUIREMENTS` 的“参考项目与提问顺序”](user/USER_REQUIREMENTS.md#参考项目与提问顺序)处理：先实际查参考源码/模板，再结合 XUI 择优执行，参考冲突、无适用参考或仍无法决定才问用户；不因合同未写具体实现就直接提问。Reference 只围绕当前问题使用。
6. 测试采用证明当前明确功能的最小、最简集合，不做与功能无关的测试、覆盖率工程或形式 Gate。安全仅保留直接影响功能开发与正确性的最低边界：凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复；其余安全、攻击防御、合规和审计专项一律不做。代码必须以最少且清晰的实现保持主业务链路自洽、调用正确、数据闭环；禁止无需求抽象、配置、扩展机制和过度防御。
7. 无效、过时、错误和冗余文档内容直接删除，不仅标记后保留；用户原文与仍有用的技术证据保留。用户的重要新增或纠正必须同轮保全原始表达，并增量同步主题压缩要求、Supervisor 摘要和真实状态；
   禁止每轮重读全部原始对话后再做全量分离。
8. current 文档缺失、冲突、歧义或与 fresh 事实不一致时，不自行补造产品含义；按
   Worker → PM → Supervisor 或 Reviewer → Supervisor 上报；普通实现缺口先按第 5 条查参考并择优，确需关键业务裁决再由 Supervisor 问用户。
9. Supervisor/PM 按已启用的 [`core/ZCODE_COLLABORATION.md`](core/ZCODE_COLLABORATION.md) 异步接口履职：PM 在正常领域工作中自然判断相关 Reserve，Supervisor 在自然调度/收口核对短回执；不专门找活、不逐项再申请启用。Worker 不读取、管理或等待 Zcode；Reviewer 仅在本次判断涉及其 ownership 时读取协议。本入口不复制准入与状态机。

## Codex 启动语句

```text
读取 docs/README.md。你是 Supervisor。严格走唯一启动链，以 fresh Role/Git/GitHub/代码事实接手；按 DELIVERY 的新建/恢复边界安排合适的 Reviewer/PM，继续同一任务时遵循用户复用授权；由 PM 创建和管理 Worker、完成普通产品 PR 的验收、返修、合并与收口。你只核对高层生命周期，不直接管理 Worker、实现、终验、返修或合并产品 PR；自身权属文档按 GITHUB 完成提交、合并和收口。不要递归读取全部文档。
```
