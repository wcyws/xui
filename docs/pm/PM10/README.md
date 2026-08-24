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

- 状态：N05-F05 已由 PM fixed-head 验收并通过产品 PR #729 交付（pure provider；不代表 traffic 主链完成；PR 动态状态 fresh 查询）
- PM tracking：[#715](https://github.com/wcyws/xui/issues/715)
- 当前任务：无；最近交付为 `N05-F05 ComputeNodeUsage(mode, deltas)`（已关闭 Function Issue [#727](https://github.com/wcyws/xui/issues/727)）
- Active Worker：无；正式 Worker Session `01a031f5-ff0d-7b72-85a1-78185975a579` 已归档，唯一产品 branch 与 clean Worker worktree 均已回收
- 稳定实现锚点：commit `e8f502f178add1b0bcfb3241dd8a197e91cb6bd5`；唯一产品 PR [#729](https://github.com/wcyws/xui/pull/729) 已合并为 `main@95764e6e8df9f462d3ffceace18c7ef04326082f`。
- 已完成能力：N05-F02 parser、N05-F03 delta provider 与 N05-F05 node usage provider；N05-F05 只按本地 policy 提供的两值 mode 计算 inbound+outbound 或 outbound-only bytes，未读取 policy、未接入 caller
- 阻塞/待协作：无；N05-F01 仍等待 N04-F06、N05-F04 等其他依赖，不由本 slice 扩大处理
- 验收：fixed code head `b78ad66248bc964fab310a0c9387f2074390c2dc` 的 Standards 0 findings、Spec 0 findings；PM fresh 重跑 `go test -count=1 ./internal/node/traffic`、`go vet ./internal/node/traffic`、gofmt、diff/path check 均通过
- 生命周期：Worker 启动时共享 `/work/xui` 曾短暂占用产品 branch；PM 在 clean 前提下恢复共享 checkout，Worker 随后只在独立 worktree attach branch；合并后 `/work/xui` 已 fast-forward 到 `main@95764e6e8df9f462d3ffceace18c7ef04326082f`，Worker Session、worktree 及本地/远端产品 branch 均收口
- Reference：N05-F05 未使用外部 Reference；current contract 与既有 `int64` delta provider 足够
- 当前边界：只实现 N05-F05 pure usage provider；不实现或宣称 N05-F01、N04-F06、N05-F04、N03-F12、scheduler、quota、counter persistence 或 Agent wiring
