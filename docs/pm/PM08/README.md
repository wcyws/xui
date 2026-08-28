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

### Active task — N08-F04 full `TrafficPolicyDocument` apply correction

- 任务 current：[`workers/n08-f04-apply-policy-document.md`](workers/n08-f04-apply-policy-document.md)；PM tracking
  [#41](https://github.com/wcyws/xui/issues/41)。历史 Function Issue #778 是唯一 N08-F04 Issue，本 correction
  复用并重开它；唯一实现分支为 `pm08/n08-f04-full-policy-correction-778`，产品 PR 尚未创建。
- fresh baseline：`origin/main@3f48f0ef3ecc9148d0cece6aea05b4594e10a5cc`。PM10 full-policy correction
  #820/#821 已合入：`TrafficPolicyDocument` 现在要求显式 `node_usage_mode`、`client_identities`、
  `inbound_identities`、`outbound_identities`，并由 N03-F23 原子保存完整 validated document。
- 当前生产 `ApplyPolicyDocument` 已调用 PM10-owned `UnmarshalJSON`/`Validate` 与 N03-F23 seam；但 PM08 的
  mode-only fixtures 在完整 typed contract 下不能编译，且没有证明三类 identity 原样传递。baseline focused
  `go test -count=1 ./internal/node/deploy` 在 `apply_policy_test.go` 的含 slice struct 直接比较处 build fail。
- correction 只允许修改 `internal/node/deploy/**` 与 PM08 task/current/archive 文档：以完整四字段 fixture 证明
  strict decode/validate；成功对 N03-F23 恰一次调用并原样传递 mode 和三类 identity；missing/unknown/
  duplicate/conflict/corrupt/trailing/invalid 输入失败且 store 零调用；store error 保留 cause；真实 repository
  success/failure 都不清 usage/counters，且失败不改旧 policy。
- Worker：唯一正式 Session `01a04923-f417-7862-8eba-f2c6c0a121bb`（`gpt-5.6-luna` / `max`），root
  saved project/host、完全访问（danger-full-access / approval never）、assigned cwd/worktree
  `/root/.codex/worktrees/dcae/xui`，baseline `origin/main@3f48f0ef3ecc9148d0cece6aea05b4594e10a5cc`。
  创建时因 PM worktree 暂持 branch 而 detached materialize；PM 释放后同一 Session 在 assigned cwd 安全 attach
  唯一 branch，未创建第二 Worker。Worker 已完成 Ready handoff 并 detach clean，待产品 merge 后归档/回收。
- Worker implementation commit `a7ff864d592ecad05ad4119ecaab119695c61f2a`；Worker final reviewed head
  `1c830a26b377252137034412efb2a1127d9c088c`。PM fixed-head review：产品 Standards/Spec 0 findings；一个
  task-current stale final-head finding 已由同一 Worker 修复。PM 独立复跑 focused ×100、race ×20、PM10
  contract/store/deploy 联测、affected vet、`go build ./...`、gofmt/diff/path checks 均 PASS。产品 PR 待创建。
- 不在范围：N02-F09、C23-F09、N05-F01、PM01 state/core v5 assertions、PM09 metrics v5 assertion、PM04
  identity、compiler/applied maps、scheduler、telemetry、quota、其他 Function、跨 PM code/global canonical 与
  Zcode。全仓 PM01/PM09/IPC 失败只登记为范围外事实，不据此扩大修改。

### Current capabilities and recovery

- Slot Repository N03-F06、Slot service N07-F01、Slot list IPC N02-F10，以及 N08-F01/F02/F03 已收口；精确
  Function/PR/验证/lifecycle 从 [`archive/README.md`](archive/README.md) 路由到各 Worker 证据。
- N08-F04 原 mode-only delivery #778/#779 是本 correction 的历史基线，不再表述为完成 full typed apply；其
  exact merge 与旧验收证据保留在领域 archive。本 correction 合入前，PM08 不声称完整 policy apply 可用。
- N08-F03 provider/consumer 保持：PM07 Bundle v1 JSON wire → PM08 decode/extract → future N02-F09 outer apply。
  N02-F09 未实现，不属于本 correction。
- 本 README 是 PM08 唯一领域 current；global PM route 与 active catalog 已 fresh 核验仍准确，无需越权修改。
  下一步严格为：创建唯一产品 PR、合并并关闭 #778、更新 tracking/current，归档 Worker并回收
  branch/worktree；不启动相邻 Function。
