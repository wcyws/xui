# 2026-08-16 Zcode 高并发协作方案审计与最终纠偏

> **HISTORICAL — SUPERSEDED — DO NOT EXECUTE.** 本报告保留当时审计原文，其中“最终方案”、用户当轮
> 触发和 Supervisor 选题/冻结均已失效。当前只认
> [`USER_REQUIREMENTS.md`](../user/USER_REQUIREMENTS.md) 与
> [`ZCODE_COLLABORATION.md`](ZCODE_COLLABORATION.md)。

## 结论

最终方案是：**Supervisor 一种角色 + 公开接口解耦 + 一个新 Zcode 对话内多子 agent + P 类真实产品任务为主 +
Supervisor 派遣正式 Codex Role 完成外部验收、返修与集成**。

Codex 与 Zcode 是互相不可见的独立工具，不是同一 agent 树，也不共享对话、记忆、用户指令或运行状态。
双方只通过 Git、GitHub、协议、frozen Issue 和机器状态字段逐步发现工作。任何流程描述都必须从这个
事实出发。

## 用户历来对 Zcode 的核心要求

按时间演变和覆盖关系，稳定要求可归纳为：

1. 充分利用 Zcode 接近无限的额度和高并发，快速推进真实 XUI 项目，而不是主要生产边缘索引或虚假
   工作量。
2. 主要投放大量简单、真实、低风险、容易机械验收的 P 类产品任务；C/E/M 只是补充。
3. Zcode 与 Codex 遵守同一产品、架构、Spec、红线和完成标准；“简单”不是降低质量。
4. Zcode 没有产品自治权，不自行选题、补语义、改合同、扩架构、改变 ownership 或合并。
5. Supervisor 负责选题、冻结、排除 Codex 冲突、派遣正式 Role、核对高层状态和 Git 生命周期。普通
   单 PM 任务由 owning/integrating PM 验收、返修和合并；只有跨 PM、架构、ownership、阶段收敛或确需
   独立全局判断时才派 fresh Reviewer。Zcode Coordinator 只管理 Zcode 自身执行。
6. Codex 永不等待 Zcode。Zcode 任务必须可丢弃；即使未启动、失败或永不返回，Codex 主线仍继续。
7. 禁止 schema/migration/composition/shared contract、跨 PM 裁决、当前或下一主链前置、密钥、危险
   删除恢复、事务、并发、生命周期、polling、Slot、traffic enforcement 和需要猜测语义的任务。
8. 用户不逐任务搬运 prompt；每次只需新建一个 Zcode 对话并粘贴同一固定提示词。
9. Zcode 本体在当前对话担任 Run Coordinator，并自行创建 Builder/Checker 子 agent；用户不为内部
   角色逐个新建对话。
10. 每个任务和检查轴使用 fresh 子 agent；以 RUN_LOCK、TASK_LOCK、最小上下文、三阶段自检、
    negative control、父/子 head 证据和最多五轮返修熔断防止漂移、表面修复与无限返工；配置预算
    耗尽或提前风险熔断后退出 Zcode 通道并转交 Codex 正式 Role 链。
11. 库存和并发没有人为数字上限，但路径、合同、conflict keys、branch/worktree/PR 生命周期必须隔离；
    队列为空时如实结束，不制造 busywork。
12. Zcode 最终结果只进入外部验收接口；Supervisor 负责派遣正式 Codex Role，通常由 owning/integrating
    PM 验收、必要返修和合并，需要全局判断时才另派 Reviewer。Supervisor 不亲自替代这些 Role；Zcode
    永远是辅助执行角色。

## 历史语境中哪些内容仍有效

早期记录曾出现“当前会话只负责 Zcode”“Zcode-only Supervisor”“产品 Supervisor 不碰 live Zcode”等
临时双线隔离。这些记录说明当时具体会话的范围，仍可作为审计历史，但不能再定义 Supervisor 类型。

同样，早期用户曾要求固定启动方式和强隔离，以避免新会话误接 live 队列。其持久价值是“职责不能从
历史自动继承”和“Zcode 固定提示词必须自定位”；不应被解释为用户必须在 Supervisor 启动提示词输入
授权口令。

最新覆盖性纠正是：Supervisor 只有一种；新对话默认管 Codex，但用户只要在当前对话自然提出安排、
检查、继续、验收或收口 Zcode，Supervisor 就承担本轮 Zcode 接口管理职责。历史看到 Zcode 本身不触发，
职责也不自动继承到下一对话。

## 旧方案具体错在哪里

### 1. 把职责触发误写成启动口令

旧文档要求“必须在新 Supervisor 启动提示词明确授权本次管理 Zcode”，并给用户规定固定句式。这把
会话范围控制错误实现成口令协议，增加用户记忆和维护成本，也违背“当前自然语言需求即职责范围”。

修正：默认只管 Codex；用户当轮自然提到安排、检查、继续、验收或收口 Zcode 即触发本轮职责，不限
启动提示词和句式。仅从历史文档看到 Zcode 不触发。

### 2. 固定 Zcode prompt 泄露另一个对话的隐藏事实

旧 prompt 写“用户已在另一个 Supervisor 对话授权”。Zcode 无法看到或验证该对话，这会诱导它把隐藏
上下文当事实，并把两个独立工具误画成同一控制树。

修正：固定 prompt 从 Zcode 自身可见事实和执行边界出发，但由用户使用第二人称“你”向 Zcode 下达，
不能让用户用“我”冒充 Zcode。提示词不假设外部工具、对话、角色、授权、记忆或运行状态存在；只读取
公开协议、live labels、Issue #260 和 frozen Issue。

### 3. 把公开状态写成直接通知或等待

“Zcode 等 Supervisor”“通知 Codex”“Codex 等返回”等措辞暗示双方在线握手或共享运行状态。实际上
双方只能把 fixed head 停放在 GitHub 状态中，由以后某次独立运行发现。

修正：`codex-review` 解释为外部验收接口。Zcode 在这里停止修改，不需要知道谁验收；Supervisor 以后
从 live GitHub 状态发现。Codex 主线从不等待。

### 4. 残留双 Supervisor 类型

历史“产品 Supervisor”“Zcode-only Supervisor”“Zcode Supervisor 独占”等临时边界被抄入现行规则，
造成同一正式角色被分型。

修正：Supervisor 只有一种。不同对话的具体范围由用户当轮需求决定，不产生新角色类型。

### 5. Zcode 内部角色落地方式不够明确

旧文档虽然提到 subagent，却同时使用“父会话”“父对话”“父角色”，容易让用户误以为新 Zcode 对话
上方还存在另一个对话或需要手工创建 Coordinator、Builder、Checker 多个对话。

修正：用户新建一个 Zcode 对话并粘贴固定 prompt；Zcode 在本对话中统筹任务。每任务 fresh Task
Builder；reinforced head 使用两个互相独立的只读 Checker；确定性 M/静态 E 才使用 Standard Checker。
完成即退出，不复用。

### 6. “简化”一度滑向取消管理

如果只强调“不复杂化”，可能误删 Supervisor 的选题、冻结、冲突排除、正式 Role 派遣和生命周期
协调，结果是把产品自治权交给 Zcode，反而增加 Codex 后续纠错成本。

修正：简化的是用户操作和隐藏耦合，不是质量管理。Coordinator 只管执行，不能选题、改合同、做架构
裁决或合并；Supervisor 负责派遣并协调正式 Codex Role，不亲自替代 Reviewer、PM 或 Worker。

### 7. 历史 sidecar 重心偏离用户初衷

早期大量 M 类索引帮助建立了 mailbox 和验证经验，但继续把额度投入同义索引、browser/refresh 或低
价值矩阵会快速边际递减，无法有效推进产品。

修正：P 类真实产品任务成为主要吞吐；C/E/M 只在确有价值时补充。禁止为并发制造 busywork。

### 8. 可复制提示词把说话主体写反

旧版以“我是 Zcode Delivery Runner”开头。实际粘贴者是用户，“我”会指向用户，不是接收指令的
Zcode，违背自然对话逻辑。

修正：提示词统一使用“你是……”“请在当前对话内创建子 agent”。“Zcode 执行视角”只表示规则依赖
Zcode 可见事实，不表示用户要以 Zcode 第一人称说话。

### 9. 无效 frozen package 没有稳定退路

旧版只写“字段缺失时 blocker”，没有明确状态迁移和谁有权修合同，可能导致 Zcode 反复领取坏任务，
甚至误改冻结合同。

修正：Zcode 不得修改 frozen package；发现缺项时用自然语言说明具体 blocker，记录
`frozen-package-invalid`，保持在 `zcode-review/state=blocked`；仅在没有 candidate head 时由任务冻结方
修订合同、更新 hash/base 后重新发布，Coordinator 重新核验且确认无残留 head/PR/冲突后才恢复。已有
candidate head 且合同失效影响该实现时必须终止接管。可恢复 blocker 不消耗返修轮数。不要求为此建立
自动状态迁移脚本。

### 10. 重复规则增加维护成本

相同状态机曾完整复制到 canonical 协议、固定 prompt、镜像章程、route、reminder、status 和 Issue，
一次概念纠正需要多点修改，容易再次漂移。

修正：canonical 协议只保留跨工具边界、职责、合同字段和固定 prompt；镜像 `WORKING_RULES` 是唯一详细
执行手册；Issue #260 只保留入口与 live 状态；route/reminder/status 只保留职责触发和当前事实。
中断 dirty residue 同样遵守这一分层：fixed prompt 和 Issue 只要求保全现场、写 blocker、按
`WORKING_RULES` 处理；只有 committed exact head 才能进入外部验收接口。

### 11. 防歧义纠偏变成了启动废话和硬控制

上一版固定 prompt 反复解释“不存在另一个父对话/上级角色”，又把 readiness 字段、逐标签原子迁移和
完整状态行塞进启动指令。它没有更好地告诉 Zcode 做什么，反而把自然任务 brief 变成治理仪式。

修正：启动 prompt 只说明项目入口、队列顺序、子 agent 分工、任务边界、检查与交付。详细状态恢复留在
`WORKING_RULES`；`RUN_LOCK/TASK_LOCK` 是短文字检查单；GitHub label 是异步交接记录。禁止为治理另写
watchdog、自动杀进程、自动打断 agent、常驻轮询器或机械控制脚本。

## 修正后的简单架构

### 控制面

Supervisor 从 canonical 产品事实中 harvest 候选，冻结 Issue，排除 active Codex 冲突，并为最终
`codex-review` 选择 owning/integrating PM；跨 PM、架构、ownership、阶段收敛或确需独立全局判断时才
另派 fresh Reviewer。Supervisor 监督状态和生命周期，不亲自验收、返修或合并。

### 执行面

用户新建一个 Zcode 对话并粘贴固定 prompt。Zcode 在本对话中统筹公开队列并创建 fresh
Builder/Checker 子 agent，维护任务隔离、PR 与状态，但不做产品裁决或合并。

### 交接面

唯一交接面是 Git/GitHub 和机器状态：

```text
frozen Issue -> zcode-ready -> zcode-claimed -> zcode-review -> codex-review
                                                               external acceptance
```

没有直接消息、共享上下文或在线等待。`codex-review` 名称保留兼容既有 label，但语义是“外部验收接口”。

## 为什么这个架构适合 Zcode 特性

- 近乎无限额度用于大量独立小任务和重复验证，不用于放大自治权；
- 高并发通过 conflict keys、路径、合同和 Git 生命周期分片，而不是共享 worktree 或堆叠 branch；
- 低可靠性通过 fresh Builder、独立 Checker、negative control、父/子 head、最小上下文和熔断控制；
- 结果若错误，只阻塞单个 Issue；不会卡住 Codex 主线，也不会污染其他任务上下文；
- Supervisor 只接收 fixed head 和短证据包，避免 Zcode 长解释把 Codex 拉入高成本阅读和纠偏。

## 用户日常操作

1. 平时直接使用 Codex Supervisor，不需要提 Zcode。
2. 要准备、检查、继续、验收或收口 Zcode 时，直接对当前 Supervisor 自然说明需求；无需授权口令。
3. Supervisor 完成任务冻结和冲突排除后，只创建一个新的 Zcode 对话，粘贴
   [`ZCODE_COLLABORATION.md`](ZCODE_COLLABORATION.md) 末尾固定提示词。
4. Zcode 本轮停止领取任务后，不必复制其对话；回到当前 Supervisor 自然要求检查/继续即可。若原
   Supervisor 已结束，在新的 Supervisor 对话自然提出同样需求即可，由 live Git/GitHub 恢复。
5. 队列为空时不需要做任何事；Supervisor 不造任务，Zcode 如实结束。

## 任务选择与防止反效果

为了避免“Zcode 做错反而让 Codex 花更多时间阅读/矫正”，候选必须同时满足：

- 单 Function 或有理由的不可分离最小组；
- 合同、输入输出、错误、oracle、root chain 和 negative control 都已冻结；
- allowlist 小、路径独占、没有 shared generated state；
- focused verification 能机械判定，不依赖长篇解释；
- 失败可直接丢弃，不影响下一条 Codex 主线；
- expected review cost 明显低于 Codex 从零实现成本。
- frozen Issue 说明 changed paths、预计 diff、终验命令和短证据格式；任务必须小到 Codex 终验成本
  明显低于从零实现，不把大而难读的 PR 推给 Codex。

若预计终验需要重新做产品设计、追踪跨 PM 语义、阅读大面积 diff 或修复复杂状态行为，该项直接保持
RED，由正式 Codex Role 链处理。

## 验证层级

- P/C、Bug、返修、重要 E：reinforced，必须 fresh Spec Checker + fresh Evidence Checker；
- 确定性 M / 静态 E：standard，可由一个 fresh Standard Checker完成；
- 任一 finding 使 fixed head 失败；修复必须 fresh Builder，新 head重新完成全部对应检查；
- frozen Issue 可设置更低预算，但 Zcode 最多五轮修复；每轮是 fresh Builder 新 head + 对应 fresh Checker
  复验，`repair_round=used/budget` 跨对话持久记录。合同失效、风险升级或明显重复 root finding 可提前
  熔断；配置预算耗尽即留下接管包并转 Codex Role。终止接管集合只在 canonical 协议与镜像执行手册
  定义；本策略和其他路由文档引用该定义，避免重复维护。`frozen-package-invalid`、`orphaned-claim` 等
  恢复状态不在此集合。

## Git 与并发规则

- 一任务一 Issue、一 branch、一 worktree、一 PR；
- 不堆叠任务 branch，不共享 worktree，不复用子 agent；
- 只有 conflict keys、路径、合同、依赖和生命周期全隔离时才并发；
- claim/label/status/ledger写入串行，由一个 Coordinator维护；
- P target `main`，C/E/M target frozen mailbox；Zcode 永不合并；
- integrating PM 接受/关闭后，Supervisor 核对远端 branch 与 worktree 生命周期已收口；脏 worktree不强删。

## Live 交叉验证（2026-08-16）

本轮已 fresh fetch 并查询 `wcyws/xui`：

- `main == origin/main == ad5839a1186c052b67786af7cfc79293455d7860`
- `origin/zcode/docs-mirror == 4cf23599bfcee3109634f752dca9a6c4e20131bf`
- `zcode-claimed=0`
- `zcode-review=0`
- `zcode-ready=0`
- `codex-review=0`
- `zcode-reserve=5`

GitHub 已启用 merged branch auto-delete。当前 `codex-review` label 仍存在；本轮将其文档语义统一为外部
验收接口。上述队列只是本轮快照，后续必须重新查询。

## 最终裁决

采用 `P 主力 + C/E/M 补充 + RED 禁区`。Supervisor 一种角色，根据用户当前自然语言需求决定本轮是否
管理 Zcode 接口；不需要启动口令，也不从历史自动继承。Zcode 是独立辅助工具，只通过公开接口发现
任务，在用户新建的 Zcode 对话内用 Coordinator/Builder/Checker 子 agent执行。治理以自然语言 brief、
检查清单和证据为主，不建设脚本式硬控制。Codex 永不等待；
Zcode 永不合并；
只有 Supervisor 派遣的正式 Codex Role 完成验收与合入后，P 类才能计为产品完成。
