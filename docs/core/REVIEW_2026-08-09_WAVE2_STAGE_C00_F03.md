# 技术合同：C00-F03 RunControllerMigrations（2026-08-09）

## 冻结接口

- Function：`C00-F03 RunControllerMigrations(db)`，既有 3 points。
- 落盘路径：`internal/controller/app`。PM00 app composition root是唯一 aggregator；credentials migration schema仍由 PM02拥有，PM00只消费其 public `Definitions()`。
- 冻结 Go seam保持 catalog 的 db-only composition依赖；与既有 C00-F02 一样，`context.Context`只是调用期取消/诊断 plumbing，不是可注入 migration provider，也不修改 catalog logical input：

```go
func RunControllerMigrations(ctx context.Context, db *sql.DB) (storecore.MigrationReport, error)
```

- 调用 C01-F01 前构造 fresh local definitions slice，在 `internal/controller/app/migrations.go` 显式追加各领域 `Definitions()`；不通过外部 provider 参数或动态发现改变聚合。
- 不引入 `MigrationProvider` interface、variadic provider、global mutable slice、registry或动态发现。
- Function把 caller传入的原始 context（包括 nil）原样传给现有 Migrator；只允许为 nil-context日志临时使用 `context.Background()`，不得用它执行 migration或吞掉 process cancellation，也不把 context/definitions保存到全局状态。

## 错误、幂等与副作用

- 每次调用在迁移前发出 `APP_DB_MIGRATION_START`；成功后才发出 `APP_DB_MIGRATION_DONE`，并只记录安全的 applied count/current version。失败不得误发 DONE。nil context只可临时以 `context.Background()`供 logger使用，传给 Migrator的原始 ctx仍须为 nil，不能把 invalid调用偷偷变成可执行迁移。
- C00-F03不解析、降级、重包或替换 C01-F01错误，逐类保持当前真实分类：nil ctx/db为 `CodeMigrationInvalid` `DomainError`；pre-canceled ctx原样返回 `context.Canceled` / `DeadlineExceeded`；closed DB或 metadata读写失败为 `CodeMigrationMetadata` `DomainError`并保留 cause；已记录 version/name不一致为 `CodeMigrationConflict`；schema/begin/up/record/commit失败为 `*core.MigrationError`，其内包装 `CodeMigrationFailed`并保留 version/name与底层 cause。所有既有 `errors.Is/errors.As`链必须可见。
- 不新增未在原始合同冻结的 app failure code；事件仅用于 lifecycle可观测性，稳定错误分类继续由唯一 Migrator负责。
- 成功由唯一 Migrator 创建 `schema_migrations`、应用领域 migrations 并记录 metadata；不插入业务数据。相同 DB 重跑 `len(Applied) == 0`，保留既有 nil/empty report 语义且 schema/metadata 不变。
- C00-F03不是 replay command、不是 schema repair。预建冲突 table、同 version异名 metadata或 provider SQL失败必须失败并保留现状，不以 `IF NOT EXISTS` 或 seed掩盖漂移。
- DB由 caller拥有；无论成功或失败都不得 open、Health、close、重连或改 busy-timeout/WAL。不得构造 transaction runner、Repository或任何业务服务。

## Acceptance

1. app 层显式消费真实领域 `Definitions()` 与既有 `core.NewMigrator`。
2. 使用真实 `OpenControllerDB` 打开临时 Controller SQLite，再调用 C00-F03；report 与已聚合 migrations 一致，不插入业务数据。
3. external `app_test` 调用 `OpenControllerDB -> RunControllerMigrations -> C01-F01 -> domain Definitions`；关闭并重开 DB 后再次调用，`len(Applied) == 0`，metadata/schema 不变。
4. exact error acceptance：nil context/DB分别为 `CodeMigrationInvalid`；pre-canceled context原样可 `errors.Is(context.Canceled)`且零写；closed DB为 `CodeMigrationMetadata`并保留 driver cause；version 2001已记录异名为 `CodeMigrationConflict`；预建冲突 `ssh_credentials` 为 `*core.MigrationError` wrapping `CodeMigrationFailed`与 schema cause。schema冲突失败可以留下唯一 runner拥有的空 `schema_migrations` table，但不得写 version 2001 metadata，不 seed/repair/删除旧对象。
5. 以可捕获 logger验证每次调用 START恰好一次；DONE只在成功时恰好一次，且 diagnostics不含 SQL、ciphertext、credential字段或DB内容。
6. 定向依赖审计证明 `app` 显式 import credentials migration provider；领域 provider不反向 import app，不出现 registry、`init()`或第二个 migration runner。
