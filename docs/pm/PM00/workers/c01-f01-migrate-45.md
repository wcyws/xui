# C01-F01 `Migrate(ctx)` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：建立 Controller SQLite 唯一 migration core。

包含的 Function IDs：`C01-F01`（仅此一个 Function）。

目标：让 PM02、PM04、PM17 后续只贡献各自领域 migration 定义，不自建
`schema_migrations`、runner、DB lifecycle 或 SQLite driver policy。

输入/输出与调用接口：显式注入 `*sql.DB` 与 migration 列表；每项 migration
具有稳定正整数 `version`、`name` 和在 `*sql.Tx` 上执行的 `up` function；
`Migrate(ctx)` 按版本应用未应用项并返回 `MigrationReport`（applied/current
version）。

主要代码路径：

- `internal/controller/store/core/**`
- `migrations/controller/core/**`
- `go.mod` / `go.sum` 仅用于 `modernc.org/sqlite@v1.54.0`

行为与边界：

- core 唯一拥有 migration metadata table，不反向 import 领域包；
- 重跑幂等，重复/非法 version 在任何写入前失败；
- 每项 migration 与版本记录在同一事务中提交，失败回滚当前项，并保留
  version/name/cause；
- 尊重 context cancellation，关闭重开后版本持久；
- 不实现 C01-F02、C00-F02、C00-F03、领域 schema、领域 store、down migration、
  backup/restore 或 Task。

Reference：无；仅依据 `docs/core/ARCHITECTURE.md`、C01-F01 catalog contract、
`database/sql` 与 `modernc.org/sqlite@v1.54.0` 官方文档。

完成证据：临时 SQLite 首次按序应用、no-op 重跑、失败项回滚、重复 version
拒绝、关闭重开后版本持久；`gofmt`、`git diff --check`、focused tests、target
`go vet`、`go test ./... -count=1`。

GitHub：PM00 tracking issue [#17](https://github.com/wcyws/xui/issues/17)；
Worker issue [#45](https://github.com/wcyws/xui/issues/45)。

分支：`codex/pm00-c01-f01-migrate-45`。

PM 集成：Ready PR [#46](https://github.com/wcyws/xui/pull/46)，关联 tracking #17
并在合入时关闭 Worker issue #45；PM 不自行合并。

实现状态：Worker 提交 `7782ec7e99a53eb0d6d2732cb32e5bba0614a2bb`
已由 PM 现场接受；Worker 按任务要求未 push、未创建 PR、未合并。

已交付接口：`core.NewMigrator(db, migrations).Migrate(ctx)`；报告含本次
`Applied` 记录和 `CurrentVersion`，失败通过 `*core.MigrationError` 保留
version/name，并沿错误链保留 PM00 DomainError 与原始 cause。core-owned
metadata table 为 `schema_migrations(version, name, applied_at)`。

验证命令：

- `gofmt -w internal/controller/store/core/*.go migrations/controller/core/*.go`
- `git diff --check`
- `go test -count=1 ./internal/controller/store/core`
- `go vet ./internal/controller/store/core`
- `go test -race -count=1 ./internal/controller/store/core`
- `go test -count=1 ./...`

上述命令均通过。风险/技术债：`Up` seam 是 `func(*sql.Tx) error`，runner
在调用前后检查 context；长时间运行且不自行使用 context 的 Up 函数无法被
runner 强制中断，后续若需要可在 PM-owned contract 中增加 context-aware seam。

PM 接受证据：完整审查指定 baseline `e3767170860b50ec5eb643b4d72a02562a9eef88`
到 Worker HEAD 的 diff 与允许路径；第一轮 Standards review 发现 Worker 提前修改
PM-owned README，已由同一 Worker amend 撤回；最终 Standards/Spec 均为 0 finding。
PM 新鲜重跑 `gofmt`、`git diff --check`、focused test、core/metadata vet、focused
race test 与 `go test -count=1 ./...`，全部通过。
