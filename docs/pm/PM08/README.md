# PM08 — Node Xray, Slots & Deployment Apply

- 建议波次：Wave 2
- 范围规模：34 个 Function ID / 110 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现节点 Xray 进程、Slot A/B、Slot Repository、Bundle Apply 和 deployment IPC。

## 边界

**负责：**
- `internal/node/xray`
- `internal/node/slots`
- `internal/node/deploy`
- `internal/node/ipc/deployment`
- `internal/node/state/slots`
- `migrations/node/slots`

**不负责：**
- Controller 侧部署编排
- 业务 Draft 编辑
- 流量配额策略
- `internal/contracts/bundle` 的落盘或维护

## 输入与交付

**主要输入：**
- PM01 node platform/state core
- PM05 IR types
- PM06 compiler output contract
- PM07 落盘的最小 Bundle `manifest/apply-result` contract
- PM10 落盘的 typed `TrafficPolicyDocument` / `NodeUsageMode` contract 和 `N03-F23` policy store

**主要交付：**
- 实现节点 Xray 进程、Slot A/B、Slot Repository、Bundle Apply 和 deployment IPC。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Slot Repository** — N03-F06, N03-F07, N03-F08, N03-F09
2. **Xray 进程控制** — N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11
3. **A/B Slot 生命周期** — N07-F01, N07-F02, N07-F03, N07-F04, N07-F05, N07-F06, N07-F07, N07-F08
4. **Bundle Apply 与恢复** — N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08
5. **Deployment IPC handlers** — N02-F09, N02-F10, N02-F11

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| N02 | 3 | N02-F09, N02-F10, N02-F11 |
| N03 | 4 | N03-F06, N03-F07, N03-F08, N03-F09 |
| N04 | 11 | N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11 |
| N07 | 8 | N07-F01, N07-F02, N07-F03, N07-F04, N07-F05, N07-F06, N07-F07, N07-F08 |
| N08 | 8 | N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM01 node platform/state core
- PM05 IR types
- PM06 compiler output contract

**主要调用方：** PM10(5), PM01(3), PM09(2), PM12(1)

**主要被调用方：** PM01(2)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- Slot Repository、Xray process wrapper 和基础 Slot 状态可以在 PM01 的 Node core 完成后开始。
- PM08 是共享 Bundle contract 的评审方和消费者；在 N08 Bundle Apply 开始前评审 PM07 提供的最小 contract，但不在自己的路径复制或另建 Bundle 类型。
- Bundle Apply、manifest 校验和最终切换必须等待 PM07 最小 Bundle contract，并接 PM06 的 compiler output；不需要等待整个 PM06 或 PM07 Wave 3 编排完成。
- `N08-F04` 从 PM07 Bundle 取得 opaque policy JSON 后，负责按 PM10 contract decode/validate，再调用 PM10 `N03-F23` 原子替换 singleton current policy；不得直接调用 PM01 `N03-F03` 通用 transaction，也不得清零 usage。缺失/非法 `node_usage_mode` 直接失败，无 fallback。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Xray 进程/Stats/API | `XTLS/Xray-core` | 配置测试、运行和统计 |
| Node 安装布局 | `XTLS/Xray-install` | service 和目录；双 Slot 为 XUI 自有设计 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `N04-F01` — `TestConfig(binary, configPath)`
2. `N03-F06` — `SlotRepo.GetPair()`
3. `N03-F07` — `SlotRepo.Get(slot)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

### Latest completed task — N03-F06 `SlotRepo.GetPair()`

- Reviewer canonical PR [#790](https://github.com/wcyws/xui/pull/790)、Function Issue
  [#791](https://github.com/wcyws/xui/issues/791) 与产品 PR
  [#792](https://github.com/wcyws/xui/pull/792) 已完整闭环；accepted product/Worker head
  `fac62c975f0e223abf6999f83568f97121508579`，最终 PR head
  `5b5c5f0f500fa6bc54cc12e60497ddfac039fa9e`，merge commit
  `7c2c12e2aeda1652e1a206be45c5967003f4d5cb`。
- version 4 `create_core_slots` Definitions 创建 exact A/B rows、single-active partial unique index 和
  `CoreSlot`/`SlotPair` public seam；`GetPair` 从单次 A/B SQLite snapshot 返回自洽 pair/Active，保持只读。
- PM fixed-head review：Standards `0 hard / 1 retained test-only judgement call`；原 two-query torn-snapshot Spec
  finding 已由 `82e0e8b` 修复，最终 Spec PASS。merged-main focused ×100、snapshot ×20、race、相关/全局 vet、
  gofmt/diff-check 通过；全仓只复现既有 root-only IPC permission-probe baseline failure。
- Active Worker：无。正式 Worker Session `01a03e17-d6ac-7be3-a6f1-29af2a296844` 已归档；clean assigned
  worktree `/root/.codex/worktrees/c125/xui`、本地/远端任务 branch 均已回收。Issue #791 CLOSED，PR #792
  MERGED，tracking #41 保持 OPEN；无 workaround 或本 Function functional technical debt。
- 当时唯一的下游 blocker（PM01-owned N03-F02 production composition）已由 #794/#795/#796 解除；该项不再
  是 current blocker。N03-F06 已完成不等于 N07-F01 或其 callers 已实现。

### Active task — N07-F01 `GetSlots()`

- N03-F02 production composition 已通过 #794/#795/#796 合入；fresh `origin/main@dcd310da161bd78c61ec7aee82f1aa0d291f8b48`
  的 `internal/node/state/core.MigrateStateDB` 显式组合 node core v1 与 slot v4 Definitions。N07-F01 依赖已解锁，
  但 `internal/node/slots` 尚不存在，N07-F01 及 N02-F10/N10-F03 callers 均尚未实现。
- 当前任务只实现 N07-F01 provider service：注入 public `GetPair() (state/slots.SlotPair, error)` seam，调用恰
  一次并原样返回同一个 pair 或同一个 error；不 seed、repair、fallback、改写、吞错或管理 DB lifecycle，
  不复制 slot DTO。唯一 active invariant 继续由已交付的 schema/repository 保证。
- Active Worker：正式 Worker Session `01a040cc-6473-74c0-abf3-03603c91cc8a`，模型/reasoning
  `gpt-5.6-luna`/`max`，root，filesystem `danger-full-access`、approval `never`，分配 cwd/worktree
  `/root/.codex/worktrees/4874/xui`；baseline `origin/main@dcd310da161bd78c61ec7aee82f1aa0d291f8b48`，branch
  `pm08/n07-f01-get-slots`。Function Issue #798、产品 PR #799 与 tracking #41 均已建立；唯一 Worker 路径限于
  `internal/node/slots/**` 与 `docs/pm/PM08/**`，不实现或宣称 callers 可用。Zcode 未启用。
- 下一步：PM 完成最终 fixed-head review/merge/closeout/cleanup；Worker 不创建第二分支或 PR，不自动启动下一
  Function。

### Current capabilities and recovery

- Slot Repository foundation：N03-F06 的 schema provider、A/B 初态/single-active invariant 与 read pair seam 已交付；
  精确合同、TDD、review、验证和 lifecycle 证据从 [`archive/README.md`](archive/README.md) 路由到 Worker current。
- Bundle apply foundation：N08-F01 `InspectBundle(path)`、N08-F02 `ValidateBundleTarget(manifest)`、
  N08-F03 `ExtractBundle(path, staging)` 和 N08-F04 `ApplyPolicyDocument(policy)` 已交付。精确 Function/PR、
  RED/GREEN、review、验证和 lifecycle 证据从 [`archive/README.md`](archive/README.md) 路由到对应 Worker
  current，避免在本 README 重复流水账。
- N08-F03 provider/consumer：PM07 Bundle v1 JSON wire → PM08 完整 decode → known Kind 固定 staging paths
  → PM08-local `ExtractReport` → future N02-F09 outer cleanup。N02-F09 仍未实现，不属于本次完成范围。
- N03-F06 lifecycle 已闭环且不再是 Active task；完整交付证据由 PM08 archive index 路由。本 README 是唯一
  领域 current，global PM route 与 active catalog 无需修改。
