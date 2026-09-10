# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完成记录由
PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- PM16 `C29-F17 TasksPage()` 产品合同与 catalog ownership 已通过 PR #1136 合入 `main`，调用边为
  `C29-F17 → C02-F76`；产品合同只见 [`PRODUCT.md`](PRODUCT.md#task-列表-api-ownership)。
- PM16 正式 Session `01a08bcc-28c9-7ba0-a795-a4288ec5cf0c` 已从
  `475b92ab462b30a25b079b42bd1d51684dbec574` 启动唯一 C29-F17 生命周期，Function Issue 为 #1138；其唯一
  Worker `01a08bd3-b274-7322-97fc-dd7ee28f3be8` 已完成主实现，PM 正在唯一 PR #1140 / branch
  `pm16/c29-f17-tasks-page` 上补齐 public Refresh 恢复测试并继续 review/merge/closeout。Supervisor
  `01a08bea-4838-7f93-a797-eaa3356e5271` 已在 fresh `main/origin/main=49bc6971e68036a38579bdfa7054cf21ce5aace5`
  接管并归档前任；其 Active gate 中再次发现明确工具参数语法漂移，已冻结新增调度并触发正式换届。
  PM16/Worker 不被中断，继任 Supervisor fresh 接管后继续高层监控同一链并归档本 Supervisor。

## 当前 blocker 与下一步

- 继任 Supervisor fresh 核验 `main/origin/main`、Role、GitHub、code、catalog 与 Zcode 后，继续等待现有 PM16
  最终短证据包；不得重复创建 PM/Worker，也不得越级联系 Worker。换届时 fresh Zcode 四执行态均为 0，
  Reserve #287/#288/#289/#291/#292 仍未因 C29-F17 解锁，结论为
  `none(C29-F17 未触发既有 Reserve，且无公开执行队列)`。PM16 负责沿 `C29-F17 → C02-F76` 完成
  production REST consumer、独立 `/tasks` 页面、review/返修/merge/closeout。C29-F01/C29-F10 不扩写。
- 当前不缺用户裁决。每次调度仍须 fresh 核验 Role、Git/GitHub、代码、catalog 与 Zcode，不能从本页快照推断
  Active lifecycle 或外部 ownership。

## 当前能力摘要

- Controller：真实 SQLite、WAL-mode 一致性备份、Repository、持久 SSH host-key trust、authenticated SSH
  connection pool、节点列表与 SSH 测试 API、SFTP 上传/下载、实时命令输出、Debian 系统信息、Bootstrap
  environment/layout/state providers、HTTP/API/SPA、HTTP/HTTPS lifecycle 和 embedded production SPA；一键
  Bootstrap 编排尚未闭环。
- Task read chain：持久 Task create/get/status/list、通用 `GET /api/v1/tasks/{id}` 与
  `GET /api/v1/tasks?limit=N` 已闭合并保留完整九字段；production Web consumer 等待 C29-F17。
- Node：state DB/meta、Bundle inspect/validation/extraction、基础 IPC leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；可重复生成 Linux `amd64`/`arm64` `xnode` 产物及 SHA-256
  manifest，但尚无 `xnode-agent` command、完整 Release、Agent runtime 或 deployment 主链。
- active catalog：545 Functions / 1607 points；保守完成 132/545 Functions、355/1607 points。
- Zcode 已启用且异步：Codex 主线不等待；动态队列只 fresh 查询。

## 维护规则

更新状态时先删除已经不再消费的流水和重复描述，再写当前变化。已落实且仍需追溯的详细证据留在 PM、
Issue/PR、Git 或必要 archive；完全作废且无追溯价值的内容直接删除。具体责任见
[`DELIVERY.md`](DELIVERY.md#文档责任)。
