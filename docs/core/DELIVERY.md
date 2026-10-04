# XUI Role 与交付规则

本文件唯一规定职责、模型、并发、Session 和完成责任。启动顺序只见 [docs/README](../README.md#唯一启动链)，
工具操作见 [CODEX_ROLE_WORKFLOW](CODEX_ROLE_WORKFLOW.md)，GitHub 收口见 [GITHUB](GITHUB.md)。

## 责任矩阵

| Role | 管理对象 | 责任与边界 |
|---|---|---|
| Supervisor | Reviewer、PM | 唯一面向用户；对能力目标、关键路径、任务价值/粒度与纠偏决定负责，承担自身上下文适任判断与及时继任责任，维护全局文档及下级生命周期。不得管理/联系/验收 Worker、读其未提交 diff、亲自实现/终验/返修/合并产品 PR |
| Reviewer | 无正式下级 | 必要的跨 PM、架构、ownership、Reference 或阶段判断；默认只读，明确授权及路径后可集成文档；不是普通 PR 审批层 |
| PM | 自己唯一未收口 Worker | 对一段能力目标的规划、真实集成、独立验收、产品合并和收口负责；指导/返修与领域文档、下游交接不转交 Supervisor |
| Worker | 无正式下级 | 完成一个内聚的可验收结果，自主选择普通实现方法，提供最小验证和错误前提的反证；不管理 PM tracking、全局状态或其他 owner |

普通工具/环境/实现选择由负责 Role 解决；真实产品或授权冲突沿 Worker→PM→Supervisor、Reviewer→Supervisor 上报。

## Role 模型与 Session 生命周期

| Role | 默认 model / effort | 默认至上限的可选升档 | 创建者 |
|---|---|---|---|
| Supervisor | `gpt-6-astra/medium` | `gpt-6-astra/high` | 用户（可在新账号直接创建）；通常由可运行的前任 Supervisor 创建 |
| Reviewer | `gpt-6.1-sol/max` | `gpt-6-astra/medium`、`gpt-6-astra/high` | Supervisor |
| PM | `gpt-6.1-sol/max` | `gpt-6-astra/medium` | Supervisor |
| Worker | `gpt-6.1-sol/high` | `gpt-6.1-sol/xhigh`、`gpt-6.1-sol/max`、`gpt-6-astra/medium` | 所属 PM |

创建者先依据任务的判断难度、实现风险和上下文决定初始配置，在原任务用一句话说明主要难点及所选配置为何适用；已核清的有界工作用默认，难判断或难实现时可在该 Role 的默认到上限之间选择中间档或最高档。模型与 effort 分别传参。表内顺序是用户授权的升档顺序，不表示不同模型的 effort 或实测能力可直接等价比较。
所有 Role 禁止 `ultra`；Sol 只允许 high/xhigh/max，Astra 只允许 medium/high，且仍受各行上限约束。PM/Reviewer 不降到 Sol high/xhigh，PM/Worker 不升到 Astra high。其余获准 Codex 辅助角色用 `gpt-6.1-sol/max`，不借辅助角色绕过矩阵或正式职责。
**创建前选初始配置，原会话的新 turn 可按上表升档。** 直接管理者根据实际难点决定允许范围内的升档，无需逐次请用户；Supervisor 自身配置由用户或正式交接时的创建者选择。默认沿用最近已核配置，只能向上，不自动降回默认。原任务记录原因及生效 turn/config，下一 turn 延续原目标、合同、未完成工作与证据；不因换模型重开范围或重做已验工作。运行中不能通过 steer 更换 model/effort，不为换档中断、重建或重复派遣；自然 turn 结束且原任务确需继续时，由直接管理者通过原 thread 的新 turn 显式传参并核实际配置。已完成/accepted 任务不为升档重启，换档也不扩权限。官方支持与本机工具依据、质量/缓存边界见[本轮来源](../archive/2026-10-02_ROLE_FRAMEWORK.md#校正与复核1775)。

任务变化或反复返修暴露出原选型未覆盖的判断/实现难点时，直接管理者在原任务说明继续当前配置或升档的依据；先分清合同缺口、环境故障与判断难点，额度失败本身不要求升档。未到可换档的新turn时只记录决定，到时核实际生效；已到本Role上限仍不能解决的，沿原职责链处理具体问题，不突破上限。非默认初始选型和后续实际升档随现有任务/交付短报说明原因、配置和证据，由Supervisor向用户说明有意义的变化；不另设周期复审或为展示调整而换档。Supervisor自身适任风险仍按[交接规则](../routes/SUPERVISOR.md#持续推进与交接)处理。

- 正式 Role 必须是独立、持久、可见、可按同一 threadId 恢复的会话。App Server 的独立会话符合要求；辅助 agent 不算正式 Role，不改变 ownership，也不能绕过并发。只有父任务获准时才使用辅助 agent。
- 所有正式 Role 统一使用项目附属工具 role-mailbox；创建者登记本人、直接上级与原会话关系，操作只见 CODEX_ROLE_WORKFLOW。任务合同和交付事实继续在文档/GitHub，消息箱不另建项目计划或替 Role 判断。
- 新 Role/独立新目标用新 Session；PM 在同一能力目标内可连续管理多个独立可验收任务，不随函数或小 PR 重建。Worker 同一任务的实现、返修、恢复沿原 ID、Issue、branch/PR；明确授权换账号时按下方账号切换转交原任务，完成后新的独立任务用新 Worker。上下文已影响判断时按原链交接，不把复用变成无限长会话。已交付能力不重复实施；旧轮停令不自动延伸到独立新目标，同一 Role 的显式暂停按下方门槛解除。
- 创建无需逐次批准。请求失败或结果不明时保留原请求，只读核原结果，禁止重复新建/另派替代来取回复。排队 ID 不等于真实 threadId；取得 ID 后处理原 Session。
- 实际权限为完全访问、`approvalPolicy=never`；每个 Role 使用当前 Linux 用户自己的 HOME/CODEX_HOME、配置、认证与 token，具备 root 级系统操作能力（可由 sudo 提供，不要求用户名/UID=root）。普通依赖/权限问题自行修复，只记录影响复现的环境变化。
- assigned cwd 不等于必须隔离。Supervisor 可在分配的共享根协调及交付自身文档；需要写入的下级由创建者先分配项目 `.worktrees/` 中的工作树，再启动会话。PM 分配 Worker；同一产品任务只有一条实现分支/PR，可用 detached Worker 返回提交。只读 Reviewer 可用明确只读 cwd。
- 不自行换到他人目录或另建自己的替代工作区。分配下级工作树属于创建者职责。启动时核实际路径/branch或detached/HEAD/允许路径；差异先按 current 和实际元数据判断，不继承旧任务的隔离方式。
- 不覆盖他人未提交成果；main 干净可快进时同步 origin/main。明确保全的 worktree/ref/bundle 不因归档或旧文档删除而清理；共享 `/work/xui` 永不回收。

创建者必须给下级的最小上下文：任务与直接上级、实际 cwd/分支或detached/基线、唯一启动入口、Role route、
必须读取的 current 章节及本任务对应的产品行为/框架依赖、允许代码/文档路径、完整适用输入输出与直接依赖、最小交付结果和完成证据、文档整理/按影响同步/索引责任、
**确需**展开的历史对象及原因、冲突上报链、本人/上级的消息箱标识与统一通信章节。Supervisor 提示另含轻量职责、持续推进/交接与防漂移自检；
Supervisor/PM 提示链接 Zcode 对应职责。不要复制整套规则、全部 PM 文档或历史到启动提示。

### Role lifecycle truth

- `active` 是工具活动状态；`idle/notLoaded/timeout` 不证明失败或任务完成。服务端接受指令、Role显式received/handled回执、turn结束、delivered交付、上级accepted验收是不同事实，不能互相推定；尚未最终返回/异常待处理的任务占原槽。
- 创建者核真实 threadId、非空 turn、model/effort、权限、环境、cwd/HEAD及列表可见性；PM 在 README/tracking 记 Worker 启动回执。未 materialize 记待核验，不冒报 Active/失败。
- 正常只读消息箱摘要、回执与最终包，收到重要事件后处理；明确异常/证据不足才定向读原会话最新turn或所需items，不默认读取全部聊天、命令和探索过程。桌面缓存冲突时以同一App Server直接结果核对。conflict/interrupted/systemError，或摘要与已合并产品/下级终态矛盾且定向核查确认没有执行剩余收口时，由直接管理者处理原链；`active/error=null`本身不证明业务在推进。查询错误、暂时idle或仅等待时间长不触发中断/重派。恢复核实际版本、路径和任务变化后只做剩余项，不重载未变的全部启动材料、不重复已验产品或重建角色。
- PM 是 Worker 唯一控制者，包括联系、继续、停止、恢复、替换和验收。PM 未返回时 Supervisor 先读 PM 摘要/消息箱，确认异常后处理原 PM lifecycle，由 PM 处理 Worker。
- PM 能力目标内的中间任务/PR完成，用 `status` 更新结果和证据，继续原 PM；Worker 的独立任务照常最终交付、验收和归档。PM 仅在整个获派能力目标完成时 `delivered`，Supervisor 核验后 `accept` 并归档；已 accepted 的 Role 不再接收或发出新指令、继续报告、创建下级或自身继任，不能逐 PR accept PM 后再续派。原证据查询和必要收口继续允许。
- 暂停是独立标记，不解析 phase 文本。本人或直接管理者显式登记暂停；上级暂停由所属链继承，保留消息和原任务，禁止新的自动唤醒。解除须有当前授权并沿原链处理，重连、取版、takeover或新机制启用都不解除暂停；本地解除也不自行启动turn。已在执行的工作按原授权处理，不为静默机制自动中断。原生手动停止、验收、归档与队列的操作边界见[暂停与恢复](CODEX_ROLE_WORKFLOW.md#暂停与恢复)。
- 自然 completed 且已返回结果进入验收/收口，不恢复重做。额度/token/usage-limit 时先按下方区分原链恢复与账号切换，Git与成果保留见 [GITHUB](GITHUB.md#分支生命周期与回收)。
- Supervisor 自身适任判断、主动交接时点与完成顺序只见 [Supervisor route](../routes/SUPERVISOR.md#持续推进与交接)。

### 账号切换与原链恢复

账号切换使用新Linux用户自己的HOME/CODEX_HOME、配置、认证与额度；账号名不限，root级能力可由sudo提供，不复制旧认证。以用户当前意图区分：

| 用户情形 | 执行边界 |
|---|---|
| 明确换账号，未限定范围；默认旧账号已无额度 | 整条活动Role链迁移。新Supervisor承接前任任务，创建同账号PM/Reviewer继任；新PM创建同账号Worker继任。各自定向读取对应前任必要资料并接手，旧模型无需再运行交接turn |
| 明确允许指定旧Role收尾 | 指定Role在旧账号完成一轮，再迁移尚未完成的原任务；已经完成的结果直接验收收口。指定低阶模型收尾仅属该次授权，不改变模型矩阵或自动降档。其余Role仍按整链迁移处理 |
| 在原对话说“继续” | 表示旧账号额度已恢复，沿原Session/原链续跑；没有切换、继任或重派 |

迁移保留原Role标识、直接上级、目标、合同、Issue/branch/PR、已交成果、消息/验收证据及显式暂停；不是新任务。accepted为终态，已交付待验收的结果由新直属上级处理，不为迁移重做成果。新任默认沿用前任最近已核模型配置，仍受本页矩阵及明确例外约束。

由直接上级逐层管理；Supervisor不越级读取Worker实现上下文或创建Worker。对应继任先读持久任务与摘要，缺失时通过已记录的旧服务定向读取前任必要turn/items，Worker自己归纳实现上下文。旧服务只读、清提醒和恢复归档可见性不等于运行旧模型；旧daemon不可用时保留原ID与接手资料缺口，不假称已读，也不要求旧模型额外产出交接。

逐个转交原任务槽，遵守下方并发上限；前任已停止执行、只保留证据时，由继任承接该槽，不把同任务双开当扩容。仍在执行的一轮收尾Role继续占原槽，未有余量不提前启动其继任；不得因迁移强停或同时写同一成果。创建/结果不明沿原请求核验，接手前确认旧任无在途执行，新任完成上下文核验后换绑再执行剩余工作。暂停不因换账号解除，旧指令回执继续绑定原接收thread；新任通过新指令表达剩余工作，不能伪造旧任ack或重放已执行请求。

整链完成以所有仍需执行的Role绑定新账号环境、各层确认原任务/成果和剩余项、旧端提醒清理及实际终态/归档为准；只换Supervisor或原生手动归档不代表整链迁移。明确保留旧账号收尾的Role逐项记录退出条件，在退出前如实报告尚未整体迁完。具体操作见[同任务继任与账号切换](CODEX_ROLE_WORKFLOW.md#同任务继任与账号切换)。

## 全局并发规则

最多 **5 个活动正式 Session（含 Supervisor）**：最多2个PM，每个PM最多1个未收口Worker，Reviewer也占槽。
用户本轮明确收紧时按本轮执行。创建 Reviewer 前核余量及冲突，不靠临时idle腾槽。
并行前核 owned paths、共享contract、go.mod/router/migration与provider-consumer；共享文件有唯一写入owner，
未决交集先冻结最小接口。并发用于交付，不替代端到端集成。

## PM 与 Worker 的实际工作方式

PM 的能力目标与领域知识持久于自己 README/tracking，不依赖隐藏聊天。一个目标可有多个独立交付的任务/PR；同一 PM 同时只维护一个未收口 Worker，不保留无限扩张的实现分支。
Worker 的单位是**一个可验收结果**，可包含多个 Function、同一状态转换的相关分支及必要适配。Function 是合同/ownership索引，不决定 Session、Issue 或 PR 数量；小步提交不等于逐函数新派遣。共享上下文且需共同验证的改动放在同一任务，能独立验证、集成和交付的结果才拆分。
任务冻结产品行为、输入输出、约束、允许路径和最小证据，不默认冻结每行实现或要求前缀字节不可修改。PM 原位更新获准的任务变化并留版本，Worker 自主决定普通实现方法。必须先交内部 provider 时写清真实后续 consumer、接入条件与 owner；不得以“caller仍仅测试”无限接续局部补片。
跨域结果由 Supervisor 一次指定 integrating PM 和必要代码/文档路径（含精确 catalog 字段），永久领域 owner 不变，共享文件仍单写者。授权前逐文件核实际路径；catalog 源与镜像按[导航](../catalog/README.md#从pm找到函数合同)分别点名，不凭同名后缀猜文件。既定业务合同内的整合由该 PM 完成；相关 owner 只判断受影响接口，不自动成为另一层完整验收者。先验证最不确定的共享接口、生产注册和关键调用链，不在未经验证的合同上堆依赖分支。

### 任务决策与完成边界

所有 Role 把以下判断放在现有任务、指派和交付中，不另建审批表或专项：

- 选任务、派遣或冻结时，定位当前用户要求、本人的职责、[ARCHITECTURE](ARCHITECTURE.md)适用框架/依赖方向、[PRODUCT](PRODUCT.md)产品行为及完整适用 Function 合同；Supervisor 说清“推进什么能力、为什么现在做、做到哪里结束”，明确 integrating PM 与必要授权路径；PM 结合真实 provider/consumer 冻结可验收结果和必要证明，负责授权范围内的普通技术细节与证据组织，Supervisor 不逐项代写。只取相关章节，不能以 Function 名、局部签名、旧任务或历史验收清单代替。
- 执行或通信使范围发生变化时，按[用户工作原则](../user/USER_REQUIREMENTS.md#工作原则)判断新增工作的依据，并核原目标、ownership、调用链与文档影响；普通技术先按[参考顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)自主解决。下级发现上级指派/冻结与当前要求、职责、框架或 spec 冲突，暂停该冲突部分并沿原链纠正，其他独立工作继续；冻结本身不是覆盖上位要求的授权。已解决的偏移原位修正任务与相关 current，并同步实际版本，不只留一句提醒。
- Worker 发现错误前提时给出原假设、实际证据、影响与最小调整建议。原范围技术选择/冻结修正由 PM 决定；跨目标优先级/ownership由Supervisor决定；关键业务行为或未授权删除才请用户。需要独立判断时用Reviewer；有新证据可以继续讨论，无新证据不反复转述提醒，处理结果必须落回原任务。
- 完成时按同一范围判断修改链、调用和数据流闭环、主流程与产品含义相符、没有无意义代码，文档及下游交接完整。普通 CRUD/adapter 用编译、smoke 或调用方证据；Compiler/Apply/Counter/Quota/恢复等只证明核心状态转换。PM 独立检查 diff 与实际生产 provider/consumer，亲验约定关键路径，不能仅接受 Worker 的 PASS 文本、测试名或模拟成功。必要证据满足即收口，已验代码未变且仅补文档不重跑产品测试；不因换 Role 重开范围或重跑全部矩阵。
- Supervisor 判断实际成果是否兑现能力目标；连续成果不推进生产入口、同题返修或管理往返不断增加时，调整目标/粒度/owner，必要时定向Reviewer。按下方能力检查点核短证据，交付时核真实能力短包；中间普通阶段变化不触发重新读代码或提前做第二遍验收。证据矛盾、合同变化、边界不清或价值可疑时才定向补查，不复跑产品终验。
- 后继选题先读取最近有效比较的结论、依据版本、未决前提及owner，再对fresh main、相关Issue/PR/Role和受影响provider/consumer核变化。已成立且证据未变的判断引用一次；新交付解除了哪个前提、剩余哪个问题必须说清。既有比较不存在、相关证据失效或确有未决跨域问题时才扩大调查/定向Reviewer；换任、一个PR完成或队列为空本身不触发全局重选。Reviewer只回答本次未决问题，不增加常驻审批层；旧候选和旧SHA仍不构成新派工授权。

跨 PM 普通接口由双方直接对齐，短交接写 provider、consumer、类型/示例、兼容边界及owner；只有共享架构/ownership冲突才用Reviewer。
[PM目录](../routes/PM_INDEX.md)与[阶段/纵向链](DELIVERY_STAGES.md)按调度需要读，不是默认全量上下文。

### 能力检查点

`checkpoint` 提供目标、价值、边界与关键调用链的纠偏证据，默认在以下能力阶段报告：

| 触发 | 报告链 |
|---|---|
| PM 冻结能力范围，形成可验收结果与真实 provider/consumer | PM → Supervisor |
| Worker 首次取得真实集成证据 | Worker → PM |
| PM 形成能力级集成证据 | PM → Supervisor |

只给当前结论、关键证据、剩余边界或反证；不按每次commit/test/小PR触发，不新增阶段审批。没有明确阻塞时下级继续授权工作，上级需要纠偏时沿原链发指令并落回原任务。错误前提、合同冲突或反复返修立即走阻塞/裁决，不等检查点。
不另设固定周期的模型全局复审；程序无法判断完全不报告且运行正常的语义偏移，由检查点、反证与独立验收承担这部分监管。

## 文档与完成责任

- 每个 Role 在自身 ownership/允许路径内维护 current、route/index、有效历史和交接：先理解相关全文与引用，删过时/错误/冗余，保留有效合同、必要证据及用户原文；归档语义见[索引维护规则](../archive/README.md#维护规则)。跨路径问题给 owner 精确位置和影响，不静默忽略、不越权。
- 用户重要表达同轮保全一次并索引；稳定裁决进入对应canonical。STATUS只保存当前控制状态、能力缺口/owner与保全入口；PM current/catalog保存完整有效合同。更新时替换失效状态，不追加逐轮SHA/取版/验收流水。任务保存本次差异和证据入口；日志与历史事实在Issue/PR或archive按需读取，不进入通用启动链。
- 影响在途行为、权限或接口的文档发布后立即沿原 Role 链通知，依赖工作前实际fetch/read/集成并回执；普通证据追加随交付发布，不打断无关分支。细节只认 [GITHUB同步](GITHUB.md#相关文档的及时同步)。
- Supervisor在派遣时将本能力必要的全局事实、接口说明与精确catalog字段一并授权integrating PM同产品PR更新，共享文件保持单写者，永久owner不变；独立全局裁决/通用框架变更才另有Supervisor文档任务。产品与生命周期的记录位置只见[GITHUB](GITHUB.md#分支与-pr)。Reviewer整理本次分析及精确owner建议；获明确路径授权才落盘。PM维护领域README/PLAN、tracking、Worker/PR状态与下游；Worker维护任务/Function证据，超权限索引交PM。
- 普通产品 PR 由 integrating PM 验收/合并，收口 Issue、领域文档、Worker 与其分支/干净工作树；Supervisor管理 PM/Reviewer 结束。文档任务由指定集成者收口，参与总PR仅提交不等于获准合并。具体唯一性与回收见 GITHUB。

## 空闲、等待与唤醒

适用于 Supervisor、Reviewer、PM、Worker 及获准辅助角色。“持续推进”要求有可执行工作时自主推进，不要求没有新事实时持续推理或汇报；不为保持活动状态制造任务。

- 有独立可执行工作就继续；管理者只等未返回下级时，保留原thread、目标和合同，自然结束本turn，由重要事件推送接续处理。下级仍在执行是正常状态，管理者turn结束不表示能力交付或验收。普通进度、回执、暂时idle或工具短超时不触发新指令、全文重读、重复查询或等待播报。
- 没有下级可等待且没有可执行工作时，持久报告一次阻塞/待裁决原因或最终交付后自然结束turn。原任务未完成则由直接管理者有实际安排时沿原链继续；已交付任务只进入验收/收口，不轮询上级是否处理。Supervisor等用户决定或按用户要求停派时，交代所需输入后结束本turn。
- 项目级[机械检查](CODEX_ROLE_WORKFLOW.md#项目级机械检查)承接无报告的运行异常与重要消息投递核查，正常不调用模型、不发聊天消息；异常才交直属管理者处理原链，不凭耗时或turn结束自动重派、中断或验收。`wait`保留[手动诊断](CODEX_ROLE_WORKFLOW.md#手动等待诊断)用途，管理者不长期挂wait维持监管。
- 重要事件、新指令/合同变化及用户询问按当前事项处理并记录结论；本Role或上级链暂停时，收到提醒先核门槛，held即结束turn。必要文档同步和生命周期收口继续履行；没有新证据不重复发送同一请求、进度或结论。

## 状态汇报与高层核对

所有Role在实际阶段变化时更新短状态，收到临时指令后明确回执；普通status、阶段证据追加和ack只保存摘要/回执，不启动上级。blocked、decision、delivered、checkpoint及新运行异常先持久保存，再通过原生queue推送直属上级；不自动逐级转发。PM能解决的自行处理，跨目标/ownership或用户裁决才上报Supervisor。无变化不重复写状态，正常执行和空闲不另设项目定时聊天通知。
原生队列提交/消费、查看、handle处理和accept验收是不同事实。上级一次读取当前重要事项，沿原任务处理并逐条handle；交付仍由直接上级核真实成果再accept。投递合并、去重及暂停门槛只见[通信操作](CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，宿主进度输出不作为业务事件。
无直接上级的Supervisor在消息箱更新自身短状态，裁决请求和最终交付仍在用户任务中报告。

Worker→PM：结果、commit/PR、实际路径、验证与遗留/反证；PM现场核验后→Supervisor：新增能力、真实入口如何证明、剩余缺口及接续owner、交付/生命周期证据链接。Reviewer返回具体问题的判断、依据、影响与owner；辅助agent只向父会话返回。
精确元数据用现有Git/工具结果保存一次并引用，不逐层复制全过程。Supervisor向用户报告能力变化、当前阻塞和取舍，不以Function/PR数或百分比代替进度。新批次和收口后查孤儿分支；能力目标完成时由PM提供可运行结果证据。
