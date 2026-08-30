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

- 状态：C13-F08 `BuildWireGuardOutboundIR(outbound)` lifecycle 已启动。Function Issue #939 OPEN；唯一实现
  branch `pm05/c13-f08-build-wireguard-outbound-ir`；唯一产品 PR 尚未创建；PM tracking #22 保持 OPEN。fresh
  baseline 为 `dbef4b48724181c0f0ac44d2d2c67ee9b11adc41`。
- 当前任务：C13-F08。依据 pinned Xray-core `v26.7.28@5ca6f4b7` 冻结 typed WireGuard/WARP surface：private
  key、addresses、peers（endpoint/public key/pre-shared key）、reserved bytes、interface、MTU、workers。
  validator-first；字段/协议错误返回 zero output typed error；保持 neutral identity、确定性和输入不变。
- Active Worker：正式 Worker Session 待创建；task
  [`workers/c13-f08-build-wireguard-outbound-ir-939.md`](workers/c13-f08-build-wireguard-outbound-ir-939.md)。
- 调用边：direct callee 为 C13-F12 `ValidateOutboundCombination`；future direct caller 为 C11-F04，本轮不启动。
- 允许路径：产品仅 `internal/xraymodel/outbound/**`；Worker 文档仅本 task。PM 维护本 README、#22、
  archive/index 与 GitHub lifecycle。
- 最小验证：完整合法映射、reserved/interface、协议不匹配、validator failure、caller-shaped seam、确定性/
  输入不变；focused outbound/full xraymodel tests、xraymodel vet、gofmt 与 allowlist diff。
- 不处理：WARP 账户向导、renderer/compiler、C11-F04、C13-F06/F09/F10 或 C15-F03；不触碰或裁决 relay 与
  allowInsecure/removed-feature。
- 上一已完成状态：C13-F07 `BuildHysteria2OutboundIR(outbound)` lifecycle 已完成。Function Issue #933 CLOSED；唯一产品
  PR #934 以 merge commit `23f15a3bcda4043fa7881744d93c5e6a1ccf28ba` 合入 `main`；PM tracking #22
  保持 OPEN。baseline 为 Reviewer selection #932 merge `c3af37da5464aa922301dacd2616e9d380661b20`。
- 当前任务：无；本 PM 不自行启动下一 Function。
- Active Worker：无。唯一正式 Worker Session `01a05268-e278-7c90-bd0e-8ae5d4bab43b`
  （`gpt-5.6-luna` / reasoning `max`）已归档；assigned worktree
  `/home/capi/.codex/worktrees/3364/xui`、本地/远端 product branch
  `pm05/c13-f07-build-hysteria2-outbound-ir` 已 clean 回收。Worker task
  [`workers/c13-f07-build-hysteria2-outbound-ir-933.md`](workers/c13-f07-build-hysteria2-outbound-ir-933.md)。
- 合同：复用现有 HY2 inbound builder、Hysteria transport、TLS 与 FinalMask typed seam；pinned Xray-core
  v26.7.28 client surface 固定 `version=2/address/port`。输入/输出按既有 outbound 架构最小收敛，不新增通用
  schema。
- 调用边：validator-first，direct callee 为 C13-F12 `ValidateOutboundCombination`；future direct caller 为
  C11-F04。合法输出保留 neutral identity、transport/TLS/FinalMask；非法组合、协议不匹配、缺失/非法
  endpoint 返回 zero `OutboundIR` 与 typed no-leak error，无 partial/fallback/retry，确定且不修改输入。
- 允许路径：产品仅 `internal/xraymodel/outbound/**`；Worker 文档仅本 task。PM 维护本 README、#22、
  PM-owned archive/index 与 GitHub lifecycle。IR/inbound/transport/security/advanced/compiler 只读。
- 最小验证：合法 HY2、validator failure、协议不匹配、endpoint 边界、typed error、确定性/输入不变、
  caller-shaped seam；outbound/full xraymodel tests、xraymodel vet、gofmt 与 diff check。
- Ready/验收：Worker Ready head `84a711f5db9868f56124f3add0e24c94b195711b`，实现 commit
  `a733fd244bf06b5b674e95cec723fdd307b8fc0d`。PM fixed-head 已核对唯一 allowlist、typed
  `version=2/address/port`、neutral identity、输入 transport/TLS/FinalMask 保留、真实 C13-F12 调用、
  validator-first、protocol/endpoint 错误零值与 no-leak、确定性/输入不变和 exported caller seam；现场通过
  outbound/full xraymodel tests、xraymodel vet、gofmt 与 full-branch diff check。技术债/blocker none。
- 已交付 provider：`ResolvedOutbound` 与 `OutboundIR` 新增 PM05-owned typed Hysteria2 arm；
  `BuildHysteria2OutboundIR` 固定 version 2，稳定映射 address/port，保留 neutral identity、Hysteria
  transport、TLS 与 FinalMask，并真实调用 C13-F12。direct consumer C11-F04 尚未启动。
- 前序 C13-F11 current 已迁至
  [`2026-08-30_PM05_PRE_C13_F07.md`](../../archive/2026-08-30_PM05_PRE_C13_F07.md) 并同步 archive 索引。
- 不处理：C13-F06/F08/F09/F10、C15-F03、C11-F04、C17-F02/F03/F01、C23-F09、N05-F01；不预派后续链，
  不裁决 relay 或 allowInsecure 冲突，不删除业务/fallback/备用/降级/兼容逻辑。
- merged-main `23f15a3bcda4043fa7881744d93c5e6a1ccf28ba` 已再次通过 outbound/full xraymodel tests、xraymodel vet、
  gofmt 与 diff check；技术债/blocker none。
- 下一步：向 Supervisor 返回短证据包；不自行归档 PM，不启动下一 Function。
