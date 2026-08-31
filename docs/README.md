# XUI 文档入口

所有新 Codex/Agent 会话从这里开始。先识别角色，再沿对应路由读取；不要递归加载整个 `docs/`。

## 唯一启动链

所有正式 Role 每次新建或恢复都只按以下顺序启动，其他文档不得另建或改写启动链：

1. 读本文件；
2. 读 [`user/USER_REQUIREMENTS.md`](user/USER_REQUIREMENTS.md) 当前有效要求；
3. current 要求记录 Zcode 已启用时，Supervisor、PM 读
   [`core/ZCODE_COLLABORATION.md`](core/ZCODE_COLLABORATION.md) 全文并执行；Reviewer 仅在任务涉及 Zcode ownership、
   队列或下一 Function 排重时读；普通 Worker 不读取或管理 Zcode，候选只报 PM；
4. 所有正式 Role 完整读取 [`core/DELIVERY.md`](core/DELIVERY.md) 与
   [`core/GITHUB.md`](core/GITHUB.md)；
5. 进入下表对应的 Role route；
6. 读完该 route 的通用约定，再读取其指定的 Role 专属 current 文档；
7. 重新查询当前 Session/Role、Git、GitHub 和实际代码事实，再开始判断或执行。

Zcode 启用状态只认 current `USER_REQUIREMENTS.md`。PM README、Worker 文件、历史报告或 prompt 中的旧
“未启用/当轮启用”只记录当时 lifecycle，不能覆盖本启动链。

[`user/USER_DIALOGUE.md`](user/USER_DIALOGUE.md) 和 [`archive/README.md`](archive/README.md) 都不是启动必读。
只有 current 摘要不足、需要核对用户原话、恢复明确残留或解决事实冲突时，才先查对话专题路由，再按
关键词读取一份相关历史证据；不得为了“完整接手”通读历史。

## 正式 Role 多用户环境

XUI 可由多个 Linux 用户共同开发；所有参与用户都以 root 级权限开发，同时各自使用自己的 HOME、Codex
HOME、配置、认证和 token。`root` 表示权限能力，不要求用户名或有效 UID 为 `root`，也不要求全项目的
不同 Role 共用同一账号。但同一 Role/任务链的新建、恢复、替换或 handoff 默认必须留在创建者当前 Linux
用户及其项目环境；只有用户明确指定变更 Linux 用户时才可迁移。token/usage 不可用不构成跨用户 fallback
授权；也不构成项目 blocker 或替代 Role 授权，必须保留原 Session，用户发送“继续”后续跑原任务。任何
Role 都只使用其当前 Linux 用户自己的环境并具备所需权限，不借用或混用其他用户环境。

索引目标只在当前任务相关、摘要不足、追溯明确证据或解决事实冲突时精确读取；禁止默认通读历史、
`docs/` 或 543 个 active Function。启动后的 Role/Session、职责、并发和交付规则统一以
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

`source/planning_v2.0/` 中旧的 Role、PM、路径 ownership、合并和并发规则不执行；其中仍有效的产品与
函数细节必须经 current canonical 或 fresh 代码事实确认后使用。

当前有效含义见 [`user/USER_REQUIREMENTS.md`](user/USER_REQUIREMENTS.md)；只有需要历史证据时才进入
[`user/USER_DIALOGUE.md`](user/USER_DIALOGUE.md) 和 [`archive/README.md`](archive/README.md)。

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
- `pm/`：18 个领域工作包；在 `pm/` 目录中，每个 PM 默认只读自己的 README。
  `workers/` 下已收口的任务文件只是实现证据，其中旧启动提示、状态和流程不再执行；新任务只认本入口。
- `catalog/`：543 个 active Function ID、调用关系、PM ownership 和 Reference Manifest，供 Reviewer/PM 按需查询。
- `source/planning_v2.0/`：旧规划中仍有查阅价值的产品和函数细节，不是执行规则，不进入默认上下文。
- `archive/`：已经落实但仍需追溯当时裁决或证据的历史；完全作废且无追溯价值的内容直接删除。需要历史
  时才通过 [`archive/README.md`](archive/README.md) 精确查找，任何 Role 都不得在默认 intake 中读取。
- 根目录 `reference_projects/`：外部参考源码；不是 XUI 产品代码，也不提交到 XUI Git。

项目 Markdown 文档统一放在 `docs/`（仓库平台要求的根目录文件除外）；根目录不新建第二套项目文档入口。

## 当前状态

高层 current 状态读 [`core/STATUS.md`](core/STATUS.md)，并在使用前按唯一启动链查询 fresh 事实。旧
Reviewer 沙盘、Repository Intake、旧队列和扩容方案均为按需证据，通过
[`archive/README.md`](archive/README.md) 的索引定位，不进入启动上下文。

## 文档与实现约定

1. 用户重要要求在同一轮增量合并到 `user/USER_REQUIREMENTS.md`；产品行为和动态状态分别只更新其 owning
   canonical，不在多个 current 文件大段复制。原始表达由 `USER_DIALOGUE.md` 路由到历史数据，任何 Role
   不默认通读原始对话。
2. 所有 Role 都对文档整理负责：在自己的 ownership 和允许路径内维护 current、route/index、历史迁移与
   交接；发现跨 ownership 问题时提交精确位置和所需修改给 owning Role，不得静默忽略，也不得借文档
   责任扩大修改权限。日常发现重复、错误、已失效或完全无用内容时立即整理：仍需追溯且已落实的证据才
   进入 archive，完全作废且无追溯价值的内容直接删除。具体分工见
   [`core/DELIVERY.md`](core/DELIVERY.md#文档责任)。
3. Supervisor 创建 Reviewer/PM、PM 创建 Worker 时，必须显式提醒下级承担文档整理责任和上述正式 Role
   多用户环境要求；启动提示清单
   统一按 [`core/DELIVERY.md`](core/DELIVERY.md#模型session-与工作区) 执行，不在各入口重复定义。
4. 文档说明是主要协作机制，不设置脚本式硬 gate；工具只能作为可选便利，不能替代模型判断。
5. Reference 按具体功能问题使用，不为每个 PM 机械分配仓库，也不一次性拉取全部源码。
6. 测试采用证明当前明确功能的最小、最简集合，不做与功能无关的测试、覆盖率工程或形式 Gate。安全仅保留直接影响功能开发与正确性的最低边界：凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复；其余安全、攻击防御、合规和审计专项一律不做。代码必须以最少且清晰的实现保持主业务链路自洽、调用正确、数据闭环；禁止无需求抽象、配置、扩展机制和过度防御。
7. 用户的重要新增或纠正必须同轮保全原始表达，并把有效含义同步到唯一 owning canonical；Reminder 只留
   短消费点，不再复制要求或状态正文。禁止每轮重读全部原始对话后再做全量分离。
8. current 文档缺失、冲突、歧义或与 fresh 事实不一致时，不自行补造产品含义；按
   Worker → PM → Supervisor 或 Reviewer → Supervisor 上报，由 Supervisor 向用户确认关键业务裁决。
## Codex 启动语句

```text
读取 docs/README.md。你是 Supervisor。严格走唯一启动链，以 fresh Role/Git/GitHub/代码事实接手；创建合适的 Reviewer/PM，由 PM 创建和管理 Worker、完成普通产品 PR 的验收、返修、合并与收口。你只核对高层生命周期，不直接管理 Worker、实现、终验、返修或合并。不要递归读取全部文档。
```
