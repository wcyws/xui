# Wave 2 Stage Reviewer 裁决：N03-F01

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## 唯一下一切片

- Function / PM / implementation owner：`N03-F01 OpenStateDB(path)` / PM01 / 单 Function Worker。
- 直接依赖：现有 PM00 error contract、`database/sql`、已经由 PM00 固定在 `go.mod` 的 `modernc.org/sqlite@v1.54.0`；无业务 PM 前置。
- 允许路径：`internal/node/state/core/**`、`docs/pm/PM01/**`。只有现有依赖确实无法消费时才允许最小修改 `go.mod`/`go.sum`；默认禁止依赖变更。
- 禁止路径：`internal/controller/**`、`migrations/controller/**`、`internal/node/state/{slots,traffic,certificate,event}/**`、`migrations/node/**`、`internal/node/xray/**`、`internal/controller/sshtransport/**`；不得实现 `N03-F02`、`N03-F03`、Meta/Slot/Counter Repository、Agent lifecycle 或领域 schema。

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

## 候选比较与暂缓证据

- `N03-F02 MigrateStateDB(db)`：紧随 `N03-F01`，但打开策略与 migration runner 可独立验证，不合并成多 Function Worker。
- `C05-F01 Dial(ctx, endpoint, auth)`：PM02 `AuthMaterial` 已就绪，但 endpoint、host-key 行为、keepalive 和 `SSHConnection` seam 尚未冻结；杠杆高但边界不如 N03-F01 成熟。
- `N04-F05 GetRuntimeStatus()`：有五条调用边，但 Xray systemd unit/process identity 与 `RuntimeStatus` 精确类型尚未落盘；现在实现会先发明 PM08 runtime contract。
- `C14-F01 CreateTransport(kind)`：不依赖 Store，但只开启 compiler 字段工厂，且需要按固定 Xray Reference 核对默认值；对当前 Node 自治主链的解锁小于 Node DB seam。
- `C04-F05 MaskCredential(entity)`：可独立启动但只有一个直接调用方，不能解除 Repository、SSH 或 Node runtime blocker。

## 交接

PM01 从 `origin/main` 当前基线创建新 PM Session，只启动 `N03-F01`；PM01 创建新的 Worker Session 后，先把本契约压缩进 `docs/pm/PM01/workers/` 与 Worker issue。完成并复核该单函数后退出当前 Worker 链，由 Supervisor 再评估 `N03-F02`，不得自动串行扩张。
