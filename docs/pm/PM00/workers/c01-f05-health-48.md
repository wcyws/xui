# C01-F05 — Controller DB Health(ctx)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 任务：C01-F05 `Health(ctx)`
- 目标：为后续 C00-F02 提供唯一的 Controller SQLite 健康检查 seam。
- 包含的 Function IDs：仅 C01-F05。
- 输入/输出与调用接口：`NewHealthChecker(db *sql.DB) *HealthChecker`；`Health(ctx context.Context) (DBHealth, error)`；成功返回 WAL 与正数 busy timeout 的准确状态。
- 主要代码路径：`internal/controller/store/core/**`。
- 需要保持的错误行为：稳定码 `controller.db_unhealthy`，`phase=ping|journal_mode|busy_timeout|read_write`，保留 cause 与 context cancellation/deadline。
- Reference 文件：无；本切片不读外部 Reference。
- 完成后如何证明行为：临时文件 SQLite happy path、无 schema/业务数据残留、未配置 WAL/零 timeout/只读/已关闭 DB 失败、取消 context 不执行探针、重开可检查，以及 gofmt、diff check、focused、race、vet、全量测试。
- GitHub PM issue / Worker issue：[#17](https://github.com/wcyws/xui/issues/17) / [#48](https://github.com/wcyws/xui/issues/48)。
- 允许的临时变通和后续技术债：无。C00-F02 后续负责打开 DB、配置 WAL/busy timeout、调用 Health，并在失败时关闭 DB；不得复制 Health SQL。C00-F03 仅消费 C01-F01；C01-F02 必须在业务 Repository 前单独完成。
- 不在本任务处理：C01-F02、C00-F02、C00-F03、DB lifecycle、领域 schema/migration/repository、重试、监控、Dashboard adapter、依赖变更。

## Worker 状态

- 状态：Accepted — Standards/Spec final review 0 findings
- 分支：`codex/pm00-c01-f05-health-48`
- Worker commits：`45a5aa56f86629a11cd8a0f0c58bb1714f8c7813`，finding 修正 `c71bbba582b19d20205ea8d5c9c93e38aed111e6`
- PM commits：实现 `22757e4`，finding 修正 `01384d9`
- PR：Ready [#49](https://github.com/wcyws/xui/pull/49)，不由 PM 合并

## 实现与边界

- `DBHealth`、`HealthChecker`、`NewHealthChecker` 和 `Health(ctx)` 均位于 `internal/controller/store/core/health.go`。
- `Health(ctx)` 只使用注入的 `*sql.DB`，在同一个保留 `*sql.Conn` 上依次完成 ping、`PRAGMA journal_mode`、`PRAGMA busy_timeout` 和可回滚的主库读写探针。
- 成功条件固定为 `Ready=true`、`JournalMode=wal`、`BusyTimeoutMS>0` 且读写探针成功；探针在事务中写入/读取 `user_version` 后 defer rollback，不创建表、不触碰 `schema_migrations` 或业务数据。
- 所有失败使用 `controller.db_unhealthy`，并携带 `phase=ping|journal_mode|busy_timeout|read_write`；原始 cause 保留，取消/超时可由 `errors.Is` 观察。
- 未引入全局 DB、单例、重试、监控、Dashboard adapter、迁移或依赖变更。

## 验证证据

- TDD focused RED：实现缺失时 `go test ./internal/controller/store/core -run 'TestHealthChecker' -count=1` 因缺少公开 seam 编译失败。
- TDD GREEN：同一 focused test 通过；重复 `-count=100` 通过。
- `go test -race ./internal/controller/store/core -run 'TestHealthChecker' -count=1` 通过。
- `go vet ./internal/controller/store/core` 通过。
- `go test ./internal/controller/store/core -count=1` 与 `go test -count=1 ./...` 通过。
- 回归覆盖 cause 本身为其他 `DomainError` 时外层仍保持 `controller.db_unhealthy`，且 `errors.Is/As` 可观察 inner cause。
- 测试覆盖 WAL/busy timeout happy path、重开库、schema/business data 无残留、非 WAL、零 timeout、只读、已关闭 DB、nil 输入及取消/超时 context 不触发探针。
- PM 最终复评：Standards 0 findings；Spec 0 findings。
