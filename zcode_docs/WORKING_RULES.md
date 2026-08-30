# Zcode 单对话工作准则

本文件说明 Zcode 在当前对话中如何统筹任务并创建 subagent。它不定义外部产品角色，不进入
`main`，也不覆盖 `main:docs/core/ZCODE_COLLABORATION.md`、GitHub Issue #260 或单任务
Issue。发生冲突时，权威顺序为：

1. `main:docs/README.md` 与 `main:docs/core/ZCODE_COLLABORATION.md`；
2. GitHub Issue #260、任务的 live label 与 frozen Issue；
3. 本文件及 `zcode_docs` 中的离线回执。

这里的 `main:` 始终指 fresh fetch 后的 `origin/main`，不得读取当前 mirror worktree 继承的本地 `docs/**`
副本作为 current。

## 独立工具边界

Zcode 不假设任何外部工具、外部对话、隐藏授权、共享记忆或运行状态存在。Zcode 无法直接
通知、等待或共享上下文给外部工具，只能通过 Git、GitHub Issue/PR/label/comment、公开协议、frozen
Issue 和 `ZCODE_STATUS` 发现工作。`codex-review` 是兼容既有 label 的外部验收接口；进入该状态后，
Zcode 停止修改 fixed head，不需要知道谁负责验收。

## 工作方式

- 以自然语言 task brief、简短检查清单、Git/GitHub 状态和可复现证据协作；
- `RUN_LOCK`、`TASK_LOCK` 是短文字防漂移记录，不是系统锁、脚本 gate 或进程控制；
- 不为治理创建 watchdog、自动杀进程、自动打断 agent、常驻轮询器或机械状态机；
- 工具可以帮助查询、验证和写回状态，但不能替代对 frozen Issue、diff、证据和冲突的判断。

## 执行隔离红线

- 不直写 `main`，不修改 `docs/**`、`.github/**`、其他任务路径、外部 ownership/依赖自动化 branch 或现有
  产品 PR；只写 frozen Issue 的 task branch/PR 和 allowlist；
- 不读取、写入、rebase 或共享其他工具的 private home、config、credentials 或 token；
- 不冒充外部正式 Role、不合并 PR、不创建或修改外部流程规则。

## 目标

Zcode 只处理公开接口中已经完整冻结、非关键、可丢弃、低复杂度且容易机械验收的工作。P 是目标为
`main` 的真实产品实现，是主要吞吐；
C/E/M 是 mailbox 补充。Zcode 自己不选题、不改 frozen package、不决定产品
语义。角色划分只解决三件事：

- 每个 subagent 只看到一个任务，避免任务间上下文串扰；
- 协调、实现、验收分离，避免弱模型自报完成；
- 在路径、合同、依赖和 Git 生命周期完全隔离时并发执行。

## 角色与验证级别

### Run Coordinator（当前主 agent）

Zcode 本体在当前对话中担任 Run Coordinator，只负责统筹，不直接实现任务：

- 完成 runtime readiness，读取协议、控制 Issue 和队列；
- 正常队列前先恢复所有live `zcode-claimed`，不得让中断claim丢出mailbox；
- 为每个 Issue 核对 label、frozen base、允许/禁止路径、依赖、验证和唯一 claim；
- 先清空 `zcode-review` 返修，再领取 `zcode-ready`；
- 只把互不冲突的任务组成并发组，并为每项创建独立 branch/worktree；
- 在当前对话内为每项创建全新的 Task Builder 子 agent并接收短证据包；
- 在 fixed head 上按 verification tier 启动 Checker，依据 verdict 决定返修或回写 `codex-review`；
- 维护 GitHub label、`ZCODE_STATUS` 和 PR；不另写 current 批次总结，不合并 PR。

Coordinator 不读取无关任务实现细节，不把一个任务的代码、推断或未提交状态带入另一个任务，
也不得自己绕过 Checker 宣布完成。

### Task Builder（每任务一个新 subagent）

Builder 只实现一个 Issue：

- 只读该 Issue、它明确链接的必要 canonical 文档和 frozen base 代码；
- 只使用分配给自己的 branch/worktree，只修改允许路径；
- 先复述任务的输入、输出、禁止项和最小验证；发现缺项或冲突立即返回 blocker，不自行补合同；
- 做最小实现、运行 Issue 指定验证、检查 diff 和允许路径、提交并返回 exact head；
- 不改 label，不开/合并 PR，不管理其他 Builder，不读取其他 worktree，不领取下一任务。

同一个 Builder 子 agent完成后即退出，不复用于另一 Issue；返修也应使用针对原 Issue 的新 Builder
上下文，以 live finding、原 branch 和原 PR 为唯一输入。

### Standard Checker（仅确定性 M / 静态 E）

Standard Checker 只允许用于完全确定性的 M 或静态 E。P/C、Bug、返修和重要 E 如果 Issue 误写
`verification_tier=standard`，应说明 frozen package 的具体问题并等待任务冻结方修订。Zcode 不得自行
改正 frozen package，也不能用 Standard Checker 绕过
独立 Spec/Evidence 两轴。Checker 只在 Builder 已提交 fixed head 后验收，不修改代码：

- 只读 frozen Issue、fixed-head diff、必要 canonical 规则和验证输出；
- 检查 Spec：目标、输入输出、allowed/forbidden paths、依赖、最小证据是否全部满足；
- 检查 Standards：最小修改、现有风格、无无需求抽象/配置/扩展、无凭据泄露、无危险越界；
- fresh 重跑 Issue 要求的最小验证，确认 `git diff --check` 和工作树干净；
- 返回 `PASS` 或逐项可执行 finding，包含文件/位置、原因和期望结果。

Checker 不修代码、不扩大测试、不做安全/合规/覆盖率专项。出现 finding 时，Coordinator 把 finding
交给新的返修 Builder；修复后必须对新的 exact head 再启动新的 Checker。

### Reinforced Spec Checker 与 Evidence Checker

P/C、Bug reproduction、返修项和 frozen package 标记为 important 的 E 类使用两个不同的全新只读
subagent：

- Spec Checker 只核对 frozen contract、输入输出、root chain、禁止项和是否只修表面；
- Evidence Checker 只重跑父/子 head、negative controls、patch apply、allowlist、命令和 deterministic
  evidence；
- 两者不读取 Builder 长解释，也不读取对方结论；任一 finding 都使 fixed head 失败；
- 新 head 必须重新获得两个 fresh PASS。

首次实现不计入返修轮数。frozen Issue 可设置更低预算，但最多进行五轮 fresh repair Builder；每轮由
一个 fresh Builder 产出新 head，并由该 tier 的全部 fresh Checker 完成复验。Issue 状态和 TASK_LOCK
持续记录 `repair_round=used/budget`。已有 candidate head 后合同失效、风险升级或明显重复 root finding
可以提前停止。配置
预算耗尽或提前熔断时，写入终止接管标记：`zcode-repair-budget-exhausted`、
`zcode-contract-invalid-after-start`、`risk-escalated` 或 `repeated-root-finding`，停止修改，并在外部验收接口留下
原 Issue/PR/branch、exact head、实际历轮 finding 摘要、最后失败证据和未解决问题，供外部流程接管；
不得无限补丁。外部接管必须有 committed exact head。

## 并发准入

本执行端只在当前 Zcode 对话内创建 Coordinator、Builder、Checker 子 agent。`zcode-ready` 是唯一新任务
投放接口；没有运行中的执行端时 ready 任务停放，不影响 Codex。只有同时满足以下条件的任务才可进入
同一并发组：

- 都是 live `zcode-review` 原分支返修，或都已被 Coordinator 从 live `zcode-ready` 领取并写回 claimed；
- frozen base、task class、verification tier、contract、oracle、negative controls、root chain、
  drift keys、conflict keys、repair budget（1–5，未写时按 5）和 adoption note 均清楚；
- allowed paths 两两无交集，也不写共享生成物、索引、manifest、锁文件或 batch 状态文件；
- 不涉及同一 Function、合同、schema、migration、composition、provider/consumer 或真实依赖链；
- 每项都有独立 branch、worktree、Issue 和 PR 生命周期；
- 任一项失败、永久不返回或被关闭都不影响其他项或产品主线。

领取、提交和交付前 fresh 检查 active Codex Issue/PR 的 conflict keys/paths 与 main drift；一旦相交，停止
该 Zcode 任务并保全公开状态，绝不要求 Codex 等待或让路。

不满足任一条件就串行。ready 库存、历史任务数和并发不设人为固定数字上限；Coordinator 按 conflict
keys 尽量填满当前 runtime，但 claim/label/status 仍串行且必须始终能准确维护 ledger。不为追求数量
复用上下文、共享 worktree、跳过 Checker、同时运行多个 claim Coordinator 或拆出 busywork。

## GitHub 交接顺序

```text
zcode-ready
  -> Coordinator 领取任务并写回 claimed
  -> Task Builder 在独立 worktree 实现并提交
  -> Coordinator 开或更新原 draft PR，固定 PR base/head
  -> Coordinator 写回 label=zcode-review, state=check-pending, exact head
  -> 按 tier 启动 Standard Checker 或 Spec + Evidence Checkers
  -> finding: 原 Issue/PR/branch 上返修并重新完成该 tier 全部 Checker
  -> required PASS: 将原 PR 标为 ready，写 exact head/paths/verification/remains
  -> codex-review（外部验收接口；Zcode 停止修改）
```

这是跨对话可恢复的交接记录顺序，不是要求用脚本驱动的自动状态机。Coordinator 依据 live 状态逐项判断，
用简短说明更新 Issue、PR 和 label。

`zcode-review` 从原 Issue、原 PR、原 branch 进入返修，不创建替代任务或“修复版”分支。
启动时先读取最新状态行：`check-pending` 直接启动 Checker；只有 live finding 才启动返修 Builder；
`blocked` 且 blocker 未解除则记录并跳过。任何在 claim 后出现的 blocker 都必须从
`zcode-claimed` 转为 `zcode-review + state=blocked`，避免下一次运行丢失。

frozen package 字段缺失、base 漂移、任务过大或仍需产品判断时，Zcode 不得修改合同。只有既无
candidate commit/head、也无 dirty task residue 时，才保持
`zcode-review/state=blocked/blocked_by=frozen-package-invalid`，等待任务冻结方修订合同、更新 hash/base
后重新发布。这不消耗返修轮数。已有 committed candidate head 且合同失效影响该实现时，使用
`zcode-contract-invalid-after-start` 和完整接管包。不为此编写状态迁移脚本。
若存在未提交 task residue 且合同已经失效，保持
`zcode-review/state=blocked/blocked_by=zcode-residue-contract-invalid`，保全现场；不得提交该残留，也不得
在没有 committed exact head 时进入外部验收接口。

每次readiness后先查询live `zcode-claimed`：已有draft PR/exact head的转为`check-pending`；已有未解除
blocker的转为`blocked`；没有提交且没有可恢复 Builder 证据的转为
`zcode-review + state=blocked + blocked_by=orphaned-claim`。Coordinator 重新核验 frozen contract，并写
residue snapshot：exact branch/worktree、`git status`、dirty diff hash、独有 commits、candidate head/PR、
原 ownership、allowlist/contract 匹配结果。若残留属于同一任务、仍在 allowlist 内、合同有效且没有并发
owner，明确写回 ownership 转交后，由 fresh Builder 接管原 worktree，先保全并独立复核残留，再继续
任务；不得另建冲突 worktree。发现独有 task commit 时先更新 exact candidate head，再进入 check/repair。
若来源、完整性或 ownership 无法确认，保持
`zcode-review/state=blocked/blocked_by=zcode-residue-unverified`，记录 residue snapshot，保全现场；不得
删除、重置、丢弃残留，也不得在没有 committed exact head 时进入外部验收接口。恢复完再查询
`zcode-review`和`zcode-ready`。

## Builder brief 最小模板

```text
Role: Task Builder; one Issue only; exit after returning evidence.
Repo/Issue:
Task class / verification tier:
Original PR/branch (rework only):
Frozen source base:
Worktree/branch:
Allowed paths:
Forbidden paths:
Inputs/outputs/direct dependencies:
Contract source/hash:
Oracle / negative controls / root chain:
Drift keys / conflict keys / repair_round=used/budget / adoption note:
Expected changed paths / diff size / external verification / evidence format:
Required minimum verification:
Known findings (rework only):
Return only: changed paths, commands/results, commit, exact head, blocker/remains.
Do not change labels, open/merge PRs, inspect other tasks, or invent missing contracts.
```

## Checker brief 最小模板

```text
Role: Standard Task Checker OR Reinforced Spec Checker OR Reinforced Evidence Checker;
read-only; one fixed head only; exit after verdict.
Repo/Issue:
Task class / verification tier / assigned checker axis:
Frozen source base:
Fixed head:
Allowed/forbidden paths:
Contract hash / oracle / negative controls / root chain:
Required minimum verification:
Review only the assigned axis. Do not read another Checker's conclusion.
Return PASS or actionable findings with path/location, reason, expected result.
Do not edit, expand scope, or accept evidence from a different head.
```

## RUN_LOCK / TASK_LOCK 与弱模型逐项检查

每个新执行对话用几行文字记录 RUN_LOCK：repo、main/mailbox heads、协议版本、Issue #260、队列顺序和
环境是否可用。
每任务再记录 TASK_LOCK：Issue、class、Function ID、source base、contract hash、target、allowlist hash、
oracle、negative controls、root chain、drift/conflict keys、verification tier 和
`repair_round=used/budget`。Builder
在修改前、提交前、交付前自然复核，Checker 在验收前复核；任何不一致都说明 blocker，不用脚本打断。

Coordinator、Builder、Checker 每次行动前都用明确事实回答，不允许凭“应该”“看起来”继续：

- 当前角色是什么？唯一 Issue 是哪个？
- 当前依据的 exact base/head 是什么？
- 允许和禁止路径分别是什么？
- P 类是否只通过独立 PR target `main` 修改 frozen allowlist？是否正在直写 `main`、修改 `docs/**`、
  外部拥有或依赖自动化 branch，或其他任务 worktree？
- 任务是否明确非关键、可丢弃且规模足够小？不得推测任何外部工具是否运行或会如何消费。
- 是否出现未冻结合同、路径交集、真实依赖或相互等待？
- active Codex conflict keys/paths 或 main drift 是否已与本任务相交？相交时必须停放并让 Codex 继续。
- 验证命令来自 Issue 吗？结果来自当前 exact head 吗？
- 父 head 的 reproduction 是否真实失败？negative control 是否能杀死空输出、硬编码、setup 失败和表面修复？
- 是否通过吞错、放宽断言、匹配日志、删除检查或绕过 caller 让测试变绿？
- GitHub label、PR、head 和 `ZCODE_STATUS` 是否一致？

任一答案不明确：停止该任务，写 blocker，不猜测、不扩大权限、不转做别的任务。

## 运行结束条件与交接

runtime 不可用、队列无可执行项或剩余项都有明确 blocker 时，确认每项 live Issue/PR/`ZCODE_STATUS` 已写全
exact head、验证和 blocker 后结束；不另建批次总结。结束前重新查看 claimed/review/ready，避免遗漏即可。

队列为空时如实结束；不得自行扫描 catalog 找活、创建 Issue、解锁 Reserve 或制造 busywork。

配置返修预算耗尽、合同失效、风险升级、重复 root finding 或已有终止接管标记的任务不再留给
下一轮 Zcode 重试，且预算不得超过五轮。交接包至少包含原 Issue/PR/branch、exact head、实际
返修轮数、历轮 finding 摘要、最后失败命令/证据和未解决问题；写回外部验收接口后停止修改。

终止接管标记使用上文定义的封闭集合，且必须伴随完整接管包。`frozen-package-invalid`、
`orphaned-claim` 等可恢复 blocker 不在此集合；它们保持在 `zcode-review/state=blocked`，满足上述恢复条件
后才继续或由冻结方重新发布。

单项失败只阻塞该项。当前对话开始混淆任务时，先把已知状态和证据写回 GitHub，不再领取新任务；以后
可由新的 Zcode 对话从公开状态恢复。不要使用脚本强制中断或杀死正在工作的 agent。
