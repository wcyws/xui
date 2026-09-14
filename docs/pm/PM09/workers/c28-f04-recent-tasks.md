# C28-F04 — GetRecentTasks(limit)

- 目标：交付 dashboard 最近任务只读 service leaf，供后续 dashboard HTTP actor 消费。
- Function ID：C28-F04。
- 输入/输出与调用接口：caller 已校验的正 `limit` → `[]task.Task`；`C28-F04 → C06-F09 TaskLister.ListTasks(ctx, task.TaskFilter{})`。成功时保持 provider 顺序与完整 Task/opaque payload，仅返回前 `min(limit, len(items))` 项；provider 同时返回 items/error 时不做成功截取，原样保留结果与 error/cause。
- 主要代码路径：`internal/controller/dashboard`。
- 允许修改的代码路径：`internal/controller/dashboard/recent_tasks.go`、`internal/controller/dashboard/recent_tasks_test.go`。
- 允许修改的文档路径：本文件、`docs/pm/PM09/README.md`。
- 禁止路径：除上述四个 exact path 外全部禁止，尤其 `internal/contracts/**`、`internal/controller/tasks/**`、`internal/controller/store/**`、`internal/controller/httpapi/**`、`cmd/**`、`web/**`、`migrations/**`、`docs/catalog/**` 与 shared/core docs。
- 错误/日志：read-only；保持 provider items、exact error 与 cause；不新增业务日志、fallback、retry 或错误包装。
- Reference：原始 C28-F04 catalog 只规定“数量 / []Task / 最近操作与结果”，precondition 明确基础输入由 actor 校验；当前 C01-F34/C06-F09 已冻结 `updated_at DESC, id DESC` 与透传语义。按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合已冻结合同择优并记录来源；不以已有 PM 结论免除实际阅读。
- 行为证明：先提交 public-seam RED，再最小 GREEN；覆盖 exact limit、短列表、顺序、全部 Task 字段与 opaque payload、items+error/cause；至少一个测试组合真实 C06-F09 `tasks.TaskLister` 与受控 provider。运行 focused tests、affected package test/build、gofmt、`git diff --check` 和 exact allowlist。
- 修改链路、调用关系与数据流：later dashboard HTTP actor → C28-F04 → C06-F09 → C01-F34 → SQLite tasks；本任务停在 C28-F04 service leaf。
- GitHub：PM tracking [#805](https://github.com/wcyws/xui/issues/805)；Worker Issue [#1114](https://github.com/wcyws/xui/issues/1114)；PR [#1115](https://github.com/wcyws/xui/pull/1115) 已创建，当前为 Ready handoff，待 PM 验收合并。
- 明确允许但尚未完成的技术债及退出条件：无。
- 不在本任务处理：C28-F01、C02-F58、dashboard HTTP/router/composition、web/UI、Snapshot、telemetry、schema/migration、Task lifecycle、scheduler、cancel/retry/log/artifact、shared contracts/catalog。
- 文档整理：本文件保存任务合同与实现证据；PM09 README 只保存 current 摘要；普通 lifecycle 由 Issue/PR/Git 恢复，不另建 archive。
- 上下文规则：按 [docs/README](../../../README.md) 唯一启动链读取索引，再按相关性展开历史。
- 文档冲突：无。
- Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。

## Worker lifecycle

- Session/task ID：`01a07c4e-9b53-7d52-8eac-81ac96d3ccf9`（PM tracking #805 记录的 Worker Session；本次 delegation source/parent：`01a07c49-4b6c-7cc2-b2d9-c9665cdd7f26`）。
- Model/reasoning：`gpt-5.6-luna / max`（PM tracking 与任务要求；当前 shell 未暴露独立 runtime model 标识）。
- Assigned worktree：`/root/.codex/worktrees/5e1e/xui`；baseline：`7fbe0a70d3e02574bec88b8e0e5670998d444fa5`；启动时 HEAD：`818b2c4713354620c22e8b107f84a8f5b68ad0be`。
- Branch：`pm09/c28-f04-recent-tasks`，baseline `7fbe0a70d3e02574bec88b8e0e5670998d444fa5`。
- 状态：PM fixed-head Standards/Spec 验收通过；唯一 PR [#1115](https://github.com/wcyws/xui/pull/1115) 为合并记录，Issue、branch、worktree 与 Session 最终状态查 GitHub/App；无任务 blocker、无明确技术债。

## Implementation evidence

- RED commit：`62860e6`；`go test ./internal/controller/dashboard` 按预期因缺少 `NewRecentTaskReader` 编译失败。
- GREEN commit：`2e3eb00`；最小 service leaf 通过 focused dashboard test。
- 行为测试 commit：`bf8933b`；覆盖 exact limit、短列表、provider 顺序、完整九字段、nullable `NodeID`、opaque payload，以及 items+error 的 error/cause identity。
- Actual changed paths：`internal/controller/dashboard/recent_tasks.go`、`internal/controller/dashboard/recent_tasks_test.go`、本文件、`docs/pm/PM09/README.md`。
- 验证：`go test ./internal/controller/dashboard`、`go test ./internal/controller/dashboard ./internal/controller/tasks`、`go build ./internal/controller/dashboard` 均通过；`gofmt -d`、`git diff --check` 与 exact four-path allowlist 均通过。`go test ./...` 仅因 UID 0 下既有的 `internal/node/ipc/common/TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 失败，非本任务路径或调用链；其余 packages 通过。
- PR：[#1115](https://github.com/wcyws/xui/pull/1115)，标题含 `[PM09][C28-F04]`，关联 `Closes #1114` 与 PM tracking `#805`；PR branch exact head 在最终 handoff 核验中记录。
- PM 验收：fixed-head Standards 与 Spec 双轴 PASS；PM 独立 fresh 重跑 focused/affected tests、dashboard build、`git diff --check` 与 exact four-path allowlist 均通过。
- 债/阻塞：无。
