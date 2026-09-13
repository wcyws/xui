# Wave 2 Stage Reviewer 裁决：N03-F01

## 最小接口与行为

保持 catalog 的外部接口：

```go
func OpenStateDB(path string) (*sql.DB, error)
```

- 打开 Node 本地 SQLite，启用 WAL，并通过 DSN/driver 连接策略保证 `5s` busy timeout 对替换物理连接仍生效；该值是 PM01 内部常量，不扩张为全局配置系统。
- 返回前实际建立连接并验证 WAL 与 busy timeout；任何打开、连接或配置失败都关闭本次新建 DB。
- 成功发出稳定事件 `NODE_DB_OPEN`；失败返回稳定错误码 `node.db_open_failed` 并保留 phase、path 和底层 cause。
- 不运行 migration、不创建 `schema_migrations` 或任何业务表；`N03-F02` 保持独立后续函数。

## Reference 与完成证据

- Reference：不需要项目 Reference；这是 XUI 自有 Node SQLite seam。以现有 `internal/controller/app.OpenControllerDB` 的连接策略为同仓行为参考，但不得让 Node 包依赖 Controller 包或直接复制 Controller lifecycle。
- 临时 SQLite 证明：首次打开、WAL、正数 busy timeout、替换连接仍保留 timeout、关闭重开后数据持久、非法/不可写路径失败且不遗留可用 handle、成功不创建 migration/业务表。
- fresh `gofmt`、`git diff --check`、focused `go test -count=1 ./internal/node/state/core/...`、focused race、`go vet ./...`、`go test -count=1 ./...` 全通过；Worker issue、PR、PM01 README 同列 `N03-F01`、实际路径与未实现项。

## C00-F03 冲突裁决

`C00-F03 RunControllerMigrations(db)` 的 db-only catalog 不需要修改。它是 app composition-root seam，不是 migration provider 注入 API；未来由 `internal/controller/app` 显式汇总各领域导出的 migration 定义，再调用已经合入的 `core.NewMigrator(db, migrations).Migrate(...)`。禁止全局可变 registry、领域包 `init()` 自注册、core 反向 import 领域包或第二套 runner。

当前树只有 core migration metadata SQL，没有任何 PM02/PM04/PM17 领域 migration provider。此时实现 `C00-F03` 只能传空列表并创建 metadata 表，不能证明聚合输入或解除领域 schema blocker，因此暂缓到至少一个真实领域 migration provider 就绪后再启动。
