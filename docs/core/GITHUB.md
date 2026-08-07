# XUI GitHub 协作与审计

GitHub 仓库：`wcyws/xui`。GitHub 保存开发事实、讨论、代码差异和验证证据，但不建立额外审批层。

正式 Role 的新任务必须使用新 Session。Issue/PR 中需要记录 Role、Session 对应任务和 Function IDs；Subagent 不是 Role，不单独占用 PM/Worker tracking 层级。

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
- PR 标题包含 PM 和 Function ID，例如 `[PM05][C10-F01] build VLESS inbound IR`。
- PR 必须关联 Worker issue，并链接 PM tracking issue。
- PR 描述写明变更、原因、完成证据、已知限制、临时变通和技术债。
- PM 负责本领域普通 PR review 和合并；跨 PM 契约变更同时通知 provider/consumer PM。
- Reviewer 只处理 ownership、共享架构、Wave 或全局契约冲突，不审批普通 PR。

## 合并与快速上线

- 可工作的功能主链优先。普通 CRUD/adapter 允许以编译、smoke 或调用方验证作为证据。
- Compiler、Slot、Counter、Quota、恢复等关键状态行为需要针对性验证。
- 覆盖率、全量 lint、安全扫描、攻击防御、合规和形式化审计不得成为功能合并 Gate。
- 暂时无法完成最优实现时，可合并可观察、可恢复的变通方案；必须建立或关联 `tech-debt` Issue，说明替换条件。

## Supervisor 视图

Supervisor 主要查看 Milestone、PM tracking issue、阻塞和跨 PM 契约 PR，不读取逐函数日志。无共享路径、未冻结契约或直接依赖冲突时，可同时运行 2–3 个 PM。

Supervisor 每次检查进度时至少交叉核对：PM README/PLAN 状态、tracking issue、关联 PR diff、Function IDs、验证命令或运行证据。Issue 被关闭但代码未合并、PR 已合并但调用方未接入、只有自报百分比，均不视为能力完成。
