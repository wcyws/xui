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

### Active assignment

- 正式 PM08 Session/task：`01a039a4-6490-7f30-b28e-e0d7bd573959`；当前唯一正式 Worker Session：
  `01a039ba-1333-7992-be59-3103b82c1efb`（delegated `gpt-5.6-luna` / reasoning `max`），负责
  `N08-F03 ExtractBundle(path, staging) -> ExtractReport`。
- Worker 分配 cwd/worktree：`/root/.codex/worktrees/d91c/xui`；Linux 用户 `root`，自己的 `HOME=/root`、
  `CODEX_HOME=/root/.codex`、配置与 GitHub 认证可用，完全访问/root 级能力可用；worktree 已从 clean
  detached setup head `73de243de2c651cbb791c1e94a227134dc9bac3e` attach 到既有唯一 branch
  `pm08/n08-f03-extract-bundle-786`。
- Fresh implementation baseline：`origin/main@91b52992d9da09790afeeda124f9488912b75854`；Worker 产品
  fixed head 为 `8016156d9fc3bcde67236fd81a398a5085b09a24`，远端唯一 branch 与 PR #787 包含该 head。
  Function Issue [#786](https://github.com/wcyws/xui/issues/786)、产品 PR
  [#787](https://github.com/wcyws/xui/pull/787)（OPEN/Ready/CLEAN）与 PM tracking
  [#41](https://github.com/wcyws/xui/issues/41)（OPEN）均已 fresh 核验。
- Implementation lifecycle：PM fixed-head review 已接受 `8016156`；Standards `0 hard / 1 low-risk judgement
  call`，Spec 产品行为 PASS。唯一 current 动态陈述 finding 已在同一 PR 最小返修。PM 独立 focused ×100、
  race、package/global vet、gofmt/diff-check 通过；全仓只复现 baseline 相同的 root permission-probe failure。
  Zcode 未启用，同一时间只存在本 Worker chain。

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

- Bundle apply foundation：N08-F01 `InspectBundle(path)`、N08-F02 `ValidateBundleTarget(manifest)` 和
  N08-F04 `ApplyPolicyDocument(policy)` 已交付；N08-F03 当前已在 `internal/node/deploy` 完成实现与
  测试 slice，精确 RED/GREEN/验证/lifecycle 证据只从本 Worker current 恢复。
- 下一步：PM 复核本次 docs-only correction head 后合并 PR #787，并完成 Issue/Worker/branch/worktree
  回收和领域 current/tracking 收口。当前已记录的 full-test 基线失败是 root 下
  `internal/node/ipc/common` 的 permission probe，不扩大到 N08-F03。
- global PM route、active catalog 和 PM08 archive index 无需修改：ownership、Function ID、call edge 和既有
  历史索引均正确；本 README 是唯一领域 current。
