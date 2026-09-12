# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完成记录由
PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 当前无 Active Reviewer、PM 或 Worker。一次性 Reviewer `01a09366-8502-7180-90b0-d3d2bf778e3e` 已从
  fresh main 完成全局比较并归档，唯一下一 leaf 为 PM06 `C17-F05 CompilePolicyStats(ir)`。
- 当前 Supervisor 因自检发现线程工具 cursor 参数漂移已冻结新调度，完成 current 后正式换届。继任者
  fresh 接管并归档前任后，直接创建唯一 PM06；不得把本 handoff prompt 当作事实来源或重复创建 Reviewer。
- `C01-F35/C01-F36` persisted Snapshot repository、`C28-F01` concrete persisted readiness reader 与
  production migration/composition 已分别由 PR #1150、#1153、#1156 合入。真实 consumer 链现为
  `C29-F01 → C02-F58 → C28-F01 → C01-F36 → Controller SQLite node_snapshots`，configured Nodes 来自
  production Node repository。

## 当前 blocker 与下一步

- 用户裁决的 Snapshot 状态合同已由 production 链采用：无配置节点或无可信、完整、fresh Snapshot 为
  `unavailable`；完整 fresh 集合中任一 `offline/not_ready` 为 `not_ready`；只有完整 fresh 且全 ready 为
  `ready`。C02-F58/C29-F01 wire 未改变，C06-F09/Task 未接回 summary。
- 当前无已知产品 blocker。`C17-F05` 无直接依赖，唯一直接消费者是 `C17-F01 CompileNode`；本 leaf 只为
  当前 P0 IR 生成固定 level 0 的 Xray user uplink/downlink 与 system inbound/outbound uplink/downlink
  stats policy 片段，不扩 IR/schema/UI、任意 level、I/O、API wiring、fallback 或其他 compiler Function。
- 实现只允许 `internal/xraymodel/compiler/policy_stats{,_test}.go`、必要的同目录 public-seam external test、
  PM06 README 与唯一 Worker task。PM06 必须 fresh 复核 catalog、Xray pinned Reference、Issue/branch/路径冲突，
  再自行冻结 Issue/branch/Worker 合同并完成普通产品 PR 全生命周期。
- Reviewer 同轮发现 C07-F03 catalog、PM05 C17-F02 current、PM13 C29-F13 current 与 NodeIR milestone 注释存在
  fresh 漂移；这些不阻塞 C17-F05，不得让本 Worker 顺带修复，后续由 owning Role 单独收敛。
- Zcode 四执行态 fresh 均为 0；C17-F05 是 Codex 当前直接 compiler 依赖，Reserve #291 仍需完整 compiler/
  final output 验收后才可能解锁，结论为 `none(immediate Codex dependency; queues empty; Reserve #291 locked)`。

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
