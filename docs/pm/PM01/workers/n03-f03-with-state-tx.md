# N03-F03 — WithStateTx(fn)

任务：实现 Node state core 的 `WithStateTx(db *sql.DB, fn func(*sql.Tx) error) error`。

包含的 Function ID：N03-F03（仅此一项）。

目标与接口：

- 复用 caller-owned `*sql.DB`；不打开、迁移、关闭数据库，不新增 schema。
- 成功路径严格为 begin → callback → commit。
- begin、callback、commit 失败返回稳定的共享 `DomainError` 风格 Node transaction diagnostic，并保留 primary cause。
- 事务失败时回滚；rollback 自身失败时保留 primary failure，并附带 rollback cause。
- 成功或失败后 caller-owned DB 继续可用。

主要代码路径：`internal/node/state/core`；允许的文档路径仅为本任务 note 与 PM01 README 状态修正。

直接调用边：未来 `N08-F04 → N03-F03`。本任务不实现、检查或猜测 N08-F04，不读写 PM08 owned paths。

完成证明：focused tests 覆盖 success/atomic visibility、callback failure rollback 与 `errors.Is`/`errors.As`、可复现 SQLite commit failure 与 no partial write、caller-owned DB 可继续使用；另行运行 `gofmt`、`git diff --check` 和允许路径审计。不得运行 full suite、coverage/security、Reference 调研，或实现 migration/schema/policy/其他 Function。

Git：Worker task/session `01a00915-6820-75e1-aadb-5dbcd852a42d`；branch `codex/pm01-n03-f03-with-state-tx`；PM tracking issue `#21`；Function Issue `#595`；PR `#596`（OPEN、非 Draft、未合并）。

当前证据：`go test ./internal/node/state/core -run 'TestWithStateTx' -count=1 -v` 通过 4/4；覆盖 begin failure、success/atomic visibility、callback rollback with `errors.Is`/`errors.As`、deferred-FK commit failure/no partial write/DB reuse。
