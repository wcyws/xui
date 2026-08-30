# C01-F02 — Controller transaction runner

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 任务：C01-F02 `WithTx(ctx, fn)`，2 points，Implementation owner = Worker / WP-PM00-002。
- 目标：为未来 Controller repository 提供唯一事务策略；consumer 只提交事务函数，不复制 `BeginTx` / `Commit` / `Rollback`。
- GitHub：PM tracking [#17](https://github.com/wcyws/xui/issues/17)，Worker issue [#52](https://github.com/wcyws/xui/issues/52)，Ready PR [#53](https://github.com/wcyws/xui/pull/53)。
- 允许路径：`internal/controller/store/core/**` 与本任务文件；Worker 不修改 PM README。
- Reference：无；使用现有 `database/sql`、`log/slog`、PM00 core/error 约定与已固定 SQLite driver。

## PM 冻结接口与行为

- `NewTransactor(db *sql.DB) *Transactor`
- `(*Transactor).WithTx(ctx context.Context, fn func(*sql.Tx) error) error`
- `*sql.DB` 仅由构造函数显式注入；本切片不增加调用图，不修改现有 Migrator 或 Health seam。
- nil context、已取消 context、nil receiver/database/function 必须在 `BeginTx` 前失败；context cancellation/deadline 保持可由 `errors.Is` 观察。
- 每次调用最多 `BeginTx` 一次，不重试，也不把嵌套事务藏在 runner 内。
- 只有 fn 返回 nil 才尝试 commit；fn 错误必须 rollback 并保留原 cause；rollback 也失败时用 Go error chain 同时保留两者。
- begin/commit 失败必须可观察；commit 失败后不得报告成功或自行重试。
- fn panic 时先尝试 rollback，再原样继续 panic；不得吞掉、包装或改写 panic value。
- 不新增稳定错误码。参数和 begin/commit 边界使用普通 wrapping error；fn cause 保持 `errors.Is` / `errors.As` 可达。
- 复用标准库 `log/slog`，每次已进入 runner 的调用记录唯一非空 `tx_id` 与单调耗时 `duration`；不新建跨模块 logging framework，不新增 catalog 外 event/error code。日志不得改变事务结果。

## TDD 与完成证据

- 临时文件 SQLite 证明 success commit、fn error rollback、唯一约束错误、not-found/原 cause、关闭重开后持久化。
- 受控 DB/driver seam 覆盖 begin failure、commit failure、rollback failure、panic rollback/repanic，以及 nil/canceled context、nil runner/database/function。
- 验证 context cancellation 在 begin、fn 返回和 commit 边界可见；不得把 cancellation 改成成功。
- fresh gate：`gofmt`、`git diff --check`、focused `-count=100`、focused race、`go vet ./...`、`go test -count=1 ./...`、允许路径审计、`go.mod` / `go.sum` 零差异。

## 不在本任务

app/DB open、migration/schema、领域 repository、Node、HTTP/UI、`go.mod` / `go.sum`、C00-F03、C01 其他函数、重试、嵌套事务抽象、跨模块日志框架。

## Worker 状态

- 状态：Accepted — final Standards/Spec review 0 findings
- Worker branch：`codex/pm00-c01-f02-withtx-52`
- Worker task/thread：`019fe055-8857-7bf0-8b59-297d68dd3904`
- Commits：
  - `771ac959c4664e486d772e5f2639f661b2dd81cc` — tests-only RED contract and controlled driver seams
  - `a519506ec30bb231676168e7e09e9ee1ac4530f0` — `NewTransactor` / `WithTx` implementation
  - `c8aed9c5c3984cc70ca7d94ef9355e4bd7b84da3` — Worker handoff and fixed Worker HEAD
- 固定 review commit：Worker `c8aed9c5c3984cc70ca7d94ef9355e4bd7b84da3`；cherry-pick 后 PM `63d42187e56743cd27d6e861174afa780bb6ede4`
- Standards/Spec findings：PM 依次完成两次隔离评审；Standards 0 findings，Spec 0 findings
- Fresh verification：
  - focused `go test ./internal/controller/store/core -run '^TestTransactor_' -count=100` — pass
  - focused `go test -race ./internal/controller/store/core -run '^TestTransactor_' -count=1` — pass
  - `gofmt` and `git diff --check` — pass
  - `go vet ./...` — pass
  - `go test -count=1 ./...` — pass
- Path audit：kickoff-to-HEAD names only `internal/controller/store/core/transactor.go` and `internal/controller/store/core/transactor_test.go`; `go.mod` / `go.sum` zero diff. This handoff update is the only additional allowed path.
- PM fresh verification：focused ×100、focused race、`go vet ./...`、`go test -count=1 ./...`、gofmt/diff check、允许路径和 `go.mod` / `go.sum` 零差异均通过。
- Known limitations：none known; no push, PR, issue close, PM README, app/DB open, migration, repository, Node, HTTP/UI, or dependency-file changes.
