# Role 创建时 rollout 尚未落盘的问题

本记录归 [#1579](https://github.com/wcyws/xui/issues/1579)。正式操作只见 [CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)，本页保存用户原文、诊断依据和修复验证。

## 用户原文

> PM08创建worker似乎出现了问题, 这是mailbox工具问题还是文档没有处理好?? 我好几次看到这种问题了

> **"failed to resolve rollout path `/home/capi/.codex/sessions/2026/09/28/rollout-2026-09-28T14-40-59-01a0e6be-cfd7-70c3-a5a8-3c0b0071224e.jsonl`: file does not exist"**
> 这是我发现的错误,  每次我都能先看见左侧先弹出对话, 点进去提示错误, 过一会又能恢复正常, 请你派agent调查清楚到底是什么问题, 后面不要出现

> 如果是tool问题, 修复tool, 如果是调用问题(文档提示, 用法不正确等), 写明白文档(遵循doc-rule).  然后总结给我

> 本轮先只解决工具问题, 项目相关写好交接提示词给下一个supervisor处理

## 实际原因与责任

本机实核 CLI/daemon 0.158.0。App Server 的 `thread/start` 返回 thread ID 和预定 rollout 路径时，文件可以尚不存在；首个 `turn/start` 才使该路径实际出现。侧栏先取得元数据，用户在首 turn 前打开/恢复时就会遇到缺少 rollout 的错误。官方[App Server](https://developers.openai.com/codex/app-server)示例连续创建 thread 和 turn；API 没有经本次 schema 核到的“创建时强制落盘”参数。

本次 PM08 原 Worker `01a0e6be-cfd7-70c3-a5a8-3c0b0071224e` 在06:40:59 UTC创建；daemon日志约60秒后记录无active turn的thread-state teardown/Shutdown/Agent loop exited。PM06:42:42才用另一CLI请求首turn，返回 `thread not found`，原空thread没有rollout可恢复。这与实际0.158.0源码的默认 `thread_unload_delay_secs=60` 一致；条件是无订阅且无活动turn，不将60秒宣称为所有版本的固定协议。

旧操作文档将 `rpc thread/start`、`register`、`rpc turn/start` 写成独立命令，允许模型在步骤间停顿；每个CLI都会退出自己的RPC连接。旧live测试却在同一RPC连接连续创建/首turn，未覆盖发布用法。故工具缺少完整创建入口、文档用法与验证不一致共同留下问题窗口，不能只归为PM不听提醒。PM随后创建R2是另一个执行偏移，已沿原链纠正禁止继续重复创建；已实际运行的R2保留，由PM独占验收，不伪称原空对象完成/归档。

分离连接并非必失败：本次两秒后跨连接首turn成功，PM的R2也跨连接成功。因此不以单一现象断言所有拆连接必错。项目工具可消除人工分步空窗；App Server仍先publish元数据再落盘，应用内部极短窗口不由mailbox完全控制，不能虚称已修改桌面客户端或底层持久化实现。

底层源码核到 `openai/codex` 的 `rust-v0.158.0`，commit `064c6b8c737f5b41d171fdda80bd9ef10ad06eb3`：`codex-rs/app-server/tests/suite/v2/thread_start.rs` 明确断言首个用户消息前rollout文件不存在；`app-server/src/request_processors/thread_lifecycle.rs` 按无订阅/无活动状态卸载；`core/src/config/mod.rs` 给出60秒默认；`thread-store/src/local/live_writer.rs` 的Persist/Flush才物化文件。改historyMode或ephemeral不是持久创建修复。

## 定向复现

本地证据保存于 `.local/role-mailbox/creation-diagnosis-20260928/`，不提交认证、完整config或原会话内容。

- `probe.py`：同连接与2秒跨连接两组TEST均成功，否定“拆连接必失败”；两会话自然完成并归档。
- `resume_probe.py`：`thread/start`返回路径且`exists=false`；另一连接对该thread/path执行resume返回`invalid paginated history lineage ... missing source rollout`；原连接首`turn/start`后`path_exists=true`。TEST自然完成并归档，未接触产品Worker。
- 原PM请求/响应及日志时间由专门只读调查agent与Supervisor定向核对；只读产品PM的创建请求链，不读取/管理产品Worker会话或未提交产品。

## 修复与验证

新增 `role-mailbox create --file request.json --result new-result.json`：提示与配置在创建前备齐，同连接创建→立即保存原ID→登记→首turn。只有非空turn ID和rollout文件存在同时核实时返回成功；已有turn而文件尚未确认则exit2、`turn_started_unverified`，保留原对象继续核查。原ID和阶段写入独占结果文件并fsync，不自动重试或另建。canonical原位替换分步示例；已有用户Supervisor用register，继任使用takeover，原业务通信语义保持。

17项单元测试PASS，覆盖公开CLI同连接/先登记后首turn、提示缺失拒绝、直接manager、重复Role、未知响应原ID保留、空turn拒绝和rollout尚未物化。`git diff --check`及3篇文档176个本地文件链接核对通过。

真实测试使用当前0.158.0 daemon、自有认证与 `gpt-6-sol/high`，命令为：

```sh
PYTHONDONTWRITEBYTECODE=1 /work/xui/.local/role-mailbox/venv/bin/python tools/role-mailbox/live_test.py --run /work/xui/.local/role-mailbox/live-create-1579 --model gpt-6-sol --effort high
```

三个TEST均由实际公开create CLI创建，返回时非空首turn且 `rollout_exists=true`，首turn自然completed/error=null；独立新RPC连接resume/read均成功。真实结果保存于该目录 `results.json` 和三份 `*-created.json`，不提交会话/认证内容。原send/steer/blocked/takeover/delivered/accept/reconcile回归全部PASS；三个TEST均自然完成、精确归档并从archived列表读回，`passed=true`、`test_threads_archived=true`。

用户最后限定本轮工具修复、项目交下一Supervisor；共享运行入口实际取得修复后，两个在途PM实际取版回执和解除派遣冻结交继任。产品交接见[本轮接续记录](2026-09-28_INBOUND_QUOTA_CONTINUATION.md#交给下一supervisor的提示词)。本修复不改桌面App，不宣称底层公布元数据至首写之间的短窗口为零。
