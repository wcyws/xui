# PM05 — Xray Domain & Protocol Model

- 建议波次：Wave 1
- 范围规模：29 个 Function ID / 74 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

定义 Xray Neutral IR、Inbound、Outbound 和协议组合校验；不连接 SSH。

## 边界

**负责：**
- `internal/xraymodel/ir`
- `internal/xraymodel/inbound`
- `internal/xraymodel/outbound`

**不负责：**
- Transport/Security 最终渲染
- SSH/部署
- Web 表单
- Traffic Policy/Binding 的保存、额度生命周期和 Node enforcement

## 输入与交付

**主要输入：**
- PM00 common result/error contracts

**主要交付：**
- 定义 Xray Neutral IR、Inbound、Outbound 和协议组合校验；不连接 SSH。
- `C12-F07` 仅在 Inbound 模型中表达可选 Traffic Policy 引用；引用指向 PM10 独立维护的策略状态，不保存额度、不修改 Draft。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Neutral IR 与图校验** — C11-F01, C11-F02, C11-F03, C11-F04, C11-F05, C11-F06, C11-F07
2. **Inbound 模型** — C12-F01, C12-F02, C12-F03, C12-F04, C12-F05, C12-F06, C12-F07, C12-F08, C12-F09, C12-F10
3. **Outbound 与最小路由模型** — C13-F01, C13-F02, C13-F03, C13-F04, C13-F05, C13-F06, C13-F07, C13-F08, C13-F09, C13-F10, C13-F11, C13-F12

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C11 | 7 | C11-F01, C11-F02, C11-F03, C11-F04, C11-F05, C11-F06, C11-F07 |
| C12 | 10 | C12-F01, C12-F02, C12-F03, C12-F04, C12-F05, C12-F06, C12-F07, C12-F08, C12-F09, C12-F10 |
| C13 | 12 | C13-F01, C13-F02, C13-F03, C13-F04, C13-F05, C13-F06, C13-F07, C13-F08, C13-F09, C13-F10, C13-F11, C13-F12 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 common result/error contracts

**主要调用方：** PM11(3), PM15(2), PM17(2), PM12(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 协议字段和默认值 | `XTLS/Xray-core` | 权威来源 |
| 管理字段覆盖 | `MHSanaei/3x-ui` | 用于查漏；冲突时 Xray-core 优先 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C11-F01` — `NormalizeDraft(draft)`
2. `C11-F02` — `ResolveReferences(draft, clients, profiles)`
3. `C11-F03` — `ValidateGraph(ir)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：`C13-F05 BuildFreedomOutboundIR(outbound)` lifecycle 已完成。Function Issue #915 CLOSED；唯一产品
  PR #916 以 merge commit `5c9db6f247663cd3fbdf3d6d8f2d89055f47efe5` 合入 `main`；PM tracking #22
  保持 OPEN。baseline 为 Supervisor dispatch #914 merge
  `4b8e1373586fc66a5f48f123bf88bb21972c472b`，已包含 C13-F12 product #911
  `b55f98c78c444ceaa5bb6bdd4cf3936efc2443f3` 与 closeout #912
  `13b11c650a341f4e67fe08646240f9d9d96e0ba4`。
- 当前任务：无；本 PM 不自行启动下一 Function。
- Active Worker：无。唯一正式 Worker Session `01a0520e-c2b2-71e0-a4ec-789a6ddc6829`
  （`gpt-5.6-luna` / reasoning `max`）已归档；assigned worktree
  `/home/capi/.codex/worktrees/5e2a/xui`、本地/远端 product branch
  `pm05/c13-f05-build-freedom-outbound-ir` 已 clean 回收。Worker task
  [`workers/c13-f05-build-freedom-outbound-ir-915.md`](workers/c13-f05-build-freedom-outbound-ir-915.md) 保留
  完整启动、冲突裁决、实现、Reference、验证与验收证据。旧 C13-F12 current 已迁至
  [`2026-08-30_PM05_PRE_C13_F05.md`](../../archive/2026-08-30_PM05_PRE_C13_F05.md)。
- 合同边界：最小与完整 Freedom 输入均稳定映射为 PM05-owned `OutboundIR`，保持可序列化、确定性和输入
  不变，并真实调用 `ValidateOutboundCombination`。只支持 pinned Xray-core v26.7.28 的 `noises` 与
  `finalRules`；不恢复 removed singular `noise` 或 legacy `ipsBlocked`。
- 组合边界：调用 C13-F12 时 `ProtocolFreedom`，且 PM06-owned `transport.Config`、
  `security.SecurityConfig`、`advanced.FinalMaskConfig` 保持零值；不复制其类型或 nested validation 规则。
- 允许路径：产品仅 `internal/xraymodel/outbound/**`；Worker 文档仅 `docs/pm/PM05/workers/**`。PM 维护本
  README、#22、PM-owned archive/index 与 GitHub lifecycle。`internal/xraymodel/ir/**`、`transport/**`、
  `security/**`、`advanced/**` 只读；如确需修改先上报 Supervisor。
- 最小验证：最小/完整 Freedom 映射、序列化确定性、输入不变、真实 validator 调用；执行 outbound/full
  xraymodel tests、xraymodel vet、gofmt 与 diff check。
- 已交付 provider：`ResolvedOutbound` 嵌入 `ir.ResolvedOutbound` 并携带 typed `FreedomConfig`；
  `BuildFreedomOutboundIR` 保留 ID/tag/protocol/send-through/dependency，映射完整 Freedom arm，并真实调用
  C13-F12。direct consumer C11-F04 尚未启动。
- Reference：固定 Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`；实际核对
  `infra/conf/freedom.go`、`proxy/freedom/config.proto`、`infra/conf/freedom_test.go`。采用当前字段/wire/test
  证据；拒绝 `targetStrategy`、removed singular `noise`、legacy `ipsBlocked` 与无关 renderer validation。
- 已裁决冲突：Supervisor 选择“零值 security”按未启用/无配置的语义解释，C13-F05 必须显式传
  `security.SecurityConfig{Kind: security.KindNone}`；`transport.Config{}` 与 `advanced.FinalMaskConfig{}`
  保持字面零值。不得修改 C13-F12 validator 或扩大 standalone protocol 行为。Worker 在裁决前未改产品代码，
  现恢复同一 #915/#916 链。
- 不处理：C13-F06–F11、C11-F04、C16-F06、C15-F03、C17-F01/F02/F03、C23-F09、N05-F01；不预派
  后续链，不裁决 C15-F03 冲突。
- Ready/验收：Worker final Ready head `a7a0c342b9640de6e298f0f3c95860d9527a592c`，实现 commit
  `1141a56780a0b6341a57c298aac2a76b1455fe7f`。PM fixed-head 已核对
  allowlist、typed Freedom 完整 surface、neutral JSON、真实 C13-F12 调用、Supervisor security 裁决、零值
  error、确定性与输入不变；现场通过两组 tests、xraymodel vet、gofmt 与 full-branch diff check（并修正一处
  PM-owned archive 尾部空行）。merged-main `5c9db6f247663cd3fbdf3d6d8f2d89055f47efe5` 再次通过全部验证。
  技术债/blocker none。
- 下一步：向 Supervisor 返回短证据包；不自行归档 PM，不启动下一 Function。
