# XUI 文档入口

所有新 Codex/Agent 会话从这里开始。先识别角色，再沿对应路由读取；不要递归加载整个 `docs/`。

## 角色路由

| 角色 | 下一份文档 | 主要职责 |
|---|---|---|
| Supervisor | [`routes/SUPERVISOR.md`](routes/SUPERVISOR.md) | 长期、轻量、面向用户；保存要求、维护产品方向和高层状态、协调 PM、按需调用 Reviewer |
| Reviewer | [`routes/REVIEWER.md`](routes/REVIEWER.md) | 阶段性全局分析；检查框架、PM 边界、Wave、跨 PM 接口和 Reference 使用，结论后退出 |
| PM | [`routes/PM_INDEX.md`](routes/PM_INDEX.md) | 找到自己的领域 README；负责本领域拆解、Worker 指导、集成和交接 |
| Worker | PM 提供的 `docs/pm/<PM>/workers/<task>.md` | 实现一个函数或一个不可再拆的最小内聚任务，完成后退出 |

Reviewer 不是长期审批层，也不是每个 PM 的第二角色。PM 自己审阅 Worker。

## 文档分层

- `user/`：用户要求主题汇总和 Supervisor 防漂移摘要。
- `core/`：当前产品、架构、开发划分、Reference、状态和沙盘结论。
- `routes/`：角色入口。
- `pm/`：18 个领域工作包；每个 PM 默认只读自己的 README。
- `catalog/`：541 个 Function ID、调用关系、PM ownership 和 Reference Manifest，供 Reviewer/PM 按需查询。
- `source/planning_v2.0/`：用户最初提供的完整规划，作为细节事实库，不进入默认上下文。
- `archive/`：被替代内容，只用于历史追溯。
- 根目录 `reference_projects/`：外部参考源码；不是 XUI 产品代码，也不提交到 XUI Git。

## 当前状态

读取 [`core/STATUS.md`](core/STATUS.md)。早期阶段性 Reviewer 沙盘见 [`core/READINESS.md`](core/READINESS.md)，Repository Intake 与 P0 裁决见 [`core/REVIEW_2026-08-07.md`](core/REVIEW_2026-08-07.md)，Zcode 五条已返回 repository stacks 的 intake 结论见 [`core/REVIEW_2026-08-13_ZCODE_STACKS.md`](core/REVIEW_2026-08-13_ZCODE_STACKS.md)，非阻塞 Zcode 长批次候选与 Reserve 见 [`core/REVIEW_2026-08-13_ZCODE_SIDECAR_BACKLOG.md`](core/REVIEW_2026-08-13_ZCODE_SIDECAR_BACKLOG.md)，高并发低可靠 Zcode 的最终扩容与强化验收方案见 [`core/REVIEW_2026-08-16_ZCODE_SCALE_STRATEGY.md`](core/REVIEW_2026-08-16_ZCODE_SCALE_STRATEGY.md)。Wave 1 首批已落地 HTTP common、Node install、Neutral IR、最小 Bundle contract 和 Web shell；当前按真实 main 依赖选择 Wave 2 最小任务，以 [`core/STATUS.md`](core/STATUS.md) 为当前事实。

## 运行约定

1. 用户重要要求在同一轮合并到 `user/USER_DIALOGUE.md`，并同步 Supervisor 摘要和真实状态。
2. Supervisor 保持轻量；完整拆分与跨域分析交给阶段性 Reviewer。
3. PM 路由最多三级：本文件 → `PM_INDEX.md` → 自己的 README。
4. PM 同时聚焦一个 Active Worker；Worker 默认一个函数，必要时可是一组不可分割的最小函数任务。
5. 文档说明是主要协作机制，不设置脚本式硬 gate；工具只能作为可选便利，不能替代模型判断。
6. Reference 按具体功能问题使用，不为每个 PM 机械分配仓库，也不一次性拉取全部源码。
7. 测试采用证明当前明确功能的最小、最简集合，不做与功能无关的测试、覆盖率工程或形式 Gate。安全仅保留直接影响功能开发与正确性的最低边界：凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复；其余安全、攻击防御、合规和审计专项一律不做。代码必须以最少且清晰的实现保持主业务链路自洽、调用正确、数据闭环；禁止无需求抽象、配置、扩展机制和过度防御。
8. 用户的重要新增或纠正必须在同一轮同步到完整对话、Supervisor 摘要和真实状态。
9. 活动正式 Session 总数最多 5 个并包含 Supervisor：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`。两条 PM/Worker 链只有在 owned paths、共享契约和直接依赖不冲突时才可并行；详细规则见 [`core/DELIVERY.md`](core/DELIVERY.md)。
10. GitHub Issue/PR 是正式开发追踪与审计记录，但不构成脚本式硬 Gate；详细规则见 [`core/GITHUB.md`](core/GITHUB.md)。
11. 所有 Role 在各自 Linux 开发容器内以 root 最高权限工作，并保留各自 Codex HOME、配置、认证和 token。功能需要时可自行安装/删除包、调整系统设置和修复环境，无需用户批准；普通权限或开发环境问题不得阻塞项目。
12. 所有 Role 严格遵守唯一入口和角色路由，并阶段性整理各自权属文档；允许分层、去重和压缩，但不得丢失要求、事实、裁决、边界、Function/接口、证据、状态、阻塞、技术债或交接。整理后的文档必须让新 AI 能快速定位权威来源、恢复任务且不漂移；Supervisor 负责全局路由与一致性。
13. Supervisor 发现自身历史上下文已经明显过多并开始妨碍当前需求理解时，必须停止新调度，先把用户要求、Git/GitHub、活动 Role、阻塞和下一步写入持久文档，再主动结束当前 Supervisor，由用户创建新的 Supervisor Session；不得带着已污染上下文继续推进。PM Session 的创建、保留、结束和重建仍由 Supervisor 控制，Worker 生命周期仍由所属 PM 控制。
14. Zcode 分流启用时，双方按 [`core/ZCODE_COLLABORATION.md`](core/ZCODE_COLLABORATION.md) 通过 GitHub mailbox 异步批次交接；用户每轮只新建一个 Zcode 主对话，Zcode 本体在其中担任 Run Coordinator 并创建按任务/检查轴隔离的一次性 subagent，不使用 Codex 正式 Role/Session 体系。`zcode_docs` 只保留在 Zcode mailbox 分支，不成为第二文档入口，也不合入 `main`。

## Codex 启动语句

```text
读取 docs/README.md。你是 Supervisor。以 docs/core/STATUS.md、真实 main 代码和 GitHub 状态接手；按当前依赖派遣合适的 Reviewer/PM/Worker 链，由正式 Role 完成验证、返修和合并后再调度下一条。不要递归读取全部文档。
```
