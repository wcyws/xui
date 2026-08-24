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

### Latest completed task

- Function：N08-F04 `ApplyPolicyDocument(policy)`；Function Issue
  [#778](https://github.com/wcyws/xui/issues/778) 已关闭，唯一产品 PR
  [#779](https://github.com/wcyws/xui/pull/779) 已以 merge commit
  `106b315aec1abda09ea28c20306b3b8f21bb692d` 合入 `main`；PM tracking
  [#41](https://github.com/wcyws/xui/issues/41) 保持 OPEN。
- 2026-08-24 fresh baseline：本 PM Session/task
  `01a03382-c3a4-7b80-8d94-f8c501b8ed9a` 为 active，分配 cwd/worktree
  `/root/.codex/worktrees/bae4/xui`，Linux 用户 `root`，自己的 `HOME=/root`、
  `CODEX_HOME=/root/.codex`、配置与认证可用，完全访问/root 级能力可用；intake baseline 为
  `origin/main@ba8ffa1299804f8c5e439bd3795852e28aa8c441`。
- Active Worker：无。唯一正式 Worker Session/task `01a0338b-221e-74c0-8060-6387c9c5262d`
  （`gpt-5.6-luna` / reasoning `max`）在 assigned worktree `/root/.codex/worktrees/1d5d/xui` 完成产品 commit
  `9682c10e8f92e3fb840878fabb5a95800b6f6c24` 后，因账户 usage-limit `systemError` 无法 push/Ready handoff；
  同一 Session 恢复再次得到相同 systemError。PM08 未创建第二 Worker，已保全 clean branch/worktree，并从
  exact commit 完成 fixed-head review 与验证。Worker task 已归档；clean assigned worktree 已回收；远端和
  本地实现 branch `pm08/n08-f04-apply-policy-778` 均已删除。Worker current 为
  [`workers/n08-f04-apply-policy-document.md`](workers/n08-f04-apply-policy-document.md)。
- 当前 blocker：无产品 blocker。旧 source catalog 的 `N08-F04 → N03-F03` 属于过时线索；active catalog
  已明确为 `N08-F04 → N03-F23`，不得恢复通用 transaction 路径。

### N08-F04 frozen boundary

- Provider：PM07 `(*bundle.Bundle).TrafficPolicy() json.RawMessage`；它只返回 opaque policy JSON，不解释字段。
- PM08 consumer/apply：在 `internal/node/deploy/**` 严格解码 PM10-owned
  `trafficpolicy.TrafficPolicyDocument`，调用其 `Validate()`，然后只调用一次 PM10 N03-F23
  `ReplaceCurrentTrafficPolicy(ctx, policy)`。
- Production `node_usage_mode` 必须显式存在且只接受 `max_in_out`、`sum_in_out`、`outbound_only`；缺失、
  未知值、未知 JSON 字段或额外 JSON value 直接失败，无 fallback。
- decode、validate、store 任一失败立即停止；store 失败由 N03-F23 的单条 SQLite UPSERT 保持旧 policy，
  PM08 不触碰 usage/counter。成功只替换 singleton current policy。
- 不直接调用 PM01 N03-F03，不清零 usage/counter；不实现 N02-F09、N08-F03/F05..F08、Slot、Controller
  policy、N05-F01、scheduler、quota/enforcement、UI 或商业计费。

### Current provider/consumer evidence

- PM10 contract：`internal/contracts/trafficpolicy` 唯一定义 typed document、三值和 strict JSON decode；
  PM08 只读消费。
- PM10 store：`internal/node/state/trafficpolicy.Repository.ReplaceCurrentTrafficPolicy` 绑定 caller-owned 已迁移
  `state.db`，校验 typed document 后用单条 UPSERT 原子替换 `singleton_id=1`；PM08 只读消费该接口。
- Active catalog：N02-F09 是未来直接 caller；N08-F04 唯一直接 callee 是 N03-F23。N02-F09 尚未实现，
  不属于本 Function。

### Completed current capabilities

- Bundle apply foundation：N08-F01 `InspectBundle(path)` 与 N08-F02 `ValidateBundleTarget(manifest)` 已交付；
  详细合同、测试和生命周期证据见对应 Worker current。
- Xray runtime foundation：N04-F01/F03/F04/F05/F06/F10/F11 已交付；N04-F10 production provider correction
  已通过 PR #754 合入，Function Issue #753 已关闭。下游 N05-F01 仍由 PM10 负责。
- 已完成任务、PR/Issue、accepted head、验证和回收证据统一从
  [`archive/README.md`](archive/README.md) 路由到对应 Worker current，避免在本 current 重复展开流水账。

### Dependencies, next step, and recovery

- 依赖已满足：PM07 opaque Bundle accessor、PM10 typed contract、PM10 N03-F23 singleton store 均在
  `main`；未发现跨 ownership 修改需求。
- docs-only intake checkpoint 已通过 PR #777 合入 `main`（merge
  `32247dccf7f6efb3c18d12a69199a21f70d995ba`）。PM fixed-head review 已接受 `9682c10`：Standards
  `0 hard / 2 low-risk judgement calls`，Spec `PASS / 0 findings`；focused/race/dependency/global vet 通过，
  全仓仅有 baseline 可复现的 N02-F01 root permission-probe failure。产品 PR #779 已合并，Issue #778、
  Worker task、branch 与 worktree 已回收；无 workaround、functional technical debt 或遗留 blocker。
- 下一步：N08-F04 lifecycle 已闭环，不自动启动下一 Function；等待 Supervisor 后续领域指派。
- 领域恢复入口：本 README 保存 current；[`archive/README.md`](archive/README.md) 保存已完成任务索引；
  `workers/` 保存函数级合同与证据。global PM route 与 active catalog 当前无须修改。
