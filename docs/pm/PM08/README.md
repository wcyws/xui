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

### Active assignment — N03-F06 `SlotRepo.GetPair()`

- 本轮唯一指派为 N03-F06 `SlotRepo.GetPair()`；正式 Worker Session
  `01a03e17-d6ac-7be3-a6f1-29af2a296844`（`gpt-5.6-luna` / reasoning `max`）位于系统分配 detached
  worktree `/root/.codex/worktrees/c125/xui`，setup head 为
  `17555122423d67b7069a1de2d8793dced83022cf`，fresh baseline 为
  `origin/main@d872e7ad541909ceb13b81acebf72b6364f12cc9`。
- Reviewer canonical 已通过 docs-only PR [#790](https://github.com/wcyws/xui/pull/790) 合并到 active N03-F06
  catalog 行：同一 Function 纵切片提供 version 4 `create_core_slots` Definitions、A/B empty seed、single-active
  partial unique index、`CoreSlot`/`SlotPair` public seam 与只读 `GetPair`，不新增 Function。
- Function Issue [#791](https://github.com/wcyws/xui/issues/791) OPEN；唯一 branch
  `pm08/n03-f06-slot-repo-get-pair-791` 已从上述 baseline 显式推送，初始产品 commit 为
  `fe1fd9d70d51a7d3d4dcf924505f2bf573661cad`，fixed-head repair commit 为
  `82e0e8bbcb832d9b7570769988f199f72b9e8727`。产品验收 head 为
  `fac62c975f0e223abf6999f83568f97121508579`；PR [#792](https://github.com/wcyws/xui/pull/792) 已标记 Ready、
  mergeable/CLEAN，等待普通 merge。
- Worker 已完成首个有效 RED→GREEN，并按 fixed-head Spec finding 修复为单次 A/B snapshot：使用绝对
  `/usr/local/go/bin/go`，focused test、race、相关 package vet、
  gofmt、`git diff --check` 均通过；全仓仅复现 root-only `internal/node/ipc/common` permission probe 失败，
  不属于本 Function 或 allowlist。实现变更严格限于 `internal/node/state/slots/**` 与
  `migrations/node/slots/**`，current 详见
  [`n03-f06-slot-repo-get-pair.md`](workers/n03-f06-slot-repo-get-pair.md)。
- PM fixed-head review：Standards `0 hard / 1 retained test-only judgement call`；Spec finding 已在
  `82e0e8b` 修复并于 `fac62c9` 复核 PASS。PM 独立 focused ×100、snapshot ×20、race、相关/全局 vet、
  gofmt/diff-check 通过；全仓只复现相同 baseline failure。
- 唯一下游 blocker 是 PM01-owned N03-F02 production composition 在 N07-F01 前显式消费 slot Definitions；
  不阻塞本 Worker，但 composition 合入前不得实现或声称 N07-F01/callers 可用。
- `docs/routes/PM_INDEX.md`、本 README 的 ownership/允许路径和
  [`archive/README.md`](archive/README.md) 当前索引均 fresh 核对无须改动；Zcode 未启用。

### Latest completed task

- N08-F03 `ExtractBundle(path, staging) -> ExtractReport` 已通过 Function Issue
  [#786](https://github.com/wcyws/xui/issues/786) 与产品 PR
  [#787](https://github.com/wcyws/xui/pull/787) 完整交付；accepted product head
  `8016156d9fc3bcde67236fd81a398a5085b09a24`，最终 PR head
  `44a87fc51ff952b17c441d17fa7397c25893490b`，merge commit
  `cb9525e25864906bac113732e6bceee64795de91`。
- PM fixed-head review：Standards `0 hard / 1 retained low-risk judgement call`；Spec 产品行为 PASS。PM
  merged-main focused ×100、race、package/global vet、gofmt/diff-check 通过；全仓只复现 baseline 相同的
  root-only `internal/node/ipc/common` permission-probe failure。
- Active Worker：无。正式 Worker Session `01a039ba-1333-7992-be59-3103b82c1efb`
  （`gpt-5.6-luna` / reasoning `max`）已归档；clean assigned worktree
  `/root/.codex/worktrees/d91c/xui` 已回收；本地/远端实现 branch
  `pm08/n08-f03-extract-bundle-786` 已删除。Function Issue #786 CLOSED，PR #787 MERGED，tracking #41
  保持 OPEN；无遗留产品 blocker、workaround 或 functional technical debt。

### N08-F03 canonical boundary

- Reviewer docs-only PR [#784](https://github.com/wcyws/xui/pull/784) 已以 merge commit
  `533d29f67a514d7494fb5574761e538a243385fe` 把完整合同写入 active N08-F03 catalog row；543 Functions /
  1602 points / 649 edges 均不变，先前 #783 记录的合同 blocker 已解除，无需用户新增产品裁决。
- 输入是 PM07 单个 JSON wire Bundle path 与调用前必须不存在的 staging path。先完整 decode，成功后才创建
  本函数独占 staging；目标已有文件、空目录或非空目录均冲突并保持完全不变。
- PM08 Node-local `ExtractReport` 只含 `CoreConfigPath`、`TrafficPolicyPath`；对应 component 缺失时字段为空。
  `Name` 只用于展示/诊断，不参与路径。`core-config` 固定写 `<staging>/core/config.json`，
  `traffic-policy` 固定写 `<staging>/policy/traffic-policy.json`；未知 Kind 不物化、不进入 report。
- staging 创建后的任何失败删除整个本次目录；成功后 ownership 转给唯一 caller N02-F09，由完整 apply 外围
  cleanup。本 Function 不做目录原子替换，不写/切 Slot，不恢复 tar.gz，不修改 PM07 JSON wire。
- 验证只覆盖 fixed paths/原始 JSON、缺失与未知 Kind、Name 不参与路径、既有 staging 零修改、decode 前不
  创建、创建后失败全清理、成功后 caller cleanup，以及 inbox/Slot/DB/systemd 不变；N02-F09-shaped caller
  只作为最小调用链证据，不实现 N02-F09。

### Current capabilities and recovery

- Bundle apply foundation：N08-F01 `InspectBundle(path)`、N08-F02 `ValidateBundleTarget(manifest)`、
  N08-F03 `ExtractBundle(path, staging)` 和 N08-F04 `ApplyPolicyDocument(policy)` 已交付。精确 Function/PR、
  RED/GREEN、review、验证和 lifecycle 证据从 [`archive/README.md`](archive/README.md) 路由到对应 Worker
  current，避免在本 README 重复流水账。
- N08-F03 provider/consumer：PM07 Bundle v1 JSON wire → PM08 完整 decode → known Kind 固定 staging paths
  → PM08-local `ExtractReport` → future N02-F09 outer cleanup。N02-F09 仍未实现，不属于本次完成范围。
- 下一步：N08-F03 lifecycle 已闭环，不自动启动下一 Function；等待 Supervisor 后续领域指派。global PM
  route 与 active catalog 无需修改，PM08 archive index 已同步，本 README 是唯一领域 current。
