# XUI GitHub 协作与审计

GitHub 仓库：`wcyws/xui`。GitHub 保存开发事实、讨论、代码差异和验证证据，但不建立额外审批层。

正式 Role/Session 与职责只认 [`DELIVERY.md`](DELIVERY.md)。Issue/PR 记录任务、Role、Session 和
Function IDs；Subagent 不是正式 Role。

current 要求记录 Zcode 已启用时，Supervisor、PM 按唯一启动链读取并执行
[`ZCODE_COLLABORATION.md`](ZCODE_COLLABORATION.md)；Reviewer 仅在任务涉及 Zcode ownership、队列或
下一 Function 排重时读，普通 Worker 不读。本文件不复制 Zcode branch、mailbox、验收或接管协议。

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
- 一个正式任务只允许一个实现分支和一个 PR；不得为同一任务额外创建“评审记录”“最终版”“修复版”等旁支。需要修复时继续推送原 PR 分支，确需替换时先关闭旧 PR 并在 Issue 中记录继承关系。
- PR 标题包含 PM 和 Function ID，例如 `[PM05][C10-F01] build VLESS inbound IR`。
- PR 必须关联 Worker issue，并链接 PM tracking issue。
- PR 描述写明变更、原因、完成证据、已知限制、临时变通和技术债。
- integrating PM 负责普通产品 PR 的 review、返修、合并和同轮收口；跨 PM、架构、ownership、阶段收敛
  或确需独立全局判断时由 Supervisor 创建 fresh Reviewer，结论仍交 integrating PM 执行。Supervisor
  只核对短证据和高层生命周期。跨 PM 契约变更同时通知 provider/consumer PM。
- Reviewer 只处理 ownership、共享架构、Wave 或全局契约冲突，不审批普通 PR。
- Reviewer 默认只读，在目标 PR 返回 Review/Comment，不创建分支。只有收到显式文档集成任务及允许
  路径时，才为 canonical 文档创建一个分支和一个 PR；Reviewer 不承担产品代码修复。

## 分支生命周期与回收

GitHub 远端允许长期存在的分支只有：`main`、仍有 Open PR 的任务分支、以及在 tracking issue 明确记录阻塞原因的暂停分支。没有 Open PR、没有阻塞记录且未合入的分支属于孤儿分支。

每个任务按以下状态闭环：

1. **创建**：Issue 已存在；分支记录 Role、任务/Function IDs、基线 commit 和允许路径。
2. **活动**：PM README 与 tracking issue 的 Active Worker/branch/PR 必须一致，且正式 Session 独立可见、可恢复、状态为 `active`；同一 PM 只有一个 Active Worker。worktree、dirty diff、进程、branch 或 Issue/PR 文本不能代替 Session 活动证据。
3. **评审**：评审直接落在原 PR；不得另开只保存评审文字的分支。
4. **结束**：integrating PM 合并或关闭 PR，并在同一轮更新 Issue/PM 状态、停止 Worker；需要结束或重建
   PM Session 时向 Supervisor 交接。
5. **回收**：integrating PM 在合并后确认远端 head branch 删除，并回收干净的临时 worktree 和已合并
   本地分支；存在未提交内容时禁止强删，必须在 tracking issue 记录文件、负责人和处理条件。

Worker 启动未 materialize、prompt conflict、`stopped`、`systemError`，或 bounded wait 后重查发现 Session 非 active 时，PM 必须把该链标为 blocker/RED，保全分支与 worktree 并停止创建新 Worker。唯一例外是 fresh 错误明确仅为当前用户 token、credits 或 usage limit 不可用：不记项目 blocker/RED，保留原 Session 且不归档、不创建替代 Role，等待用户重置；用户发送“继续”即表示同一 Linux 用户下额度已恢复，直接续跑同一任务链，不再询问或额外探测。GitHub 状态是恢复记录，不得反向证明 Role Active；若 PM Session 也停止或不可见，由 Supervisor 恢复/替换 PM，不能越级处理 Worker。

Ready handoff 的 PM README 更新在合并前只存在于目标 PR 分支时，`main` 上的旧副本不代表任务可以重复
启动。integrating PM 以 fresh PR metadata、exact head 和 PR 分支 README 为准完成合并收口；Supervisor
随后核对 README 已进入 `main`，Issue、分支、worktree 和 Role 生命周期一致。

仓库启用 GitHub `delete_branch_on_merge`。integrating PM 负责本 PR 的分支/worktree 回收；Supervisor 在
新批次前和 PM 收口后核对高层是否存在无 PR、无 Issue、无负责人或任务已结束的孤儿分支。Dependabot
等自动分支只在对应 PR Open 时保留。

关闭但未合并的 PR 必须先确认唯一提交已被新 PR、Issue 说明或补丁证据接管，再删除分支；禁止用强删掩盖未交接工作。

## 合并与快速上线

- 可工作的功能主链优先。普通 CRUD/adapter 允许以编译、smoke 或调用方验证作为证据。
- 所有 Role 在各自 Linux 开发容器内具备 root 级系统操作能力并保留当前 Linux 用户自己的 Codex 环境；
  项目 Role 不绑定 Linux 用户名，也不要求有效 UID 必须为 `root`。缺少依赖、包、工具或权限时直接修复；
  功能需要时可安装/删除包或调整系统设置，无需用户确认，不得把普通权限或环境问题变成 blocker。
  PR 只需记录影响可复现开发环境的变更。
- Compiler、Slot、Counter、Quota、恢复等关键状态行为只需要证明当前功能的最小针对性验证。
- 与当前功能无关的测试、覆盖率、全量 lint、安全扫描、攻击防御、合规和形式化审计一律不做，也不得成为功能合并 Gate。安全只保留凭据不泄露、核心状态不被错误输入破坏、危险操作目标明确且可恢复的最低功能边界。
- 暂时无法完成最优实现时，可合并可观察、可恢复的变通方案；必须建立或关联 `tech-debt` Issue，说明替换条件。
- PR 必须优先保持最小修改并延续现有架构和代码风格，不得主动增加无需求抽象层、配置项、扩展机制、过度防御、无限重试、多层异常捕获、理论性输入校验或低概率复杂兜底。
- PM Ready handoff/验收以及按需 Reviewer 判断必须确认：修改链路完整、调用关系正确、数据流闭环、无无意义代码、主业务流程未被破坏。证据使用证明当前功能的最小编译、smoke、调用方或针对性状态验证，不扩张无关矩阵。

## Supervisor 高层视图

Supervisor 主要查看 Milestone、PM tracking issue、阻塞和跨 PM 契约 PR，不读取逐函数日志。Session 和
并发限制只见 [`DELIVERY.md`](DELIVERY.md)，本文件不重复。

Supervisor 通过 PM 短证据包交叉核对 PM current、tracking issue、PR metadata、Function IDs、验证摘要和
provider/consumer 接入状态。Issue 被关闭但代码未合并、PR 已合并但调用方未接入、只有自报百分比，均
不视为能力完成。

Supervisor 在新任务前检查孤儿分支，在 integrating PM 收口后核对远端 head branch、worktree、本地分支
和 Role 状态；只判断全局闭环，不代替 PM 合并、实现、返修或逐行终验。
