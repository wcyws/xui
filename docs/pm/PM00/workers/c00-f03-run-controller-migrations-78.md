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

## Worker 状态与交接

- 状态：Implementation complete；Ready PR [#79](https://github.com/wcyws/xui/pull/79) 已创建。PM fixed-head review [#4889635103](https://github.com/wcyws/xui/pull/79#pullrequestreview-4889635103) 提出 3 个 P2 remediation，当前由同一 Worker 修复，不由 Worker 合并。
- Commits：
  - `630d05929df81f73578dbc38290a12b6baacdc36` — tests-only RED contract。
  - `81a40270fd438823732c8ed6e54e6284268f1334` — GREEN app implementation。
- 当前 PR：[#79](https://github.com/wcyws/xui/pull/79)（non-Draft，base `main`）；不得由 Worker 合并。
- 原 fixed-head fresh verification：
  - `go test ./internal/controller/app`
  - `go test -count=100 ./internal/controller/app -run 'TestRunControllerMigrations_'`
  - `go test -race ./internal/controller/app -run 'TestRunControllerMigrations_'`
  - `gofmt`、`git diff --check`

## Remaining gates

- 待完成：同一 Worker remediation commit 的 focused tests、PM fixed-head review/verification、PM review resolution 与最终 merge；PR/branch 已创建并已 push，不再列为 remaining gate。
- 本切片不完成 `cmd/xpanel-controller` process entrypoint/config/build/start、C01-F58/C04-F04、C04-F01、Node endpoint/repository、SSH 或用户可见 REST；不得声称 Controller startup 或产品闭环已完成。
