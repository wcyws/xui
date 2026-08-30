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

本文件是 Role、Session、责任、并发和交付矩阵的唯一 canonical。启动顺序只在
[`docs/README.md`](../README.md#唯一启动链) 定义，routes 只补充各 Role 特有动作。

## 责任矩阵

| Role | 创建/管理对象 | 负责 | 不负责 |
|---|---|---|---|
| Supervisor | 创建 Reviewer/PM，管理其 Session 生命周期 | 用户裁决、产品方向、高层状态、跨 PM 冲突、全局入口/路由一致性、下级文档责任提醒与生命周期核对；启用 Zcode 时只核对异步任务价值、主线依赖与冲突 | 创建或管理 Worker、亲自为 Zcode 找活/冻结任务、包办领域文档、实现、代码终验、返修、普通 PR 合并 |
| Reviewer | 无下级 Role | 阶段性全局分析；整理本次输出并指出漂移、无效内容和 owning Role；允许路径明确时落盘文档集成 | 普通 PR 审批、PM 日常进度、Worker 管理、领域实现、越权修改未授权文档 |
| PM | 创建并管理自己的 Worker | 领域拆解、Worker 启动/指导/返修/验收、本领域集成、普通产品 PR 合并与收口、领域 current/route、PM README/tracking 及无效文档清理；启用 Zcode 时在正常工作中低成本投递并异步回收本领域任务 | 其他 PM 状态、为 Zcode 另做高成本选题/合同工程、把 Worker 管理或领域文档整理上交 Supervisor |
| Worker | 无正式下级 Role | 自己的最小任务、实现、最小验证、任务 current/证据；在允许路径内清理本任务文档 | PM tracking、ownership、其他 PM 或全局 canonical 状态、越权整理其他文档、读取或管理 Zcode 接口 |

在 Codex 正式 Role 链内，用户只与 Supervisor 对话。独立 Zcode 执行端的单次 bootstrap 不属于正式 Role。
普通工具、权限、环境、拆分和实现选择由对应 Role 在职责内解决；只有会改变
产品方向或扩大授权范围的 blocker 沿 Worker → PM → Supervisor 或 Reviewer → Supervisor 上报。

## Role 模型与 Session 生命周期

| Role | 固定模型 | Reasoning | 新 Session 创建者 |
|---|---|---|---|
| Supervisor | `gpt-5.6-sol` | `medium` | 用户；或当前 Supervisor（正式交接） |
| Reviewer | `gpt-5.6-sol` | `medium` | Supervisor |
| PM | `gpt-5.6-sol` | `medium` | Supervisor |
| Worker | `gpt-5.6-luna` | `max` | 所属 PM |

- 本表仅适用于 XUI；后续模型升级必须由用户明确通知。
- 本表与本节只适用于 Codex 正式 Role。current 要求记录 Zcode 已启用时，Supervisor、PM 按唯一启动链
  读取并执行 [`ZCODE_COLLABORATION.md`](ZCODE_COLLABORATION.md)；Reviewer 仅在任务涉及 Zcode
  ownership、队列或下一 Function 排重时读；普通 Worker 不读取或管理 Zcode，只向 PM 报告候选。本文件
  不复制协议。
- 后续恢复正式 Codex Role 链：Supervisor 创建独立 Reviewer/PM Session，PM 创建独立 Worker Session；模型、reasoning、ownership、文档和 GitHub 规则按本节执行。
- 创建者必须在每个 Supervisor/Reviewer/PM/Worker 启动提示中显式写明：唯一启动链、Role route、权属 current、
  允许的代码与文档路径、阶段性整理责任、无效内容删除/必要历史保留责任和冲突上报链。历史不是默认
  intake；只有任务确实需要时才点名一份需要展开的历史对象。
  新 Supervisor 的提示还必须明确其轻量职责边界、主动监控上下文污染、与 Reviewer/PM 多轮通信后的
  职责漂移自检，以及以 fresh Role/Git/GitHub/catalog/代码事实接管；口头假设“对方会自行知道”不算
  完成启动交接。
- 正式交接先完成仓库 current 文档持久化，再创建或恢复目标 Session。启动提示只路由唯一启动链、Role
  route、权属 current 和 fresh 核验对象；职责、状态、阻塞、依赖和下一步必须能从 current 文档与 fresh
  事实独立恢复，不能只存在于提示词、聊天摘要或口头交接中。
- 每个正式 Role 的新任务必须创建新 Session，旧 Session 不改派为新的 Role 任务。
- “正式 Session”是通过 Codex 新建任务/Session 流程创建、在任务列表中独立可见并可恢复的会话；spawn/subagent、同一会话内的辅助 agent 或仅切换模型均不算正式 Role Session。
- Subagent 是正式 Session 内的辅助单元，不是正式 Role，不受本表模型和 Session 限制；Worker 也可以调用自己的 Subagent。不得用 Subagent 冒充 Reviewer/PM/Worker、绕过新 Session 或并发限制、接管另一 Role 的 ownership，或替代持久交接。
- 新建正式 Session 时必须在创建界面选择“完全访问”，启动后由创建者核验真实用户、HOME、cwd/worktree、filesystem/sandbox 与 approval 状态；无法确认完全访问则不启动该 Role。
- 正式 Role 只在创建流程实际分配给该 Session 的 cwd/worktree 工作。启动提示中的项目路径不能覆盖分配
  的 cwd，也不得把共享 `/work/xui` 或其他 Role 的 worktree 切到自己的产品分支；需要核验共享 main 时只做
  fresh 只读检查。只有 Session 本身明确以 `/work/xui` 为分配 cwd 时，才可在那里执行本 Role 的允许操作。
- 所有 Role 在各自 Linux Docker/隔离开发容器内必须具备 root 级系统操作能力，同时保留当前 Linux 用户
  自己的 HOME、Codex HOME、配置、认证和 token。这里约束的是权限能力，不把 Supervisor/Reviewer/PM/
  Worker 映射到特定 Linux 用户名，也不要求有效 UID 必须为 `root`；当前用户通过完全访问、sudo 等方式
  具备所需能力即可。缺少编译器、运行时、系统包、CLI 或依赖时直接安装；功能需要时可自行删除包、
  调整系统设置或修复环境，无需用户批准，不得因普通环境或权限问题停滞。交接只需简短记录对可复现
  开发环境有影响的变更。
- 同一 Role/任务链的新建、恢复、替换和 handoff 默认必须在创建者当前 Linux 用户对应的 saved project/
  host 中完成；“Role 不绑定用户名”不得解释为可跨用户寻找可用 token。只有用户明确指定变更 Linux 用户
  时才可迁移。当前用户的 token、credits 或 usage limit 不可用时不记为项目 blocker：保全原 Session、
  current、branch 和 worktree，不归档、不创建替代 Role，也不得选择另一 Linux 用户、HOME、Codex HOME、
  认证或 token 作为 fallback；等待用户重置。用户随后发送“继续”即是同一 Linux 用户下额度恢复的权威
  信号，创建者直接续跑原 Role/任务链，不再询问或额外探测额度。
- PM Session 的生命周期由 Supervisor 控制。Supervisor 根据领域连续性、当前任务、上下文质量和持久证据决定 PM 的创建、保留、结束或重建；PM 负责自己唯一 Active Worker 的完整生命周期，Worker 粒度和结束规则不变。
- Supervisor 自身出现明显上下文过载、历史噪声开始影响当前需求理解时，不得继续调度来“撑完”任务。
  先暂停新调度，但不催促、中断或强停已指派 PM/Worker；允许 PM 完成当前指派任务，并等待冻结时全部
  尚未返回的已指派 PM 返回。PM 返回是指向 Supervisor 提交最终短证据包或明确 blocker，不以某一时刻
  是否显示 running 判断；生命周期异常时可恢复/替换同一任务链，但不得启动新 Function。PM 全部返回后，
  把用户要求、真实 Git/GitHub、Role、阻塞和下一步同步到持久文档，再由当前 Supervisor 创建新的正式
  Supervisor，或提供完整提示词由用户创建。继任者完成 fresh 接管并确认后，由继任者归档旧 Supervisor；
  没有待返回 PM 时可直接进入持久化与交接。

### Role lifecycle truth

- Role 只有在正式 Session 列表中独立可见、可恢复且状态为 `active` 时才计为 Active。worktree、dirty diff、进程、branch、commit、Issue/PR 或文档文字只能证明持久/Git 状态，不能替代 Session 活动证据；正式 Session 停止或不可见而这些状态仍存在时，判 Role lifecycle RED。
- PM 创建 Worker 后必须完成启动验收，并在自己的 README/tracking 中记录 exact task/session ID、模型/reasoning、权限、cwd/worktree 和 baseline。启动未 materialize、prompt conflict、`stopped` 或 `systemError` 都是启动失败，不得记为 Active。
- PM 等待 Worker 使用 bounded wait；timeout 或工具错误后立即重查正式 Session 终态。发现 conflict/stopped/systemError 时保全现有 worktree 和 branch，不读取为“进度”、不再创建第二个 Worker；PM 更新 README/tracking 并向 Supervisor 返回 blocker 与恢复条件。
- 上述启动失败中若 fresh 错误明确仅为当前用户 token、credits 或 usage limit 不可用，则使用本节的等待用户
  重置例外：该 Role 不记为 Active，也不记项目 blocker/RED；原 Session 保持可见且不归档，不创建替代
  Session。用户发送“继续”即表示同一 Linux 用户下额度已恢复，创建者直接继续该 Session，不再询问或
  额外探测；其他 conflict/stopped/systemError 仍按普通失败处理。
- PM 是 Worker 的唯一控制者，负责联系、继续、返修、停止、恢复、替换和验收。Supervisor 只收 PM 短证据包并管理 PM lifecycle；不得读取 Worker 未提交 diff、观察测试进程、联系/重启/替换/验收 Worker。
- 若 PM 未汇报且正式 PM Session 已停止或不可见，Supervisor 判定 PM 链失联，保全 branch/worktree/Issue 状态并恢复或替换 PM Session；恢复后的 PM 再处理 Worker。Supervisor 不因链失联而越级成为 Worker 控制者。
- 以上是轻量文档规则：不增加脚本硬 gate、后台轮询、审计专项或逐次启动 Reviewer。Reviewer 仍只在全局边界或阶段收敛时临时创建，结论后退出。

## PM 划分

21 PM 方案把 16 个前端函数拆成了 4 个 PM，协调成本高于实现成本；同时出现 PM README 内容串位，说明拆分过细后文档维护反而更容易漂移。

当前 18 PM 保留必要的后端领域分离，并将全部 Web UI 合并为一个分阶段 PM：

- Client/Binding 与 Draft/Revision 继续分开，因为它们是两个独立状态生命周期；
- Xray Model 与 Compiler 分开，避免模型语义和渲染组合同时过重；
- Controller Deployment 与 Node Apply 分开，清晰表达中心编排和节点执行；
- Telemetry 与 Traffic/Quota 分开，避免“观察状态”和“改变状态”混在一起；
- UI 合并为一个 PM，但按 Wave 分里程碑执行，PM Agent 会话可重建，不需要长期保留隐藏上下文。

当前最大范围为 45 个 Function ID / 131 Points，最小范围为 16 个 Function ID / 38 Points。唯一 PM 列表
和领域路由见 [`docs/routes/PM_INDEX.md`](../routes/PM_INDEX.md)，本文件不复制。

## 实施顺序

### 全局并发规则

- Codex 活动正式 Session 总数最多 5 个并包含 Supervisor：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`。允许 `Supervisor + 2 PM + 2 Worker` 两条完整链并行；Reviewer 也计入总数，创建 Reviewer 时必须保证总数不超过 5，并由 Supervisor 判断是否暂停一条实现链以避免全局判断与冲突实现同时推进。Zcode 委派项不是正式 Codex Worker/Session，其外部 Builder/Checker 不占 Codex Session 或 PM Active Worker 槽；同一任务仍禁止重复派 Codex Worker。
- Supervisor 在上述总额度内安排 Role；Wave 表示依赖阶段，不表示同一 Wave 的全部 PM 必须同时启动。最多只能有 2 个活动 PM，每个 PM 只能有 1 个 Active Worker。Subagent 不能作为绕过正式 Session、PM 数或 Active Worker 上限的替代 Role。
- 启用 Zcode 时仍只有一个正式 Supervisor。Codex 主线 PM/Worker 持续推进；返回项可由第二个、路径隔离
  的 integrating PM 在现有“最多 2 PM”额度内异步验收；已有 PM 只在当前主线任务的自然边界接收，不得
  向运行中的 PM/Worker 插单。没有空闲额度时停放在 `codex-review`，不得暂停主线腾位。任何冲突都由
  Zcode 让路。
- PM 默认隔离 owned paths 和状态生命周期；共享 contract 必须只有一个落盘负责人，consumer/reviewer 不并发修改同一文件。
- 并发前检查 owned paths、共享 contracts、`go.mod`、router、migration 与 provider/consumer 依赖；任何一项存在未解决交集时先冻结最小接口。
- 每个 PM 仍只维护一个 Active Worker。不同 PM 的 Worker 可以并行，前提是不会修改同一文件或等待彼此尚未定义的契约。
- Wave 1 推荐分批：PM00先建立最小共享 contracts；随后在依赖和路径隔离时从 PM01、PM05、PM16 中选择最多 2 个 PM 并行，不得同时激活 3 个 PM。
- 并发用于加快能力交付，不得用并发数量替代端到端集成。

以上是 current 并发 canonical。`source/planning_v2.0/` 中旧的 Role、PM、路径 ownership、合并和并发
规则不执行。

### Repository Intake

Reviewer查看真实仓库、工具链和现有代码，建立 Git 基线，确认代码目录和 Wave 1 起步方式。Reviewer只做全局判断，不代写领域实现。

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

普通 CRUD 和薄 adapter 只需编译、smoke 或最小调用方证据；Compiler、Slot、Counter、Quota、恢复等高价值状态行为只保留证明其核心状态转换的最小针对性测试。测试范围以当前明确需求、改动链路和真实高价值风险为边界，不为理论输入、低概率场景或无需求防御增加排列组合。不得为了测试数量、覆盖率、全量 lint、低价值边界或与当前功能无关的回归矩阵增加工作；这些不得阻塞功能合并。

功能实现、可运行主链和鲁棒恢复始终优先；任何钻牛角尖或延迟功能推进的行为都不允许。安全只保留凭据不泄露、危险操作目标明确且可恢复、错误输入不破坏核心状态这类直接影响功能正确性的最低边界，其余安全类工作一律不做。禁止把任务扩张为独立安全、攻击防御、权限治理、合规、形式审计或非功能测试工程，也禁止无需求引入过度防御代码、无限重试、多层异常捕获、理论性输入校验或基本不会发生场景的复杂兜底。暂时难以实现时先采用最小、可观察、可恢复的工作方案并记录技术债。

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
- PM → Supervisor：短证据包包含 branch/commit 或 PR、README 状态变化、可复查验证和跨 PM 交接。Supervisor 在 Wave/contract 边界抽查真实 Git 和关键测试，不以口头汇报代替完成证据。

GitHub 的具体 Issue、分支和 PR 规则见 `docs/core/GITHUB.md`。

## 文档与完成责任

- 所有 Role 都必须在启动、执行关键节点和收口时检查自己 ownership 内的 current、入口/路由、历史与
  交接：去重、修正过时“当前”、保留有效事实。已经落实且仍需追溯当时裁决或证据的内容才进入 archive；
  完全作废、错误且无追溯价值的文档直接删除，不创建 archive、索引或路由占位。文档责任不扩大路径权限；
  跨 ownership 问题必须给 owning Role 精确交接。
- 整理必须产生实际效果：current 能独立恢复职责、状态、阻塞、依赖和下一步；同一事实只在 owning
-  canonical 展开，其他文件只给短摘要和链接；已收口流水移出 current；保留下来的入口、路由或历史索引
  在同一 lifecycle 内同步。只追加“需要整理”、只改日期或把旧段落移到文件顶部，不算完成。
- Supervisor 更新用户裁决、Supervisor current、高层状态和全局路由/索引一致性，并检查创建的 Reviewer/PM
  是否完成各自文档收口；不替它们整理领域细节。
- Reviewer 整理本次分析输出，列出应修正的入口/current、应删除的无效内容和 owning Role。普通只读 Review 不直接
  改未授权文件；若结论需要落盘，创建者必须明确文档集成任务和允许路径后再结束该链。
- PM 更新自己的 README/PLAN、tracking issue、Active Worker/branch/PR、领域状态、领域路由、交接和技术债；
  验收 Worker 时负责完成超出 Worker 允许路径的删除、迁移和去重。
- Worker 更新自己的任务文件、实现、Function Issue/PR 证据，并在允许文档路径内标记 current/历史边界。
  若迁移需要修改领域或全局索引，Worker 给 PM 精确位置和建议，PM 在验收时完成。
- Subagent 只向父 Session 返回结果，不拥有独立 Role 状态。

整理频率由 Role 对自己的生命周期负责：Supervisor 至少在换届前；Reviewer 在返回最终结论或文档集成
PR 前；PM 在启动/验收每个 Worker、Function 收口和自身交接前；Worker 在 Ready handoff 前。任一 Role
发现重复、过时 current、索引漏项、无用文档或历史堆积时，不等待固定周期，立即在允许路径内整理、删除
或向 owning Role 提交精确交接。创建者/上级 Role 在 lifecycle 收口时核对结果，不以提示词里写过文档责任
代替实际检查。

任何“完成”声明都必须有实际差异、GitHub 状态和可复现验证证据。普通产品 PR 由 integrating PM 合并并
同步收口 Issue、PM current、Worker/PM Session、远端分支和 worktree；Supervisor 只核对高层生命周期，
不执行合并或代码终验。

## Supervisor 高层核对

1. 以 `core/STATUS.md`、Milestone 和 PM tracking issue 建立全局能力视图；
2. 依据 owned paths、共享 contract 和调用边选择最多 2 个无冲突 PM，每个 PM 最多运行 1 个 Worker；
3. 对照 PM 短证据、PR、Function IDs 和验证结果确认真实完成度，不做逐行终验；
4. 检查 provider/consumer 交接是否已经被实际调用方消费，而不是只定义空接口；
5. 出现 ownership、共享状态、Wave 或产品范围冲突时，新建阶段性 Reviewer Session；
6. 每批任务启动前和 integrating PM 收口后核对 Open PR、远端分支、worktree、本地分支与正式 Role；
   脏 worktree 只登记阻塞、不强删；
7. 每个 Wave 结束验证可运行的端到端用户能力，不以函数数量或 PR 数量代替产品进度。
