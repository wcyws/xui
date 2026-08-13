# Codex 与 Zcode 协作协议

本文件只定义双方的交互面。项目唯一文档入口仍是
[`docs/README.md`](../README.md)，`docs/` 仍是产品与交付事实的唯一权威来源。
`zcode_docs/` 不合入 `main`；Zcode 可在长期 mailbox 分支
`zcode/docs-mirror` 上维护自己的详细工作镜像。

## 分工

- Codex Supervisor：保存用户要求、完成 Codex 在途收尾、选择可并行能力、创建或更新 GitHub 任务、验收 Reviewer 结论、合并与回收。
- Codex Reviewer：处理跨 PM ownership、schema、migration、共享 contract、堆叠链与最终收敛；不实现产品代码。
- Zcode：只领取 `zcode-ready` 的低推理、纯代码、边界已冻结任务；实现和自身 PM review 后开 PR，不合并、不修改 `main`、Codex 分支或 `docs/`。
- 用户只与 Codex Supervisor 交互，不转贴逐任务 prompt。

## 非阻塞硬边界

Zcode 是 sidecar 杂活通道，不是主线 provider。任何 Zcode 任务都必须满足：

- 不在当前或下一条用户可见主链的 critical path；
- 不是 schema、migration 编号/注册、共享 contract、composition、production provider、架构裁决或跨 PM 前置；
- Codex 在任务未开始、未完成、失败或永远不返回时仍能继续自己的下一项主线工作；
- 不用 Zcode 的交付作为 Codex PM/Worker 启动、测试、合并或 Wave 推进条件；
- 适合低推理、低复杂度、机械重复、批量大且消耗 token 的工作，例如已冻结模式下的非关键样板、数据/文档索引整理、独立 fixtures、无主链依赖的薄适配或机械迁移。

若候选任务会解锁 Codex 下一步、被主线 consumer 等待，或需要 Reviewer 先冻结关键合同，它就不是
Zcode 杂活，必须留在 Codex 正式 Role 链。逻辑上的“并行”指两条工作流互不 gating；会话可以按
不同时间运行。

## 异步批次接力

Codex 与 Zcode 不要求同时运行，也不要求 Zcode 常驻轮询。GitHub mailbox 是离线交接面：

1. Codex 运行期间持续推进自己的主线，并另行准备不在 critical path、互不 gating 的 frozen Issues。
   库存没有固定数量上限：每次启动前应发布当前能证明真实有用且合格的全部任务；不得把重复工作
   强拆成多项、降低边界或制造 busywork 来增加数量。
2. 用户需要分流时只启动一次 Zcode 会话，使用本文末尾的固定启动口令；无需逐任务转贴 prompt。
3. Zcode 先处理所有 open + `zcode-review` 的原分支返修，再读取 `zcode-ready` 队列并按真实依赖
   顺序连续完成，回写 PR/证据；任务数量不是停止条件。
4. 后续 Codex 会话从 `codex-review` 队列审核、返修或合并，再准备下一批。

两边不会互等在线响应；Issue、PR、exact head 和状态回执是唯一交接事实。

## GitHub mailbox

每个可领取任务使用一个 GitHub Issue，正文必须包含：

- Function ID、PM、用户价值；
- frozen base commit、允许路径、禁止路径；
- 输入、输出、直接调用关系和已满足的依赖；
- 与其他并行任务的路径/contract/Git 生命周期无交集说明；
- 最小验证与完成证据；
- `zcode_docs` 中可选的详细任务说明路径。

状态由标签和一条机器可读状态行表达：

```text
zcode-ready -> zcode-claimed -> zcode-review -> codex-review -> done
```

```text
ZCODE_STATUS state=<state> issue=<n> branch=<branch-or-none> pr=<n-or-none> head=<sha-or-none> blocked_by=<issue-or-none>
```

Zcode 每次批次会话启动后先查询 `repo:wcyws/xui is:issue is:open label:zcode-review`，在原
Issue/PR/branch 完成全部 Codex findings 并重新回到 `codex-review`；随后查询
`repo:wcyws/xui is:issue is:open label:zcode-ready`，按无依赖优先、Issue 更新时间领取。
领取时先把标签改为 `zcode-claimed` 并发出状态行。
同一 Function 只允许一个 claim。完成自身 review 后改为 `codex-review` 并回写 PR、exact
head、路径、验证和遗留项。Codex 在不暂停主线的前提下择机从 `codex-review` 队列取件；finding 继续写原 PR/Issue，
Zcode 在原分支返修，不新开“修复版”分支。

Zcode 不需要在 Codex 运行时在线，也不需要自动唤醒。每次需要分流时，用户只发送一次固定
口令让它清空返修和 ready 队列；任务内容、依赖、返修和验收全部通过 GitHub 完成。只有 runtime
not ready、队列清空，或只剩 blocker/Reserve 时才停止；单批任务很多或运行时间较长都不是停止理由。

## 并行与合并

- 未来 Zcode 新任务不得承担 schema、migration、provider/consumer 或共享 contract 前置；需要这些前置的任务留给 Codex。对已有 Zcode 提交只按真实 ancestry 审核，不把该历史做法继续扩张。
- 独立 PM、独立目录和冻结 contract 的任务直接从同一 accepted base 分支并行。
- 堆叠链以最底层 PR 到最顶层 PR 顺序审核和合并；底层 finding 只阻塞自己的真实 consumer，不阻塞无关链。
- Zcode 的数量不替代端到端推进；Codex 优先完成已在途的 Codex 收尾，再审核 Zcode 队列。

## `zcode_docs` 边界

- Zcode 需要自己的工作空间，但只需要最小、隔离、可丢弃的 `zcode_docs/`，不需要整套
  `docs/` 镜像。`zcode/docs-mirror` 是 mailbox 辅助分支，不是第二权威文档树。
- Zcode 每次领取前以 Issue 的 frozen base 和当前 `docs/` 链接为准，不把镜像中的旧状态当成当前事实。
- 可进入 `main` 的只有必要的产品代码、对应 `docs/pm/<PM>/` 交接和本协议；禁止复制整套 `docs/`。
- PR #193 已关闭且不合并；`zcode/docs-mirror` 分支暂时保留，首次新批次必须把它收敛为以下
  最小布局，删除镜像副本但保留历史 Git 可追溯性：

```text
zcode_docs/
  README.md              # 只链接 main/docs、Issue #260 和本批次
  CHARTER.md             # 红线摘要，不自称高于 main 权威
  READINESS.md           # 本次环境/权限/baseline 自验回执
  batches/<batch-id>.md  # 本批 Issue/PR/状态索引
  receipts/<issue>.md    # 可选离线回执；GitHub Issue 仍是实时权威
```

- Zcode 只写 `zcode/docs-mirror` 上的 `zcode_docs/**` 或各任务自己的 `zcode/*` 分支；Codex
  不在该分支写产品事实。任何产品 PR 不应依赖 `zcode/docs-mirror` ancestry。
- 每个产品任务必须从 Issue 冻结的 `main` commit 创建独立 `zcode/<task>` worktree/分支；任务
  间默认不堆叠。Zcode 不 checkout、不修改、不 rebase Codex/PM/Dependabot 分支。

## Zcode 环境 readiness

GitHub mailbox ready 不等于 Zcode runtime ready。Zcode 离线时，Codex 只能确认远端分支、Issue、
PR 和历史提交，不能声称当前模型、权限、认证或依赖仍可用。每次批次启动必须先完成并回写：

- 实际模型为 Zcode/GLM，角色只限 sidecar PM/Worker，不冒充 Codex Role；
- `whoami`、`HOME`、cwd、独立 worktree、clean status 和 frozen `main` baseline；
- GitHub 当前账号、repo read/write、branch/PR/Issue 权限；
- 不共享或修改 Codex HOME、配置、凭据、token；
- Go/Node 等本批必要 runtime 可用，缺依赖由自己的 root 环境修复；
- `docs/README.md`、本协议、Issue #260 与本批 Issues 已读取；
- 精确确认禁止 `main`、`docs/**`、Codex branches、critical-path work 和未标 `zcode-ready` 任务。

任一项无法确认时，本批状态为 `ZCODE_RUNTIME_NOT_READY`，不得 claim 产品任务，只在 Issue #260
报告 blocker 后停止。历史 33 个 PR 仅证明过去曾可提交，不证明当前 runtime ready。

## Zcode 固定启动口令

用户每次只需原样发送下面这段固定提示，不附带逐任务 Issue 列表。提示本身必须给出仓库、协议、
控制 Issue、精确队列查询和处理顺序，不能假设 Zcode 会从“开始工作”自行猜到项目上下文：

```text
在 GitHub 仓库 wcyws/xui 工作。先读取 main 分支的
docs/core/ZCODE_COLLABORATION.md 和 GitHub Issue #260，严格按协议完成并回写 runtime readiness。
不要只回复计划，直接使用 GitHub mailbox，按顺序查询并清空：
1. repo:wcyws/xui is:issue is:open label:zcode-review
2. repo:wcyws/xui is:issue is:open label:zcode-ready
返修必须使用原 Issue、原 PR、原 branch；新任务严格按 Issue 的 frozen base、允许路径、依赖和
最小验证执行，每项回写 ZCODE_STATUS。不要处理 Reserve 或未标 ready 的任务，不要修改 main、
docs/** 或 Codex 分支。readiness 失败、两个队列都清空，或只剩 blocker/Reserve 时，更新批次总结并停止。
```

固定提示负责让 Zcode 找到入口和 mailbox；本协议继续负责完整边界。即使提示未逐条复述，Zcode
仍不得领取复杂推理、未冻结 contract、主线前置或 critical-path 任务，也不得因任务多或运行时间长
提前停止。
