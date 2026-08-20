# PM09 — Telemetry, Events & Dashboard Read Models

- 建议波次：Wave 3
- 范围规模：42 个 Function ID / 113 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

建立 Node 指标/事件/状态导出、Controller snapshot 持久化与解析、Dashboard read model。

## 边界

**负责：**
- `internal/controller/telemetry`
- `internal/controller/dashboard`
- `internal/controller/httpapi/dashboard`
- `internal/controller/store/snapshots`
- `migrations/controller/snapshots`
- `internal/node/metrics`
- `internal/node/events`
- `internal/node/ipc/telemetry`
- `internal/node/state/events`
- `migrations/node/events`

**不负责：**
- 配额和到期 enforcement
- 业务 Draft 修改
- 商业监控功能

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM01 node state core
- PM02 node inventory
- PM03 transport for remote snapshots
- PM08 slot/runtime snapshot contract

**主要交付：**
- 建立 Node 指标/事件/状态导出、Controller snapshot 持久化与解析、Dashboard read model。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Snapshot Repository** — C01-F35, C01-F36, C01-F37, C01-F38, C01-F39
2. **Controller Polling/状态解析** — C22-F01, C22-F02, C22-F03, C22-F04, C22-F05, C22-F06, C22-F07, C22-F08
3. **Dashboard Read Models** — C28-F01, C28-F02, C28-F03, C28-F04, C28-F05
4. **Node Metrics 与事件** — N10-F01, N10-F02, N10-F03, N10-F04, N10-F05, N10-F06, N10-F07, N12-F01, N12-F02, N12-F03, N12-F04, N12-F05, N12-F06
5. **Event State 与 adapters** — N03-F18, N03-F19, N03-F20, N03-F21, N03-F22, N02-F08, N02-F20, N02-F21, N02-F22, N02-F23, C02-F58

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 5 | C01-F35, C01-F36, C01-F37, C01-F38, C01-F39 |
| C02 | 1 | C02-F58 |
| C22 | 8 | C22-F01, C22-F02, C22-F03, C22-F04, C22-F05, C22-F06, C22-F07, C22-F08 |
| C28 | 5 | C28-F01, C28-F02, C28-F03, C28-F04, C28-F05 |
| N02 | 5 | N02-F08, N02-F20, N02-F21, N02-F22, N02-F23 |
| N03 | 5 | N03-F18, N03-F19, N03-F20, N03-F21, N03-F22 |
| N10 | 7 | N10-F01, N10-F02, N10-F03, N10-F04, N10-F05, N10-F06, N10-F07 |
| N12 | 6 | N12-F01, N12-F02, N12-F03, N12-F04, N12-F05, N12-F06 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM01 node state core
- PM02 node inventory
- PM03 transport for remote snapshots
- PM08 slot/runtime snapshot contract

**主要调用方：** PM13(8), PM01(6), PM02(3), PM10(3), PM00(1)

**主要被调用方：** PM00(5), PM02(2), PM08(2), PM03(1), PM10(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 多节点状态与 Dashboard | `remnawave/panel` | 观察聚合对象和信息架构 |
| 状态/统计字段 | `MHSanaei/3x-ui` | 观察常用管理展示 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `N03-F18` — `EventRepo.Append(event)`
2. `N12-F01` — `AppendEvent(type, payload)`
3. `N10-F01` — `CollectSystemMetrics()`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：Issue #621 provider boundary 已冻结；PR #626、#628、#630、#632 已分别完成 Dashboard read-side、
  shared route、production REST consumer 与 concrete HTTP lifecycle。当前无 Active PM09 Worker。
- 当前任务：无。polling/provider 仍未实现，但它是 optional capability，不阻塞 runnable Controller；下一步
  先由 PM00冻结并实现 command/config startup chain，PM09只在真实 provider leaf 合同完整时恢复。
- Last/delivered Worker：Session `01a01e56-d230-7f11-a009-2a7b92c551ac`，`gpt-5.6-luna/max`，`root`，worktree `/root/.codex/worktrees/8c47/xui`，starting head `a405f9d198e18a3ab5eb1cc358db8394fa7e5eb4`
- 已完成能力：PR #626 提供 PM09 dashboard summary service DTO、`SummaryReader` seam 与 HTTP handler；
  PR #628 完成 route/composition，PR #630 完成 PM16 real REST consumer，PR #632 完成 concrete HTTP lifecycle。
- 阻塞/待协作：真实 PM09 provider、`NodeSnapshot`、snapshot parser/store 仍不存在；缺失状态继续通过既有
  `503 UNAVAILABLE` 诚实呈现，不得用 mock/no-op/fake 填补。

### C28-F01/C02-F58 dashboard summary read-side HTTP contract — Issue #625 / PR #626

这是 Issue #625 的 canonical PM09 consumer contract；PR #626 合入时关闭 Issue #625。PM09 本次只冻结真实 read-side 边界，不伪造 provider、snapshot、统计或用户可达 endpoint。

#### Contract IDs

- `PM09-DASHBOARD-SUMMARY-HTTP`
- `PM09-DASHBOARD-SUMMARY-DTO`
- `PM09-DASHBOARD-STATE-MACHINE`
- `PM09-DASHBOARD-READER-SEAM`
- `PM16-DASHBOARD-REST-HANDOFF`

#### HTTP and DTO contract

- Exact route: `GET /api/v1/dashboard/summary`。
- Success uses the existing common success envelope and HTTP 200. `data` contains only `state` (`ready` or `not_ready`), `generated_at`, and `source.kind` / `source.observed_at` provenance. The only legal first-version source kind is `persisted_node_snapshots`; times are Go `time.Time` on the seam and RFC3339/RFC3339Nano on the wire.
- `offline` is a future single-node/read-model input state. A trusted aggregate containing an offline node becomes `not_ready`; it is not exposed as a top-level DTO state and does not justify fabricated node counts.
- Missing/typed-nil reader, provider/read-model failure, or missing/untrusted provenance is domain `CodeUnavailable`, written by the existing common envelope as HTTP 503 with `error.code=UNAVAILABLE`. `ready`/`not_ready` are trusted 200 states; `offline` maps into trusted `not_ready`; `unavailable` maps to 503 and never to an empty or fake success.

#### Signatures

```go
dashboard.SummaryReader.GetDashboardSummary(context.Context) (dashboard.Summary, error)
httpapi/dashboard.NewSummaryHandler(reader)
(*SummaryHandler).HandleDashboardSummary(http.ResponseWriter, *http.Request) error
```

#### Handoffs and reachability

- PM00 must inject the `SummaryReader` into shared `Services` and register `GET /api/v1/dashboard/summary` in `BuildRouter`; PM00 retains HTTPServer lifecycle, composition, cancel/wait, and resource ownership.
- PM16 calls `GET /api/v1/dashboard/summary` and parses the existing common envelope. A 200 `data` payload is readiness-only and must not be decoded as the existing mock count DTO. A 503 with `error.code=UNAVAILABLE` renders visible `unavailable`; PM16 adds no fallback and invents no polling or retry.
- 该历史合同随后已由 PR #628 注册 route、PR #630 接入 production Web consumer、PR #632 接入 concrete
  HTTP lifecycle；仍需真实 `cmd/xpanel-controller` 才形成用户可运行进程。

### C22-F01 polling/provider availability contract — Issue #621

本节是 PM09 对 C22-F01 的唯一当前合同。Issue #621 是本合同唯一 tracking；本节不新增 route、DTO 或 schema，也不把未裁决的 `NodeSnapshot` 字段、JSON key/type、版本编码或 persistence shape 变成隐含设计。

#### Contract IDs

- `C22-F01-PROVIDER-SEAM`：provider 的同步初始化/注册 seam。
- `PM09-READINESS-SOURCE`：PM09 provider/read-model 的真实可用性来源。
- `PM09-CONSUMER-CONTRACT`：PM00 与 PM16 的最小消费边界。

#### C22-F01-PROVIDER-SEAM

- seam 精确为 `ScheduleNodePolling(context.Context) error`。传入的 `context.Context` 是 caller-owned lifecycle context；provider 只观察其取消，不取得额外的生命周期所有权。
- 返回值只报告同步初始化/注册结果。返回 `nil` 仅表示 provider 已接受该 context，真实 node source 与 poll dependency 已完成同步初始化/注册，后台工作已开始，并由该 context 的取消驱动停止。
- 返回 `nil` 不表示已有 snapshot、任一节点 online、telemetry fresh 或 dashboard ready。
- provider 不新增生命周期 handle；HTTP lifecycle、cancel、wait 和 resource close 仍由 PM00 的既有边界处理。

#### Provider availability and failure semantics

- **Provider missing**：可选 dependency 为 `nil` 或 typed-nil。Controller、HTTP、API 和 SPA 仍可启动；telemetry/dashboard read side 必须真实报告 `unavailable`。
- **Initialization failure**：provider 调用返回非 `nil` error。该错误不能阻止 Controller、HTTP、API 或 SPA 启动；composition/startup diagnostics 必须保留原始 cause，read side 同样为 `unavailable`。
- **单节点运行期 poll failure**：由未来 C22-F02 形成该节点的真实 `offline`/`not-ready` 状态，并继续处理其他节点；本合同不定义具体 node-state schema。
- **Provider-wide runtime failure**：若该失败使 read side 无法提供可信的已持久化 read model，则 `PM09-READINESS-SOURCE` 标记为 `unavailable`，API 返回 domain `CodeUnavailable`。本合同不定义恢复策略。
- 本合同不发明 retry、backoff、timer 或额外 lifecycle handle，也不实现 full polling。

#### PM09-READINESS-SOURCE

- 唯一真实来源是 PM09-owned provider/read-model state，加上 persistence 已实现后的 persisted snapshot provenance/freshness。
- 只有 provider 自身成功初始化，且 read model 存在真实、可服务状态时，readiness 才是 `ready`。
- `not-ready` 必须对应可识别的真实 node/read-model state，例如 C22-F02 报告的单节点 offline 状态；它不是用空结果代替数据。
- `unavailable` 表示 provider 或 read side 缺失、失败或不可信；不得用 empty snapshot、mock/no-op、fake ready 或其他伪造状态代替。
- API/domain `CodeUnavailable` 沿现有 PM00 common mapping 映射为 HTTP 503，wire code 为 `UNAVAILABLE`。PM16 production UI 必须按真实 API error 显示 `unavailable`/`not-ready`，不得回退 mock data。

#### Ownership boundary

**PM09 owned**

- C22-F01 provider orchestration contract。
- 未来 C22-F02 runtime node state。
- C22-F03 parser。
- C22-F04/C01-F35 persistence、read-model provenance 与 readiness source。

**明确不属于 PM09 provider ownership**

- PM00 composition root，以及 HTTP lifecycle、cancel、wait、resource close。
- PM16 production REST consumer 与 UI；mock removal 已完成。
- PM03 SSH。
- C00-F05/C00-F06 与 concrete HTTP lifecycle 属于 PM00；PR #632 已让 concrete server 自有 cancel/shutdown/
  wait，但真实 command/config 仍未完成。PM09 不能越权扩展 Controller lifecycle state machine。

**本合同不实现或冻结**

- timer、retry、backoff 和 full polling implementation；本任务只冻结 provider seam 与 availability boundary，不在此处实现或冻结这些机制。

#### PM09-CONSUMER-CONTRACT

下一步 PM00/PM16 只消费以下最小合同：

- PM00 以可选 provider dependency 注入并调用 `ScheduleNodePolling(context.Context) error`；缺失或同步初始化失败都不阻塞 HTTP/API/SPA，结果只作为 PM09 read-side availability 的输入。
- telemetry endpoint 只读 PM09 状态；unavailable 严格返回 HTTP 503 / `UNAVAILABLE`。本合同不新增 route、DTO 或 schema。
- PM16 UI 区分 `ready`、`not-ready`、`unavailable`，只显示真实 API 结果，不使用 mock fallback。

#### Current baseline facts

- 当前相关 baseline 只有 PM00 consumer seam（`NodePollingScheduler.ScheduleNodePolling(context.Context) error`）和通用错误映射（`CodeUnavailable` → HTTP 503 / `UNAVAILABLE`）。PM00 #619、PR #620 及 merge `36f172102f5708af395dfb2aa67b6e25a46fba82`（`36f1721`）是 canonical。
- 当前不存在 PM09 provider、`NodeSnapshot` type 或 snapshot store/parser；Dashboard backend/route 与
  production REST consumer 已存在，provider 缺失时诚实返回/显示 unavailable。
- Web production path 已移除 mock fallback；显式 dev/test fixture 不是 PM09 readiness 或 production
  telemetry 的证据。
- Issue #621 是本合同唯一 tracking；本节不借用或展开历史索引。
