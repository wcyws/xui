# N03-F03 WithStateTx

`WithStateTx(db *sql.DB, fn func(*sql.Tx) error) error` 复用 caller-owned DB；主流程 begin→callback→commit，不打开/迁移/关闭 DB。

begin/callback/commit failure 使用共享 DomainError 风格 Node transaction diagnostic 并保留 cause。callback 失败显式 rollback；rollback 失败同时保留 primary callback cause。commit failure 直接保留真实 cause，不再调用 Rollback 引入 synthetic sql.ErrTxDone。callback panic rollback 后保持原 panic identity。

验证来源：accepted code `4aab7a8a101d9146f5919f3ea7e5431bcd82ec81`，merge `84b9e6f013fbbca5b371f21272b3258927c725da`。`go test ./internal/node/state/core -run '^TestWithStateTx_' -count=1 -v` 6/6 通过，证明原子提交、rollback/双 cause、真实 commit failure 无 partial write 及 caller DB reuse。

交付来源：[PR #596](https://github.com/wcyws/xui/pull/596)。
