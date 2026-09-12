# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完成记录由
PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 新 Supervisor `01a094ab-ebae-7ef1-be48-8ef22e426a07` 已在 fresh
  `8dfb0755aa2788af0477ab34b06d60f30649d8b1` 接管并归档前任；唯一全局 Reviewer
  `01a094af-e29f-76d0-8961-aac391be0330` 已完成并归档。fresh 全局比较与排重的唯一下一 leaf 是 PM00
  `C06-F08 RetryTask(taskID)`；下一步只创建一个正式 PM00，由 PM00 冻结任务、创建和管理唯一 Worker，
  持续完成 fixed-head 验收、合并及全生命周期收口。
- `C01-F35/C01-F36` persisted Snapshot repository、`C28-F01` concrete persisted readiness reader 与
  production migration/composition 已分别由 PR #1150、#1153、#1156 合入。真实 consumer 链现为
  `C29-F01 → C02-F58 → C28-F01 → C01-F36 → Controller SQLite node_snapshots`，configured Nodes 来自
  production Node repository。

## 当前 blocker 与下一步

- 用户裁决的 Snapshot 状态合同已由 production 链采用：无配置节点或无可信、完整、fresh Snapshot 为
  `unavailable`；完整 fresh 集合中任一 `offline/not_ready` 为 `not_ready`；只有完整 fresh 且全 ready 为
  `ready`。C02-F58/C29-F01 wire 未改变，C06-F09/Task 未接回 summary。
- 当前无已知产品 blocker。`C17-F05` 已交付固定 level 0 的 Xray user uplink/downlink、system
  inbound/outbound uplink/downlink 与 top-level empty `stats`；`statsUserOnline` 和额外字段均未输出。
  Function #1159 已关闭，PR #1160 从 final head `b55ee88f7cdb3a11352d65ec4f409a779cda2ef0` 合入为
  `30f37a5a733ac99e104126cf54ddd324f29a7f28`，PM06/Worker、branch 和 worktree 已收口，无遗留债。
- `C06-F08` 的最小合同是：只允许重试 `failed` Task，读取并保留旧 Task，原样复制 `kind`、nullable
  `node_id` 与 opaque `payload`，通过既有 C06-F01/C01-F27 创建新的 `queued` Task；不自动 Run，不复制旧
  phase/progress/log/artifact/time，不新增 retry/parent 或 wire 字段。直接依赖 C01-F28、C06-F01/C01-F27
  及既有 C06-F03 runner 均已合入；实现只归 PM00 tasks 路径和本 Function 文档，不触碰 shared contract、
  store/migration、app/router/HTTP/Web/catalog/core 或其他 Function。
- Reviewer 同轮发现 C07-F03 catalog、PM05 C17-F02 current、PM13 C29-F13 current 与 NodeIR milestone 注释存在
  fresh 漂移；这些不阻塞 C17-F05，不得让本 Worker 顺带修复，后续由 owning Role 单独收敛。
- Zcode 四执行态 fresh 均为 0；Reserve #291 仍需包括 `C17-F01` 在内的完整 compiler/final output 验收后才
  可能解锁。本次自然调度结论为 `none(C06-F08 is the immediate Codex mainline leaf; queues are empty and
  Reserve #291 remains locked)`。

## 当前能力摘要

- Controller：真实 SQLite、WAL-mode 一致性备份、Repository、持久 SSH host-key trust、authenticated SSH
  connection pool、节点列表与 SSH 测试 API、SFTP 上传/下载、实时命令输出、Debian 系统信息、Bootstrap
  environment/layout/state providers、HTTP/API/SPA、HTTP/HTTPS lifecycle 和 embedded production SPA；一键
  Bootstrap 编排尚未闭环。
- Task read chain：持久 Task create/get/status/list、通用 `GET /api/v1/tasks/{id}` 与
  `GET /api/v1/tasks?limit=N` 已闭合并保留完整九字段；独立 `/tasks` production Web consumer 已交付。
- Node：state DB/meta、Bundle inspect/validation/extraction、基础 IPC leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；可重复生成 Linux `amd64`/`arm64` `xnode` 产物及 SHA-256
  manifest，但尚无 `xnode-agent` command、完整 Release、Agent runtime 或 deployment 主链。
- active catalog：545 Functions / 1607 points；完成数只在下次 fresh 全局核验后更新。
- Zcode 已启用且异步：Codex 主线不等待；动态队列只 fresh 查询。

## 维护规则

更新状态时先删除已经不再消费的流水和重复描述，再写当前变化。已落实且仍需追溯的详细证据留在 PM、
Issue/PR、Git 或必要 archive；完全作废且无追溯价值的内容直接删除。具体责任见
[`DELIVERY.md`](DELIVERY.md#文档责任)。
