# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完成记录由
PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 当前 Active PM09 为 `01a08e25-8f7e-7f71-ac79-42fcba942971`，唯一 Active Worker 为
  `01a08e35-4d62-7fe0-8854-237bb44672b5`。Worker 承接 Issue #1148 的 `C01-F35/C01-F36` 不可分离
  Snapshot repository slice；PR #1150 已 Ready，head `770d8d727f6f41f4bccf9f6289fb14f82a877c2d`，分支
  `pm09/c01-f35-f36-snapshot-repository`，当前无 Active Reviewer。
- 最短真实 consumer 链是 `C29-F01 → C02-F58 → C28-F01 concrete persisted reader → snapshot read
  contract`。生产 composition 仍向 `DashboardSummaryReader` 注入 `nil`，且不存在
  `internal/controller/store/snapshots` 或 `migrations/controller/snapshots`。

## 当前 blocker 与下一步

- 用户已裁决无配置节点或无可信 Snapshot 必须为 `unavailable`，并要求普通事实语义先查成熟 Reference 后
  自行收敛。current PRODUCT 与 catalog 已收敛为 PM09 `C01-F35/F36 → C28-F01 → C02-F58`，PM00 负责
  production reader 注入，PM16 C29-F01 只消费 HTTP API；不得把 C06-F09/Task 重新接回 summary。
- PM09 已冻结最小 NodeSnapshot/schema/migration/freshness 合同并负责 PR #1150 的 fixed-head 验收、合并
  与 lifecycle 收口；Worker 已修复 review 发现的 persisted 零时间和过宽 nil 判断。本轮交付后 PM09 继续
  闭合 C28-F01 concrete reader 与 production composition。Supervisor 不得重复创建 PM09 或越级管理 Worker。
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
- active catalog：545 Functions / 1607 points；保守完成 132/545 Functions、355/1607 points。
- Zcode 已启用且异步：Codex 主线不等待；动态队列只 fresh 查询。

## 维护规则

更新状态时先删除已经不再消费的流水和重复描述，再写当前变化。已落实且仍需追溯的详细证据留在 PM、
Issue/PR、Git 或必要 archive；完全作废且无追溯价值的内容直接删除。具体责任见
[`DELIVERY.md`](DELIVERY.md#文档责任)。
