# 2026-08-16 Zcode 高并发低可靠模型最终使用方案

## 最终目标

把 Zcode 接近无限的用量和高并发转换为 **实际产品 Function、可复用候选和可复算证据**，同时控制
其中等推理模型容易犯错、漂移、返工、只修表面和修复不完整的问题。

用户要求同时成立：

1. Zcode 必须快速推进 XUI，而不是主要生产边缘索引；
2. Zcode 与 Codex 遵守同一产品、架构、红线、Spec 和完成标准；
3. Zcode 没有产品自治权，不能自行补合同、改架构或决定 ownership；
4. Zcode 与 Codex 解耦并发，Zcode 可以少量等待 Codex，Codex 永不等待 Zcode；
5. Supervisor 只有一种；新对话默认只管 Codex，用户明确授权本次管理 Zcode 后才管理其选题、终验和合入；
6. 每次 Codex/Zcode 交互都是新对话，使用稳定固定提示词和 GitHub durable state 交接；
7. Zcode 自身必须有防漂移机制，不能把所有质量责任推给终验 Codex。

本方案覆盖同日较早的 M/E/C-only、candidate-first 裁决。历史 PR #602/#603 仍是审计事实，但旧结论不再
是当前调度指令。

## 项目核心不变

Zcode 不拥有另一套简化产品：

- XUI 是 Controller 主动管理自治 Node；Node 不依赖 Controller 持续在线；
- P0 inbound 只做 VLESS 与 Hysteria2；
- Web 不直接构造 Xray JSON，Compiler 不执行 SSH；
- Traffic/Quota state 与 Draft/Revision 分离；
- 功能完整、快速交付和稳健优先；
- 只保留凭据、错误输入、危险目标和核心状态的最低功能安全边界；
- 禁止无需求抽象、配置、扩展、过度防御、低价值测试、安全/合规/覆盖率专项。

“任务简单”只表示语义已冻结、状态风险低、容易机械验收，不表示可以降低功能正确性。

## 简单组织方式

### Supervisor

Supervisor 没有“产品型/Zcode 型”之分。每个新 Supervisor 对话默认只管理 Codex；只有用户在启动
提示词中明确说本次管理 Zcode，才增加以下职责：

- fresh 读取 main、active product PR、Function catalogs、PM 状态和用户要求；
- harvest 任务线索并做 GREEN/AMBER/RED 分类；
- 冻结单任务 Issue、合同、路径、oracle、negative control、drift/conflict keys；
- 排除与 Codex 当前/下一主链的重叠和依赖；
- 对 `codex-review` fixed head 做 independent terminal review；
- 合格则合入 main/mailbox，不合格则在原 Issue/PR/branch 给具体 finding；
- 关闭、回收、更新状态和重新补充库存。

该授权只对当前对话有效，不自动继承到下一次新对话。管理 Zcode 时仍不进入 Zcode 执行角色；日常
Codex 对话未获授权时完全不管 live Zcode。

### Zcode 对话内部

Zcode 内部不设 Supervisor、PM 或正式 Reviewer，只设受控执行角色：

- `Run Coordinator`：唯一父角色，只管理 readiness、队列、锁、冲突矩阵、subagent、PR 和状态；
- `Task Builder`：每任务全新，只实现一个 frozen Issue；
- `Spec Checker`：每 head 全新，只核对合同、root chain、输入输出、错误和禁止扩张；
- `Evidence Checker`：另一个全新只读角色，只复验 parent/head、allowlist、commands、negative controls；
- `Standard Checker`：仅用于完全确定性的 M 或静态 E。

Coordinator 不是下放的 Supervisor：它不能选题、改变优先级、解释缺失语义、修改合同或合并 PR。

### 日常 Codex 对话

Supervisor 默认继续正常推进 Codex 主链，不读取或管理 live Zcode 队列，不承担 `codex-review`，也不
等待 Zcode。Zcode P 类合入 main 后，日常 Codex 只把新 main 当 canonical Git 事实；C/E/M 仅在相关时
按 accepted mailbox 做零等待查找。

## 非对称并发

```text
Codex product line  ───────────────────────────────► continuous
                           no wait / no gate
Zcode tasks         harvest -> build -> check -> codex-review -> terminal review
                                                        │
                                                        ├─ merge
                                                        └─ return finding
```

- Zcode 可以在 `codex-review` 等当前获授权 Supervisor，同时继续其他互斥任务；
- Codex 不因 Zcode 未开始、失败、返修或未验收而暂停；
- 若 Codex 先开始同一 Function、路径或合同，Codex 优先，Zcode 项关闭为 stale 或转成仍有价值的 E；
- Zcode 任务失败或永不返回时，产品主线和下一项 Codex 工作仍可继续。

这不是“完全没有依赖”，而是 **Zcode 可被丢弃，Codex 不被阻塞**。

## 工作组合

### GREEN / P — Product implementation

P 是主要额度出口，PR target 为 `main`。适合：

- 冻结类型和错误语义上的纯函数、parser、formatter、normalizer、renderer；
- 不改 schema 的普通 Get/List、薄 repository adapter、重复 handler；
- DTO 与交互完全冻结的独立 UI 展示组件、mock-only 页面、只读面板；
- read-only CLI、preview、help/version、静态 export/link；
- 有准确 reproduction 与 expected behavior 的局部 Bug；
- 同一稳定模式下路径互斥、可逐 Function 独立验收的大量机械实现。

P 类仍需一个 Function ID 或有理由的不可分离最小组、完整调用/数据闭环、最小必要测试和同一项目红线。
Zcode 不更新 canonical docs、catalog progress 或 PM 状态；获授权 Supervisor 在合入和收口时完成。

### AMBER / C — Candidate package

合同完整但直接产品合入仍有集成不确定性时，生成 candidate patch、manifest 和 evidence 到 accepted
mailbox。它不计产品完成，后续相关产品任务可重新验收采用，不能自动复制。

### AMBER / E — Evidence and reproduction

生成 parent/head reproduction、fixture、Xray config-test、CLI dry-run、静态输出、negative controls 和
可复算证据。它必须基于 frozen expected behavior，不能由 Zcode 发明 oracle。

### AMBER / M — Mechanical sidecar

只保留有新输入或新消费价值的 provenance、导航和机械转换。当前索引已接近饱和，不再用同义 browser、
aggregate、refresh 或低价值测试填充额度。

### RED — 永不投放

- schema、migration 编号/注册、composition root、共享 contract；
- ownership/架构裁决、跨 PM 协调、当前或下一主链 provider/consumer 前置；
- 需要新增/扩张类型或猜错误语义才能实现的任务；
- secrets、危险删除/恢复、事务一致性、并发、生命周期、polling、Slot apply；
- traffic/quota enforcement 或其他高状态风险行为；
- 空抽象、治理、安全/合规、覆盖率、fuzz、形式 gate、无价值 mock/asset/test 矩阵。

## 任务工厂：大量但不放权

获授权 Supervisor 每轮按以下顺序产生库存：

1. fresh fetch `main` 和 active product PR；
2. 从未完成 Function、accepted provider、冻结 DTO/类型和准确 Bug 收集线索；
3. 先剔除 critical path、active Codex overlap、共享文件、共享生成物、合同依赖和 RED；
4. 对剩余项验证是否能在实现前写出 oracle、negative control、root chain 和 stop condition；
5. 拆成一个 Function ID 或不可分离最小组，写一 Issue/branch/worktree/PR；
6. 按 conflict keys 分片，一次发布全部合格项，不设置 8、15 或其他人为数量上限；
7. main 前进后只重算被 drift keys 命中的任务，其他独立任务继续。

这样把 Zcode 的优势用在“很多小而确定的真实任务”，而不是把一个大而模糊的任务交给它自由发挥。

## 单任务冻结包

每项在 `zcode-ready` 前必须写明：

- `task_class=P|C|E|M`、Function ID、用户价值；
- exact `source_base`、branch、PR target；
- contract source/hash、输入、输出、错误、直接依赖；
- 最短 `root_chain`；
- allowed/forbidden paths 和 allowlist hash；
- oracle、focused verification、至少一个 negative control；
- drift keys、conflict keys；
- verification tier、repair budget、stop condition；
- non-critical-path/can-discard 证明和 remains/adoption note。

缺任何字段、commit 不存在、合同漂移、需要猜测或 oracle 只能由实现者解释时，不得 claim。

## Zcode 自防漂移

### 1. RUN_LOCK

每次新对话重新固定角色、环境、main/mailbox heads、协议 commit、Issue #260 和队列顺序。历史聊天或
历史 receipt 不能证明本次 readiness。

### 2. TASK_LOCK

每个 Builder 启动前固定 Issue、class、Function ID、source base、contract hash、branch/target、allowlist
hash、oracle、negative controls、drift/conflict keys 和 verification tier。Builder、Checker、commit 前和
PR 前都重算；不一致立即 blocker。

### 3. 最小上下文

- Coordinator 只持有 ledger 和短证据，不吞入所有 diff/log；
- Builder 只读一个 Issue、明确链接的 canonical 片段和相关代码；
- Checker 只读 task lock、fixed head 和必要源码，不读 Builder 长解释；
- 每个 subagent 只处理一项后退出，返修也用 fresh Builder。

### 4. 三阶段自检

Builder 在 edit 前、commit 前、return 前复核角色、合同、路径、root chain、oracle、negative controls 和
forbidden paths。任何语义不确定都停止，不用更多代码掩盖。

### 5. 反表面修复

P/C、Bug 与返修必须证明：

- parent head reproduction 真实失败；
- child head 通过；
- 从真实入口到输出/副作用与错误传播闭环；
- negative control 能杀死空输出、硬编码或绕 caller 的错误实现；
- 没有吞错、放宽/删除断言、匹配无关日志、只改报错文字或只修当前 fixture。

### 6. 返修熔断

首次实现后默认最多两轮 fresh repair。同一 root finding 连续出现两次即
`repeated-root-finding`；两轮仍失败即 `repair-budget-exhausted`。只阻塞该 Issue，继续其他任务。

## 并发规则

库存和并发不设人为数字上限，但并发必须满足：

1. allowlist、共享生成物、合同、依赖、branch/worktree/PR 生命周期无交集；
2. 每项独立 Issue、branch、worktree、Builder 和 Checker；
3. claim、label、status、最终转移串行写；
4. 单一 Run Coordinator 能准确维护 ledger。

Coordinator 一旦混淆 Issue/head/checker receipt，必须停止新 claim、持久化全部状态并结束；下一个全新
Zcode 对话用同一固定 prompt 恢复。不得通过多个 claim Coordinator、共享 worktree 或复用 subagent
追求表面并发。

## 验收与合入

- P/C、Bug、返修和重要 E 使用 reinforced：fresh Builder + fresh Spec Checker + fresh Evidence Checker；
- M 和完全静态 E 可用 Standard Checker；
- Checker PASS 只允许转 `codex-review`，不代表产品完成；
- 获授权 Supervisor 对 exact fixed head 重新核对 Standards、Spec、Function contract、allowlist、
  root chain、fresh commands 和与 active Codex 的 overlap；
- 合格 P 合入 main，合格 C/E/M 合入 accepted mailbox；具体 finding 原路退回；
- Zcode 永不合并自己的 PR。

## 最终怎样帮助项目

| 产物 | 进入哪里 | 对项目的实际作用 | 是否自动使用 |
|---|---|---|---|
| P | `main` | 直接完成真实 Function/局部 Bug | 合入后产品 Codex fresh fetch 自然使用 |
| C | accepted mailbox | 减少后续编码和调查 | 否，相关任务重新验收后采用 |
| E | accepted mailbox | 缩短诊断、复现和终验 | 否，按需零等待读取 |
| M | accepted mailbox | 减少导航、provenance、机械检索 | 否，按需零等待读取 |

用户不需要逐任务提醒 Codex“使用 Zcode”。需要运行 Zcode 时，只需在新的 Supervisor 对话明确授权
“本次管理 Zcode”，再启动新的 Zcode 对话并发送固定提示词。已经合入 main 的 P 自动成为代码事实；
未合入 main 的任何材料都不会自动改变产品 runtime。

## 衡量效果

分别记录：

- P 类 merged Function 数、terminal reject/repair 数、合入后回归数；
- C 实际采用/部分采用/漂移丢弃数；
- E 为诊断和终验节省的重复工作；
- M 的真实消费者与新输入；
- repeated-root-finding、repair-budget-exhausted 和 drift discard。

禁止再把 sidecar Task 与产品 Function 简单相加冒充产品完成度。核心指标是 **合格 P 合入 main 且未给
Codex 制造返工**。

## 最终裁决

采用 `P 主力 + C/E/M 补充 + RED 禁止` 的非对称并行模型。Zcode 不拥有 Supervisor/PM/产品决策权；
当前获用户授权管理 Zcode 的 Supervisor 冻结、终验和合入。Codex 永不等待，Zcode 可少量等待但继续
其他独立任务。
通过任务工厂、锁、fresh 角色、双 Checker、negative controls 和返修熔断，把近乎无限额度转成大量
简单、真实、可验收、可丢弃的工作，而不是转成无限自治或无限返工。
