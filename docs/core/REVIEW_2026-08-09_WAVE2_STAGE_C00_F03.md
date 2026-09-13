# Wave 2 下一切片复核：C00-F03 RunControllerMigrations（2026-08-09）

## 结论

从精确代码与 catalog 基线 `d153286d2627d1c4e1d072d8bb635c0e546bfbbe` 唯一启动 **PM00 `C00-F03 RunControllerMigrations(db)`**。PM00 创建一个 Worker，只实现这个既有 3-point Function：在 `internal/controller/app` 显式聚合当前唯一真实 Controller 领域 provider `migrations/controller/credentials.Definitions()`，再消费既有 `C01-F01` Migrator。

这是首次可证明的 non-empty Controller migration composition，不是空列表、SQL seed、全局 registry、领域 `init()` 自注册或第二套 migration runner。它仍是 catalog 冻结的 **db-only composition-root seam**：不打开/关闭 DB，不新增可配置 provider/config 参数（`context.Context` 仅为调用期 plumbing），不创建 Controller process entrypoint，不构造 Repository/SecretCodec/SSH，也不声称 Credential、Node onboarding 或 Controller 启动闭环。


## 唯一 Function、owner 与冻结接口

- Function：`C00-F03 RunControllerMigrations(db)`，既有 3 points。
- PM/interface owner：**PM00**；implementation owner：**Worker**；active Worker unit：`C00-F03`。
- 落盘路径：`internal/controller/app`。PM00 app composition root是唯一 aggregator；credentials migration schema仍由 PM02拥有，PM00只消费其 public `Definitions()`。
- 冻结 Go seam保持 catalog 的 db-only composition依赖；与既有 C00-F02 一样，`context.Context`只是调用期取消/诊断 plumbing，不是可注入 migration provider，也不修改 catalog logical input：

```go
func RunControllerMigrations(ctx context.Context, db *sql.DB) (storecore.MigrationReport, error)
```

- implementation在调用 C01-F01 前构造 fresh local definitions slice，并显式追加 `credentialmigrations.Definitions()...`。当前必须恰好 non-empty且包含 `(2001, create_ssh_credentials)`；未来领域 provider只在这个 composition root显式追加。
- 不引入 `MigrationProvider` interface、variadic provider、global mutable slice、registry或动态发现。一个真实 provider不需要先造扩展框架。
- Function把 caller传入的原始 context（包括 nil）原样传给现有 Migrator；只允许为 nil-context日志临时使用 `context.Background()`，不得用它执行 migration或吞掉 process cancellation，也不把 context/definitions保存到全局状态。

## 错误、幂等与副作用

- 每次调用在迁移前发出 `APP_DB_MIGRATION_START`；成功后才发出 `APP_DB_MIGRATION_DONE`，并只记录安全的 applied count/current version。失败不得误发 DONE。nil context只可临时以 `context.Background()`供 logger使用，传给 Migrator的原始 ctx仍须为 nil，不能把 invalid调用偷偷变成可执行迁移。
- C00-F03不解析、降级、重包或替换 C01-F01错误，逐类保持当前真实分类：nil ctx/db为 `CodeMigrationInvalid` `DomainError`；pre-canceled ctx原样返回 `context.Canceled` / `DeadlineExceeded`；closed DB或 metadata读写失败为 `CodeMigrationMetadata` `DomainError`并保留 cause；已记录 version/name不一致为 `CodeMigrationConflict`；schema/begin/up/record/commit失败为 `*core.MigrationError`，其内包装 `CodeMigrationFailed`并保留 version/name与底层 cause。所有既有 `errors.Is/errors.As`链必须可见。
- 不新增未在原始合同冻结的 app failure code；事件仅用于 lifecycle可观测性，稳定错误分类继续由唯一 Migrator负责。
- 首次成功副作用仅为 Migrator创建 `schema_migrations`、应用 version 2001 `ssh_credentials`并写一条 metadata；不插入 credential row。相同 DB重跑返回 `len(Applied) == 0`、`CurrentVersion == 2001`，保留既有 nil/empty report语义且 schema/metadata不变。
- C00-F03不是 replay command、不是 schema repair。预建冲突 table、同 version异名 metadata或 provider SQL失败必须失败并保留现状，不以 `IF NOT EXISTS` 或 seed掩盖漂移。
- DB由 caller拥有；无论成功或失败都不得 open、Health、close、重连或改 busy-timeout/WAL。不得构造 transaction runner、Repository或任何业务服务。

## 允许与禁止路径

允许产品路径：

- `internal/controller/app/**`，只用于 C00-F03及其 focused/integration tests；
- PM00 Worker note与 `docs/pm/PM00/README.md` 状态，由后续 PM/Worker维护。

禁止：

- `cmd/xpanel-controller/**`、C00-F01/F02/F04..F08、HTTP/router/task runtime；
- `internal/controller/store/core/**`、`migrations/controller/core/**`、`go.mod/go.sum`；
- 修改 `migrations/controller/credentials/**`、credentials Repository/entity/codec，或新增其他领域 migration；
- Node/Client/Draft/SSH/Xray/Slot/Bundle路径；
- 空 definitions、SQL seed、fake provider、global registry、`init()` registration、第二套 schema metadata/runner/DB lifecycle、动态 plugin/DI框架。

## Acceptance

1. TDD RED证明 `app.RunControllerMigrations` 不存在；GREEN只在 app层显式消费真实 `credentialmigrations.Definitions()`与既有 `core.NewMigrator`。
2. 使用真实 `OpenControllerDB` 打开临时 Controller SQLite，再调用 C00-F03；首次 report精确包含一条 `(2001, create_ssh_credentials)`、`CurrentVersion == 2001`，DB中只新增 `schema_migrations`与`ssh_credentials`且 credentials row count为0。
3. 由 external `app_test` package充当 synthetic caller boundary，执行 `OpenControllerDB -> RunControllerMigrations -> C01-F01 -> credentials Definitions`；关闭并重开 DB 后再次调用，report满足 `len(Applied) == 0`、`CurrentVersion == 2001`，不额外规范化 nil/empty，metadata精确一行、schema不变。这满足当前 public app seam的 caller-boundary integration，但不是 catalog actor所指的真实 process entrypoint完成证据；production caller仍是明确 remaining gate。
4. exact error acceptance：nil context/DB分别为 `CodeMigrationInvalid`；pre-canceled context原样可 `errors.Is(context.Canceled)`且零写；closed DB为 `CodeMigrationMetadata`并保留 driver cause；version 2001已记录异名为 `CodeMigrationConflict`；预建冲突 `ssh_credentials` 为 `*core.MigrationError` wrapping `CodeMigrationFailed`与 schema cause。schema冲突失败可以留下唯一 runner拥有的空 `schema_migrations` table，但不得写 version 2001 metadata，不 seed/repair/删除旧对象。
5. 以可捕获 logger验证每次调用 START恰好一次；DONE只在成功时恰好一次，且 diagnostics不含 SQL、ciphertext、credential字段或DB内容。
6. 定向依赖审计证明 `app` 显式 import credentials migration provider；领域 provider不反向 import app，不出现 registry、`init()`或第二个 migration runner。产品 diff只在允许路径。
8. PM/PR交接明确只完成 C00-F03 composition。Controller entrypoint/config/build/start、C01-F58/C04-F04、C04-F01、Node endpoint/repository、SSH与用户可见 REST均仍未完成；不得把 provider存在或 table可创建误报为产品闭环。
