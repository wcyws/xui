# PM10 — Traffic, Quota & Node Autonomy

- 建议波次：Wave 3
- 范围规模：43 个 Function ID / 127 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 Controller traffic policy/view、Node counters、流量采集、配额/到期判定和本地 enforcement。

## 边界

**负责：**
- `internal/controller/traffic`
- `internal/controller/httpapi/traffic`
- `internal/controller/store/traffic`
- `migrations/controller/traffic`
- `internal/node/traffic`
- `internal/node/quota`
- `internal/node/ipc/traffic`
- `internal/node/state/counters`
- `internal/node/state/enforcement`
- `migrations/node/traffic`

**不负责：**
- Dashboard 页面
- Draft 配置修改
- Controller 在线依赖

## 输入与交付

**主要输入：**
- PM01 node state core
- PM04 client contract
- PM08 Xray runtime control
- PM09 snapshot/event contracts

**主要交付：**
- 实现 Controller traffic policy/view、Node counters、流量采集、配额/到期判定和本地 enforcement。
- 独立保存 Node/Inbound/Client Traffic Policy/Binding；setter 不调用 Draft 服务，`BuildTrafficPolicyBundle` 从独立策略状态生成部署文档。
- 向 PM07 交付 `TrafficPolicyDocument`；PM07 将其作为 Bundle 的可选组成部分，PM08 Apply 后不得清零既有 usage。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Counter/Enforcement State** — N03-F10, N03-F11, N03-F12, N03-F13, N03-F14, N03-F15, N03-F16, N03-F17
2. **Xray 流量采集** — N05-F01, N05-F02, N05-F03, N05-F04, N05-F05, N05-F06, N05-F07, N05-F08
3. **配额/到期判定与本地执行** — N06-F01, N06-F02, N06-F03, N06-F04, N06-F05, N06-F06, N06-F07, N06-F08, N06-F09, N06-F10, N06-F11
4. **Controller Traffic Policy/View** — C23-F01, C23-F02, C23-F03, C23-F04, C23-F05, C23-F06, C23-F07, C23-F08, C23-F09, C23-F10
5. **Traffic adapters** — N02-F12, C02-F32, C02-F37, C02-F38, C02-F39, C02-F40

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 5 | C02-F32, C02-F37, C02-F38, C02-F39, C02-F40 |
| C23 | 10 | C23-F01, C23-F02, C23-F03, C23-F04, C23-F05, C23-F06, C23-F07, C23-F08, C23-F09, C23-F10 |
| N02 | 1 | N02-F12 |
| N03 | 8 | N03-F10, N03-F11, N03-F12, N03-F13, N03-F14, N03-F15, N03-F16, N03-F17 |
| N05 | 8 | N05-F01, N05-F02, N05-F03, N05-F04, N05-F05, N05-F06, N05-F07, N05-F08 |
| N06 | 11 | N06-F01, N06-F02, N06-F03, N06-F04, N06-F05, N06-F06, N06-F07, N06-F08, N06-F09, N06-F10, N06-F11 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM01 node state core
- PM04 client contract
- PM08 Xray runtime control
- PM09 snapshot/event contracts
- PM07 Bundle contract（仅部署文档接入阶段）

**主要调用方：** PM01(4), PM07(1), PM09(1)

**主要被调用方：** PM00(10), PM08(5), PM09(3), PM03(3), PM04(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- Counter Repository、stat name 解析和 delta 计算可以先独立实现。
- 配额/到期执行接 PM08 的运行时控制。
- Controller 聚合视图再接 PM09 的 Snapshot/Event DTO；PM09 未完成不阻塞前两段。
- Controller Traffic Policy/Binding 使用自有 repository/migration；不得通过 PM17 `PatchDraft` 或 PM04 binding setter 间接保存。
- `BuildTrafficPolicyBundle` 读取独立策略状态和 PM04 的只读 Node Client 视图，交给 PM07 deployment；不读取或修改 Draft。
- `C23-F08` 是 Client traffic reset 的唯一副作用执行者；PM04 `C09-F09` 最多构造目标明确的 request DTO，不得直接 reset。
## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Stats 与运行时用户操作 | `XTLS/Xray-core` | 权威统计语义 |
| 流量/到期展示 | `MHSanaei/3x-ui` | 观察产品字段 |
| 中心对象关系 | `remnawave/panel` | 只参考映射；本地 enforcement 自行实现 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `N03-F10` — `CounterRepo.Get(scope)`
2. `N05-F02` — `ParseXrayStatName(name)`
3. `N05-F03` — `ComputeDelta(lastRaw, currentRaw, bootChanged)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：`N05-F05 ComputeNodeUsage(mode, deltas)` 三模式 correction 已启动；用户已裁决每 Node 必须支持
  MAX(in,out)、SUM(in,out)、outbound-only，中心 UI 必填并默认 SUM，节点不得 runtime fallback
- PM tracking：[#715](https://github.com/wcyws/xui/issues/715)
- 当前任务：N05-F05 correction；Function Issue [#752](https://github.com/wcyws/xui/issues/752)；唯一 branch
  `pm10/n05-f05-modes-752`；Worker 已 Ready，唯一产品 PR [#756](https://github.com/wcyws/xui/pull/756)
- Active Worker：正式 Session `01a032ab-7bce-7033-8251-30b865d4bfda`（`gpt-5.6-luna` / `max`）已
  Ready handoff，allocated clean detached worktree `/root/.codex/worktrees/423d/xui`，最终 accepted candidate
  `3f84630e2f2001143792de023da53a561816172f`
- 当前 baseline：`origin/main@9438bca4fe1a1e86beed57c65771662d9e302fce`；上一项稳定实现锚点为
  N05-F04 code `b5a958d9ad0e970ad97266a9f1c0a2e72989aeb2` / product merge
  `b647199092504ec06691835f81097ae32960bbdd`
- 已完成能力：N05-F02 parser、N05-F03 delta provider、N03-F12 SQLite atomic delta repository 与 N05-F04
  thin service 已交付；N05-F05 correction 已实现 MAX/SUM/outbound 三模式，保留旧 SUM alias，待产品 PR 合并
- 阻塞/待协作：N05-F01 产品行为 blocker 已解除，但实现前仍需串行完成 N05-F05 三模式、N03-F10 baseline
  read、N03-F12/N05-F04 原子 raw+boot 写回、本地 policy reader、稳定 user→client adapter/report contract；
  PM08 N04-F10 production provider 已通过 Issue #753 / PR #754 完成，PM10 后续消费
  `(*xray.RuntimeStatusProvider).GetXrayBootID(ctx) (string, error)`，无需自行提供 PID/starttime
- 当前合同：`NodeUsageMode` 显式值为 `max_in_out`、`sum_in_out`、`outbound_only`；未来 policy reader
  负责必填/未知校验与用户可见错误，pure leaf 的 invalid typed direct call fail-fast，不做静默 fallback
- 实现：`internal/node/traffic/node_usage.go` 使用 string-backed typed mode，分别计算 MAX、SUM 与 outbound；
  `NodeUsageModeInboundOutbound` 保留为 SUM compatibility alias；未接入 policy reader 或 N05-F01
- 验收：Worker 最终 review 与 PM fixed-head Spec 均为 0 findings；PM Standards 首轮发现 task boundary 文案
  与 fail-fast 裁决冲突，已在同一 branch 返修，focused Standards re-review 为 0 hard findings
- 验证：`go test -count=1 ./internal/node/traffic`、`go vet ./internal/node/traffic`、gofmt、
  `git diff --check`、允许路径与远端/本地 head 一致性均通过
- Reference：未使用外部 Reference；current product/call catalog 与现有 Node state core 足够
- 下游交接：未来显式 per-Node policy mode + `NodeUsageDeltas{Inbound,Outbound}` →
  `ComputeNodeUsage` → node usage bytes；policy reader 必须在调用前拒绝缺失/未知值
- 遗留：N05-F01 prerequisites 按上述顺序逐项交付；旧 source ownership 只作历史线索，不覆盖 active catalog
- 生命周期：当前唯一产品 branch 为 `pm10/n05-f05-modes-752`；正式 Worker 已 Ready，待 PM 完成产品 PR
  合并后归档 Session 并回收 clean worktree/branch；未修改共享 `/work/xui`
- 当前边界：本 correction 只修 N05-F05 pure provider，不实现或宣称 N05-F01、policy reader、scheduler、
  quota、enforcement、Controller、Agent wiring 或 shared migration composition；不读取或管理 Zcode
