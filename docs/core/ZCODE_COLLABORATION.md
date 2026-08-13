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

## 异步批次接力

Codex 与 Zcode 不要求同时运行，也不要求 Zcode 常驻轮询。GitHub mailbox 是离线交接面：

1. Codex 运行期间完成自己的高推理/在途工作，并准备一批互不 gating 的 frozen Issues。
2. 用户需要分流时只启动一次 Zcode 会话，使用本文末尾的固定启动语句；无需逐任务转贴 prompt。
3. Zcode 读取 `zcode-ready` 队列，按真实依赖顺序连续完成该批，回写 PR/证据；队列为空或遇到只剩复杂/未冻结任务时停止。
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

Zcode 每次批次会话启动后查询 `repo:wcyws/xui is:issue is:open label:zcode-ready`，按
Issue 更新时间和无依赖优先级领取；领取时先把标签改为 `zcode-claimed` 并发出状态行。
同一 Function 只允许一个 claim。完成自身 review 后改为 `codex-review` 并回写 PR、exact
head、路径、验证和遗留项。Codex 只从 `codex-review` 队列取件；finding 继续写原 PR/Issue，
Zcode 在原分支返修，不新开“修复版”分支。

Zcode 不需要在 Codex 运行时在线，也不需要自动唤醒。每次需要分流时，用户只发送一次固定
启动语句让它清空已经准备好的批次；任务内容、依赖、返修和验收全部通过 GitHub 完成。

## 并行与合并

- 不因 CRUD 顺序相邻就建立堆叠依赖；仅在代码、schema、migration、provider/consumer 或共享 contract 真正依赖时堆叠。
- 独立 PM、独立目录和冻结 contract 的任务直接从同一 accepted base 分支并行。
- 堆叠链以最底层 PR 到最顶层 PR 顺序审核和合并；底层 finding 只阻塞自己的真实 consumer，不阻塞无关链。
- Zcode 的数量不替代端到端推进；Codex 优先完成已在途的 Codex 收尾，再审核 Zcode 队列。

## `zcode_docs` 边界

- `zcode/docs-mirror` 是 Zcode 的可丢弃工作镜像和 mailbox 辅助索引，不是第二权威文档树。
- Zcode 每次领取前以 Issue 的 frozen base 和当前 `docs/` 链接为准，不把镜像中的旧状态当成当前事实。
- 可进入 `main` 的只有必要的产品代码、对应 `docs/pm/<PM>/` 交接和本协议；禁止复制整套 `docs/`。
- PR #193 作为历史 bootstrap/mailbox 分支保留但不合并；后续状态提交可继续推到该分支，或在完成迁移后关闭 PR、保留分支。

## Zcode 固定启动语句

```text
读取 wcyws/xui 的 GitHub Issue #260 和 main 上 docs/core/ZCODE_COLLABORATION.md。
你是离线批次执行者，不与 Codex 同时运行。领取并连续完成所有 open + zcode-ready 任务；
每项严格按 Issue 的 frozen base、允许路径、依赖和最小验证执行，在原 Issue/PR 回写标准
ZCODE_STATUS。不要修改 main、docs 或 Codex 分支，不自行处理未标 zcode-ready、复杂推理、
未冻结 contract 或跨 PM 冲突任务。队列清空或只剩 blocker 后更新批次总结并停止。
```
