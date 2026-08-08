# Worker Task — N03-F02 MigrateStateDB(db)

- 状态：PM kickoff；待唯一独立 Worker task 实现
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

待 Worker 填写固定 commits、实现摘要、fresh verification、路径审计和剩余范围。

## PM acceptance

待 PM 固定 commit 顺序执行 Standards/Spec 两轴评审、返修闭环、fresh 全验、文档/issue 同步与 Ready PR。
