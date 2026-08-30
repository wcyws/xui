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

- PM tracking：[#805](https://github.com/wcyws/xui/issues/805)，与本 README 互链；旧 Issue #621 是已关闭的
  C22-F01 Function 合同，不是 PM tracking。
- 当前任务：无。N10-F03 production migration v5 consumer assertion correction 已关闭；复用的 Function
  Issue [#806](https://github.com/wcyws/xui/issues/806) CLOSED，唯一产品 PR
  [#828](https://github.com/wcyws/xui/pull/828) MERGED。该 correction 只维护既有 N10-F03 production
  composition test，不重新实现 N10-F03、不新增 Function/points。
- 交付证据：product baseline `cae81c5fb438eefeb993737ff769f912f6064a0d`；accepted implementation
  `d4d11d4355df1f62ce6732849f61dfc0d0eee7a6`；Worker final handoff
  `74e5708a5809bf547f5106f9cc959e8e335f623c`；PM final reviewed head
  `cff49ef04fa073c89be8d6f8ce275ba4eb45fcec`；product merge/current
  `7c5667065044834496bfc10f691fcbbeba33da3e`。
- Active Worker：无。唯一正式 Worker Session `01a04aec-6925-7f70-9b20-7c9936c3b8d3` 已归档；其
  `gpt-5.6-luna` / reasoning `max`，root saved project 完全访问、无 filesystem sandbox、approval disabled，
  assigned cwd/worktree `/root/.codex/worktrees/6666/xui`，pre-Worker docs baseline
  `865fa6107c32ade9ce779d0a9af63c6d78ee1628`。启动时唯一 branch 仍附着 PM worktree，Worker 零改动停止并
  上报；PM 在同一 commit detach 后只恢复此同一 Session，未创建 replacement Worker。完整环境、初始失败、
  committed diff 与验证见 [`workers/n10-f03-v5-consumer-assertion.md`](workers/n10-f03-v5-consumer-assertion.md)。
  Worker clean worktree、已合并本地 branch 与远端 head 均已回收。
- 当前 production composition：`MigrateStateDB` 组合 core v1、PM10 traffic v2/v3/v5 与 PM08 slots v4，
  排序并应用为 v1→v5，current version 为 PM10-owned
  `CurrentTrafficPolicyCollectionMigrationVersion`。PM09 test 现使用既有 migration version/name constants
  精确断言 applied v1/v2/v3/v4/v5 与 current v5。
- 既有 N10-F03 能力保持不变：`SlotSnapshotCollector` 经 N07-F01 `GetSlots()` 恰一次调用并原样返回
  `SlotPair/error`；真实 v1→v5 state migration → N03-F06 `SlotRepo.GetPair()` → N07-F01
  `SlotService.GetSlots()` → N10-F03 collector 的 production composition/slot snapshot 闭环仍由测试证明。
- 修改路径：`internal/node/metrics/slot_snapshot_test.go`，以及 PM09 README、Worker task、相关 PM09 archive
  与索引文档；没有 production code、schema、migration、PM01/PM10 contract 或其他 collector 变更。
- 本次已完成 lifecycle 明确不在范围：N05-F01、C23-F09、PM04 identity/compiler maps、N10-F06 与其他
  metrics/telemetry collectors、scheduler/quota、PM08 deploy/N08-F04、IPC permission probe、其他 Function、
  跨 PM 代码、global canonical、fallback/retry/兼容逻辑。该 lifecycle 未处理 Zcode，未来委派只按全局
  current 与 PM route；`go test ./...` 的 IPC permission probe 不扩大范围。
- 验收：PM fixed-head review 无 findings；独立 non-cached focused/affected tests、build、vet、race、
  diff/allowlist 均通过。无 workaround、functional debt、blocker、fallback 或兼容路径变化。下一步只向
  Supervisor 返回短证据包；不得把 correction 计为新能力或借此启动其他 Function。

## 当前能力与历史边界

- N10-F03 首次实现、PR #807 和旧 Worker lifecycle 的完整收口证据已迁至
  [`../../archive/2026-08-29_PM09_CURRENT_PRE_V5_ASSERTION_CORRECTION.md`](../../archive/2026-08-29_PM09_CURRENT_PRE_V5_ASSERTION_CORRECTION.md)。
  它只用于追溯既有能力与资源回收，不作为本次 Active Worker 或 v5 production contract。
- 已完成：PR #626、#628、#630、#632 分别提供 Dashboard summary read-side、shared route、production REST
  consumer 与 concrete HTTP lifecycle；缺少可信 provider/read model 时继续诚实返回/显示 `503 UNAVAILABLE`。
- C28-F01/C02-F58 Dashboard read-side 与 C22-F01 polling/provider 的详细已交付合同、Issue/PR 证据和当时
  baseline 已迁至 [`../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md`](../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md)。
  它们只在追溯对应合同或解决冲突时读取，不得覆盖本节 N10-F03 current。
