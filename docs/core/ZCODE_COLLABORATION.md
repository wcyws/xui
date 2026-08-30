# Codex 与 Zcode 协作协议

本文件定义 XUI 如何通过公开、可持久化接口使用 Zcode 推进真实项目。项目唯一入口仍是
[`docs/README.md`](../README.md)。已合入的 `main` 代码/文档和 canonical Function catalog 是产品事实；
frozen Issue 是单任务合同与执行边界；未合并 PR、branch 和 evidence 只是候选或验收输入，不能冒充
产品完成。Zcode 与 Codex 遵守同一套产品、架构、Spec、红线和完成标准，Zcode 没有较低标准，也没有
产品自治权。

Zcode 专属执行细则位于
`zcode/docs-mirror:zcode_docs/WORKING_RULES.md`。它只能增加执行隔离和防漂移规则，不能修改产品合同。

## 先明确两个完全独立的工具

Codex 与 Zcode 互相看不到对方的对话、记忆、子 agent、运行状态或用户指令。任何一方都不得声称：

- 已直接通知、唤醒、暂停或等待另一方；
- 已读取另一方隐藏对话、授权事实、计划或运行中状态；
- 可把当前上下文、subagent 或未提交工作直接交给另一方。

双方只能逐步发现公开接口：Git commit/branch/worktree、GitHub Issue/PR/label/comment、canonical 协议、
frozen task package 和机器可读 `ZCODE_STATUS`。因此 `codex-review` 只是既有的**外部验收接口**：表示
Zcode 已完成自身检查并停止修改该 fixed head；Zcode 不需要知道由哪个人、工具或对话负责后续验收。

## Supervisor 只有一种

- Supervisor 是同一种正式角色，不分“产品 Supervisor”“Zcode Supervisor”或“Zcode-only
  Supervisor”。Zcode 内部不承载 XUI 的正式 Supervisor、PM、Reviewer 或 Worker 权力；它可以在当前
  Zcode 对话内设置类似协调、实现、检查的子 agent 职责，但这些都只是 Zcode 内部执行分工。
- 新 Supervisor 对话默认管理 Codex；只有 current `USER_REQUIREMENTS.md` 已记录用户启用 Zcode 时，才同时
  管理公开 Zcode 接口。启用后自然持续到用户明确关闭，不要求用户逐轮重复口令、逐任务转贴或另行提醒
  验收；仅从历史文档看到旧 Zcode 不构成启用事实。
- 承担 Zcode 接口管理时，PM 在正常领域工作中自然发现并直接发布低成本任务，发布后返回最短标记并
  继续主线；Supervisor 只在自然调度点异步核对价值、主线依赖、冲突和高层生命周期，不构成发布门禁。
  Zcode 对 owning/integrating PM 是能承担大量 token 工作的特殊“大 Worker”：PM 负责 frozen Issue、
  branch/PR、返回验收、预算内返修/终止接管与权属文档；Supervisor 不亲自找活、准备任务、承担
  fixed-head 终验、技术返修、实现或合并，也不进入 Zcode Builder/Checker 细节。
- Supervisor 始终持续推进 Codex 主线。Zcode 未启动、失败、停在外部验收接口或永不返回，都不能成为
  Codex 的等待条件。

## 简单架构

```text
Codex 侧                                      独立 Zcode 执行端（运行时）
唯一 Supervisor                              Coordinator 查询公开队列
  ├─ Codex 主线持续推进，不等待 Zcode          ├─ fresh Task Builder（每任务一个）
  └─ PM 正常工作                              ├─ fresh Spec Checker（reinforced）
       └─ frozen Issue + zcode-ready ───────→  ├─ fresh Evidence Checker（独立检查轴）
            本地不重复派发，立即继续主线
                                              └─ fresh Standard Checker（确定性 M / 静态 E）

公开异步接口：Git + GitHub Issue/PR/label + 协议 + frozen task + ZCODE_STATUS
Zcode 返回 codex-review ───────────────────→ Supervisor 在自然调度点发现
                                            └─ owning/integrating PM 异步验收与收口
```

`zcode-ready` 是唯一新任务投放接口；`zcode-claimed` 和 `zcode-review` 只用于恢复已领取任务。Zcode
执行端运行时自行消费公开队列；未运行时任务停放，Codex 不
等待。两个工具互相不能创建或唤醒对方，因此“自动”是指不逐任务授权、搬运或催收，而不是虚构跨工具
唤醒能力。

## 自然语言优先

- 协作协议通过自然语言 brief、简短检查清单、Git/GitHub 状态和可复现证据落实，不建设脚本式硬 gate；
- `RUN_LOCK`、`TASK_LOCK` 是防止上下文漂移的短文字记录，不是操作系统锁、watchdog、kill switch 或
  自动中断机制；
- label 和 `ZCODE_STATUS` 用于异步交接与恢复，不要求另写机械状态机、常驻轮询器或进程控制脚本；
- 工具可以帮助查询、验证和写回状态，但不能替代 Zcode 对 frozen Issue、diff、证据和冲突的判断。

## 职责边界

### Supervisor

- 持续推进 Codex 主线；PM 只发布不阻塞下一步 Codex、无需新裁决且与 active 路径隔离的任务；
- 在 PM 发布短标记后的自然调度点异步核对用户价值、准备/验收成本、conflict keys 和直接依赖，不亲自
  专项 harvest 或补 frozen package，也不把核对变成前置审批；发现冲突时 Zcode 让路，Codex 主线不停；
  准备与收口不明显轻于直接实现时留给 Codex；
- 在 PM 返回、下一次派发等自然工作节点 fresh 查询 `codex-review`，也可响应公开接口通知；不常驻轮询、
  不要求用户再次提醒。返回项由 owning/integrating PM 异步验收，不中断无关 Codex 主线；
- Supervisor 只接收短证据包，核对 Role/GitHub 生命周期和高层状态是否闭合，不逐行评审、不越过 PM
  管理 Worker，也不亲自合并。队列为空时接受为空，不制造 busywork；Zcode 永远只是辅助执行者。

### Owning/integrating PM

- 在正常领域分析、实现或验收中自然发现简单、真实、低风险、可机械验收的任务；只有现有 canonical
  合同足以快速冻结、任务不是下一步 Codex 的必需依赖且与 active Codex/Zcode 路径隔离时，才创建 frozen
  Issue 并标记 `zcode-ready`。这是 PM 领域内的正常委派，无需逐项等待 Supervisor 批准；发布后向
  Supervisor 返回最短标记，不再为该任务重复创建 Codex Worker，立即继续原主线；
- 把 Zcode 当特殊的大 Worker管理：负责 frozen Issue、branch/worktree/PR、返回证据、fixed-head 最小
  独立验收、预算内返修、终止接管和权属文档整理；
- Zcode 返回不要求原 PM Session 常驻。Supervisor 仅在现有 PM 额度和路径隔离时恢复或创建同领域
  integrating PM；没有额度就停在 `codex-review`，不得腾挪主线槽位。若与最新 main 冲突、合同漂移或
  回收成本不再划算，主线优先，Zcode 结果停放、关闭或留待以后接管，不要求 Codex 让路；
- 只向 Supervisor 返回 Function/路径/conflict keys、Issue/branch/PR/exact head、核心验证、阻塞、预算
  和生命周期短证据，不转贴 Builder/Checker 长上下文；
- 仍遵守 PM 管 Worker边界。需要 Codex 技术返修时才创建正式 Worker；验收通过不创建 Worker。

### Zcode Run Coordinator

- 只管理当前 Zcode 对话内的 readiness、RUN_LOCK、队列恢复、TASK_LOCK、冲突矩阵、子 agent 调度、
  branch/worktree/PR 和状态回写；
- 不自行找活、选题、补语义、改合同、扩架构、改变 ownership 或合并；
- 只从 live `zcode-claimed`、`zcode-review`、`zcode-ready` 和 frozen Issue 发现工作；
- 可在任务互相隔离时高并发调度，但 claim、label、status 与最终 ledger 写入必须串行可靠。

### Task Builder

- 每任务一个全新子 agent，只读取一个 frozen Issue、明确链接的最小 canonical 片段和相关代码；
- 只使用该任务独立 branch/worktree，只修改 allowlist，做最小实现和指定验证；
- 缺字段、语义不确定、合同漂移或路径冲突时返回 blocker，不自行猜测；
- 提交 exact head 和短证据包后退出，不领取下一任务。

### Checker

- `Spec Checker`：全新只读子 agent，只检查 frozen Spec、输入输出、错误、root chain、禁止项与表面修复；
- `Evidence Checker`：另一个全新只读子 agent，只检查父/子 head、negative control、allowlist、fresh command、
  deterministic evidence 和工作树；不读取 Spec Checker 结论；
- `Standard Checker`：只用于完全确定性的 M 或静态 E，可合并两个机械检查轴；
- Checker 不修改代码。任何 finding 都必须交给新的 repair Builder；新 head 重新完成所需全部检查。

## 效率约束（不改变质量与职责边界）

- Zcode-ready 只从已经清楚的 canonical 合同和真实代码中提取；冻结方只补任务身份、base/head、路径、
  冲突、最小 oracle/negative control 和交接字段，不为填满 package 另做架构设计、实现实验、重复 Reviewer
  或大段治理文档。若仍需这些工作才能冻结，该任务尚未 ready，应留在 Codex 产品链。
- 发现与投递发生在 PM 本来就在做的领域工作内，不另开长时间 Zcode 选题工程。单个很快可由 Codex完成的
  小任务不因能外包就投放；优先一次低成本冻结多个互相隔离、能形成真实总节省的任务。
- 单任务的额外冻结若不能在正常领域工作中约 10–15 分钟内完成，或需要专项分析、Reviewer、实验，立即
  留给 Codex；批量共享准备只有摊薄到每项后仍有明显净节省时才允许。
- 冻结与外部收口必须明显轻于从零实现。若准备成本已经接近预计实现成本，或需要多轮修改冻结合同，
  停止发布给 Zcode，改由 owning PM 按普通产品任务处理；不得为了维持队列制造额外工作。
- Zcode 已按 frozen tier 提供 fixed-head Checker 证据后，owning/integrating PM 只做最小独立验收：核对
  exact head、合同/路径、关键调用链，并 fresh 运行足以证明当前功能的核心命令。已有证据与实现无疑点时，
  不重复完整 Checker、browser harness 或同义测试；发现具体疑点时才定向补验。
- 普通单 PM 返回不增加 Reviewer；只有既有跨 PM、架构、ownership、阶段收敛条件真实出现时才创建。
  fixed head 验收通过时不创建 Worker；只有需要技术返修或终止接管时才按既有规则创建。
- 协作效果按“冻结开始到合入/accepted 的端到端时间、总 token/返工、返修率和真实合入产出”评估，
  不按 frozen package 长度、检查次数、Role 数量或队列占用评估。该效率约束不得削弱现有永久禁区、
  negative control、返修预算、终止接管、Codex 优先和产品完成标准。

## 工作类型

- **P / Product**：主要吞吐。真实产品实现，目标 `main`；合同冻结、路径独占、低状态风险、可机械验收。
- **C / Candidate**：合同已冻结但不适合直接形成产品 PR 的候选 patch/manifest/evidence，进入 mailbox。
- **E / Evidence**：准确 reproduction、fixture、negative control、config-test、dry-run 或可复算证据。
- **M / Mechanical**：确有新增消费价值的索引、provenance、静态转换；只是补充，禁止同义重复。

适合 P 的例子包括已冻结语义的纯函数、parser/formatter、普通 Get/List、薄 adapter/handler、稳定 DTO
上的独立 UI 展示、read-only CLI、准确局部 Bug，以及同一稳定模式下路径互斥的机械 Function。

## 永久禁区

以下任务不得交给 Zcode：

- schema、migration 编号/注册、composition root、shared contract；
- 跨 PM ownership/架构裁决，以及 Codex 下一步必须等待的 provider/consumer 前置；若其他主线可以独立
  持续推进，才允许把已冻结且路径隔离的叶子异步投放；
- 密钥存储/投影、危险删除或恢复、事务一致性、并发、生命周期、polling、Slot apply、traffic/quota
  enforcement；
- 需要猜测产品语义、扩张类型或发明默认值才能实现的任务；
- 无需求抽象、配置、扩展机制、过度防御、无限重试、多层异常捕获；
- 覆盖率、fuzz、安全/合规专项、重复索引、低价值 mock/asset/test 矩阵和任何 busywork。

“简单”只表示语义已冻结且容易验证，不表示可以降低正确性或只满足表面用例。

## Frozen task package

每个 `zcode-ready` Issue 在发布前必须包含：

- `task_class=P|C|E|M`、Function ID 或有理由的不可分离最小组、用户价值；
- exact `source_base`、branch、PR target；
- `contract_source`、`contract_sha256`；
- 输入、输出、错误、直接依赖、最短 `root_chain`；
- allowed/forbidden paths 与 allowlist hash；
- oracle、required focused verification 和至少一个能杀死空输出、硬编码、setup 失败或表面修复的
  `negative_control`；
- `drift_keys`、`conflict_keys`、`verification_tier`、`repair_budget`（1–5，未写时按 5）、stop condition、
  `repair_round=used/budget`、remains/adoption note；
- changed paths、预计 diff 规模、外部终验命令和短证据格式；任务必须小到 Codex 的独立终验成本明显
  低于从零实现，且不依赖任何外部主线完成。

字段缺失、base 不存在、hash 漂移、oracle 不可定义、任务过大或仍需产品判断时，不得实现，也不得由
Zcode 修改 frozen package。只有**既没有 candidate commit/head，也没有 dirty task residue**时，才记录
`zcode-review/state=blocked/blocked_by=frozen-package-invalid`，等待任务冻结方修订合同并重新发布；这不
消耗返修轮数。中断任务按 `zcode/docs-mirror:zcode_docs/WORKING_RULES.md` 恢复：可确认属于同一任务且
合同/allowlist/ownership 清楚的残留可由 fresh Builder 接续；无法确认的未提交残留保全现场、记录
blocker，保持在 `zcode-review`，不得删除、重置、猜测或声称已完成外部交接。外部接管一律要求 committed
exact head。

## 防漂移机制

### RUN_LOCK

每个新 Zcode 对话用几行文字记录当前 repo、main/mailbox heads、协议版本、Issue #260、队列顺序和
运行环境是否可用。不得用旧对话记忆代替本轮检查，也不得把这份记录实现成强制启动脚本。

### TASK_LOCK

每任务用简短清单记录 Issue、class、Function ID、source base、contract、target、allowed paths、oracle、
negative controls、root chain、drift/conflict keys、verification tier 和 `repair_round=used/budget`。Builder 在修改前、
提交前、交付前自然复核，Checker 在验收前复核；发现不一致就说明 blocker，不通过脚本强制打断 agent。

### 最小上下文和三阶段自检

- Coordinator 只持有队列 ledger 和短证据，不把一个任务实现细节带入另一个任务；
- Builder 在 edit 前、commit 前、return 前复核角色、唯一 Issue、base/head、合同、allowlist、root chain、
  oracle、negative controls 和 forbidden paths；
- Checker 只读取 fixed head 与自己检查轴所需事实，不依赖 Builder 长解释；
- 所有子 agent 完成后退出，不改派第二任务。

### baseline/candidate head（父/子 head）和返修熔断

P/C、Bug、返修与重要 E 必须证明：父 head reproduction 真实失败；子 head 通过；入口到输出/副作用与
错误传播闭环；negative control 能杀死错误实现；没有硬编码 fixture、吞错、放宽断言、匹配无关日志、
删除检查或绕过 caller。

首次实现不计入返修轮数。frozen Issue 可以设置更低预算，但 Zcode 最多进行五轮 fresh repair Builder；
每轮以一个 fresh Builder 产出新 head，并由该 tier 的全部 fresh Checker 完成复验为计数单位。合同失效、
风险升级或明显重复 root finding 时可以提前停止，不必强行耗满预算。配置预算耗尽或提前熔断时，停止
Zcode 修改，在外部验收接口写入真实的**终止接管标记**：`zcode-repair-budget-exhausted`、
`zcode-contract-invalid-after-start`、`risk-escalated` 或 `repeated-root-finding`，并留下原
Issue/PR/branch、committed exact head、实际历轮 finding 摘要、最后失败证据和未解决问题，供外部流程
接管。没有 committed exact head 就不能声称已完成外部交接。

## 队列和外部验收接口

```text
zcode-ready -> zcode-claimed -> zcode-review -> codex-review -> done
```

- `zcode-ready`：公开接口中已有完整 frozen task；
- `zcode-claimed`：Coordinator 已领取，Builder 执行中；
- `zcode-review`：Zcode 内部 check/repair 状态；
- `codex-review`：Zcode 所需 Checker 已 PASS，或预算耗尽/提前熔断且带 committed exact head 的完整
  接管包已写回；fixed head 停止修改并停放于公开接口；
- `done`：外部验收接受并完成合并/关闭后形成。

```text
ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> repair_round=<used>/<budget> blocked_by=<stable-id-or-none>
```

对 Zcode 而言，`codex-review` 只是不需要识别验收者身份的外部验收接口。Zcode 不读取、修改或合并
`codex-review`。本协议中的**终止接管标记**仅指上文定义的封闭集合，并且必须带完整接管包；
`frozen-package-invalid`、`orphaned-claim` 等可恢复 blocker 不属于该集合。
`orphaned-claim` 保持在 `zcode-review/state=blocked`，按 mirror 执行手册恢复；无法确认的未提交残留继续
保全现场并记录 blocker，不能进入 `codex-review`。
若外部
finding 仍在 frozen contract 内、风险未升级、未出现重复 root finding、没有终止接管标记，且
`repair_round` 尚未达到预算，原 Issue 可以带着具体 finding 退回
`zcode-review`，继续在原 Issue/PR/branch 上使用 fresh repair Builder；预算耗尽、合同失效、风险升级、
重复 root finding 或已有终止接管标记的任务不得再退回 Zcode。任何工具都不依赖直接通知；
下一次运行通过 live label 和状态行发现变化。

## 并发与 Git 生命周期

- 大量并发只允许发生在 conflict keys、allowed paths、合同、依赖、branch、worktree 和 PR 生命周期
  全部隔离的任务之间；不满足即串行。
- Codex 主线拥有绝对优先权。发布前必须确认其下一步不依赖该任务；发布后若 active Codex 路径变化并与
  Zcode 冲突，Zcode 停止争用并保全公开状态，Codex 不等待、不让路。外部验收基于最新 main；低成本
  rebase/适配不成立时停放或关闭候选，不把旧 head 变成主线 blocker。
- 一任务一 Issue、一 branch、一 worktree、一 PR；禁止堆叠任务 branch、共享 worktree、复用子 agent 或
  同时运行多个 claim Coordinator。
- P PR target 为 `main`；C/E/M target 为 frozen mailbox base。Zcode 永不合并。
- 进入外部验收接口后可回收干净本地 worktree并保留远端 branch。外部流程合并或关闭后，按项目 Git
  生命周期规则收口远端 branch、worktree 和 Issue/PR；脏 worktree 不强删，记录路径、head 和恢复条件。
- Coordinator 无法可靠维护 ledger 时，先把全部状态写回 GitHub，再停止新 claim。

## 外部执行与异步停放

Codex 侧无需用户再次安排、继续、检查或验收：PM 自然发布，Supervisor 在自然调度点发现返回，主线始终
继续。运行中的 Zcode 执行端自行按 `zcode-claimed`、`zcode-review`、`zcode-ready` 顺序消费队列；队列
为空、命中 stop condition 或只能等待外部流程时结束。

Codex 无法直接创建或唤醒独立 Zcode 工具。若当前没有执行端，`zcode-ready` 只停放且不阻塞；需要让
执行端实际运行时，在一个新的 Zcode 对话中粘贴下方固定提示词一次即可。这只是启动独立执行环境，不是
向 Supervisor 申请授权，也不是逐任务交接；用户不转贴 Issue、不创建内部 Builder/Checker 对话，也不
负责回传结果。

## 可直接复制的最终 Zcode 固定提示词

```text
你负责执行 wcyws/xui 中已经冻结并交给 Zcode 的任务。

本固定提示词只在每个新 Zcode 执行对话中粘贴一次。新执行对话使用当时 canonical 文档中的最新版本，
不无限复用旧对话或旧协议快照。

开始前请 fetch 最新远端，并阅读：
- main:docs/README.md
- main:docs/core/ZCODE_COLLABORATION.md
- zcode/docs-mirror:zcode_docs/WORKING_RULES.md
- GitHub Issue #260、live labels、具体 frozen Issue 及其明确链接的最小必要文档和代码

先恢复未完成的 zcode-claimed，再处理 zcode-review，最后领取 zcode-ready。队列为空就如实结束，不自行
寻找或制造任务。

每个任务交到 codex-review 后，不等待 Supervisor、Codex 或其他外部工具；立即重新查询 live 队列并按
上述顺序继续处理下一项。只有队列为空、命中 stop condition 或只能等待外部流程时，才结束本轮。

请在本对话中统筹工作。每个任务创建一个全新的 Task Builder 子 agent；P/C、Bug、返修和重要 E 完成
后，再分别创建独立、只读的 Spec Checker 和 Evidence Checker。确定性的 M 或静态 E 可以使用一个
Standard Checker。每个子 agent 只处理一个任务或一个检查轴，完成后不复用。

每个任务只按 frozen Issue 的合同、base、允许路径和验证要求执行。使用独立 branch/worktree/PR；只有
路径、合同、依赖和 conflict keys 完全隔离的任务才并发。不要自行选题、补产品语义、修改冻结合同、
扩展架构或合并 PR。领取、提交和交付前 fresh 检查 active Codex 冲突与 main drift；相交就停放该任务，
绝不要求 Codex 等待或让路。

遇到无效 frozen package 或中断残留时，保全现场、写明 blocker，并按 WORKING_RULES 处理；不要删除、
重置、猜测或把没有 committed exact head 的任务交到外部验收接口。

用简短的 RUN_LOCK、TASK_LOCK 检查清单确认运行环境和任务边界，只把每个子 agent 所需的最小上下文
交给它，并持续写回 `repair_round=used/budget`；在修改前、提交前和交付前复核合同、路径、base/head、
negative control 和验证结果。P/C、Bug、返修和重要 E 必须证明 baseline 的问题真实存在、candidate
head 修复有效。
检查发现问题时使用新的 Builder 返修，不得超过 frozen `repair_budget`，绝对上限五轮；一次 fresh
Builder 产出新 head并完成全部所需 fresh Checker 复验才算一轮。配置预算耗尽，或已有 candidate head
后合同失效、风险升级、明显重复 root finding 导致提前
熔断时，都在外部验收接口写回原 Issue/PR/branch、exact head、实际历轮 finding 摘要、最后失败证据和
未解决问题，记录真实 `blocked_by` 并停止该任务，等待外部流程接管。

内部检查通过后，把 exact fixed head、changed paths、验证命令和简短证据写回 Issue/PR，标记到
codex-review 并停止修改。最终验收和合并不属于你的职责。

这些规则以自然语言 brief、检查清单和可复现证据落实；不要为治理另写 watchdog、自动杀进程、自动
打断 agent、常驻轮询器或机械控制脚本。
```

## Live 队列

协议不保存动态数量。每次 Supervisor、Reviewer、PM 或 Zcode 使用接口时都必须重新查询 GitHub labels；
历史文档、Issue 评论、PR 评论和上一轮汇报中的数字都不能作为当前队列。
