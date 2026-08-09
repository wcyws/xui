# XUI 开发分工与实施顺序

## 四角色模型

```text
User
  ↓
Supervisor（长期、轻量、面向用户）
  ├─ Reviewer（仅在需要全局判断时创建；结论后退出）
  └─ PM（一个完整领域的持久工作区）
       └─ Worker（一个函数或最小内聚任务的短会话）
```

Reviewer 不是审批流水线。文档负责传递边界和上下文，模型依据实际代码状态做判断。

## Role 模型与 Session 生命周期

| Role | 固定模型 | Reasoning | 新 Session 创建者 |
|---|---|---|---|
| Supervisor | `gpt-5.6-sol` | `medium` | 用户 |
| Reviewer | `gpt-5.6-sol` | `medium` | Supervisor |
| PM | `gpt-5.6-sol` | `medium` | Supervisor |
| Worker | `gpt-5.6-luna` | `max` | 所属 PM |

- 本表仅适用于 XUI；后续模型升级必须由用户明确通知。
- Zcode 外部分流仅是截至 2026-08-07 的历史执行方式。用户已于 2026-08-08 明确停止 Zcode 参与；除非用户再次明确启用，不得新建 Zcode 任务。
- 后续恢复正式 Codex Role 链：Supervisor 创建独立 Reviewer/PM Session，PM 创建独立 Worker Session；模型、reasoning、ownership、文档和 GitHub 规则按本节执行。
- 每个正式 Role 的新任务必须创建新 Session，旧 Session 不改派为新的 Role 任务。
- “正式 Session”是通过 Codex 新建任务/Session 流程创建、在任务列表中独立可见并可恢复的会话；spawn/subagent、同一会话内的辅助 agent 或仅切换模型均不算正式 Role Session。
- Subagent 是正式 Session 内的辅助单元，不是正式 Role，不受本表模型和 Session 限制；Worker 也可以调用自己的 Subagent。不得用 Subagent 冒充 Reviewer/PM/Worker、绕过新 Session 或并发限制、接管另一 Role 的 ownership，或替代持久交接。
- 新建正式 Session 时必须在创建界面选择“完全访问”，启动后由创建者核验真实用户、HOME、cwd/worktree、filesystem/sandbox 与 approval 状态；无法确认完全访问则不启动该 Role。
- 所有 Role 在各自 Linux Docker/隔离开发容器内以 root 最高权限工作，同时保留各自 Codex HOME、配置、认证和 token。缺少编译器、运行时、系统包、CLI 或依赖时直接安装；功能需要时可自行删除包、调整系统设置或修复环境，无需用户批准，不得因普通环境或权限问题停滞。交接只需简短记录对可复现开发环境有影响的变更。
- 用户只与 Supervisor 对话。Reviewer、PM、Worker 不得把工具批准、权限批准、任务批准或实现选择直接交给用户；普通问题自行处理，真正涉及产品方向或授权范围扩张的 blocker 只上报 Supervisor，由 Supervisor 判断是否需要询问用户。
- 当前开发容器权限充足。下级拿不准的普通执行事项先交 Supervisor；凡 Supervisor 能依据项目规则、实际代码、测试证据或 Reference 判断的，由 Supervisor 直接批准。只有 Supervisor 也无法判断、现有文档与 Reference 均无依据，并且确实需要产品方向或授权扩张裁决时，才询问用户。
- 2026-08-08 用户仅临时授权 Supervisor 接手两个卡在批准界面的 Reviewer 收尾。该例外不改变长期职责：Supervisor 仍以全局调度、证据核验、合并和生命周期管理为主，不常态化代替 Reviewer 做领域评审。

## 为什么收敛为 18 个 PM

21 PM 方案把 16 个前端函数拆成了 4 个 PM，协调成本高于实现成本；同时出现 PM README 内容串位，说明拆分过细后文档维护反而更容易漂移。

当前 18 PM 保留必要的后端领域分离，并将全部 Web UI 合并为一个分阶段 PM：

- Client/Binding 与 Draft/Revision 继续分开，因为它们是两个独立状态生命周期；
- Xray Model 与 Compiler 分开，避免模型语义和渲染组合同时过重；
- Controller Deployment 与 Node Apply 分开，清晰表达中心编排和节点执行；
- Telemetry 与 Traffic/Quota 分开，避免“观察状态”和“改变状态”混在一起；
- UI 合并为一个 PM，但按 Wave 分里程碑执行，PM Agent 会话可重建，不需要长期保留隐藏上下文。

当前最大范围为 43 个 Function ID / 127 Points，最小范围为 16 个 Function ID / 38 Points。

## PM 列表

| PM | 领域 | 函数 | 点数 | 建议波次 |
|---|---|---:|---:|---|
| PM00 | Controller Platform, Store Core & Task Runtime | 40 | 111 | Wave 1 |
| PM01 | Node Platform Foundation | 24 | 68 | Wave 1 |
| PM02 | Node Inventory, Credentials & Repositories | 41 | 113 | Wave 2 |
| PM03 | SSH Transport & Node Bootstrap | 20 | 65 | Wave 2 |
| PM04 | Clients, Node Bindings & Repositories | 29 | 77 | Wave 2 |
| PM05 | Xray Domain & Protocol Model | 29 | 74 | Wave 1 |
| PM06 | Xray Stream, Security & Compiler | 37 | 108 | Wave 2 |
| PM07 | Controller Deployment & Slot Planning | 22 | 83 | Wave 3 |
| PM08 | Node Xray, Slots & Deployment Apply | 34 | 110 | Wave 2 |
| PM09 | Telemetry, Events & Dashboard Read Models | 42 | 113 | Wave 3 |
| PM10 | Traffic, Quota & Node Autonomy | 43 | 127 | Wave 3 |
| PM11 | Encrypted Relay & Repository | 23 | 63 | Wave 4 |
| PM12 | Domain, Cloudflare & Certificate Autonomy | 39 | 109 | Wave 4 |
| PM13 | System Operations | 30 | 90 | Wave 4 |
| PM14 | DD/Reinstall & Backup/Restore | 16 | 93 | Wave 5 |
| PM15 | Reuse, Static Export & Template Repository | 33 | 91 | Wave 4 |
| PM16 | Web Application & Operations UI | 16 | 38 | Wave 1 建壳；Wave 3–5 页面 |
| PM17 | Drafts, Revisions & Configuration Workspace | 23 | 65 | Wave 2 |

详细路由见 `docs/routes/PM_INDEX.md`。

## 实施顺序

### 全局并发规则

- 非 Zcode 场景下，活动正式 Session 总数最多 3 个并包含 Supervisor；Reviewer、PM、Worker 都计入。典型实现链正好是 `Supervisor + 1 PM + 1 Worker`，不得再叠加另一 PM/Reviewer。若没有 Worker，可在确认无路径、契约或依赖冲突时运行 `Supervisor + 2 PM`；某 PM 要创建 Worker 前必须先释放一个正式 Session 槽位。
- Supervisor 在上述总额度内安排 Role；Wave 表示依赖阶段，不表示同一 Wave 的全部 PM 必须同时启动。Subagent 不能作为绕过正式 Session 上限的替代 Role。
- PM 默认隔离 owned paths 和状态生命周期；共享 contract 必须只有一个落盘负责人，consumer/reviewer 不并发修改同一文件。
- 并发前检查 owned paths、共享 contracts、`go.mod`、router、migration 与 provider/consumer 依赖；任何一项存在未解决交集时先冻结最小接口。
- 每个 PM 仍只维护一个 Active Worker。不同 PM 的 Worker 可以并行，前提是不会修改同一文件或等待彼此尚未定义的契约。
- Wave 1 推荐分批：PM00先建立最小共享 contracts；随后 PM01、PM05并行；PM16可作为第三个独立 PM建立前端壳。
- 并发用于加快能力交付，不得用并发数量替代端到端集成。

### Repository Intake

Reviewer查看真实仓库、工具链和现有代码，建立 Git 基线，确认代码目录和 Wave 1 起步方式。Reviewer只做全局判断，不代写领域实现。

### Wave 1 — 基础骨架

- PM00：Controller 启动、SQLite core、Task、HTTP common。
- PM01：Node install/agent/UDS/state core。
- PM05：Xray Neutral IR、Inbound、Outbound 和基础校验。
- PM16：仅建立 React/Vite 壳、路由、API client 边界和 mock 数据，完成后暂停到 Wave 3。

推荐顺序：PM00先明确 Go module、result/error/task 的最小形态；PM01、PM05 可并行。PM16 的前端壳独立进行，不等待后端 API。

### Wave 2 — 配置与节点执行主链

- PM02：Node/Credential。
- PM03：SSH/SFTP/Bootstrap。
- PM04：Client/Binding。
- PM17：Draft/Revision/Workspace。
- PM06：Transport/Security/Compiler。
- PM08：Node Xray/Slot/Bundle Apply。

关键协作：

- PM02 与 PM03 对齐 `AuthMaterial` 和 SSH executor 接口；
- PM05/PM06 提供 IR 和编译结果，PM17 做 Draft 预览，PM08 消费部署产物；
- PM01 提供 Node command 注册方式，各 Node 领域实现自己的 handler。
- PM07 在 PM08 开始 Bundle Apply 前提前落盘最小 `internal/contracts/bundle` contract；PM08 评审 Node Apply 语义并消费该 contract，不能自行维护第二份 Bundle 类型。PM07 的 Controller deployment 实现仍留在 Wave 3。

### Wave 3 — 部署、状态和核心 UI

- PM07：Controller deployment 和 Slot planning。
- PM09：Telemetry/Event/Dashboard read model。
- PM10：Traffic/Quota/Node autonomy。
- PM16 里程碑 A：SPA shell、Dashboard、Node、Xray 配置页面。

UI 可以先使用稳定 DTO 示例或 mock，后端接口成熟后替换真实调用。

### Wave 4 — 扩展核心能力

- PM11：Encrypted Relay。
- PM12：Domain/Cloudflare/Certificate。
- PM13：System Operations。
- PM15：Template/Copy/Static Export。
- PM16 里程碑 B：Client、Template、Export UI。

### Wave 5 — 恢复与运维界面

- PM14：DD/Reinstall、Backup/Restore。
- PM16 里程碑 C：Deployment、Statistics、Certificate、System、DD UI。

### Program Integration

Reviewer复核产品主链：

1. Node 添加和 Bootstrap；
2. Client + Draft + Xray 编译；
3. Slot A/B 部署和切换；
4. Controller 离线时 Node 流量/配额/证书自治；
5. Relay、Template、Export、System、DD/Restore；
6. UI 能看到最终 JSON、Diff、Task 阶段、日志和状态。

这是一轮全局复核，不扩张为独立治理工程。

## 关键纵向链路

| 用户能力 | 主要 PM 链路 | 边界说明 |
|---|---|---|
| 添加并接管 Node | PM16 UI → PM02 Node/Credential → PM03 SSH/Bootstrap → PM01 Node Platform → PM09 Snapshot | Node 不主动回连；Bootstrap 完成后通过 SSH/IPC 读取状态 |
| 编辑并部署 Xray | PM16 UI → PM17 Draft/Revision → PM05 IR → PM06 Compiler → PM07 Controller Deployment → PM03 SSH → PM08 Node Slot/Apply | Web 不拼 JSON；Compiler 不连 SSH；PM07 落盘共享 Bundle contract，PM08 评审并消费；Node 负责 A/B Slot 原子应用 |
| 流量、配额和到期自治 | PM10 Policy/Counter/Quota/Enforcement → PM07 Bundle contract/Deployment → PM08 Apply/Xray runtime → PM09 Snapshot/Dashboard → PM16 UI | Traffic Policy 独立保存且不修改 Draft；enforcement 在 Node 本地执行 |
| 域名和证书 | PM16 UI → PM12 Controller policy/Cloudflare → PM03 transport → PM12 Node ACME → PM08 Xray reload → PM09 status | 首次策略由中心 Push，续签由 Node 自治 |
| DD/重装和恢复 | PM16 UI → PM14 Backup/DD plan → PM03 SSH/reconnect → PM01 Bootstrap foundation → PM08/PM12/PM10 恢复运行状态 | 破坏性动作仍由用户显式触发，但不增加额外治理系统 |
| Template/Copy/Export | PM16 UI → PM15 Template/Export → PM04 Client → PM17 Draft → PM05/PM06 config semantics | Template 不自动覆盖已存在 Draft；导出保持静态/LAN 使用 |

这些链路用于理解端到端责任，不表示每次调用都要经过 Reviewer。普通接口由相关 PM 直接对齐。

## PM 与 Worker 的实际工作方式

### PM 工作区持久，Agent 会话可重建

PM README 保存范围、分段、状态和交接。某个 PM 跨两个 Wave 时，不要求同一个 Agent 长期运行；后续会话重新从 README 和真实代码恢复即可。

PM 子包必须能独立恢复领域上下文：README 保存范围和高层状态；函数级签名、输入输出、调用边、路径、错误/日志和最小完成证据必须能从本 PM 的持久索引直接取得，不依赖隐藏会话记忆。

### Worker 粒度

默认一个 Worker 实现一个 Function ID。以下情况可以用一个最小内聚任务处理多个函数：

- 一对不可分离的 encode/decode；
- 同一个小型接口的 constructor + validate；
- 只有一起实现才可编译的薄 adapter 组合。

PM 在任务说明中写明 Function IDs、允许路径、输入输出和完成标准即可，不使用脚本式审批。

普通 CRUD 和薄 adapter 只需编译、smoke 或最小调用方证据；Compiler、Slot、Counter、Quota、恢复等高价值状态行为只保留证明其核心状态转换的最小针对性测试。不得为了测试数量、覆盖率、全量 lint、低价值边界或与当前功能无关的回归矩阵增加工作；这些不得阻塞功能合并。

功能实现、可运行主链和鲁棒恢复始终优先；任何钻牛角尖或延迟功能推进的行为都不允许。禁止把任务扩张为独立安全、攻击防御、权限治理、合规、形式审计或非功能测试工程，也禁止围绕非核心最优方案耗时。暂时难以实现时先采用可观察、可恢复的工作方案并记录技术债。安全只保留凭据不泄露、危险操作目标明确且可恢复、错误输入不破坏核心状态这类直接影响功能正确性的最低边界，其余安全类工作一律不做。

### 跨 PM 协作

优先使用短文档或代码接口说明：

```text
Provider：
Consumer：
Type/interface/DTO/command：
示例：
兼容性说明：
```

一般问题由两个 PM 直接对齐。只有 ownership 冲突、共享架构变化或需要重新拆分时才调用 Reviewer。

## 状态汇报

- PM README：当前能力、当前任务、阻塞和下游交接。
- Reviewer → Supervisor：全局拆分、依赖、Reference 和真实风险。
- Supervisor → 用户：产品能力、关键决定、阻塞和下一步，不汇报逐函数流水账。
- Worker → PM：Function IDs、commit/PR、实际修改路径、验证命令与结果、遗留项；PM 现场核对后才更新本领域进度。
- PM → Supervisor：短证据包包含 branch/commit 或 PR、README 状态变化、可复查验证和跨 PM 交接。Supervisor 在 Wave/contract 边界抽查真实 Git 和关键测试，不以口头汇报代替完成证据。

GitHub 的具体 Issue、分支和 PR 规则见 `docs/core/GITHUB.md`。

## Role 文档更新责任

- Supervisor：用户新增/纠正同轮更新 `USER_DIALOGUE.md`、`SUPERVISOR_REMINDER.md` 和 `core/STATUS.md`；只维护产品方向、全局状态、并发、阻塞和分支生命周期，不下沉代替 PM/Reviewer 做实现或逐行评审。
- Reviewer：每个阶段性任务更新受影响的 core 架构/评审/状态文档和 GitHub architecture issue；不修改无关 PM 日常状态。结论、证据和遗留风险写清后退出。
- PM：每完成或接收一个 Worker，更新自己的 README/PLAN/函数视图、PM tracking issue、Active Worker/branch/PR、已完成能力、阻塞、接口交接和技术债；不得修改其他 PM 的状态记录。
- Worker：维护自己的 Worker note、Function Issue 和 PR 证据；不改全局架构、ownership 或其他 PM 文档。完成后向 PM 返回代码、验证、未完成项和风险。
- Subagent：只向父 Session 返回结果，不拥有独立 Role 状态；由父 Role 决定如何写入正式记录。

任何“完成”声明都必须同时具备：实际代码或文档差异、GitHub Issue/PR 状态、可复现验证证据。Supervisor 不依据口头百分比判断进度。

## Supervisor 全局统管方式

1. 以 `core/STATUS.md`、Milestone 和 PM tracking issue 建立全局能力视图；
2. 依据 owned paths、共享 contract 和调用边选择最多 2–3 个无冲突 PM；
3. 对照 PR diff、Function IDs 和验证证据确认真实完成度；
4. 检查 provider/consumer 交接是否已经被实际调用方消费，而不是只定义空接口；
5. 出现 ownership、共享状态、Wave 或产品范围冲突时，新建阶段性 Reviewer Session；
6. 每批任务启动前和 PR 结束后核对 Open PR、远端分支、worktree、本地分支与 Active Worker；合并分支同轮回收，脏 worktree 只登记阻塞、不强删；
7. 每个 Wave 结束验证可运行的端到端用户能力，不以函数数量或 PR 数量代替产品进度。
