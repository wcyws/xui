# XUI Role 与交付规则

本文件唯一规定职责、模型、并发、Session 和完成责任。启动顺序只见 [docs/README](../README.md#唯一启动链)，
工具操作见 [CODEX_ROLE_WORKFLOW](CODEX_ROLE_WORKFLOW.md)，GitHub 收口见 [GITHUB](GITHUB.md)。

## 责任矩阵

| Role | 管理对象 | 责任与边界 |
|---|---|---|
| Supervisor | Reviewer、PM | 唯一面向用户；裁决/方向、高层状态与依赖、全局文档及下级生命周期。不得管理/联系/验收 Worker、读其未提交 diff、亲自实现/终验/返修/合并产品 PR |
| Reviewer | 无正式下级 | 必要的跨 PM、架构、ownership、Reference 或阶段判断；默认只读，明确授权及路径后可集成文档；不是普通 PR 审批层 |
| PM | 自己唯一未收口 Worker | 领域拆分、启动/指导/返修/验收、集成、产品 PR 合并、领域文档与下游交接；不把这些责任上交 Supervisor |
| Worker | 无正式下级 | 冻结任务范围内实现、最小验证、任务证据；不管理 PM tracking、全局状态或其他 owner |

普通工具/环境/实现选择由负责 Role 解决；真实产品或授权冲突沿 Worker→PM→Supervisor、Reviewer→Supervisor 上报。

## Role 模型与 Session 生命周期

| Role | model | effort | 创建者 |
|---|---|---|---|
| Supervisor | `gpt-6-astra` | `medium` | 用户；正式交接时为前任 Supervisor |
| Reviewer | `gpt-6.1-sol` | `max` | Supervisor |
| PM | `gpt-6.1-sol` | `max` | Supervisor |
| Worker | `gpt-6.1-sol` | `high` | 所属 PM |

其余获准 Codex 辅助角色用 `gpt-6.1-sol/max`。这是 XUI 当前矩阵；模型与 effort 是两个参数，创建/恢复/继续均显式设置并核实际 turn，不能凭提示或旧 resume 回执推定。没有其他模型的替代授权。

- 正式 Role 必须是独立、持久、可见、可按同一 threadId 恢复的会话。App Server 的独立会话符合要求；辅助 agent 不算正式 Role，不改变 ownership，也不能绕过并发。只有父任务获准时才使用辅助 agent。
- 所有正式 Role 统一使用项目附属工具 role-mailbox；创建者登记本人、直接上级与原会话关系，操作只见 CODEX_ROLE_WORKFLOW。任务合同和交付事实继续在文档/GitHub，消息箱不另建项目计划或替 Role 判断。
- 新 Role/独立新任务用新 Session；继续、返修、恢复同一未完成任务沿原 ID、Issue、branch/PR，遵守用户复用授权。已交付能力不重复实施；旧轮停令不自动延伸到新授权。
- 创建无需逐次批准。请求失败或结果不明时保留原请求，只读核原结果，禁止重复新建/另派替代来取回复。排队 ID 不等于真实 threadId；取得 ID 后处理原 Session。
- 实际权限为完全访问、`approvalPolicy=never`；每个 Role 使用当前 Linux 用户自己的 HOME/CODEX_HOME、配置、认证与 token，具备 root 级系统操作能力（可由 sudo 提供，不要求用户名/UID=root）。普通依赖/权限问题自行修复，只记录影响复现的环境变化。
- assigned cwd 不等于必须隔离。Supervisor 可在分配的共享根协调及交付自身文档；需要写入的下级由创建者先分配项目 `.worktrees/` 中的工作树，再启动会话。PM 分配 Worker；同一产品任务只有一条实现分支/PR，可用 detached Worker 返回提交。只读 Reviewer 可用明确只读 cwd。
- 不自行换到他人目录或另建自己的替代工作区。分配下级工作树属于创建者职责。启动时核实际路径/branch或detached/HEAD/允许路径；差异先按 current 和实际元数据判断，不继承旧任务的隔离方式。
- 不覆盖他人未提交成果；main 干净可快进时同步 origin/main。明确保全的 worktree/ref/bundle 不因归档或旧文档删除而清理；共享 `/work/xui` 永不回收。

创建者必须给下级的最小上下文：任务与直接上级、实际 cwd/分支或detached/基线、唯一启动入口、Role route、
必须读取的 current 章节及本任务对应的产品行为/框架依赖、允许代码/文档路径、完整适用输入输出与直接依赖、最小交付结果和完成证据、文档整理/即时同步/索引责任、
**确需**展开的历史对象及原因、冲突上报链、本人/上级的消息箱标识与统一通信章节。Supervisor 提示另含轻量职责、持续推进/交接与防漂移自检；
Supervisor/PM 提示链接 Zcode 对应职责。不要复制整套规则、全部 PM 文档或历史到启动提示。

### Role lifecycle truth

- `active` 是工具活动状态；`idle/notLoaded/timeout` 不证明失败或任务完成。服务端接受指令、Role显式received/handled回执、turn结束、delivered交付、上级accepted验收是不同事实，不能互相推定；尚未最终返回/异常待处理的任务占原槽。
- 创建者核真实 threadId、非空 turn、model/effort、权限、环境、cwd/HEAD及列表可见性；PM 在 README/tracking 记 Worker 启动回执。未 materialize 记待核验，不冒报 Active/失败。
- 正常只读消息箱摘要、回执与最终包，用工具等待阻塞、待裁决或交付；明确异常/证据不足才定向读原会话最新turn或所需items，不默认读取全部聊天、命令和探索过程。桌面缓存冲突时以同一App Server直接结果核对；只有确认conflict/interrupted/systemError且工作未完成才保全原链并处理恢复，查询错误/暂时idle不触发重派。
- PM 是 Worker 唯一控制者，包括联系、继续、停止、恢复、替换和验收。PM 未返回时 Supervisor 先读 PM 摘要/消息箱，确认异常后处理原 PM lifecycle，由 PM 处理 Worker。
- 自然 completed 且已返回结果进入验收/收口，不恢复重做。额度/token/usage-limit 的原链等待和“继续”语义按 [GITHUB](GITHUB.md#分支生命周期与回收)。
- Supervisor 因上下文污染准备交接时，冻结新派遣、让已派 PM 自然返回；普通等待不是停点。完整规则只见 [Supervisor route](../routes/SUPERVISOR.md#持续推进与交接)。

## 全局并发规则

最多 **5 个活动正式 Session（含 Supervisor）**：最多2个PM，每个PM最多1个未收口Worker，Reviewer也占槽。
用户本轮明确收紧时按本轮执行。创建 Reviewer 前核余量及冲突，不靠临时idle腾槽。
并行前核 owned paths、共享contract、go.mod/router/migration与provider-consumer；共享文件有唯一写入owner，
未决交集先冻结最小接口。并发用于交付，不替代端到端集成。

## PM 与 Worker 的实际工作方式

PM 的领域知识持久于自己 README/tracking，Session 可按任务/上下文由 Supervisor 管理和重建；不得依赖隐藏聊天恢复。
PM 任务索引应能取得签名、输入输出、调用边、路径、错误与最小证据。
Worker 默认一个 Function，或不可再拆的 encode/decode、小型constructor+validate、必须一起编译的薄adapter组；
PM 写明理由与冻结边界。同一PM只维护一个未收口Worker。

### 任务决策与完成边界

所有 Role 把以下判断放在现有任务、指派和交付中，不另建审批表或专项：

- 选任务、派遣或冻结时，定位当前用户要求、本人的职责、[ARCHITECTURE](ARCHITECTURE.md)适用框架/依赖方向、[PRODUCT](PRODUCT.md)产品行为及完整适用 Function 合同；结合真实 provider/consumer 写清本片可交付结果、必要证明和仍由谁接续。只取相关章节，不能以 Function 名、局部签名、旧任务或历史验收清单代替。
- 执行或通信使范围发生变化时，按[用户工作原则](../user/USER_REQUIREMENTS.md#工作原则)判断新增工作的依据，并核原目标、ownership、调用链与文档影响；普通技术先按[参考顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)自主解决。下级发现上级指派/冻结与当前要求、职责、框架或 spec 冲突，暂停该冲突部分并沿原链纠正，其他独立工作继续；冻结本身不是覆盖上位要求的授权。已解决的偏移原位修正任务与相关 current，并同步实际版本，不只留一句提醒。
- 完成时按同一范围判断修改链、调用和数据流闭环、主流程与产品含义相符、没有无意义代码，文档及下游交接完整。普通 CRUD/adapter 用编译、smoke 或调用方证据；Compiler/Apply/Counter/Quota/恢复等只证明核心状态转换。必要证据满足且没有新的具体问题即收口，不因换 Role 重开范围或重跑全部矩阵。PM 负责产品验收；Supervisor 只核高层成果和生命周期，Reviewer 只判断被指派的跨域问题。

跨 PM 普通接口由双方直接对齐，短交接写 provider、consumer、类型/示例、兼容边界及owner；只有共享架构/ownership冲突才用Reviewer。
[PM目录](../routes/PM_INDEX.md)与[阶段/纵向链](DELIVERY_STAGES.md)按调度需要读，不是默认全量上下文。

## 文档与完成责任

- 每个 Role 在自身 ownership/允许路径内维护 current、route/index、有效历史和交接：先理解相关全文与引用，删过时/错误/冗余，保留有效合同、必要证据及用户原文；归档语义见[索引维护规则](../archive/README.md#维护规则)。跨路径问题给 owner 精确位置和影响，不静默忽略、不越权。
- 用户重要表达同轮保全并索引；稳定裁决进入对应canonical，动态状态进入STATUS或PM current。摘要只保留入口/差异，不能再复制一套规则；具体历史不进入通用启动链。
- 相关文档一经发布立即沿 Supervisor→PM/Reviewer、PM→Worker 通知；接收者在继续依赖工作前fetch/read/集成并回执版本。创建者核实际取得，不能只凭“已发消息”；冲突交owner。细节只认 [GITHUB同步](GITHUB.md#相关文档的及时同步)。
- Supervisor 收口自身全局文档的唯一Issue/branch/PR并核下级生命周期，不包办领域内容。Reviewer整理本次分析及精确owner建议；获明确路径授权才落盘。PM维护领域README/PLAN、tracking、Worker/PR状态与下游；Worker维护任务/Function证据，超权限索引交PM。
- 普通产品 PR 由 integrating PM 验收/合并，收口 Issue、领域文档、Worker 与其分支/干净工作树；Supervisor管理 PM/Reviewer 结束。文档任务由指定集成者收口，参与总PR仅提交不等于获准合并。具体唯一性与回收见 GITHUB。

## 状态汇报与高层核对

所有Role在阶段变化时更新短状态，收到临时指令后明确回执；阻塞、待裁决、交付时主动报告，正常执行不定时通知。
消息只进入直接上级的持久收件箱，不启动父任务。上级查看不等于处理，处理消息不等于验收；交付后由直接上级核真实成果再登记验收。
无直接上级的Supervisor在消息箱更新自身短状态，裁决请求和最终交付仍在用户任务中报告。

Worker→PM：Function、commit/PR、实际路径、验证结果与遗留；PM现场核验后→Supervisor：短包、README/tracking变化、
可复现证据、下游和blocker。Reviewer返回范围、判断、owner、Reference和下一步；辅助agent只向父会话返回。
Supervisor核PM文档、Issue/PR、Function、已提交代码/验证与provider-consumer消费、高层Role/branch/worktree终态，
不重跑产品终验或以百分比/口头完成作证。新批次和收口后查孤儿分支；Wave结束由PM提供可运行用户能力证据。
