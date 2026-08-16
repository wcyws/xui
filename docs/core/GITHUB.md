# XUI GitHub 协作与审计

GitHub 仓库：`wcyws/xui`。GitHub 保存开发事实、讨论、代码差异和验证证据，但不建立额外审批层。

正式 Role 的新任务必须使用新 Session。Issue/PR 中需要记录 Role、Session 对应任务和 Function IDs；Subagent 不是 Role，不单独占用 PM/Worker tracking 层级。

Zcode 是独立执行线，不把其 Coordinator/Builder/Checker 冒充本文件的正式 Role。Zcode P 类仍遵守
一 Function ID（或有理由的不可分离最小组）、一 Issue、一 `zcode/*` branch、一独立 worktree、一 PR，
PR target 为 `main`；C/E/M 按 frozen Issue target accepted mailbox。所有 Zcode PR 只由用户自然语言
触发的 Supervisor 接口管理流程处理：普通单 PM 任务由 owning/integrating PM 验收、必要返修并合并；
跨 PM、架构、ownership、阶段收敛或确需独立全局判断时才创建 fresh Reviewer。Supervisor 不亲自终验、
返修或合并。只有预算内、合同有效、风险未升级、未出现重复 root finding 且没有终止接管标记的 finding
才继续使用原 Zcode Issue/PR/branch；预算耗尽、合同失效、风险升级、重复 root finding 或已有终止接管
标记时，PM 在 Issue 记录 Codex ownership并创建 fresh Worker，从交接 exact head 的隔离 worktree继续原 branch/PR，
此后不再计入 Zcode 轮次且不得退回 Zcode。不得另建“修复版”。日常 Supervisor 默认不服务 live 队列且不等待。
终止接管标记的封闭集合以 `ZCODE_COLLABORATION.md` 为准并须有完整接管包。没有 candidate head 的
`frozen-package-invalid` 和 `orphaned-claim` 等可恢复状态不在此集合；它们保持在
`zcode-review/state=blocked` 并按 canonical residue snapshot 路径处理：可确认的同任务残留由 fresh
Builder 接管原 worktree；完整性或 ownership 无法确认时形成终止接管包，不无限 blocked，也不删除、
重置或另建冲突 worktree。`zcode-recovery-integrity-unknown` 接管包可暂为 `head=none`，但须记录 base、原
branch/worktree、status、diff hash 和 commits；owning PM 派 fresh Worker 取得原 worktree ownership，
先形成 preservation commit，之后回到 exact-head 流程。已有 candidate head 或 dirty task residue 且
合同失效影响该实现时必须终止接管。

## 层级映射

- Wave：GitHub Milestone。
- PM：一个长期 tracking issue，记录范围、当前能力、Active Worker、阻塞和下游交接。
- Worker：一个 Function ID 或不可拆最小函数组对应一个 issue。
- 代码变更：一个 Worker 或最小内聚任务对应一个 PR。

PM README/PLAN 与 PM tracking issue 必须互相链接；Worker 文件、issue 和 PR 必须列出相同的 Function IDs。

## Issue 最小内容

- PM 和 Function IDs；
- 用户可见目标或内部能力；
- 输入、输出、直接调用关系和允许路径；
- 完成证据；
- 不在本任务处理的内容；
- 临时变通、未完成项和后续技术债。

创建前先搜索重复 Issue。普通函数任务不需要 Reviewer 审批。

## 分支与 PR

- 分支建议：`pmXX/<function-id>-<slug>`；工程壳任务使用 `pmXX/<task>-<slug>`。
- Zcode 分支固定为 `zcode/<function-id-or-task>-<slug>`，并在 Issue/PR 写明 `task_class=P|C|E|M`、
  exact source base、contract hash、allowlist、oracle、negative controls、verification tier 和 conflict keys。
- 一个正式任务只允许一个实现分支和一个 PR；不得为同一任务额外创建“评审记录”“最终版”“修复版”等旁支。需要修复时继续推送原 PR 分支，确需替换时先关闭旧 PR 并在 Issue 中记录继承关系。
- PR 标题包含 PM 和 Function ID，例如 `[PM05][C10-F01] build VLESS inbound IR`。
- PR 必须关联 Worker issue，并链接 PM tracking issue。
- PR 描述写明变更、原因、完成证据、已知限制、临时变通和技术债。
- PM 负责本领域普通 PR review、返修闭环、Ready handoff 和集成；跨 PM、架构、ownership、阶段收敛或确需独立全局判断时由 Supervisor 创建 fresh Reviewer，结论交 integrating PM 执行。Supervisor 只核对短证据和生命周期收口。跨 PM 契约变更同时通知 provider/consumer PM。
- Reviewer 只处理 ownership、共享架构、Wave 或全局契约冲突，不审批普通 PR。
- 纯评审只在目标 PR 提交 Review/Comment，不创建分支。Reviewer 只有在确实产生必须合入主线的文档或修复时才创建分支，并必须同时创建对应 PR。

## 分支生命周期与回收

GitHub 远端允许长期存在的分支只有：`main`、仍有 Open PR 的任务分支、以及在 tracking issue 明确记录阻塞原因的暂停分支。没有 Open PR、没有阻塞记录且未合入的分支属于孤儿分支。

每个任务按以下状态闭环：

1. **创建**：Issue 已存在；分支记录 Role、任务/Function IDs、基线 commit 和允许路径。
2. **活动**：PM README 与 tracking issue 的 Active Worker/branch/PR 必须一致，且正式 Session 独立可见、可恢复、状态为 `active`；同一 PM 只有一个 Active Worker。worktree、dirty diff、进程、branch 或 Issue/PR 文本不能代替 Session 活动证据。
3. **评审**：评审直接落在原 PR；不得另开只保存评审文字的分支。
4. **结束**：PR 合并或关闭后，同一轮更新 Issue/PM 状态并停止对应 Role Session。
5. **回收**：合并后立即删除远端 head branch。干净的临时 worktree 和已合并本地分支同轮删除；存在未提交内容时禁止强删，必须在 tracking issue 记录文件、负责人和处理条件。

Worker 启动未 materialize、prompt conflict、`stopped`、`systemError`，或 bounded wait 后重查发现 Session 非 active 时，PM 必须把该链标为 blocker/RED，保全分支与 worktree 并停止创建新 Worker。GitHub 状态是恢复记录，不得反向证明 Role Active；若 PM Session 也停止或不可见，由 Supervisor 恢复/替换 PM，不能越级处理 Worker。

Ready handoff 的 PM README 更新在合并前只存在于目标 PR 分支时，`main` 上该 README 的启动前状态不代表任务可以重新启动。PM/Supervisor 必须用 `core/STATUS.md` 中的 exact head、live PR metadata 和 PR 分支 README 交叉核对；integrating PM 合并后，Supervisor 再确认 README 已进入 `main`，并核对 Issue、分支、worktree 和 Role Session 已回收。

仓库启用 GitHub `delete_branch_on_merge`。Supervisor 在每批 Zcode 启动前及 integrating PM 合并后核对远端分支、Open PR、worktree 与 PM Active Worker，确保不存在无 PR、无 Issue、无负责人或任务已经结束的分支。Dependabot 等自动分支只在对应 PR Open 时保留。

关闭但未合并的 PR 必须先确认唯一提交已被新 PR、Issue 说明或补丁证据接管，再删除分支；禁止用强删掩盖未交接工作。

## 合并与快速上线

- 可工作的功能主链优先。普通 CRUD/adapter 允许以编译、smoke 或调用方验证作为证据。
- 所有 Role 在各自 Linux 开发容器内以 root 最高权限工作并保留各自 Codex 环境。缺少依赖、包、工具或权限时直接修复；功能需要时可安装/删除包或调整系统设置，无需用户确认，不得把普通权限或环境问题变成 blocker。PR 只需记录影响可复现开发环境的变更。
- Compiler、Slot、Counter、Quota、恢复等关键状态行为只需要证明当前功能的最小针对性验证。
- 与当前功能无关的测试、覆盖率、全量 lint、安全扫描、攻击防御、合规和形式化审计一律不做，也不得成为功能合并 Gate。安全只保留凭据不泄露、核心状态不被错误输入破坏、危险操作目标明确且可恢复的最低功能边界。
- 暂时无法完成最优实现时，可合并可观察、可恢复的变通方案；必须建立或关联 `tech-debt` Issue，说明替换条件。
- PR 必须优先保持最小修改并延续现有架构和代码风格，不得主动增加无需求抽象层、配置项、扩展机制、过度防御、无限重试、多层异常捕获、理论性输入校验或低概率复杂兜底。
- PM Ready handoff/验收以及按需 Reviewer 判断必须确认：修改链路完整、调用关系正确、数据流闭环、无无意义代码、主业务流程未被破坏。证据使用证明当前功能的最小编译、smoke、调用方或针对性状态验证，不扩张无关矩阵。

## Supervisor 视图

Supervisor 主要查看 Milestone、PM tracking issue、阻塞和跨 PM 契约 PR，不读取逐函数日志。活动正式 Session 总数最多 5 个：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`；两条完整链仅在路径、契约、依赖和 Git 生命周期均无冲突时并行，Reviewer 同样计入总数。

Supervisor 每次检查进度时至少交叉核对：PM README/PLAN 状态、tracking issue、关联 PR diff、Function IDs、验证命令或运行证据。Issue 被关闭但代码未合并、PR 已合并但调用方未接入、只有自报百分比，均不视为能力完成。

Supervisor 同时维护分支生命周期：新任务前检查孤儿分支，PR 结束后核对远端 head branch、对应 worktree、本地分支和 Role Session 是否完成回收。Supervisor 只判断全局状态和回收条件，不下沉代替 PM/Reviewer 做代码实现或逐行评审。
