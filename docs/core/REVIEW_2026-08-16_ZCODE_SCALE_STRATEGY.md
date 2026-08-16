# 2026-08-16 Zcode 高并发低可靠模型最终使用方案

## 目的与当前事实

本方案只解决一个问题：怎样把 Zcode 接近无限的用量和高并发转成对 XUI 真正有用的产出，同时把
中等推理模型常见的语义漂移、只修表面、重复犯错、返修不完整和并发冲突限制在可丢弃的 sidecar
边界内。

制定本方案时的 live 事实：

- `main == origin/main == 0d988e615528ef0d170a1899b7f8571f967a1a3e`，主 worktree clean；
- accepted mailbox 为 `d017ba389e77afcd034d092b87fac38c628c80c5`；
- `zcode-claimed/zcode-review/zcode-ready/codex-review = 0/0/0/0`；
- 5 个 Reserve #287/#288/#289/#291/#292 仍未解锁；
- 125 个已准入 sidecar Task 已全部完成，继续机械细分现有导航/索引会迅速变成重复工作。

方案随后通过 PR #602 合入 `main=5b06579e14040b29895dd052831e7807033184ab`，Zcode-only 执行手册
通过 PR #603 合入 accepted mailbox `ac04170c308377dd9aa4d2938c8e6d54fb9c639b`。因此 M/E/C、分级
Checker、返修熔断和 candidate layout 已在两侧同步生效。

当前没有因本方案自动变成 `zcode-ready` 的任务。先改变准入和验收模型，再由 Zcode Supervisor 基于
accepted main 冻结真实候选；不能让 Zcode 自己从 catalog 名称猜任务。

## 用户目标与产品核心对齐

用户要求优先得到可工作的完整功能、快速交付和稳健主链，不要把额度消耗在安全、合规、覆盖率、
形式治理、空抽象或装饰性工作上。XUI 的核心仍是：Controller 主动管理少量 Debian Xray Node；Node
在 Controller 离线时仍维持 Xray、Slot、流量、配额、到期、证书和恢复；P0 Inbound 只做 VLESS 与
Hysteria2；Web 不直接生成 Xray JSON，Traffic 不改 Draft，Node 不依赖 Controller。

因此 Zcode 的产出必须满足至少一项实际价值：

1. 减少未来 Codex PM/Worker 的确定性实现时间；
2. 提供可直接复算的输入、输出、fixture、reproduction 或 provenance；
3. 把已经冻结的机械工作预先完成为可丢弃候选包；
4. 发现并准确复现已存在的明确错误，但不替产品角色做语义裁决。

任务数、PR 数、生成文件数和并发数都不是价值本身。

## 模型特性与设计结论

Zcode 的优势是用量大、并发高、适合长时间机械执行；弱点是容易：

- 从局部代码推断未冻结的产品语义；
- 为了让测试通过而硬编码、绕过或只修可见症状；
- 在返修中漏掉原调用链、相邻状态和负向路径；
- 复用旧上下文后把旧 base、旧 finding 或另一任务假设带入当前任务；
- 并发修改共享文件、总索引、合同或 provider/consumer；
- 自报完成，但没有证明 exact head、完整数据链和重建一致性。

因此最终原则是：

> 不把无限额度换成更大的自治权；把它换成更多隔离任务、更多独立验证、更多负向证据和更低的单项
> 失败成本。

## 三条允许的工作线

### M — Mechanical sidecar

现有机械 sidecar：索引、provenance、静态转换、离线浏览、许可证/commit 证据。只在确有新输入、
新消费价值或新解锁条件时投放，不重复生成同义 aggregate、browser 或立即过期的全量 refresh。

### E — Evidence and reproduction

围绕 accepted main 的确定性证据工作：

- 为已冻结 parser/formatter/renderer 生成代表性输入、预期输出和可复算 fixture；
- 对明确 Bug 建立“父 head 必须失败、候选 head 必须通过”的最小 reproduction；
- 对 CLI read-only/dry-run、Xray config-test、分享链接、静态导出和 DTO 示例保存 exact receipt；
- 建立负向控制，证明验证脚本不会把 setup 失败、空输出、硬编码结果或无关日志误判为 PASS。

E 类不能发明预期行为，预期输出必须来自 frozen Issue、accepted implementation、权威 Reference 或
明确的既有测试合同。

### C — Candidate implementation package

这是新增的主力工作线。Zcode 可以为未来产品 Function 准备真实代码候选，但仍不得修改产品 branch
或直接合入 `main`。每项只向 mailbox 提交：

```text
zcode_docs/candidates/<task-id>/
  manifest.json          # Function ID、source base、contract/input hashes、allowlist、验证级别
  candidate.patch        # 对 exact accepted main 的可应用补丁
  evidence/              # focused command、结果、negative control、rebuild/hash
  README.md              # 限制、未证明内容、漂移条件
zcode_docs/receipts/<task-id>.md
```

候选包不是 production Function，不计入产品完成度。未来产品 PM 在相应任务开始时对 accepted mailbox
做一次不等待的只读查找；若 Function ID、合同 hash、source 路径和当前 main 都兼容，可以应用补丁并
按正常 PM/Worker 流程重新审阅和验证；不存在、过期或不合适就直接忽略，主线不得等待 Zcode。

## 准入硬门槛

任何 M/E/C 任务必须同时满足：

1. **可丢弃**：Zcode 永不返回或成果全部丢弃，当前和下一条产品主链仍能继续。
2. **封闭合同**：输入、输出、错误、允许路径和验收 oracle 在 claim 前已经冻结；没有“自行合理补充”。
3. **可机械判定**：PASS/FAIL 能由命令、固定输出、结构化断言或明确调用链证明，不能只靠文字判断。
4. **路径独占**：与 active task、共享生成物、合同、branch/worktree 和 Git 生命周期无交集。
5. **低状态风险**：不涉及 schema、migration、composition、共享 contract、密钥语义、删除/恢复目标、
   事务一致性、并发、生命周期、polling、Slot/traffic enforcement 或 production provider/consumer 前置。
6. **不需要产品裁决**：catalog 中标成 `pure_or_adapter`、2 points 或当前无 call edge 只可作为候选线索，
   不能作为准入证据。
7. **验收先于实现**：Issue 必须先写出父 head 上的预期证据、negative control 和停止条件，再允许 claim。

以下通常适合进入候选池，但仍需逐项满足全部门槛：冻结类型上的纯转换、parser、formatter、只读
preview/help/version、无状态 renderer、DTO 已冻结的 mock-only UI、只读 repository Get/List、已有准确
reproduction 的局部 Bug。名字简单但涉及真实业务语义时仍不合格。

## 单任务冻结格式

每个 Issue 除现有字段外，必须增加：

- `task_class=M|E|C`；
- `verification_tier=standard|reinforced`；
- `contract_source` 与 exact hash；
- `oracle`：什么事实构成 PASS；
- `negative_controls`：至少一个能拦截空输出、硬编码、setup 失败或表面修复的反例；
- `root_chain`：从入口到输出/副作用的最短相关调用或数据链；
- `drift_keys`：哪些文件、类型、字段或 Reference commit 一变化即过期；
- `conflict_keys`：路径、合同、共享生成物和 provider key；
- `repair_budget`；
- `adoption_note`：产品角色未来怎样零等待查找和重新验收。

字段缺失、oracle 只能由实现者自己解释、negative control 无法预先写出或 root chain 需要猜测时，不得
标 `zcode-ready`。

## 高并发执行模型

Zcode ready 库存和历史任务数不设数值上限；Zcode 并发也不设置人为固定数字上限。实际并发由下面
四个条件共同决定，而不是额度决定：

1. 每个任务拥有不同的 `conflict_keys`；
2. 每项独立 branch、worktree、PR、Worker 和 Checker；
3. Batch Controller 仍能准确维护 ledger；
4. claim、label、状态行和最终转移仍串行写入。

Controller 先按 conflict key 分片，再尽可能并行填满可用 runtime。任务完成或阻塞后立即补入另一个
无冲突任务。若 Controller 开始混淆 head、Issue、checker receipt 或状态行，必须停止新 claim、把所有
状态写回 GitHub并结束；下一父会话从 ledger 继续。不能为了保持高并发而复用 subagent、共享 worktree
或让多个 Controller 同时 claim。

高并发优先用于“一个实现 + 多个独立验证”，而不是让多个 Worker 对同一未冻结语义各写一版。

## 分级验收与反表面修复

### Standard

只用于 M 类、完全确定性的静态转换：一个 fresh Worker + 一个不同的 fresh Checker；必须包含 exact
base/head、allowlist、input hashes、fresh rebuild、determinism、committed artifact equality 和至少一个
fail-closed negative control。

### Reinforced

C 类、Bug reproduction、返修项和任何会被产品 PM 复用的 E 类必须使用：

1. fresh Worker；
2. fresh Spec Checker：只核对 frozen contract、root chain、输入输出和禁止扩张；
3. 另一个 fresh Evidence Checker：只重跑命令、negative controls、父/子 head 对照、patch apply、
   allowlist 和 deterministic evidence；
4. Zcode Supervisor 最后对 fixed head 做独立抽查后才可合入 accepted mailbox。

两个 Checker 都不得读取 Worker 的解释性长日志，不得互相读取结论，只读取 frozen Issue、fixed head 和
必要源码。任一 finding 都回到原 Issue/branch；新 head 必须重新获得两个 fresh PASS。

为拦截“只处理表面”，C 类和 Bug 修复必须同时证明：

- 父 head 上 reproduction 确实失败，不能只展示新 head PASS；
- 改动后的入口、调用链、状态/输出和错误传播闭环；
- negative control 能使错误实现失败；
- 没有删除断言、放宽判断、吞错、硬编码 fixture、匹配日志字符串或绕过真实 caller；
- 除目标行为外，相邻已冻结行为没有被改变。

只有测试绿、只改了报错文字、只让 fixture 对上、只处理当前样例或没有证明父 head 失败，都不能算修复。

## 返修预算与熔断

额度接近无限不等于同一错误可以无限循环：

- 默认首次实现后最多两轮 fresh repair Worker；
- 同一 root finding 连续出现两次，立即 `blocked_by=repeated-root-finding`；
- 两个 repair head 都未通过 reinforced verification，立即 `blocked_by=repair-budget-exhausted`；
- blocker 只影响该 Issue，Controller 继续其他任务；
- 后续只有 Zcode Supervisor 重新冻结更小合同或 Codex 提供新事实后才能恢复。

该熔断防止 Zcode 反复修改症状、堆叠补丁或消耗审阅时间，不构成产品 blocker。

## 候选库存生成

Zcode 不自行决定产品应该做什么。库存由 Zcode Supervisor 在 accepted main 前进后执行：

1. 从当前未完成 Function、accepted providers、冻结 DTO/类型和明确 Bug 中收集线索；
2. 排除当前/下一主链、active product PR、共享路径和全部 RED 类工作；
3. 只把现有 canonical 文档已经给出完整语义和 oracle 的项目冻结成 Issue；
4. 按 `conflict_keys` 分片，发布全部合格任务，不设置 8–15 项之类的库存目标；
5. 没有合格任务时保持空队列，不用重复索引、低价值测试或 mock 填充。

若需要解释产品行为、选择 schema、决定错误语义、扩张类型或协调 provider/consumer，说明它不是 Zcode
任务；不得为了利用额度而把 Codex Reviewer/PM 的判断工作下放给 Zcode。

## 产品线消费方式

用户无需逐任务提醒。只读桥接扩展到 accepted candidate package，但仍保持双线隔离：

- 产品 Supervisor/Reviewer/PM 只读 accepted mailbox，不读 live queue、Reserve、未验收 branch/head；
- PM 在冻结相应 Function 任务时，按 Function ID 或 owned path 做一次零等待查找；
- 命中后先核对 source base、contract hash、drift keys 和 patch apply，再决定是否采用；
- 采用仍走正常产品 branch、PR、PM review 和 focused verification；不得把 Zcode PASS 当产品验收；
- 未命中、过期、应用失败或质量不足就忽略，产品线继续自己的实现。

## 衡量是否有效

以后同时记录但不混淆：

- accepted M/E/C Task 数；
- reinforced verification 退回率和重复 root finding 数；
- 因 drift 被丢弃的 candidate 数；
- 被产品 PM 实际采用或部分采用的 candidate 数；
- 候选包为产品任务节省的重复调查/fixture/reproduction 工作。

Zcode Task 仍与 production Function 分开统计。最重要的指标不是完成率，而是“产品角色实际复用且没有
引入返工”的成果数量。

## 最终裁决

采用三线模型：M 保留但停止无增量细分，E 扩大确定性证据和 reproduction，C 成为主要额度出口；
所有 C 和重要 E 使用双 Checker reinforced verification。库存和并发不设人为数字上限，但每项必须
封闭、独立、可丢弃、可机械验收。Zcode 永不直接写 `main`，不决定产品语义，不成为任何主线 gate。

下一执行动作应是由 Zcode Supervisor 基于最新 accepted main 做一次候选库存 harvest，逐项冻结 M/E/C
Issue；本方案本身不把任何 catalog Function 自动判为 ready。
