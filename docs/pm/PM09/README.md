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
- 当前任务：N10-F03 `CollectSlotSnapshot()`，Function Issue
  [#806](https://github.com/wcyws/xui/issues/806)，计划唯一分支 `pm09/n10-f03-collect-slot-snapshot`、一个产品 PR。
- Active Worker：正式 PM09 Worker Session `01a0420a-9c61-7270-8c4c-b045793cfcfa`，Role=Worker，模型
  `gpt-5.6-luna` / reasoning `max`；当前 Linux 用户 `root`，`HOME=/root`，`CODEX_HOME=/root/.codex`；
  实际 cwd/worktree `/root/.codex/worktrees/7ad9/xui`；filesystem/sandbox=`danger-full-access` /
  unrestricted，approval=`never`（完全访问）；starting/product baseline=`origin/main@4db0eeb563706e51a49dbd24c4af0deeae7a9329`，
  intake/docs commit=`557777c2c1eabc9a2a149721eff33af79fb81b60`。fresh 核验当前 checkout 为 detached `HEAD`
  （HEAD=`557777c2c1eabc9a2a149721eff33af79fb81b60`），与唯一远端任务 branch
  `origin/pm09/n10-f03-collect-slot-snapshot` 同 SHA；这是 Codex worktree materialize 的正常形态，不构成
  branch/ownership blocker。当前状态：Ready handoff（实现与验证完成）；实现提交
  `446c24e4fdd82c5744d22c11c1635021d5de73d5` 已沿该唯一 branch 使用显式 refspec push，唯一产品 PR
  [#807](https://github.com/wcyws/xui/pull/807) 待 PM09 fixed-head review。
- 可执行依赖：N03-F02 production migration 已显式组合 core v1 与 slot v4 Definitions；N03-F06
  `SlotRepo.GetPair()` 和 N07-F01 `SlotService.GetSlots()` 已在 `main@4db0eeb563706e51a49dbd24c4af0deeae7a9329`
  可用。N07-F01 注入 `GetPair()` 并原样返回 `SlotPair/error`。
- N10-F03 边界：只在 `internal/node/metrics/**` 实现最小 typed collector，直接消费 N07-F01 public provider
  seam，返回既有 `internal/node/state/slots.SlotPair`。直接边为 N10-F03 → N07-F01、N10-F06 → N10-F03。
- 明确不在范围：N10-F06 与其他 N10 Function、NodeSnapshot DTO/JSON、telemetry IPC、N02-F10、IPC/JSON
  绕回、accept/serve/startup composition、Xray/systemd、schema、fallback/retry、防御性扩张与 Zcode。
- 最小完成证据：provider 恰一次调用并原样返回 exact pair/error；真实 production state DB migration →
  SlotRepo → SlotService → collector 组合证明；focused test、gofmt、相关 package vet 与 diff check。
- 阻塞：无。`internal/node/slots/**`、`internal/node/state/slots/**` 与 migrations 为 PM08/shared 只读依赖；若
  实现必须修改这些路径或冻结新产品含义，立即停工并沿 Worker → PM09 → Supervisor 上报。
- 下一步：PM09 对 PR #807 做 fixed-head review 与必要返修/验收，随后合并并完成 Issue/README/
  tracking/branch/worktree/Worker/PM lifecycle 收口。

## 当前能力与历史边界

- 已完成：PR #626、#628、#630、#632 分别提供 Dashboard summary read-side、shared route、production REST
  consumer 与 concrete HTTP lifecycle；缺少可信 provider/read model 时继续诚实返回/显示 `503 UNAVAILABLE`。
- C28-F01/C02-F58 Dashboard read-side 与 C22-F01 polling/provider 的详细已交付合同、Issue/PR 证据和当时
  baseline 已迁至 [`../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md`](../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md)。
  它们只在追溯对应合同或解决冲突时读取，不得覆盖本节 N10-F03 current。
