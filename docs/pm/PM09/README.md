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

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：无
- 建议第一项：`N03-F18`

### C00-F05 cross-PM provider contract — Issue #169

- 2026-08-11 Reviewer 结论见 [`core/REVIEW_2026-08-11_C00_F04_F05_STARTUP_SEAM.md`](../../core/REVIEW_2026-08-11_C00_F04_F05_STARTUP_SEAM.md)：C22-F01 active owner 保持 PM09；PM00 只拥有 `NodePollingScheduler.ScheduleNodePolling(context.Context) error` consumer seam。
- C22-F01 concrete scheduler 由 PM09 封装 node source、固定 default 30-second interval 与真实 C22-F02 dependency。同步 startup/registration failure 返回 error 供 C00-F05 终止启动；后台单节点 failure 仍按 C22-F02 offline 语义处理。
- Issue #176 的 fresh dependency review 取代“C22-F01 是候选第一切片”的旧判断，见 [`core/REVIEW_2026-08-11_C22_F01_DEPENDENCY_SEAMS.md`](../../core/REVIEW_2026-08-11_C22_F01_DEPENDENCY_SEAMS.md)。C22-F01 还直接依赖未实现的 PM02 C01-F10 node source；C22-F02 又依赖未实现的 PM03 C05-F04、PM09 C22-F03/C22-F04，C22-F04 依赖未实现的 C01-F35，真实 node producer N10-F06/N10-F07/N02-F08 也不存在。
- 当前 durable requirements 只冻结了 version validation、raw JSON 可供 debug、各采集段 duration/error、poll failure 标记 offline 且不影响其他节点；没有冻结具体 NodeSnapshot 字段、JSON key/type、version encoding 或 parsed/raw persistence shape。不得据此发明 concrete schema，也不得先实现 production fake/no-op producer、parser、store 或 polling。
- 下一实现切片是 PM02 C01-F10 的 unfiltered/all-node repository path，先解除 scheduler 的真实 node-source leaf；C22-F01 仍保持 blocked，直到 transport、NodeSnapshot contract/producer/parser/store/repository 与 C22-F02 均真实可构造。
