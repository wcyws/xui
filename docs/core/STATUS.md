# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完成记录由
PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 当前无 Active Reviewer、PM 或 Worker。Supervisor 因工具参数漂移已冻结新调度，待 fresh 持久化后
  完成正式换届；已收口的 PM09/Worker、branch 和 worktree 不重建。
- `C01-F35/C01-F36` persisted Snapshot repository 已由 PR #1150 合入；`C28-F01` concrete
  persisted readiness reader 已由 PR #1153 合入。最短真实 consumer 链已到
  `C29-F01 → C02-F58 → C28-F01 → C01-F36`，但 production 仍未注册 Snapshot migration，且
  `cmd/xpanel-controller` 仍向 `DashboardSummaryReader` 注入 `nil`。

## 当前 blocker 与下一步

- 用户已裁决无配置节点或无可信 Snapshot 必须为 `unavailable`，并要求普通事实语义先查成熟 Reference 后
  自行收敛。current PRODUCT 与 catalog 已收敛为 PM09 `C01-F35/F36 → C28-F01 → C02-F58`，PM00 负责
  production reader 注入，PM16 C29-F01 只消费 HTTP API；不得把 C06-F09/Task 重新接回 summary。
- PM09 已完成 `C01-F35/C01-F36 → C28-F01` 并收口。继任 Supervisor 应从 fresh main/GitHub/
  Role/code/catalog 再核后创建 PM00，只接入 production Snapshot migration 与 composition；不重做
  reader，不修改 C02-F58/C29-F01 合同，不把 Task/C06-F09 接回 summary。
- Zcode 四执行态 fresh 均为 0；Reserve #287/#288/#289/#291/#292 未因 C29-F17 解锁，结论为
  `none(all four public queues empty; do not manufacture work)`。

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
