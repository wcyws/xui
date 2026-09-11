# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完成记录由
PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 当前无 Active PM 或 Worker。唯一 Reviewer `01a08c10-a2e9-7332-9ef1-3b969f0d6bf0` 正从 fresh 全局事实
  比较下一 leaf，只读分析且不实现、不创建 Issue/branch/PR。PM16 `C29-F17 TasksPage()` 已由 PR #1140 合入
  `main` `f357e0e69997d10935886ff9e29ac3d8934e36bb`；Issue #1138 已关闭，PM/Worker、远端 branch 和临时
  worktree 已收口。调用边仍为 `C29-F17 → C02-F76`，产品合同只见
  [`PRODUCT.md`](PRODUCT.md#task-列表-api-ownership)。
- Supervisor `01a08bf6-1d04-74c1-8043-5788ff6a6c15` 在一次 `wait_threads` 编排调用中发现明确参数/脚本
  语法漂移，已冻结新增调度并触发正式换届；现有 Reviewer 保持 Active。继任者 fresh 接管后归档本
  Supervisor，并继续监控同一 Reviewer，不重复创建选叶链。

## 当前 blocker 与下一步

- 当前无用户裁决或项目 blocker。下一步从 fresh `origin/main`、Role/GitHub/branch/code/catalog/Zcode 做一次性
  全局比较与排重，只选择一个 dependency-closed、无冲突且具真实用户价值的 leaf，或给出精确 stop reason；
  不继承旧候选和旧排除项。C29-F17 收口时 Zcode 四执行态均为 0，Reserve #287/#288/#289/#291/#292 未
  解锁，结论为 `none(C29-F17 未触发既有 Reserve，且无公开执行队列)`。
- 当前不缺用户裁决。每次调度仍须 fresh 核验 Role、Git/GitHub、代码、catalog 与 Zcode，不能从本页快照推断
  Active lifecycle 或外部 ownership。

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
