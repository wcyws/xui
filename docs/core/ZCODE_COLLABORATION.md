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
- 新 Supervisor 对话默认管理 Codex。仅从历史文档看到 Zcode，不代表当前对话要管理 live Zcode。
- 当用户在**当前对话**自然提出安排、检查、继续、验收、返修、合入、收口或审计 Zcode 时，Supervisor
  应自行理解并在本轮承担 Zcode 接口管理职责。不得要求用户在启动提示词中预先授权，不得要求固定
  口令或特定句式。
- 该职责范围只由用户当轮自然语言需求决定，不因历史任务自动继承到下一次新 Supervisor 对话。
- 承担 Zcode 接口管理时，Supervisor 按领域 ownership 与冲突指派 owning/integrating PM 管理每个
  Zcode branch/package。Zcode 对该 PM 是能承担大量 token 工作的特殊“大 Worker”：PM 负责 harvest、
  冻结、branch/PR、返回验收、预算内返修/终止接管与权属文档；Supervisor 只管理 PM、跨链冲突、固定
  prompt 和高层生命周期短证据，不亲自承担 fixed-head 终验、技术返修、实现或合并，也不进入 Zcode
  Builder/Checker 细节。
- Supervisor 始终持续推进 Codex 主线。Zcode 未启动、失败、停在外部验收接口或永不返回，都不能成为
  Codex 的等待条件。

## 简单架构

```text
用户
  ├─ 自然语言要求当前 Supervisor 安排/检查/验收 Zcode
  │    └─ Supervisor：选择 owning/integrating PM → 核对跨链冲突 → 接收短证据
  │         └─ PM：harvest → freeze → 管理 Zcode branch/PR → 验收/返修 → lifecycle closeout
  └─ 在新的 Zcode 对话粘贴固定提示词
       └─ 当前 Zcode 对话：统筹本轮任务
            ├─ fresh Task Builder（每任务一个）
            ├─ fresh Spec Checker（每个 reinforced head 一个）
            ├─ fresh Evidence Checker（另一个独立检查轴）
            └─ fresh Standard Checker（仅确定性 M / 静态 E）

公开接口：Git + GitHub Issue/PR/label + 协议 + frozen task + ZCODE_STATUS
```

用户新建一个 Zcode 对话并粘贴固定提示词。Zcode 在该对话中统筹本轮工作，并按任务创建
Builder/Checker 子 agent；每个子 agent 只处理一个任务或一个检查轴，结束后不复用。

## 自然语言优先

- 协作协议通过自然语言 brief、简短检查清单、Git/GitHub 状态和可复现证据落实，不建设脚本式硬 gate；
- `RUN_LOCK`、`TASK_LOCK` 是防止上下文漂移的短文字记录，不是操作系统锁、watchdog、kill switch 或
  自动中断机制；
- label 和 `ZCODE_STATUS` 用于异步交接与恢复，不要求另写机械状态机、常驻轮询器或进程控制脚本；
- 工具可以帮助查询、验证和写回状态，但不能替代 Zcode 对 frozen Issue、diff、证据和冲突的判断。

## 职责边界

### Supervisor

- 按产品领域、active Codex 路径/合同和 Git 生命周期选择 owning/integrating PM；
- 核对 PM 间 conflict keys、总并发、Codex 优先和 Zcode 固定 prompt，不直接维护实现级队列细节；
- 从 PM 短证据得知 `zcode-ready`/外部验收接口与生命周期；队列为空时接受为空，不制造 busywork；
- Supervisor 只接收短证据包，核对 Role/GitHub 生命周期和高层状态是否闭合，不逐行评审、不越过 PM
  管理 Worker，也不亲自合并。Zcode 永远只是辅助执行者。

### Owning/integrating PM

- 从自己领域的 canonical 产品事实中 harvest 简单、真实、低风险、可机械验收的任务，冻结合理规模与
  contract，并排除 owned paths、直接依赖、shared contract 与 active Codex/Zcode 冲突；
- 把 Zcode 当特殊的大 Worker管理：负责 frozen Issue、branch/worktree/PR、返回证据、fixed-head 最小
  独立验收、预算内返修、终止接管和权属文档整理；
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
- 跨 PM ownership/架构裁决，当前或下一 Codex 主链的 provider/consumer 前置；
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
- 一任务一 Issue、一 branch、一 worktree、一 PR；禁止堆叠任务 branch、共享 worktree、复用子 agent 或
  同时运行多个 claim Coordinator。
- P PR target 为 `main`；C/E/M target 为 frozen mailbox base。Zcode 永不合并。
- 进入外部验收接口后可回收干净本地 worktree并保留远端 branch。外部流程合并或关闭后，按项目 Git
  生命周期规则收口远端 branch、worktree 和 Issue/PR；脏 worktree 不强删，记录路径、head 和恢复条件。
- Coordinator 无法可靠维护 ledger 时，先把全部状态写回 GitHub，再停止新 claim。

## 用户日常怎么操作

日常只使用 Codex 时，正常和当前 Supervisor 对话即可，不需要提 Zcode。

启动一轮 Zcode 时：

1. 在当前 Supervisor 对话自然说“安排/继续 Zcode”；不需要授权口令或固定句式。
2. Supervisor 指派 owning/integrating PM；PM 负责选题、冻结合理规模的 Issue、管理 Zcode branch/PR，
   并排除与 Codex 的冲突。Supervisor 只接收短证据。
3. 用户新建一个 Zcode 对话，原样粘贴下方固定提示词。用户不逐任务
   转贴 Issue，也不为 Coordinator/Builder/Checker 另建对话。
4. 固定提示词在这个新 Zcode 对话中只粘贴一次。每个任务交到 `codex-review` 后，Zcode 不等待
   Supervisor、Codex 或其他外部工具，而是重新查询 live 队列，继续按 `zcode-claimed`、`zcode-review`、
   `zcode-ready` 顺序处理下一项。队列为空、遇到 stop condition 或只能等待外部流程时，本轮才结束。
5. 当 Zcode 本轮停止领取任务后，回到当前 Supervisor 对话自然说“检查/验收 Zcode”即可，不需要复制
   Zcode 的对话输出。Supervisor 指派或恢复 owning/integrating PM 从 live Git/GitHub 处理结果，并只收
   PM 短证据；若原 Supervisor
   对话已经结束，可在新的 Supervisor 对话提出同样要求。以后开始新一轮 Zcode 时，新建 Zcode 对话并
   再次粘贴当时 canonical 文档中的最新固定提示词，不无限复用旧对话或旧协议快照。

## 可直接复制的最终 Zcode 固定提示词

```text
你负责执行 wcyws/xui 中已经冻结并交给 Zcode 的任务。

本固定提示词只在本轮新建的 Zcode 对话中粘贴一次。以后开始新一轮 Zcode 时，新建对话并粘贴当时
canonical 文档中的最新固定提示词，不无限复用旧对话或旧协议快照。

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
扩展架构或合并 PR。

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
