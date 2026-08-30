# C01-F61 `CredentialRepo.Delete` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#125](https://github.com/wcyws/xui/issues/125)（OPEN，等待 Supervisor review/merge）
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)（OPEN）
- Formal Worker task：`019fe671-b42c-7ea2-8d04-7191c8aa3e2f`
- Source task：`019fe66e-e8b1-72a3-a8b3-9f238c078143`
- Function：`C01-F61 CredentialRepo.Delete(ctx, credentialID)`，既有 2 points；没有新增 Function、points 或 active call edge
- Baseline：`origin/main@306f584dc016b664a89249b44f6700fd534399ff`
- Branch：`codex/pm02-c01-f61-credential-delete-125`
- Worktree：`/home/wcyws/.codex/worktrees/83bc/xui`
- Requested Worker model：`gpt-5.6-luna`，reasoning `max`
- Product commit：`25ac46e01086cb56a566662fafde539aef54960e`
- PR：[#126](https://github.com/wcyws/xui/pull/126)，OPEN、Ready、non-draft；正文含 `Closes #125` 与 `Refs #38`

## Scope and frozen seam

产品与测试改动严格限制在：

- `internal/controller/store/credentials/delete.go`
- `internal/controller/store/credentials/delete_test.go`

复用既有 `Repository`、caller-owned Controller DB、注入的 `TxRunner`、schema、
`validCredentialText` 验证和 structured `DomainError` conventions。`Delete` 在
transaction work 前验证 exact ID；合法输入恰好调用一次 `WithTx`，callback 恰好
执行一次参数化：

```sql
DELETE FROM ssh_credentials
WHERE id = ?
```

`RowsAffected()==0` 映射为 event `CREDENTIAL_REPO_DELETE` 下稳定的
`CodeNotFound`，不创建或改变其他行。成功只删除目标 ID，并通过真实
`Create -> Delete -> close/reopen -> Get` 证明持久化；begin、callback Exec 或
RowsAffected、commit causes 保持可观察，callback/commit failure 依赖既有 TxRunner
rollback boundary 保持原行。diagnostics/logging 只含 event、phase、credential_id，
不含 credential material。

没有实现或伪造 C04-F03、`CREDENTIAL_IN_USE`、credential reference lookup、
C02-F75、HTTP/router/process、migration/schema/entity/codec、Create/Get/Update/List、
PM00 core、catalog 或其他相邻 Function；Repository 不拥有 DB open/migrate/
health-check/close 生命周期。

## Test and verification evidence

The sole focused functional command was run exactly once and passed:

```text
go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1  PASS
```

`delete_test.go` directly covers real migration/Create/Get close-reopen persistence,
target-only deletion and non-target preservation, exact ID validation before transaction,
nil/typed-nil dependencies, not-found/no-row creation, one TxRunner call, begin/callback/
commit cause preservation with original-row rollback evidence, exact one-statement SQL and
credential-ID argument, RowsAffected cause preservation, caller-owned DB usability, and
secret-free diagnostics/logging. Touched Go files were formatted with `gofmt`.

Final non-functional handoff checks are limited to touched-file formatting, `git diff --check`,
the exact allowed-path audit, clean status, and equality of local branch, remote branch, and
PR head. The authoritative final delivery SHA is the value reported simultaneously by
`git rev-parse HEAD`, `git rev-parse origin/codex/pm02-c01-f61-credential-delete-125`, and
PR #126 metadata at handoff.

## PM terminal acceptance

- Initial PM fixed-head review at `45aae7635d3b23754b92f546e8f528e2c76d26a0` found exactly 1 actionable Standards docs-truth finding and 0 Spec findings: the PM02 README still retained a stale `当前任务` line claiming that only C02-F74 post-merge closeout was active.
- The same Worker remediated that finding in the same PR with README-only commit `b71fa035bdac19559b886889725e4397a27ad4d0`; no product code or tests changed.
- Terminal acceptance at fixed product-equivalent head `b71fa035bdac19559b886889725e4397a27ad4d0`: Standards 0 actionable findings; Spec 0 findings.
- PM fresh evidence at that head: focused `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1` PASS; touched Go `gofmt` clean; baseline `git diff --check` PASS; exact four allowed paths PASS; clean detached PM worktree; PM local/remote head equality PASS.
- This final acceptance sync changes only this Worker note and PM02 README. No focused test is rerun; no broad gate, merge, or next Function occurs.

## Handoff and remaining work

This Worker is stopped after the one Ready PR handoff and does not merge. The future C04-F03
service owns reference lookup and `CREDENTIAL_IN_USE`; C02-F75 owns its HTTP adapter. No
Reviewer, second Worker, next Function, or adjacent integration was started.
