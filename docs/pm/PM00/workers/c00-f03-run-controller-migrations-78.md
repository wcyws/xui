# C00-F03 — RunControllerMigrations

- 任务：`C00-F03 RunControllerMigrations(ctx, db)`，3 points；Implementation owner = Worker。
- GitHub：PM tracking [#17](https://github.com/wcyws/xui/issues/17)，Worker issue [#78](https://github.com/wcyws/xui/issues/78)。
- 基线：`83d86e4f5567a4b83f9ee536fbb00aa550824142`；分支：`pm00/c00-f03-run-controller-migrations`。
- 允许产品路径：`internal/controller/app/**`；本交接文件与 `docs/pm/PM00/README.md` 仅作状态同步。

## 冻结接口与行为

```go
func RunControllerMigrations(ctx context.Context, db *sql.DB) (storecore.MigrationReport, error)
```

- 每次调用构造 fresh local definitions，显式追加 `migrations/controller/credentials.Definitions()`，再调用 `storecore.NewMigrator(db, definitions).Migrate(ctx)`。
- caller 传入的 `ctx`（包括 nil）和 `db` 原样交给既有 Migrator；nil context 只在日志侧临时使用 `context.Background()`。
- 每次调用唯一记录 `APP_DB_MIGRATION_START`；仅成功调用记录 `APP_DB_MIGRATION_DONE`，DONE 只包含 `applied_count` 与 `current_version`。
- 不解析、重包或替换 Migrator 错误；不 open、Health、close、重连或修改 caller-owned DB；不新增 runner、registry、DI、seed 或入口进程。

## 实现与测试

- `internal/controller/app/migrations.go`：app composition seam、生命周期事件和安全诊断。
- `internal/controller/app/migrations_test.go`：external `app_test` caller-boundary coverage，含真实 `OpenControllerDB → RunControllerMigrations → close/reopen → rerun`、首次 `(2001, create_ssh_credentials)`、空 credential rows、幂等 metadata/schema、nil ctx/db、pre-cancel、closed DB、metadata name conflict、schema conflict、错误链和日志安全性。
- 首次真实 migration 只产生 `schema_migrations` 与 `ssh_credentials`，不写 credential row；重跑 `Applied` 为空且 `CurrentVersion == 2001`。
