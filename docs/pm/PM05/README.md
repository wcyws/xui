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

- 状态：`C13-F12 ValidateOutboundCombination(outbound)` lifecycle 已完成。Function Issue #910 CLOSED；
  唯一产品 PR #911 以 merge commit `b55f98c78c444ceaa5bb6bdd4cf3936efc2443f3` 合入 `main`；PM tracking
  #22 保持 OPEN。
  baseline 为 Supervisor dispatch #909 merge `f0f731fe41f7bbd5d453d4964d9979dee29d05dd`，其中已包含
  C16-F05 product `f31001d614cee9022ff6615716d376cd50bfb32c` 与 durable closeout
  `4768ff0ee873475bdef39846ac256e99bcee517c`。
- 当前任务：无；本 PM 不自行启动下一 Function。
- Active Worker：无。唯一正式 Worker Session `01a051f3-0f9c-7f82-aa38-0f26ba09d41b`
  （`gpt-5.6-luna` / reasoning `max`）已归档；assigned worktree `/home/capi/.codex/worktrees/a097/xui`、
  本地/远端产品 branch `pm05/c13-f12-validate-outbound-combination` 已 clean 回收。Worker task
  [`workers/c13-f12-validate-outbound-combination-910.md`](workers/c13-f12-validate-outbound-combination-910.md)
  保留完整 preflight、实现、Reference、验证、返修与验收证据。启动时 Worker 的一次全局 worktree 枚举已
  由 PM 立即纠正，未再扩张。旧 C12-F10 完整近期快照已迁至
  [`2026-08-30_PM05_PRE_C13_F12.md`](../../archive/2026-08-30_PM05_PRE_C13_F12.md)。
- 冻结组合边界：VLESS 接受 RAW/XHTTP/WebSocket/gRPC 与 None/TLS/REALITY，REALITY 不接受 WebSocket；
  Hysteria2 仅接受 Hysteria transport + TLS。Freedom、WireGuard/WARP、SOCKS5、HTTP 与 Blackhole 的当前
  builder 合同不携带 stream/security/FinalMask，组合 validator 拒绝这些额外配置。FinalMask 只在 VLESS 与
  Hysteria2 组合层允许；嵌套内容仍由 PM06-owned validator 负责，本 Function 不复制或调用其规则。
- 失败语义：unsupported protocol/transport/security、transport-security 冲突或不允许的 FinalMask 返回稳定
  machine code、`error` severity 与 UI field path；不纠正、不替换、不修改输入。findings 顺序确定。
- 允许路径：产品仅 `internal/xraymodel/outbound/**`；Worker 文档仅 `docs/pm/PM05/workers/**`。PM 维护本
  README、#22、PM-owned archive/index 与 GitHub lifecycle。`internal/xraymodel/transport/**`、
  `security/**`、`advanced/**`、`ir/**` 只读；如确需修改先上报 Supervisor。
- 最小验证：合法/非法 P0 outbound 组合、稳定 UI field path、确定性、输入不变；执行 outbound/full
  xraymodel tests、xraymodel vet、gofmt 与 diff check。
- Ready/验收：Worker implementation commit `bae253801b87a5004f417d0386a2b192274b9d15`，repaired Ready head
  `dabf8e579c646cdd60f04c000984c7373b473cb5`。PM fixed-head 已核对 allowlist、typed aggregate、完整 frozen
  矩阵、无 direct callee、stable paths/codes、确定性与输入不变，并现场通过两组 tests、xraymodel vet、gofmt
  与 diff check；final PR head `286c26d7d4e2207193d421a18916f4651ac7078d` 与 merged-main
  `b55f98c78c444ceaa5bb6bdd4cf3936efc2443f3` 复验通过。
- Reference：固定 Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`；实际核对
  `infra/conf/xray.go`、`infra/conf/transport_internet.go`、`infra/conf/hysteria.go`。采用 outbound
  `streamSettings` typed 组合、REALITY transport 限制与 Hysteria v2；拒绝超出 current P0 builder 合同的
  其他协议/通用 stream 扩张及 PM06 nested validation 复制。
- 不处理：C13-F05–F11、C11-F04、C16-F06、C15-F03、C17-F01/F02/F03、C23-F09、N05-F01；不预派
  后续链，不裁决 allowInsecure/removed-feature 冲突。
- 已交付 provider：C13-F05/F06/F07/F08/F09/F10/F11 可构造 `outbound.Config` 并调用
  `ValidateOutboundCombination`；这些 caller 尚未实现。C13-F12 只解除七个 builder 的 validator 前置，
  不直接解除 C11-F04。
- 下一步：仅向 Supervisor 返回短证据包；不自行启动下一 Function。
