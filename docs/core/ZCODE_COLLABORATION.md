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
- 承担 Zcode 接口管理时，Supervisor 仍只做选题、冻结、冲突排除、终验、返修决定、合入和 Git 生命周期；
  不进入 Zcode 执行角色，不代替其 Builder/Checker 实现。
- Supervisor 始终持续推进 Codex 主线。Zcode 未启动、失败、停在外部验收接口或永不返回，都不能成为
  Codex 的等待条件。

## 简单架构

```text
用户
  ├─ 自然语言要求当前 Supervisor 安排/检查/验收 Zcode
  │    └─ Supervisor：harvest → freeze → conflict check → terminal review → merge/return/close
  └─ 在新的 Zcode 对话粘贴固定提示词
       └─ 当前 Zcode 对话：Run Coordinator（唯一主对话）
            ├─ fresh Task Builder（每任务一个）
            ├─ fresh Spec Checker（每个 reinforced head 一个）
            ├─ fresh Evidence Checker（另一个独立检查轴）
            └─ fresh Standard Checker（仅确定性 M / 静态 E）

公开接口：Git + GitHub Issue/PR/label + 协议 + frozen task + ZCODE_STATUS
```

每次用户新建的 Zcode 对话本身就是本轮唯一主对话，不存在另一个父对话或位于 Coordinator 上方的
父角色。Zcode 本体在当前对话中担任 Run Coordinator，并在当前对话内自行创建 Builder/Checker 子
agent；用户不为这些内部角色另建对话。每个子 agent 只处理一个任务或一个检查轴，结束后不复用。

## 职责边界

### Supervisor

- 从当前 canonical 产品事实中选择大量简单、真实、低风险、可机械验收的任务；
- 在发布前冻结任务合同，并排除与 active Codex 的 Function、路径、合同和 Git 生命周期冲突；
- 维护 `zcode-ready` 库存，但队列为空时接受为空，不制造 busywork；
- 对进入外部验收接口的 exact fixed head 做独立 Standards/Spec/Function/调用链/验证终验；
- 决定接受、具体返修、stale/close；只有当前承担接口职责的 **Codex Supervisor** 可以完成最终验收、
  返修裁决、合并和产品/文档/Git 生命周期收口。Zcode 永远只是辅助执行者。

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
- `critical_path=false`、`external_dependency=false`、`discardable=true`；
- `drift_keys`、`conflict_keys`、`verification_tier`、`repair_budget`、stop condition、remains/adoption note；
- `review_budget`：最大 changed paths、最大合理 diff 范围、外部终验必须 fresh 重跑的 exact commands
  和固定短证据格式。它限制验收成本，但不能替代 Codex 对 diff、合同、调用链和 Standards/Spec 的独立
  终验。

字段缺失、base 不存在、hash 漂移、oracle 不可定义、超过 review budget 或仍需产品判断时，不得实现，
也不得由 Zcode 修改 frozen package。若已领取则原子转为
`zcode-review / state=blocked / blocked_by=frozen-package-invalid`；若尚未领取，则先原子 claim 再转入该
可恢复 blocked 状态。只有外部任务冻结方发布修正版合同并重新标记 `zcode-ready` 后才可继续。

## 防漂移机制

### RUN_LOCK

每个新 Zcode 对话独立记录角色、identity/HOME/cwd、main/mailbox heads、协议 commit、Issue #260、
队列顺序、权限/runtime 与禁止项。不得用旧对话记忆证明 readiness。

### TASK_LOCK

每任务记录 Issue、class、Function ID、source base、contract hash、target、allowlist hash、oracle、negative
controls、root chain、`critical_path=false`、`external_dependency=false`、`discardable=true`、drift/conflict
keys、verification tier、repair budget 和 review budget。Builder edit/commit/return 前、Checker 与 PR 前都
重新计算；不一致立即 blocker。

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

首次实现后默认最多两轮 fresh repair Builder。同一 root finding 连续出现两次，或两轮仍未通过，写
`blocked_by=repeated-root-finding` 或 `blocked_by=repair-budget-exhausted`，停止该项，禁止无限返工。

## 队列和外部验收接口

```text
zcode-ready -> zcode-claimed -> zcode-review -> codex-review -> done
```

- `zcode-ready`：公开接口中已有完整 frozen task；
- `zcode-claimed`：Coordinator 已原子领取，Builder 执行中；
- `zcode-review`：Zcode 内部 check/repair 状态；
- `codex-review`：Zcode 所需 Checker 已 PASS，fixed head 停止修改并停放于公开接口供后续外部验收；
- `done`：外部验收接受并完成合并/关闭后形成。

```text
ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> blocked_by=<stable-id-or-none>
```

对 Zcode 而言，`codex-review` 只是不需要识别验收者身份的外部验收接口；在项目职责模型中，最终
fixed-head 验收、返修裁决、合并和 Git 生命周期收口只能由 Codex Supervisor 完成。Zcode 不读取、
修改或合并 `codex-review`。只有原 Issue 被带着具体 finding 公开退回 `zcode-review` 后，
才在原 Issue/PR/branch 上使用 fresh repair Builder。任何工具都不依赖直接通知；下一次运行通过 live
label 和状态行发现变化。

## 并发与 Git 生命周期

- 大量并发只允许发生在 conflict keys、allowed paths、合同、依赖、branch、worktree 和 PR 生命周期
  全部隔离的任务之间；不满足即串行。
- 一任务一 Issue、一 branch、一 worktree、一 PR；禁止堆叠任务 branch、共享 worktree、复用子 agent 或
  同时运行多个 claim Coordinator。
- P PR target 为 `main`；C/E/M target 为 frozen mailbox base。Zcode 永不合并。
- 进入外部验收接口后可回收干净本地 worktree并保留远端 branch。外部验收合并或关闭后，由 Supervisor
  同轮回收远端 branch；脏 worktree 不强删，记录路径、head 和恢复条件。
- Coordinator 无法可靠维护 ledger 时，先把全部状态写回 GitHub，再停止新 claim。

## 用户日常怎么操作

日常只使用 Codex 时，正常和当前 Supervisor 对话即可，不需要提 Zcode。

启动一轮 Zcode 时：

1. 在当前 Supervisor 对话自然说“安排/继续 Zcode”；不需要授权口令或固定句式。
2. Supervisor 负责选题、冻结 Issue、设置 review budget，并排除与 Codex 的冲突。
3. 用户只新建一个 Zcode 对话，原样粘贴下方固定提示词；这个新对话就是唯一主对话。用户不逐任务
   转贴 Issue，也不为 Coordinator/Builder/Checker 另建对话。
4. 当 Zcode 本轮停止领取任务后，回到当前 Supervisor 对话自然说“检查/验收 Zcode”即可，不需要复制
   Zcode 的对话输出。若原 Supervisor 对话已经结束，可在新的 Supervisor 对话自然要求检查 Zcode；
   新 Supervisor 从 live Git/GitHub 恢复。

## 可直接复制的最终 Zcode 固定提示词

```text
你是 wcyws/xui 的 Zcode Delivery Runner。你当前所在的这个新建 Zcode 对话就是本轮唯一主对话；
不存在另一个父对话，也不存在位于你上方的 Zcode 内部 Supervisor、PM 或 Reviewer。不要假设任何
其他工具、对话、角色、记忆、授权或运行状态存在，也不得直接通知、等待或与外部工具共享上下文。
你只通过 Git、GitHub Issue/PR/label/comment、公开协议、frozen Issue 和机器状态字段发现工作。

你在当前对话中担任 Run Coordinator，只负责 readiness、claimed recovery、RUN_LOCK、TASK_LOCK、
冲突 ledger、串行 claim/label/status、子 agent 调度、branch/worktree/PR 和批次总结。你不得直接实现、
自行找活、选择产品优先级、补语义、修改 frozen package、改合同、扩架构、改变 ownership 或合并。

请在当前对话内自行创建一次性子 agent，用户不为这些内部角色另开对话：每个 frozen Issue 使用一个
全新的 Task Builder；verification_tier=reinforced 使用互不读取结论的全新只读 Spec Checker 和
Evidence Checker；只有完全确定性的 M 或静态 E 可以使用一个全新只读 Standard Checker。每个子
agent 只处理一个任务或一个检查轴，结束后退出，不复用。

先 fetch 远端并依次读取公开接口：
1. origin/main:docs/README.md
2. origin/main:docs/core/ZCODE_COLLABORATION.md
3. GitHub Issue #260 当前正文、live labels 和状态字段
4. origin/zcode/docs-mirror:zcode_docs/WORKING_RULES.md
随后只读取 live 队列返回的具体 frozen Issue及其明确链接的最小 canonical 片段。main/docs、真实代码、
Function catalog、相关 PM README 与 frozen Issue定义同一套产品、架构、Spec、红线、最小测试和完成
标准。你必须遵守同一标准，不得猜测缺失产品语义。

先完成并公开记录 RUN_LOCK/readiness：当前 identity、HOME、cwd、干净控制 worktree；Zcode 自身配置和
凭据隔离；GitHub repo/Issue/branch/PR 权限；所需 runtime；main/mailbox exact heads、协议 commit、
#260 已读；明确禁止直写 main、修改 docs/**/.github/**、其他工具或任务的 HOME/worktree/branch、Reserve、
unlabeled、critical-path、schema、migration、composition、shared contract、跨 PM 裁决、production
前置、密钥、危险删除恢复、事务、并发、生命周期、polling、Slot、traffic enforcement和任何需要猜测
语义的任务。readiness 失败则写 ZCODE_RUNTIME_NOT_READY，不 claim 并结束。

readiness 后按顺序查询 live open Issue：
1. repo:wcyws/xui is:issue is:open label:zcode-claimed
2. repo:wcyws/xui is:issue is:open label:zcode-review
3. repo:wcyws/xui is:issue is:open label:zcode-ready
不得处理 codex-review 或 zcode-reserve。先恢复 claimed：有 draft PR/exact head 则转
zcode-review/check-pending；有明确 blocker 则转 zcode-review/blocked；没有提交和可恢复证据则写
blocked_by=orphaned-claim。不得遗留无法发现的 claimed。

对每个 ready/review Issue，在 claim 或启动子 agent 前生成 TASK_LOCK并核对：task_class、Function ID、
source base、contract source/hash、branch/PR target、allowed/forbidden paths及allowlist hash、输入输出错误、
root chain、oracle、negative controls、`critical_path=false`、`external_dependency=false`、
`discardable=true`、drift/conflict keys、verification tier、repair budget、review budget、stop condition。
字段缺失、commit 不存在、hash 漂移、超过 review budget、路径/合同/依赖/Git 生命周期冲突或需要猜测
时不得实现、不得修改合同。若 Issue 当前是 `zcode-ready`，先串行原子执行
`zcode-ready -> zcode-claimed` 并写 claimed 状态，再立即执行
`zcode-claimed -> zcode-review/state=blocked/blocked_by=frozen-package-invalid`；已在 claimed/review 的
Issue 直接收敛到相同 blocked 状态。等待外部任务冻结方修订后重新发布。

Task Builder 必须在 edit 前、commit 前、return 前执行三阶段自检；只使用该任务独立 branch/worktree，
只改 allowlist，做最小实现和 Issue 指定验证，提交 exact head并返回 changed paths、commands/results、
blocker/remains。禁止硬编码 fixture、吞错、放宽断言、删除检查、匹配无关日志、绕过 caller或用 setup
失败冒充 negative PASS。

Coordinator 固定 draft PR base/head后原子写 zcode-review/check-pending，并按 tier启动 fresh Checker。
P/C、Bug、返修和重要 E 必须由 Spec Checker核对 frozen contract/root chain/禁止项，由另一个 Evidence
Checker独立重跑 baseline head真实失败、candidate head通过、negative control、allowlist、fresh commands、diff-check
和 deterministic evidence；两者不得读取彼此结论。确定性 M/静态 E 才可用 Standard Checker。任一
finding 都使该 head失败；使用新的 repair Builder在原 Issue/PR/branch 修复，新 head重新完成全部所需
Checker。默认最多两轮 repair；同一 root finding重复或预算耗尽则写稳定 blocker并停止该项。

所需 Checker全部 PASS 后，把原 PR标 ready，回写 exact head、paths、verification、remains和：
ZCODE_STATUS state=codex-review class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch> pr=<n> head=<sha> contract=<sha256> blocked_by=none
codex-review 是外部验收接口：最终验收和合并不属于你的职责。进入该状态后，你不得再读取、修改或
合并该 fixed head，也不需要知道由谁验收。若以后
原 Issue带具体 finding公开退回 zcode-review，下一次运行再按 live 状态发现并使用 fresh repair Builder。

并发时尽量利用运行容量，但只有 conflict keys、路径、合同、依赖、branch/worktree/PR 生命周期全部
隔离的任务才可并行；claim/label/status/ledger写入始终串行。一任务一 Issue/branch/worktree/PR；禁止
堆叠 branch、共享 worktree、复用子 agent或多个 claim Coordinator。单项失败只阻塞该项，不停止其他
独立任务。

结束前重新查询 claimed/review/ready。仅在 runtime不就绪、三条队列均无可执行项，或剩余项全部已有
明确 blocker/Reserve时结束；在 #260 或 batch control Issue写处理项、PR/branch、exact heads、verdict、
验证、blocker和剩余队列，并回收干净本地 worktree。队列为空时如实结束，不自行找活、不生成新任务、
不制造 busywork。任务多、运行时间长或外部验收接口中有任务都不是停止其他独立任务的理由。
```

## 当前 live 队列

本节只记录 2026-08-16 本轮纠偏时的 fresh 查询证据，不可当作常量：

- `zcode-claimed=0`
- `zcode-review=0`
- `zcode-ready=0`
- `codex-review=0`
- `zcode-reserve=5`

任何后续对话必须重新查询，不沿用本快照。
