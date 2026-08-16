# N03-F03 — WithStateTx(fn)

任务：实现 Node state core 的 `WithStateTx(db *sql.DB, fn func(*sql.Tx) error) error`。

包含的 Function ID：N03-F03（仅此一项）。

目标与接口：

- 复用 caller-owned `*sql.DB`；不打开、迁移、关闭数据库，不新增 schema。
- 成功路径严格为 begin → callback → commit。
- begin、callback、commit 失败返回稳定的共享 `DomainError` 风格 Node transaction diagnostic，并保留 primary cause。
- callback 失败时显式回滚；若 rollback 自身真实失败，保留 callback primary failure 并附带 rollback cause。commit 失败直接保留真实 commit cause；`database/sql`/driver 已终止该 transaction，不再对 commit failure 调用 `Rollback()`。
- 成功或失败后 caller-owned DB 继续可用。

主要代码路径：`internal/node/state/core`；允许的文档路径仅为本任务 note 与 PM01 README 状态修正。

直接调用边：未来 `N08-F04 → N03-F03`。本任务不实现、检查或猜测 N08-F04，不读写 PM08 owned paths。

完成证明：focused tests 覆盖 success/atomic visibility、callback failure rollback 与 `errors.Is`/`errors.As`、可复现 SQLite commit failure 与 no partial write、commit error 不含 synthetic `sql.ErrTxDone`、caller-owned DB 可继续使用；另行运行 `gofmt`、`git diff --check` 和允许路径审计。不得运行 full suite、coverage/security、Reference 调研，或实现 migration/schema/policy/其他 Function。

Git：Worker task/session `01a00915-6820-75e1-aadb-5dbcd852a42d`；branch `codex/pm01-n03-f03-with-state-tx`；PM tracking issue `#21`；Function Issue `#595`；PR `#596`（OPEN、非 Draft、未合并）；code head `00907be07e715e4485d3a0e32241da55330ef7b6` 已由 PM01 接受（Standards 0 / Spec 0），Ready for Supervisor independent re-gate。

当前证据（code head `00907be07e715e4485d3a0e32241da55330ef7b6`）：`go test ./internal/node/state/core -run '^TestWithStateTx_' -count=1` 通过 5 tests；`go test ./internal/node/state/core -run '^TestWithStateTx_CallbackRollbackFailureRetainsBothCauses$' -count=20` 通过；包含真实 `*sql.Tx` rollback failure、callback sentinel 与 `sql.ErrTxDone` 双重 `errors.Is`、exact `event=NODE_STATE_TX` / `phase=callback` 和 caller-owned DB 可用性；`gofmt -l tx.go tx_test.go` 无输出，`git diff --check` / allowlist PASS；PM fixed-head review 为 Standards 0 / Spec 0。

Ready handoff：PR #596 交 Supervisor independent re-gate；PM 不 merge/close PR/Issue，也不启动下一个 Function。
