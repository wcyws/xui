# XUI 开发分工与实施顺序

## 四角色模型

```text
User
  ↓
Supervisor（长期、轻量、面向用户）
  ├─ Reviewer（仅在需要全局判断时创建；结论后退出）
  └─ PM（一个完整领域的持久文档与任务上下文）
       └─ Worker（一个函数或最小内聚任务的短会话）
```

本文件是 Role、Session、责任、并发和交付矩阵的唯一 canonical。正式会话与工作树的操作方式见
[`CODEX_ROLE_WORKFLOW.md`](CODEX_ROLE_WORKFLOW.md)，不依赖特定桌面创建工具。启动顺序只在
[`docs/README.md`](../README.md#唯一启动链) 定义，routes 只补充各 Role 特有动作。

## 责任矩阵

| Role | 创建/管理对象 | 负责 | 不负责 |
|---|---|---|---|
| Supervisor | 创建 Reviewer/PM，管理其 Session 生命周期 | 用户裁决、产品方向、高层状态、跨 PM 冲突、全局路由/索引一致性、自身权属文档的提交与收口、下级文档责任提醒与生命周期核对 | 创建或管理 Worker、包办领域文档、实现、代码终验、返修、普通产品 PR 合并 |
| Reviewer | 无下级 Role | 阶段性全局分析；整理本次分析输出并指出受影响 route/index/archive；允许路径明确时落盘文档集成 | 普通 PR 审批、PM 日常进度、Worker 管理、领域实现、越权修改未授权文档 |
| PM | 创建并管理自己的 Worker | 领域拆解、Worker 启动/指导/返修/验收、本领域集成、普通产品 PR 合并与收口、领域 current/route/index/archive、PM README/tracking | 其他 PM 状态、把 Worker 管理或领域文档整理上交 Supervisor |
| Worker | 无正式下级 Role | 自己的最小任务、实现、最小验证、任务 current/证据；在允许路径内标记和整理本任务历史/索引 | PM tracking、ownership、其他 PM 或全局 canonical 状态、越权迁移历史 |

用户只与 Supervisor 对话。普通工具、权限、环境、拆分和实现选择由对应 Role 在职责内解决；只有会改变
产品方向或扩大授权范围的 blocker 沿 Worker → PM → Supervisor 或 Reviewer → Supervisor 上报。

## Role 模型与 Session 生命周期

| Role | 固定模型 | Reasoning | 新 Session 创建者 |
|---|---|---|---|
| Supervisor | `gpt-6-astra` | `high` | 用户；或当前 Supervisor（正式交接） |
| Reviewer | `gpt-6-sol` | `max` | Supervisor |
| PM | `gpt-6-sol` | `max` | Supervisor |
| Worker | `gpt-6-sol` | `high` | 所属 PM |

- 本表仅适用于 XUI，按2026-09-24用户最新裁决执行；`GPT-6-SOL-HIGN`规范为模型`gpt-6-sol`与reasoning `high`两个配置项。此矩阵替代旧默认及其Luna→Terra切换规则；不据旧授权推导Sol不可用时的替代模型。其余Codex辅助角色（含获准使用的subagent）使用`gpt-6-sol` / `max`。其他模型变更须用户明确通知。
- 创建、恢复或继续任务时显式传入对应model与reasoning，并核对实际任务/turn元数据；未查明的systemError不能当作模型故障，不据此重复创建。历史原文和已完成任务的实际模型保留为证据，不是新启动规则。
- 本表定义Codex正式Role，辅助agent的模型规则仅按上方补充执行。Zcode 已启用的公开异步接口只按 [`ZCODE_COLLABORATION.md`](ZCODE_COLLABORATION.md) 执行，不表示外部执行端正在运行。Supervisor/PM 必须按其职责读取；Worker 不读取、管理或等待，Reviewer 只在相关全局判断中读取。本文件不复制其内部规则。
- 正式 Codex Role 链：Supervisor 创建独立 Reviewer/PM Session，PM 创建独立 Worker Session；模型、reasoning、ownership、文档和 GitHub 规则按本节执行。
- 创建者必须在每个 Supervisor/Reviewer/PM/Worker 启动提示中显式写明：唯一启动链、Role route、权属 current、
  允许的代码与文档路径、阶段性整理责任、相关文档更新的及时发布/取得/回执责任、按相关性归档及同步索引责任、需要展开的历史对象和冲突上报链。
  新 Supervisor 的提示还必须明确其轻量职责边界、主动监控上下文污染、与 Reviewer/PM 多轮通信后的
  职责漂移自检，以及以 fresh Role/Git/GitHub/catalog/代码事实接管；口头假设“对方会自行知道”不算
  完成启动交接。Supervisor/PM 启动提示必须链接 ZCODE_COLLABORATION 并提醒自然调度/Function 收口时的 Reserve 判断及短回执责任。
- 新 Role 或独立新任务使用新正式 Session，不把旧 Session 改派为另一 Role。恢复、返修或继续同一未完成任务不属于新建，应沿原任务及 Issue/branch/PR 核对；用户明确要求复用时按该授权执行，不因旧 turn 已结束就重复创建。已交付能力不重复实施；同一文档总任务的后续复核不等于重做已交付产品。旧轮停止/交接要求须注明适用任务；用户已开启新一轮并授权继续时，直接替换失效 current，原文留 archive，不把旧轮停止继承为新轮禁令。
- 用户已授权以 [App Server 工作方式](CODEX_ROLE_WORKFLOW.md)创建、通信、续跑和收口正式 Session，无需逐次批准；该方式替代对桌面 `create_thread`、App 自动工作树及界面权限选择的依赖。新建请求失败或响应不明时，保留请求与回执，只读核对原结果，不重复 `thread/start`、另建替代 Session 或为取得回复重派任务。已取得 threadId 时沿原 Session 处理；旧 clientThreadId 只证明排队接收，不能当作真实 Session。
- “正式 Session”是有独立 threadId、持久 turn、在任务列表中可见并可按同一 ID 续跑的 Codex 会话；App Server 创建的会话符合此定义，不要求由桌面按钮创建或自动弹出系统窗口。spawn/subagent、同一会话内的辅助 agent 或仅切换模型均不算正式 Role Session。
- Subagent 是正式 Session 内的辅助单元，不是正式 Role；模型按上方辅助角色规则，Session身份不替代正式Role。父任务获准使用辅助agent时，Worker也可在自身范围内调用。不得用 Subagent 冒充 Reviewer/PM/Worker、绕过新 Session 或并发限制、接管另一 Role 的 ownership，或替代持久交接。
- 新建/恢复正式 Session 时显式设置完全访问和 `approvalPolicy=never`，参数及返回字段按 [操作方式](CODEX_ROLE_WORKFLOW.md#创建与启动)填写。创建者核验返回配置和实际 turn 的 model/effort、真实用户、自有 HOME/CODEX_HOME、cwd/worktree、filesystem/sandbox 与 approval 状态；配置不符时先修正原 Session，再执行任务。无需依赖界面选项或截图。
- 正式 Role 使用创建或恢复流程实际分配给本任务的 cwd；“assigned cwd”不等于“必须是隔离 worktree”。
  Supervisor 的用户协调、调度、只读核对与权属文档维护不以独立 worktree 为前提；本任务实际分配为
  `/work/xui` 时可在那里履职。需要独立修改的 PM/Worker 由创建者先在项目 `.worktrees/` 下分配 Git 工作树，再把已存在的绝对路径作为 `thread/start.cwd`；不等待 App 自动分配。Supervisor 分配 PM 工作区，PM 分配其 Worker 工作区；同一产品任务仍只有一个实现分支/PR，Worker 可由 PM 从冻结提交分配 detached 工作树。
  只读 Reviewer 可使用明确只读的既有 cwd；文档集成按实际 assigned cwd 和允许路径工作，共享目录须明确唯一写入归属。Role 不得自行换到他人目录或另建 worktree 替代自己的 assigned cwd；为其下级分配工作树属于创建者职责。
- 启动提示写明实际已分配 cwd、branch 或 detached HEAD、基线和直接上级；不得把尚未创建的目录写成已分配，也不得把前任的隔离方式变成继任硬条件。目录/状态与
  提示不一致时先查本节、实际任务元数据及用户最新要求；已有规则能解决的环境差异由对应 Role 自行处理。
- 目录使用权不授权覆盖他人未提交成果。共享 main 在自然收口时应与 origin/main 同步；更新前核对活动Role、工作树和本地提交，干净且可快进时直接更新。存在未交付修改时先查归属并保全或集成，不盲目reset/clean。用户已授权的旧文档覆盖同步可执行，不将一次历史保全变成永久冻结checkout。仍明确指定的worktree/ref/证据包保留至其解除条件满足。
- 所有 Role 在各自 Linux Docker/隔离开发容器内必须具备 root 级系统操作能力，同时保留当前 Linux 用户
  自己的 HOME、Codex HOME、配置、认证和 token。这里约束的是权限能力，不把 Supervisor/Reviewer/PM/
  Worker 映射到特定 Linux 用户名，也不要求有效 UID 必须为 `root`；当前用户通过完全访问、sudo 等方式
  具备所需能力即可。缺少编译器、运行时、系统包、CLI 或依赖时直接安装；功能需要时可自行删除包、
  调整系统设置或修复环境，无需用户批准，不得因普通环境或权限问题停滞。交接只需简短记录对可复现
  开发环境有影响的变更。
- PM Session 的生命周期由 Supervisor 控制。Supervisor 根据领域连续性、当前任务、上下文质量和持久证据决定 PM 的创建、保留、结束或重建；PM 负责自己唯一 Active Worker 的完整生命周期，Worker 粒度和结束规则不变。
- Supervisor 自身出现明显上下文过载、历史噪声开始影响当前需求理解时，不得继续调度来“撑完”任务。
  先暂停新调度，但不催促、中断或强停已指派 PM/Worker；允许 PM 完成当前指派任务，并等待冻结时全部
  尚未返回的已指派 PM 返回。PM 返回是指向 Supervisor 提交最终短证据包或明确 blocker，不以某一时刻
  是否显示 running 判断；生命周期异常时可恢复/替换同一任务链，但不得启动新 Function。PM 全部返回后，
  把用户要求、真实 Git/GitHub、Role、阻塞和下一步同步到持久文档，再由当前 Supervisor 自动创建新的正式
  Supervisor；只有用户明确说“手动交接”时，才提供完整提示词由用户创建。不得自行改为手动交接或让用户再确认。
  新 Supervisor 实际启动后，旧 Supervisor 停止自己的对话；继任者完成 fresh 接管并确认旧任务自然完成、
  无活动工作后归档旧 Supervisor。用户明确要求手动时保持旧任务可见。没有待返回 PM 时可直接进入持久化与自动交接。

### Role lifecycle truth

- `active` 只表示工具报告的当前活动状态，不等于整个任务生命周期。正式任务必须独立可见、可恢复；
  worktree、branch、commit、Issue/PR 或文档文字不能替代任务/turn 状态。创建已排队、正常运行、自然完成、
  等待验收、归档与异常必须区分。`idle`、`notLoaded` 或非 `active` 本身不证明失败；回读最新 turn 的
  completion/error 与最终证据包后判断。未收到最终返回且任务确已异常中断/不可恢复时才记录 lifecycle 阻塞。
  尚待最终返回或处理异常的已指派任务仍占原并发槽，不能利用暂时 idle 另派第二个 Worker。
- PM 创建 Worker 后必须完成启动验收，并在自己的 README/tracking 中记录 exact task/session ID、模型/reasoning、权限、cwd/worktree 和 baseline。排队尚未 materialize 时记为启动待核验，不记 Active 或失败；只有原请求明确失败、prompt conflict 或 turn error 证明未启动成功时才记启动失败。
- PM 等待 Worker 使用有界等待；timeout/查询错误不是任务失败。桌面读取/等待接口返回旧进度时，按 [操作方式](CODEX_ROLE_WORKFLOW.md#通信等待与续跑)直接读同一 App Server 的最新 turn 和最终返回，不依赖缓存判定失败、完成或重复派遣。
  自然 completed 且已返回证据时进入验收；只有确认 conflict/interrupted/systemError 且任务未完成时保全
  worktree/branch，停止创建第二个 Worker，并按 GITHUB 记录实际阻塞与恢复条件。额度/token 例外也只认 GITHUB。
- PM 是 Worker 的唯一控制者，负责联系、继续、返修、停止、恢复、替换和验收。Supervisor 只收 PM 短证据包并管理 PM lifecycle；不得读取 Worker 未提交 diff、观察测试进程、联系/重启/替换/验收 Worker。
- PM 未汇报时先回读其最新 turn/最终包；仅在确认任务异常中断或不可恢复后判定失联，保全
  branch/worktree/Issue 并按原任务恢复或替换 PM，由 PM 继续处理 Worker。不得因 idle/未加载或单次查询失败
  恢复已自然完成的任务；Supervisor 不越级成为 Worker 控制者。
- 以上是轻量文档规则：不增加脚本硬 gate、后台轮询、审计专项或逐次启动 Reviewer。Reviewer 仍只在全局边界或阶段收敛时临时创建，结论后退出。

## PM 划分

当前 18 PM 保留必要的后端领域分离，并将全部 Web UI 合并为一个分阶段 PM：

- Client/Binding 与 Draft/Revision 继续分开，因为它们是两个独立状态生命周期；
- Xray Model 与 Compiler 分开，避免模型语义和渲染组合同时过重；
- Controller Deployment 与 Node Apply 分开，清晰表达中心编排和节点执行；
- Telemetry 与 Traffic/Quota 分开，避免“观察状态”和“改变状态”混在一起；
- UI 合并为一个 PM，但按 Wave 分里程碑执行，PM Agent 会话可重建，不需要长期保留隐藏上下文。

唯一 PM 列表、现行数量与领域路由见 [`docs/routes/PM_INDEX.md`](../routes/PM_INDEX.md)，本文件不复制。

## 实施顺序

### 全局并发规则

以下是默认上限；用户对当前任务的明确收紧要求优先，按其适用轮次执行，不把临时运行限制改写为长期矩阵。

- 非 Zcode 场景下，活动正式 Session 总数最多 5 个并包含 Supervisor：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`。允许 `Supervisor + 2 PM + 2 Worker` 两条完整链并行；Reviewer 也计入总数，创建 Reviewer 时必须保证总数不超过 5，并由 Supervisor 判断是否暂停一条实现链以避免全局判断与冲突实现同时推进。
- Supervisor 在上述总额度内安排 Role；Wave 表示依赖阶段，不表示同一 Wave 的全部 PM 必须同时启动。最多只能有 2 个活动 PM，每个 PM 只能有 1 个 Active Worker。Subagent 不能作为绕过正式 Session、PM 数或 Active Worker 上限的替代 Role。
- PM 默认隔离 owned paths 和状态生命周期；共享 contract 必须只有一个落盘负责人，consumer/reviewer 不并发修改同一文件。
- 并发前检查 owned paths、共享 contracts、`go.mod`、router、migration 与 provider/consumer 依赖；任何一项存在未解决交集时先冻结最小接口。
- 每个 PM 仍只维护一个 Active Worker。不同 PM 的 Worker 可以并行，前提是不会修改同一文件或等待彼此尚未定义的契约。
- Wave 1 推荐分批：PM00先建立最小共享 contracts；随后在依赖和路径隔离时从 PM01、PM05、PM16 中选择最多 2 个 PM 并行，不得同时激活 3 个 PM。
- 并发用于加快能力交付，不得用并发数量替代端到端集成。

以上是 current 并发 canonical。已删除旧规划中被替代的 Role、PM、路径 ownership、合并和并发规则，不保留第二套执行入口。

### Repository Intake

Reviewer 查看真实仓库、工具链和现有代码，核对 Git 基线，确认代码目录和 Wave 1 起步方式。基线缺失时先报告；只有明确授权文档集成及允许路径后才落盘。Reviewer 不代写领域实现。

### Wave 1 — 基础骨架

- PM00：Controller 启动、SQLite core、Task、HTTP common。
- PM01：Node install/agent/UDS/state core。
- PM05：Xray Neutral IR、Inbound、Outbound 和基础校验。
- PM16：历史 Wave 1 仅建立 React/Vite 壳、路由和 API client 边界；production mock 已移除。测试 fixture
  只能用于验证，不得进入生产 read path 或冒充真实状态。

推荐顺序：PM00先明确 Go module、result/error/task 的最小形态；PM01、PM05 可并行。PM16 的前端壳独立进行，不等待后端 API。

### Wave 2 — 配置与节点执行主链

- PM02：Node/Credential。
- PM03：SSH/SFTP/Bootstrap。
- PM04：Client/Binding。
- PM17：Draft/Revision/Workspace。
- PM06：Transport/Security/Compiler。
- PM08：Node Core runtime/Bundle Apply（单运行配置）。

关键协作：

- PM02 与 PM03 对齐 `AuthMaterial` 和 SSH executor 接口；
- PM05/PM06 提供 IR 和编译结果，PM17 做 Draft 预览，PM08 消费部署产物；
- PM01 提供 Node command 注册方式，各 Node 领域实现自己的 handler。
- PM07 在 PM08 开始 Bundle Apply 前提前落盘最小 `internal/contracts/bundle` contract；PM08 评审 Node Apply 语义并消费该 contract，不能自行维护第二份 Bundle 类型。PM07 的 Controller deployment 实现仍留在 Wave 3。

### Wave 3 — 部署、状态和核心 UI

- PM07：Controller deployment 和中心 Push 编排。
- PM09：Telemetry/Event/Dashboard read model。
- PM10：Traffic/Quota/Node autonomy。
- PM16 里程碑 A：SPA shell、Dashboard、Node、Xray 配置页面。

UI 的开发预览/测试可以使用隔离 fixture，但 production 必须消费真实 API；provider 暂缺或状态未就绪时
如实显示 unavailable，不得使用 mock/fake 状态填充。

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
3. 中心保存配置并 Push，节点原子应用单套运行配置；
4. Controller 离线时 Node 继续服务并执行本地节点限制及最近下发的用户限制；恢复后补账、汇总跨节点用户用量并同步限制，接受可能超额；证书按已下发策略自治；
5. Relay、Template、Export、System、DD/Restore；
6. UI 能看到最终 JSON、Diff、Task 阶段、日志和状态。

这是一轮全局复核，不扩张为独立治理工程。

## 关键纵向链路

| 用户能力 | 主要 PM 链路 | 边界说明 |
|---|---|---|
| 添加并接管 Node | PM16 UI → PM02 Node/Credential → PM03 SSH/Bootstrap → PM01 Node Platform → PM09 Snapshot | Node 不主动回连；Bootstrap 完成后通过 SSH/IPC 读取状态 |
| 编辑并部署 Xray | PM16 UI → PM17 Draft/Revision → PM05 IR → PM06 Compiler → PM07 Controller Deployment → PM03 SSH → PM08 Node Apply | Web 不拼 JSON；Compiler 不连 SSH；PM07 落盘共享 Bundle contract，PM08 评审并消费；中心持久保存配置并 Push；Node 只有一套运行配置，负责原子应用 |
| 流量、配额和到期自治 | PM10 Policy/Counter/Quota/Enforcement → PM07 Bundle contract/Deployment → PM08 Apply/Xray runtime → PM09 Snapshot/Dashboard → PM16 UI | 节点额度独立，耗尽禁用本节点全部用户；用户额度跨节点累计；Node 执行本地及最近下发限制，中心恢复连接后补账汇总并同步限制；离线继续服务并接受可能超额 |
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

普通 CRUD 和薄 adapter 只需编译、smoke 或最小调用方证据；Compiler、Apply、Counter、Quota、恢复等高价值状态行为只保留证明其核心状态转换的最小针对性测试。测试范围以当前明确需求、改动链路和真实高价值风险为边界，不为理论输入、低概率场景或无需求防御增加排列组合。不得为了测试数量、覆盖率、全量 lint、低价值边界或与当前功能无关的回归矩阵增加工作；这些不得阻塞功能合并。

功能实现、可运行主链和鲁棒恢复始终优先；任何钻牛角尖或延迟功能推进的行为都不允许。安全只保留凭据不泄露、危险操作目标明确且可恢复、错误输入不破坏核心状态这类直接影响功能正确性的最低边界，其余安全类工作一律不做。禁止把任务扩张为独立安全、攻击防御、权限治理、合规、形式审计或非功能测试工程，也禁止无需求引入过度防御代码、无限重试、多层异常捕获、理论性输入校验或基本不会发生场景的复杂兜底。只有用户或冻结产品合同明确授权时才保留未完成债，并记录范围和退出条件。

### 分析、修改与完成红线

1. 开始开发、调试或逆向分析前，先理解当前代码结构、业务目标、系统架构、调用关系和影响范围；用户目标是所有判断的首要标准，不得从局部信息直接推断整体逻辑。
2. 信息不足时，结合业务流程建立最小假设，用代码、工具、运行证据或已有上下文验证，再根据结果调整方案；只有验证后仍缺少会改变产品方向或授权范围的事实，才沿 Role 链上报并由 Supervisor 决定是否询问用户。
3. 修改优先最小范围并保持现有架构和代码风格；主流程与支线逻辑分离，不为了表面完成需求引入不合理设计，也不主动新增无需求抽象层、配置项或扩展机制。
4. 使用最少且清晰的代码完成正确业务逻辑。终极要求是代码逻辑自洽、调用正确、数据流闭环，避免冗余兜底和过度设计。
5. 完成后必须复查：修改链路是否完整、调用关系是否正确、数据流是否闭环、是否引入无意义代码、是否破坏主业务流程。任一项不能由 diff、代码或最小运行证据证明时，不得声明完成。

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
- PM → Supervisor：短证据包包含 branch/commit 或 PR、README 状态变化、可复查验证和跨 PM 交接。Supervisor 在 Wave/contract 边界抽查真实 Git 和 PM 已提交的关键验证证据；需要补充运行验证时交 PM 执行，不亲自做产品终验，也不以口头汇报代替完成证据。

GitHub 的具体 Issue、分支和 PR 规则见 `docs/core/GITHUB.md`。

## 文档与完成责任

先理解相关文档及引用关系，再直接删除无效、过时、错误和冗余内容，不用历史标记或新快照代替清理。各Role只保留仍有效的接口合同、必要验证证据及用户原文；相关索引、引用和调用说明同轮修正。此规则不授权删除业务代码。

- 所有 Role 都必须在启动、执行关键节点和收口时检查自己 ownership 内的 current、route/index、历史迁移
  与交接：去重、修正过时“当前”、保留有效事实，并按 [`archive/README.md`](../archive/README.md#维护规则)
  判断是否迁移历史。文档责任不扩大路径权限；跨 ownership 问题必须给 owning Role 精确交接。
- 文档更新涉及在工作任务时，发布者必须立即提供可取得的路径、commit/PR及变化，并沿Role链通知所有受影响的活动Role：Supervisor联系PM/Reviewer，PM负责传给Worker；跨PM由Supervisor协调。不得只留在未发布的本地分支，或等任务结束才传播。
- 接收Role在继续依赖该内容的工作前，按[GITHUB](GITHUB.md#相关文档的及时同步)取得最新文档、更新自己工作分支并回执版本与集成状态。创建者核回执，不把“已发消息”当成“已取得”；有冲突给owning Role处理，不扩大路径权限、不越级管理Worker。
- Supervisor 负责自己权属文档的修改、唯一文档 Issue/branch/PR 与合并收口；这不授予产品 PR 合并权。
  更新用户裁决、Supervisor current、高层状态和全局路由/索引一致性，并检查创建的 Reviewer/PM
  是否完成各自文档收口；不替它们整理领域细节。
- Reviewer 整理本次分析输出，列出需要修正的 route/index/archive 和 owning Role。普通只读 Review 不直接
  改未授权文件；若结论需要落盘，创建者必须明确文档集成任务和允许路径后再结束该链。
- PM 更新自己的 README/PLAN、tracking issue、Active Worker/branch/PR、领域状态、领域路由/索引、交接
  和技术债；验收 Worker 时负责完成超出 Worker 允许路径的迁移、去重和索引更新。
- Worker 更新自己的任务文件、实现、Function Issue/PR 证据，并在允许文档路径内标记 current/历史边界。
  若迁移需要修改领域或全局索引，Worker 给 PM 精确位置和建议，PM 在验收时完成。
- Subagent 只向父 Session 返回结果，不拥有独立 Role 状态。

任何“完成”声明都必须有实际差异、GitHub 状态和可复现验证证据。普通产品 PR 由 integrating PM 合并并
同步收口 Issue、PM current、Worker Session、远端分支和其管理的临时 worktree；PM Session 的结束/归档由 Supervisor 管理。Supervisor 核对高层生命周期，
不执行产品 PR 合并或代码终验。

## Supervisor 高层核对

1. 以 `core/STATUS.md`、Milestone 和 PM tracking issue 建立全局能力视图；
2. 依据 owned paths、共享 contract 和调用边选择最多 2 个无冲突 PM，每个 PM 最多运行 1 个 Worker；
3. 对照 PM 短证据、PR、Function IDs 和验证结果确认真实完成度，不做逐行终验；
4. 检查 provider/consumer 交接是否已经被实际调用方消费，而不是只定义空接口；
5. 出现 ownership、共享状态、Wave 或产品范围冲突时，按任务连续性安排阶段性 Reviewer；同一任务恢复不重复新建；
6. 每批任务启动前和 integrating PM 收口后核对 Open PR、远端分支、worktree、本地分支与正式 Role；
   脏 worktree 只登记阻塞、不强删；
7. 每个 Wave 结束由对应 PM 提供可运行的端到端用户能力证据，Supervisor 核对其范围与缺口，不以函数数量或 PR 数量代替产品进度。
