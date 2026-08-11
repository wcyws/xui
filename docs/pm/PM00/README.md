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

- 状态：既有 C00-F02 `OpenControllerDB` 的 SQLite FK correction 已实现并通过 PM fixed-head Standards/Spec 审查与最小 fresh 验证；Function ID 仍为 C00-F02，不新增 Function/points。production DB 现在对每个 pooled physical connection 启用 `foreign_keys=ON`，并直接证明 separately acquired multiple connections 与 close/reopen 后 `PRAGMA foreign_keys=1`。
- 当前任务：correction issue [#130](https://github.com/wcyws/xui/issues/130)，Ready PR [#134](https://github.com/wcyws/xui/pull/134)，branch `codex/pm00-c00-f02-foreign-keys`；Worker 执行期间 `main` 前进后已重新基于 exact `origin/main@6e4253f8f6f61d7155c39f24be2a7916d20391da`。PM00 tracking [#17](https://github.com/wcyws/xui/issues/17) 保持开放。
- 当前正式 PM00 task：`019fee87-2fbb-7f22-8f85-7ac00e2693e5`（gpt-5.6-sol / medium），worktree `/root/.codex/worktrees/06ff/xui`；Linux `root`、`HOME=/root`、完全访问、当前 cwd/worktree 与 clean branch baseline 已核验。
- Active Worker：无。唯一正式 Worker task `019fee8a-4894-7ca3-b77a-c606d51f5822` 已在 worktree `/root/.codex/worktrees/d703/xui` 完成 fixed head `989f151854627d2d17026f65e739c1588090c9fe` 并停止；red/green/docs 已由 PM 集成后 rebase 到最新 main。任务说明见 [`workers/c00-f02-foreign-keys-correction-130.md`](workers/c00-f02-foreign-keys-correction-130.md)。
- 已完成能力：共享 result/error、HTTP common、Controller SQLite migration core、DB Health、既有 DB open seam、C00-F03 credentials migration composition，以及统一 transaction runner；历史证据分别保留在对应 Worker note、Issue/PR 与 `core/STATUS.md`，不在当前状态重复展开。
- 当前验收：Standards 首轮唯一 README 状态漂移已由 PM 修正，代码/测试无 finding；Spec 0 findings。fresh direct FK test 与全部 `TestOpenControllerDB_` focused regression 通过，保持现有 WAL、per-connection busy timeout、Health、failure cleanup、caller-owned DB lifecycle 和 `APP_DB_OPEN` / `DB_OPEN_FAILED` phase/context/cause 语义。
- 未完成能力：Controller process entrypoint/config/build/start、C01 其余 Store/SQLite functions、Credential Get/ResolveAuth、Node endpoint/repository、SSH、Task Engine/Repository、router 与用户可见 REST。
- 阻塞/待协作：C01-F06 在本 correction 合并前严格 blocked；本 PM/Worker 不启动或实现 C01-F06。PM02/PM04/PM17 继续只贡献领域 migration，不得自建 `schema_migrations`、runner、DB lifecycle 或 driver policy。
- 交接/技术债：本 correction 当前无新增技术债；DB 仍 caller-owned，repository 继续使用既有 `core.NewTransactor(db)`。真实 `cmd/xpanel-controller` 仍是后续 remaining gate。
- Active 项：C00-F02 FK correction #130 / Ready PR #134；Worker、PM fixed-head review、最小 fresh 验证和 GitHub handoff 已完成，停在 Ready，PM 不 merge。
