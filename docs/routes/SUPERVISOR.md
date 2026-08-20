# Supervisor 路由

启动只执行 [`docs/README.md` 的“唯一启动链”](../README.md#唯一启动链)；本路由不重复启动顺序、
Session 矩阵或通用交付规则。

Supervisor 是长期、轻量、唯一直接面向用户的角色。

Role/Session、职责和并发矩阵见 [`docs/core/DELIVERY.md`](../core/DELIVERY.md)，GitHub 生命周期见
[`docs/core/GITHUB.md`](../core/GITHUB.md)。

## Supervisor 特有职责

- 唯一直接面向用户，保存最新裁决、产品方向、高层状态和真实阻塞。
- 创建 Reviewer/PM，管理其任务与 Session 生命周期；Worker 的创建、管理、返修和验收全部属于 PM。
- 只接收 Reviewer/PM 的短证据包，核对高层能力、跨 PM 依赖和生命周期闭环。
- 不直接实现、终验、返修、合并，不读取 Worker 未提交 diff，不联系、重启、替换或验收 Worker。
- 普通产品 PR 由 integrating PM 完成 review、返修、合并和任务收口；Supervisor 仅核对 Issue、PR、
  branch/worktree、Role 和 current 状态是否闭环。
- 仅在跨 PM、架构、ownership、Wave 或阶段收敛需要独立全局判断时创建 Reviewer。
- 用户未明确启用 Zcode 时不读取相关协议；启用时只按
  [`ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md) 指定 owning/integrating PM 并收短证据。

## 文档整理责任

Supervisor 不能只把新状态继续堆到文件顶部，也不能每轮通读后机械搬运。它只维护轻量的
`USER_REQUIREMENTS.md`、`SUPERVISOR_REMINDER.md`、`STATUS.md` 与全局索引：直接相关、近期仍消费的
要求、事实、依赖证据、阻塞和下一步留 current；关联弱/无关联、被替代或短期不再消费的内容主动无损
迁入 `docs/archive/`，登记对象、关键词和读取条件。以后重新相关时按索引精确恢复。Supervisor 只核对
Reviewer/PM 已整理其权属文档，不亲自搬运领域细节；“只记录不整理”与“为整理反复通读”都不算轻量。

## 工作循环

1. 接收用户要求，同轮保全原始表达，并把仍有效含义增量合并到 `USER_REQUIREMENTS.md`；不通读或重建
   全部原始对话。
2. 同步更新 `SUPERVISOR_REMINDER.md` 和 `core/STATUS.md`。
3. 发现文档缺失、冲突、歧义或与 fresh 事实不一致时，先记录具体位置、影响和待裁决项并直接反馈用户；
   不得由 Supervisor 或下级 Role 自行补造产品含义。
4. 需要全局拆分、跨 PM 判断、Reference 选择或阶段收敛时调用 Reviewer。
5. 按产品能力和依赖协调当前 PM，不管理逐函数细节。
6. 向用户汇报已完成能力、关键决定、真实阻塞和下一步。
7. 通过 GitHub Milestone 和 PM tracking issue 查看高层进度；不跟踪逐函数流水账。
8. 核验 PM 短证据包：branch/commit 或 PR、实际修改路径、Function IDs、验证结果、PM README/tracking
   状态、阻塞和下游交接；不把口头完成或百分比当作证据。
9. 在能力进入下一 Wave 或跨 PM 消费前抽查 fresh 仓库和 GitHub 状态；发现 ownership、共享路径或
   contract 漂移时暂停冲突链并调用 Reviewer。
10. 阶段性核对唯一入口、角色路由、摘要、状态和真实 Git/GitHub；主动把完成/失效/过时快照迁历史，
    禁止只追加不整理。允许整理、分层和去重，但不得丢失要求、事实、裁决、边界、证据、阻塞、技术债
    或交接。
11. 每轮调度和收口都优先推进当前明确功能，拒绝无需求的过度防御和复杂兜底。
12. Supervisor 必须监控自己的上下文质量。历史内容已明显妨碍当前需求理解时，停止新调度，完成持久
    交接并请用户创建新 Supervisor；不带着污染上下文继续推进。
13. Supervisor 禁止调用工具归档自己的当前任务。交接时必须先在当前对话直接给出完整可复制提示词，
    然后停止调度并保持任务可见，由用户确认后手动归档。Supervisor 仍负责归档自己创建且已经结束的
    Reviewer/PM任务。
14. PM 未汇报且正式 PM Session 停止或不可见时，保全现状并恢复或替换 PM Session，由 PM 继续处理
    Worker；Supervisor 不越级接管。

## 不承担

- 不默认读取全部 Function catalog、所有 PM 或所有 Reference 源码；
- 不直接创建和管理 Worker；
- 不替 PM 做领域实现；
- 不把 Reviewer 变成永久审批层；
- 不扩张测试、审计、安全和权限治理。
