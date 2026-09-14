# PM09 — Telemetry, Events & Dashboard Read Models

- 建议波次：Wave 3
- 范围规模：42 个 Function ID / 113 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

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
- PM08单运行配置标识/runtime snapshot contract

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

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM01 node state core
- PM02 node inventory
- PM03 transport for remote snapshots
- PM08单运行配置标识/runtime snapshot contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

本轮已实际阅读的 [Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md) 与 [1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md) 提供固定commit、文件与采用/拒绝理由；按具体接口问题精读，不照搬商业模型或通信拓扑。

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 多节点状态与 Dashboard | `remnawave/panel` | 观察聚合对象和信息架构 |
| 状态/统计字段 | `MHSanaei/3x-ui` | 观察常用管理展示 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `N03-F18` — `EventRepo.Append(event)`
2. `N12-F01` — `AppendEvent(type, payload)`
3. `N10-F01` — `CollectSystemMetrics()`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 采集和传送节点实际运行配置标识、状态、用量观察与来源/时间；为 PM07未知回执提供真实状态核对，为 PM10补账提供节点持久累计观察。
- PM10是全局B账本与去重归并唯一owner；PM09不建立第二份可裁决额度账本。中心离线后的旧快照不能显示成实时全局额度或节点已执行的新限制。
- Dashboard消费真实 read model；provider缺失返回unavailable，单节点离线可报告可信not_ready，不阻塞Controller或其他节点服务。

## 当前状态

Dashboard summary read-side/handler、共享route、production REST与HTTP composition已交付。远端已具备 [C01-F35/F36 SnapshotRepo](https://github.com/wcyws/xui/blob/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM09/workers/c01-f35-f36-snapshot-repository.md)、[C28-F01 persisted reader](https://github.com/wcyws/xui/blob/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM09/workers/c28-f01-persisted-summary-reader.md)，PM00已接migration 2007和production injection；不得再将store/read model整体标为未实现。

既有最小NodeSnapshot为 node_id/state/observed_at；reader枚举完整已配置Node集合，固定90秒freshness，缺失/不可信/未来/过期或读取失败均unavailable；完整可信集合有offline/not_ready则not_ready，否则ready，来源时间取最早观察。[C28-F04 Task read证据](https://github.com/wcyws/xui/blob/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM09/workers/c28-f04-recent-tasks.md)属于独立Task链，不能作为summary来源。真实polling/collection/parser仍须单独核对；N10-F03 单运行状态 collector 由 PM08 在 #1182 获授权作直接适配，永久 owner 仍为 PM09。

本轮仅文档修订，没有启动正式PM/Worker或核验远端GitHub生命周期；活动任务、分支、PR与实现进度仍按唯一启动链fresh查询。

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
  HTTP lifecycle；后续PM00/PM16已交付真实 `cmd/xpanel-controller` 与embedded生产产物。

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
  wait；command/config后来已由PM00交付。PM09不能越权扩展Controller lifecycle state machine。

**本合同不实现或冻结**

- timer、retry、backoff 和 full polling implementation；本任务只冻结 provider seam 与 availability boundary，不在此处实现或冻结这些机制。

#### PM09-CONSUMER-CONTRACT

下一步 PM00/PM16 只消费以下最小合同：

- PM00 以可选 provider dependency 注入并调用 `ScheduleNodePolling(context.Context) error`；缺失或同步初始化失败都不阻塞 HTTP/API/SPA，结果只作为 PM09 read-side availability 的输入。
- telemetry endpoint 只读 PM09 状态；unavailable 严格返回 HTTP 503 / `UNAVAILABLE`。本合同不新增 route、DTO 或 schema。
- PM16 UI 区分 `ready`、`not-ready`、`unavailable`，只显示真实 API 结果，不使用 mock fallback。

#### 接口基线与实现边界

- 已冻结PM00 consumer seam（`NodePollingScheduler.ScheduleNodePolling(context.Context) error`）和通用错误映射（`CodeUnavailable` → HTTP 503 / `UNAVAILABLE`）。PM00 #619、PR #620 及 merge `36f172102f5708af395dfb2aa67b6e25a46fba82`（`36f1721`）是历史合同锚点；current启动行为以PRODUCT和PM00 README为准。
- 已有 `internal/controller/telemetry/snapshot.go` 的最小 NodeSnapshot（node_id/state/observed_at）与 `internal/controller/store/snapshots` 的 UpsertLatest/GetLatest 持久化 read model。完整生产 polling/collection/parser 仍未闭合；Dashboard backend/route 与 production REST consumer 已存在，无可信来源时仍返回/显示 unavailable。
- Web production path 已移除 mock fallback；显式 dev/test fixture 不是 PM09 readiness 或 production
  telemetry 的证据。
- Issue #621 是本合同唯一 tracking；本节不借用或展开历史索引。

## N10-F03 单运行状态交接（#1182）

PM08 为本片 integrating owner，只修改 `internal/node/metrics/slot_snapshot.go` 的单配置替代与测试，永久 ownership 不变。新 `RunningConfigSnapshotCollector.CollectRunningConfigSnapshot()` 通过同一个 `RunningConfigService.GetRunningConfig()` 返回 `*RunningConfigState,error`，缺记录为 nil,nil，未核实来源和读取错误如实传递，不把旧 active 当作运行成功。完整字段、验证和 PR 见 [PM08 唯一任务](../PM08/workers/running-state-1182.md) 与 [tracking #805](https://github.com/wcyws/xui/issues/805)。本片不接中心 polling、Dashboard 或生产 Agent composition。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM09/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [dashboard-summary-read-contract-625](workers/dashboard-summary-read-contract-625.md)
