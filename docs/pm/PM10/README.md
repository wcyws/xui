# PM10 — Traffic, Quota & Node Autonomy

- 建议波次：Wave 3
- 范围规模：45 个 Function ID / 131 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 Controller traffic policy/view、Node counters、流量采集、配额/到期判定和本地 enforcement。

## 边界

**负责：**
- `internal/contracts/trafficpolicy`（`TrafficPolicyDocument` / `NodeUsageMode` 唯一落盘负责人）
- `internal/controller/traffic`
- `internal/controller/httpapi/traffic`
- `internal/controller/store/traffic`
- `migrations/controller/traffic`
- `internal/node/traffic`
- `internal/node/quota`
- `internal/node/ipc/traffic`
- `internal/node/state/counters`
- `internal/node/state/enforcement`
- `internal/node/state/trafficpolicy`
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
- 向 PM07 交付 typed `TrafficPolicyDocument`；生产文档必须显式携带有效三值 `NodeUsageMode`。PM07 只在 Bundle 中 opaque 透传，PM08 解码/验证后调用 PM10-owned node-local store，Apply 不得清零既有 usage。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Counter/Enforcement State** — N03-F10, N03-F11, N03-F12, N03-F13, N03-F14, N03-F15, N03-F16, N03-F17
2. **Node-local TrafficPolicy state** — N03-F23, N03-F24
3. **Xray 流量采集** — N05-F01, N05-F02, N05-F03, N05-F04, N05-F05, N05-F06, N05-F07, N05-F08
4. **配额/到期判定与本地执行** — N06-F01, N06-F02, N06-F03, N06-F04, N06-F05, N06-F06, N06-F07, N06-F08, N06-F09, N06-F10, N06-F11
5. **Controller Traffic Policy/View** — C23-F01, C23-F02, C23-F03, C23-F04, C23-F05, C23-F06, C23-F07, C23-F08, C23-F09, C23-F10
6. **Traffic adapters** — N02-F12, C02-F32, C02-F37, C02-F38, C02-F39, C02-F40

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 5 | C02-F32, C02-F37, C02-F38, C02-F39, C02-F40 |
| C23 | 10 | C23-F01, C23-F02, C23-F03, C23-F04, C23-F05, C23-F06, C23-F07, C23-F08, C23-F09, C23-F10 |
| N02 | 1 | N02-F12 |
| N03 | 10 | N03-F10, N03-F11, N03-F12, N03-F13, N03-F14, N03-F15, N03-F16, N03-F17, N03-F23, N03-F24 |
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

**主要调用方：** PM01(4), PM07(1), PM08(1), PM09(1)

**主要被调用方：** PM00(10), PM08(5), PM09(3), PM03(3), PM04(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- Counter Repository、stat name 解析和 delta 计算可以先独立实现。
- PM10 owns `internal/contracts/trafficpolicy` and the singleton current-policy lifecycle in `state.db`. `N03-F23` atomically replaces the validated typed document; `N03-F24` exposes only `CurrentNodeUsageMode(ctx)` to collectors.
- `N03-F23` and `N03-F24` stay in one deep module but remain two Function IDs: the active catalog tracks each independently callable repository method, and the two methods have different callers, inputs/outputs, side effects, and failure contracts. This is not a split of schema, store, or ownership.
- `N08-F04` decodes and validates the PM10 contract, then calls `N03-F23`; it must not bypass the business store through PM01 `N03-F03`. `N05-F01` calls `N03-F24` first and stops on missing/invalid policy without fallback or counter writes.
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

- 状态：N03-F10 与 N03-F12/N05-F04 raw+boot 原子 correction 均已合入；当前没有 Active Worker 或产品 branch。N05-F01 继续等待 node-local TrafficPolicy store/provider、稳定 user→client adapter/report contract 等 prerequisite 实现。
- PM tracking：[#715](https://github.com/wcyws/xui/issues/715)
- 最近产品任务：Issue [#759](https://github.com/wcyws/xui/issues/759) CLOSED；唯一产品 PR [#760](https://github.com/wcyws/xui/pull/760) MERGED 为 `main@a8c4f6a919fcb076e004aa09cd22e38171294ee0`；产品 branch 已由 merge lifecycle 回收。
- Active Worker：无；#759 的正式 Worker、branch/worktree lifecycle 已由 PM10 收口。
- 当前 baseline：Reviewer fresh 核验 `origin/main@a8c4f6a919fcb076e004aa09cd22e38171294ee0`；后续 PM 启动前仍须重新查询。
- 已完成能力：N05-F02 parser、N05-F03 delta provider、N03-F12 SQLite atomic delta repository、N05-F04
  thin service 与 N05-F05 MAX/SUM/outbound 三模式 pure leaf 已交付
- 阻塞/待协作：N05-F01 产品行为 blocker 已解除；N03-F12/N05-F04 原子 raw+boot 写回已完成。实现前仍需交付
  N03-F23/N03-F24 node-local policy store/provider 与稳定 user→client adapter/report contract；
  PM08 N04-F10 production provider 已通过 Issue #753 / PR #754 完成，PM10 后续消费
  `(*xray.RuntimeStatusProvider).GetXrayBootID(ctx) (string, error)`，无需自行提供 PID/starttime
- 当前 TrafficPolicy 合同：`internal/contracts/trafficpolicy` 由 PM10 唯一落盘；`TrafficPolicyDocument` 的 `node_usage_mode` 在生产文档中必填且只能是 `max_in_out`、`sum_in_out`、`outbound_only`。N08-F04 decode/validate 后调用 N03-F23；N05-F01 首先调用 N03-F24；缺失/非法直接失败，无 runtime fallback。
- Reference：未使用外部 Reference；current product/call catalog 与现有 Node state core 足够
- 下游交接：N03-F10 已提供 persisted baseline read；N03-F12/N05-F04 已把 delta 与新 raw/boot baseline 原子写回。N03-F23/N03-F24 仅完成 active catalog 分配，尚未实现。
- 遗留：N05-F01 prerequisites 按上述顺序逐项交付；旧 source ownership 只作历史线索，不覆盖 active catalog。
- 生命周期：当前无 PM10 产品 branch、Worker 或 Worker worktree 待回收；Reviewer 文档 Issue/PR 属于本次跨 PM catalog 集成，不是 PM10 普通产品生命周期。
- 当前边界：不得把下一任务扩张为 scheduler、quota enforcement 或 Controller/UI；不读取或管理 Zcode。
