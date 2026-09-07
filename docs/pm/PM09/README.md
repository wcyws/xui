# PM09 — Telemetry, Events & Dashboard Read Models

- 范围：42 Functions / 113 Points；tracking [#805](https://github.com/wcyws/xui/issues/805)。
- 负责：Controller telemetry/dashboard/snapshot 与 Node metrics/events/telemetry IPC。
- 不负责：Quota/enforcement、Draft 和部署执行。

## Current

- Active task/Worker：无。C28-F04 `GetRecentTasks(limit)` 已由 [#1115](https://github.com/wcyws/xui/pull/1115) 交付；任务与 Worker 证据见 [`workers/c28-f04-recent-tasks.md`](workers/c28-f04-recent-tasks.md)。
- C28-F04 通过 C06-F09 `TaskLister.ListTasks` 使用空 filter 保持 provider 顺序和完整 Task，成功按 caller 已校验的正 `limit` 截取，items+error 原样透传。PM fixed-head Standards/Spec 验收与 focused/affected/build/allowlist 验证通过；无 blocker、无明确技术债。
- production `MigrateStateDB` 依次组合 v1–v5；N10-F03 经 N07-F01 读取 SlotPair，真实 migration → repository → service → collector 闭环由测试证明。
- Dashboard summary read-side、shared route、production REST consumer 与 HTTP lifecycle 已交付；缺少可信 provider/read model 时诚实返回 `503 UNAVAILABLE`，不伪造状态。
- N05-F01、C23-F09、identity/compiler maps、其他 telemetry collectors 和 quota 不因本 correction 解锁。下一项须 fresh 判断。
- Dashboard polling 合同来源如需追溯，按需读取 [`../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md`](../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md)。

Session、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
