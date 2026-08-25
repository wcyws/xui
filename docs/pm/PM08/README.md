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

- 正式 PM08 Session/task：`01a039a4-6490-7f30-b28e-e0d7bd573959`（`gpt-5.6-sol` / reasoning
  `medium`），由正式 Supervisor `01a03979-0942-7da0-ab96-f4d829d41489` 指派 N08-F03
  `ExtractBundle(path, staging) -> ExtractReport` 完整 lifecycle。
- 分配 cwd/worktree：`/root/.codex/worktrees/480f/xui`；Linux 用户 `root`，自己的 `HOME=/root`、
  `CODEX_HOME=/root/.codex`、配置与 GitHub 认证可用，完全访问/root 级能力可用。
- Fresh baseline：detached `origin/main@e3ea9d84fae449a37c4b5c694f759c48aca3af02`，worktree clean；
  PM tracking [#41](https://github.com/wcyws/xui/issues/41) OPEN。
- Active Worker：无。N08-F03 尚未创建 Function Issue、实现 branch、产品 PR 或正式 Worker，避免在合同
  blocker 未裁决时制造重复对象或让 Worker 自创产品行为。

### N08-F03 contract blocker

- Active catalog 只冻结签名、直接 caller 和一句失败语义：`ExtractBundle(path, staging) -> ExtractReport`，
  N02-F09 直接调用，失败清理 staging；N02-F09 本身尚未实现，不属于本 Function。
- PM07 `internal/contracts/bundle` 的真实 v1 wire 是单个 JSON container：顶层 `manifest` + `components`，
  component payload 是 opaque `json.RawMessage`。PM07 历史 contract 明确未定义 SFTP/tar/zip 等传输封装；
  N08-F01 review 也明确记录 staging/container 语义未冻结。之后的 PM07 core-neutral correction、active
  catalog、产品代码和 GitHub 均未新增 staging contract。
- 当前缺少会直接改变产品行为的四项合同：`ExtractReport` 的字段；component `Name`/`Kind` 到 staging
  文件名和目录的映射；`staging` 必须不存在后创建、复用空目录还是替换已有目录；失败时“只清理本次
  staging”如何区分调用前既有有效内容，以及成功后谁拥有/回收该目录。
- 因此 PM08 不能自行决定写 `core-config`、`core-config.json` 或其他布局，也不能先清空/覆盖 caller 提供的
  目录。继续实现将补造 PM07 Bundle/staging 产品合同并可能污染既有有效状态，违反 ownership 和最小边界。

### Current capabilities and recovery

- Bundle apply foundation：N08-F01 `InspectBundle(path)`、N08-F02 `ValidateBundleTarget(manifest)` 和
  N08-F04 `ApplyPolicyDocument(policy)` 已交付；精确 Function/PR/验证/lifecycle 只从
  [`archive/README.md`](archive/README.md) 路由到对应 Worker current。
- N08-F03 的 product/Worker lifecycle 当前为 BLOCKED，等待 Supervisor 取得产品合同裁决或把已存在的
  canonical 定向交还 PM08。裁决至少必须回答上述四项；合同明确后，本 PM 才搜索重复对象、创建唯一
  Function Issue/branch 与一个 `gpt-5.6-luna` / reasoning `max` 正式 Worker，并完成 review/merge/回收。
- global PM route、active catalog 和 PM08 archive index 无需修改：ownership、Function ID、call edge 和既有
  历史索引均正确；本 README 是唯一领域 current。
