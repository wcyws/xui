# XUI GitHub 协作与审计

GitHub 仓库：`wcyws/xui`。GitHub 保存开发事实、讨论、代码差异和验证证据，但不建立额外审批层。

正式 Role/Session 与职责只认 [`DELIVERY.md`](DELIVERY.md)。Issue/PR 记录任务、Role、Session 和
Function IDs；Subagent 不是正式 Role。会话创建、消息、真实 turn 查询与归档操作见
[CODEX_ROLE_WORKFLOW](CODEX_ROLE_WORKFLOW.md)，GitHub 状态不能代替 App Server 运行回执。

Zcode 公开异步接口已启用，准入、自然解锁、发布、短回执与返回验收只认 [ZCODE_COLLABORATION](ZCODE_COLLABORATION.md)。PM 正常工作中合格即发布，Supervisor 在自然调度/收口核验；不逐项向用户申请，不等待外部执行端。

## 层级映射

- Wave：GitHub Milestone。
- PM：一个长期 tracking issue，记录范围、当前能力、Active Worker、阻塞和下游交接。
- Worker：一个 Function ID 或不可拆最小函数组对应一个 issue。
- 代码变更：一个 Worker 或最小内聚任务对应一个 PR。

PM README 与 PM tracking issue 必须互相链接；Worker 文件、issue 和 PR 必须列出相同的 Function IDs。

## Issue 最小内容

- PM 和 Function IDs；
- 用户可见目标或内部能力；
- 输入、输出、直接调用关系和允许路径；
- 完成证据；
- 不在本任务处理的内容；
- 用户或冻结合同明确允许的未完成债及退出条件；无则写“无”。

创建前先搜索重复 Issue。普通函数任务不需要 Reviewer 审批。

## 分支与 PR

- 新分支默认 `codex/pmXX-<function-id>-<slug>`；工程壳和文档任务也使用 `codex/` 前缀。已存在或用户明确指定的分支沿原名，不为格式改名。
- 一个正式任务只允许一个实现分支和一个 PR；不得为同一任务额外创建“评审记录”“最终版”“修复版”等旁支。需要修复时继续推送原 PR 分支，确需替换时先关闭旧 PR 并在 Issue 中记录继承关系。
- 普通产品 PR 标题包含 PM 和 Function ID，例如 `[PM17][C02-F17] read Draft over HTTP`。
- 普通产品 PR 关联 Worker issue，并链接 PM tracking issue；Supervisor/Reviewer 文档 PR 标明负责 Role，关联对应文档 Issue，不要求虚构 PM/Worker 关联。
- PR 描述写明变更、原因、完成证据、已知限制，以及用户或冻结合同明确允许的未完成债；无则写“无”。
- integrating PM 负责普通产品 PR 的 review、返修、合并和同轮收口；跨 PM、架构、ownership、阶段收敛
  或确需独立全局判断时由 Supervisor 创建 fresh Reviewer，结论仍交 integrating PM 执行。Supervisor
  只核对短证据和高层生命周期。跨 PM 契约变更同时通知 provider/consumer PM。
- Reviewer 只处理 ownership、共享架构、Wave 或全局契约冲突，不审批普通 PR。
- Reviewer 默认只读，在目标 PR 返回 Review/Comment，不创建分支。只有收到显式文档集成任务及允许
  路径时，才修改 canonical 文档；优先沿用任务指定的 Issue/分支/PR，没有既有对象时按授权建立唯一文档交付。Reviewer 不承担产品代码修复。

### Supervisor 自身文档交付

Supervisor 修改本 Role 权属的全局文档，并负责该文档任务唯一 Issue、分支、PR 的合并和收口；
“不合并”指普通产品 PR，不排除自身已授权文档交付。领域代码和领域文档仍由 owning PM 负责。

文档任务的合并/关闭由该任务指定的集成者负责：Supervisor 收口自身全局文档，PM 收口领域文档，Reviewer 在明确授权下收口自己的文档 PR。参与既有总 PR 只授权允许路径的提交/推送时，由总任务集成者合并，参与者不另建 PR 或自行收口总任务。

正常文档任务使用实际分配工作区的唯一文档分支提交；共享 main 干净时无需临时index。确需保留他人未提交成果时才选不覆盖文件/index的集成方式，不把特殊保全手段作为所有后继的固定流程。

收口时 fetch 最新远端，回到 main 并快进至 origin/main，核对本地/远端提交与文档工作树一致。存在本地独有提交或未交付修改时先按归属保全/集成；用户明确批准覆盖的旧文档可更新，未获授权不得删除业务成果或其他保全资源。

## 相关文档的及时同步

文档有影响在工作任务的更新时，发布者在自己的唯一任务分支提交并推送，提供精确路径、commit/PR和变化说明，按DELIVERY的Role链立即通知相关活动Role，不等整个产品PR收口。未合并内容明确标注待合并；不能只说“main已更新”而不提供可定位版本。

接收者在继续相关工作前fetch并读取指定版本，结合最新用户裁决识别当前有效内容；已合并更新正常集成origin/main，未合并但当前任务需要的文档由其owner提供精确文档提交或在允许路径内同步。每个相关活动工作分支都须取得适用版本，接收者回执所读commit/PR、自己的集成commit或具体冲突和处理方。仅阅读而分支仍用过时合同不能记作同步完成；不得为取文档顺带合入未验收产品改动。

通知通过 [会话通信](CODEX_ROLE_WORKFLOW.md#通信等待与续跑)发送到原 Role：运行中补充到原 turn，已结束且仍有同步责任时在同一 thread 发同步请求，明确只读/允许写入路径和版本。接收者返回所读 commit、分支集成 commit 或冲突；发送方读真实完成回执。已结束且无在途工作的历史分支不为“同步所有文档”而批量唤醒或改写；未来恢复前按启动链取得最新规则。

有未提交成果或路径/合同冲突时先保全、交owning Role解决，暂停依赖冲突内容的操作；不覆盖其他成果、不越权改领域文档。文档权威顺序与产品验收/合并责任保持不变。此规则使用现有Git和Role通信，不引入共享可写文档副本、后台自动覆盖或同步服务，也不宣称独立工作树会自动实时变化。

## 分支生命周期与回收

GitHub 远端允许长期存在的分支只有：`main`、仍有 Open PR 的任务分支、以及在 tracking issue 明确记录阻塞原因的暂停分支。没有 Open PR、没有阻塞记录且未合入的分支属于孤儿分支。

普通产品任务按以下状态闭环；文档任务沿用同一对象唯一性与证据要求，管理/合并责任按上方文档交付授权，不虚构 Worker：

1. **创建**：Issue 已存在；分支记录 Role、任务/Function IDs、基线 commit 和允许路径。
2. **活动**：PM README 与 tracking issue 的已指派 Worker/branch/PR 必须一致，且正式任务独立可见、可恢复；运行、自然完成待验收与异常按 DELIVERY 的 lifecycle truth 区分。同一 PM 只有一个未收口 Worker；branch 或文档文本不能替代真实任务/turn 状态。
3. **评审**：评审直接落在原 PR；不得另开只保存评审文字的分支。
4. **结束**：integrating PM 合并或关闭 PR，并在同一轮更新 Issue/PM 状态、停止 Worker；需要结束或重建
   PM Session 时向 Supervisor 交接。
5. **回收**：integrating PM 在合并后确认远端 head branch 删除，并回收干净的临时 worktree 和已合并
   本地分支；存在未提交内容时禁止强删，必须在 tracking issue 记录文件、负责人和处理条件。

Worker 创建返回排队回执时只读核验原请求是否 materialize，不重复创建。启动明确失败、prompt conflict，或回读确认任务异常中断且尚未完成时，PM 才把该链记为 blocker/RED，保全分支与 worktree 并停止创建新 Worker。等待超时、查询错误、idle 或自然 completed 本身不是失败；先按 DELIVERY 核对最新 turn 与最终返回。模型与reasoning按DELIVERY当前矩阵核对，继续原任务时显式传入；不从历史模型切换记录推导新的替代授权。若 fresh 错误明确仅为当前用户 token、credits 或 usage limit 不可用且无可用的已授权模型：不记项目 blocker/RED，保留原 Session 且不归档、不创建替代 Role，等待用户重置；用户发送“继续”即表示同一 Linux 用户下额度已恢复，直接续跑同一任务链，不再重复询问额度或作额外额度探测；恢复仍按唯一启动链核对任务、Git/GitHub 和允许路径。GitHub 状态是恢复记录，不得反向证明 Role Active；若确认PM任务也异常中断且尚未完成，由Supervisor按DELIVERY处理原PM恢复，不能越级处理Worker。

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
- Compiler、Apply、Counter、Quota、恢复等关键状态行为只需要证明当前功能的最小针对性验证。
- 与当前功能无关的测试、覆盖率、全量 lint、安全扫描、攻击防御、合规和形式化审计一律不做，也不得成为功能合并 Gate。安全只保留凭据不泄露、核心状态不被错误输入破坏、危险操作目标明确且可恢复的最低功能边界。
- 默认不允许 workaround、备用流程或降级实现；只有用户或冻结产品合同明确授权时才可保留，并在 PR 与关联 Issue 中写明范围和退出条件。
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
