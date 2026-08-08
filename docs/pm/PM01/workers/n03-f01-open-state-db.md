# Worker Task — N03-F01 OpenStateDB(path)

- 状态：Active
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

待 Worker 填写固定 commit、验证结果、允许路径审计、偏差与 worktree 状态。
