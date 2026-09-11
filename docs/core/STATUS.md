# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完成记录由
PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 当前无 Active Reviewer、PM 或 Worker。C29-F17 已完全收口；Reviewer 的 fresh 全局排重已返回 STOP 并
  归档，当前没有可诚实派发的唯一 dependency-closed real-value leaf。
- 最短真实 consumer 链是 `C29-F01 → C02-F58 → C28-F01 concrete persisted reader → snapshot read
  contract`。生产 composition 仍向 `DashboardSummaryReader` 注入 `nil`，且不存在
  `internal/controller/store/snapshots` 或 `migrations/controller/snapshots`。

## 当前 blocker 与下一步

- 当前需要用户裁决首个可派 leaf 的精确 ownership：复用 `C01-F35/F36`、重定义 `C28-F01`，或新增不可
  分离最小 contract task；同时冻结 NodeSnapshot 最小字段与 schema/migration、空/过期/部分快照的
  `ready/not_ready/unavailable` 映射，以及 read/write/composition edges。裁决前不创建 PM、Worker 或
  Function Issue。
- current PRODUCT 已要求 C28-F01/C02-F58 只提供 persisted Snapshot readiness summary、不加入 Task；但
  catalog 仍把 C28-F01 指向 C03-F05/C06-F09，且缺 snapshot reader/composition ownership 边。不得把
  C06-F09/Task 重新接回 summary，也不得从冲突 catalog 猜合同。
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
