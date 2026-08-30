# 03 — Function Contract Catalog

> 历史函数细节，不是 current ownership、调用边或执行入口。使用前核对 `docs/catalog/active_*` 和代码。

- Logical signatures may be mapped to concrete Go types, but semantic input/output and direct-call edges are frozen.
- `Implementation owner = PM` means the function contains interface/glue/orchestration responsibility and is not delegated as a Worker decision.
- `Implementation owner = Worker` means the function is a catalog-level leaf. The PM owns its contract; any new function connection moves implementation back to the PM.
- A Worker must not add/remove a direct call, change shared data ownership or alter a public signature. It returns `Waiting PM` instead.


# C00 — Controller App Bootstrap

- PM owner: `PM00`
- Owned paths: `cmd/controller; internal/controller/app`
- Contract version: `v1`
- Responsibility: 组装 Controller、启动 Web、数据库、调度器和优雅退出。
- Owned state: 进程级配置、组件实例、build 信息。
- Original dependency rule: `controller/db`、`controller/api`、各业务 Service；不得包含业务逻辑。
- Function count: 8
- Function points: 22

## Incoming module connections

None; process/user/scheduler entry module.

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 2 | C00-F02->C01-F05, C00-F03->C01-F01 |
| C02 | PM00 | 1 | C00-F05->C02-F01 |
| C05 | PM01 | 1 | C00-F08->C05-F03 |
| C22 | PM04 | 1 | C00-F05->C22-F01 |


## C00-F01 — `LoadControllerConfig(path, env)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 配置路径、环境变量 |
| Logical output | ControllerConfig |
| Responsibility | 读取监听地址、DB 路径、SSH 超时、轮询周期、工作目录。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `日志 APP_CONFIG_LOADED；缺少字段使用默认值`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C00-F02 — `OpenControllerDB(cfg)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | ControllerConfig |
| Logical output | *sql.DB |
| Responsibility | 打开 SQLite，设置 WAL、busy timeout。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | `C01-F05` Health |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `APP_DB_OPEN；失败返回 DB_OPEN_FAILED`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C00-F03 — `RunControllerMigrations(db)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | *sql.DB |
| Logical output | MigrationReport |
| Responsibility | 按版本执行 schema migration。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | `C01-F01` Migrate |
| State/side effect | May mutate module-owned state or external node state: 进程级配置、组件实例、build 信息。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `APP_DB_MIGRATION_START/DONE`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C00-F04 — `BuildController(deps)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-001` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | DB、SSH、Compiler、TaskRunner |
| Logical output | *Controller |
| Responsibility | 显式依赖注入并注册模块。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `APP_BUILD_COMPONENT；禁止隐藏全局单例`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C00-F05 — `StartController(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | *Controller |
| Logical output | error |
| Responsibility | 启动 HTTP 与后台轮询。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | `C02-F01` BuildRouter; `C22-F01` ScheduleNodePolling |
| State/side effect | May mutate module-owned state or external node state: 进程级配置、组件实例、build 信息。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `APP_START；任一组件失败终止启动`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C00-F06 — `ShutdownController(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | *Controller |
| Logical output | error |
| Responsibility | 停止接单、等待任务阶段结束、关闭 DB。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `APP_SHUTDOWN`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C00-F07 — `GetBuildInfo()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-001` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 无 |
| Logical output | BuildInfo |
| Responsibility | 返回版本、commit、构建时间、schema 版本。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `供 UI About/Debug 页使用`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C00-F08 — `WireCredentialInvalidation(credentialEvents, sshPool)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `orchestrator` |
| Logical input | event source/SSH pool |
| Logical output | unsubscribe func |
| Responsibility | Register PM-owned callback that closes cached node connections when a credential changes. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: process entrypoint / container lifecycle |
| Direct callee(s) | `C05-F03` CloseConnection |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `APP_WIRE_CREDENTIAL_INVALIDATION`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C01 — Controller Database & Repositories

- PM owner: `PM00`
- Owned paths: `internal/controller/store; migrations/controller`
- Contract version: `v1`
- Responsibility: 提供 SQLite schema、事务和实体 Repository。
- Owned state: Controller 全部持久化数据。
- Original dependency rule: 仅依赖标准库/SQLite driver 与 domain model。
- Function count: 61
- Function points: 128

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C00 | PM00 | 2 | C00-F02->C01-F05, C00-F03->C01-F01 |
| C02 | PM00 | 2 | C02-F05->C01-F31, C02-F06->C01-F33 |
| C03 | PM01 | 9 | C03-F01->C01-F06, C03-F02->C01-F07, C03-F02->C01-F08, C03-F03->C01-F09, C03-F04->C01-F07, C03-F04->C01-F36… |
| C04 | PM01 | 7 | C04-F01->C01-F57, C04-F02->C01-F58, C04-F02->C01-F59, C04-F04->C01-F58, C04-F03->C01-F61, C04-F08->C01-F58… |
| C06 | PM00 | 9 | C06-F01->C01-F27, C06-F03->C01-F28, C06-F03->C01-F29, C06-F04->C01-F29, C06-F05->C01-F30, C06-F06->C01-F32… |
| C08 | PM07 | 5 | C08-F01->C01-F40, C08-F10->C01-F43, C08-F11->C01-F41, C08-F02->C01-F42, C08-F03->C01-F44 |
| C09 | PM02 | 12 | C09-F01->C01-F11, C09-F02->C01-F12, C09-F02->C01-F13, C09-F03->C01-F14, C09-F04->C01-F16, C09-F05->C01-F17… |
| C10 | PM02 | 9 | C10-F01->C01-F21, C10-F02->C01-F21, C10-F02->C01-F22, C10-F03->C01-F22, C10-F07->C01-F24, C10-F08->C01-F23… |
| C19 | PM03 | 2 | C19-F06->C01-F26, C19-F08->C01-F24 |
| C20 | PM05 | 5 | C20-F01->C01-F45, C20-F07->C01-F47, C20-F08->C01-F49, C20-F11->C01-F48, C20-F12->C01-F46 |
| C21 | PM05 | 7 | C21-F04->C01-F53, C21-F01->C01-F50, C21-F12->C01-F51, C21-F02->C01-F52, C21-F13->C01-F54, C21-F05->C01-F55… |
| C22 | PM04 | 3 | C22-F04->C01-F35, C22-F06->C01-F38, C22-F07->C01-F38 |
| C23 | PM04 | 3 | C23-F04->C01-F36, C23-F05->C01-F36, C23-F10->C01-F36 |
| C26 | PM06 | 1 | C26-F09->C01-F28 |
| C27 | PM06 | 2 | C27-F01->C01-F03, C27-F02->C01-F04 |
| C28 | PM07 | 1 | C28-F03->C01-F38 |

## Outgoing module connections

None; module is a leaf/provider.


## C01-F01 — `Migrate(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-002` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | DB |
| Logical output | MigrationReport |
| Responsibility | 创建/升级表和索引。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C00-F03` RunControllerMigrations |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `每条 migration 独立编号`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F02 — `WithTx(ctx, fn)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-002` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 事务函数 |
| Logical output | error |
| Responsibility | 提交或回滚。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: Controller services through repository interfaces |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `日志 tx_id 与耗时`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F03 — `BackupControllerDB(dest)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-002` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 目标文件 |
| Logical output | BackupInfo |
| Responsibility | 生成一致性 SQLite 备份。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C27-F01` BackupController |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `DB_BACKUP_DONE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F04 — `RestoreControllerDB(src)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-002` |
| Function points | 8 |
| Kind | `repository` |
| Logical input | 备份文件 |
| Logical output | RestoreReport |
| Responsibility | 停止写入后替换 DB 并重新打开。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C27-F02` RestoreController |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `失败不替换当前 DB`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F05 — `Health(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-003` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 无 |
| Logical output | DBHealth |
| Responsibility | 执行轻量读写检查。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C00-F02` OpenControllerDB |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `供 Dashboard`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F06 — `NodeRepo.Create(ctx, node)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-003` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Node |
| Logical output | Node |
| Responsibility | 插入节点记录。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C03-F01` CreateNode; `C03-F09` CloneNodeRecord |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_REPO_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F07 — `NodeRepo.Get(ctx, nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-003` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id |
| Logical output | Node |
| Responsibility | 读取节点记录。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C03-F02` UpdateNode; `C03-F04` GetNode; `C03-F09` CloneNodeRecord |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F08 — `NodeRepo.Update(ctx, node)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-003` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Node |
| Logical output | Node |
| Responsibility | 更新节点记录。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C03-F02` UpdateNode |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_REPO_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F09 — `NodeRepo.Delete(ctx, nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-003` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id |
| Logical output | error |
| Responsibility | 删除节点记录。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C03-F03` DeleteNode |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_REPO_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F10 — `NodeRepo.List(ctx, filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-003` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | NodeFilter |
| Logical output | []Node |
| Responsibility | 查询节点列表。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C03-F05` ListNodes |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F11 — `ClientRepo.Create(ctx, client)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-004` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | GlobalClient |
| Logical output | GlobalClient |
| Responsibility | 插入全局客户端。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F01` CreateClient |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CLIENT_REPO_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F12 — `ClientRepo.Get(ctx, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-004` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | client_id |
| Logical output | GlobalClient |
| Responsibility | 读取客户端。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F02` UpdateClient; `C09-F11` GetClient |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CLIENT_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F13 — `ClientRepo.Update(ctx, client)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-004` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | GlobalClient |
| Logical output | GlobalClient |
| Responsibility | 更新客户端身份。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F02` UpdateClient |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CLIENT_REPO_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F14 — `ClientRepo.Delete(ctx, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-004` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | client_id |
| Logical output | error |
| Responsibility | 删除客户端及受控关联。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F03` DeleteClient |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CLIENT_REPO_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F15 — `ClientRepo.List(ctx, filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-004` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | ClientFilter |
| Logical output | []GlobalClient |
| Responsibility | 查询客户端。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F12` ListClients |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CLIENT_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F16 — `ClientRepo.UpsertBinding(ctx, binding)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-004` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | NodeClientBinding |
| Logical output | NodeClientBinding |
| Responsibility | 写入节点客户端绑定。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F04` AssignClientToNode; `C09-F05` UpdateNodeClientPolicy |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `BINDING_REPO_UPSERT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F17 — `ClientRepo.GetBinding(ctx, nodeID, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-005` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id/client_id |
| Logical output | NodeClientBinding |
| Responsibility | 读取节点独立策略。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F05` UpdateNodeClientPolicy |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `BINDING_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F18 — `ClientRepo.ListBindingsByNode(ctx, nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-005` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id |
| Logical output | []NodeClientBinding |
| Responsibility | 查询节点客户端绑定。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F08` ListNodeClients |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `BINDING_REPO_LIST_NODE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F19 — `ClientRepo.ListBindingsByClient(ctx, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-005` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | client_id |
| Logical output | []NodeClientBinding |
| Responsibility | 查询客户端节点绑定。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F07` ListClientNodes |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `BINDING_REPO_LIST_CLIENT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F20 — `ClientRepo.DeleteBinding(ctx, nodeID, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-005` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id/client_id |
| Logical output | error |
| Responsibility | 删除节点绑定。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C09-F06` UnassignClientFromNode |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `BINDING_REPO_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F21 — `DraftRepo.GetOrCreate(ctx, nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-005` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id |
| Logical output | NodeDraft |
| Responsibility | 读取或创建 Draft。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C10-F01` GetOrCreateDraft; `C10-F02` PatchDraft |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `DRAFT_REPO_GET_OR_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F22 — `DraftRepo.Save(ctx, draft)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-005` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | NodeDraft |
| Logical output | NodeDraft |
| Responsibility | 保存可变 Draft。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C10-F02` PatchDraft; `C10-F03` ReplaceDraft; `C10-F09` ResetDraftToRevision |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `DRAFT_REPO_SAVE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F23 — `DraftRepo.CreateRevision(ctx, revision)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-006` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | NodeRevision |
| Logical output | NodeRevision |
| Responsibility | 插入不可变 Revision。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C10-F08` CreateRevision |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `REVISION_REPO_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F24 — `DraftRepo.GetRevision(ctx, revisionID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-006` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | revision_id |
| Logical output | NodeRevision |
| Responsibility | 读取 Revision。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C10-F07` DiffAgainstApplied; `C10-F09` ResetDraftToRevision; `C19-F08` RollbackToRevision |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `REVISION_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F25 — `DraftRepo.ListRevisions(ctx, nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-006` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id |
| Logical output | []NodeRevision |
| Responsibility | 列出节点 Revision。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C10-F11` ListRevisions |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `REVISION_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F26 — `DraftRepo.SetAppliedRevision(ctx, nodeID, revisionID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-006` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id/revision_id |
| Logical output | error |
| Responsibility | 更新中心观察到的应用版本。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C19-F06` FinalizeDeployment |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `REVISION_REPO_SET_APPLIED`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F27 — `TaskRepo.Create(ctx, task)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-006` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Task |
| Logical output | Task |
| Responsibility | 插入任务。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C06-F01` CreateTask |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F28 — `TaskRepo.Get(ctx, taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-006` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | task_id |
| Logical output | Task |
| Responsibility | 读取任务。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C06-F03` RunTask; `C06-F08` RetryTask; `C26-F09` ResumeDDTask; `C06-F10` GetTask |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F29 — `TaskRepo.UpdateStatus(ctx, taskID, status, phase, progress)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-007` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 状态更新 |
| Logical output | Task |
| Responsibility | 更新状态。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C06-F03` RunTask; `C06-F04` SetPhase |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_STATUS`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F30 — `TaskRepo.AppendLog(ctx, log)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-007` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | TaskLog |
| Logical output | sequence |
| Responsibility | 追加日志。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C06-F05` AppendLog |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_LOG`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F31 — `TaskRepo.ListLogs(ctx, taskID, after)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-007` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | task_id/sequence |
| Logical output | []TaskLog |
| Responsibility | 重放日志。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C02-F05` StreamTaskEvents |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_LIST_LOGS`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F32 — `TaskRepo.CreateArtifact(ctx, artifact)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-007` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Artifact |
| Logical output | Artifact |
| Responsibility | 登记产物。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C06-F06` AttachArtifact |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_ARTIFACT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F33 — `TaskRepo.GetArtifact(ctx, artifactID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-007` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | artifact_id |
| Logical output | Artifact |
| Responsibility | 读取产物元数据。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C02-F06` DownloadArtifact |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_GET_ARTIFACT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F34 — `TaskRepo.List(ctx, filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-007` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | TaskFilter |
| Logical output | []Task |
| Responsibility | 查询任务。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C06-F09` ListTasks |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TASK_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F35 — `SnapshotRepo.UpsertLatest(ctx, snapshot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-008` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | NodeSnapshot |
| Logical output | error |
| Responsibility | 保存最新节点快照。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C22-F04` StoreNodeSnapshot |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `SNAPSHOT_REPO_UPSERT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F36 — `SnapshotRepo.GetLatest(ctx, nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-008` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id |
| Logical output | NodeSnapshot |
| Responsibility | 读取最新快照。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C03-F04` GetNode; `C23-F04` GetNodeTraffic; `C23-F05` GetClientTrafficAcrossNodes; `C23-F10` ExplainUnavailable |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `SNAPSHOT_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F37 — `SnapshotRepo.InsertTrafficSample(ctx, sample)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-008` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | TrafficSample |
| Logical output | error |
| Responsibility | 插入历史样本。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: Controller services through repository interfaces |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TRAFFIC_SAMPLE_INSERT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F38 — `SnapshotRepo.QueryTraffic(ctx, nodeID, range)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-008` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | node_id/range |
| Logical output | []TrafficSample |
| Responsibility | 查询历史流量。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C22-F06` GetSystemHistory; `C22-F07` GetXrayHistory; `C28-F03` GetTrafficOverview |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TRAFFIC_SAMPLE_QUERY`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F39 — `SnapshotRepo.DeleteBefore(ctx, cutoff)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-008` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 时间 |
| Logical output | count |
| Responsibility | 清理旧样本。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: Controller services through repository interfaces |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `SNAPSHOT_REPO_CLEAN`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F40 — `TemplateRepo.Create(ctx, template)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-008` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Template |
| Logical output | Template |
| Responsibility | Insert template. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C08-F01` CreateTemplate |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TEMPLATE_REPO_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F41 — `TemplateRepo.Get(ctx, templateID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-009` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | template_id |
| Logical output | Template |
| Responsibility | Read template. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C08-F11` GetTemplate |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TEMPLATE_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F42 — `TemplateRepo.Update(ctx, template)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-009` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Template |
| Logical output | Template |
| Responsibility | Create/update template version metadata. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C08-F02` UpdateTemplate |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TEMPLATE_REPO_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F43 — `TemplateRepo.List(ctx, filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-009` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | TemplateFilter |
| Logical output | []Template |
| Responsibility | List templates. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C08-F10` ListTemplates |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TEMPLATE_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F44 — `TemplateRepo.Delete(ctx, templateID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-009` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | template_id |
| Logical output | error |
| Responsibility | Delete template. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C08-F03` DeleteTemplate |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `TEMPLATE_REPO_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F45 — `RelayRepo.Create(ctx, relay)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-009` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | RelayLink |
| Logical output | RelayLink |
| Responsibility | Insert relay. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C20-F01` CreateRelayLink |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `RELAY_REPO_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F46 — `RelayRepo.Get(ctx, relayID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-009` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | relay_id |
| Logical output | RelayLink |
| Responsibility | Read relay. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C20-F12` GetRelayLink |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `RELAY_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F47 — `RelayRepo.Update(ctx, relay)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-010` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | RelayLink |
| Logical output | RelayLink |
| Responsibility | Update relay. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C20-F07` UpdateRelayLink |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `RELAY_REPO_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F48 — `RelayRepo.List(ctx, filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-010` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | RelayFilter |
| Logical output | []RelayLink |
| Responsibility | List relays. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C20-F11` ListRelayLinks |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `RELAY_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F49 — `RelayRepo.Delete(ctx, relayID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-010` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | relay_id |
| Logical output | error |
| Responsibility | Delete relay. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C20-F08` DeleteRelayLink |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `RELAY_REPO_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F50 — `CloudflareRepo.CreateProvider(ctx, provider)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-010` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | CloudflareProvider |
| Logical output | CloudflareProvider |
| Responsibility | Insert provider. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C21-F01` CreateCloudflareProvider |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CF_REPO_PROVIDER_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F51 — `CloudflareRepo.ListProviders(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-010` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | none |
| Logical output | []CloudflareProvider |
| Responsibility | List providers. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C21-F12` ListCloudflareProviders |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CF_REPO_PROVIDER_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F52 — `CloudflareRepo.CreateHostname(ctx, hostname)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-010` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Hostname |
| Logical output | Hostname |
| Responsibility | Insert hostname. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C21-F02` CreateHostname |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CF_REPO_HOSTNAME_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F53 — `CloudflareRepo.UpdateHostname(ctx, hostname)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-011` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | Hostname |
| Logical output | Hostname |
| Responsibility | Update hostname. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C21-F04` SetCloudflareProxy |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CF_REPO_HOSTNAME_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F54 — `CloudflareRepo.ListHostnames(ctx, filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-011` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | HostnameFilter |
| Logical output | []Hostname |
| Responsibility | List hostnames. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C21-F13` ListHostnames |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CF_REPO_HOSTNAME_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F55 — `CertificateRepo.CreateProfile(ctx, profile)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-011` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | CertificateProfile |
| Logical output | CertificateProfile |
| Responsibility | Insert certificate profile. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C21-F05` CreateCertificateProfile |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CERT_REPO_PROFILE_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F56 — `CertificateRepo.ListProfiles(ctx, filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-011` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | CertificateProfileFilter |
| Logical output | []CertificateProfile |
| Responsibility | List certificate profiles. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C21-F14` ListCertificateProfiles |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CERT_REPO_PROFILE_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F57 — `CredentialRepo.Create(ctx, credential)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-011` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | SSHCredential |
| Logical output | SSHCredential |
| Responsibility | Insert credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C04-F01` CreateCredential |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CREDENTIAL_REPO_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F58 — `CredentialRepo.Get(ctx, credentialID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-011` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | credential_id |
| Logical output | SSHCredential |
| Responsibility | Read credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C04-F02` UpdateCredential; `C04-F04` ResolveAuth; `C04-F08` GetCredential |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CREDENTIAL_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F59 — `CredentialRepo.Update(ctx, credential)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-012` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | SSHCredential |
| Logical output | SSHCredential |
| Responsibility | Update credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C04-F02` UpdateCredential |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CREDENTIAL_REPO_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F60 — `CredentialRepo.List(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-012` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | none |
| Logical output | []SSHCredential |
| Responsibility | List credentials. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C04-F09` ListCredentials |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CREDENTIAL_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C01-F61 — `CredentialRepo.Delete(ctx, credentialID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-012` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | credential_id |
| Logical output | error |
| Responsibility | Delete credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C04-F03` DeleteCredential |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: Controller 全部持久化数据。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `CREDENTIAL_REPO_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C02 — HTTP API & Event Stream

- PM owner: `PM00`
- Owned paths: `internal/controller/httpapi`
- Contract version: `v1`
- Responsibility: 提供局域网 Web UI 的 REST API、任务日志流和文件下载。
- Owned state: HTTP 路由、DTO、WebSocket/SSE 会话。
- Original dependency rule: 调用 Service；Controller 不写业务判断。
- Function count: 75
- Function points: 225

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C00 | PM00 | 1 | C00-F05->C02-F01 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 2 | C02-F05->C01-F31, C02-F06->C01-F33 |
| C03 | PM01 | 8 | C02-F08->C03-F05, C02-F09->C03-F01, C02-F10->C03-F04, C02-F11->C03-F02, C02-F12->C03-F03, C02-F13->C03-F06… |
| C04 | PM01 | 5 | C02-F71->C04-F09, C02-F72->C04-F01, C02-F73->C04-F08, C02-F74->C04-F02, C02-F75->C04-F03 |
| C06 | PM00 | 1 | C02-F56->C06-F10 |
| C07 | PM01 | 1 | C02-F15->C07-F09 |
| C08 | PM07 | 7 | C02-F16->C08-F05, C02-F59->C08-F01, C02-F60->C08-F02, C02-F61->C08-F03, C02-F62->C08-F04, C02-F63->C08-F10… |
| C09 | PM02 | 7 | C02-F25->C09-F12, C02-F26->C09-F01, C02-F27->C09-F11, C02-F28->C09-F02, C02-F29->C09-F03, C02-F30->C09-F04… |
| C10 | PM02 | 6 | C02-F17->C10-F01, C02-F18->C10-F02, C02-F19->C10-F05, C02-F20->C10-F06, C02-F21->C10-F07, C02-F23->C10-F11 |
| C18 | PM03 | 4 | C02-F33->C18-F07, C02-F34->C18-F04, C02-F35->C18-F05, C02-F36->C18-F06 |
| C19 | PM03 | 2 | C02-F22->C19-F04, C02-F24->C19-F08 |
| C20 | PM05 | 5 | C02-F41->C20-F11, C02-F42->C20-F01, C02-F43->C20-F07, C02-F44->C20-F08, C02-F45->C20-F13 |
| C21 | PM05 | 9 | C02-F46->C21-F07, C02-F47->C21-F08, C02-F48->C21-F09, C02-F65->C21-F12, C02-F66->C21-F01, C02-F67->C21-F13… |
| C23 | PM04 | 5 | C02-F32->C23-F08, C02-F37->C23-F04, C02-F38->C23-F06, C02-F39->C23-F07, C02-F40->C23-F05 |
| C24 | PM07 | 1 | C02-F55->C24-F09 |
| C25 | PM06 | 5 | C02-F49->C25-F03, C02-F50->C25-F04, C02-F51->C25-F05, C02-F52->C25-F07, C02-F53->C25-F11 |
| C26 | PM06 | 1 | C02-F54->C26-F01 |
| C28 | PM07 | 1 | C02-F58->C28-F01 |


## C02-F01 — `BuildRouter(services)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | Service 集合 |
| Logical output | http.Handler |
| Responsibility | 注册 `/api/v1` 和 SPA。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C00-F05` StartController |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `启动时打印路由数量`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F02 — `DecodeJSON(r, dst)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | HTTP Request |
| Logical output | error |
| Responsibility | 统一 body 解码与错误格式。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C02-F08` HandleListNodes; `C02-F09` HandleCreateNode; `C02-F10` HandleGetNode; `C02-F11` HandleUpdateNode; `C02-F12` HandleDeleteNode; `C02-F13` HandleTestNodeSSH; `C02-F14` HandleProbeNode; `C02-F15` HandleBootstrapNode; `C02-F16` HandleCloneNode; `C02-F17` HandleGetDraft; `C02-F18` HandlePatchDraft; `C02-F19` HandleValidateDraft; `C02-F20` HandleCompileDraft; `C02-F21` HandleDiffDraft; `C02-F22` HandlePushNode; `C02-F23` HandleListRevisions; `C02-F24` HandleRollbackRevision; `C02-F25` HandleListClients; `C02-F26` HandleCreateClient; `C02-F27` HandleGetClient; `C02-F28` HandleUpdateClient; `C02-F29` HandleDeleteClient; `C02-F30` HandleAssignClient; `C02-F31` HandlePatchNodeClient; `C02-F32` HandleResetNodeClient; `C02-F33` HandleGetSlots; `C02-F34` HandleInstallSlot; `C02-F35` HandleStageSlot; `C02-F36` HandleActivateSlot; `C02-F37` HandleGetNodeTraffic; `C02-F38` HandleResetNodeTraffic; `C02-F39` HandleResetInboundTraffic; `C02-F40` HandleGetClientTraffic; `C02-F41` HandleListRelays; `C02-F42` HandleCreateRelay; `C02-F43` HandleUpdateRelay; `C02-F44` HandleDeleteRelay; `C02-F45` HandleDeployRelay; `C02-F46` HandleIssueCertificate; `C02-F47` HandleRenewCertificate; `C02-F48` HandleGetCertificateStatus; `C02-F49` HandleSystemUpgrade; `C02-F50` HandleKernelList; `C02-F51` HandleKernelInstall; `C02-F52` HandleNodeReboot; `C02-F53` HandleRunCommand; `C02-F54` HandleStartDD; `C02-F55` HandleExportSubscription; `C02-F56` HandleGetTask; `C02-F57` HandleTaskEvents; `C02-F58` HandleDashboardSummary; `C02-F59` HandleCreateTemplate; `C02-F60` HandleUpdateTemplate; `C02-F61` HandleDeleteTemplate; `C02-F62` HandleInstantiateTemplate; `C02-F63` HandleListTemplates; `C02-F64` HandleGetTemplate; `C02-F65` HandleListCloudflareProviders; `C02-F66` HandleCreateCloudflareProvider; `C02-F67` HandleListHostnames; `C02-F68` HandleCreateHostname; `C02-F69` HandleListCertificateProfiles; `C02-F70` HandleCreateCertificateProfile; `C02-F71` HandleListCredentials; `C02-F72` HandleCreateCredential; `C02-F73` HandleGetCredential; `C02-F74` HandleUpdateCredential; `C02-F75` HandleDeleteCredential |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_BAD_JSON`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F03 — `WriteAPIResult(w, result)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | Result |
| Logical output | 无 |
| Responsibility | 统一 JSON envelope。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C02-F08` HandleListNodes; `C02-F09` HandleCreateNode; `C02-F10` HandleGetNode; `C02-F11` HandleUpdateNode; `C02-F12` HandleDeleteNode; `C02-F13` HandleTestNodeSSH; `C02-F14` HandleProbeNode; `C02-F15` HandleBootstrapNode; `C02-F16` HandleCloneNode; `C02-F17` HandleGetDraft; `C02-F18` HandlePatchDraft; `C02-F19` HandleValidateDraft; `C02-F20` HandleCompileDraft; `C02-F21` HandleDiffDraft; `C02-F22` HandlePushNode; `C02-F23` HandleListRevisions; `C02-F24` HandleRollbackRevision; `C02-F25` HandleListClients; `C02-F26` HandleCreateClient; `C02-F27` HandleGetClient; `C02-F28` HandleUpdateClient; `C02-F29` HandleDeleteClient; `C02-F30` HandleAssignClient; `C02-F31` HandlePatchNodeClient; `C02-F32` HandleResetNodeClient; `C02-F33` HandleGetSlots; `C02-F34` HandleInstallSlot; `C02-F35` HandleStageSlot; `C02-F36` HandleActivateSlot; `C02-F37` HandleGetNodeTraffic; `C02-F38` HandleResetNodeTraffic; `C02-F39` HandleResetInboundTraffic; `C02-F40` HandleGetClientTraffic; `C02-F41` HandleListRelays; `C02-F42` HandleCreateRelay; `C02-F43` HandleUpdateRelay; `C02-F44` HandleDeleteRelay; `C02-F45` HandleDeployRelay; `C02-F46` HandleIssueCertificate; `C02-F47` HandleRenewCertificate; `C02-F48` HandleGetCertificateStatus; `C02-F49` HandleSystemUpgrade; `C02-F50` HandleKernelList; `C02-F51` HandleKernelInstall; `C02-F52` HandleNodeReboot; `C02-F53` HandleRunCommand; `C02-F54` HandleStartDD; `C02-F55` HandleExportSubscription; `C02-F56` HandleGetTask; `C02-F57` HandleTaskEvents; `C02-F58` HandleDashboardSummary; `C02-F59` HandleCreateTemplate; `C02-F60` HandleUpdateTemplate; `C02-F61` HandleDeleteTemplate; `C02-F62` HandleInstantiateTemplate; `C02-F63` HandleListTemplates; `C02-F64` HandleGetTemplate; `C02-F65` HandleListCloudflareProviders; `C02-F66` HandleCreateCloudflareProvider; `C02-F67` HandleListHostnames; `C02-F68` HandleCreateHostname; `C02-F69` HandleListCertificateProfiles; `C02-F70` HandleCreateCertificateProfile; `C02-F71` HandleListCredentials; `C02-F72` HandleCreateCredential; `C02-F73` HandleGetCredential; `C02-F74` HandleUpdateCredential; `C02-F75` HandleDeleteCredential |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `附 request_id`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F04 — `MapDomainError(err)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | domain error |
| Logical output | HTTP status + APIError |
| Responsibility | 将业务错误映射为稳定 code。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `未知错误为 INTERNAL_ERROR`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F05 — `StreamTaskEvents(taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | task_id |
| Logical output | SSE/WS stream |
| Responsibility | 实时输出任务阶段、stdout/stderr、进度。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | `C02-F57` HandleTaskEvents |
| Direct callee(s) | `C01-F31` TaskRepo.ListLogs |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `断开不取消后台任务`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F06 — `DownloadArtifact(id)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | artifact_id |
| Logical output | 文件流 |
| Responsibility | 下载编译配置、订阅、备份、日志。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C01-F33` TaskRepo.GetArtifact |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `文件不存在返回 404`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F07 — `ServeSPA(path)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | URL path |
| Logical output | 静态页面 |
| Responsibility | 返回嵌入式 React 构建。 |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API 路由不得被 SPA fallback 吞掉`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F08 — `HandleListNodes(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | HTTP filter |
| Logical output | NodeSummary[] |
| Responsibility | Decode request, call Node service, encode response. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C03-F05` ListNodes; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F09 — `HandleCreateNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CreateNodeRequest |
| Logical output | Node |
| Responsibility | Create node record. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C03-F01` CreateNode; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F10 — `HandleGetNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | NodeDetail |
| Responsibility | Return node detail. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C03-F04` GetNode; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F11 — `HandleUpdateNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id/patch |
| Logical output | Node |
| Responsibility | Patch node. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C03-F02` UpdateNode; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F12 — `HandleDeleteNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id/options |
| Logical output | DeleteReport |
| Responsibility | Delete Controller node record. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C03-F03` DeleteNode; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F13 — `HandleTestNodeSSH(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | SSHTestResult |
| Responsibility | Run SSH test. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C03-F06` TestNodeSSH; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_TEST_SSH`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F14 — `HandleProbeNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | Task |
| Responsibility | Queue manual probe. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C03-F07` ProbeNodeNow; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_PROBE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F15 — `HandleBootstrapNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id/options |
| Logical output | Task |
| Responsibility | Queue one-click bootstrap. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C07-F09` RunOneClickBootstrap; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_BOOTSTRAP`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F16 — `HandleCloneNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | source_id/overrides |
| Logical output | Node/Draft |
| Responsibility | Clone node record and full Draft. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C08-F05` CloneFullNodeDraft; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C03-F09` CloneNodeRecord |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_CLONE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F17 — `HandleGetDraft(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | NodeDraft |
| Responsibility | Return editable Draft. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C10-F01` GetOrCreateDraft; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_DRAFT_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F18 — `HandlePatchDraft(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id/patch |
| Logical output | NodeDraft |
| Responsibility | Patch Draft only. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C10-F02` PatchDraft; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_DRAFT_PATCH`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F19 — `HandleValidateDraft(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | ValidationReport |
| Responsibility | Validate Draft and IR. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C10-F05` ValidateDraft; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_DRAFT_VALIDATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F20 — `HandleCompileDraft(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id/slot |
| Logical output | CompilePreview |
| Responsibility | Compile preview and artifacts. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C10-F06` CompilePreview; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_DRAFT_COMPILE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F21 — `HandleDiffDraft(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | DraftDiff |
| Responsibility | Compare Draft with applied Revision. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C10-F07` DiffAgainstApplied; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_DRAFT_DIFF`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F22 — `HandlePushNode(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id/options |
| Logical output | Task |
| Responsibility | Queue full Revision Push. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C19-F04` PushNodeConfig; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_PUSH`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F23 — `HandleListRevisions(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | NodeRevision[] |
| Responsibility | List immutable revisions. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C10-F11` ListRevisions |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_REVISION_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F24 — `HandleRollbackRevision(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id/revision/slot |
| Logical output | Task |
| Responsibility | Queue rollback deployment. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C19-F08` RollbackToRevision; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_REVISION_ROLLBACK`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F25 — `HandleListClients(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | filter |
| Logical output | GlobalClient[] |
| Responsibility | List global clients. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C09-F12` ListClients |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CLIENT_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F26 — `HandleCreateClient(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CreateClientRequest |
| Logical output | GlobalClient |
| Responsibility | Create global identity. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C09-F01` CreateClient; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CLIENT_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F27 — `HandleGetClient(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | client_id |
| Logical output | GlobalClient |
| Responsibility | Return client. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C09-F11` GetClient |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CLIENT_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F28 — `HandleUpdateClient(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | client_id/patch |
| Logical output | GlobalClient |
| Responsibility | Update identity. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C09-F02` UpdateClient; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CLIENT_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F29 — `HandleDeleteClient(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | client_id |
| Logical output | DeleteReport |
| Responsibility | Delete client. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C09-F03` DeleteClient; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CLIENT_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F30 — `HandleAssignClient(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | client/node/inbounds/policy |
| Logical output | NodeClientBinding |
| Responsibility | Assign shared identity to node. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C09-F04` AssignClientToNode; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CLIENT_ASSIGN`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F31 — `HandlePatchNodeClient(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/client/patch |
| Logical output | NodeClientBinding |
| Responsibility | Patch node-local policy. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C09-F05` UpdateNodeClientPolicy; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_CLIENT_PATCH`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F32 — `HandleResetNodeClient(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/client |
| Logical output | Task |
| Responsibility | Reset node-local user traffic. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C23-F08` ResetClientTraffic; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_CLIENT_RESET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F33 — `HandleGetSlots(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | SlotPair |
| Responsibility | Return A/B Slot state. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C18-F07` GetSlotState; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_SLOT_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F34 — `HandleInstallSlot(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/slot/version |
| Logical output | Task |
| Responsibility | Install Xray version. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C18-F04` InstallVersion; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_SLOT_INSTALL`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F35 — `HandleStageSlot(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/slot/revision |
| Logical output | Task |
| Responsibility | Stage Revision to slot. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C18-F05` StageRevisionToSlot; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_SLOT_STAGE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F36 — `HandleActivateSlot(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/slot |
| Logical output | Task |
| Responsibility | Manually switch active slot. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C18-F06` SwitchActiveSlot; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_SLOT_ACTIVATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F37 — `HandleGetNodeTraffic(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | TrafficView |
| Responsibility | Return node/inbound/outbound/client counters. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C23-F04` GetNodeTraffic; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TRAFFIC_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F38 — `HandleResetNodeTraffic(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | Task |
| Responsibility | Reset node cycle. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C23-F06` ResetNodeTraffic; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TRAFFIC_NODE_RESET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F39 — `HandleResetInboundTraffic(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/inbound |
| Logical output | Task |
| Responsibility | Reset inbound cycle. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C23-F07` ResetInboundTraffic; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TRAFFIC_INBOUND_RESET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F40 — `HandleGetClientTraffic(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | client_id |
| Logical output | CrossNodeTraffic |
| Responsibility | Return user usage by node. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C23-F05` GetClientTrafficAcrossNodes; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TRAFFIC_CLIENT_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F41 — `HandleListRelays(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | filter |
| Logical output | RelayLink[] |
| Responsibility | List relay definitions. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C20-F11` ListRelayLinks |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_RELAY_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F42 — `HandleCreateRelay(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | RelayRequest |
| Logical output | RelayLink |
| Responsibility | Create encrypted relay composition. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C20-F01` CreateRelayLink; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_RELAY_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F43 — `HandleUpdateRelay(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | relay_id/patch |
| Logical output | RelayLink |
| Responsibility | Update relay. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C20-F07` UpdateRelayLink; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_RELAY_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F44 — `HandleDeleteRelay(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | relay_id |
| Logical output | DeleteReport |
| Responsibility | Delete relay definition. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C20-F08` DeleteRelayLink; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_RELAY_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F45 — `HandleDeployRelay(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | relay_id |
| Logical output | Task[] |
| Responsibility | Queue landing/source deployment order. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C20-F13` DeployRelayLink |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_RELAY_DEPLOY`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F46 — `HandleIssueCertificate(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/profile |
| Logical output | Task |
| Responsibility | Issue certificate now. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F07` IssueCertificateNow; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CERT_ISSUE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F47 — `HandleRenewCertificate(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/profile |
| Logical output | Task |
| Responsibility | Renew certificate now. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F08` RenewCertificateNow; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CERT_RENEW`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F48 — `HandleGetCertificateStatus(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | CertificateState[] |
| Responsibility | Return certificate snapshot. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F09` GetCertificateStatus; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CERT_STATUS`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F49 — `HandleSystemUpgrade(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/options |
| Logical output | Task |
| Responsibility | Queue system upgrade. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C25-F03` RunSystemUpgrade; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_SYSTEM_UPGRADE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F50 — `HandleKernelList(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | Kernel[] |
| Responsibility | List kernels. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C25-F04` ListAvailableKernels; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_KERNEL_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F51 — `HandleKernelInstall(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/package |
| Logical output | Task |
| Responsibility | Install kernel. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C25-F05` InstallKernel; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_KERNEL_INSTALL`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F52 — `HandleNodeReboot(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node_id |
| Logical output | Task |
| Responsibility | Reboot node. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C25-F07` RebootNode; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_NODE_REBOOT`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F53 — `HandleRunCommand(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/command |
| Logical output | Task |
| Responsibility | Run UI command. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C25-F11` RunCustomCommand; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_COMMAND_RUN`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F54 — `HandleStartDD(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | node/options |
| Logical output | Task |
| Responsibility | Create DD task; release gate checked by Supervisor/UI workflow. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C26-F01` CreateDDPlan; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_DD_START`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F55 — `HandleExportSubscription(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | selection/format |
| Logical output | Artifact |
| Responsibility | Generate static LAN export. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C24-F09` ExportStaticSubscription |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_EXPORT_SUBSCRIPTION`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F56 — `HandleGetTask(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | task_id |
| Logical output | Task |
| Responsibility | Return task state. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult; `C06-F10` GetTask |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TASK_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F57 — `HandleTaskEvents(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | task_id/after |
| Logical output | SSE |
| Responsibility | Stream/replay task logs. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C02-F05` StreamTaskEvents; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TASK_EVENTS`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F58 — `HandleDashboardSummary(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | range |
| Logical output | DashboardSummary |
| Responsibility | Return dashboard aggregate. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C28-F01` GetDashboardSummary; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_DASHBOARD`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F59 — `HandleCreateTemplate(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | type/source |
| Logical output | Template |
| Responsibility | Create reusable template. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C08-F01` CreateTemplate; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TEMPLATE_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F60 — `HandleUpdateTemplate(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | template/content |
| Logical output | TemplateVersion |
| Responsibility | Update template version. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C08-F02` UpdateTemplate; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TEMPLATE_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F61 — `HandleDeleteTemplate(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | template_id |
| Logical output | DeleteReport |
| Responsibility | Delete template. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C08-F03` DeleteTemplate; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TEMPLATE_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F62 — `HandleInstantiateTemplate(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | template/node |
| Logical output | NodeDraft |
| Responsibility | Apply template to Draft. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C08-F04` InstantiateTemplate; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TEMPLATE_INSTANTIATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F63 — `HandleListTemplates(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | filter |
| Logical output | Template[] |
| Responsibility | List templates. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C08-F10` ListTemplates; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TEMPLATE_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F64 — `HandleGetTemplate(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | template_id |
| Logical output | Template |
| Responsibility | Get template. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C08-F11` GetTemplate; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_TEMPLATE_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F65 — `HandleListCloudflareProviders(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | none |
| Logical output | CloudflareProvider[] |
| Responsibility | List CF providers. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F12` ListCloudflareProviders; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CF_PROVIDER_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F66 — `HandleCreateCloudflareProvider(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CreateProviderRequest |
| Logical output | CloudflareProvider |
| Responsibility | Create CF provider. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F01` CreateCloudflareProvider; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CF_PROVIDER_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F67 — `HandleListHostnames(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | filter |
| Logical output | Hostname[] |
| Responsibility | List hostnames. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F13` ListHostnames; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_HOSTNAME_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F68 — `HandleCreateHostname(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CreateHostnameRequest |
| Logical output | Hostname |
| Responsibility | Create hostname. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F02` CreateHostname; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_HOSTNAME_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F69 — `HandleListCertificateProfiles(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | filter |
| Logical output | CertificateProfile[] |
| Responsibility | List certificate profiles. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F14` ListCertificateProfiles; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CERT_PROFILE_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F70 — `HandleCreateCertificateProfile(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CreateCertificateProfileRequest |
| Logical output | CertificateProfile |
| Responsibility | Create certificate profile. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C21-F05` CreateCertificateProfile; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CERT_PROFILE_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F71 — `HandleListCredentials(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | none |
| Logical output | SSHCredentialView[] |
| Responsibility | List masked credentials. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C04-F09` ListCredentials; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CREDENTIAL_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F72 — `HandleCreateCredential(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CreateCredentialRequest |
| Logical output | SSHCredentialView |
| Responsibility | Create credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C04-F01` CreateCredential; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CREDENTIAL_CREATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F73 — `HandleGetCredential(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | credential_id |
| Logical output | SSHCredentialView |
| Responsibility | Get masked credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C04-F08` GetCredential; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CREDENTIAL_GET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F74 — `HandleUpdateCredential(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | credential_id/patch |
| Logical output | SSHCredentialView |
| Responsibility | Update credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C04-F02` UpdateCredential; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CREDENTIAL_UPDATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C02-F75 — `HandleDeleteCredential(w,r)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | credential_id |
| Logical output | DeleteReport |
| Responsibility | Delete credential. |
| Preconditions | 进程上下文有效；依赖由构造函数显式注入。 |
| Direct caller(s) | Actor: HTTP request or browser SSE download |
| Direct callee(s) | `C04-F03` DeleteCredential; `C02-F02` DecodeJSON; `C02-F03` WriteAPIResult |
| State/side effect | May mutate module-owned state or external node state: HTTP 路由、DTO、WebSocket/SSE 会话。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `API_CREDENTIAL_DELETE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C03 — Node Inventory

- PM owner: `PM01`
- Owned paths: `internal/controller/nodes`
- Contract version: `v1`
- Responsibility: 管理节点记录、连接状态、探测摘要和节点级默认策略。
- Owned state: Node、NodeSnapshot 最新值。
- Original dependency rule: CredentialService、SSHTransport、TaskService。
- Function count: 10
- Function points: 30

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 8 | C02-F08->C03-F05, C02-F09->C03-F01, C02-F10->C03-F04, C02-F11->C03-F02, C02-F12->C03-F03, C02-F13->C03-F06… |
| C28 | PM07 | 2 | C28-F01->C03-F05, C28-F02->C03-F05 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 9 | C03-F01->C01-F06, C03-F02->C01-F07, C03-F02->C01-F08, C03-F03->C01-F09, C03-F04->C01-F07, C03-F04->C01-F36… |
| C04 | PM01 | 1 | C03-F06->C04-F04 |
| C05 | PM01 | 4 | C03-F02->C05-F03, C03-F06->C05-F01, C03-F06->C05-F04, C03-F08->C05-F04 |
| C06 | PM00 | 1 | C03-F07->C06-F01 |
| C10 | PM02 | 1 | C03-F10->C10-F02 |
| C22 | PM04 | 2 | C03-F08->C22-F03, C03-F08->C22-F04 |


## C03-F01 — `CreateNode(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | alias/host/port/credential |
| Logical output | Node |
| Responsibility | 创建节点记录，不自动部署。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F09` HandleCreateNode |
| Direct callee(s) | `C01-F06` NodeRepo.Create |
| State/side effect | May mutate module-owned state or external node state: Node、NodeSnapshot 最新值。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `NODE_CREATED`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F02 — `UpdateNode(nodeID, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点字段 patch |
| Logical output | Node |
| Responsibility | 更新别名、SSH、流量模式等。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F11` HandleUpdateNode |
| Direct callee(s) | `C01-F07` NodeRepo.Get; `C01-F08` NodeRepo.Update; `C05-F03` CloseConnection |
| State/side effect | May mutate module-owned state or external node state: Node、NodeSnapshot 最新值。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `连接字段变更后清空连接缓存`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F03 — `DeleteNode(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | DeleteReport |
| Responsibility | 删除中心记录；默认不卸载远端。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F12` HandleDeleteNode |
| Direct callee(s) | `C01-F09` NodeRepo.Delete |
| State/side effect | May mutate module-owned state or external node state: Node、NodeSnapshot 最新值。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `有关联 Draft/Revision 时要求 UI 明确选择级联`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F04 — `GetNode(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | NodeDetail |
| Responsibility | 聚合配置、状态、Slot、证书和用量摘要。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F10` HandleGetNode |
| Direct callee(s) | `C01-F07` NodeRepo.Get; `C01-F36` SnapshotRepo.GetLatest |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不实时 SSH`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F05 — `ListNodes(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | filter/sort |
| Logical output | []NodeSummary |
| Responsibility | Dashboard/Nodes 列表。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C28-F01` GetDashboardSummary; `C28-F02` GetNodeCards; `C02-F08` HandleListNodes |
| Direct callee(s) | `C01-F10` NodeRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `状态来自最近 Snapshot`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F06 — `TestNodeSSH(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | SSHTestResult |
| Responsibility | 执行 `true`、读取 uname/os-release。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F13` HandleTestNodeSSH |
| Direct callee(s) | `C04-F04` ResolveAuth; `C05-F01` Dial; `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `显示 DNS、TCP、认证、命令阶段`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F07 — `ProbeNodeNow(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | Task |
| Responsibility | 创建一次即时探测任务。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F14` HandleProbeNode |
| Direct callee(s) | `C06-F01` CreateTask |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不修改配置`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F08 — `RefreshNodeSnapshot(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | NodeSnapshot |
| Responsibility | 调用 xnode snapshot 并持久化。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: HTTP Node API / Dashboard service |
| Direct callee(s) | `C05-F04` Run; `C22-F03` ParseNodeSnapshot; `C22-F04` StoreNodeSnapshot |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `NODE_SNAPSHOT_UPDATED`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F09 — `CloneNodeRecord(sourceID, overrides)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 源节点、IP/凭据/别名替换 |
| Logical output | Node |
| Responsibility | 只复制节点元数据和默认策略。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F16` HandleCloneNode |
| Direct callee(s) | `C01-F07` NodeRepo.Get; `C01-F06` NodeRepo.Create |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `配置复制由 Template/Draft 模块完成`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C03-F10 — `SetNodeTrafficPolicy(nodeID, policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | mode/quota/reset |
| Logical output | Node |
| Responsibility | 更新 Draft 中策略，Push 后生效。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: HTTP Node API / Dashboard service |
| Direct callee(s) | `C10-F02` PatchDraft |
| State/side effect | May mutate module-owned state or external node state: Node、NodeSnapshot 最新值。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不直接修改远端`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C04 — SSH Credentials

- PM owner: `PM01`
- Owned paths: `internal/controller/credentials`
- Contract version: `v1`
- Responsibility: 保存 root 密码/私钥并为 SSH 模块提供解析后的认证材料。
- Owned state: SSHCredential。
- Original dependency rule: DB；通过 SecretCodec 接口隔离未来加密实现。
- Function count: 9
- Function points: 27

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 5 | C02-F71->C04-F09, C02-F72->C04-F01, C02-F73->C04-F08, C02-F74->C04-F02, C02-F75->C04-F03 |
| C03 | PM01 | 1 | C03-F06->C04-F04 |
| C05 | PM01 | 1 | C05-F02->C04-F04 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 7 | C04-F01->C01-F57, C04-F02->C01-F58, C04-F02->C01-F59, C04-F04->C01-F58, C04-F03->C01-F61, C04-F08->C01-F58… |


## C04-F01 — `CreateCredential(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | name/type/username/secret |
| Logical output | SSHCredential |
| Responsibility | 保存密码或私钥。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F72` HandleCreateCredential |
| Direct callee(s) | `C04-F06` SecretCodec.Encode; `C01-F57` CredentialRepo.Create |
| State/side effect | May mutate module-owned state or external node state: SSHCredential。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `UI 返回 masked 字段`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F02 — `UpdateCredential(id, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | credential patch |
| Logical output | SSHCredential |
| Responsibility | 更新凭据。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F74` HandleUpdateCredential |
| Direct callee(s) | `C04-F06` SecretCodec.Encode; `C01-F58` CredentialRepo.Get; `C01-F59` CredentialRepo.Update |
| State/side effect | May mutate module-owned state or external node state: SSHCredential。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `通知 SSH Pool 丢弃相关连接`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F03 — `DeleteCredential(id)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | credential_id |
| Logical output | DeleteReport |
| Responsibility | 无节点引用时删除。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F75` HandleDeleteCredential |
| Direct callee(s) | `C01-F61` CredentialRepo.Delete |
| State/side effect | May mutate module-owned state or external node state: SSHCredential。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `被引用返回 CREDENTIAL_IN_USE`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F04 — `ResolveAuth(id)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | credential_id |
| Logical output | SSHAuth |
| Responsibility | 解码 secret，构建 password/key signer。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F06` TestNodeSSH; `C05-F02` GetConnection |
| Direct callee(s) | `C04-F07` SecretCodec.Decode; `C01-F58` CredentialRepo.Get |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不写日志明文`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F05 — `MaskCredential(entity)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | Credential |
| Logical output | CredentialView |
| Responsibility | 隐藏密码和私钥内容。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C04-F08` GetCredential |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `只显示类型、名称、更新时间`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F06 — `SecretCodec.Encode(plain)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | []byte |
| Logical output | []byte |
| Responsibility | 编码持久化 secret。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C04-F01` CreateCredential; `C04-F02` UpdateCredential |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `SECRET_ENCODE`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F07 — `SecretCodec.Decode(stored)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | []byte |
| Logical output | []byte |
| Responsibility | 解码认证材料。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C04-F04` ResolveAuth |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `SECRET_DECODE`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F08 — `GetCredential(id)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | credential_id |
| Logical output | SSHCredentialView |
| Responsibility | Read and mask one credential. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F73` HandleGetCredential |
| Direct callee(s) | `C01-F58` CredentialRepo.Get; `C04-F05` MaskCredential |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CREDENTIAL_GET`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C04-F09 — `ListCredentials()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | none |
| Logical output | []SSHCredentialView |
| Responsibility | List masked credentials. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F71` HandleListCredentials |
| Direct callee(s) | `C01-F60` CredentialRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CREDENTIAL_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C05 — SSH/SFTP Transport

- PM owner: `PM01`
- Owned paths: `internal/controller/sshtransport`
- Contract version: `v1`
- Responsibility: 提供所有 Controller -> Node 通信能力。
- Owned state: 连接池、会话、命令结果、SFTP 客户端。
- Original dependency rule: CredentialService；不得依赖 Node/Client 业务。
- Function count: 10
- Function points: 31

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C00 | PM00 | 1 | C00-F08->C05-F03 |
| C03 | PM01 | 4 | C03-F02->C05-F03, C03-F06->C05-F01, C03-F06->C05-F04, C03-F08->C05-F04 |
| C07 | PM01 | 7 | C07-F02->C05-F04, C07-F03->C05-F06, C07-F04->C05-F05, C07-F05->C05-F05, C07-F06->C05-F05, C07-F07->C05-F05… |
| C18 | PM03 | 4 | C18-F04->C05-F05, C18-F06->C05-F05, C18-F07->C05-F04, C18-F08->C05-F04 |
| C19 | PM03 | 2 | C19-F02->C05-F06, C19-F03->C05-F05 |
| C21 | PM05 | 7 | C21-F03->C05-F05, C21-F04->C05-F05, C21-F06->C05-F06, C21-F06->C05-F05, C21-F07->C05-F05, C21-F08->C05-F05… |
| C22 | PM04 | 1 | C22-F02->C05-F04 |
| C23 | PM04 | 3 | C23-F06->C05-F05, C23-F07->C05-F05, C23-F08->C05-F05 |
| C25 | PM06 | 11 | C25-F01->C05-F04, C25-F02->C05-F05, C25-F03->C05-F05, C25-F04->C05-F04, C25-F05->C05-F05, C25-F06->C05-F05… |
| C26 | PM06 | 2 | C26-F03->C05-F05, C26-F05->C05-F10 |
| C27 | PM06 | 4 | C27-F03->C05-F07, C27-F03->C05-F04, C27-F04->C05-F06, C27-F04->C05-F05 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C04 | PM01 | 1 | C05-F02->C04-F04 |


## C05-F01 — `Dial(ctx, endpoint, auth)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | host/port/auth/timeout |
| Logical output | SSHConnection |
| Responsibility | 建立 SSH 连接并启动 keepalive。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F06` TestNodeSSH; `C05-F02` GetConnection |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `分阶段错误 SSH_DNS/SSH_CONNECT/SSH_AUTH`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F02 — `GetConnection(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | SSHConnection |
| Responsibility | 复用健康连接或重连。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C05-F04` Run; `C05-F05` RunStream; `C05-F06` Upload; `C05-F07` Download; `C05-F08` WriteRemoteAtomic; `C05-F09` RemoteStat; `C05-F10` Ping |
| Direct callee(s) | `C04-F04` ResolveAuth; `C05-F01` Dial |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `记录 connect_count`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F03 — `CloseConnection(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | error |
| Responsibility | 关闭缓存连接。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F02` UpdateNode; `C00-F08` WireCredentialInvalidation |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `凭据/IP 变化时调用`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F04 — `Run(ctx, nodeID, command, stdin)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 命令、stdin |
| Logical output | CommandResult |
| Responsibility | 非交互执行，捕获 stdout/stderr/exit code。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F06` TestNodeSSH; `C03-F08` RefreshNodeSnapshot; `C07-F02` ProbeBootstrapEnvironment; `C07-F08` VerifyBootstrap; `C18-F07` GetSlotState; `C18-F08` DeleteUnusedVersion; `C21-F09` GetCertificateStatus; `C22-F02` PollNode; `C25-F01` GetSystemInfo; `C25-F04` ListAvailableKernels; `C27-F03` BackupNode |
| Direct callee(s) | `C05-F02` GetConnection |
| State/side effect | May mutate module-owned state or external node state: 连接池、会话、命令结果、SFTP 客户端。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `记录 command_name，不记录 secret 参数`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F05 — `RunStream(ctx, nodeID, command, sink)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `service` |
| Logical input | 命令、日志 sink |
| Logical output | CommandResult |
| Responsibility | 实时流式输出。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F04` InstallNodeLayout; `C07-F05` InstallNodeSystemd; `C07-F06` InitializeNodeState; `C07-F07` InstallInitialSlots; `C18-F04` InstallVersion; `C18-F06` SwitchActiveSlot; `C19-F03` ApplyDeployment; `C21-F03` UpsertDNSRecord; `C21-F04` SetCloudflareProxy; `C21-F06` PushCertificatePolicy; `C21-F07` IssueCertificateNow; `C21-F08` RenewCertificateNow; `C23-F06` ResetNodeTraffic; `C23-F07` ResetInboundTraffic; `C23-F08` ResetClientTraffic; `C25-F02` RunAptUpdate; `C25-F03` RunSystemUpgrade; `C25-F05` InstallKernel; `C25-F06` SetDefaultKernel; `C25-F07` RebootNode; `C25-F08` ApplyNetworkTuning; `C25-F09` RemoveProviderBloat; `C25-F10` RunCommandTemplate; `C25-F11` RunCustomCommand; `C26-F03` UploadOrInvokeDDScript; `C27-F04` RestoreNode |
| Direct callee(s) | `C05-F02` GetConnection |
| State/side effect | May mutate module-owned state or external node state: 连接池、会话、命令结果、SFTP 客户端。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Task 页面实时显示`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F06 — `Upload(ctx, nodeID, local, remote)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 文件路径 |
| Logical output | TransferResult |
| Responsibility | SFTP 上传。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F03` UploadNodeBinaries; `C19-F02` UploadDeployment; `C21-F06` PushCertificatePolicy; `C27-F04` RestoreNode |
| Direct callee(s) | `C05-F02` GetConnection |
| State/side effect | May mutate module-owned state or external node state: 连接池、会话、命令结果、SFTP 客户端。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `显示 bytes 和速度`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F07 — `Download(ctx, nodeID, remote, local)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 文件路径 |
| Logical output | TransferResult |
| Responsibility | SFTP 下载。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C27-F03` BackupNode |
| Direct callee(s) | `C05-F02` GetConnection |
| State/side effect | May mutate module-owned state or external node state: 连接池、会话、命令结果、SFTP 客户端。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `支持状态/备份文件`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F08 — `WriteRemoteAtomic(nodeID, path, data, mode)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 远端文件内容 |
| Logical output | error |
| Responsibility | 写临时文件后 rename。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services and task handlers |
| Direct callee(s) | `C05-F02` GetConnection |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `仅用于 bootstrap 小文件；配置部署走 bundle`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F09 — `RemoteStat(nodeID, path)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 路径 |
| Logical output | FileInfo |
| Responsibility | 判断文件/版本存在。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services and task handlers |
| Direct callee(s) | `C05-F02` GetConnection |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不存在不算 SSH 失败`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C05-F10 — `Ping(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | latency |
| Responsibility | 执行轻量命令测控制面延迟。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C26-F05` PollSSHAfterDD |
| Direct callee(s) | `C05-F02` GetConnection |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `与网络代理测速区分`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C06 — Task Engine

- PM owner: `PM00`
- Owned paths: `internal/controller/tasks`
- Contract version: `v1`
- Responsibility: 统一管理 Push、安装、证书、系统更新、DD、探测等长操作。
- Owned state: Task、TaskStep、TaskLog、Artifact。
- Original dependency rule: DB、业务 Handler Registry。
- Function count: 10
- Function points: 30

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 1 | C02-F56->C06-F10 |
| C03 | PM01 | 1 | C03-F07->C06-F01 |
| C07 | PM01 | 1 | C07-F09->C06-F01 |
| C21 | PM05 | 1 | C21-F07->C06-F01 |
| C22 | PM04 | 1 | C22-F08->C06-F01 |
| C28 | PM07 | 2 | C28-F01->C06-F09, C28-F04->C06-F09 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 9 | C06-F01->C01-F27, C06-F03->C01-F28, C06-F03->C01-F29, C06-F04->C01-F29, C06-F05->C01-F30, C06-F06->C01-F32… |


## C06-F01 — `CreateTask(kind, nodeID, payload)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 任务类型/节点/payload |
| Logical output | Task |
| Responsibility | 持久化 queued 任务。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F07` ProbeNodeNow; `C06-F08` RetryTask; `C07-F09` RunOneClickBootstrap; `C21-F07` IssueCertificateNow; `C22-F08` TriggerManualProbe |
| Direct callee(s) | `C01-F27` TaskRepo.Create |
| State/side effect | May mutate module-owned state or external node state: Task、TaskStep、TaskLog、Artifact。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `返回 task_id`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F02 — `RegisterHandler(kind, handler)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-013` |
| Function points | 3 |
| Kind | `service` |
| Logical input | kind/handler |
| Logical output | 无 |
| Responsibility | 启动时注册任务处理器。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services / background task runner |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `重复 kind 启动失败`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F03 — `RunTask(ctx, taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | task_id |
| Logical output | TaskResult |
| Responsibility | 按 Handler 执行并管理状态。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services / background task runner |
| Direct callee(s) | `C01-F28` TaskRepo.Get; `C01-F29` TaskRepo.UpdateStatus |
| State/side effect | May mutate module-owned state or external node state: Task、TaskStep、TaskLog、Artifact。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `queued->running->success/failed`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F04 — `SetPhase(taskID, phase, progress)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 阶段/百分比 |
| Logical output | error |
| Responsibility | 更新 UI 进度。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services / background task runner |
| Direct callee(s) | `C01-F29` TaskRepo.UpdateStatus |
| State/side effect | May mutate module-owned state or external node state: Task、TaskStep、TaskLog、Artifact。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `phase 使用稳定枚举`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F05 — `AppendLog(taskID, stream, message)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | stdout/stderr/system |
| Logical output | sequence |
| Responsibility | 追加日志并广播。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services / background task runner |
| Direct callee(s) | `C01-F30` TaskRepo.AppendLog |
| State/side effect | May mutate module-owned state or external node state: Task、TaskStep、TaskLog、Artifact。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `单条限制大小，超长分片`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F06 — `AttachArtifact(taskID, file)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 文件 |
| Logical output | Artifact |
| Responsibility | 登记可下载产物。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services / background task runner |
| Direct callee(s) | `C01-F32` TaskRepo.CreateArtifact |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `编译 JSON、备份、日志`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F07 — `CancelTask(taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-013` |
| Function points | 3 |
| Kind | `service` |
| Logical input | task_id |
| Logical output | CancelResult |
| Responsibility | 取消可取消阶段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services / background task runner |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `DD 启动后不保证可取消`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F08 — `RetryTask(taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 失败任务 |
| Logical output | new Task |
| Responsibility | 复制 payload 创建新任务。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Controller services / background task runner |
| Direct callee(s) | `C01-F28` TaskRepo.Get; `C06-F01` CreateTask |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `原任务保留`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F09 — `ListTasks(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node/kind/status |
| Logical output | []Task |
| Responsibility | 任务页查询。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C28-F01` GetDashboardSummary; `C28-F04` GetRecentTasks |
| Direct callee(s) | `C01-F34` TaskRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `默认倒序`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C06-F10 — `GetTask(taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | task_id |
| Logical output | Task |
| Responsibility | Read task through TaskService. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F56` HandleGetTask |
| Direct callee(s) | `C01-F28` TaskRepo.Get |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `TASK_GET`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C07 — Node Bootstrap

- PM owner: `PM01`
- Owned paths: `internal/controller/bootstrap`
- Contract version: `v1`
- Responsibility: 将一台可 SSH 的 Debian 12/13 转换为受管自治节点。
- Owned state: BootstrapPlan、BootstrapResult。
- Original dependency rule: SSH、Task、Node Package、Core Slot。
- Function count: 9
- Function points: 31

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 1 | C02-F15->C07-F09 |
| C26 | PM06 | 1 | C26-F06->C07-F09 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C05 | PM01 | 7 | C07-F02->C05-F04, C07-F03->C05-F06, C07-F04->C05-F05, C07-F05->C05-F05, C07-F06->C05-F05, C07-F07->C05-F05… |
| C06 | PM00 | 1 | C07-F09->C06-F01 |


## C07-F01 — `BuildBootstrapPlan(nodeID, options)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-003` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 节点、Xray 版本、Agent 版本 |
| Logical output | BootstrapPlan |
| Responsibility | 生成安装步骤。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `计划可在 UI 预览`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F02 — `ProbeBootstrapEnvironment(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | EnvironmentReport |
| Responsibility | 读取 OS、arch、systemd、磁盘、内存、端口。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `只阻止明确不支持 OS/arch`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F03 — `UploadNodeBinaries(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | xnode/xnode-agent/xray |
| Logical output | TransferReport |
| Responsibility | 上传二进制或让节点从官方地址下载。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | `C05-F06` Upload |
| State/side effect | May mutate module-owned state or external node state: BootstrapPlan、BootstrapResult。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `P0 默认 Controller 上传 xnode，Xray 可官方下载`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F04 — `InstallNodeLayout(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | plan |
| Logical output | error |
| Responsibility | 创建 `/opt/xnode`、`/var/lib/xnode`、`/etc/xnode`。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: BootstrapPlan、BootstrapResult。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `BOOTSTRAP_LAYOUT`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F05 — `InstallNodeSystemd(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | unit/timer 模板 |
| Logical output | error |
| Responsibility | 安装 agent、Xray、cert timer。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: BootstrapPlan、BootstrapResult。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `systemctl daemon-reload`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F06 — `InitializeNodeState(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node metadata |
| Logical output | NodeInitResult |
| Responsibility | 调用 `xnode init --json`。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `写 node_id 与 state.db`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F07 — `InstallInitialSlots(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 版本和空配置 |
| Logical output | SlotReport |
| Responsibility | 准备 A/B；A 部署初始配置，B 可为空。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: BootstrapPlan、BootstrapResult。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `BOOTSTRAP_SLOTS`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F08 — `VerifyBootstrap(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | NodeSnapshot |
| Responsibility | 检查 Agent、Xray、Slot、SQLite。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C07-F09` RunOneClickBootstrap |
| Direct callee(s) | `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `成功后 Node 标记 managed`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C07-F09 — `RunOneClickBootstrap(nodeID, options)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `orchestrator` |
| Logical input | 完整输入 |
| Logical output | Task |
| Responsibility | 串联全部步骤。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C26-F06` RebootstrapAfterDD; `C02-F15` HandleBootstrapNode |
| Direct callee(s) | `C07-F01` BuildBootstrapPlan; `C07-F02` ProbeBootstrapEnvironment; `C07-F03` UploadNodeBinaries; `C07-F04` InstallNodeLayout; `C07-F05` InstallNodeSystemd; `C07-F06` InitializeNodeState; `C07-F07` InstallInitialSlots; `C07-F08` VerifyBootstrap; `C06-F01` CreateTask |
| State/side effect | May mutate module-owned state or external node state: BootstrapPlan、BootstrapResult。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `任一步失败保留日志，允许重试`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C08 — Templates & Copy/Reuse

- PM owner: `PM07`
- Owned paths: `internal/controller/templates`
- Contract version: `v1`
- Responsibility: 支持复制整节点或局部配置，减少重复配置。
- Owned state: Template、TemplateVersion。
- Original dependency rule: Draft、Client、Xray Model。
- Function count: 11
- Function points: 32

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 7 | C02-F16->C08-F05, C02-F59->C08-F01, C02-F60->C08-F02, C02-F61->C08-F03, C02-F62->C08-F04, C02-F63->C08-F10… |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 5 | C08-F01->C01-F40, C08-F10->C01-F43, C08-F11->C01-F41, C08-F02->C01-F42, C08-F03->C01-F44 |
| C09 | PM02 | 1 | C08-F08->C09-F04 |
| C10 | PM02 | 7 | C08-F01->C10-F01, C08-F04->C10-F02, C08-F05->C10-F01, C08-F05->C10-F03, C08-F06->C10-F02, C08-F07->C10-F02… |
| C12 | PM02 | 1 | C08-F06->C12-F01 |
| C13 | PM02 | 1 | C08-F07->C13-F01 |


## C08-F01 — `CreateTemplate(type, source)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 类型与配置片段 |
| Logical output | Template |
| Responsibility | 保存可复用快照。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F59` HandleCreateTemplate |
| Direct callee(s) | `C10-F01` GetOrCreateDraft; `C01-F40` TemplateRepo.Create |
| State/side effect | May mutate module-owned state or external node state: Template、TemplateVersion。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `模板内容带 schema_version`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F02 — `UpdateTemplate(id, content)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 模板内容 |
| Logical output | TemplateVersion |
| Responsibility | 创建新版本。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F60` HandleUpdateTemplate |
| Direct callee(s) | `C01-F42` TemplateRepo.Update |
| State/side effect | May mutate module-owned state or external node state: Template、TemplateVersion。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不自动修改现有 Draft`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F03 — `DeleteTemplate(id)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | template_id |
| Logical output | DeleteReport |
| Responsibility | 删除模板定义。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F61` HandleDeleteTemplate |
| Direct callee(s) | `C01-F44` TemplateRepo.Delete |
| State/side effect | May mutate module-owned state or external node state: Template、TemplateVersion。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `已实例化内容不受影响`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F04 — `InstantiateTemplate(templateID, nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 模板、目标节点 |
| Logical output | DraftPatch |
| Responsibility | 深复制到节点 Draft。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F62` HandleInstantiateTemplate |
| Direct callee(s) | `C10-F02` PatchDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `ClientRef 保持全局引用`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F05 — `CloneFullNodeDraft(sourceNodeID, targetNodeID, overrides)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 源/目标/节点字段替换 |
| Logical output | NodeDraft |
| Responsibility | 复制完整配置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F16` HandleCloneNode |
| Direct callee(s) | `C10-F01` GetOrCreateDraft; `C10-F03` ReplaceDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `自动清理源 node_id、IP、证书状态、revision`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F06 — `CopyInbound(sourceNodeID, inboundID, targetNodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 源入站 |
| Logical output | Inbound |
| Responsibility | 复制入站、Transport、Security 与客户端引用。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Template/Clone HTTP API |
| Direct callee(s) | `C12-F01` CreateInbound; `C10-F02` PatchDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `端口/tag 冲突提示用户修改`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F07 — `CopyOutbound(sourceNodeID, outboundID, targetNodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 源出站 |
| Logical output | Outbound |
| Responsibility | 复制出站和高级设置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Template/Clone HTTP API |
| Direct callee(s) | `C13-F01` CreateOutbound; `C10-F02` PatchDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `管理型 Relay 引用不得盲复制`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F08 — `CopyClientSet(clientIDs, targetNodeID, policyDefaults)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端集合 |
| Logical output | []NodeClientBinding |
| Responsibility | 复用相同身份并建立独立节点策略。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Template/Clone HTTP API |
| Direct callee(s) | `C09-F04` AssignClientToNode |
| State/side effect | May mutate module-owned state or external node state: Template、TemplateVersion。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不生成新 UUID/Auth`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F09 — `PreviewCopyDiff(source, target)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 源与目标 Draft |
| Logical output | CopyPreview |
| Responsibility | 列出新增、覆盖和节点特有字段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Template/Clone HTTP API |
| Direct callee(s) | `C10-F07` DiffAgainstApplied |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `UI 确认后执行`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F10 — `ListTemplates(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | TemplateFilter |
| Logical output | []Template |
| Responsibility | List reusable templates. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F63` HandleListTemplates |
| Direct callee(s) | `C01-F43` TemplateRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `TEMPLATE_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C08-F11 — `GetTemplate(templateID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | template_id |
| Logical output | Template |
| Responsibility | Read template and current version. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F64` HandleGetTemplate |
| Direct callee(s) | `C01-F41` TemplateRepo.Get |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `TEMPLATE_GET`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C09 — Global Client & Node Binding

- PM owner: `PM02`
- Owned paths: `internal/controller/clients`
- Contract version: `v1`
- Responsibility: 统一客户端身份，并维护每节点独立配额/到期/绑定。
- Owned state: GlobalClient、NodeClientBinding。
- Original dependency rule: DB、Draft。
- Function count: 12
- Function points: 36

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 7 | C02-F25->C09-F12, C02-F26->C09-F01, C02-F27->C09-F11, C02-F28->C09-F02, C02-F29->C09-F03, C02-F30->C09-F04… |
| C08 | PM07 | 1 | C08-F08->C09-F04 |
| C20 | PM05 | 1 | C20-F03->C09-F01 |
| C23 | PM04 | 1 | C23-F03->C09-F05 |
| C24 | PM07 | 1 | C24-F01->C09-F07 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 12 | C09-F01->C01-F11, C09-F02->C01-F12, C09-F02->C01-F13, C09-F03->C01-F14, C09-F04->C01-F16, C09-F05->C01-F17… |
| C10 | PM02 | 3 | C09-F04->C10-F02, C09-F05->C10-F02, C09-F06->C10-F02 |


## C09-F01 — `CreateClient(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | name/协议身份字段 |
| Logical output | GlobalClient |
| Responsibility | 生成或接受 VLESS UUID、HY2 auth。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F03` GenerateRelayServiceIdentity; `C02-F26` HandleCreateClient |
| Direct callee(s) | `C01-F11` ClientRepo.Create |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `身份唯一性检查`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F02 — `UpdateClient(clientID, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 身份/名称/默认设置 |
| Logical output | GlobalClient |
| Responsibility | 更新全局身份。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F28` HandleUpdateClient |
| Direct callee(s) | `C01-F12` ClientRepo.Get; `C01-F13` ClientRepo.Update |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `影响节点需在 UI 标记待 Push`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F03 — `DeleteClient(clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | client_id |
| Logical output | DeleteReport |
| Responsibility | 删除全局身份及绑定。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F29` HandleDeleteClient |
| Direct callee(s) | `C01-F14` ClientRepo.Delete |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `显示受影响节点`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F04 — `AssignClientToNode(clientID, nodeID, inboundIDs, policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端、节点、入站、配额 |
| Logical output | NodeClientBinding |
| Responsibility | 建立节点独立绑定。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C08-F08` CopyClientSet; `C02-F30` HandleAssignClient |
| Direct callee(s) | `C01-F16` ClientRepo.UpsertBinding; `C10-F02` PatchDraft |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `同节点唯一`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F05 — `UpdateNodeClientPolicy(nodeID, clientID, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | quota/expiry/reset/enabled |
| Logical output | Binding |
| Responsibility | 修改单节点策略。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C09-F10` SetClientEnabled; `C23-F03` SetClientQuota; `C02-F31` HandlePatchNodeClient |
| Direct callee(s) | `C01-F17` ClientRepo.GetBinding; `C01-F16` ClientRepo.UpsertBinding; `C10-F02` PatchDraft |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不影响其他节点`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F06 — `UnassignClientFromNode(nodeID, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 绑定键 |
| Logical output | DeleteReport |
| Responsibility | 从目标 Draft 移除。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Client HTTP API and relay service |
| Direct callee(s) | `C01-F20` ClientRepo.DeleteBinding; `C10-F02` PatchDraft |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Push 后远端移除`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F07 — `ListClientNodes(clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | client_id |
| Logical output | []ClientNodeUsage |
| Responsibility | 展示各节点用量与状态。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C24-F01` BuildClientEndpoints |
| Direct callee(s) | `C01-F19` ClientRepo.ListBindingsByClient |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `另给 sum_total 仅展示`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F08 — `ListNodeClients(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | []NodeClientView |
| Responsibility | 节点详情客户端表。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Client HTTP API and relay service |
| Direct callee(s) | `C01-F18` ClientRepo.ListBindingsByNode |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `合并中心配置和最新节点状态`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F09 — `ResetClientTraffic(nodeID, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点与客户端 |
| Logical output | TrafficResetRequest |
| Responsibility | Build a node/client traffic-reset request for the API/task layer; does not execute traffic logic. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Client HTTP API and relay service |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不影响其他节点`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F10 — `SetClientEnabled(nodeID, clientID, enabled)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点绑定状态 |
| Logical output | Task/Draft |
| Responsibility | 更新 Draft；可选择立即 Push。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Client HTTP API and relay service |
| Direct callee(s) | `C09-F05` UpdateNodeClientPolicy |
| State/side effect | May mutate module-owned state or external node state: GlobalClient、NodeClientBinding。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `VLESS 可热应用，HY2 可重载`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F11 — `GetClient(clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | client_id |
| Logical output | GlobalClient |
| Responsibility | Read global client through ClientService. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F27` HandleGetClient |
| Direct callee(s) | `C01-F12` ClientRepo.Get |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CLIENT_GET`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C09-F12 — `ListClients(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | ClientFilter |
| Logical output | []GlobalClient |
| Responsibility | List global clients through ClientService. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F25` HandleListClients |
| Direct callee(s) | `C01-F15` ClientRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CLIENT_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C10 — Node Draft & Revision

- PM owner: `PM02`
- Owned paths: `internal/controller/drafts`
- Contract version: `v1`
- Responsibility: 管理每节点可编辑 Draft、不可变 Revision 和 Push 前 Diff。
- Owned state: NodeDraft、NodeRevision、RawPatch。
- Original dependency rule: Xray Model、Compiler、DB。
- Function count: 11
- Function points: 35

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 6 | C02-F17->C10-F01, C02-F18->C10-F02, C02-F19->C10-F05, C02-F20->C10-F06, C02-F21->C10-F07, C02-F23->C10-F11 |
| C03 | PM01 | 1 | C03-F10->C10-F02 |
| C08 | PM07 | 7 | C08-F01->C10-F01, C08-F04->C10-F02, C08-F05->C10-F01, C08-F05->C10-F03, C08-F06->C10-F02, C08-F07->C10-F02… |
| C09 | PM02 | 3 | C09-F04->C10-F02, C09-F05->C10-F02, C09-F06->C10-F02 |
| C19 | PM03 | 4 | C19-F01->C10-F05, C19-F01->C10-F06, C19-F01->C10-F08, C19-F05->C10-F02 |
| C20 | PM05 | 4 | C20-F04->C10-F02, C20-F05->C10-F02, C20-F07->C10-F02, C20-F08->C10-F02 |
| C21 | PM05 | 1 | C21-F10->C10-F02 |
| C23 | PM04 | 4 | C23-F01->C10-F02, C23-F02->C10-F02, C23-F03->C10-F02, C23-F09->C10-F01 |
| C27 | PM06 | 2 | C27-F05->C10-F01, C27-F06->C10-F03 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 9 | C10-F01->C01-F21, C10-F02->C01-F21, C10-F02->C01-F22, C10-F03->C01-F22, C10-F07->C01-F24, C10-F08->C01-F23… |
| C11 | PM02 | 2 | C10-F05->C11-F04, C10-F06->C11-F04 |
| C17 | PM02 | 2 | C10-F06->C17-F01, C10-F06->C17-F10 |


## C10-F01 — `GetOrCreateDraft(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | NodeDraft |
| Responsibility | 返回当前 Draft。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C08-F01` CreateTemplate; `C08-F05` CloneFullNodeDraft; `C10-F04` CloneDraft; `C23-F09` BuildTrafficPolicyBundle; `C27-F05` ExportNodeDraft; `C02-F17` HandleGetDraft |
| Direct callee(s) | `C01-F21` DraftRepo.GetOrCreate |
| State/side effect | May mutate module-owned state or external node state: NodeDraft、NodeRevision、RawPatch。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `新节点生成默认 Draft`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F02 — `PatchDraft(nodeID, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 结构化 patch |
| Logical output | NodeDraft |
| Responsibility | 保存 UI 修改。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F10` SetNodeTrafficPolicy; `C08-F04` InstantiateTemplate; `C09-F04` AssignClientToNode; `C09-F05` UpdateNodeClientPolicy; `C09-F06` UnassignClientFromNode; `C10-F10` SetRawConfigPatch; `C19-F05` PushComponent; `C20-F07` UpdateRelayLink; `C20-F08` DeleteRelayLink; `C21-F10` BindHostnameToInbound; `C23-F01` SetNodeQuota; `C23-F02` SetInboundQuota; `C23-F03` SetClientQuota; `C02-F18` HandlePatchDraft; `C08-F06` CopyInbound; `C08-F07` CopyOutbound; `C20-F04` ConfigureLandingInbound; `C20-F05` ConfigureSourceOutbound |
| Direct callee(s) | `C01-F21` DraftRepo.GetOrCreate; `C01-F22` DraftRepo.Save |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `递增 draft_version`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F03 — `ReplaceDraft(nodeID, document)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 完整 Draft |
| Logical output | NodeDraft |
| Responsibility | Raw/import 场景整体替换。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C08-F05` CloneFullNodeDraft; `C10-F04` CloneDraft; `C27-F06` ImportNodeDraft |
| Direct callee(s) | `C01-F22` DraftRepo.Save |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `先做 schema 基础验证`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F04 — `CloneDraft(sourceID, targetID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 源/目标节点 |
| Logical output | NodeDraft |
| Responsibility | 调用模板复制规则。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node editor HTTP API and deployment service |
| Direct callee(s) | `C10-F01` GetOrCreateDraft; `C10-F03` ReplaceDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不复制应用状态`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F05 — `ValidateDraft(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Draft |
| Logical output | ValidationReport |
| Responsibility | 跨引用、端口、组合和必填检查。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F01` PrepareDeployment; `C02-F19` HandleValidateDraft |
| Direct callee(s) | `C11-F04` BuildNodeIR |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `错误定位到 JSON path/UI field`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F06 — `CompilePreview(nodeID, targetSlot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | Draft + Slot version |
| Logical output | CompilePreview |
| Responsibility | 生成 IR、Xray JSON、warnings。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F01` PrepareDeployment; `C02-F20` HandleCompileDraft |
| Direct callee(s) | `C11-F04` BuildNodeIR; `C17-F01` CompileNode; `C17-F10` BuildCompileTrace |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不连接节点`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F07 — `DiffAgainstApplied(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | Draft/last revision |
| Logical output | StructuredDiff |
| Responsibility | 显示业务层和 JSON 层 Diff。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C08-F09` PreviewCopyDiff; `C02-F21` HandleDiffDraft |
| Direct callee(s) | `C01-F24` DraftRepo.GetRevision |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `供 Push 确认`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F08 — `CreateRevision(nodeID, compiled)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `service` |
| Logical input | 编译结果 |
| Logical output | NodeRevision |
| Responsibility | 保存不可变 Revision。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F01` PrepareDeployment |
| Direct callee(s) | `C01-F23` DraftRepo.CreateRevision |
| State/side effect | May mutate module-owned state or external node state: NodeDraft、NodeRevision、RawPatch。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `生成 revision_id`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F09 — `ResetDraftToRevision(nodeID, revisionID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 目标 revision |
| Logical output | NodeDraft |
| Responsibility | 从历史恢复为新 Draft。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node editor HTTP API and deployment service |
| Direct callee(s) | `C01-F24` DraftRepo.GetRevision; `C01-F22` DraftRepo.Save |
| State/side effect | May mutate module-owned state or external node state: NodeDraft、NodeRevision、RawPatch。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不直接 Push`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F10 — `SetRawConfigPatch(nodeID, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | JSON Merge/Patch |
| Logical output | NodeDraft |
| Responsibility | 保存高级补丁。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node editor HTTP API and deployment service |
| Direct callee(s) | `C10-F02` PatchDraft |
| State/side effect | May mutate module-owned state or external node state: NodeDraft、NodeRevision、RawPatch。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `应用顺序在编译后；UI 明确显示`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C10-F11 — `ListRevisions(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | []NodeRevision |
| Responsibility | List node revisions through DraftService. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F23` HandleListRevisions |
| Direct callee(s) | `C01-F25` DraftRepo.ListRevisions |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `REVISION_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C11 — Xray Neutral Model / IR

- PM owner: `PM02`
- Owned paths: `internal/xraymodel/ir`
- Contract version: `v1`
- Responsibility: 把 UI 业务对象规范化为可编译的 Xray IR，隔离 UI 与最终 JSON。
- Owned state: IR 类型、引用图、schema version。
- Original dependency rule: 只依赖 contracts；不依赖 SSH/DB。
- Function count: 7
- Function points: 19

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C10 | PM02 | 2 | C10-F05->C11-F04, C10-F06->C11-F04 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C12 | PM02 | 2 | C11-F04->C12-F09, C11-F04->C12-F10 |
| C13 | PM02 | 7 | C11-F04->C13-F05, C11-F04->C13-F06, C11-F04->C13-F07, C11-F04->C13-F08, C11-F04->C13-F09, C11-F04->C13-F10… |


## C11-F01 — `NormalizeDraft(draft)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-002` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | NodeDraft |
| Logical output | NormalizedDraft |
| Responsibility | 补默认值、排序、清理 UI-only 字段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `输出 warnings`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C11-F02 — `ResolveReferences(draft, clients, profiles)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | Draft 与引用对象 |
| Logical output | ResolvedIR |
| Responsibility | 展开 ClientRef、证书、Template 值。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `缺失引用返回 VALIDATION_REF_MISSING`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C11-F03 — `ValidateGraph(ir)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-002` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | ResolvedIR |
| Logical output | ValidationReport |
| Responsibility | 检查 tag、端口、ID、依赖循环。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `错误带 object_id/path`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C11-F04 — `BuildNodeIR(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | resolved objects |
| Logical output | NodeIR |
| Responsibility | 生成节点完整中间模型。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C10-F05` ValidateDraft; `C10-F06` CompilePreview |
| Direct callee(s) | `C11-F01` NormalizeDraft; `C11-F02` ResolveReferences; `C11-F03` ValidateGraph; `C12-F09` BuildVLESSInboundIR; `C12-F10` BuildHysteria2InboundIR; `C13-F05` BuildFreedomOutboundIR; `C13-F06` BuildVLESSOutboundIR; `C13-F07` BuildHysteria2OutboundIR; `C13-F08` BuildWireGuardOutboundIR; `C13-F09` BuildSocksOutboundIR; `C13-F10` BuildHTTPOutboundIR; `C13-F11` BuildBlackholeOutboundIR; `C11-F05` ComputeIRFingerprint |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不写最终 Xray 字段别名`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C11-F05 — `ComputeIRFingerprint(ir)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-002` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | NodeIR |
| Logical output | sha256 string |
| Responsibility | 用于 Diff/cache，不用于安全校验。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `相同语义应稳定`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C11-F06 — `UpgradeIRSchema(old)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 旧 schema |
| Logical output | 新 IR |
| Responsibility | 执行显式迁移。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Draft validation/compiler pipeline |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `每次升级有 golden test`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C11-F07 — `MergeRawPatch(rendered, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-002` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 最终 JSON 与用户 patch |
| Logical output | JSON |
| Responsibility | 按定义顺序应用 Raw Patch。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Draft validation/compiler pipeline |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `patch 冲突返回 path`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C12 — Inbound Configuration

- PM owner: `PM02`
- Owned paths: `internal/xraymodel/inbound`
- Contract version: `v1`
- Responsibility: 维护现代入站及其协议、传输、安全、客户端和默认出站绑定。
- Owned state: InboundConfig。
- Original dependency rule: Client、Transport、Security、Outbound。
- Function count: 10
- Function points: 27

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C08 | PM07 | 1 | C08-F06->C12-F01 |
| C11 | PM02 | 2 | C11-F04->C12-F09, C11-F04->C12-F10 |
| C20 | PM05 | 2 | C20-F04->C12-F01, C20-F06->C12-F06 |
| C21 | PM05 | 1 | C21-F11->C12-F01 |

## Outgoing module connections

None; module is a leaf/provider.


## C12-F01 — `CreateInbound(nodeID, input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | common/protocol/transport/security |
| Logical output | InboundConfig |
| Responsibility | 创建 Draft 入站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C08-F06` CopyInbound; `C20-F04` ConfigureLandingInbound; `C21-F11` BuildCFXHTTPPreset |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: InboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `自动生成稳定 tag`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F02 — `UpdateInbound(nodeID, inboundID, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | patch |
| Logical output | InboundConfig |
| Responsibility | 修改入站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor and IR builder |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: InboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `保留 object_id，允许 tag 修改`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F03 — `DeleteInbound(nodeID, inboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | ID |
| Logical output | DeleteReport |
| Responsibility | 删除并解除 Client/Relay 引用。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor and IR builder |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: InboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `管理型 landing inbound 需从 Relay 删除`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F04 — `DuplicateInbound(nodeID, inboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | ID |
| Logical output | InboundConfig |
| Responsibility | 同节点复制并生成新 tag/端口待修改。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor and IR builder |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `客户端身份引用保持`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F05 — `BindInboundClients(inboundID, clientIDs)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 入站与全局客户端 |
| Logical output | InboundConfig |
| Responsibility | 设置允许的客户端集合。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor and IR builder |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `客户端必须已绑定节点或自动创建默认 Binding`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F06 — `SetInboundOutbound(inboundID, outboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 入站、默认出站 |
| Logical output | InboundConfig |
| Responsibility | 指定唯一默认出口。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F06` BindSourceInbounds |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: InboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `编译器生成最小路由规则`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F07 — `SetInboundQuota(inboundID, policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | quota/reset/enabled |
| Logical output | InboundConfig |
| Responsibility | 配置本地入站额度。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor and IR builder |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: InboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Push 后 Agent 执行`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F08 — `ValidateInboundCombination(inbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-004` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 入站对象 |
| Logical output | ValidationReport |
| Responsibility | 协议/传输/安全兼容矩阵。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C12-F09` BuildVLESSInboundIR; `C12-F10` BuildHysteria2InboundIR |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不允许静默替换用户选择`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F09 — `BuildVLESSInboundIR(inbound, clients)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | VLESS 入站 |
| Logical output | InboundIR |
| Responsibility | 映射 clients、decryption、flow 等。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C12-F08` ValidateInboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `VLESS Encryption 与 flow 单独处理`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C12-F10 — `BuildHysteria2InboundIR(inbound, clients)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | HY2 入站 |
| Logical output | InboundIR |
| Responsibility | 生成 version=2、users 与 Hysteria transport。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C12-F08` ValidateInboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `安全必须满足 HY2 组合`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C13 — Outbound Configuration

- PM owner: `PM02`
- Owned paths: `internal/xraymodel/outbound`
- Contract version: `v1`
- Responsibility: 维护直接出口、代理出口、中转出口和阻断出口。
- Owned state: OutboundConfig。
- Original dependency rule: Transport、Security、Advanced Stream。
- Function count: 12
- Function points: 28

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C08 | PM07 | 1 | C08-F07->C13-F01 |
| C11 | PM02 | 7 | C11-F04->C13-F05, C11-F04->C13-F06, C11-F04->C13-F07, C11-F04->C13-F08, C11-F04->C13-F09, C11-F04->C13-F10… |
| C20 | PM05 | 1 | C20-F05->C13-F01 |

## Outgoing module connections

None; module is a leaf/provider.


## C13-F01 — `CreateOutbound(nodeID, input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | protocol/common/stream |
| Logical output | OutboundConfig |
| Responsibility | 创建出站并生成 tag。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C08-F07` CopyOutbound; `C20-F05` ConfigureSourceOutbound |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: OutboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `默认 Freedom 存在且不可重复 tag`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F02 — `UpdateOutbound(nodeID, outboundID, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | patch |
| Logical output | OutboundConfig |
| Responsibility | 修改地址、认证、stream。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor, relay service and IR builder |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: OutboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `更新引用检查`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F03 — `DeleteOutbound(nodeID, outboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | ID |
| Logical output | DeleteReport |
| Responsibility | 删除未被入站绑定的出站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor, relay service and IR builder |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: OutboundConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `被引用返回 OUTBOUND_IN_USE`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F04 — `DuplicateOutbound(nodeID, outboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | ID |
| Logical output | OutboundConfig |
| Responsibility | 复制出站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Node Xray editor, relay service and IR builder |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `管理型 Relay 出站转为普通副本或禁止`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F05 — `BuildFreedomOutboundIR(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | FreedomConfig |
| Logical output | OutboundIR |
| Responsibility | 支持 domainStrategy、redirect、fragment、noises、proxyProtocol、finalRules。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C13-F12` ValidateOutboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `常用字段表单化，高级字段可 Raw`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F06 — `BuildVLESSOutboundIR(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | VLESS server/identity |
| Logical output | OutboundIR |
| Responsibility | 生成落地/中转 VLESS 出站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C13-F12` ValidateOutboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `要求加密组合满足 Relay 规则`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F07 — `BuildHysteria2OutboundIR(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | HY2 address/port |
| Logical output | OutboundIR |
| Responsibility | version=2 + Hysteria transport/TLS/FinalMask。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C13-F12` ValidateOutboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `UDP 参数在 quicParams`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F08 — `BuildWireGuardOutboundIR(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | WG/WARP 配置 |
| Logical output | OutboundIR |
| Responsibility | 生成 WireGuard 出站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C13-F12` ValidateOutboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `支持 interface 与 reserved bytes`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F09 — `BuildSocksOutboundIR(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | SOCKS server/auth |
| Logical output | OutboundIR |
| Responsibility | 生成 SOCKS5 上游。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C13-F12` ValidateOutboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `UDP 支持由目标配置决定`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F10 — `BuildHTTPOutboundIR(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | HTTP server/auth |
| Logical output | OutboundIR |
| Responsibility | 生成 HTTP 上游。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C13-F12` ValidateOutboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `明确仅 TCP`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F11 — `BuildBlackholeOutboundIR(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | response type |
| Logical output | OutboundIR |
| Responsibility | 生成阻断出站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C11-F04` BuildNodeIR |
| Direct callee(s) | `C13-F12` ValidateOutboundCombination |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `用于手工绑定`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C13-F12 — `ValidateOutboundCombination(outbound)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-005` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 出站对象 |
| Logical output | ValidationReport |
| Responsibility | 协议/transport/security/FinalMask 检查。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C13-F05` BuildFreedomOutboundIR; `C13-F06` BuildVLESSOutboundIR; `C13-F07` BuildHysteria2OutboundIR; `C13-F08` BuildWireGuardOutboundIR; `C13-F09` BuildSocksOutboundIR; `C13-F10` BuildHTTPOutboundIR; `C13-F11` BuildBlackholeOutboundIR |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `错误路径返回 UI`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C14 — Transport Configuration

- PM owner: `PM02`
- Owned paths: `internal/xraymodel/transport`
- Contract version: `v1`
- Responsibility: 独立建模现代 Transport，并提供协议兼容矩阵。
- Owned state: Raw/XHTTP/WS/gRPC/Hysteria transport settings。
- Original dependency rule: 不依赖 Security；只接受 Security 作为验证参数。
- Function count: 9
- Function points: 23

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C17 | PM02 | 10 | C17-F02->C14-F04, C17-F02->C14-F05, C17-F02->C14-F06, C17-F02->C14-F07, C17-F02->C14-F08, C17-F03->C14-F04… |

## Outgoing module connections

None; module is a leaf/provider.


## C14-F01 — `CreateTransport(kind)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-006` |
| Function points | 3 |
| Kind | `service` |
| Logical input | raw/xhttp/ws/grpc/hysteria |
| Logical output | TransportConfig |
| Responsibility | 生成该类型默认值。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: Raw/XHTTP/WS/gRPC/Hysteria transport settings。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `默认值参考目标 Xray/3x-ui`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F02 — `UpdateTransport(config, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-006` |
| Function points | 3 |
| Kind | `service` |
| Logical input | Transport patch |
| Logical output | TransportConfig |
| Responsibility | 修改字段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: Raw/XHTTP/WS/gRPC/Hysteria transport settings。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `类型切换时保留独立草稿缓存可由 UI 实现`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F03 — `ValidateTransport(kind, config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-006` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 类型与配置 |
| Logical output | ValidationReport |
| Responsibility | 范围、互斥、必填检查。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C14-F04` RenderRawSettings; `C14-F05` RenderXHTTPSettings; `C14-F06` RenderWebSocketSettings; `C14-F07` RenderGRPCSettings; `C14-F08` RenderHysteriaSettings |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `如 XMUX maxConcurrency/maxConnections 互斥`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F04 — `RenderRawSettings(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | RawConfig |
| Logical output | JSON object |
| Responsibility | header none/http、request/response。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C14-F03` ValidateTransport |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不混入 sockopt`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F05 — `RenderXHTTPSettings(config, side)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `pure_or_adapter` |
| Logical input | XHTTP + inbound/outbound |
| Logical output | JSON object |
| Responsibility | 输出对应 xhttpSettings；过滤 UI-only 字段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C14-F03` ValidateTransport |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `区分 inbound/outbound-only 字段`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F06 — `RenderWebSocketSettings(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | WS config |
| Logical output | JSON object |
| Responsibility | path、host、headers、heartbeatPeriod、acceptProxyProtocol。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C14-F03` ValidateTransport |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `headers 往返不丢失`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F07 — `RenderGRPCSettings(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | gRPC config |
| Logical output | JSON object |
| Responsibility | serviceName、authority、multiMode。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C14-F03` ValidateTransport |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `保留版本支持的高级字段`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F08 — `RenderHysteriaSettings(config, side)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Hysteria config |
| Logical output | JSON object |
| Responsibility | version=2、auth、udpIdleTimeout、masquerade。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C14-F03` ValidateTransport |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `Inbound users 可覆盖共享 auth`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C14-F09 — `TransportCapabilities(kind, xrayVersion)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-006` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 类型/版本 |
| Logical output | CapabilitySet |
| Responsibility | 决定字段是否展示/编译。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `版本变化集中处理`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C15 — Security Configuration

- PM owner: `PM02`
- Owned paths: `internal/xraymodel/security`
- Contract version: `v1`
- Responsibility: 独立维护 None、TLS、REALITY；管理证书引用；VLESS Encryption 仍归协议层。
- Owned state: SecurityConfig、TLSConfig、RealityConfig。
- Original dependency rule: CertificateProfile；不得依赖 Transport 实现。
- Function count: 8
- Function points: 20

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C17 | PM02 | 6 | C17-F02->C15-F03, C17-F02->C15-F04, C17-F02->C15-F08, C17-F03->C15-F03, C17-F03->C15-F04, C17-F03->C15-F08 |

## Outgoing module connections

None; module is a leaf/provider.


## C15-F01 — `CreateSecurity(kind)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-007` |
| Function points | 3 |
| Kind | `service` |
| Logical input | none/tls/reality |
| Logical output | SecurityConfig |
| Responsibility | 生成默认设置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler and certificate UI |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: SecurityConfig、TLSConfig、RealityConfig。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `None 不产生 settings`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C15-F02 — `ValidateSecurity(config, protocol, transport, side)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-007` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 安全与组合 |
| Logical output | ValidationReport |
| Responsibility | 检查可用组合和客户端/服务端字段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C15-F03` RenderTLSSettings; `C15-F04` RenderRealitySettings |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不自动降级为 none`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C15-F03 — `RenderTLSSettings(config, side)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | TLS config |
| Logical output | JSON object |
| Responsibility | 生成 tlsSettings。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C15-F02` ValidateSecurity |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `证书路径与客户端 allowInsecure 分开`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C15-F04 — `RenderRealitySettings(config, side)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Reality config |
| Logical output | JSON object |
| Responsibility | 生成 realitySettings。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C15-F02` ValidateSecurity |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `服务端/客户端字段各自过滤`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C15-F05 — `GenerateRealityKeyPair(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-007` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 目标节点或本地工具 |
| Logical output | KeyPair |
| Responsibility | 通过节点 Xray 命令生成。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler and certificate UI |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `结果写 Draft，不写普通日志私钥`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C15-F06 — `GenerateRealityShortID()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-007` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | string |
| Responsibility | 生成有效 shortId。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler and certificate UI |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `UI 可重新生成`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C15-F07 — `BindCertificate(securityID, certProfileID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-007` |
| Function points | 3 |
| Kind | `service` |
| Logical input | TLS 与证书 |
| Logical output | SecurityConfig |
| Responsibility | 引用节点证书路径策略。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler and certificate UI |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `REALITY 不需要证书`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C15-F08 — `RenderVLESSEncryption(protocolConfig, side)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-008` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | VLESS decryption/encryption/flow |
| Logical output | JSON fields |
| Responsibility | 在协议 settings/client link 层输出。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不得写到 stream security`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C16 — Advanced Stream: Sockopt / Happy Eyeballs / FinalMask / Mux

- PM owner: `PM02`
- Owned paths: `internal/xraymodel/advanced`
- Contract version: `v1`
- Responsibility: 集中维护所有可复用的低层传输和混淆能力。
- Owned state: SockoptConfig、HappyEyeballsConfig、FinalMaskConfig、MuxConfig。
- Original dependency rule: Transport/Outbound 只引用。
- Function count: 10
- Function points: 23

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C17 | PM02 | 8 | C17-F02->C16-F03, C17-F02->C16-F06, C17-F02->C16-F08, C17-F02->C16-F09, C17-F03->C16-F03, C17-F03->C16-F06… |

## Outgoing module connections

None; module is a leaf/provider.


## C16-F01 — `NormalizeSockopt(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-009` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Sockopt |
| Logical output | Sockopt |
| Responsibility | 将 0/空值按 wire 规则省略。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C16-F03` RenderSockopt |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不把文档示例值强制写入所有配置`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F02 — `ValidateSockopt(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-009` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Sockopt |
| Logical output | ValidationReport |
| Responsibility | 检查 enum、范围和 HE 前置条件。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C16-F03` RenderSockopt |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `Happy Eyeballs + AsIs 返回错误/提示`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F03 — `RenderSockopt(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Sockopt |
| Logical output | JSON object |
| Responsibility | 输出完整 sockopt。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C16-F01` NormalizeSockopt; `C16-F02` ValidateSockopt |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `保留 customSockopt`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F04 — `NormalizeHappyEyeballs(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-009` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | HE config |
| Logical output | HE config |
| Responsibility | 默认 tryDelayMs/interleave/maxConcurrentTry。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `明确 prioritizeIPv6`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F05 — `ValidateFinalMask(config, transport)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-009` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | FinalMask |
| Logical output | ValidationReport |
| Responsibility | TCP/UDP mask 类型、QUIC 参数范围。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C16-F06` RenderFinalMask |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `非 QUIC transport 也可按 Xray 能力允许部分 mask`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F06 — `RenderFinalMask(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `pure_or_adapter` |
| Logical input | FinalMask |
| Logical output | JSON object |
| Responsibility | 输出 tcp/udp masks 和 quicParams。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C16-F05` ValidateFinalMask |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `空数组省略`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F07 — `ValidateXMUX(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-009` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | XMUX |
| Logical output | ValidationReport |
| Responsibility | maxConcurrency/maxConnections 互斥。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C16-F08` RenderXMUX |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `范围字符串原样保留`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F08 — `RenderXMUX(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | XMUX |
| Logical output | JSON object |
| Responsibility | 作为 XHTTP 子对象输出。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | `C16-F07` ValidateXMUX |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `UI-only enableXmux 移除`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F09 — `RenderMux(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-009` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Mux/XUDP config |
| Logical output | JSON object |
| Responsibility | 生成 outbound mux。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `XUDP 策略按版本能力`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C16-F10 — `CapabilityForAdvancedField(field, version)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-010` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 字段与 Xray 版本 |
| Logical output | bool/reason |
| Responsibility | 控制 UI 与编译。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Xray compiler |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Debug 页可查看能力矩阵`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C17 — Xray Compiler

- PM owner: `PM02`
- Owned paths: `internal/xraymodel/compiler`
- Contract version: `v1`
- Responsibility: 把 NodeIR 编译为特定 Xray 版本可运行 JSON，并生成节点部署 bundle。
- Owned state: 无持久化；编译产物。
- Original dependency rule: Xray Model/Capabilities；不得依赖 SSH。
- Function count: 10
- Function points: 42

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C10 | PM02 | 2 | C10-F06->C17-F01, C10-F06->C17-F10 |
| C19 | PM03 | 1 | C19-F01->C17-F09 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C14 | PM02 | 10 | C17-F02->C14-F04, C17-F02->C14-F05, C17-F02->C14-F06, C17-F02->C14-F07, C17-F02->C14-F08, C17-F03->C14-F04… |
| C15 | PM02 | 6 | C17-F02->C15-F03, C17-F02->C15-F04, C17-F02->C15-F08, C17-F03->C15-F03, C17-F03->C15-F04, C17-F03->C15-F08 |
| C16 | PM02 | 8 | C17-F02->C16-F03, C17-F02->C16-F06, C17-F02->C16-F08, C17-F02->C16-F09, C17-F03->C16-F03, C17-F03->C16-F06… |


## C17-F01 — `CompileNode(ir, targetVersion)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | NodeIR/Xray version |
| Logical output | CompiledNode |
| Responsibility | 编译完整 config。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C10-F06` CompilePreview |
| Direct callee(s) | `C17-F02` CompileInbounds; `C17-F03` CompileOutbounds; `C17-F04` CompileMinimalRouting; `C17-F05` CompilePolicyStats; `C17-F06` CompileLocalAPI; `C17-F07` ApplyRawPatch; `C17-F08` RenderCanonicalJSON; `C17-F10` BuildCompileTrace |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `输出 warnings、field provenance`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F02 — `CompileInbounds(ir)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `service` |
| Logical input | InboundIR 列表 |
| Logical output | []JSON |
| Responsibility | 逐入站编译。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F01` CompileNode |
| Direct callee(s) | `C14-F04` RenderRawSettings; `C14-F05` RenderXHTTPSettings; `C14-F06` RenderWebSocketSettings; `C14-F07` RenderGRPCSettings; `C14-F08` RenderHysteriaSettings; `C15-F03` RenderTLSSettings; `C15-F04` RenderRealitySettings; `C15-F08` RenderVLESSEncryption; `C16-F03` RenderSockopt; `C16-F06` RenderFinalMask; `C16-F08` RenderXMUX; `C16-F09` RenderMux |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `错误包含 inbound_id`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F03 — `CompileOutbounds(ir)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `service` |
| Logical input | OutboundIR 列表 |
| Logical output | []JSON |
| Responsibility | 逐出站编译。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F01` CompileNode |
| Direct callee(s) | `C14-F04` RenderRawSettings; `C14-F05` RenderXHTTPSettings; `C14-F06` RenderWebSocketSettings; `C14-F07` RenderGRPCSettings; `C14-F08` RenderHysteriaSettings; `C15-F03` RenderTLSSettings; `C15-F04` RenderRealitySettings; `C15-F08` RenderVLESSEncryption; `C16-F03` RenderSockopt; `C16-F06` RenderFinalMask; `C16-F08` RenderXMUX; `C16-F09` RenderMux |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `保证唯一 tag`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F04 — `CompileMinimalRouting(ir)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-011` |
| Function points | 4 |
| Kind | `service` |
| Logical input | 入站默认出站映射 |
| Logical output | routing JSON |
| Responsibility | 仅生成 inboundTag -> outboundTag 规则。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F01` CompileNode |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不提供用户通用路由`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F05 — `CompilePolicyStats(ir)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-011` |
| Function points | 4 |
| Kind | `service` |
| Logical input | 流量/用户 level |
| Logical output | policy/stats JSON |
| Responsibility | 打开 inbound/outbound/user uplink/downlink 统计。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F01` CompileNode |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Agent 所需统计必须完整`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F06 — `CompileLocalAPI(ir)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-011` |
| Function points | 4 |
| Kind | `service` |
| Logical input | API 监听参数 |
| Logical output | api/inbound/rule JSON |
| Responsibility | Xray gRPC API 仅监听 127.0.0.1。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F01` CompileNode |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `端口由 Node 配置固定`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F07 — `ApplyRawPatch(config, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-012` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 编译 JSON/patch |
| Logical output | JSON |
| Responsibility | 最后应用用户高级 patch。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F01` CompileNode |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: 无持久化；编译产物。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `patch 后重新结构验证`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F08 — `RenderCanonicalJSON(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-012` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | JSON tree |
| Logical output | []byte |
| Responsibility | 稳定缩进与键顺序（可选）。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C17-F01` CompileNode; `C17-F09` BuildDeploymentBundle |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `便于 Diff`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F09 — `BuildDeploymentBundle(revision, compiled)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `pure_or_adapter` |
| Logical input | Revision/JSON/策略 |
| Logical output | Bundle |
| Responsibility | 生成 core-neutral manifest、`core/config.json`、policy、slot metadata；P0 `core_type=xray`，不向 consumer 暴露 `XrayJSON`。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F01` PrepareDeployment |
| Direct callee(s) | `C17-F08` RenderCanonicalJSON |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `Bundle 不承载 SSH 凭据；core_type/core_version 必须明确`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C17-F10 — `BuildCompileTrace(ir, config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM02` |
| Implementation owner | `Worker` / `WP-PM02-012` |
| Function points | 4 |
| Kind | `pure_or_adapter` |
| Logical input | IR/JSON |
| Logical output | TraceMap |
| Responsibility | 记录 UI object -> JSON path。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C10-F06` CompilePreview; `C17-F01` CompileNode |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `用于 Debug 和错误定位`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C18 — Core Version & Slot Planning

- PM owner: `PM03`
- Owned paths: `internal/controller/coreversions`
- Contract version: `v1`
- Responsibility: 在 Controller 管理 Xray 版本选择、Slot 目标和更新计划。
- Owned state: CoreVersion、SlotPlan。
- Original dependency rule: Task、Deployment。
- Function count: 8
- Function points: 29

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 4 | C02-F33->C18-F07, C02-F34->C18-F04, C02-F35->C18-F05, C02-F36->C18-F06 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C05 | PM01 | 4 | C18-F04->C05-F05, C18-F06->C05-F05, C18-F07->C05-F04, C18-F08->C05-F04 |
| C19 | PM03 | 1 | C18-F05->C19-F04 |


## C18-F01 — `ListConfiguredXrayVersions()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | []CoreVersion |
| Responsibility | 列出已缓存/常用版本。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Core/slot HTTP API |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `允许手工输入版本`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C18-F02 — `FetchOfficialVersionList()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 官方 release 地址 |
| Logical output | []CoreVersion |
| Responsibility | 供 UI 刷新版本列表。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Core/slot HTTP API |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败不影响已有版本`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C18-F03 — `CreateSlotPlan(nodeID, slot, version)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/槽/版本 |
| Logical output | SlotPlan |
| Responsibility | 决定安装或复用二进制。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Core/slot HTTP API |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: CoreVersion、SlotPlan。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `只允许 xray`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C18-F04 — `InstallVersion(nodeID, slot, version)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 目标槽 |
| Logical output | Task |
| Responsibility | 调用远端 xnode 安装。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F34` HandleInstallSlot |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: CoreVersion、SlotPlan。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `从官方源下载，不做额外签名/checksum`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C18-F05 — `StageRevisionToSlot(nodeID, slot, revisionID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 槽与配置 |
| Logical output | Task |
| Responsibility | 将配置部署到非 Active 或指定槽。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F35` HandleStageSlot |
| Direct callee(s) | `C19-F04` PushNodeConfig |
| State/side effect | May mutate module-owned state or external node state: CoreVersion、SlotPlan。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Active 覆盖需 UI 明确`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C18-F06 — `SwitchActiveSlot(nodeID, targetSlot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | A/B |
| Logical output | Task |
| Responsibility | 手动切换。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F36` HandleActivateSlot |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: CoreVersion、SlotPlan。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败恢复原 Active`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C18-F07 — `GetSlotState(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id |
| Logical output | SlotSummary |
| Responsibility | 读取最近快照。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F33` HandleGetSlots |
| Direct callee(s) | `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `可即时探测`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C18-F08 — `DeleteUnusedVersion(nodeID, version)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 版本 |
| Logical output | Task |
| Responsibility | 删除未被 A/B 使用的版本。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Core/slot HTTP API |
| Direct callee(s) | `C05-F04` Run |
| State/side effect | May mutate module-owned state or external node state: CoreVersion、SlotPlan。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `使用中返回 conflict`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C19 — Deployment / Push

- PM owner: `PM03`
- Owned paths: `internal/controller/deployment`
- Contract version: `v1`
- Responsibility: 把中心 Revision 可靠地上传并应用到单节点。
- Owned state: Deployment、Task、Revision apply result。
- Original dependency rule: Compiler、SSH、Node xnode。
- Function count: 8
- Function points: 36

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 2 | C02-F22->C19-F04, C02-F24->C19-F08 |
| C18 | PM03 | 1 | C18-F05->C19-F04 |
| C20 | PM05 | 1 | C20-F13->C19-F04 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 2 | C19-F06->C01-F26, C19-F08->C01-F24 |
| C05 | PM01 | 2 | C19-F02->C05-F06, C19-F03->C05-F05 |
| C10 | PM02 | 4 | C19-F01->C10-F05, C19-F01->C10-F06, C19-F01->C10-F08, C19-F05->C10-F02 |
| C17 | PM02 | 1 | C19-F01->C17-F09 |


## C19-F01 — `PrepareDeployment(nodeID, draftID, slot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/Draft/目标槽 |
| Logical output | DeploymentPlan |
| Responsibility | Validate、Compile、CreateRevision、BuildBundle。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F04` PushNodeConfig |
| Direct callee(s) | `C10-F05` ValidateDraft; `C10-F06` CompilePreview; `C10-F08` CreateRevision; `C17-F09` BuildDeploymentBundle |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败不连接节点`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C19-F02 — `UploadDeployment(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | Bundle |
| Logical output | RemoteBundle |
| Responsibility | SFTP 上传到 `/var/lib/xnode/inbox`。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F04` PushNodeConfig |
| Direct callee(s) | `C05-F06` Upload |
| State/side effect | May mutate module-owned state or external node state: Deployment、Task、Revision apply result。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `显示 bytes/progress`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C19-F03 — `ApplyDeployment(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | remote bundle path |
| Logical output | NodeApplyResult |
| Responsibility | SSH 执行 `xnode deploy apply --json`。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F04` PushNodeConfig |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: Deployment、Task、Revision apply result。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Agent 返回逐阶段结果`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C19-F04 — `PushNodeConfig(nodeID, options)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `orchestrator` |
| Logical input | node/slot/switch_after |
| Logical output | Task |
| Responsibility | 完整 Push 流程。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C18-F05` StageRevisionToSlot; `C19-F05` PushComponent; `C19-F08` RollbackToRevision; `C02-F22` HandlePushNode; `C20-F13` DeployRelayLink |
| Direct callee(s) | `C19-F01` PrepareDeployment; `C19-F02` UploadDeployment; `C19-F03` ApplyDeployment; `C19-F06` FinalizeDeployment |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `单节点操作`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C19-F05 — `PushComponent(nodeID, componentPatch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 单节点局部配置修改 |
| Logical output | Task |
| Responsibility | 实际仍创建完整 Revision 并 Push。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Push/rollback HTTP API and task handler |
| Direct callee(s) | `C10-F02` PatchDraft; `C19-F04` PushNodeConfig |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `避免远端碎片状态`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C19-F06 — `FinalizeDeployment(result)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | NodeApplyResult |
| Logical output | Revision status |
| Responsibility | 更新 last_applied_revision 与 Snapshot。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C19-F04` PushNodeConfig |
| Direct callee(s) | `C01-F26` DraftRepo.SetAppliedRevision |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `远端成功但中心写库失败时下次探测可恢复显示`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C19-F07 — `GetDeploymentDiff(nodeID, revisionID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 历史/当前 |
| Logical output | Diff |
| Responsibility | 业务对象 + JSON Diff。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Push/rollback HTTP API and task handler |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `UI 可下载`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C19-F08 — `RollbackToRevision(nodeID, revisionID, slot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 历史 revision |
| Logical output | Task |
| Responsibility | 重新部署历史配置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F24` HandleRollbackRevision |
| Direct callee(s) | `C01-F24` DraftRepo.GetRevision; `C19-F04` PushNodeConfig |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `流量状态不随 Revision 回滚`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C20 — Encrypted Relay / Landing

- PM owner: `PM05`
- Owned paths: `internal/controller/relay`
- Contract version: `v1`
- Responsibility: 快速创建入口机到落地机的加密中转链，并自动生成两端配置。
- Owned state: RelayLink、managed inbound/outbound/service client。
- Original dependency rule: Node Draft、Inbound、Outbound、Security。
- Function count: 13
- Function points: 38

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 5 | C02-F41->C20-F11, C02-F42->C20-F01, C02-F43->C20-F07, C02-F44->C20-F08, C02-F45->C20-F13 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 5 | C20-F01->C01-F45, C20-F07->C01-F47, C20-F08->C01-F49, C20-F11->C01-F48, C20-F12->C01-F46 |
| C09 | PM02 | 1 | C20-F03->C09-F01 |
| C10 | PM02 | 4 | C20-F04->C10-F02, C20-F05->C10-F02, C20-F07->C10-F02, C20-F08->C10-F02 |
| C12 | PM02 | 2 | C20-F04->C12-F01, C20-F06->C12-F06 |
| C13 | PM02 | 1 | C20-F05->C13-F01 |
| C19 | PM03 | 1 | C20-F13->C19-F04 |


## C20-F01 — `CreateRelayLink(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | source/landing/source inbounds/mode |
| Logical output | RelayLink |
| Responsibility | 创建 service client、落地入站、源出站并绑定。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F42` HandleCreateRelay |
| Direct callee(s) | `C20-F02` BuildRelayPreset; `C20-F03` GenerateRelayServiceIdentity; `C20-F04` ConfigureLandingInbound; `C20-F05` ConfigureSourceOutbound; `C20-F06` BindSourceInbounds; `C20-F09` ValidateRelayEncryption; `C20-F10` PreviewRelayDeployOrder; `C01-F45` RelayRepo.Create |
| State/side effect | May mutate module-owned state or external node state: RelayLink、managed inbound/outbound/service client。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `仅一层中转`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F02 — `BuildRelayPreset(mode)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `Worker` / `WP-PM05-001` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 三种 mode |
| Logical output | RelayPreset |
| Responsibility | 生成默认低开销加密组合。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F01` CreateRelayLink |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `默认 VLESS RAW REALITY`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F03 — `GenerateRelayServiceIdentity(mode)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 模式 |
| Logical output | Global/managed credential |
| Responsibility | 生成专用 UUID/Auth。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F01` CreateRelayLink |
| Direct callee(s) | `C09-F01` CreateClient |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不与用户客户端混用`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F04 — `ConfigureLandingInbound(link)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 落地节点/端口 |
| Logical output | InboundConfig |
| Responsibility | 创建 managed inbound。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F01` CreateRelayLink |
| Direct callee(s) | `C12-F01` CreateInbound; `C10-F02` PatchDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `默认只允许 service client`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F05 — `ConfigureSourceOutbound(link)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 落地地址/协议 |
| Logical output | OutboundConfig |
| Responsibility | 创建 managed outbound。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F01` CreateRelayLink |
| Direct callee(s) | `C13-F01` CreateOutbound; `C10-F02` PatchDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `绑定 stream/security`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F06 — `BindSourceInbounds(link, ids)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 源入站列表 |
| Logical output | DraftPatch |
| Responsibility | 设置默认出站。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F01` CreateRelayLink |
| Direct callee(s) | `C12-F06` SetInboundOutbound |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `生成最小路由`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F07 — `UpdateRelayLink(id, patch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 地址/端口/mode |
| Logical output | RelayLink |
| Responsibility | 同步修改两端 Draft。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F43` HandleUpdateRelay |
| Direct callee(s) | `C10-F02` PatchDraft; `C01-F47` RelayRepo.Update |
| State/side effect | May mutate module-owned state or external node state: RelayLink、managed inbound/outbound/service client。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `需要分别 Push 两节点`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F08 — `DeleteRelayLink(id)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | relay_id |
| Logical output | DeletePlan |
| Responsibility | 删除 managed 对象并解除绑定。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F44` HandleDeleteRelay |
| Direct callee(s) | `C10-F02` PatchDraft; `C01-F49` RelayRepo.Delete |
| State/side effect | May mutate module-owned state or external node state: RelayLink、managed inbound/outbound/service client。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不自动删除普通用户对象`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F09 — `ValidateRelayEncryption(link)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `Worker` / `WP-PM05-001` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | link |
| Logical output | ValidationReport |
| Responsibility | 禁止明文链路。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F01` CreateRelayLink |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `None security 仅在启用 VLESS Encryption 且模式允许时通过`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F10 — `PreviewRelayDeployOrder(link)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `Worker` / `WP-PM05-001` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | link |
| Logical output | []Step |
| Responsibility | 先落地后入口。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F01` CreateRelayLink; `C20-F13` DeployRelayLink |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `UI 按顺序 Push`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F11 — `ListRelayLinks(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | RelayFilter |
| Logical output | []RelayLink |
| Responsibility | List relay definitions. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F41` HandleListRelays |
| Direct callee(s) | `C01-F48` RelayRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `RELAY_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F12 — `GetRelayLink(relayID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | relay_id |
| Logical output | RelayLink |
| Responsibility | Read relay definition. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C20-F13` DeployRelayLink |
| Direct callee(s) | `C01-F46` RelayRepo.Get |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `RELAY_GET`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C20-F13 — `DeployRelayLink(relayID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | relay_id |
| Logical output | []Task |
| Responsibility | Deploy landing then source according to preview order. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F45` HandleDeployRelay |
| Direct callee(s) | `C20-F12` GetRelayLink; `C20-F10` PreviewRelayDeployOrder; `C19-F04` PushNodeConfig |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `RELAY_DEPLOY`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C21 — Domain / Cloudflare / Certificate

- PM owner: `PM05`
- Owned paths: `internal/controller/certificates`
- Contract version: `v1`
- Responsibility: 管理业务域名、Cloudflare DNS、节点本地 ACME 签发和续签。
- Owned state: DNSProvider、Hostname、CertificateProfile、CertificateState。
- Original dependency rule: Node Draft、SSH、Task。
- Function count: 14
- Function points: 41

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 9 | C02-F46->C21-F07, C02-F47->C21-F08, C02-F48->C21-F09, C02-F65->C21-F12, C02-F66->C21-F01, C02-F67->C21-F13… |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 7 | C21-F04->C01-F53, C21-F01->C01-F50, C21-F12->C01-F51, C21-F02->C01-F52, C21-F13->C01-F54, C21-F05->C01-F55… |
| C05 | PM01 | 7 | C21-F03->C05-F05, C21-F04->C05-F05, C21-F06->C05-F06, C21-F06->C05-F05, C21-F07->C05-F05, C21-F08->C05-F05… |
| C06 | PM00 | 1 | C21-F07->C06-F01 |
| C10 | PM02 | 1 | C21-F10->C10-F02 |
| C12 | PM02 | 1 | C21-F11->C12-F01 |


## C21-F01 — `CreateCloudflareProvider(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | name/token/zone |
| Logical output | DNSProvider |
| Responsibility | 保存 CF 配置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F66` HandleCreateCloudflareProvider |
| Direct callee(s) | `C01-F50` CloudflareRepo.CreateProvider |
| State/side effect | May mutate module-owned state or external node state: DNSProvider、Hostname、CertificateProfile、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `P0 不做复杂权限审计`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F02 — `CreateHostname(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | fqdn/node/address/proxied |
| Logical output | Hostname |
| Responsibility | 建立域名与节点绑定。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F68` HandleCreateHostname |
| Direct callee(s) | `C01-F52` CloudflareRepo.CreateHostname |
| State/side effect | May mutate module-owned state or external node state: DNSProvider、Hostname、CertificateProfile、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `支持 A/AAAA`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F03 — `UpsertDNSRecord(hostnameID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | hostname |
| Logical output | Task |
| Responsibility | 通过 Controller 或节点脚本调用 CF API。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Domain/certificate HTTP API and task handler |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: DNSProvider、Hostname、CertificateProfile、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `记录 record id/结果`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F04 — `SetCloudflareProxy(hostnameID, proxied)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 橙云开关 |
| Logical output | Task |
| Responsibility | 修改 DNS proxied。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Domain/certificate HTTP API and task handler |
| Direct callee(s) | `C05-F05` RunStream; `C01-F53` CloudflareRepo.UpdateHostname |
| State/side effect | May mutate module-owned state or external node state: DNSProvider、Hostname、CertificateProfile、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `与证书操作分离`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F05 — `CreateCertificateProfile(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | hostname/CA/mode/path |
| Logical output | CertificateProfile |
| Responsibility | 定义节点证书策略。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F70` HandleCreateCertificateProfile |
| Direct callee(s) | `C01-F55` CertificateRepo.CreateProfile |
| State/side effect | May mutate module-owned state or external node state: DNSProvider、Hostname、CertificateProfile、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `默认 ACME DNS-01`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F06 — `PushCertificatePolicy(nodeID, profileID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/策略/token |
| Logical output | Task |
| Responsibility | 写节点配置并安装 timer。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Domain/certificate HTTP API and task handler |
| Direct callee(s) | `C05-F06` Upload; `C05-F05` RunStream |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `token 留在节点供自治续签`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F07 — `IssueCertificateNow(nodeID, profileID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/策略 |
| Logical output | Task |
| Responsibility | 执行 `xnode cert issue`。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F46` HandleIssueCertificate |
| Direct callee(s) | `C06-F01` CreateTask; `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: DNSProvider、Hostname、CertificateProfile、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `结果回写状态`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F08 — `RenewCertificateNow(nodeID, profileID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/策略 |
| Logical output | Task |
| Responsibility | 执行强制续签。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F47` HandleRenewCertificate |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: DNSProvider、Hostname、CertificateProfile、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `允许 Xray reload/restart`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F09 — `GetCertificateStatus(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | []CertificateState |
| Responsibility | 显示域名、到期、最近续签。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F48` HandleGetCertificateStatus |
| Direct callee(s) | `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `来自 snapshot`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F10 — `BindHostnameToInbound(nodeID, inboundID, hostnameID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 绑定 |
| Logical output | Draft |
| Responsibility | 设置 address/SNI/cert。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Domain/certificate HTTP API and task handler |
| Direct callee(s) | `C10-F02` PatchDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CF XHTTP/TLS 向导使用`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F11 — `BuildCFXHTTPPreset(input)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | node/hostname/port |
| Logical output | DraftPatch |
| Responsibility | 生成 VLESS Encryption + XHTTP + TLS + CF 配置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: Domain/certificate HTTP API and task handler |
| Direct callee(s) | `C12-F01` CreateInbound |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `协议/transport/security 分层保存`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F12 — `ListCloudflareProviders()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | none |
| Logical output | []CloudflareProvider |
| Responsibility | List Cloudflare provider credentials. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F65` HandleListCloudflareProviders |
| Direct callee(s) | `C01-F51` CloudflareRepo.ListProviders |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CF_PROVIDER_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F13 — `ListHostnames(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | HostnameFilter |
| Logical output | []Hostname |
| Responsibility | List hostnames and DNS/proxy state. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F67` HandleListHostnames |
| Direct callee(s) | `C01-F54` CloudflareRepo.ListHostnames |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `HOSTNAME_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C21-F14 — `ListCertificateProfiles(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | CertificateProfileFilter |
| Logical output | []CertificateProfile |
| Responsibility | List certificate policies. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F69` HandleListCertificateProfiles |
| Direct callee(s) | `C01-F56` CertificateRepo.ListProfiles |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CERT_PROFILE_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C22 — Telemetry & Probe

- PM owner: `PM04`
- Owned paths: `internal/controller/telemetry`
- Contract version: `v1`
- Responsibility: 定期拉取节点系统、Xray、Slot、证书和流量摘要。
- Owned state: NodeSnapshot、MetricSample、NodeEvent 缓存。
- Original dependency rule: SSH、Task、DB。
- Function count: 8
- Function points: 22

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C00 | PM00 | 1 | C00-F05->C22-F01 |
| C03 | PM01 | 2 | C03-F08->C22-F03, C03-F08->C22-F04 |
| C26 | PM06 | 1 | C26-F08->C22-F08 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 3 | C22-F04->C01-F35, C22-F06->C01-F38, C22-F07->C01-F38 |
| C05 | PM01 | 1 | C22-F02->C05-F04 |
| C06 | PM00 | 1 | C22-F08->C06-F01 |


## C22-F01 — `ScheduleNodePolling()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点列表 |
| Logical output | 无 |
| Responsibility | 按每节点间隔创建轻量探测。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C00-F05` StartController |
| Direct callee(s) | `C22-F02` PollNode |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `默认 30 秒`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C22-F02 — `PollNode(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | NodeSnapshot |
| Responsibility | SSH 执行 `xnode snapshot --json`。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C22-F01` ScheduleNodePolling |
| Direct callee(s) | `C05-F04` Run; `C22-F03` ParseNodeSnapshot; `C22-F04` StoreNodeSnapshot |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败标记 offline，不影响节点`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C22-F03 — `ParseNodeSnapshot(raw)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-001` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | JSON |
| Logical output | NodeSnapshot |
| Responsibility | 契约版本校验与映射。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F08` RefreshNodeSnapshot; `C22-F02` PollNode |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `原始 JSON 可供 Debug 下载`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C22-F04 — `StoreNodeSnapshot(snapshot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | snapshot |
| Logical output | error |
| Responsibility | 更新 latest 与可选历史。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C03-F08` RefreshNodeSnapshot; `C22-F02` PollNode |
| Direct callee(s) | `C01-F35` SnapshotRepo.UpsertLatest |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `状态转换生成 event`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C22-F05 — `ComputeConnectionState(previous, current)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-001` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 前后快照 |
| Logical output | state/event |
| Responsibility | online/offline/degraded。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: poll scheduler and manual probe API |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不主动修复节点`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C22-F06 — `GetSystemHistory(nodeID, range)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/时间 |
| Logical output | Series |
| Responsibility | CPU/mem/disk/network。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: poll scheduler and manual probe API |
| Direct callee(s) | `C01-F38` SnapshotRepo.QueryTraffic |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `历史保留可配置`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C22-F07 — `GetXrayHistory(nodeID, range)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/时间 |
| Logical output | Series |
| Responsibility | Xray RSS、restart、连接、流量。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: poll scheduler and manual probe API |
| Direct callee(s) | `C01-F38` SnapshotRepo.QueryTraffic |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `用于图表`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C22-F08 — `TriggerManualProbe(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | Task |
| Responsibility | 立即采集详细状态。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C26-F08` FinalizeDD |
| Direct callee(s) | `C06-F01` CreateTask |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不等待周期`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C23 — Traffic & Quota Controller View

- PM owner: `PM04`
- Owned paths: `internal/controller/traffic`
- Contract version: `v1`
- Responsibility: 配置节点/入站/客户端计量策略，展示节点上报状态并下发重置。
- Owned state: TrafficPolicy、UsageView、ResetCommand。
- Original dependency rule: Client、Node、Telemetry；实际执行在 Node。
- Function count: 10
- Function points: 28

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 5 | C02-F32->C23-F08, C02-F37->C23-F04, C02-F38->C23-F06, C02-F39->C23-F07, C02-F40->C23-F05 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 3 | C23-F04->C01-F36, C23-F05->C01-F36, C23-F10->C01-F36 |
| C05 | PM01 | 3 | C23-F06->C05-F05, C23-F07->C05-F05, C23-F08->C05-F05 |
| C09 | PM02 | 1 | C23-F03->C09-F05 |
| C10 | PM02 | 4 | C23-F01->C10-F02, C23-F02->C10-F02, C23-F03->C10-F02, C23-F09->C10-F01 |


## C23-F01 — `SetNodeQuota(nodeID, quota, resetPolicy, mode)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点策略 |
| Logical output | Draft |
| Responsibility | 配置节点总额度。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: traffic/quota HTTP API |
| Direct callee(s) | `C10-F02` PatchDraft |
| State/side effect | May mutate module-owned state or external node state: TrafficPolicy、UsageView、ResetCommand。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `mode 仅两种`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F02 — `SetInboundQuota(nodeID, inboundID, policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 入站策略 |
| Logical output | Draft |
| Responsibility | 配置入站总额度。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: traffic/quota HTTP API |
| Direct callee(s) | `C10-F02` PatchDraft |
| State/side effect | May mutate module-owned state or external node state: TrafficPolicy、UsageView、ResetCommand。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `可禁用额度`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F03 — `SetClientQuota(nodeID, clientID, policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点客户端策略 |
| Logical output | Binding |
| Responsibility | 配置用户额度/到期。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: traffic/quota HTTP API |
| Direct callee(s) | `C10-F02` PatchDraft; `C09-F05` UpdateNodeClientPolicy |
| State/side effect | May mutate module-owned state or external node state: TrafficPolicy、UsageView、ResetCommand。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `节点独立`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F04 — `GetNodeTraffic(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | NodeTrafficView |
| Responsibility | 显示 node/inbound/outbound/client usage。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F37` HandleGetNodeTraffic |
| Direct callee(s) | `C01-F36` SnapshotRepo.GetLatest |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `数据来自最新 snapshot`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F05 — `GetClientTrafficAcrossNodes(clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端 |
| Logical output | ClientAggregateView |
| Responsibility | 按节点列出并计算展示总和。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F40` HandleGetClientTraffic |
| Direct callee(s) | `C01-F36` SnapshotRepo.GetLatest |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `总和不参与任何节点执行`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F06 — `ResetNodeTraffic(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | Task |
| Responsibility | 远端重置 node cycle。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F38` HandleResetNodeTraffic |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: TrafficPolicy、UsageView、ResetCommand。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不默认重置 client`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F07 — `ResetInboundTraffic(nodeID, inboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/入站 |
| Logical output | Task |
| Responsibility | 远端重置入站 cycle。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F39` HandleResetInboundTraffic |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: TrafficPolicy、UsageView、ResetCommand。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `作用域明确`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F08 — `ResetClientTraffic(nodeID, clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/客户端 |
| Logical output | Task |
| Responsibility | 远端重置用户 cycle。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F32` HandleResetNodeClient |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: TrafficPolicy、UsageView、ResetCommand。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `只改单节点`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F09 — `BuildTrafficPolicyBundle(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | Draft 策略 |
| Logical output | TrafficPolicyDocument |
| Responsibility | 随配置 bundle 下发。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: traffic/quota HTTP API |
| Direct callee(s) | `C10-F01` GetOrCreateDraft |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `配置 Push 不改变 usage`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C23-F10 — `ExplainUnavailable(nodeID, clientID, inboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 状态组合 |
| Logical output | []Reason |
| Responsibility | 返回 node/inbound/client/expiry 原因。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: traffic/quota HTTP API |
| Direct callee(s) | `C01-F36` SnapshotRepo.GetLatest |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `UI 显示精确阻断层级`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C24 — Static Subscription & Export

- PM owner: `PM07`
- Owned paths: `internal/controller/export`
- Contract version: `v1`
- Responsibility: 在局域网 UI 中按需生成静态客户端文件。
- Owned state: ExportProfile、临时 Artifact。
- Original dependency rule: Client、Node Draft/Applied Endpoint、Link Builder。
- Function count: 9
- Function points: 25

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 1 | C02-F55->C24-F09 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C09 | PM02 | 1 | C24-F01->C09-F07 |


## C24-F01 — `BuildClientEndpoints(clientID, selection)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 客户端/节点/入站选择 |
| Logical output | []Endpoint |
| Responsibility | 展开可用连接。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C24-F02` BuildVLESSShareLink; `C24-F03` BuildHysteria2ShareLink; `C24-F04` ExportRawLinks; `C24-F05` ExportBase64; `C24-F06` ExportXrayClientJSON; `C24-F07` ExportAllClients; `C24-F08` PreviewExport |
| Direct callee(s) | `C09-F07` ListClientNodes |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `可选择 Draft 或 last applied，默认 applied`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F02 — `BuildVLESSShareLink(endpoint, client)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | VLESS 配置 |
| Logical output | URI |
| Responsibility | 生成 VLESS URI。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: LAN export dialog/API |
| Direct callee(s) | `C24-F01` BuildClientEndpoints |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `包含 transport/security/encryption/flow`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F03 — `BuildHysteria2ShareLink(endpoint, client)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | HY2 配置 |
| Logical output | URI |
| Responsibility | 生成 hysteria2 URI。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: LAN export dialog/API |
| Direct callee(s) | `C24-F01` BuildClientEndpoints |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `保留 ALPN、FinalMask 等可编码字段`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F04 — `ExportRawLinks(clientID, selection)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 选择 |
| Logical output | text file |
| Responsibility | 每行一个 URI。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C24-F09` ExportStaticSubscription |
| Direct callee(s) | `C24-F01` BuildClientEndpoints |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `静态下载`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F05 — `ExportBase64(clientID, selection)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 选择 |
| Logical output | text file |
| Responsibility | Base64 URI 列表。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C24-F09` ExportStaticSubscription |
| Direct callee(s) | `C24-F01` BuildClientEndpoints |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不启动订阅 server`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F06 — `ExportXrayClientJSON(clientID, selection)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 选择/本地端口 |
| Logical output | JSON file |
| Responsibility | 生成 Xray 客户端配置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C24-F09` ExportStaticSubscription |
| Direct callee(s) | `C24-F01` BuildClientEndpoints |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `P0 支持`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F07 — `ExportAllClients(selection)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端集合 |
| Logical output | zip |
| Responsibility | 批量静态导出。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: LAN export dialog/API |
| Direct callee(s) | `C24-F01` BuildClientEndpoints |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `仅局域网下载`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F08 — `PreviewExport(selection)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 选择 |
| Logical output | ExportPreview |
| Responsibility | UI 预览节点/标签/链接。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C24-F09` ExportStaticSubscription |
| Direct callee(s) | `C24-F01` BuildClientEndpoints |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不保存长期 URL`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C24-F09 — `ExportStaticSubscription(selection, format)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | selection/format |
| Logical output | Artifact |
| Responsibility | Dispatch to selected static export renderer. |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F55` HandleExportSubscription |
| Direct callee(s) | `C24-F08` PreviewExport; `C24-F04` ExportRawLinks; `C24-F05` ExportBase64; `C24-F06` ExportXrayClientJSON |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `EXPORT_STATIC`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C25 — System Operations & Kernel Update

- PM owner: `PM06`
- Owned paths: `internal/controller/systemops`
- Contract version: `v1`
- Responsibility: 通过 UI 执行常用系统管理、内核更新、优化和自定义命令。
- Owned state: SystemOperationTask、CommandTemplate。
- Original dependency rule: SSH、Task、Node SystemOps。
- Function count: 11
- Function points: 33

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 5 | C02-F49->C25-F03, C02-F50->C25-F04, C02-F51->C25-F05, C02-F52->C25-F07, C02-F53->C25-F11 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C05 | PM01 | 11 | C25-F01->C05-F04, C25-F02->C05-F05, C25-F03->C05-F05, C25-F04->C05-F04, C25-F05->C05-F05, C25-F06->C05-F05… |


## C25-F01 — `GetSystemInfo(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | SystemInfo |
| Responsibility | 读取 OS/kernel/packages/services。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: system operations HTTP API/task handler |
| Direct callee(s) | `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `来自 snapshot 或即时任务`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F02 — `RunAptUpdate(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | Task |
| Responsibility | 执行 apt update。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: system operations HTTP API/task handler |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `实时输出`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F03 — `RunSystemUpgrade(nodeID, options)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | upgrade/dist-upgrade |
| Logical output | Task |
| Responsibility | 升级系统包。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F49` HandleSystemUpgrade |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `完成后提示是否重启`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F04 — `ListAvailableKernels(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | []KernelPackage |
| Responsibility | 读取 apt 可安装内核。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F50` HandleKernelList |
| Direct callee(s) | `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Debian 12/13`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F05 — `InstallKernel(nodeID, package)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 内核包 |
| Logical output | Task |
| Responsibility | 安装指定内核。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F51` HandleKernelInstall |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不自动 DD`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F06 — `SetDefaultKernel(nodeID, kernel)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 版本 |
| Logical output | Task |
| Responsibility | 更新启动项。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: system operations HTTP API/task handler |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `实现由 Node adapter`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F07 — `RebootNode(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | Task |
| Responsibility | 执行 reboot 并轮询 SSH 恢复。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F52` HandleNodeReboot |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `期间状态 offline 属正常`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F08 — `ApplyNetworkTuning(nodeID, preset)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | BBR/FQ/TFO/sysctl preset |
| Logical output | Task |
| Responsibility | 应用常用优化。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: system operations HTTP API/task handler |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `模块化脚本`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F09 — `RemoveProviderBloat(nodeID, selections)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 服务/包列表 |
| Logical output | Task |
| Responsibility | 停止/卸载用户选择的监控或冗余组件。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: system operations HTTP API/task handler |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不自动猜测全部服务`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F10 — `RunCommandTemplate(nodeID, templateID, params)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 模板参数 |
| Logical output | Task |
| Responsibility | 渲染受控命令并运行。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: system operations HTTP API/task handler |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `显示最终命令（secret 除外）`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C25-F11 — `RunCustomCommand(nodeID, command)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 用户输入命令 |
| Logical output | Task |
| Responsibility | 单次非交互执行。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F53` HandleRunCommand |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: SystemOperationTask、CommandTemplate。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `UI 显示 stdout/stderr/exit code`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C26 — DD / Reinstall

- PM owner: `PM06`
- Owned paths: `internal/controller/dd`
- Contract version: `v1`
- Responsibility: 从中心发起单节点 Debian 重装，并在 SSH 恢复后回填 XPanel/Xray 状态。
- Owned state: DDPlan、DDTaskState、RestorePackage。
- Original dependency rule: Backup、SSH、Bootstrap、Deployment。
- Function count: 9
- Function points: 67

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 1 | C02-F54->C26-F01 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 1 | C26-F09->C01-F28 |
| C05 | PM01 | 2 | C26-F03->C05-F05, C26-F05->C05-F10 |
| C07 | PM01 | 1 | C26-F06->C07-F09 |
| C22 | PM04 | 1 | C26-F08->C22-F08 |
| C27 | PM06 | 2 | C26-F02->C27-F03, C26-F07->C27-F04 |


## C26-F01 — `CreateDDPlan(nodeID, options)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `orchestrator` |
| Logical input | Debian12/13/root密码/hostname/network |
| Logical output | DDPlan |
| Responsibility | 生成重装计划和脚本参数。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F54` HandleStartDD |
| Direct callee(s) | `C26-F02` CapturePreDDState |
| State/side effect | May mutate module-owned state or external node state: DDPlan、DDTaskState、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `P0 adapter 参考 bin456789/reinstall`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F02 — `CapturePreDDState(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | RestorePackage |
| Responsibility | 拉取 slot、配置、证书策略、流量状态、xnode DB 导出。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C26-F01` CreateDDPlan |
| Direct callee(s) | `C27-F03` BackupNode |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败允许 UI 强制继续`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F03 — `UploadOrInvokeDDScript(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | DD plan |
| Logical output | CommandResult |
| Responsibility | 下载/执行选定脚本。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: DD HTTP API/task handler |
| Direct callee(s) | `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: DDPlan、DDTaskState、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `记录脚本版本和命令`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F04 — `MarkDDRebooting(taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `Worker` / `WP-PM06-001` |
| Function points | 8 |
| Kind | `service` |
| Logical input | 任务 |
| Logical output | error |
| Responsibility | 进入等待 SSH 阶段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: DD HTTP API/task handler |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: DDPlan、DDTaskState、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `SSH 中断不记任务失败`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F05 — `PollSSHAfterDD(nodeID, expected)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | IP/port |
| Logical output | SSHRecovery |
| Responsibility | 周期重连并识别新系统。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: DD HTTP API/task handler |
| Direct callee(s) | `C05-F10` Ping |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `超时由用户再次继续探测`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F06 — `RebootstrapAfterDD(nodeID, restore)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | 恢复包 |
| Logical output | TaskSteps |
| Responsibility | 安装 xnode、Xray Slot、systemd。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: DD HTTP API/task handler |
| Direct callee(s) | `C07-F09` RunOneClickBootstrap |
| State/side effect | May mutate module-owned state or external node state: DDPlan、DDTaskState、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `复用 Bootstrap 模块`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F07 — `RestoreNodeState(nodeID, restore)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | RestorePackage |
| Logical output | RestoreReport |
| Responsibility | 恢复配置、客户端策略、usage、证书策略。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: DD HTTP API/task handler |
| Direct callee(s) | `C27-F04` RestoreNode |
| State/side effect | May mutate module-owned state or external node state: DDPlan、DDTaskState、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `先恢复 state.db，再部署配置`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F08 — `FinalizeDD(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | NodeSnapshot |
| Responsibility | 启动 Active Slot并探测。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: DD HTTP API/task handler |
| Direct callee(s) | `C22-F08` TriggerManualProbe |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `更新 Controller 状态`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C26-F09 — `ResumeDDTask(taskID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | 中断任务 |
| Logical output | Task |
| Responsibility | 从已持久化阶段继续。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: DD HTTP API/task handler |
| Direct callee(s) | `C01-F28` TaskRepo.Get |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `避免浏览器刷新丢失`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C27 — Backup / Import / Export

- PM owner: `PM06`
- Owned paths: `internal/controller/backup`
- Contract version: `v1`
- Responsibility: 备份 Controller 数据与单节点可恢复状态。
- Owned state: BackupManifest、RestorePackage。
- Original dependency rule: DB、SSH、Node。
- Function count: 6
- Function points: 23

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C26 | PM06 | 2 | C26-F02->C27-F03, C26-F07->C27-F04 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 2 | C27-F01->C01-F03, C27-F02->C01-F04 |
| C05 | PM01 | 4 | C27-F03->C05-F07, C27-F03->C05-F04, C27-F04->C05-F06, C27-F04->C05-F05 |
| C10 | PM02 | 2 | C27-F05->C10-F01, C27-F06->C10-F03 |


## C27-F01 — `BackupController()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | Artifact |
| Responsibility | SQLite + 配置文件打包。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: backup/import/export HTTP API/task handler |
| Direct callee(s) | `C01-F03` BackupControllerDB |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `从 UI 下载`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C27-F02 — `RestoreController(file)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `service` |
| Logical input | 备份包 |
| Logical output | Task |
| Responsibility | 校验基本格式并恢复。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: backup/import/export HTTP API/task handler |
| Direct callee(s) | `C01-F04` RestoreControllerDB |
| State/side effect | May mutate module-owned state or external node state: BackupManifest、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `重启 Controller 后生效`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C27-F03 — `BackupNode(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | Artifact |
| Responsibility | 调用 xnode export-state 并下载。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C26-F02` CapturePreDDState |
| Direct callee(s) | `C05-F07` Download; `C05-F04` Run |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `包括 state DB、slots metadata、config、cert policy`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C27-F04 — `RestoreNode(nodeID, package)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/备份 |
| Logical output | Task |
| Responsibility | 上传并调用 xnode import-state。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C26-F07` RestoreNodeState |
| Direct callee(s) | `C05-F06` Upload; `C05-F05` RunStream |
| State/side effect | May mutate module-owned state or external node state: BackupManifest、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不自动切换 Slot，除非选项指定`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C27-F05 — `ExportNodeDraft(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点 |
| Logical output | JSON/YAML artifact |
| Responsibility | 导出中心 Draft。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: backup/import/export HTTP API/task handler |
| Direct callee(s) | `C10-F01` GetOrCreateDraft |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `可用于人工保存`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C27-F06 — `ImportNodeDraft(nodeID, file)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点/文件 |
| Logical output | Draft |
| Responsibility | 导入为 Draft。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: backup/import/export HTTP API/task handler |
| Direct callee(s) | `C10-F03` ReplaceDraft |
| State/side effect | May mutate module-owned state or external node state: BackupManifest、RestorePackage。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不读取节点手工配置`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C28 — Dashboard & Statistics

- PM owner: `PM07`
- Owned paths: `internal/controller/dashboard`
- Contract version: `v1`
- Responsibility: 提供少量节点的直观状态、用量和操作入口。
- Owned state: 只读 ViewModel。
- Original dependency rule: Node/Traffic/Task/Telemetry。
- Function count: 5
- Function points: 15

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| C02 | PM00 | 1 | C02-F58->C28-F01 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| C01 | PM00 | 1 | C28-F03->C01-F38 |
| C03 | PM01 | 2 | C28-F01->C03-F05, C28-F02->C03-F05 |
| C06 | PM00 | 2 | C28-F01->C06-F09, C28-F04->C06-F09 |


## C28-F01 — `GetDashboardSummary()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | DashboardSummary |
| Responsibility | 在线数、总流量、异常任务、证书、Slot。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | `C02-F58` HandleDashboardSummary |
| Direct callee(s) | `C03-F05` ListNodes; `C06-F09` ListTasks |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不实时 SSH`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C28-F02 — `GetNodeCards()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | []NodeCard |
| Responsibility | 每节点状态、内存、Xray、quota、客户端数。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: dashboard HTTP API |
| Direct callee(s) | `C03-F05` ListNodes |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `最多 5 节点优先完整展示`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C28-F03 — `GetTrafficOverview(range)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 时间范围 |
| Logical output | TrafficOverview |
| Responsibility | 按节点/inbound/outbound/client 汇总。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: dashboard HTTP API |
| Direct callee(s) | `C01-F38` SnapshotRepo.QueryTraffic |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `跨节点只做展示加总`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C28-F04 — `GetRecentTasks(limit)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 数量 |
| Logical output | []Task |
| Responsibility | 最近操作与结果。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: dashboard HTTP API |
| Direct callee(s) | `C06-F09` ListTasks |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `点击进入日志`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C28-F05 — `GetExpiringItems(days)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `Worker` / `WP-PM07-001` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 天数 |
| Logical output | ExpirySummary |
| Responsibility | 客户端到期与证书到期。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: dashboard HTTP API |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `节点本地执行状态为准`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# C29 — Controller UI Modules

- PM owner: `PM07`
- Owned paths: `web/src`
- Contract version: `v1`
- Responsibility: 实现清晰、节点优先的 Web 操作界面。
- Owned state: React 页面状态与表单 Schema。
- Original dependency rule: REST API；不得直接访问数据库或 SSH。
- Function count: 16
- Function points: 38

## Incoming module connections

None; process/user/scheduler entry module.

## Outgoing module connections

None; module is a leaf/provider.


## C29-F01 — `DashboardPage()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | API data |
| Logical output | UI |
| Responsibility | 节点卡、总体流量、最近任务。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `加载错误按模块显示`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F02 — `NodesPage()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | Node list |
| Logical output | UI |
| Responsibility | 新增、测试 SSH、复制、Bootstrap。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `不隐藏离线节点`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F03 — `NodeOverviewTab(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | Node detail |
| Logical output | UI |
| Responsibility | 系统/Xray/Slot/证书/流量摘要。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `提供即时刷新`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F04 — `NodeXrayEditor(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | Draft |
| Logical output | UI |
| Responsibility | 入站、出站、客户端、transport/security 分栏。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `保存 Draft 与 Push 分离`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F05 — `InboundEditor()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | Inbound schema |
| Logical output | UI |
| Responsibility | 协议、传输、安全分步表单。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `兼容矩阵动态过滤但不混合命名`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F06 — `OutboundEditor()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | Outbound schema |
| Logical output | UI |
| Responsibility | Freedom/中转/WARP 等。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `每入站选择默认出站`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F07 — `AdvancedStreamEditor()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | sockopt/finalmask/xmux |
| Logical output | UI |
| Responsibility | 常用字段 + 折叠高级字段。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `Raw JSON 可见`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F08 — `ClientsPage()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | global clients |
| Logical output | UI |
| Responsibility | 身份、节点绑定、各节点用量。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `创建一次，多节点复用`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F09 — `TemplatesPage()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | templates |
| Logical output | UI |
| Responsibility | 保存和实例化配置。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `不做自动模板同步`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F10 — `DeploymentsPage()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | tasks/revisions |
| Logical output | UI |
| Responsibility | Diff、Compile、Push、Rollback、日志。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `每个步骤可 debug`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F11 — `StatisticsPage()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | traffic APIs |
| Logical output | UI |
| Responsibility | 节点/inbound/outbound/client 统计。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `显示计量模式`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F12 — `CertificatesPage()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | domain/cert |
| Logical output | UI |
| Responsibility | CF DNS、签发、续签、绑定。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `显示节点本地状态`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F13 — `SystemPage(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | system ops |
| Logical output | UI |
| Responsibility | 更新内核、升级、优化、命令。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `Web 控制`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F14 — `DDPage(nodeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 8 |
| Kind | `ui` |
| Logical input | DD options/status |
| Logical output | UI |
| Responsibility | 重装与回填进度。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `仅单节点`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F15 — `SubscriptionExportDialog()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | client selection |
| Logical output | UI |
| Responsibility | 生成并下载静态文件。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `无公网 URL`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## C29-F16 — `RawConfigDebugPanel()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM07` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `ui` |
| Logical input | Draft/IR/JSON/trace |
| Logical output | UI |
| Responsibility | 查看最终配置、Diff 和错误 path。 |
| Preconditions | Controller 已启动；输入实体/ID 已通过 DTO 基础校验。 |
| Direct caller(s) | Actor: React router/user interaction |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | UI 状态只反映 API 返回；不在浏览器生成最终 Xray JSON。 |
| Error/debug contract | `主要 Debug 工具`; always include request/task/node/module/function context when available. |
| Required verification | 组件/Hook 测试；API 成功、失败、loading、刷新恢复。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N00 — Node Layout & Installer

- PM owner: `PM01`
- Owned paths: `cmd/xnode; internal/node/install`
- Contract version: `v1`
- Responsibility: 建立节点文件布局、systemd unit、SQLite 和初始配置。
- Owned state: 节点文件和 service。
- Original dependency rule: 由 xnode CLI 执行。
- Function count: 6
- Function points: 18

## Incoming module connections

None; process/user/scheduler entry module.

## Outgoing module connections

None; module is a leaf/provider.


## N00-F01 — `InitNode(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | node_id/路径/API port |
| Logical output | InitResult |
| Responsibility | 创建目录、state.db、默认 meta。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode bootstrap CLI |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `幂等`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N00-F02 — `InstallAgent(binary)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | binary path |
| Logical output | InstallResult |
| Responsibility | 安装 xnode-agent 与 xnode。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode bootstrap CLI |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: 节点文件和 service。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `显示版本`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N00-F03 — `InstallSystemdUnits(templates)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | unit templates |
| Logical output | error |
| Responsibility | 安装 agent/xray/cert units。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode bootstrap CLI |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: 节点文件和 service。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `daemon-reload`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N00-F04 — `CreateNodeDirectories()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | LayoutReport |
| Responsibility | 创建 etc/var/opt/run 路径。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode bootstrap CLI |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: 节点文件和 service。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `权限失败明确路径`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N00-F05 — `DetectNodeEnvironment()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | EnvironmentReport |
| Responsibility | Debian/arch/systemd/资源。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode bootstrap CLI |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `供 bootstrap`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N00-F06 — `UpgradeNodePackage(binary)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 新二进制 |
| Logical output | UpgradeResult |
| Responsibility | 替换 xnode/agent 并重启 agent。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode bootstrap CLI |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `版本可回显`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N01 — xnode-agent Lifecycle

- PM owner: `PM01`
- Owned paths: `cmd/xnode-agent; internal/node/agent`
- Contract version: `v1`
- Responsibility: 运行本地自治循环：命令 IPC、流量采集、额度执行、证书和健康任务。
- Owned state: 进程状态、scheduler。
- Original dependency rule: Node State、Xray API、IPC。
- Function count: 6
- Function points: 20

## Incoming module connections

None; process/user/scheduler entry module.

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N02 | PM00 | 1 | N01-F01->N02-F01 |
| N03 | PM00 | 3 | N01-F01->N03-F01, N01-F01->N03-F02, N01-F04->N03-F01 |
| N05 | PM04 | 2 | N01-F03->N05-F01, N01-F06->N05-F01 |
| N06 | PM04 | 1 | N01-F03->N06-F01 |
| N09 | PM05 | 1 | N01-F03->N09-F04 |
| N12 | PM04 | 1 | N01-F03->N12-F06 |


## N01-F01 — `RunAgent(ctx, cfg)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | NodeConfig |
| Logical output | error |
| Responsibility | 打开 DB、启动 UDS、启动周期任务。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: systemd xnode-agent service |
| Direct callee(s) | `N01-F02` LoadAgentConfig; `N03-F01` OpenStateDB; `N03-F02` MigrateStateDB; `N02-F01` ListenUnixSocket; `N01-F03` StartSchedulers |
| State/side effect | May mutate module-owned state or external node state: 进程状态、scheduler。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `AGENT_START`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N01-F02 — `LoadAgentConfig()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-006` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 必需文件 `/etc/xui/agent/config.json` |
| Logical output | AgentConfig |
| Responsibility | 严格解码 traffic/path 与 nested `core.type`/`core.api_address`，形成 core-neutral AgentConfig；P0 只接受 Xray。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F01` RunAgent |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | traffic 默认 `5s`；state/IPC 路径使用既有默认；Core type/API address 必填，API loopback `host:port` 无默认端口；失败 `node.agent_config_load_failed` / `NODE_AGENT_CONFIG_FAILED`，成功 `NODE_AGENT_CONFIG_LOADED`。 |
| Required verification | 单元测试 + 至少一个调用方集成测试；覆盖 defaults、必填 Core、严格 unknown-field、无效 duration/address、缺失/不可读文件与稳定错误。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N01-F03 — `StartSchedulers(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | Agent deps |
| Logical output | error |
| Responsibility | 启动 traffic/health/cert/cleanup ticker。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F01` RunAgent |
| Direct callee(s) | `N05-F01` CollectTrafficOnce; `N06-F01` EvaluateAllPolicies; `N09-F04` RenewDueCertificates; `N12-F06` CleanupOldEvents |
| State/side effect | May mutate module-owned state or external node state: 进程状态、scheduler。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `每个 job 独立 recover`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N01-F04 — `AgentHealth()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | AgentHealth |
| Responsibility | 返回 uptime、goroutine、DB 与 active Core 状态；公共字段为 `core_type`/`core_healthy`，P0 adapter 检查 `xray.service`。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: systemd xnode-agent service |
| Direct callee(s) | `N03-F01` OpenStateDB |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `供 snapshot`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N01-F05 — `ReloadAgentConfig()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `Worker` / `WP-PM01-006` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | error |
| Responsibility | 配置变更后重载非关键参数。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: systemd xnode-agent service |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `无需重启 Xray`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N01-F06 — `ShutdownAgent(ctx)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM01` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 信号 |
| Logical output | error |
| Responsibility | 停止接单、提交当前 delta、关闭 UDS/DB。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: systemd xnode-agent service |
| Direct callee(s) | `N05-F01` CollectTrafficOnce |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `AGENT_STOP`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N02 — Unix Socket Command Router

- PM owner: `PM00`
- Owned paths: `internal/node/ipc; internal/contracts/command`
- Contract version: `v1`
- Responsibility: 让 xnode CLI 以结构化 JSON 调用 Agent，不暴露网络端口。
- Owned state: UDS、Command registry。
- Original dependency rule: contracts/command。
- Function count: 23
- Function points: 68

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N01 | PM01 | 1 | N01-F01->N02-F01 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N05 | PM04 | 1 | N02-F12->N05-F08 |
| N07 | PM03 | 2 | N02-F10->N07-F01, N02-F11->N07-F04 |
| N08 | PM03 | 8 | N02-F09->N08-F01, N02-F09->N08-F02, N02-F09->N08-F03, N02-F09->N08-F04, N02-F09->N08-F05, N02-F09->N08-F06… |
| N09 | PM05 | 2 | N02-F13->N09-F03, N02-F14->N09-F04 |
| N10 | PM04 | 1 | N02-F08->N10-F07 |
| N11 | PM06 | 5 | N02-F15->N11-F03, N02-F16->N11-F04, N02-F17->N11-F02, N02-F18->N11-F08, N02-F19->N11-F09 |
| N12 | PM04 | 4 | N02-F20->N12-F04, N02-F21->N12-F05, N02-F22->N12-F02, N02-F23->N12-F03 |


## N02-F01 — `ListenUnixSocket(path)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-014` |
| Function points | 3 |
| Kind | `service` |
| Logical input | socket path |
| Logical output | listener |
| Responsibility | 监听 `/run/xnode/xnode.sock`。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F01` RunAgent |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `启动时清理旧 socket`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F02 — `RegisterCommand(name, handler)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-014` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 命令名/handler |
| Logical output | 无 |
| Responsibility | 注册 deploy/slot/traffic/cert/system 命令。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode CLI over Unix socket |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `重复命令失败启动`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F03 — `HandleCommand(conn)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | UDS connection |
| Logical output | CommandResponse |
| Responsibility | 解码请求、调用 handler、编码响应。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode CLI over Unix socket |
| Direct callee(s) | `N02-F04` ValidateCommandVersion; `N02-F06` RecoverCommandPanic; `N02-F05` StreamCommandLogs; `N02-F07` HandleAgentHealth; `N02-F08` HandleSnapshot; `N02-F09` HandleDeployApply; `N02-F10` HandleSlotList; `N02-F11` HandleSlotActivate; `N02-F12` HandleTrafficReset; `N02-F13` HandleCertificateIssue; `N02-F14` HandleCertificateRenew; `N02-F15` HandleKernelList; `N02-F16` HandleKernelInstall; `N02-F17` HandleSystemUpgrade; `N02-F18` HandleSystemReboot; `N02-F19` HandleCustomCommand; `N02-F20` HandleStateExport; `N02-F21` HandleStateImport; `N02-F22` HandleEventList; `N02-F23` HandleEventAck |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `带 request_id`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F04 — `ValidateCommandVersion(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-014` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | schema_version |
| Logical output | error |
| Responsibility | 检查契约版本。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `不兼容返回 COMMAND_VERSION_UNSUPPORTED`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F05 — `StreamCommandLogs(req, writer)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-014` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 长任务日志 |
| Logical output | 无 |
| Responsibility | 逐行 JSON event。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `xnode CLI 转发到 SSH stdout`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F06 — `RecoverCommandPanic(handler)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-014` |
| Function points | 3 |
| Kind | `service` |
| Logical input | handler |
| Logical output | error response |
| Responsibility | 避免 Agent 进程因单命令退出。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `记录 stack 供 debug`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F07 — `HandleAgentHealth(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CommandRequest |
| Logical output | AgentHealth |
| Responsibility | Invoke an AgentHealthProvider callback injected during N01 startup; N02 does not import N01. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_AGENT_HEALTH`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F08 — `HandleSnapshot(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CommandRequest |
| Logical output | NodeSnapshot |
| Responsibility | Build snapshot JSON. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N10-F07` PrintSnapshotJSON |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_SNAPSHOT`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F09 — `HandleDeployApply(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | bundle path/options |
| Logical output | DeploymentRecord |
| Responsibility | Execute full bundle apply sequence. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N08-F01` InspectBundle; `N08-F02` ValidateBundleTarget; `N08-F03` ExtractBundle; `N08-F04` ApplyPolicyDocument; `N08-F05` StageBundleToSlot; `N08-F06` SwitchIfRequested; `N08-F07` RecordDeployment; `N08-F08` CleanupInbox |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_DEPLOY_APPLY`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F10 — `HandleSlotList(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CommandRequest |
| Logical output | SlotPair |
| Responsibility | Return slots. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N07-F01` GetSlots |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_SLOT_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F11 — `HandleSlotActivate(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | target slot |
| Logical output | SwitchResult |
| Responsibility | Manually activate slot. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N07-F04` ActivateSlot |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_SLOT_ACTIVATE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F12 — `HandleTrafficReset(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | scope/id |
| Logical output | ResetResult |
| Responsibility | Reset local cycle. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N05-F08` ResetScope |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_TRAFFIC_RESET`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F13 — `HandleCertificateIssue(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | profile_id |
| Logical output | CertificateState |
| Responsibility | Issue certificate. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N09-F03` IssueCertificate |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_CERT_ISSUE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F14 — `HandleCertificateRenew(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | profile_id |
| Logical output | RenewReport |
| Responsibility | Run renewal path. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N09-F04` RenewDueCertificates |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_CERT_RENEW`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F15 — `HandleKernelList(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CommandRequest |
| Logical output | Kernel[] |
| Responsibility | List kernels. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N11-F03` ListKernels |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_KERNEL_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F16 — `HandleKernelInstall(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | package |
| Logical output | InstallResult |
| Responsibility | Install kernel. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N11-F04` InstallKernel |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_KERNEL_INSTALL`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F17 — `HandleSystemUpgrade(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | mode |
| Logical output | UpgradeResult |
| Responsibility | Upgrade system. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N11-F02` SystemUpgrade |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_SYSTEM_UPGRADE`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F18 — `HandleSystemReboot(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | CommandRequest |
| Logical output | RebootAccepted |
| Responsibility | Reboot node. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N11-F08` Reboot |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_SYSTEM_REBOOT`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F19 — `HandleCustomCommand(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | command/stdin |
| Logical output | CommandResult |
| Responsibility | Run user command. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N11-F09` RunCustomCommand |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_CUSTOM_COMMAND`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F20 — `HandleStateExport(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | output |
| Logical output | StatePackage |
| Responsibility | Export node state. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N12-F04` ExportRuntimeState |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_STATE_EXPORT`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F21 — `HandleStateImport(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | package |
| Logical output | RestoreReport |
| Responsibility | Import node state. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N12-F05` ImportRuntimeState |
| State/side effect | May mutate module-owned state or external node state: UDS、Command registry。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_STATE_IMPORT`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F22 — `HandleEventList(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | after/limit |
| Logical output | NodeEvent[] |
| Responsibility | List events. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N12-F02` ListEvents |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_EVENT_LIST`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N02-F23 — `HandleEventAck(req)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `transport` |
| Logical input | sequence |
| Logical output | AckResult |
| Responsibility | Ack events. |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F03` HandleCommand |
| Direct callee(s) | `N12-F03` AckEvents |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `CMD_EVENT_ACK`; always include request/task/node/module/function context when available. |
| Required verification | 协议/HTTP 测试；错误映射、流式断开、重放。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N03 — Node SQLite State

- PM owner: `PM00`
- Owned paths: `internal/node/state; migrations/node`
- Contract version: `v1`
- Responsibility: 保存自治计量、Slot、Revision、证书、事件和任务状态。
- Owned state: state.db。
- Original dependency rule: SQLite driver；无 Controller 依赖。
- Function count: 22
- Function points: 50

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N01 | PM01 | 3 | N01-F01->N03-F01, N01-F01->N03-F02, N01-F04->N03-F01 |
| N05 | PM04 | 4 | N05-F04->N03-F12, N05-F06->N03-F13, N05-F07->N03-F13, N05-F08->N03-F14 |
| N06 | PM04 | 2 | N06-F05->N03-F16, N06-F11->N03-F14 |
| N07 | PM03 | 6 | N07-F01->N03-F06, N07-F02->N03-F08, N07-F03->N03-F08, N07-F04->N03-F09, N07-F07->N03-F07, N07-F08->N03-F08 |
| N08 | PM03 | 2 | N08-F02->N03-F04, N08-F04->N03-F03 |
| N09 | PM05 | 2 | N09-F05->N03-F05, N09-F07->N03-F04 |
| N12 | PM04 | 6 | N12-F01->N03-F18, N12-F02->N03-F19, N12-F03->N03-F20, N12-F04->N03-F21, N12-F05->N03-F22, N12-F06->N03-F19 |

## Outgoing module connections

None; module is a leaf/provider.


## N03-F01 — `OpenStateDB(path)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-015` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | DB path |
| Logical output | *sql.DB |
| Responsibility | WAL + busy timeout。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F01` RunAgent; `N01-F04` AgentHealth |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_DB_OPEN`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F02 — `MigrateStateDB(db)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-015` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | DB |
| Logical output | MigrationReport |
| Responsibility | 创建节点表。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F01` RunAgent |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `版本独立于 Controller DB`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F03 — `WithStateTx(fn)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-015` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 事务函数 |
| Logical output | error |
| Responsibility | 计量/状态原子更新。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N08-F04` ApplyPolicyDocument |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `短事务`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F04 — `GetMeta(key)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-015` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | key |
| Logical output | value |
| Responsibility | 读取节点元数据。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N08-F02` ValidateBundleTarget; `N09-F07` GetCertificateSnapshot |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_META_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F05 — `SetMeta(key, value)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-015` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | key/value |
| Logical output | error |
| Responsibility | 写入节点元数据。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N09-F05` InstallCertificateFiles |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_META_SET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F06 — `SlotRepo.GetPair()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-015` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 无 |
| Logical output | SlotPair |
| Responsibility | 读取 A/B 槽。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N07-F01` GetSlots |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_SLOT_REPO_PAIR`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F07 — `SlotRepo.Get(slot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-016` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | slot |
| Logical output | CoreSlot |
| Responsibility | 读取指定槽。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N07-F07` DeleteSlotContent |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_SLOT_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F08 — `SlotRepo.Upsert(slotState)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-016` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | CoreSlot |
| Logical output | error |
| Responsibility | 写入槽状态。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N07-F02` InstallCore; `N07-F03` StageConfig; `N07-F08` RepairSlotState |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_SLOT_REPO_UPSERT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F09 — `SlotRepo.SetActive(target, previous)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-016` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | target/previous |
| Logical output | error |
| Responsibility | 原子更新 active/standby。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N07-F04` ActivateSlot |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_SLOT_REPO_ACTIVE`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F10 — `CounterRepo.Get(scope)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-016` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | TrafficScope |
| Logical output | TrafficCounter |
| Responsibility | 读取计数器。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: node modules through state interfaces |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `COUNTER_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F11 — `CounterRepo.Upsert(counter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-016` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | TrafficCounter |
| Logical output | error |
| Responsibility | 写入计数器。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: node modules through state interfaces |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `COUNTER_REPO_UPSERT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F12 — `CounterRepo.AddDelta(scope, delta)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-017` |
| Function points | 8 |
| Kind | `repository` |
| Logical input | scope/delta |
| Logical output | TrafficCounter |
| Responsibility | 原子累加计数。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F04` ApplyCounterDelta |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `COUNTER_REPO_DELTA`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F13 — `CounterRepo.List(filter)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-017` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | CounterFilter |
| Logical output | []TrafficCounter |
| Responsibility | 列出计数器。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F06` AggregateClientUsage; `N05-F07` SnapshotTraffic |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `COUNTER_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F14 — `CounterRepo.ResetCycle(scope, epoch)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-017` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | scope/epoch |
| Logical output | TrafficCounter |
| Responsibility | 清零周期计数。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F08` ResetScope; `N06-F11` ProcessScheduledResets |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `COUNTER_REPO_RESET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F15 — `EnforcementRepo.Get(scope)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-017` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | TrafficScope |
| Logical output | EnforcementState |
| Responsibility | 读取执行状态。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: node modules through state interfaces |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `ENFORCEMENT_REPO_GET`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F16 — `EnforcementRepo.Upsert(state)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-018` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | EnforcementState |
| Logical output | error |
| Responsibility | 写入允许/阻断状态。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F05` ApplyEnforcementPlan |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `ENFORCEMENT_REPO_UPSERT`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F17 — `EnforcementRepo.List()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-018` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 无 |
| Logical output | []EnforcementState |
| Responsibility | 列出执行状态。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: node modules through state interfaces |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `ENFORCEMENT_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F18 — `EventRepo.Append(event)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-018` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | NodeEvent |
| Logical output | sequence |
| Responsibility | 追加本地事件。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N12-F01` AppendEvent |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_EVENT_REPO_APPEND`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F19 — `EventRepo.List(after, limit)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-018` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | sequence/limit |
| Logical output | []NodeEvent |
| Responsibility | 读取未同步事件。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N12-F02` ListEvents; `N12-F06` CleanupOldEvents |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_EVENT_REPO_LIST`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F20 — `EventRepo.Ack(sequence)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-018` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | sequence |
| Logical output | error |
| Responsibility | 记录 Controller 已接收序号。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N12-F03` AckEvents |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `NODE_EVENT_REPO_ACK`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F21 — `ExportState()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-018` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 无 |
| Logical output | SQLite/JSON package |
| Responsibility | 供 backup/DD。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N12-F04` ExportRuntimeState |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `关闭或一致性备份`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N03-F22 — `ImportState(package)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM00` |
| Implementation owner | `Worker` / `WP-PM00-019` |
| Function points | 2 |
| Kind | `repository` |
| Logical input | 恢复包 |
| Logical output | RestoreReport |
| Responsibility | 恢复自治状态。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N12-F05` ImportRuntimeState |
| Direct callee(s) | none |
| State/side effect | Writes/reads module-owned state: state.db。. |
| Postconditions | 事务完成后持久化状态与返回对象一致。 |
| Error/debug contract | `完成后 Agent reload`; always include request/task/node/module/function context when available. |
| Required verification | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N04 — Xray Process & Local API

- PM owner: `PM03`
- Owned paths: `internal/node/xray`
- Contract version: `v1`
- Responsibility: 管理 Active Xray systemd、配置测试、gRPC 统计和 VLESS 热操作。
- Owned state: Xray runtime adapter。
- Original dependency rule: Core Slots、systemd、Xray local gRPC。
- Function count: 11
- Function points: 38

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N05 | PM04 | 2 | N05-F01->N04-F10, N05-F01->N04-F06 |
| N06 | PM04 | 3 | N06-F06->N04-F08, N06-F07->N04-F07, N06-F08->N04-F09 |
| N07 | PM03 | 5 | N07-F03->N04-F01, N07-F04->N04-F03, N07-F04->N04-F02, N07-F04->N04-F05, N07-F08->N04-F05 |
| N09 | PM05 | 1 | N09-F06->N04-F04 |
| N10 | PM04 | 1 | N10-F02->N04-F05 |

## Outgoing module connections

None; module is a leaf/provider.


## N04-F01 — `TestConfig(binary, configPath)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | Xray binary/config |
| Logical output | TestResult |
| Responsibility | 执行 Xray 官方 config test。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N04-F09` ReplaceHysteriaUsers; `N07-F03` StageConfig |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `保存 stdout/stderr`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F02 — `StartSlot(slot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | CoreSlot |
| Logical output | RuntimeStatus |
| Responsibility | 切换 systemd env/symlink 后启动。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N07-F04` ActivateSlot |
| Direct callee(s) | `N04-F05` GetRuntimeStatus |
| State/side effect | May mutate module-owned state or external node state: Xray runtime adapter。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `XRAY_START`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F03 — `StopActive()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | RuntimeStatus |
| Responsibility | 停止当前 Xray。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N07-F04` ActivateSlot |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: Xray runtime adapter。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不修改 Slot metadata`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F04 — `RestartActive()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | RuntimeStatus |
| Responsibility | systemctl restart。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N04-F09` ReplaceHysteriaUsers; `N09-F06` ReloadXrayAfterRenew |
| Direct callee(s) | `N04-F05` GetRuntimeStatus |
| State/side effect | May mutate module-owned state or external node state: Xray runtime adapter。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `HY2 重载使用`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F05 — `GetRuntimeStatus()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | RuntimeStatus |
| Responsibility | PID、RSS、started_at、exit。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N04-F02` StartSlot; `N04-F04` RestartActive; `N07-F04` ActivateSlot; `N07-F08` RepairSlotState; `N10-F02` CollectXrayMetrics |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: Xray runtime adapter。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `snapshot 使用`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F06 — `QueryStats(pattern, reset)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | stats query |
| Logical output | []RawStat |
| Responsibility | 调用 127.0.0.1 gRPC API。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F01` CollectTrafficOnce |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: Xray runtime adapter。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败不清空本地计量`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F07 — `AddVLESSUser(inboundTag, user)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-004` |
| Function points | 8 |
| Kind | `service` |
| Logical input | tag/user |
| Logical output | error |
| Responsibility | HandlerService 热添加。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F07` EnableVLESSClient |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败可 fallback restart`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F08 — `RemoveVLESSUser(inboundTag, email)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | tag/email |
| Logical output | error |
| Responsibility | HandlerService 热移除。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F06` DisableVLESSClient |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Agent 额度执行`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F09 — `ReplaceHysteriaUsers(config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 新配置 |
| Logical output | error |
| Responsibility | 写配置并重启。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F08` ApplyHysteriaClientChanges |
| Direct callee(s) | `N04-F01` TestConfig; `N04-F04` RestartActive |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `允许短暂中断`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F10 — `GetXrayBootID()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | PID/starttime |
| Logical output | string |
| Responsibility | 标识计数器生命周期。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F01` CollectTrafficOnce |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `防止重启 delta 错算`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N04-F11 — `ReadRecentLogs(lines)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 行数 |
| Logical output | LogChunk |
| Responsibility | journalctl xray。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: node deployment/slot/quota/metrics modules |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `UI 节点日志`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N05 — Traffic Collector

- PM owner: `PM04`
- Owned paths: `internal/node/traffic`
- Contract version: `v1`
- Responsibility: 周期读取 Xray Stats，计算 delta 并持久化 node/inbound/outbound/client 用量。
- Owned state: TrafficCounter。
- Original dependency rule: Xray API、State DB。
- Function count: 8
- Function points: 23

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N01 | PM01 | 2 | N01-F03->N05-F01, N01-F06->N05-F01 |
| N02 | PM00 | 1 | N02-F12->N05-F08 |
| N10 | PM04 | 1 | N10-F04->N05-F07 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N03 | PM00 | 4 | N05-F04->N03-F12, N05-F06->N03-F13, N05-F07->N03-F13, N05-F08->N03-F14 |
| N04 | PM03 | 2 | N05-F01->N04-F10, N05-F01->N04-F06 |


## N05-F01 — `CollectTrafficOnce()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | 无 |
| Logical output | TrafficCollectReport |
| Responsibility | 查询所需 stats 并更新 delta。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F03` StartSchedulers; `N01-F06` ShutdownAgent |
| Direct callee(s) | `N04-F10` GetXrayBootID; `N04-F06` QueryStats; `N05-F02` ParseXrayStatName; `N05-F03` ComputeDelta; `N05-F04` ApplyCounterDelta; `N05-F05` ComputeNodeUsage |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `每 5 秒默认`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N05-F02 — `ParseXrayStatName(name)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-002` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | stat name |
| Logical output | scope/direction/id |
| Responsibility | 解析 user/inbound/outbound uplink/downlink。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F01` CollectTrafficOnce |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `未知项忽略并 debug`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N05-F03 — `ComputeDelta(lastRaw, currentRaw, bootChanged)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-002` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 计数值 |
| Logical output | delta |
| Responsibility | 处理递增、重启归零。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F01` CollectTrafficOnce |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `bootChanged 时 current 作为新周期 delta 或按策略处理`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N05-F04 — `ApplyCounterDelta(scope, delta)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | scope/delta |
| Logical output | TrafficCounter |
| Responsibility | 同时更新 total 和 cycle。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F01` CollectTrafficOnce |
| Direct callee(s) | `N03-F12` CounterRepo.AddDelta |
| State/side effect | May mutate module-owned state or external node state: TrafficCounter。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `事务`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N05-F05 — `ComputeNodeUsage(mode, deltas)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-002` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 计量模式 |
| Logical output | bytes |
| Responsibility | inbound+outbound 或 outbound only。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N05-F01` CollectTrafficOnce |
| Direct callee(s) | none |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `模式来自本地 policy`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N05-F06 — `AggregateClientUsage(clientID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端 |
| Logical output | bytes |
| Responsibility | 合并该节点所有入站 user stats。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: agent traffic scheduler or reset command |
| Direct callee(s) | `N03-F13` CounterRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `身份 email/tag 映射稳定`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N05-F07 — `SnapshotTraffic()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | TrafficSnapshot |
| Responsibility | 生成 Controller 拉取结构。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F04` CollectTrafficSnapshot |
| Direct callee(s) | `N03-F13` CounterRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `含 raw/delta/cycle/reset`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N05-F08 — `ResetScope(scopeType, scopeID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 作用域 |
| Logical output | ResetResult |
| Responsibility | cycle_usage=0 并更新 reset epoch。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F12` HandleTrafficReset |
| Direct callee(s) | `N03-F14` CounterRepo.ResetCycle |
| State/side effect | May mutate module-owned state or external node state: TrafficCounter。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不修改 raw baseline`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N06 — Quota & Expiry Enforcer

- PM owner: `PM04`
- Owned paths: `internal/node/quota`
- Contract version: `v1`
- Responsibility: 根据本地策略和流量状态实时允许/拒绝节点、入站和客户端。
- Owned state: EnforcementState、ResetCycle。
- Original dependency rule: Traffic、Xray API、State DB。
- Function count: 11
- Function points: 36

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N01 | PM01 | 1 | N01-F03->N06-F01 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N03 | PM00 | 2 | N06-F05->N03-F16, N06-F11->N03-F14 |
| N04 | PM03 | 3 | N06-F06->N04-F08, N06-F07->N04-F07, N06-F08->N04-F09 |


## N06-F01 — `EvaluateAllPolicies(now)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | 当前时间 |
| Logical output | EnforcementPlan |
| Responsibility | 计算 node/inbound/client 状态。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F03` StartSchedulers |
| Direct callee(s) | `N06-F02` EvaluateNodePolicy; `N06-F03` EvaluateInboundPolicy; `N06-F04` EvaluateClientPolicy; `N06-F05` ApplyEnforcementPlan |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `每次采集后调用`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F02 — `EvaluateNodePolicy(policy, usage)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点策略/用量 |
| Logical output | Decision |
| Responsibility | 判断总额度。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F01` EvaluateAllPolicies |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `reason=node_quota/manual`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F03 — `EvaluateInboundPolicy(policy, usage, parent)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 入站策略 |
| Logical output | Decision |
| Responsibility | 节点不可用时继承 parent_disabled。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F01` EvaluateAllPolicies |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `独立额度`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F04 — `EvaluateClientPolicy(binding, usage, parents, now)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端策略 |
| Logical output | Decision |
| Responsibility | 判断 enabled/quota/expiry/parent。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F01` EvaluateAllPolicies |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `每节点独立`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F05 — `ApplyEnforcementPlan(plan)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `service` |
| Logical input | 状态变化 |
| Logical output | ApplyReport |
| Responsibility | 只处理变化项。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F01` EvaluateAllPolicies |
| Direct callee(s) | `N06-F06` DisableVLESSClient; `N06-F07` EnableVLESSClient; `N06-F08` ApplyHysteriaClientChanges; `N06-F09` DisableInbound; `N06-F10` DisableNodeTraffic; `N03-F16` EnforcementRepo.Upsert |
| State/side effect | May mutate module-owned state or external node state: EnforcementState、ResetCycle。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `避免每 5 秒重复重载`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F06 — `DisableVLESSClient(binding)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端/入站 |
| Logical output | error |
| Responsibility | 调用 RemoveVLESSUser。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F05` ApplyEnforcementPlan |
| Direct callee(s) | `N04-F08` RemoveVLESSUser |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `多入站逐个处理`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F07 — `EnableVLESSClient(binding)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 客户端/入站 |
| Logical output | error |
| Responsibility | 调用 AddVLESSUser。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F05` ApplyEnforcementPlan |
| Direct callee(s) | `N04-F07` AddVLESSUser |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `配置仍存在于本地 policy`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F08 — `ApplyHysteriaClientChanges(changes)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | HY2 变化集合 |
| Logical output | error |
| Responsibility | 批量重建 users 并重启一次。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F05` ApplyEnforcementPlan |
| Direct callee(s) | `N04-F09` ReplaceHysteriaUsers |
| State/side effect | May mutate module-owned state or external node state: EnforcementState、ResetCycle。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `短暂中断允许`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F09 — `DisableInbound(inboundID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-003` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 入站 |
| Logical output | error |
| Responsibility | 重建配置或移除 handler。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F05` ApplyEnforcementPlan |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `按支持能力选择`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F10 — `DisableNodeTraffic()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-004` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 节点总额度满 |
| Logical output | error |
| Responsibility | 禁用业务入站/用户，不停止 Agent/SSH。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N06-F05` ApplyEnforcementPlan |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `所有用户不可用`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N06-F11 — `ProcessScheduledResets(now)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 时间 |
| Logical output | ResetReport |
| Responsibility | daily/weekly/monthly/fixed/manual。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: traffic collector scheduler or policy command |
| Direct callee(s) | `N03-F14` CounterRepo.ResetCycle |
| State/side effect | May mutate module-owned state or external node state: EnforcementState、ResetCycle。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `重置后重新启用满足条件对象`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N07 — Core Slot Manager

- PM owner: `PM03`
- Owned paths: `internal/node/slots`
- Contract version: `v1`
- Responsibility: 管理两个完整 Xray 槽的版本、配置、Active/Standby 和手动切换。
- Owned state: CoreSlot A/B。
- Original dependency rule: State DB、Xray Process。
- Function count: 8
- Function points: 27

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N02 | PM00 | 2 | N02-F10->N07-F01, N02-F11->N07-F04 |
| N08 | PM03 | 2 | N08-F05->N07-F03, N08-F06->N07-F04 |
| N10 | PM04 | 1 | N10-F03->N07-F01 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N03 | PM00 | 6 | N07-F01->N03-F06, N07-F02->N03-F08, N07-F03->N03-F08, N07-F04->N03-F09, N07-F07->N03-F07, N07-F08->N03-F08 |
| N04 | PM03 | 5 | N07-F03->N04-F01, N07-F04->N04-F03, N07-F04->N04-F02, N07-F04->N04-F05, N07-F08->N04-F05 |


## N07-F01 — `GetSlots()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | SlotPair |
| Responsibility | 读取 A/B 和 Active。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F03` CollectSlotSnapshot; `N02-F10` HandleSlotList |
| Direct callee(s) | `N03-F06` SlotRepo.GetPair |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `保证最多一个 active`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N07-F02 — `InstallCore(slot, version, source)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 槽/版本/官方 URL |
| Logical output | InstallResult |
| Responsibility | 下载或接收 Xray 二进制。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: deployment command and slot command |
| Direct callee(s) | `N03-F08` SlotRepo.Upsert |
| State/side effect | May mutate module-owned state or external node state: CoreSlot A/B。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不做额外 checksum`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N07-F03 — `StageConfig(slot, revision, config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 4 |
| Kind | `service` |
| Logical input | 槽/revision/config |
| Logical output | StageResult |
| Responsibility | 写槽目录并执行 TestConfig。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N08-F05` StageBundleToSlot |
| Direct callee(s) | `N04-F01` TestConfig; `N03-F08` SlotRepo.Upsert |
| State/side effect | May mutate module-owned state or external node state: CoreSlot A/B。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `测试失败 slot=failed，不影响 Active`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N07-F04 — `ActivateSlot(target)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 5 |
| Kind | `orchestrator` |
| Logical input | A/B |
| Logical output | SwitchResult |
| Responsibility | 停当前、启目标、检查进程。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N07-F06` RollbackActive; `N08-F06` SwitchIfRequested; `N02-F11` HandleSlotActivate |
| Direct callee(s) | `N04-F03` StopActive; `N04-F02` StartSlot; `N04-F05` GetRuntimeStatus; `N03-F09` SlotRepo.SetActive |
| State/side effect | May mutate module-owned state or external node state: CoreSlot A/B。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败重新启原槽`; always include request/task/node/module/function context when available. |
| Required verification | 编排测试使用 fake 依赖；验证调用顺序、失败停止点和最终状态。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N07-F05 — `MarkStandby(slot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-006` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 槽 |
| Logical output | error |
| Responsibility | 更新 metadata。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: deployment command and slot command |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: CoreSlot A/B。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不启动`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N07-F06 — `RollbackActive()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | SwitchResult |
| Responsibility | 切回 previous active。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: deployment command and slot command |
| Direct callee(s) | `N07-F04` ActivateSlot |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `UI 明确操作`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N07-F07 — `DeleteSlotContent(slot)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 非 Active 槽 |
| Logical output | error |
| Responsibility | 清空版本/config。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: deployment command and slot command |
| Direct callee(s) | `N03-F07` SlotRepo.Get |
| State/side effect | May mutate module-owned state or external node state: CoreSlot A/B。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Active 禁止`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N07-F08 — `RepairSlotState()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | systemd + DB |
| Logical output | RepairReport |
| Responsibility | 启动时对齐实际进程。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: deployment command and slot command |
| Direct callee(s) | `N04-F05` GetRuntimeStatus; `N03-F08` SlotRepo.Upsert |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `仅修复明显状态`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N08 — Deployment Apply

- PM owner: `PM03`
- Owned paths: `internal/node/deploy`
- Contract version: `v1`
- Responsibility: 接收已上传 bundle，更新节点 policy 和目标 Slot。
- Owned state: Inbox、DeploymentRecord。
- Original dependency rule: IPC、State DB、Slot Manager。
- Function count: 8
- Function points: 28

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N02 | PM00 | 8 | N02-F09->N08-F01, N02-F09->N08-F02, N02-F09->N08-F03, N02-F09->N08-F04, N02-F09->N08-F05, N02-F09->N08-F06… |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N03 | PM00 | 2 | N08-F02->N03-F04, N08-F04->N03-F03 |
| N07 | PM03 | 2 | N08-F05->N07-F03, N08-F06->N07-F04 |


## N08-F01 — `InspectBundle(path)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-007` |
| Function points | 3 |
| Kind | `service` |
| Logical input | bundle path |
| Logical output | BundleManifest |
| Responsibility | 读取 schema/node/revision/core type/version，保持共享 Bundle consumer core-neutral。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不做密码学验证`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N08-F02 — `ValidateBundleTarget(manifest)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | node_id/schema |
| Logical output | error |
| Responsibility | 防止明显推错节点或版本。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | `N03-F04` GetMeta |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `功能性校验`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N08-F03 — `ExtractBundle(path, staging)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-007` |
| Function points | 3 |
| Kind | `service` |
| Logical input | bundle |
| Logical output | ExtractReport |
| Responsibility | 解包到临时目录。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败清理 staging`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N08-F04 — `ApplyPolicyDocument(policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 流量/客户端策略 |
| Logical output | PolicyApplyResult |
| Responsibility | 事务写 state DB。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | `N03-F03` WithStateTx |
| State/side effect | May mutate module-owned state or external node state: Inbox、DeploymentRecord。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不清零 usage`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N08-F05 — `StageBundleToSlot(manifest, config)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 目标槽 |
| Logical output | StageResult |
| Responsibility | 调用 SlotManager.StageConfig。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | `N07-F03` StageConfig |
| State/side effect | May mutate module-owned state or external node state: Inbox、DeploymentRecord。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Active 仍运行`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N08-F06 — `SwitchIfRequested(manifest)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | switch_after_apply |
| Logical output | SwitchResult |
| Responsibility | 可选手动 Push 时立即切换。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | `N07-F04` ActivateSlot |
| State/side effect | May mutate module-owned state or external node state: Inbox、DeploymentRecord。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `由 UI 参数控制`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N08-F07 — `RecordDeployment(result)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-007` |
| Function points | 8 |
| Kind | `service` |
| Logical input | 结果 |
| Logical output | DeploymentRecord |
| Responsibility | 保存 revision/slot/status。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `snapshot 可回传`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N08-F08 — `CleanupInbox()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM03` |
| Implementation owner | `Worker` / `WP-PM03-008` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | CleanupReport |
| Responsibility | 清理旧 bundle。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F09` HandleDeployApply |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: Inbox、DeploymentRecord。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `保留最近 N 个`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N09 — Certificate Autonomy

- PM owner: `PM05`
- Owned paths: `internal/node/cert`
- Contract version: `v1`
- Responsibility: 在节点本地签发/续签证书并通知 Xray 重载。
- Owned state: CertificatePolicy、CertificateState。
- Original dependency rule: acme.sh adapter、State DB、Xray Process。
- Function count: 7
- Function points: 21

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N01 | PM01 | 1 | N01-F03->N09-F04 |
| N02 | PM00 | 2 | N02-F13->N09-F03, N02-F14->N09-F04 |
| N10 | PM04 | 1 | N10-F05->N09-F07 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N03 | PM00 | 2 | N09-F05->N03-F05, N09-F07->N03-F04 |
| N04 | PM03 | 1 | N09-F06->N04-F04 |


## N09-F01 — `InstallACMEClient()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `Worker` / `WP-PM05-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | InstallResult |
| Responsibility | 安装 acme.sh。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N09-F03` IssueCertificate |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: CertificatePolicy、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `按需运行`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N09-F02 — `ApplyCertificatePolicy(policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `Worker` / `WP-PM05-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 域名/CF token/path/timer |
| Logical output | error |
| Responsibility | 写 root-only 配置并安装 timer。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: certificate command or systemd timer |
| Direct callee(s) | none |
| State/side effect | May mutate module-owned state or external node state: CertificatePolicy、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `NAS 离线可运行`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N09-F03 — `IssueCertificate(profileID)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 策略 |
| Logical output | CertificateState |
| Responsibility | 执行 DNS-01 签发。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N09-F04` RenewDueCertificates; `N02-F13` HandleCertificateIssue |
| Direct callee(s) | `N09-F01` InstallACMEClient; `N09-F05` InstallCertificateFiles; `N09-F06` ReloadXrayAfterRenew |
| State/side effect | May mutate module-owned state or external node state: CertificatePolicy、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `日志隐藏 token`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N09-F04 — `RenewDueCertificates(now)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 当前时间 |
| Logical output | RenewReport |
| Responsibility | 检查并续签。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F03` StartSchedulers; `N02-F14` HandleCertificateRenew |
| Direct callee(s) | `N09-F03` IssueCertificate |
| State/side effect | May mutate module-owned state or external node state: CertificatePolicy、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `默认每日 timer`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N09-F05 — `InstallCertificateFiles(result)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | ACME 产物 |
| Logical output | error |
| Responsibility | 安装到固定路径。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N09-F03` IssueCertificate |
| Direct callee(s) | `N03-F05` SetMeta |
| State/side effect | May mutate module-owned state or external node state: CertificatePolicy、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `权限正确`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N09-F06 — `ReloadXrayAfterRenew()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | error |
| Responsibility | 配置测试后 restart/reload。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N09-F03` IssueCertificate |
| Direct callee(s) | `N04-F04` RestartActive |
| State/side effect | May mutate module-owned state or external node state: CertificatePolicy、CertificateState。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `失败保留原证书文件`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N09-F07 — `GetCertificateSnapshot()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM05` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | []CertificateState |
| Responsibility | 域名、路径、到期、最近结果。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F05` CollectCertificateSnapshot |
| Direct callee(s) | `N03-F04` GetMeta |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Controller 拉取`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N10 — System Metrics & Snapshot

- PM owner: `PM04`
- Owned paths: `internal/node/metrics`
- Contract version: `v1`
- Responsibility: 生成 Controller 所需的一次性节点快照。
- Owned state: 无长期业务状态；读取系统和 State DB。
- Original dependency rule: State、Xray、systemd。
- Function count: 7
- Function points: 20

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N02 | PM00 | 1 | N02-F08->N10-F07 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N04 | PM03 | 1 | N10-F02->N04-F05 |
| N05 | PM04 | 1 | N10-F04->N05-F07 |
| N07 | PM03 | 1 | N10-F03->N07-F01 |
| N09 | PM05 | 1 | N10-F05->N09-F07 |


## N10-F01 — `CollectSystemMetrics()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `Worker` / `WP-PM04-005` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | SystemMetrics |
| Responsibility | CPU/load/memory/swap/disk/network/uptime/kernel。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F06` BuildNodeSnapshot |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `命令/文件读取失败字段标记 unavailable`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N10-F02 — `CollectXrayMetrics()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | XrayMetrics |
| Responsibility | PID/RSS/version/start/restart/listeners。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F06` BuildNodeSnapshot |
| Direct callee(s) | `N04-F05` GetRuntimeStatus |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不依赖公网`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N10-F03 — `CollectSlotSnapshot()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | SlotPair |
| Responsibility | A/B 版本/revision/state。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F06` BuildNodeSnapshot |
| Direct callee(s) | `N07-F01` GetSlots |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `State DB`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N10-F04 — `CollectTrafficSnapshot()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | TrafficSnapshot |
| Responsibility | node/inbound/outbound/client。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F06` BuildNodeSnapshot |
| Direct callee(s) | `N05-F07` SnapshotTraffic |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `State DB`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N10-F05 — `CollectCertificateSnapshot()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | CertSnapshot |
| Responsibility | 证书状态。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F06` BuildNodeSnapshot |
| Direct callee(s) | `N09-F07` GetCertificateSnapshot |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `State DB/文件`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N10-F06 — `BuildNodeSnapshot()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 2 |
| Kind | `pure_or_adapter` |
| Logical input | 全部采集器 |
| Logical output | NodeSnapshot |
| Responsibility | 组合统一契约。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N10-F07` PrintSnapshotJSON |
| Direct callee(s) | `N10-F01` CollectSystemMetrics; `N10-F02` CollectXrayMetrics; `N10-F03` CollectSlotSnapshot; `N10-F04` CollectTrafficSnapshot; `N10-F05` CollectCertificateSnapshot |
| State/side effect | No persistent side effect. UI functions may update local React/query state only. |
| Postconditions | 不修改外部状态；返回稳定、可序列化结果或明确错误。 |
| Error/debug contract | `每段带 duration/error`; always include request/task/node/module/function context when available. |
| Required verification | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N10-F07 — `PrintSnapshotJSON()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | CLI |
| Logical output | stdout JSON |
| Responsibility | `xnode snapshot --json`。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F08` HandleSnapshot |
| Direct callee(s) | `N10-F06` BuildNodeSnapshot |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Controller 解析`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N11 — Node System Operations

- PM owner: `PM06`
- Owned paths: `internal/node/systemops`
- Contract version: `v1`
- Responsibility: 执行 apt、kernel、优化、重启和自定义命令。
- Owned state: 操作日志。
- Original dependency rule: shell/systemd/apt。
- Function count: 9
- Function points: 27

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N02 | PM00 | 5 | N02-F15->N11-F03, N02-F16->N11-F04, N02-F17->N11-F02, N02-F18->N11-F08, N02-F19->N11-F09 |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N12 | PM04 | 8 | N11-F01->N12-F01, N11-F02->N12-F01, N11-F04->N12-F01, N11-F05->N12-F01, N11-F06->N12-F01, N11-F07->N12-F01… |


## N11-F01 — `AptUpdate()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | CommandResult |
| Responsibility | apt-get update。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode system command handler |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | May mutate module-owned state or external node state: 操作日志。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `流式输出`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F02 — `SystemUpgrade(mode)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | upgrade/dist-upgrade |
| Logical output | CommandResult |
| Responsibility | 非交互升级。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F17` HandleSystemUpgrade |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `返回 reboot_required`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F03 — `ListKernels()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `Worker` / `WP-PM06-002` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | []KernelPackage |
| Responsibility | 已安装和可用内核。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F15` HandleKernelList |
| Direct callee(s) | none |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `Debian adapter`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F04 — `InstallKernel(package)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 包名 |
| Logical output | CommandResult |
| Responsibility | 安装内核。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F16` HandleKernelInstall |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | May mutate module-owned state or external node state: 操作日志。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不自动重启`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F05 — `SetDefaultKernel(version)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 版本 |
| Logical output | CommandResult |
| Responsibility | 更新 grub 默认项。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode system command handler |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | May mutate module-owned state or external node state: 操作日志。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `输出最终默认`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F06 — `ApplyTuningPreset(preset)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | sysctl/limits |
| Logical output | ApplyReport |
| Responsibility | 应用 BBR/FQ/TFO 等。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode system command handler |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | May mutate module-owned state or external node state: 操作日志。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `模块脚本分文件`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F07 — `RemoveSelectedServices(list)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 服务/包 |
| Logical output | CommandResult |
| Responsibility | 停止/禁用/可选卸载。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | Actor: xnode system command handler |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `由 UI 明确选择`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F08 — `Reboot()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | ack |
| Responsibility | 触发系统重启。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F18` HandleSystemReboot |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | May mutate module-owned state or external node state: 操作日志。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `返回后 SSH 断开正常`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N11-F09 — `RunCustomCommand(command)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM06` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | shell string |
| Logical output | CommandResult |
| Responsibility | root 非交互执行。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F19` HandleCustomCommand |
| Direct callee(s) | `N12-F01` AppendEvent |
| State/side effect | May mutate module-owned state or external node state: 操作日志。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `完整 stdout/stderr/exit code`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


# N12 — Node Events & State Export

- PM owner: `PM04`
- Owned paths: `internal/node/events`
- Contract version: `v1`
- Responsibility: 保存离线期间事件并支持 Controller 拉取/备份。
- Owned state: NodeEvent、sequence cursor。
- Original dependency rule: State DB。
- Function count: 6
- Function points: 18

## Incoming module connections

| Caller module | Caller PM | Function edges | Examples |
|---|---|---|---|
| N01 | PM01 | 1 | N01-F03->N12-F06 |
| N02 | PM00 | 4 | N02-F20->N12-F04, N02-F21->N12-F05, N02-F22->N12-F02, N02-F23->N12-F03 |
| N11 | PM06 | 8 | N11-F01->N12-F01, N11-F02->N12-F01, N11-F04->N12-F01, N11-F05->N12-F01, N11-F06->N12-F01, N11-F07->N12-F01… |

## Outgoing module connections

| Callee module | Provider PM | Function edges | Examples |
|---|---|---|---|
| N03 | PM00 | 6 | N12-F01->N03-F18, N12-F02->N03-F19, N12-F03->N03-F20, N12-F04->N03-F21, N12-F05->N03-F22, N12-F06->N03-F19 |


## N12-F01 — `AppendEvent(type, payload)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 事件 |
| Logical output | sequence |
| Responsibility | 记录 quota/reset/restart/cert/deploy。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N11-F01` AptUpdate; `N11-F02` SystemUpgrade; `N11-F04` InstallKernel; `N11-F05` SetDefaultKernel; `N11-F06` ApplyTuningPreset; `N11-F07` RemoveSelectedServices; `N11-F08` Reboot; `N11-F09` RunCustomCommand |
| Direct callee(s) | `N03-F18` EventRepo.Append |
| State/side effect | May mutate module-owned state or external node state: NodeEvent、sequence cursor。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不要求企业审计`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N12-F02 — `ListEvents(after, limit)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | cursor |
| Logical output | []NodeEvent |
| Responsibility | Controller 增量拉取。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F22` HandleEventList |
| Direct callee(s) | `N03-F19` EventRepo.List |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `按 sequence`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N12-F03 — `AckEvents(sequence)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | cursor |
| Logical output | error |
| Responsibility | 标记已读取，可清理旧事件。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F23` HandleEventAck |
| Direct callee(s) | `N03-F20` EventRepo.Ack |
| State/side effect | Read-only or returns a derived view unless an injected dependency performs the documented operation. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `不影响功能状态`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N12-F04 — `ExportRuntimeState()`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 无 |
| Logical output | RuntimeStatePackage |
| Responsibility | 供 backup/DD。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F20` HandleStateExport |
| Direct callee(s) | `N03-F21` ExportState |
| State/side effect | May mutate module-owned state or external node state: NodeEvent、sequence cursor。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `包含 traffic/reset/slot/policy`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N12-F05 — `ImportRuntimeState(package)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 恢复包 |
| Logical output | RestoreReport |
| Responsibility | 恢复后重新评估 quota。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N02-F21` HandleStateImport |
| Direct callee(s) | `N03-F22` ImportState |
| State/side effect | May mutate module-owned state or external node state: NodeEvent、sequence cursor。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `避免恢复后误启用已超额用户`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |


## N12-F06 — `CleanupOldEvents(policy)`

| Contract field | Value |
|---|---|
| PM/interface owner | `PM04` |
| Implementation owner | `PM` |
| Function points | 3 |
| Kind | `service` |
| Logical input | 保留策略 |
| Logical output | CleanupReport |
| Responsibility | 清理已 ACK 旧事件。 |
| Preconditions | 节点布局已初始化；本地路径和 state.db 可访问。 |
| Direct caller(s) | `N01-F03` StartSchedulers |
| Direct callee(s) | `N03-F19` EventRepo.List |
| State/side effect | May mutate module-owned state or external node state: NodeEvent、sequence cursor。. |
| Postconditions | 成功时行为结果可通过返回值、持久化状态或任务日志观察。 |
| Error/debug contract | `磁盘保护`; always include request/task/node/module/function context when available. |
| Required verification | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| Contract-change rule | PM-owned. Worker must stop if implementation requires a new call, signature, shared schema, API route, DB owner or error/event code. |
