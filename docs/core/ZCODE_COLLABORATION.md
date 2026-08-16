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
- 承担 Zcode 接口管理时，Supervisor 只做选题、冻结、冲突排除、正式 Codex Role 派遣、高层状态和
  Git 生命周期协调；不亲自承担 fixed-head 终验、技术返修裁决、实现或合并，也不进入 Zcode 的
  Builder/Checker 执行角色。
- Supervisor 始终持续推进 Codex 主线。Zcode 未启动、失败、停在外部验收接口或永不返回，都不能成为
  Codex 的等待条件。

## 简单架构

```text
用户
  ├─ 自然语言要求当前 Supervisor 安排/检查/验收 Zcode
  │    └─ Supervisor：harvest → freeze → conflict check → external handoff → lifecycle closeout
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

- 从当前 canonical 产品事实中选择大量简单、真实、低风险、可机械验收的任务；
- 在发布前冻结任务合同和合理任务规模，并排除与 active Codex 的 Function、路径、合同和 Git 生命周期冲突；
- 维护 `zcode-ready` 库存，但队列为空时接受为空，不制造 busywork；
- 对进入外部验收接口的任务安排后续处理，不把技术工作留在 Supervisor 本身；具体外部职责分派不属于
  Zcode 执行合同；
- Supervisor 只接收短证据包，核对 Role/GitHub 生命周期和高层状态是否闭合，不逐行评审、不越过 PM
  管理 Worker，也不亲自合并。Zcode 永远只是辅助执行者。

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
Zcode 修改 frozen package。若尚无该任务的 candidate commit/head 或 dirty task residue，说明具体缺口，保持在
`zcode-review/state=blocked/blocked_by=frozen-package-invalid/head=none`，等待任务冻结方修订合同、更新
hash/base 后重新发布。这是**可恢复 package blocker**，不是 Codex 接管，也不消耗返修轮数。若已经存在
candidate head 或 dirty task residue，且合同失效会影响该实现，则使用终止接管标记
`zcode-contract-invalid-after-start` 和完整接管包，不得把现有实现伪装成“尚未开始”。不得为此编写
状态迁移脚本。

恢复 `frozen-package-invalid` 或 `orphaned-claim` 时，Coordinator 先写短 residue snapshot：exact
branch/worktree、`git status`、dirty diff hash、独有 commits、PR、原 ownership、allowlist/contract
匹配结果。若能确认残留属于同一任务、仍在 allowlist 内、合同有效且没有并发 owner，明确写回 ownership
转交后，由 fresh Builder **接管原 worktree**，先复核并保全现有修改，再继续任务；不得另建冲突
worktree。发现独有 task commit 时先更新 exact candidate head，再进入相应 check/repair 流程。若残留来源、
完整性或 ownership 无法确认，不无限 blocked：写终止接管标记 `zcode-recovery-integrity-unknown`，留下
residue snapshot 和完整接管包，停放外部验收接口。此特例允许 `head=none`，但必须写 frozen base、原
branch/worktree 路径、`git status`、dirty diff hash、独有 commits 和可选 PR。外部 owning PM 明确取得
原 task worktree ownership 后，派 fresh Worker 在该 worktree 先保全原样残留为可复现 commit，不夹带
语义修复；形成 exact head 后再恢复普通验收/返修流程。原 worktree 不可访问时交接不算完成，只能记录
真实 `residue-worktree-unavailable` blocker，不得声称已有可恢复 head。不得删除、重置或丢弃残留。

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
`zcode-contract-invalid-after-start`、`risk-escalated`、`repeated-root-finding` 或
`zcode-recovery-integrity-unknown`，并留下原 Issue/PR/branch、exact head、实际历轮 finding 摘要、最后
失败证据和未解决问题，供外部流程接管。通常接管包必须有 exact head；
`zcode-recovery-integrity-unknown` 是唯一 `head=none` 例外，必须改用上文 residue snapshot，并由外部
Role 先在原 task worktree形成 preservation commit。

## 队列和外部验收接口

```text
zcode-ready -> zcode-claimed -> zcode-review -> codex-review -> done
```

- `zcode-ready`：公开接口中已有完整 frozen task；
- `zcode-claimed`：Coordinator 已领取，Builder 执行中；
- `zcode-review`：Zcode 内部 check/repair 状态；
- `codex-review`：Zcode 所需 Checker 已 PASS，或预算耗尽/提前熔断的完整接管包已写回；通常 fixed head
  停止修改并停放于公开接口。`zcode-recovery-integrity-unknown` 可暂为 `head=none`，但必须带可访问的原
  task worktree residue snapshot，等待外部 Role 先形成 preservation commit；
- `done`：外部验收接受并完成合并/关闭后形成。

```text
ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> repair_round=<used>/<budget> blocked_by=<stable-id-or-none>
```

对 Zcode 而言，`codex-review` 只是不需要识别验收者身份的外部验收接口。Zcode 不读取、修改或合并
`codex-review`。本协议中的**终止接管标记**仅指上文定义的封闭集合，并且必须带完整接管包；
`frozen-package-invalid`、`orphaned-claim` 等可恢复 blocker 不属于该集合。
`orphaned-claim` 保持在 `zcode-review/state=blocked`，并按上文 residue snapshot 路径恢复；可确认的同任务
残留由 fresh Builder 接管原 worktree，无法确认完整性或 ownership 的残留转终止接管，不无限 blocked。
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
2. Supervisor 负责选题、冻结合理规模的 Issue，并排除与 Codex 的冲突。
3. 用户新建一个 Zcode 对话，原样粘贴下方固定提示词。用户不逐任务
   转贴 Issue，也不为 Coordinator/Builder/Checker 另建对话。
4. 当 Zcode 本轮停止领取任务后，回到当前 Supervisor 对话自然说“检查/验收 Zcode”即可，不需要复制
   Zcode 的对话输出。Supervisor 从 live Git/GitHub 发现结果并安排外部处理；若原 Supervisor
   对话已经结束，可在新的 Supervisor 对话提出同样要求。

## 可直接复制的最终 Zcode 固定提示词

```text
你负责执行 wcyws/xui 中已经冻结并交给 Zcode 的任务。

开始前请 fetch 最新远端，并阅读：
- main:docs/README.md
- main:docs/core/ZCODE_COLLABORATION.md
- zcode/docs-mirror:zcode_docs/WORKING_RULES.md
- GitHub Issue #260、live labels、具体 frozen Issue 及其明确链接的最小必要文档和代码

先恢复未完成的 zcode-claimed，再处理 zcode-review，最后领取 zcode-ready。队列为空就如实结束，不自行
寻找或制造任务。

请在本对话中统筹工作。每个任务创建一个全新的 Task Builder 子 agent；P/C、Bug、返修和重要 E 完成
后，再分别创建独立、只读的 Spec Checker 和 Evidence Checker。确定性的 M 或静态 E 可以使用一个
Standard Checker。每个子 agent 只处理一个任务或一个检查轴，完成后不复用。

每个任务只按 frozen Issue 的合同、base、允许路径和验证要求执行。使用独立 branch/worktree/PR；只有
路径、合同、依赖和 conflict keys 完全隔离的任务才并发。不要自行选题、补产品语义、修改冻结合同、
扩展架构或合并 PR。

若 frozen package 无效且还没有 candidate head 或 dirty task residue，把它保留在 zcode-review 的
blocked 状态，等待冻结方修订。恢复 orphaned claim 时先记录 branch/worktree、status、diff hash、commits、
PR 和 ownership；能确认是同任务且合同/allowlist 有效，就把原 worktree 明确转交 fresh Builder；无法
确认完整性或 ownership 就留下允许 `head=none` 的 residue 接管包并停止；包内必须写 base、原
branch/worktree、status、diff hash 和 commits，供外部 Role 接管原 worktree先形成 preservation commit。
不要删除、重置或另建冲突 worktree。

用简短的 RUN_LOCK、TASK_LOCK 检查清单确认运行环境和任务边界，只把每个子 agent 所需的最小上下文
交给它，并持续写回 `repair_round=used/budget`；在修改前、提交前和交付前复核合同、路径、base/head、
negative control 和验证结果。重要任务
应证明 baseline 的问题真实存在、candidate head 修复有效。
检查发现问题时使用新的 Builder 返修，最多五轮；一次 fresh Builder 产出新 head并完成全部所需
fresh Checker 复验才算一轮。配置预算耗尽，或已有 candidate head 后合同失效、风险升级、明显重复 root finding 导致提前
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
