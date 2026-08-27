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

### Latest completed task — N02-F10 `HandleSlotList(req)`

- Function Issue [#802](https://github.com/wcyws/xui/issues/802) CLOSED；产品 PR
  [#803](https://github.com/wcyws/xui/pull/803) MERGED；accepted product implementation head
  `2dffda145ad5541c6d666869ff8048332dffc65e`，final reviewed PR head
  `449e58211f07686673ac28ecb15c6a8f35df0319`，merge commit
  `efd84e5f5004e667a966bbb2fc4a6d2040a2903b`。tracking [#41](https://github.com/wcyws/xui/issues/41)
  保持 OPEN；精确 lifecycle 证据见 [`workers/n02-f10-handle-slot-list.md`](workers/n02-f10-handle-slot-list.md)。
- 目标链路：N02-F03 `CommandRegistry.HandleCommand` → 真实 registry 中的 `slot.list` registration →
  PM08 `HandleSlotList` handler → N07-F01 `SlotService.GetSlots()` → N03-F06 `SlotRepo.GetPair()`；成功把既有
  `SlotPair` 序列化到 wire data，provider error 由既有 N02-F03 wire error mapping 返回。
- 依赖已满足：N07-F01 provider service 已在 main 可用；PM01 N03-F02 production migration runner 已显式组合
  core v1 与 slot v4 Definitions。N02-F03 command request/handler/registry/dispatch seam 已存在。本任务不声称
  accept/serve loop 或 Agent startup composition 已可用。
- Active Worker：无。唯一正式 Worker Session `01a041ef-fbcd-7c71-aa15-afb022752efd` 已归档；clean assigned
  worktree `/root/.codex/worktrees/6a9b/xui` 已回收，远端产品分支已由 GitHub merge cleanup 删除；本地产品分支
  在 PM closeout 后回收。当前无 PM08-owned blocker、workaround、functional technical debt 或 ownership 冲突。
- PM 对 fixed head
  `a72961afe5f1ac97ccebeef5c33472999f03a0d7` 的 Standards/Spec 与数据流审查通过，独立 focused ×100、
  race ×20、common registry/HandleCommand ×20、affected vet、gofmt、diff-check 均通过；仅 2 个 task-current
  时态/术语 finding 已由同一 Worker 修复，repair head
  `e360a3aa44953082ab2f486b7101dd7ac843ef65` 的 diff 为文档 only，最终 review PASS。
- 不在范围：N10-F03、N02-F09/N02-F11、其他 N02/N07 Function、accept/serve loop、Agent startup composition、
  Xray/systemd、新 DTO/schema、DB lifecycle、fallback/retry/防御性扩张和 Zcode。

### Current capabilities and recovery

- Slot Repository foundation：N03-F06 的 schema provider、A/B 初态/single-active invariant 与 read pair seam 已交付；
  精确合同、TDD、review、验证和 lifecycle 证据从 [`archive/README.md`](archive/README.md) 路由到 Worker current。
- Slot service：N07-F01 的只读 provider service 已交付并真实组合 N03-F06；精确 review/验证/lifecycle 证据从
  [`archive/README.md`](archive/README.md) 路由到 Worker current。
- Slot list IPC：N02-F10 已提供 PM08 handler 与 `slot.list` command name，并用真实 N02-F03 registry/dispatch
  证明 success SlotPair wire data 和 provider error wire mapping；N10-F03 仍未实现。完整 accept/serve loop 与
  Agent startup composition 仍不存在，不能声称用户可达 Node IPC 已整体可用。
- Bundle apply foundation：N08-F01 `InspectBundle(path)`、N08-F02 `ValidateBundleTarget(manifest)`、
  N08-F03 `ExtractBundle(path, staging)` 和 N08-F04 `ApplyPolicyDocument(policy)` 已交付。精确 Function/PR、
  RED/GREEN、review、验证和 lifecycle 证据从 [`archive/README.md`](archive/README.md) 路由到对应 Worker
  current，避免在本 README 重复流水账。
- N08-F03 provider/consumer：PM07 Bundle v1 JSON wire → PM08 完整 decode → known Kind 固定 staging paths
  → PM08-local `ExtractReport` → future N02-F09 outer cleanup。N02-F09 仍未实现，不属于本次完成范围。
- 本 README 是唯一领域 current；[`archive/README.md`](archive/README.md) 只索引已收口能力和历史证据，
  N02-F10 已同步进入该索引。global PM route 与 active catalog 经 fresh 核验仍正确，无需修改。当前无 Active
  task/Worker；不自动启动 N10-F03、N02-F09/N02-F11 或其他 Function，等待 Supervisor 后续指派。
