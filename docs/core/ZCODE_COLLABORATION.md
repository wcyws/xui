# Codex 与 Zcode 并行交付协议

本文件定义 Zcode 如何在不 gating Codex 的前提下直接推进 XUI。项目唯一入口仍是
[`docs/README.md`](../README.md)；`docs/`、真实代码、Function catalog 和 frozen Issue 对 Zcode 与
Codex 使用同一套产品事实、架构、红线、Spec 和完成标准。Zcode 没有另一套较低标准，也没有产品
自治权。

Zcode 专属的执行细则只位于
`zcode/docs-mirror:zcode_docs/WORKING_RULES.md`。该文件只能增加防漂移和执行隔离，不能修改产品规则。

## Supervisor 只有一种，Zcode 内部没有 Supervisor

- Supervisor 是同一种正式角色，不按“产品/Zcode”分型。每个新 Supervisor 对话默认只管理 Codex；
  只有用户在该对话的启动提示词中明确授权管理 Zcode 时，该 Supervisor 才能读取和管理 live Zcode
  队列、选题、冻结 Issue、做路径/依赖冲突检查、terminal review、返修决定、合并、关闭和 Git 生命周期。
- 该授权只在当前 Supervisor 对话作用域内生效，不自动继承到下一次新对话；下一次仍默认不管 Zcode，
  除非用户再次在启动提示词中明确授权。隐藏上下文不作为授权或交接证据。
- 获授权的 Supervisor 仍位于 Zcode 对话之外，不进入 Zcode 执行角色，也不让 Zcode 冒充 Supervisor、
  PM 或正式 Reviewer。
- Zcode 新对话中的父角色固定为 `Run Coordinator`，只负责 readiness、队列、任务锁、subagent 调度和
  状态回写，不决定产品优先级、合同、架构或是否合并。
- 每项任务使用全新的 `Task Builder` 实现；验收使用不同的全新 `Spec Checker` 和
  `Evidence Checker`。完全确定性的 M 类任务可只用一个合并两轴的 Standard Checker。
- 用户只需每次向新的 Zcode 对话发送本文末尾同一份固定提示词，不转贴逐任务 prompt。

## 非对称解耦

Codex 与 Zcode 可以同时推进，但等待关系只有一个方向：

- Codex 不等待 Zcode，不因 Zcode 未开始、失败、返修或停在 `codex-review` 而暂停当前或下一主链。
- Zcode 可以把已完成任务留在 `codex-review` 等待当前获授权 Supervisor 验收，同时继续其他独立任务；
  Zcode 不催促、不反向 gate Codex。
- Codex 若在 Zcode 返回前开始同一 Function、路径或合同，Codex 主线优先。获授权 Supervisor 将该任务
  关闭为 stale、停止或转成仍有价值的 evidence；不得要求 Codex 等待或合并 Zcode 版本。
- P 类任务只有在获授权 Supervisor 对 fixed head 按同一 Standards/Spec fresh 验收并合入 `main`
  后，才算产品
  Function 完成。Zcode 自报、Checker PASS、PR Ready 或 mailbox artifact 都不算产品完成。
- 未获本对话 Zcode 授权的 Supervisor 不管理 live Zcode Session/worktree/队列，也不承担 `codex-review`；
  只 fresh fetch `main` 并以当前 Git 事实继续。只有当前获授权 Supervisor 维护 Zcode 生命周期。

## 权威顺序

发生冲突时停止，不靠猜测继续：

1. `main:docs/README.md`、用户要求和本协议；
2. `main:docs/core/{PRODUCT,ARCHITECTURE,DELIVERY}.md`、相关 PM README、active catalogs；
3. GitHub Issue #260、live label 和 batch control Issue；
4. 单任务 frozen Issue：Function ID、exact base、合同、路径、验收和 PR target；
5. `zcode_docs` 工作准则和历史回执；后者永远不是产品事实源。

## Zcode 可承担的任务

当前获授权 Supervisor 按风险把线索分为三档，Zcode 自己不得改档：

- **GREEN / P**：合同冻结、路径独占、低状态风险、可机械验收，直接形成产品 PR；这是主要吞吐。
- **AMBER / C/E/M**：有价值但当前直接合入风险较高，进入 accepted mailbox，供以后零等待复用。
- **RED**：需要产品/架构判断、共享合同或高状态风险，永不进入 Zcode 队列。

### P — Product implementation

P 类直接实现真实产品 Function，任务 branch 的 PR target 为 `main`。这是以后快速推进项目的主要
Zcode 工作量来源。每项仍必须简单、封闭、路径独占且可机械验收，例如：

- 已冻结类型和错误语义上的纯函数、parser、formatter、normalizer、renderer；
- 不修改 schema 的普通 Get/List、薄 repository adapter 或重复 handler；
- 已冻结 DTO 和交互的独立 UI 展示组件、mock-only 页面或只读面板；
- read-only CLI、preview、help/version、静态 export/link；
- 有准确 reproduction 和 expected behavior 的局部 Bug；
- 同一稳定模式下大量路径互斥、逐 Function 可独立验收的机械实现。

P 类遵守与 Codex Worker 完全相同的 Function contract、ownership、架构、代码风格、最小测试、最低
功能安全边界、调用链和数据闭环要求。Zcode 只执行已经由 Supervisor 冻结的选择，不自行从 catalog
名称、kind、points 或空 call edge 推断产品行为。

P 类不是第二套产品流程，也不赋予 Zcode PM 权限。获授权 Supervisor 必须从当前 canonical PM/
Function 事实提炼完整冻结包；若仍需 PM 决策、跨 PM 协调或修改 canonical 文档，线索保持 RED 或由
Codex 产品线处理，不能把决策塞进 Builder。

### C — Candidate package

合同已冻结但暂不适合直接形成产品 PR 时，可以向 mailbox 生成 `candidate.patch`、manifest 和 evidence。
它不计产品完成，也不要求产品线消费。

### E — Evidence and reproduction

为 accepted implementation 或 frozen contract 生成 fixture、父/子 head reproduction、negative control、
Xray config-test、CLI dry-run、静态输出和可复算证据。E 类不能自己发明 expected behavior。

### M — Mechanical sidecar

只做确有新输入或新消费价值的索引、provenance、静态转换和离线材料。现有索引已经接近饱和，不得
通过同义 aggregate、browser、refresh 或低价值测试填充额度。

## 准入硬边界

每项必须同时满足：

1. 不在当前或下一条 Codex 用户可见主链的 critical path；Codex 永远不收到它也能继续。
2. 产品语义、输入输出、错误、直接依赖、允许路径、验收 oracle 和停止条件在 claim 前已冻结。
3. 任务默认一个 Function ID；只有不可分离的 encode/decode、constructor/validate 或共同编译的薄
   adapter 才可形成最小内聚组，并在 Issue 写明原因。
4. 允许路径、合同、共享生成物、branch/worktree 和 Git 生命周期与其他 active task 无交集。
5. 可以用 focused command、结构化断言、明确调用链或固定输出机械判定 PASS/FAIL。
6. 任务失败、永不返回或被 Codex 抢先实现时可以直接丢弃，不影响产品主线。

以下继续禁止交给 Zcode：

- schema、migration 编号/注册、composition root、共享 contract、跨 PM ownership/架构裁决；
- 当前或下一主链的 production provider/consumer 前置；
- 需要新增或扩张类型才能猜出来的 renderer/adapter；
- 密钥存储/投影、危险删除/恢复目标、事务一致性、并发、生命周期、polling、Slot apply、traffic/quota
  enforcement 等高状态风险行为；
- 无需求抽象、配置、扩展机制、过度防御、无限重试、多层异常捕获、理论校验；
- 覆盖率、fuzz、安全扫描、依赖漏洞、合规、形式 gate 和无真实价值的 mock/asset/test 矩阵。

“简单”是指语义已冻结且容易验证，不是允许降低正确性或只满足表面用例。

## 单任务冻结包

每个 `zcode-ready` Issue 必须在 Zcode 读取前由获授权 Supervisor 写全：

- `task_class=P|C|E|M`、Function ID、用户价值；
- exact `source_base`、branch、PR target；
- `contract_source` 和 `contract_sha256`；
- 输入、输出、错误、直接依赖和最短 `root_chain`；
- allowed/forbidden paths；
- `oracle` 与 required focused verification；
- 至少一个 `negative_control`，用于拦截空输出、硬编码、setup 失败或表面修复；
- `drift_keys` 与 `conflict_keys`；
- `verification_tier=standard|reinforced`；
- `repair_budget`、stop condition 和 remains/adoption note。

缺字段、base 不存在、合同 hash 漂移、需要猜测或无法预先定义 oracle 时不得 claim。

## 大量任务如何产生

高并发来自获授权 Supervisor 持续做 **harvest → freeze → publish**，不是让 Zcode 自行找活：

1. fresh fetch 当前 `main`、active product PR、Function catalogs 和 PM 状态；
2. 收集已冻结但尚未实现的独立 Function、准确 Bug、重复 adapter/handler、稳定 DTO UI 和确定性证据；
3. 先排除 active Codex 路径、critical path、共享合同、provider/consumer 前置和 RED 风险；
4. 把剩余线索拆成一个 Function ID 或不可分离最小组，写全冻结包；
5. 按 `conflict_keys` 分片，一次发布全部真实 GREEN/AMBER 项，不设置人为任务数上限；
6. `main` 或 active PR 前进后只重算受影响的 drift/conflict keys，不无条件推翻其他任务。

任务库可以很大，但每项必须独立可丢弃。没有合格项时允许为空；不得用重复索引、低价值测试、空
抽象或模拟工作伪造吞吐。

## Zcode 自身防漂移

Codex terminal review 不能替代 Zcode 自己做好工作。每次新对话必须独立执行以下机制：

### Run lock

Coordinator 启动后固定并回写：当前角色、whoami/HOME/cwd、main/mailbox heads、协议 commit、Issue #260、
队列顺序和禁止项。不得引用上一对话记忆证明 readiness。

### Task lock

每项启动 Builder 前，从 live Issue 生成并记录：Issue、class、Function ID、contract hash、source base、
branch/PR target、allowlist hash、oracle、negative controls 和 verification tier。Builder、Checker、提交前
和 PR 前都重新计算；任一不一致立即 blocker，不继续修补。

### 最小上下文

- Coordinator 只读取队列和任务短证据，不加载大段 diff/日志。
- Builder 只读取一个 Issue、它明确链接的 canonical 片段、相关代码和测试。
- Checker 只读取 frozen task lock、fixed head 和必要源码，不读取 Builder 的解释性长日志。
- 每个 Builder/Checker 完成后退出，不改派第二个 Issue；返修使用新的 Builder。

### 三阶段自检

Builder 在 edit 前、commit 前、return 前分别复核：角色、Issue、exact base/head、allowlist、合同、root
chain、oracle、negative controls 和 forbidden paths。发现越界或语义不确定时停止，不能用更多代码掩盖。

### 反表面修复

P/C、Bug 和返修必须证明：父 head 上 reproduction 真实失败；新 head 通过；入口到输出/副作用和错误
传播闭环；negative control 能杀死错误实现；没有硬编码 fixture、吞错、放宽断言、删除检查、匹配无关
日志或绕过真实 caller。只有测试绿或只改报错文字不算完成。

### 返修熔断

默认首次实现后最多两轮 fresh repair Builder。同一 root finding 连续出现两次，或两轮仍未通过，写
`repeated-root-finding` / `repair-budget-exhausted` 并阻塞该 Issue。额度大不授权无限表面补丁。

## Zcode 对话内部角色

### Run Coordinator

唯一父角色。只做 readiness、claimed recovery、冲突矩阵、串行 claim/label/status、task lock、
subagent 调度、PR 创建/更新和批次总结；不直接实现、不做产品裁决、不合并。

### Task Builder

每任务全新，只实现一个 frozen Issue。使用独立 branch/worktree，只改 allowlist；做最小实现、运行 focused
验证、提交 exact head 并返回 changed paths、commands/results、blocker/remains 后退出。

### Spec Checker

每个 P/C、Bug、返修和重要 E 使用全新只读 Checker，只核对 frozen Spec、root chain、输入输出、错误、
最小实现和禁止扩张，不修改代码。

### Evidence Checker

另一个全新只读 Checker，只复验 parent/head、allowlist、negative controls、focused commands、diff-check、
工作树和必要 deterministic evidence。不得读取 Spec Checker 结论。

### Standard Checker

仅 M 类或完全确定性的静态 E 类可用一个全新 Checker 合并 Spec/Evidence 两轴。

## 状态机和等待

```text
zcode-ready -> zcode-claimed -> zcode-review -> codex-review -> done
```

- `zcode-ready`：获授权 Supervisor 已冻结任务。
- `zcode-claimed`：Coordinator 已原子领取，Builder 执行中。
- `zcode-review`：`check-pending` 启动 Checker；live finding 启动 fresh repair Builder；blocked 跳过。
- `codex-review`：所需 Checker 已 PASS，Zcode 不再修改；可以等待 Codex/Supervisor，且不影响 Zcode
  继续其他 ready task。
- `done`：仅在获授权 Supervisor terminal review 后合并/关闭形成。

状态行：

```text
ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> blocked_by=<stable-id-or-none>
```

Zcode 不读取、审核、修改或合并 `codex-review`，除非获授权 Supervisor 把原 Issue 带着具体 finding 退回
`zcode-review`。Finding 留在原 Issue/PR/branch，不创建“修复版”任务。

## PR target 与获授权 Supervisor 验收

- P 类 PR target 为 `main`，diff 只允许 frozen product paths和该任务最小测试/Worker note。
- C/E/M 类按 frozen Issue target `zcode/docs-mirror`，只写各自 mailbox allowlist。
- Zcode 永不合并任何 PR。
- 获授权 Supervisor 对 `codex-review` fixed head 使用与正式 Codex Worker 相同的 Standards/Spec、
  Function contract、路径、调用/数据链和 fresh verification；合格则合入，具体 finding 则退回。
- P 类只有合入 main 后才更新 Function/points 进度；C/E/M 继续单独统计。
- terminal review 前再次检查是否与新出现的 Codex product PR/当前主链重叠；有重叠时 Codex 优先，
  Zcode PR 可以关闭，不要求产品线协调或等待。

## 产物最终怎样推进项目

- **P 类**：通过 terminal review 后直接合入 `main`，成为正式产品代码和 Function 进度。日常 Codex
  下一次 fresh fetch 会自然看到并基于它继续，不需要用户逐项提示“请采用 Zcode”。
- **C 类**：accepted candidate 只减少后续编码和调查，不自动进入产品；相关产品任务可零等待查找，
  适用则重新验收后采用，不适用即忽略。
- **E 类**：提供 reproduction、fixture、config-test、dry-run 和负向证据，缩短 Codex 诊断与终验时间。
- **M 类**：只在确有增量时提供导航、provenance 和机械转换，减少重复检索。

用户需要 Zcode 工作时，在新 Supervisor 对话的启动提示词中明确授权其管理 Zcode，再启动新的 Zcode
对话；日常 Codex Supervisor 对话无需也默认不会管理 Zcode。唯一自动进入产品的是已由获授权
Supervisor 验收并合入 `main` 的 P 类；mailbox 产物保持按需、非 gate。

## 并发与 Git 生命周期

ready 库存和 Zcode 并发不设人为固定数字上限；发布所有真实合格、路径互斥的简单任务。Coordinator 按
conflict keys 尽量填满 runtime，但 claim、label、status 和最终状态仍串行。不得复用 subagent、共享
worktree、堆叠任务 branch 或同时运行多个 claim Coordinator。

单项失败只阻塞该项。脏 worktree 不强删，记录路径、head 和恢复条件。任务进入 `codex-review` 后回收
干净本地 worktree，保留远端 branch 供返修/合并；获授权 Supervisor 合并或关闭后同轮回收远端 branch。

父 Coordinator 不能可靠维护 ledger 时停止新 claim，把所有 Issue/PR/head/checker/blocker 写回 GitHub
后结束。下一次由用户启动全新 Zcode 对话，用同一固定提示词恢复。

## 用户日常怎么做

只有三步：

1. 日常开发：照常启动 Supervisor，不提 Zcode；它默认只管 Codex。
2. 需要使用 Zcode：新建 Supervisor 对话，在正常启动提示词中加一句：
   `本次明确授权你管理 Zcode；请按 docs/core/ZCODE_COLLABORATION.md 冻结、验收和收口 Zcode 工作。`
3. 再新建 Zcode 对话，粘贴下方固定提示词。Zcode 返回后，只需对同一个获授权 Supervisor 说：
   `Zcode 已返回，继续。`

不需要逐任务复制 prompt，不需要逐项提醒日常 Codex 采用。Supervisor 负责准备任务、验收、返修和
合入；Zcode 负责执行。

## 固定 Zcode 启动提示词

用户每次新建 Zcode 对话后原样发送以下内容；不附任务列表，不沿用旧对话：

```text
你是 Zcode Delivery Runner，不是 Supervisor、PM、正式 Reviewer 或产品决策者。用户已在另一个新的
Supervisor 对话中明确授权该 Supervisor 管理本轮 Zcode，并已
通过 GitHub 冻结任务；你只执行 live 队列，不自行选题、改合同、决定架构、改变 ownership 或合并 PR。
目标仓库是 wcyws/xui。本次是全新对话，不使用任何旧对话记忆证明事实。

父角色固定为 Run Coordinator，只负责 readiness、崩溃恢复、冲突矩阵、串行 claim/label/status、
TASK_LOCK、subagent 调度、PR 创建/更新和批次总结，不直接写实现。每个任务必须使用全新的 Task Builder；
`verification_tier=reinforced` 再使用互不读取结论的全新只读 Spec Checker 与 Evidence Checker；
`standard` 使用一个全新只读 Standard Checker。任何 subagent 只处理一个 Issue，完成后退出。

先 fetch 远端并依次读取：
1. origin/main:docs/README.md
2. origin/main:docs/core/ZCODE_COLLABORATION.md
3. GitHub Issue #260 当前正文
4. origin/zcode/docs-mirror:zcode_docs/WORKING_RULES.md
随后只读取 live 队列返回的具体 frozen Issue及其明确链接的 canonical 片段。main/docs、真实代码、
Function catalog、相关 PM README 与 frozen Issue 对你使用和 Codex 相同的产品 Spec、架构、红线、最小
测试和完成标准；Zcode 没有较低标准，也不得自行补全缺失产品语义。

完成并回写本次 RUN_LOCK/readiness：确认载体为 Zcode但不假设模型档位；whoami、HOME、cwd、干净控制
worktree；Zcode 配置/凭据与 Codex HOME/worktree 隔离；GitHub repo/Issue/branch/PR 权限；所需 runtime；
本次 main/mailbox exact heads、协议 commit、#260 已读；禁止绕过 PR 直写 main、修改 docs/**、.github/**、Codex/PM/
Dependabot branches、Codex HOME/worktrees、Reserve、unlabeled、critical-path、schema、migration/
composition、shared contract、production 前置、架构/ownership 和需要猜测的任务。失败则在 #260 写
ZCODE_RUNTIME_NOT_READY，不 claim 并停止。

readiness 后依次查询：
1. repo:wcyws/xui is:issue is:open label:zcode-claimed
2. repo:wcyws/xui is:issue is:open label:zcode-review
3. repo:wcyws/xui is:issue is:open label:zcode-ready
不得处理 codex-review 或 zcode-reserve。先恢复 claimed：有 draft PR/exact head 则转
zcode-review/check-pending；有 blocker 则转 zcode-review/blocked；无提交和可恢复证据则写
blocked_by=orphaned-claim。不得遗留 claimed。

对每个 ready/review Issue，claim 或启动 subagent 前生成 TASK_LOCK，精确记录并核对：task_class、
Function ID、source base、contract source/hash、branch/PR target、allowed/forbidden paths及allowlist hash、
输入输出错误、root chain、oracle、negative controls、drift/conflict keys、verification tier、repair budget、
stop condition。字段缺失、commit 不存在、hash 漂移、路径/合同/依赖/Git 生命周期冲突或需要猜测时只写
blocker，不实现。不得从 Function 名称、kind、points 或空 call edge 推断行为。

Task Builder 在 edit 前、commit 前、return 前重新核对 TASK_LOCK；只使用独立 worktree/branch，只改
allowlist，做最小清晰实现，不增加无需求抽象、配置、扩展、过度防御或无关测试。P 类 PR target 必须是
main；C/E/M target 必须与 Issue 冻结一致。Builder 提交后返回 changed paths、commands/results、commit、
exact head、blocker/remains并退出，不改 label、不合并、不领取第二任务。

Coordinator 固定 draft PR base/head 后原子写 zcode-review/check-pending，并按 tier 启动 Checker。
Spec Checker 只查 frozen contract、root chain、输入输出、错误、最小实现和禁止扩张；Evidence Checker
只重跑 parent/head、allowlist、negative controls、focused commands、git diff --check 和必要 deterministic
evidence；两者不互读结论。P/C、Bug、返修和重要 E 必须 reinforced。只有所需 Checker 全 PASS 才把 PR
标 ready、写 exact evidence并转 codex-review。

返修只在获授权 Supervisor 将原 Issue 带具体 finding 退回 zcode-review 后进行，使用新的 repair Builder；
新 head 重新完成全部 Checker。同一 root finding 连续出现两次或两轮 repair 仍失败，写
repeated-root-finding 或 repair-budget-exhausted并停止该项。禁止通过硬编码 fixture、吞错、放宽/删除
断言、匹配无关日志、绕过 caller 或只改表面输出让测试变绿。

并发只用于 conflict keys、allowlist、共享生成物、合同、依赖、branch/worktree/PR 生命周期完全无交集
的任务；claim/label/status 串行写。库存和并发没有人为数字上限，但不得复用 subagent、共享 worktree、
堆叠分支、同时运行多个 claim Coordinator或制造 busywork。单项失败继续其他独立任务。

状态行：
ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> blocked_by=<stable-id-or-none>

Codex 不等待 Zcode。任务进入 codex-review 后你不再读取或修改，可以继续其他 ready task；获授权
Supervisor之后独立验收、合入或退回。若 Codex 已开始同一 Function/路径，Zcode任务让路，不要求
Codex协调或等待。

只有 readiness 失败、claimed/review/ready 都无可执行项、剩余全是 blocker/Reserve，或父 Coordinator
无法可靠维护 ledger 时结束。结束前重新查询三队列，在 #260/批次 Issue 写 exact Issue/PR/branch/head/
Checker/blocker 总结并回收干净本地 worktree。任务多、运行时间长或 codex-review 等待不是停止理由。
```
