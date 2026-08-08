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

- 状态：Wave 1 进行中，共享契约已合入（PR #19），PR #29 的正式 Reviewer 修复项已完成并经 PM00 fresh verification 通过，等待正式 Reviewer 复审与后续合并决定
- 当前任务：`HTTP-COMMON-ADAPTERS`（C02-F02/C02-F03/C02-F04）完成 Review #4887530521 的 4 Important + 2 Minor 修复，PM00 未接续下一项
- Active Worker：`HTTP-COMMON-ADAPTERS`（Function IDs：C02-F02、C02-F03、C02-F04）
  - Branch：`pm00/http-common-adapters`（从 `main` @ `c914ec8` 新建，即 PR #19 合入后基线）
  - PR：[PR #29](https://github.com/wcyws/xui/pull/29)；关联 tracking #17 与 worker #23
  - Worker 文件：[`workers/http-common-adapters.md`](workers/http-common-adapters.md)
- 已完成能力（含此前 `COMMON-RESULT-ERROR`）：
  - `internal/contracts/errors`：结构化 `DomainError`（稳定 `Code`、`Message`、可选 `Op`/`Context`、可包装底层 error），正确支持 `errors.Is`（按 Code 匹配）与 `errors.As`；提供 `New`/`Errorf`/`Wrap` 与 `NotFound`/`Invalid`/`Conflict`/`Unavailable` typed helper、`CodeOf` 提取器；仅依赖标准库。
  - `internal/contracts/result`：泛型 `Result[T]`（`Ok`/`Success`、`Err`/`Failure`、`From`、`Map`/`MapErr`/`AndThen`、`MustGet`、`Into`），零值为失败并合成错误；仅依赖标准库 + `internal/contracts/errors`。
  - `internal/controller/httpapi/common`（本轮新增）：
    - C02-F02 `DecodeJSON(r, dst)`：单 JSON value 解码 + 拒绝尾随非空内容 + 统一 `API_BAD_JSON`；底层 cause 经 `errors.As` 可达。
    - C02-F03 稳定入口 `WriteAPIResult[T](w, result.Result[T])` 保持 Catalog 的两参数、无返回值契约；`WriteAPIResultContext[T](w, ctx, result.Result[T]) error` 负责 context request-id 与 marshal/write error observability。两者共享统一 envelope（`ok`/`request_id`/`data?`/`error?`），任何路径都生成非空 request id。
    - C02-F04 `MapDomainError(err)`：`errors.As` 取 `*DomainError`，映射 5 个共享 code 到 status + wire code；未知/nil/领域私有 code 统一 `INTERNAL_ERROR` 且不泄漏原始文本。
    - request id 经最小 context helper（`WithRequestID`/`RequestIDFrom`/`NewRequestID` + `RequestIDHeader`）传递，无 middleware/单例/认证。
  - 下游消费证明：`internal/contracts/result/example_test.go` 与 `internal/controller/httpapi/common/example_test.go`（外部包）展示 PM01/PM05/未来 C02 handler 风格消费，仅导入 contracts + common 包。
- 阻塞/待协作：等待正式 Reviewer 对 Review #4887530521 修复的复审；未阻塞 PM01/PM05，PR #29 未合并。
- 下游交接（PM01 Node、PM05 Xray、未来 C02 handler）：
  - handler 可用稳定入口 `common.WriteAPIResult(w, result.Ok(v))`；需要传递 `r.Context()` 或观测 marshal/write error 时使用 `common.WriteAPIResultContext(w, r.Context(), result)`。`DecodeJSON` → 业务 `result.Result[T]` → 写响应，错误自动落 `API_BAD_JSON`/`MapDomainError`。
  - 错误建议用 `errors.NotFound/Invalid/...` 以获得稳定 wire code；未知错误自动落 `INTERNAL_ERROR`（不泄漏）。
  - request id：router（C02-F01）注入 `common.WithRequestID(ctx, id)`，`WriteAPIResultContext` 回写；稳定两参数入口在 context 不可用时自动生成非空 id，nil/空 context value 同样 fallback。
  - 领域私有 error code、`CodeInternal`、plain/wrapped unknown 均为 `500 / INTERNAL_ERROR / internal error`；invalid/not_found/conflict/unavailable 可保留 `DomainError.Message`。
- 限制/技术债：
  - 未实现 C02-F01 router、C02-F05 SSE、C02-F06 artifact、C02-F07 SPA、Task handlers 或领域 API；envelope DTO 只服务 C02-F02/F03/F04。
  - wire envelope 当前为约定，未在 OpenAPI/JSON Schema 固化；待 router/handler 落地后统一文档。
  - `MaxJSONBody` 固定为 1 MiB；本任务不提供配置层，超出上限的 payload 由 `DecodeJSON` 拒绝。
  - 未引入认证、middleware framework、全局单例、审计、安全过滤或 schema/validator（按产品边界不做）。
- 建议下一项：待本轮 PR 合入后，由 Supervisor 决定是否启动 C02-F01 router、`GO-SCAFFOLD` 或并发 PM01/PM05 首个 Worker；PM00 不自行推进。
