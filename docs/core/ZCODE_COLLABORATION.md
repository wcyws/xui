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

Zcode 的常驻会话定时查询 `repo:wcyws/xui is:issue is:open label:zcode-ready`，按
Issue 更新时间和无依赖优先级领取；领取时先把标签改为 `zcode-claimed` 并发出状态行。
同一 Function 只允许一个 claim。完成自身 review 后改为 `codex-review` 并回写 PR、exact
head、路径、验证和遗留项。Codex 只从 `codex-review` 队列取件；finding 继续写原 PR/Issue，
Zcode 在原分支返修，不新开“修复版”分支。

若 Zcode 运行环境不能定时轮询，则只需一次启动指令要求它常驻执行上述查询；之后任务内容、
返修和验收全部通过 GitHub 完成，不再由用户手工转贴 prompt。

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
