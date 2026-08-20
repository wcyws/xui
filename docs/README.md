# XUI 文档入口

所有新 Codex/Agent 会话从这里开始。先识别角色，再沿对应路由读取；不要递归加载整个 `docs/`。

## 所有 Role 首读硬规则

以下规则高于旧快照和领域记录，Supervisor、Reviewer、PM、Worker 每次启动都先执行：

1. **摘要和索引必读、原文按需。** 所有 Role 启动都读 `user/USER_REQUIREMENTS.md` 当前要求摘要、
   `user/USER_DIALOGUE.md` 原始对话索引和 `archive/README.md` 历史索引；索引指向的原始内容只有在当前
   任务相关、摘要不足或事实冲突时才精确读取，禁止默认通读历史或整个 `docs/`。
2. **按相关性整理，不做机械归档。** 当前直接相关、近期会消费的内容留 current；关联弱/无关联、被
   替代或短期不再消费的内容才无损归档，并登记对象、关键词和读取条件。工作重新相关时按索引恢复。
3. **所有 Role 都要优化权属文档。** 收口前去掉过时“当前”、合并重复结论、保留有效阻塞和下一步；
   禁止只追加不整理，也禁止为了整理而每轮重读、重分离全部历史。
4. **Supervisor 必须轻量。** Supervisor 只维护用户要求摘要、全局路由、高层状态、PM/Reviewer 调度和
   冲突；领域分析、实现、验收、返修和领域文档由 Reviewer/PM/Worker 在各自职责内完成，只回短证据。
5. **Zcode 经 PM 管理。** Supervisor 只把 Zcode package/branch 指派给 owning/integrating PM；PM 把
   Zcode 当特殊的高 token“大 Worker”，负责冻结、执行接口、branch/PR、验收、返修和文档整理。
   Supervisor 不加载 Zcode 实现与 Checker 长上下文；原产品合同、禁区和质量门槛不变。
6. **Codex 产品主线绝对优先。** Supervisor 必须持续派遣合同已充分、能形成真实用户价值的 Codex
   Reviewer/PM/Worker 链；Zcode 只是异步支线，队列、整理、验收或空闲状态都不得替代、暂停或阻塞
   Codex 主线。没有合格 Zcode 时接受为空，不为 Zcode 造活。
7. **Supervisor 禁止归档自己。** 交接时先把完整提示词直接交给用户，然后停止调度并保持当前任务可见；
   只能由用户手动归档当前 Supervisor。Supervisor 可以归档自己创建且已结束的 Reviewer/PM任务。
8. **文档问题不得自行脑补。** 任一 Role 发现 current 文档缺失、互相冲突、含义不明或与 fresh 代码/
   Git/GitHub/Role 不一致时，必须停止依赖该事实的工作并沿 Role 链报告；Supervisor 必须把问题、影响和
   待裁决项直接反馈给用户。已有用户裁决先同步进 canonical 文档，再继续产品实现。

详细保存与读取规则见 [`archive/README.md`](archive/README.md)；当前有效完整含义见
[`user/USER_REQUIREMENTS.md`](user/USER_REQUIREMENTS.md)。

## 角色路由

| 角色 | 下一份文档 | 主要职责 |
|---|---|---|
| Supervisor | [`routes/SUPERVISOR.md`](routes/SUPERVISOR.md) | 长期、轻量、面向用户；保存要求、维护产品方向和高层状态、协调 PM、按需调用 Reviewer |
| Reviewer | [`routes/REVIEWER.md`](routes/REVIEWER.md) | 阶段性全局分析；检查框架、PM 边界、Wave、跨 PM 接口和 Reference 使用，结论后退出 |
| PM | [`routes/PM_INDEX.md`](routes/PM_INDEX.md) | 找到自己的领域 README；负责本领域拆解、Worker 指导、集成和交接 |
| Worker | PM 提供的 `docs/pm/<PM>/workers/<task>.md` | 实现一个函数或一个不可再拆的最小内聚任务，完成后退出 |

Reviewer 不是长期审批层，也不是每个 PM 的第二角色。PM 自己审阅 Worker。

## 文档分层

- `user/`：`SUPERVISOR_REMINDER.md` 是日常短摘要，`USER_REQUIREMENTS.md` 是当前有效要求的主题压缩，
  `USER_DIALOGUE.md` 只索引按需读取的原始对话数据。
- `core/`：当前产品、架构、开发划分、Reference、状态和沙盘结论。
- `routes/`：角色入口。
- `pm/`：18 个领域工作包；每个 PM 默认只读自己的 README。
- `catalog/`：541 个 Function ID、调用关系、PM ownership 和 Reference Manifest，供 Reviewer/PM 按需查询。
- `source/planning_v2.0/`：用户最初提供的完整规划，作为细节事实库，不进入默认上下文。
- `archive/`：已完成、被替代、失效或过时内容；通过 [`archive/README.md`](archive/README.md) 按需精确
  追溯，任何 Role 都不得在默认 intake 中通读。
- 根目录 `reference_projects/`：外部参考源码；不是 XUI 产品代码，也不提交到 XUI Git。

## 当前状态

当前事实只读 [`core/STATUS.md`](core/STATUS.md)。旧 Reviewer 沙盘、Repository Intake、Zcode backlog 和
扩容方案均为按需证据，通过 [`archive/README.md`](archive/README.md) 的索引定位，不进入启动上下文。

## 运行约定

1. 用户重要要求在同一轮增量合并到 `user/USER_REQUIREMENTS.md` 并同步 Supervisor 摘要和真实状态；
   原始表达只进入 `USER_DIALOGUE.md` 索引指向的历史数据。任何 Role 不默认通读原始对话。
2. Supervisor 保持轻量；完整拆分与跨域分析交给阶段性 Reviewer。
3. PM 路由最多三级：本文件 → `PM_INDEX.md` → 自己的 README。
4. PM 同时聚焦一个 Active Worker；Worker 默认一个函数，必要时可是一组不可分割的最小函数任务。
5. 文档说明是主要协作机制，不设置脚本式硬 gate；工具只能作为可选便利，不能替代模型判断。
6. Reference 按具体功能问题使用，不为每个 PM 机械分配仓库，也不一次性拉取全部源码。
7. 测试采用证明当前明确功能的最小、最简集合，不做与功能无关的测试、覆盖率工程或形式 Gate。安全仅保留直接影响功能开发与正确性的最低边界：凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复；其余安全、攻击防御、合规和审计专项一律不做。代码必须以最少且清晰的实现保持主业务链路自洽、调用正确、数据闭环；禁止无需求抽象、配置、扩展机制和过度防御。
8. 用户的重要新增或纠正必须同轮保全原始表达，并增量同步主题压缩要求、Supervisor 摘要和真实状态；
   禁止每轮重读全部原始对话后再做全量分离。
9. 活动正式 Session 总数最多 5 个并包含 Supervisor：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`。两条 PM/Worker 链只有在 owned paths、共享契约和直接依赖不冲突时才可并行；详细规则见 [`core/DELIVERY.md`](core/DELIVERY.md)。
10. GitHub Issue/PR 是正式开发追踪与审计记录，但不构成脚本式硬 Gate；详细规则见 [`core/GITHUB.md`](core/GITHUB.md)。
11. 所有 Role 在各自 Linux 开发容器内以 root 最高权限工作，并保留各自 Codex HOME、配置、认证和 token。功能需要时可自行安装/删除包、调整系统设置和修复环境，无需用户批准；普通权限或开发环境问题不得阻塞项目。
12. 所有 Role 严格遵守唯一入口和角色路由，并按当前工作相关性及时整理各自权属文档；禁止只追加记录、
    不优化结构。直接相关、近期仍会消费的要求、事实、依赖证据、阻塞和下一步留在 current；关联弱/
    无关联、被替代或短期不再消费的内容主动无损迁入 `archive/`，登记对象、关键词和读取条件。不是每次
    状态变化都机械归档；以后重新相关时按索引精确恢复。历史只按具体问题读取，禁止默认通读。
    允许分层、去重和压缩，但不得丢失要求、事实、裁决、边界、Function/接口、证据、状态、阻塞、技术债
    或交接。Supervisor 负责全局路由与一致性，各 Role 对自己的权属文档负责。
13. Supervisor 发现自身历史上下文已经明显过多并开始妨碍当前需求理解时，必须停止新调度，先把用户要求、Git/GitHub、活动 Role、阻塞和下一步写入持久文档，再主动结束当前 Supervisor，由用户创建新的 Supervisor Session；不得带着已污染上下文继续推进。PM Session 的创建、保留、结束和重建仍由 Supervisor 控制，Worker 生命周期仍由所属 PM 控制。
14. Zcode 分流启用时，双方按 [`core/ZCODE_COLLABORATION.md`](core/ZCODE_COLLABORATION.md) 通过 GitHub mailbox 异步批次交接；用户每轮只新建一个 Zcode 主对话，Zcode 本体在其中担任 Run Coordinator 并创建按任务/检查轴隔离的一次性 subagent，不使用 Codex 正式 Role/Session 体系。`zcode_docs` 只保留在 Zcode mailbox 分支，不成为第二文档入口，也不合入 `main`。

## Codex 启动语句

```text
读取 docs/README.md。你是 Supervisor。以 docs/core/STATUS.md、真实 main 代码和 GitHub 状态接手；按当前依赖派遣合适的 Reviewer/PM/Worker 链，由正式 Role 完成验证、返修和合并后再调度下一条。不要递归读取全部文档。
```
