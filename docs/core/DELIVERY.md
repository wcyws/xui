# XUI Role 与交付规则

本文件只定义正式 Role、Session、责任、并发和交付边界。启动顺序只在
[`docs/README.md`](../README.md#唯一启动链) 定义；PM 领域见
[`PM_INDEX.md`](../routes/PM_INDEX.md)，产品和技术合同见 [`PRODUCT.md`](PRODUCT.md) 与
[`ARCHITECTURE.md`](ARCHITECTURE.md)，动态状态见 [`STATUS.md`](STATUS.md) 和 fresh Git/GitHub/代码事实。

## 角色与责任

| Role | 创建对象 | 负责 | 不负责 |
|---|---|---|---|
| Supervisor | Reviewer、PM | 用户沟通、承接并记录用户裁决、向用户澄清产品方向、高层 current、跨 PM 依赖、Role 生命周期和全局路由一致性 | 自行决定关键产品行为、Worker 管理、领域实现、普通代码终验/返修/合并 |
| Reviewer | 无 | 一次性全局分析、冲突与漂移检查；获授权时集成文档 | PM 日常管理、普通 PR 审批、产品实现 |
| PM | 自己唯一的 Active Worker | 领域拆解、Worker 全生命周期、实现验收、普通产品 PR 合并、领域 current/文档清理 | 其他 PM 状态、把 Worker或领域文档管理上交 Supervisor |
| Worker | 无正式下级 | 一个 Function 或最小内聚任务、最小验证、任务证据和允许路径内文档 | PM tracking、全局 current、其他领域、Zcode 管理 |

用户只与 Supervisor 对话。所有真实 blocker 都按 Worker → PM → Supervisor 或 Reviewer → Supervisor
提交短证据；普通工具、环境和实现选择由 owning Role 解决。只有改变产品方向、关键业务行为或授权范围的
事项才由 Supervisor 询问用户。

## 模型、Session 与工作区

| Role | 模型 | Reasoning | 创建者 |
|---|---|---|---|
| Supervisor | `gpt-5.6-sol` | `medium` | 用户或当前 Supervisor |
| Reviewer | `gpt-5.6-sol` | `medium` | Supervisor |
| PM | `gpt-5.6-sol` | `medium` | Supervisor |
| Worker | `gpt-5.6-luna` | `max` | 所属 PM |

- 每次 Reviewer 调用、每个 Worker 新任务、继任 Supervisor、replacement 或跨领域指派都必须创建独立正式 Session。只有同一 PM 在同一领域生命周期内可连续管理多个 Worker而不重建 PM Session；旧 Session 不改派为别的 Role 或领域。
- 本表只适用于 XUI；模型或 reasoning 变更必须由用户明确指定。PM Session 的创建、保留、结束和重建由 Supervisor 按领域连续性、任务和上下文质量决定。
- 正式 Session 必须由创建流程生成、独立可见且可恢复。Subagent 只是 Session 内辅助单元，不受正式 Role 的固定模型/Session 创建限制；Worker 也可调用自己的 Subagent。Subagent 不能冒充正式 Role、绕过并发/Active Worker 限制、接管 ownership 或替代持久交接。
- 创建者在启动提示中写明：唯一启动链、Role route（Worker 使用 PM 给出的 task 文件）、权属 current、允许路径、文档整理责任、冲突上报链，以及需要 fresh 核验的 Session/Git/GitHub/catalog/代码事实。历史仅在任务确需时点名读取，不能让提示词成为唯一状态源。
- 新 Session 使用创建流程实际分配的 cwd/worktree 和完全访问。创建者必须对每个正式 Role fresh 核验 task/session ID、模型/reasoning、真实用户/uid、HOME、CODEX_HOME、filesystem/approval、cwd/worktree、branch/baseline 和 GitHub 认证；失败不算 Active。
- 正式 Role 只在自己的 assigned worktree 实现或切分支；只有 Session 本身明确分配到 `/work/xui` 时才可在那里写入。职责需要时可对共享树做 fresh 只读核验；PM 可检查并在干净收口后回收自己 Worker 的 worktree，Supervisor 只查 worktree metadata、不进入或读取 Worker diff。不得进入、切换、实现或清理不属于自己的其他 Role worktree，也不得使用其他 Linux 用户的 Codex 状态。
- root 表示当前 Linux 用户具备系统权限，不表示切换 Linux root 用户。保留当前用户自己的 `HOME`、`CODEX_HOME`、配置、认证和 token。
- 缺少编译器、运行时、系统包、CLI 或普通权限时由 owning Role 在当前用户环境内处理，不上报为产品 blocker；只记录影响复现的环境变更。
- token/credits/usage 不可用不是项目 blocker：保留原 Session、worktree 和分支，不归档、不替换、不跨用户。用户发送“继续”即表示同用户额度恢复，直接续跑。
- Supervisor 正式交接先把 current 与 fresh Git/GitHub/Role 事实持久化，再创建继任者。创建成功后，前任立即停止新增
  调度和继续执行、保持可见；继任者 fresh 接管后直接归档前任。

## 生命周期事实

- 只有正式 Session 独立可见、可恢复且为 Active 才计为 Active；worktree、进程、branch、PR 或文档文字不能替代。
- PM 创建 Worker 后核验 task/session ID、模型/reasoning、权限、cwd/worktree、branch 和 baseline。启动未 materialize、prompt conflict、`stopped` 或 `systemError` 都是失败：保全现场，更新 PM current/tracking，不创建第二个 Worker；token 例外按上节等待。
- 等待 Worker 必须 bounded wait；超时或工具错误后 fresh 查询正式 Session 终态，不能把未返回、worktree diff 或运行进程猜成进度。
- PM 是 Worker 的唯一控制者，负责联系、继续、返修、停止、恢复、替换和验收。Supervisor 只接收 PM 短证据包并管理 PM lifecycle。
- PM 在 Worker 完成并收口后归档自己创建的 Worker；token/credits 等待时保留原 Session，不归档。
- PM 未汇报且 Session 已停止或不可见时，Supervisor 保全 branch/worktree/Issue 并恢复或替换 PM；恢复后的 PM 处理 Worker，Supervisor 不越级。
- Supervisor 上下文污染开始影响判断时，冻结新调度，等待已派 PM 返回，持久化 current 后创建继任
  Supervisor；只有确需追溯的已落实证据才同步 history。继任者创建成功后，前任停止继续执行并保持可见；
  接管确认后由继任者归档前任。

## 并发与选择任务

- 正常运行时 Codex 正式 Session 总数最多 5：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`；Reviewer 也占额度。正式 Supervisor 换届窗口允许旧/新两个 Supervisor 短暂重叠，二者都计入 5 个槽；前任仅保持可见，不再执行或创建 Reviewer/PM/Worker。继任者 fresh 接管并归档前任后恢复单 Supervisor。
- 并发前核对 owned paths、共享合同、migration、router 和 provider/consumer 依赖；共享合同只有一个落盘负责人。
- 唯一 PM 列表和领域路由见 [`PM_INDEX.md`](../routes/PM_INDEX.md)。任务选择从 [`STATUS.md`](STATUS.md)、active catalog、fresh Issue/PR/branch、代码和真实调用边恢复，不在本文件保存静态 Wave、推荐下一项或技术链路。
- Worker 默认一个 Function；只有不可分离的 encode/decode、constructor+validate 或必须一起编译的薄 adapter 才组成最小内聚任务。
- Zcode 不占 Codex Session/Worker 槽。PM 只在正常领域工作中投递短小、非下一步依赖且路径隔离的任务，随后继续 Codex 主线；返回项仅在自然节点由 owning/integrating PM 异步回收。没有 PM 额度或存在冲突时停放 Zcode，Codex 不等待、不让路；完整协议只认 [`ZCODE_COLLABORATION.md`](ZCODE_COLLABORATION.md)。普通 Worker 不读取或管理 Zcode。

## 实现与验收

- 先理解业务目标、代码结构、调用关系和影响范围；信息不足时建立最小假设并用代码或运行事实验证。
- 使用最小改动保持现有架构和风格。不得新增无需求抽象、配置、扩展机制、防御层、重试、异常包装或低概率兜底。
- 默认不允许 workaround、备用流程或降级实现。只有用户或冻结产品合同明确授权时才能保留，并精确记录范围和退出条件。
- 普通 CRUD/adapter 使用最小编译、smoke 或调用方证据；关键状态行为使用证明核心转换的针对性测试。不扩张无关覆盖率、安全审计或形式化测试工程。
- 完成前核对调用链、数据流、失败语义、允许路径和下游消费；不能由 diff、代码或最小运行证据证明时不得声明完成。

## GitHub 与汇报

具体 Issue、branch、PR 和回收规则见 [`GITHUB.md`](GITHUB.md)。

- Worker → PM：Function IDs、commit/PR、修改路径、验证结果和遗留项。
- PM → Supervisor：branch/commit 或 PR、领域 current 变化、可复查验证、依赖和 blocker。
- Reviewer → Supervisor：全局结论、冲突、漂移及 owning Role。
- Supervisor → 用户：产品能力、关键决定、阻塞和下一步，不汇报逐函数流水。

## 文档责任

共同流程只在本节定义，Role route 只补充本 Role 特有动作：

1. **定位**：先确认本 Role 的 owning canonical、允许路径和当前检查点，用 fresh 代码、Git/GitHub 与 Role
   事实核对内容；同一事实只选一个 canonical 展开，其他位置只留短摘要和链接。
2. **整理**：current 只保留仍会消费的职责、能力、Active task/Worker、真实依赖/blocker 和下一步；合并
   重复表达，直接删除完全作废、错误或无用内容，不把旧段落移到顶部继续累积。
3. **收口**：同步本 Role 权属的 current 与本任务证据；只有导航关系实际变化才改 route/index。已落实且
   仍需追溯当时裁决或证据的内容才进 archive，Git/Issue/PR 足以恢复的普通 lifecycle 不另存历史。
4. **交接**：跨 ownership 问题只提交精确路径、冲突事实、影响和 owning Role；文档责任不扩大修改权限。
5. **核验**：创建者或上级 Role 在 lifecycle 收口时检查实际文件和链接，不能以启动提示写过责任或下级
   口头声称完成代替。

| Role | 权属输出 | 最低检查点 |
|---|---|---|
| Supervisor | 用户裁决、高层 current、全局入口和路由 | 换届前；Reviewer/PM 收口时核验下级实际结果 |
| Reviewer | 本次结论、漂移清单及 owning Role；获授权时才集成允许路径 | 最终返回或文档 PR 前 |
| PM | 自己的 README、tracking 和领域文档；README 是领域唯一 current，不创建 `PLAN.md` | Worker 启动/验收、Function 收口和 PM 交接前 |
| Worker | 自己的 task 文件及允许路径内实现/验证证据 | Ready handoff 前 |

已关闭 Worker 文件仅作实现证据，其中旧启动、Role、Session、Zcode 或 lifecycle 指令全部失效。原始用户
表达按 [`USER_DIALOGUE.md`](../user/USER_DIALOGUE.md) 的索引精确路由保存，但不自动成为 current；现行
规则只认 `USER_REQUIREMENTS.md`、`PRODUCT.md` 和相应 owning current。

普通产品 PR 由 integrating PM 合并并同步关闭 Issue、回收 Worker/branch/worktree。Supervisor 只核对高层闭环。
