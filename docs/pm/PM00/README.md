# PM00 — Controller Platform, Store Core & Task Runtime

- 建议波次：Wave 1
- 范围规模：40 个 Function ID / 111 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。

## 边界

**负责：**
- `go.mod`
- `cmd/xpanel-controller`
- `internal/contracts/result`
- `internal/contracts/errors`
- `internal/contracts/task`
- `internal/controller/app`
- `internal/controller/tasks`
- `internal/controller/httpapi/common`
- `internal/controller/httpapi/tasks`
- `internal/controller/store/core`
- `internal/controller/store/tasks`
- `migrations/controller/core`
- `migrations/controller/tasks`

**不负责：**
- 领域业务 Repository/handler
- Node 运行时实现
- Xray 语义与编译

## 输入与交付

**主要输入：** 当前产品和架构基线，无业务 PM 前置。

**主要交付：**
- 建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 启动与生命周期** — C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08
2. **SQLite 与迁移核心** — C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34
3. **Task Engine 与任务编排** — C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10
4. **HTTP common 与 task adapters** — C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C00 | 8 | C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08 |
| C01 | 13 | C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34 |
| C02 | 9 | C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57 |
| C06 | 10 | C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：** 无业务 PM 前置。

**主要调用方：** PM02(25), PM12(19), PM15(16), PM04(14), PM17(12)

**主要被调用方：** PM09(1), PM03(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Controller 状态与任务信息流 | `remnawave/panel` | 观察中心化节点管理对象和任务反馈；不采用其通信拓扑 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

0. `GO-SCAFFOLD` — 初始化 `go.mod`、三个 `cmd/` 入口目录和最小包树；不实现领域行为。
1. `C00-F01` — `LoadControllerConfig(path, env)`
2. `C01-F01` — `Migrate(ctx)`
3. `C01-F02` — `WithTx(ctx, fn)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C00-F03 `RunControllerMigrations(ctx, db)` Worker implementation complete，Ready PR [#79](https://github.com/wcyws/xui/pull/79) 已创建、PM review pending；C01-F02 `WithTx(ctx, fn)` 已通过 PR [#53](https://github.com/wcyws/xui/pull/53) 合入 `main`；共享 result/error、HTTP common、C01-F01 migration、C01-F05 Health 与 C00-F02 DB open 也均已在 `main`
- 当前任务：C00-F03 Worker issue [#78](https://github.com/wcyws/xui/issues/78)，PM00 tracking [#17](https://github.com/wcyws/xui/issues/17) 保持开放
- Active Worker：C00-F03；任务说明与证据见 [`workers/c00-f03-run-controller-migrations-78.md`](workers/c00-f03-run-controller-migrations-78.md)
- 已完成能力：`internal/contracts/errors`、`internal/contracts/result`，C02-F02/F03/F04 HTTP common；Controller SQLite migration core、DB Health、DB open seam、C00-F03 credentials migration composition，以及统一 transaction runner
- 未完成能力：Controller 其余启动/生命周期、C01 其余 Store/SQLite functions、Task Engine/Repository、router 与其余 HTTP adapters
- 阻塞/待协作：PM02/PM04/PM17 只贡献领域 migration；不得自建 `schema_migrations`、runner、DB lifecycle 或 driver policy
- 接受证据：C01-F02 Worker 固定 HEAD `c8aed9c` cherry-pick 后的 PM review HEAD `63d4218`；Standards/Spec 两次隔离评审均 0 findings；PM fresh `gofmt`/diff check、focused ×100、race、`go vet ./...`、`go test -count=1 ./...`、允许路径与依赖零差异审计全通过
- 交接/技术债：未来 Controller repository 构造 `core.NewTransactor(db)`，只把本次业务写入放进 `WithTx(ctx, fn)`；不得复制 begin/commit/rollback、重试或隐藏嵌套事务。无已知 C01-F02 技术债
- Active 项：无；C00-F03 仍须单独消费 C01-F01，不与 transaction runner 合并
