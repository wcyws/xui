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

- 状态：`N05-F04 ApplyCounterDelta(scope, delta)` 已由 PM fixed-head 验收并通过唯一产品 PR [#747](https://github.com/wcyws/xui/pull/747) 合入 `main@b647199092504ec06691835f81097ae32960bbdd`
- PM tracking：[#715](https://github.com/wcyws/xui/issues/715)
- 当前任务：无；最近交付为 `N05-F04`，Function Issue [#746](https://github.com/wcyws/xui/issues/746) 已关闭，产品 PR [#747](https://github.com/wcyws/xui/pull/747) 已合并
- Active Worker：无；正式 Worker Session `01a03276-ad6b-71c1-ad2c-1c935e53971a` 已归档，clean allocated worktree `/root/.codex/worktrees/3ab2/xui` 已回收
- 稳定实现锚点：code commit `b5a958d9ad0e970ad97266a9f1c0a2e72989aeb2`；accepted PR head `8f438e8e30062f6a0c5b44d4c6b8778cf8497bbc`；product merge `b647199092504ec06691835f81097ae32960bbdd`
- 已完成能力：N05-F02 parser、N05-F03 delta provider、N05-F05 node usage provider 与 N03-F12 SQLite atomic counter delta repository；N05-F04 已完成对 N03-F12 的薄 service 组合，这些 providers 尚未由 N05-F01 orchestrator 组合
- 阻塞/待协作：N05-F04 已解除 N05-F01 的最后一个 provider 依赖；本轮按用户要求不启动 N05-F01 或其他 Function，向 Supervisor 交接后由新一轮 fresh 路由决定
- 当前合同：exact `(scope_type, scope_id)` SQLite 唯一行；directional delta 通过单条 upsert/returning 原子累加 lifetime totals 与 cycle usage，返回已提交 `TrafficCounter`；不修改 raw baseline/boot identity
- 实现：既有 code commit `2678909` 提供 concrete `CounterRepo`、`TrafficScope`、`TrafficDelta` 与 `TrafficCounter`；本 Worker commit `b5a958d9` 在 `internal/node/traffic/counter_service.go` 增加 `CounterService` 与 `ApplyCounterDelta`，直接复用 N03-F12，不修改 provider、migration 或 PM01 core runner/registry
- 验收：最终产品 head `8f438e8e30062f6a0c5b44d4c6b8778cf8497bbc` 的 Standards 0 hard/0 smell、Spec 0；首轮三项 current 文档 findings 已在同一 branch 修复，GitHub merge 前 exact head、mergeability、CLEAN 与无 checks 状态 fresh 核验通过
- 验证：focused `go test -count=1 ./internal/node/traffic ./internal/node/state/counters ./migrations/node/traffic`、对应 `go vet` 和 gofmt 均通过；真实 traffic-to-SQLite 集成测试覆盖 exact scope/delta、total/cycle committed persistence 与 provider error cause；全仓只复现既有 `internal/node/ipc/common` root permission-probe failure
- Reference：未使用外部 Reference；current product/call catalog 与现有 Node state core 足够
- 下游交接：N05-F04 提供 `traffic.NewCounterService(repo)` 与 `service.ApplyCounterDelta(scope, delta)`；调用方传入 exact `counters.TrafficScope`/`TrafficDelta`，直接获得已提交 `TrafficCounter`；本任务不实现 N05-F01 caller
- 遗留：旧 source catalog `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md:10494-10502` 仍写 PM00/WP-PM00-017，current route/active catalog 已归 PM10；仅历史 ownership 文字，不影响接口或实现，不在本分支修改
- 生命周期：产品远端 branch 已由 GitHub merge 自动删除，本地产品 branch 已回收；正式 Worker 已归档且 clean worktree 已回收；docs-only closeout 合并后回收其 branch；未修改共享 `/work/xui`
- 当前边界：N05-F04 已完成，但不实现或宣称 N05-F01、scheduler、quota、enforcement、Controller、Agent wiring 或 shared migration composition；不读取或管理 Zcode
