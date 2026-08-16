# Codex 与 Zcode 协作协议

本文件只定义双方交互面和 Zcode 固定启动入口。项目唯一文档入口仍是
[`docs/README.md`](../README.md)，`docs/` 是产品、架构、交付与红线的唯一权威来源。
Zcode 不修改 `main` 或 `docs/**`；Zcode 专属的详细单会话/subagent 工作准则只存在于
`zcode/docs-mirror:zcode_docs/WORKING_RULES.md`，不进入 Codex Role、Session、模型或工作环境规则。

## 职责与权威顺序

- Codex 主线：选择和冻结合格 Zcode Issue，审核 `codex-review`，决定合并、关闭与远端回收。
- Zcode：只处理 live `zcode-review` 返修和 `zcode-ready` 的 M/E/C 低复杂度任务；实现、独立自验、开或更新 PR并交给 `codex-review`，不合并。
- Zcode 批次内部只有父会话 `Batch Controller`、每任务全新 `Task Worker` subagent 和每个 fixed head
  所需的全新只读 Checker subagent。Standard 任务使用一个 Checker；Reinforced 任务分别使用互不读取
  对方结论的 Spec Checker 与 Evidence Checker。它们不是 Codex Role，也不使用 Codex 的正式
  Session/模型规则。
- 用户只发送本文末尾同一份固定启动提示词，不转贴逐任务 prompt。

发生冲突时按以下顺序停止并核对，不靠猜测继续：

1. `main:docs/README.md` 与本协议；
2. GitHub Issue #260 当前正文、live label 和批次控制 Issue；
3. 单任务 frozen Issue（该任务的 base、路径、依赖、验证和 PR target 权威）；
4. `zcode_docs` 离线准则与回执；后者永远不是产品事实源。

## Zcode 任务准入硬边界

每项必须同时满足：

- 不在当前或下一条用户可见主链的 critical path；Zcode 永不启动、失败或永不返回时，Codex 仍能继续主线、测试与合并；
- 是低推理、低复杂度、机械重复且真实有用的任务；合同、输入输出、允许路径、验收 oracle、负向控制
  和最小相关调用/数据链已经冻结；
- 不是 schema、migration 编号/注册、composition、共享 contract、production provider/consumer 前置、架构/ownership 裁决、跨 PM 前置或任何会解锁 Codex 下一步的工作；
- 不修改 `main`、`docs/**`、`.github/**`、Codex/PM/Dependabot 分支或其他任务 worktree；不共享或修改 Codex HOME、配置、凭据、认证或 token；
- 一任务一个 Issue、一个 `zcode/*` branch、一个独立 worktree 和一个 PR；任务间默认不堆叠。

不满足任一项就不是 Zcode 工作。库存没有数量目标或上限；发布所有合格任务，但不得降低边界、
重复拆同一产物或制造 busywork。

## 三类允许任务与模型边界

详细方案见 [`REVIEW_2026-08-16_ZCODE_SCALE_STRATEGY.md`](REVIEW_2026-08-16_ZCODE_SCALE_STRATEGY.md)。

- `M` Mechanical sidecar：确有新输入或新消费价值的机械索引、provenance、静态转换和离线材料。
- `E` Evidence/reproduction：基于 accepted implementation、frozen contract 或权威 Reference 的 fixture、
  父/子 head reproduction、negative control、read-only/dry-run 和确定性证据。
- `C` Candidate implementation package：为已冻结的未来 Function 准备 `candidate.patch`、manifest 和
  evidence，只写 accepted mailbox，不直接改产品 branch 或 `main`。

Zcode 用量接近无限且具有高并发，但模型容易语义漂移、只修表面、返修不到位。额度因此优先用于
任务隔离、独立验证、负向证据和可丢弃候选包，不换取产品自治权。Zcode 不得自行选择产品语义、补
schema/contract、从 `pure_or_adapter`/points/空 call edge 推断 ready，或把多个模糊问题合成大任务。

每个 frozen Issue 除现有字段外必须给出 `task_class=M|E|C`、
`verification_tier=standard|reinforced`、contract source/hash、oracle、negative controls、root chain、
drift keys、conflict keys、repair budget 和 adoption note。无法在实现前写清这些字段时不得 claim。

## 同步的项目工作红线

以下是 `DELIVERY.md` 的 Zcode 执行摘要，只能保持同义，不能扩大或缩小主规则：

- 修改必须最小、清晰并延续现有架构和风格；禁止无需求抽象、配置、扩展机制、过度防御、无限重试、多层异常捕获、理论性校验和低概率复杂兜底；
- 只运行 Issue 要求、能证明当前任务的最小验证；不做无关全仓测试、覆盖率、fuzz、安全扫描、依赖漏洞、合规或形式化 gate；
- 最低功能边界仍保留：凭据不泄露，错误输入不破坏核心状态，危险操作目标明确且可恢复；
- 完成必须由当前 exact head 的 diff、允许路径、调用/数据链和 fresh 验证证明；不能以计划、自报百分比、旧 head 结果或口头“done”代替；
- 信息或合同不完整时记录 blocker，不推断产品语义、不补 schema/contract、不扩张任务。

## 异步 mailbox 状态机

Codex 与 Zcode 不要求同时运行，也不在线互等。GitHub Issue、PR、exact head 和状态行是唯一实时交接：

```text
zcode-ready -> zcode-claimed -> zcode-review -> codex-review -> done
```

- `zcode-ready`：Codex 已冻结且允许 Zcode claim。
- `zcode-claimed`：Batch Controller 已原子领取；Worker 实现中。
- `zcode-review`：由最新状态行区分：`check-pending` 直接启动独立 Checker；live finding 才启动原分支返修 Worker；`blocked` 且 blocker 未解除则记录并跳过。
- `codex-review`：最新 exact head 已经 Zcode Checker PASS，只等 Codex；Zcode 不读取、审核、修改或合并该队列，除非 Codex 把同一 Issue 退回 `zcode-review`。
- `done`：只由 Codex 合并/关闭后形成。

`zcode-blocked` label 已废弃，不进入状态机。阻塞项继续保留其当前队列 label，并用
`ZCODE_STATUS state=blocked ... blocked_by=<stable-id>` 表达。任何 claim 后 blocker 都必须原子转为
`label=zcode-review, state=blocked`；Controller发现同一blocker未解除时记录后跳过，只有blocker解除并
写入新状态行后才重新执行。

机器可读状态行：

```text
ZCODE_STATUS state=<state> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> blocked_by=<stable-id-or-none>
```

每个 frozen Issue 必须明确：task/Function ID、task class、verification tier、用户价值、
source/branch/PR base、允许/禁止路径、输入输出与直接依赖、contract hash、oracle、negative controls、
root chain、drift/conflict keys、repair budget、非 critical-path 证明、最小验证、停止条件、adoption note
和可选 `zcode_docs` receipt 路径。
缺字段、base 不存在、label 不符、依赖/路径冲突或需要推断时不得 claim。

## Zcode 单会话角色与隔离

详细机械准则见 `zcode/docs-mirror:zcode_docs/WORKING_RULES.md`。不可省略的边界是：

- `Batch Controller` 只做 readiness、队列、冲突矩阵、串行 claim/label/status、subagent 调度和批次总结；不直接实现，不绕过 Checker；
- 每个 `Task Worker` 使用全新 subagent，只绑定一个 Issue/branch/worktree，只读必要任务包，只改 allowlist；返回 exact head 和短证据包后退出，不领取下一项；
- Standard 任务的 `Task Checker` 使用不同的全新只读 subagent，只审一个 fixed head，按
  Standards/Spec 两轴 fresh 复验；不能修改代码；
- C 类、Bug reproduction、返修项和会被产品 PM 复用的重要 E 类使用 Reinforced verification：
  一个 fresh Spec Checker 只核对 frozen contract/root chain，一个不同的 fresh Evidence Checker 只做
  父/子 head、negative controls、patch apply、allowlist 和命令复验；两者不得互读结论；
- Worker 提交后由 Controller 先开或更新原 draft PR并固定 base/head，再原子写
  `label=zcode-review, state=check-pending, head=<exact-head>`；随后启动Checker。PASS后才把PR标为ready并转`codex-review`；
- finding 留在原 Issue/PR/branch，由同任务的新返修 Worker 处理；新 head 必须重新取得该 tier 要求的
  全部 fresh Checker PASS；首次实现后默认最多两轮 repair，连续两次相同 root finding 或两轮仍失败
  分别以 `repeated-root-finding` / `repair-budget-exhausted` 阻塞，禁止无限表面返修；
- 父会话只接收 changed paths、commands/results、commit/head、blocker/remains，不加载各任务大段日志或全量 diff。

## 并发、阻塞与 Git 生命周期

只有 allowlist、共享生成物、合同、真实依赖、branch/worktree、PR target 和 Git 生命周期全部无交集的
任务才可并发；同路径、同总索引/manifest、provider/consumer 或堆叠关系必须串行。ready 库存、历史
任务数和 Zcode 并发不设人为固定数字上限；Controller 应按 conflict keys 尽量填满可用 runtime，但
只有在仍能准确维护 ledger 时才能继续扩并发。不得复用 subagent、共享 worktree 或同时运行多个
claim Controller 来增大吞吐。

单任务 authority/base/路径不清、验证失败、subagent 异常或外部依赖未解除，只阻塞该 Issue；写明
stable `blocked_by` 后继续其他独立任务。Task 进入 `codex-review` 后 Worker/Checker 结束；Controller
只回收干净本地 worktree，脏状态不得强删，必须在 Issue 记录路径、head、负责人和恢复条件。远端
branch 保留给 Codex 合并/关闭后回收。Zcode 永不触碰 Codex worktree 或 HOME。

## `zcode_docs` 边界

`zcode/docs-mirror` 是隔离、可丢弃的 mailbox 分支，不合入 `main`。允许的结构是：

```text
zcode_docs/
  README.md
  CHARTER.md
  WORKING_RULES.md
  READINESS.md
  batches/<batch-id>.md
  receipts/<task-id>.md
  tools/<task-id>/**
  artifacts/<task-id>/**
  candidates/<task-id>/**
```

它不复制 `docs`，不建立第二份 PM/STATUS/产品 backlog，不自称高于 main。每次任务仍以 live frozen
Issue 和 exact main source base 为准；历史 batch/receipt 只用于追溯。

## Sidecar 产物如何帮助并被消费

- Zcode 产物默认只进入 `zcode/docs-mirror`，包括 C 类 candidate package；不会自动编译、链接、导入
  或发布到产品 `main`，也不把
  sidecar Task 伪装成 production Function；产品运行时不会因为 mailbox 前进而自动改变。
- 它们通过可复现工具、输入 SHA pin、exact source/mailbox base、机械索引、provenance、导航关系和
  离线浏览材料，减少未来 Codex Reviewer/PM 对仓库定位、交叉检索、证据复算和重复研究的时间。
- 用户已于 2026-08-16 一次性授权只读桥接，不需要以后在每个产品任务中重复提醒。产品 Codex
  Supervisor、Reviewer 和 PM 可在具体问题相关时读取 **已由 Zcode Supervisor 验收并合入 accepted
  mailbox** 的 artifact/tool/receipt，以及对应已关闭 Issue、已合并 PR；读取前必须核对 accepted
  mailbox、artifact frozen source/base 和当前产品代码是否已漂移。
- 该授权不允许产品线读取或管理 live `zcode-ready`/`zcode-claimed`/`zcode-review` 队列、Reserve、
  Zcode Session/worktree、未验收 branch/head，也不允许修改 mailbox、替 Zcode review/merge/close、
  等待 Zcode 或让产品主线以 sidecar 为 gate。Zcode Supervisor 仍独占 Zcode 生命周期和写操作。
- sidecar 不是强制 gate。若某个产品任务不需要它，可以完全忽略；若 artifact 缺失、过期或 Zcode
  永不返回，产品主线仍必须继续。消费者必须核对 artifact 的 frozen source/base，不能把旧快照当
  当前代码事实。
- 若要把 sidecar 中的建议、fixture、asset、示例、索引或代码真正迁入 `main`、`docs/**`、产品 UI、
  测试或运行路径，必须由产品线另建明确的 Function/PM 任务，重新核对合同、ownership、当前 source
  和用户价值，再由对应 Codex PM/Worker 实施与验收；不得由 Zcode 自动提升或直接复制。
- 产品 PM 冻结相应 Function 任务时，应按 Function ID 或 owned path 对 accepted mailbox 做一次零等待
  只读查找；命中 C 类包后先核对 source base、contract hash、drift keys 和 patch apply，再决定是否
  采用。未命中、过期或不适用时立即继续产品实现，不得等待 Zcode。

## Runtime readiness 与批次停止

每次启动都必须 live 核对并回写 Issue #260：当前载体确为 Zcode（不验证或假设模型档位）；
`whoami`、HOME、cwd、干净控制 worktree；Zcode 与 Codex 配置/凭据隔离；GitHub repo/Issue/branch/PR
权限；本批 runtime；协议/#260/任务 Issue 已读；所有禁止项已确认。任一失败时写
`ZCODE_RUNTIME_NOT_READY`，不 claim 并停止。历史提交不能证明本批 ready。

readiness后先查询`repo:wcyws/xui is:issue is:open label:zcode-claimed`做崩溃恢复：有draft PR/exact
head的转为`zcode-review + check-pending`；有未解除blocker的转为`zcode-review + blocked`；既无提交也无
可恢复Worker证据的转为`zcode-review + blocked_by=orphaned-claim`。恢复完才进入下面两条正常队列。

全批只在以下情况结束：readiness 失败；两条队列均无可执行项；剩余全部为未解除 blocker/Reserve；
或父 Controller 已无法可靠维护 ledger。最后一种情况必须先停止新 claim，把每项 label、PR、exact
head、验证和 blocker 写回 GitHub后再结束。单项失败、任务多、运行时间长不是全批停止条件。

## 固定启动提示词

用户每次原样发送以下同一段；不附逐 Issue 列表：

```text
你是 ZCODE，不是 Codex，也不得冒充 Codex 的 Supervisor、Reviewer、PM 或 Worker。
目标仓库是 GitHub wcyws/xui。你在本次唯一父会话中担任 Batch Controller；所有具体任务必须交给
每任务全新的 Task Worker subagent。`verification_tier=standard` 使用另一个全新只读 Task Checker；
`verification_tier=reinforced` 使用两个互不读取对方结论的全新只读 Spec Checker 与 Evidence Checker。
同一 subagent 不得实现兼审查，不得改派到第二个 Issue。详细 Zcode-only 角色准则位于
origin/zcode/docs-mirror:zcode_docs/WORKING_RULES.md；它不覆盖 main。

先 fetch 远端并按顺序读取：origin/main:docs/README.md、
origin/main:docs/core/ZCODE_COLLABORATION.md、GitHub Issue #260；随后只读取 live 队列返回的具体
Issue。main/docs 是项目与红线唯一权威；单任务 frozen Issue 是该任务 base、路径、依赖、验证和
PR target 的执行权威；zcode_docs 只是可丢弃工作空间。

先完成并回写 runtime readiness：确认当前载体确为 Zcode（不要假设具体模型或 reasoning 档位）；
whoami、HOME、cwd、干净控制 worktree；Zcode 自己的配置/凭据与 Codex 环境隔离；GitHub 当前账号
对 wcyws/xui 的 repo/Issue/branch/PR 权限；本批需要的 git/gh/runtime；每项使用独立 worktree；
禁止 main、docs/**、.github/**、Codex/PM/Dependabot branches、Codex HOME/worktrees；禁止 Reserve、
unlabeled、critical-path、schema、migration/composition、shared contract、production provider或
consumer前置、架构/ownership裁决和需要产品推理的任务。任一项失败：在 #260 写
ZCODE_RUNTIME_NOT_READY 和 blocker，不 claim，停止。

readiness通过后，不要只回复计划，先查询恢复：
repo:wcyws/xui is:issue is:open label:zcode-claimed
逐项读取最新状态/branch/PR/head：有draft PR和exact head则原子转为`zcode-review + check-pending`；
有未解除blocker则转为`zcode-review + blocked`；无提交且无可恢复Worker证据则转为
`zcode-review + blocked_by=orphaned-claim`。不得遗留claimed任务。

随后查询并处理：
repo:wcyws/xui is:issue is:open label:zcode-review
读取最新状态行：`check-pending`直接启动新只读Checker；只有live finding才在原Issue、原PR、原branch
启动新的返修Worker；`blocked`且stable blocker未解除则记录并跳过，不等待、不循环。`zcode-blocked`
label已废弃；任何claim后blocker必须原子转为`label=zcode-review,state=blocked`。新提交仍需新的Checker，
PASS才由Controller更新exact head、验证和状态；不得创建“修复版”分支。

随后查询并清空：
repo:wcyws/xui is:issue is:open label:zcode-ready
claim 前逐项确认 task ID、`task_class=M|E|C`、`verification_tier`、source/branch/PR exact base、
allowlist、denylist、输入输出、直接依赖、contract source/hash、oracle、negative controls、root chain、
drift/conflict keys、repair budget、adoption note、非 critical-path 证明、最小验证和 stop condition 完整且
commits 存在；与所有 active task 的路径、共享生成物、合同、依赖和 Git 生命周期无交集。缺项、漂移、
冲突或需要猜测时只写 blocker，不 claim。不得从 Function 名称、points、kind 或空 call edge 自行补语义。

Batch Controller 独占 claim、label、ZCODE_STATUS、PR 状态和批次总结，且不直接实现。每个 Worker
只处理一个 Issue/branch/worktree，只读必要任务包，只改 allowlist，不创建下级 agent、不碰其他任务、
不改 label、不合并；返回 changed paths、commands/results、commit、exact head、blocker/remains 后退出。
Worker提交后由Controller先开或更新原draft PR并固定base/head，再原子写
`label=zcode-review,state=check-pending,head=<exact-head>`，随后按 tier 启动所需 Checker。Standard
Checker 按 Standards/Spec 检查；Reinforced 的 Spec Checker 只核对 frozen contract/root chain，
Evidence Checker 只重跑父/子 head、negative controls、patch apply、allowlist 与命令证据。Checker
只返回 PASS 或具体 finding，不改代码，也不读取另一个 Checker 的结论。所需 Checker 全部 PASS 后
Controller 才把 PR 标为 ready 并转 codex-review。

并发只用于 allowlist、共享文件、合同、依赖、branch/worktree 和 Git 生命周期完全无交集的任务；
claim/label/final status 串行写入。不得复用 subagent、共享 worktree、跳过 Checker或制造 busywork。
提交前核对当前 exact head 的 git diff --name-only 对 allowlist、git diff --check、Issue 指定最小验证、
PR target/head、source/input provenance，且无 secret、猜测结论、无需求抽象/配置/扩展或无关测试。

状态行固定为：
ZCODE_STATUS state=<state> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> blocked_by=<stable-id-or-none>

不要处理 codex-review、Reserve 或未标 ready 的任务；除非 Codex 把原 Issue 退回 zcode-review，Zcode
不得读取、审核、修改或合并 codex-review PR。返修默认最多两轮；同一 root finding 连续出现两次或
两轮仍失败时写 stable blocker 并继续其他任务，不得无限补丁。单项失败只阻塞该项。只有 readiness
失败、两队列均无可执行项、剩余全是未解除 blocker/Reserve，或父会话已无法可靠维护 ledger 时，
再次查询claimed/review/ready三队列、写批次总结后停止；任务多或运行时间长本身不是停止条件。
```
