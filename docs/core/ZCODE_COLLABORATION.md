# Codex 与 Zcode 异步协作接口

本文件只定义 Codex 如何把任务放到公开接口，以及如何接回结果。Zcode 内部怎样安排 Coordinator、Builder、
Checker、返修和运行锁，只由 `zcode/docs-mirror:zcode_docs/WORKING_RULES.md` 定义，不在这里复制。

项目入口仍是 [`docs/README.md`](../README.md)。产品、架构、Function 和完成标准与普通 Codex 工作完全相同；
Zcode 没有产品决策权，也不能降低质量标准。

## 按职责读取

- Supervisor：能力目标规划/收口或相关状态变化时读自己的职责、“工具边界”“公开状态”“返回与验收”；核发布是否合理时再读准入条件。不要默认加载 Frozen Issue 字段和外部启动提示。
- PM：正常工作读自己的职责、准入条件及公开状态；准备发布或验收时再读Frozen合同/返回规则，发布前必须完整满足合同。
- Reviewer：仅本次判断涉及协作ownership或排重时读相关部分。Worker不读取、管理或等待本接口。
- 用户需要启动外部执行端时才给文末原样提示；本协议不证明外部已运行。

## 一句话流程

PM 把已经写清楚、与主线隔离的任务放到 `zcode-ready`，然后立即继续 Codex 主线；Zcode 有空时自行领取，
完成后停在 `codex-review`；Supervisor 在正常调度时发现返回项，再让对应 PM 异步验收。Codex 从不等待
Zcode，发生冲突时 Zcode 让路。

Zcode 外部 Builder/Checker 不计入 Codex 正式 Session 总数，也不占 PM 的 Active Worker 槽；同一任务仍禁止重复派 Codex Worker。

## 工具边界

Codex 与 Zcode 看不到对方的对话、记忆、子 agent 或运行状态，也不能直接唤醒、暂停或通知对方。双方只
通过 Git、GitHub Issue/PR/label、frozen Issue 和 `ZCODE_STATUS` 协作。

“自动/异步”只表示：不逐任务向用户申请、不要求用户搬运 Issue、不等待另一工具；不表示两个工具能直接
互相调用。Zcode 没有运行时，任务只停在公开队列，Codex 继续工作。

## Codex 侧职责

### Supervisor

- 在能力目标规划和交付包收口时，核对 PM 是否遗漏可独立交付的真实产品结果，以及保留或委派的价值、
  依赖和成本理由；不只复述回执，也不为填队列另开选题工作。
- 在上述自然节点、相关依赖或公开状态变化、发现返回项时 fresh 查询公开 label/status。已查事实可在同轮
  复用；没有变化不逐 Function/提交重复查询、追补 `none` 或复查全部 Reserve。
- 向用户报告新增发布、返回和影响计划的变化；没有合格项时说明实际原因即可，不设固定回执考核。
- 返回项只交给 owning/integrating PM 验收；Supervisor 不做 fixed-head 终验、技术返修、实现或合并。
- 队列为空就接受为空，不制造任务；与 Codex 主线冲突时让 Zcode 停放或终止。

### Owning/integrating PM

- 在正常领域规划中，复用已有方案和代码事实识别已冻结、可独立验收的真实产品交付包；候选不限于当前
  单个 Function 或旧 Reserve。合格且划算就发布，不要求每轮找到任务，也不另做专项扫描或高成本合同工程。
- 负责 frozen Issue、branch/PR、返回验收、必要返修或终止接管，以及本领域文档收口。
- 已有 Reserve 不是待 Supervisor 解锁的队列。触发条件在正常领域工作中自然出现时，owning/integrating
  PM 才 fresh 复核价值、主线依赖、路径和合同：合格就补成完整 frozen Issue 并发布，不合格则继续保留，
  已无价值则关闭。Zcode 不得直接领取 Reserve。
- 规划、相关依赖变化、返回或收口时复核受影响的任务和 Reserve；向 Supervisor 简述发布结果、阻塞或
  取舍变化，不逐小函数重复空回执。发布后立即继续独立的 Codex 工作，同一任务不再创建 Codex Worker。
- Zcode 返回不要求原 PM 常驻。只有 PM 槽位可用且不打断主线时，Supervisor 才沿原未完成目标恢复 PM，或在原目标已accepted时创建同领域新PM验收；不重开已验收Role。
- 验收通过不创建 Worker；确需 Codex 技术返修时才按普通规则创建 Worker。

Reviewer 只在真实的跨 PM、架构、ownership 或交付包排重问题中检查 Zcode ownership；普通 Worker
不读取、管理或等待 Zcode，发现候选只告诉 PM。

## 什么任务可以投递

必须同时满足：

- 产品合同、输入输出、错误和直接依赖已经冻结，不需要新的产品裁决；
- 不是 Codex 下一步必须等待的依赖；
- allowed paths、branch、worktree、依赖和 conflict keys 与活动工作隔离；
- 状态风险低、容易机械验收、具有真实用户价值；
- PM 准备和后续验收明显比 Codex 直接实现便宜；额外冻结通常能在 10–15 分钟内完成。

适合的例子：已冻结语义的纯函数、parser/formatter、普通 Get/List、薄 adapter/handler、稳定 DTO 上的独立
UI 展示、read-only CLI、准确局部 Bug。

交付包可以包含完成同一可验收结果所需的多个 Function；小步提交不等于逐函数新建 Issue/角色。每包保持
独立 Issue、branch、worktree 和 PR，不把无关修改拼包。真实产品 `P` 是主要用途，Reserve 不是候选全集。

“非关键”指结果不是 Codex 当前推进步骤必须等待的输入；“可丢弃”指该次外部实现未返回、验收失败或
不被采用时，当前工作仍可独立推进，不表示功能无用或只能制作旁路材料。例如，稳定 DTO 上可独立验收的
只读页面可以投递；当前下一步必需的新 provider 不可以。若外部结果后来成为必需输入，PM 在自然规划点
重新决定顺序或按既有保全规则收回任务，不等待、不重复派发，也不为等待它制造其他工作。

以下任务不得投递：

- schema、migration 编号/注册、composition root、shared contract；
- 跨 PM ownership/架构裁决或 Codex 下一步必须等待的 provider；
- 密钥、危险删除/恢复、事务一致性、并发、生命周期、polling、节点配置 Apply、traffic/quota enforcement；
- 需要猜产品语义、扩类型、发明默认值或先做专项实验的任务；
- 覆盖率、fuzz、安全/合规专项、重复索引、低价值 mock/test 矩阵或其他 busywork。

准备成本接近直接实现成本时，PM 不投递，直接留在 Codex 主线完成。

## Frozen Issue 最小合同

每个 `zcode-ready` Issue 必须写清：

- 可验收结果及涉及的 Function ID、用户价值、exact source base、branch 和 PR target；
- task class、verification tier、adoption note 和 `repair_round=used/budget`（budget 1–5）；
- contract source/hash、输入、输出、错误、直接依赖和最短 root chain；
- allowed/forbidden paths、allowlist hash、conflict/drift keys；
- 可判定正确结果的 oracle、核心验证、至少一个能识别空实现/硬编码/表面修复的 negative control；
- changed paths、预计规模、验收证据格式和停止条件。

公开取值和选择规则：

- task class：`P` 是目标为 `main` 的产品实现；`C` 是不直接合入 `main`、等待 Codex 决定是否采用的候选
  patch/evidence，Frozen Issue 必须写明 exact branch/PR target 和 adoption note；`E` 是 reproduction/
  fixture/negative control 等证据；`M` 是有新增消费价值的机械转换或索引。
- verification tier：只有完全确定性的 `M` 或静态 `E` 可用 `standard`；`P`、`C`、Bug/返修和重要 `E`
  必须用 `reinforced`。具体 Checker、锁和恢复步骤只认 mirror 执行手册。
- repair budget 为 1–5，首次实现不计返修轮；每个新 head 必须重新完成对应 tier 的 fresh Checker。

缺字段、合同漂移、任务过大或仍需产品判断时，不得实现；退回 PM 修订或留给 Codex。Zcode 不修改 frozen
合同。

## 公开状态

```text
zcode-ready -> zcode-claimed -> zcode-review -> codex-review -> done
```

- `zcode-ready`：PM 已发布完整 frozen Issue。
- `zcode-claimed`：Zcode 已领取。
- `zcode-review`：Zcode 内部检查、返修或可恢复 blocker。
- `codex-review`：fixed head 已停止修改，等待 Codex 侧 PM 验收；也可携带完整终止接管包。
- `done`：PM 验收并完成合并/关闭和生命周期收口。

```text
ZCODE_STATUS state=<state> class=<P|C|E|M> verify=<standard|reinforced> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> contract=<sha256-or-none> repair_round=<used>/<budget> blocked_by=<stable-id-or-none>
```

动态数量、队列顺序和执行状态不写进本协议、requirements 或 reminder；当前任务状态归 tracking，历史报告只记录带时间和来源的当时事实。
规划决策、领取、验收或相关状态变化时 fresh 查询 GitHub labels 和状态行；没有相关变化时复用本轮已核结果，不逐函数重复查询。

## 返回与验收

- Zcode 进入 `codex-review` 后不再修改 fixed head，也不自行合并。
- 终止接管标记只有 `zcode-repair-budget-exhausted`、`zcode-contract-invalid-after-start`、
  `risk-escalated`、`repeated-root-finding` 四种。终止接管包必须包含原 Issue/PR/branch、committed exact
  head、历轮 finding 摘要、最后失败证据和未解决问题；没有 committed head 不得进入 `codex-review`。
- 只有 finding 仍在 frozen contract 内、风险未升级、没有重复 root finding/终止标记且返修预算未耗尽时，
  原 Issue 才能退回 `zcode-review` 继续返修；否则由 Codex 接管，不得再次退回 Zcode。
- PM 最小独立验收 exact head、合同/路径、关键调用链和核心 fresh 命令；没有具体疑点时不重复整套内部
  Checker。
- 与最新 main 冲突、合同已变或回收成本不再划算时，Codex 主线优先；PM 可以停放、关闭或终止接管。
- 合并或关闭后按 [`GITHUB.md`](GITHUB.md) 收口 Issue、PR、branch 和 worktree；脏 worktree 不强删。

## 启动独立 Zcode 执行端

Codex 无法创建或唤醒 Zcode。需要运行执行端时，用户只需在新的 Zcode 对话粘贴一次：

```text
执行 wcyws/xui 已经冻结并交给 Zcode 的任务。先读取 main:docs/core/ZCODE_COLLABORATION.md、
zcode/docs-mirror:zcode_docs/WORKING_RULES.md、GitHub Issue #260、live labels 和具体 frozen Issue。
按公开队列恢复和领取，持续写回 Issue/PR、label 与 ZCODE_STATUS。active Codex 冲突时停放并让路；
队列为空或只能等待外部验收时结束。不自行找活、改合同、合并或等待 Codex。
```
