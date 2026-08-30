# Worker Task — N03-F02 MigrateStateDB(db)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 状态：Worker complete；待 PM 按固定证据接手
- Function ID：`N03-F02`（2 points）
- PM / tracking issue：PM01 / #21
- Worker issue：#57
- 基线：`18b1cae9022f650b59bbd0722810507151049b72`

## 目标与冻结接口

实现：

```go
func MigrateStateDB(db *sql.DB) (MigrationReport, error)
```

`MigrationReport` 表达本次 `Applied` migration 的 version/name 与 `CurrentVersion`；重复执行时 `Applied` 为空。PM01 的 `internal/node/state/core` 与 `migrations/node/core` 唯一拥有 Node `state.db` migration metadata，与 Controller migration 完全独立；Node 不得 import Controller。

最小真实 v1 只创建：

```sql
CREATE TABLE schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE node_meta (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

v1 稳定名为 `create_node_meta`。本切片不写默认数据。

## 行为与边界

- nil/closed DB 返回稳定 Node 命名空间错误并保留底层 cause。
- migration definitions 在任何写入前完成校验。
- 每项 schema change 与对应版本记录必须在同一事务内提交；失败不记录版本且可重试。
- 相同 version/name 幂等跳过；相同 version/different name 返回 conflict。
- 未来领域 PM 只贡献显式 migration definitions；禁止第二套 metadata/runner、全局 registry 或 `init()` 自注册。
- 可参考 Controller runner 的排序、事务和 report 行为，但不得复用其 runner 或 imports；错误码和 imports 必须独立。
- Reference：无。

允许路径：

- `internal/node/state/core/**`
- `migrations/node/core/**`
- 本 Worker handoff 文件

禁止路径与范围：

- Controller、`migrations/controller/**`
- Node 领域 state/migrations
- `internal/node/agent/**`、Xray
- `go.mod`、`go.sum`
- N03-F03/F04/F05、RunAgent、GetMeta/SetMeta
- slots、traffic、certificate、event、task 表或任何其他领域表

## TDD 与完成证据

测试必须覆盖：fresh DB 精确只有 `schema_migrations` 与 `node_meta`；首次 `Applied` v1/current 1；二次 no-op；关闭重开后版本和手工 `node_meta` 数据保持；同 version/different name conflict；故障 migration 的 schema 与 metadata 同时 rollback 且可重试；nil/closed DB cause；无领域表。

Worker fresh 执行并在 handoff 记录：

```text
gofmt -l <owned Go files>
git diff --check
go test -count=100 ./internal/node/state/core/... ./migrations/node/core/...
go test -race -count=1 ./internal/node/state/core/... ./migrations/node/core/...
go vet ./...
go test -count=1 ./...
git diff --name-only <base>...HEAD
```

Worker 只提交代码、测试与本文件 handoff；不改 PM README，不 push、不建 PR、不关闭 issue。若冻结接口或允许路径不足，停止并向 PM 汇报。

## Worker handoff

### 固定 commits（按 TDD 顺序）

1. `692837e` — red tests：冻结 `MigrateStateDB` 公共 seam 的 v1、幂等、重开持久化、冲突、事务回滚/重试、nil/closed cause 行为。
2. `61dab29` — implementation/green：新增 Node 独立 migration definitions、report/error 类型和事务 runner。
3. 本 handoff 文档所在 commit — handoff：记录最终验证、路径审计和剩余范围；完整 SHA 由 PM 从 Git 现场固定。

### 实现摘要

- `MigrateStateDB(db *sql.DB) (MigrationReport, error)` 在写入 metadata 前校验显式 definitions，按 version 排序并处理同 version/name 幂等与冲突。
- v1 稳定名为 `create_node_meta`，只创建 `schema_migrations` 与 `node_meta`；不写默认数据、不创建领域表。
- 每个 migration 的 `node_meta` schema change 与 `schema_migrations` version/name record 在同一事务中提交；失败 rollback 后可重试。
- nil/closed DB、metadata 读写、definition、conflict 和 migration failure 均使用 Node namespace error；底层 cause 保留在错误链中。
- Node metadata 只由 `internal/node/state/core` 与 `migrations/node/core` 拥有；没有 Controller import、第二 metadata/runner、全局 registry 或 `init()` 自注册。

### Fresh verification

在分支 `codex/pm01-n03-f02-issue-57`、起点 `a81cff7` 上执行：

```text
gofmt -l internal/node/state/core/*.go migrations/node/core/*.go
git diff --check
go test -count=100 ./internal/node/state/core/... ./migrations/node/core/...
go test -race -count=1 ./internal/node/state/core/... ./migrations/node/core/...
go vet ./...
go test -count=1 ./...
```

结果：全部成功；gofmt、diff check、vet 无输出且 exit 0；focused×100、focused race 和 full suite 均 exit 0。

### Path audit

实现 commit 相对起点 `a81cff7` 的变更仅为：

```text
internal/node/state/core/migrate.go
internal/node/state/core/migrate_test.go
migrations/node/core/metadata.go
```

本 handoff 只新增本任务文件自身；未修改 PM README、Controller、Node 领域 state/migrations、agent/xray、go.mod/sum 或 N03-F03/F04/F05。

### Remaining scope

- N03-F03 `WithStateTx`、N03-F04 `GetMeta`、N03-F05 `SetMeta` 及所有 Node 领域表仍未实现。
- PM 需现场核对上述三个 commit、允许路径和验证输出，再自行完成 review、README/issue 同步与后续 PR 流程。

## PM acceptance

- PM cherry-pick：Worker RED `692837e` → `9db8b65`；GREEN `61dab29` → `940222a`；handoff `9b7ecb1` → `70bbae2`。
- Standards review（固定点 `70bbae2`）：0 findings；Node-only ownership、命名/导出注释、错误链、单一 runner/metadata、无 registry/init 与依赖边界符合仓库约定。
- Spec review（固定点 `70bbae2`）：0 findings；冻结接口、v1 精确两表、首次/重跑 report、重开持久、version/name conflict、schema+metadata 同事务 rollback/retry、nil/closed cause 与禁止范围逐项满足。
- PM fresh verification：`gofmt -l internal/node/state/core/*.go migrations/node/core/*.go` 无输出；`git diff --check` 通过；focused ×100、focused race、`go vet ./...`、`go test -count=1 ./...` 全通过。
- 允许路径审计：相对 `18b1cae` 仅修改 `internal/node/state/core/**`、`migrations/node/core/**` 与 `docs/pm/PM01/**`；未修改 Controller、Node 领域 state/migrations、agent/xray、go.mod/sum 或相邻 Function。
- 未实现：N03-F03/F04/F05、RunAgent、GetMeta/SetMeta、默认数据与 slots/traffic/certificate/event/task 表；不自动启动后续函数。
- GitHub：非 Draft Ready PR #58 已创建；Worker issue #57 由 PR 合并时关闭，PM tracking #21 保持开放；PM 不合并。
