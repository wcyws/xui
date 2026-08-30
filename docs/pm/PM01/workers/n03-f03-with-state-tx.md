# N03-F03 — WithStateTx(fn)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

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

Git：Worker task/session `01a00915-6820-75e1-aadb-5dbcd852a42d`；PM tracking issue `#21` 保持 OPEN；Function Issue `#595` 已 CLOSED completed；PR `#596` 已于 2026-08-16T07:23:09Z MERGED，merge commit `84b9e6f013fbbca5b371f21272b3258927c725da`。accepted code head `4aab7a8a101d9146f5919f3ea7e5431bcd82ec81`；final head `b0c560cb722ed2cff922c140025fab077fc87e2b`。

最终证据：PM fixed-head review 与 Supervisor terminal independent gate 均为 Standards 0 / Spec 0；merged-main `go test ./internal/node/state/core -run '^TestWithStateTx_' -count=1 -v` PASS 6/6。交付包含 success/atomic visibility、callback rollback 与双重 cause、commit failure/no partial write、caller DB reuse，以及 callback panic rollback + 原 panic identity。

生命周期 closeout：Worker task 已归档；其最后一次 PM 验收为 clean，归档后 exact worktree `/home/capi/.codex/worktrees/1110/xui` 已由 Codex 自动回收；本地 feature branch `codex/pm01-n03-f03-with-state-tx` 在确认 final head 为 merged `origin/main` 祖先后删除。PM docs-only closeout PR #597 为 OPEN Ready、非 Draft、未合并；无剩余 Worker/branch/worktree，PM 不启动下一 Function。
