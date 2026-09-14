# C28-F04 — GetRecentTasks(limit)

- 目标：交付 dashboard 最近任务只读 service leaf，已由 PM00 通用 Task List HTTP actor C02-F76 消费。
- Function ID：C28-F04。
- 输入/输出与调用接口：caller 已校验的正 `limit` → `[]task.Task`；`C28-F04 → C06-F09 TaskLister.ListTasks(ctx, task.TaskFilter{})`。成功时保持 provider 顺序与完整 Task/opaque payload，仅返回前 `min(limit, len(items))` 项；provider 同时返回 items/error 时不做成功截取，原样保留结果与 error/cause。
- 实现路径：`internal/controller/dashboard/recent_tasks.go` 与对应测试；HTTP/router/composition 属 PM00，Web 属 PM16。
- 错误/日志：read-only；保持 provider items、exact error 与 cause；不新增业务日志、fallback、retry 或错误包装。
- Reference：原始 C28-F04 catalog 只规定“数量 / []Task / 最近操作与结果”，precondition 明确基础输入由 actor 校验；当前 C01-F34/C06-F09 已冻结 `updated_at DESC, id DESC` 与透传语义。按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合已冻结合同择优并记录来源；不以已有 PM 结论免除实际阅读。
- 原交付验证范围：public-seam RED/GREEN；覆盖 exact limit、短列表、顺序、全部 Task 字段与 opaque payload、items+error/cause；至少一个测试组合真实 C06-F09 `tasks.TaskLister` 与受控 provider。实际命令结果见下方。
- 修改链路、调用关系与数据流：C02-F76 GET /api/v1/tasks?limit=... → C28-F04 → C06-F09 → C01-F34 → SQLite tasks；原交付为 C28-F04 service leaf；现行 BuildController 经 TaskListReader 注入 NewRecentTaskReader，BuildRouter 注册通用 Task List；PM16 TasksPage 通过 listTaskRecords 消费。
- GitHub：PM tracking [#805](https://github.com/wcyws/xui/issues/805)；Worker Issue [#1114](https://github.com/wcyws/xui/issues/1114)；PR [#1115](https://github.com/wcyws/xui/pull/1115) 已合并，merge `2c571dd7a0be2beec47024df5c8fc3af64901723`。
- 明确允许但尚未完成的技术债及退出条件：无。
- 不在本任务处理：C28-F01、C02-F58、dashboard HTTP/router/composition、web/UI、Snapshot、telemetry、schema/migration、Task lifecycle、scheduler、cancel/retry/log/artifact、shared contracts/catalog。

原产品基线 `7fbe0a70d3e02574bec88b8e0e5670998d444fa5`；PM 验收 product head `14923ad98c215d0cc34e148d08afc160a1bdc7af`。领域现状与任务入口见 [PM09 README](../README.md)。

## Implementation evidence

- RED commit：`62860e6`；`go test ./internal/controller/dashboard` 按预期因缺少 `NewRecentTaskReader` 编译失败。
- GREEN commit：`2e3eb00`；最小 service leaf 通过 focused dashboard test。
- 行为测试 commit：`bf8933b`；覆盖 exact limit、短列表、provider 顺序、完整九字段、nullable `NodeID`、opaque payload，以及 items+error 的 error/cause identity。
- Actual changed paths：`internal/controller/dashboard/recent_tasks.go`、`internal/controller/dashboard/recent_tasks_test.go`、本文件、`docs/pm/PM09/README.md`。
- 验证：`go test ./internal/controller/dashboard`、`go test ./internal/controller/dashboard ./internal/controller/tasks`、`go build ./internal/controller/dashboard` 均通过；`gofmt -d`、`git diff --check` 与 exact four-path allowlist 均通过。`go test ./...` 仅因 UID 0 下既有的 `internal/node/ipc/common/TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 失败，非本任务路径或调用链；其余 packages 通过。
- PR：[#1115](https://github.com/wcyws/xui/pull/1115)，标题含 `[PM09][C28-F04]`，关联 `Closes #1114` 与 PM tracking `#805`。
- PM 验收：fixed-head Standards 与 Spec 双轴 PASS；PM 独立 fresh 重跑 focused/affected tests、dashboard build、`git diff --check` 与 exact four-path allowlist 均通过。
- 原 leaf 无遗留债；以上命令为交付时证据，本轮未重跑产品测试。
