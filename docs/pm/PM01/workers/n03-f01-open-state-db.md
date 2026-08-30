# Worker Task — N03-F01 OpenStateDB(path)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 状态：PM accepted；Ready PR #56 已创建，未合并
- Function ID：`N03-F01`（2 points）
- PM / tracking issue：PM01 / #21
- Worker issue：#55
- 历史 package：`WP-PM00-015`

## 目标与冻结接口

实现：

```go
func OpenStateDB(path string) (*sql.DB, error)
```

打开 Node 本地 SQLite；启用 WAL；以内部常量设置 5 秒 busy timeout，并通过 DSN/driver 连接策略保证替换物理连接仍生效。返回前必须建立真实连接并验证 WAL 与 timeout。成功记录 `NODE_DB_OPEN`；失败关闭本次新 DB，并返回稳定错误码 `node.db_open_failed`，保留 `phase`、`path` 和底层 cause。

不得运行 migration，不得创建 `schema_migrations` 或任何业务表。

## 路径与边界

- 允许：`internal/node/state/core/**`、本 Worker handoff 文件。
- 禁止：Controller、`migrations/controller/**`、`migrations/node/**`、Node state 领域包、Xray、SSH、`go.mod`、`go.sum`。
- 不实现：N03-F02/F03、migration、Meta/Slot/Counter Repository、Agent lifecycle 或任何业务 schema。
- Reference：无。可读取现有 Controller DB 策略作为同仓行为参考，但 Node 不得 import Controller。

Catalog 仍保留旧 package 编号 `WP-PM00-015` 与历史 PM00 interface-owner 字段；活动 ownership 与 Stage 裁决已把 Node Platform Session/集成交给 PM01。本任务只记录该解释，不修改 catalog。

## TDD 与完成证据

测试必须覆盖首次打开、WAL、精确 5 秒 timeout、替换物理连接、关闭重开后的数据持久化、非法/不可写路径失败清理、成功事件、稳定错误上下文/cause、成功零 schema 副作用。

Worker fresh 执行并在 handoff 记录：

```text
gofmt -l <owned Go files>
git diff --check
go test -count=100 ./internal/node/state/core/...
go test -race -count=1 ./internal/node/state/core/...
go vet ./...
go test -count=1 ./...
git diff --name-only <base>...HEAD
```

Worker 只提交代码、测试与本文件 handoff；不改 PM README，不 push、不建 PR、不关闭 issue。若冻结接口或允许路径不足，停止并向 PM 汇报。

## Worker handoff

- 完成分支：`codex/pm01-n03-f01-issue-55`；基线：`c3fac8f99d7e28f620dfec380af10439131dd66a`（父提交 `939b65932a6341d57e4f294667bd23d8b029c110`）。
- 代码与测试固定提交：`6e9cb79bcfcddb132971002c404384e4fab8c98d`（`feat(node): open state database`）。最终包含本 handoff 的提交 SHA 在 Worker 回报中提供。
- 实现：Node 独立 SQLite 打开边界；DSN 对每条物理连接设置精确 `5000 ms` busy timeout；真实连接上建立并验证 WAL/timeout；所有失败路径关闭新 DB；成功记录 `NODE_DB_OPEN`；失败返回 `node.db_open_failed` 并保留 `phase`、`path`、cause；不运行 migration、不创建 schema/business 表。
- 测试覆盖：首次打开、WAL、精确 5 秒 timeout、物理连接替换、关闭重开持久化、非法/不可写路径、WAL 失败清理、成功事件、稳定错误上下文/cause、空白路径与零 schema 副作用。
- Fresh verification：`gofmt -l` owned Go files 无输出；`git diff --check` 与 staged diff check 通过；`go test -count=100 ./internal/node/state/core/...` 通过；`go test -race -count=1 ./internal/node/state/core/...` 通过；`go vet ./...` 通过；`go test -count=1 ./...` 通过。
- 允许路径审计：代码与测试仅在 `internal/node/state/core/**`，本 handoff 仅在本文件；未修改 PM README、Controller、migration、Node state 领域包、Xray、SSH、go.mod/sum 或其他禁区。Node core 未 import Controller。
- 当前 worktree：代码提交后干净；本 handoff 提交后应保持干净。无偏差、无剩余范围、未 push、未建 PR、未关闭 issue。

## PM acceptance

- PM cherry-pick：Worker code `6e9cb79bcfcddb132971002c404384e4fab8c98d` → `ce67043`；Worker handoff `f06ed5721a0d6becd0c0905bded7852826cc05a4` → `80fe168`。
- Standards review（固定点 `c3fac8f`）：0 findings；Node core 独立、命名和错误约定一致，未引入不必要抽象或依赖。
- Spec review（固定点 `c3fac8f`）：0 findings；冻结接口、WAL、精确 5 秒 replacement-safe timeout、返回前验证、失败清理、事件/错误语义、零 schema 副作用与禁止范围逐项满足。
- PM fresh verification：`gofmt -l` 无输出；`git diff --check` 通过；focused ×100、focused race、`go vet ./...`、`go test -count=1 ./...` 全通过；相对 `939b659` 的路径与禁区审计通过。
- 未实现：N03-F02/F03、migration、`schema_migrations`、业务 schema、Meta/Slot/Counter Repository、Agent lifecycle；不自动启动后续函数。
- GitHub：非 Draft Ready PR #56；Worker issue #55 由 PR 合并时关闭，PM tracking #21 保持开放；PM 不合并。
