# XUI 文档入口

所有新 Codex/Agent 会话从这里开始。先识别角色，再沿对应路由读取；不要递归加载整个 `docs/`。

## 唯一启动链

所有正式 Role 每次新建或恢复都只按以下顺序启动，其他文档不得另建或改写启动链：

1. 读本文件；
2. 读 [`user/USER_REQUIREMENTS.md`](user/USER_REQUIREMENTS.md) 当前有效要求；
3. 读 [`user/USER_DIALOGUE.md`](user/USER_DIALOGUE.md) 原始对话索引，不默认展开原文；
4. 读 [`archive/README.md`](archive/README.md) 历史索引，不默认展开历史；
5. 进入下表对应的 Role route；
6. 读取该 route 指定的 Role 专属 current 文档；
7. 重新查询当前 Session/Role、Git、GitHub 和实际代码事实，再开始判断或执行。

## 正式 Role 账号与 Codex 环境锁

XUI 允许多个 Linux 账号共同开发；每个账号保留自己的 HOME、Codex HOME、配置、认证和 token。用户启动
新 Supervisor 时可以选择任一账号及其 Codex 环境，项目 Role 不预先绑定固定用户名。Supervisor 一旦在
某个账号的 Codex 环境中启动，该账号与 Codex 环境立即锁定本 Supervisor 的整条正式 Role 链。此后
Supervisor 创建 Reviewer/PM、PM 创建 Worker，以及恢复、替换或 handoff 这些 Session，都必须继续使用
Supervisor 所在账号自己的 Codex 环境。只有用户明确在另一账号的 Codex 环境中启动新的 Supervisor，才
重新确定环境锁。

“root 级”只表示完成工作所需的系统权限能力，不是共享账号或 Codex 环境身份。普通账号通过完全访问、
`sudo` 或等效方式取得 root 权限时，仍使用该账号自己的 HOME、Codex HOME、配置、认证和 token，不得因此
切换到 `/root` 或其他账号的 Codex 环境。禁止因为其他保存项目路径也叫 `/work/xui`，就在 `root`、`capi`、
`wcyws` 等账号环境之间任选或代派。创建者必须先核对目标项目的账号、HOME、Codex HOME、cwd/worktree、
权限和 baseline；任一不符即视为启动失败，归档错误 Session 后在正确账号环境新建，不读取或继承错误
环境的 worktree/未核验状态。

索引目标只在当前任务相关、摘要不足、追溯明确证据或解决事实冲突时精确读取；禁止默认通读历史、
`docs/` 或 541 个 Function。启动后的 Role/Session、职责、并发和交付规则统一以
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
- `catalog/`：541 个 Function ID、调用关系、PM ownership 和 Reference Manifest，供 Reviewer/PM 按需查询。
- `source/planning_v2.0/`：用户最初提供的完整规划，作为细节事实库，不进入默认上下文。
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
   环境锁；启动提示清单
   统一按 [`core/DELIVERY.md`](core/DELIVERY.md#role-模型与-session-生命周期) 执行，不在各入口重复定义。
4. 文档说明是主要协作机制，不设置脚本式硬 gate；工具只能作为可选便利，不能替代模型判断。
5. Reference 按具体功能问题使用，不为每个 PM 机械分配仓库，也不一次性拉取全部源码。
6. 测试采用证明当前明确功能的最小、最简集合，不做与功能无关的测试、覆盖率工程或形式 Gate。安全仅保留直接影响功能开发与正确性的最低边界：凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复；其余安全、攻击防御、合规和审计专项一律不做。代码必须以最少且清晰的实现保持主业务链路自洽、调用正确、数据闭环；禁止无需求抽象、配置、扩展机制和过度防御。
7. 用户的重要新增或纠正必须同轮保全原始表达，并增量同步主题压缩要求、Supervisor 摘要和真实状态；
   禁止每轮重读全部原始对话后再做全量分离。
8. current 文档缺失、冲突、歧义或与 fresh 事实不一致时，不自行补造产品含义；按
   Worker → PM → Supervisor 或 Reviewer → Supervisor 上报，由 Supervisor 向用户确认关键业务裁决。
9. 仅当用户明确启用 Zcode 工作时，才读取并执行
   [`core/ZCODE_COLLABORATION.md`](core/ZCODE_COLLABORATION.md)；本入口不复制其协议。

## Codex 启动语句

```text
读取 docs/README.md。你是 Supervisor。严格走唯一启动链，以 fresh Role/Git/GitHub/代码事实接手；创建合适的 Reviewer/PM，由 PM 创建和管理 Worker、完成普通产品 PR 的验收、返修、合并与收口。你只核对高层生命周期，不直接管理 Worker、实现、终验、返修或合并。不要递归读取全部文档。
```
