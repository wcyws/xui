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

- 状态：C13-F11 `BuildBlackholeOutboundIR(outbound)` lifecycle 已完成。Function Issue #920 CLOSED；唯一产品
  PR #921 以 merge commit `f88bcb5350213ada92b87147ff850e88e3568122` 合入 `main`；PM tracking #22
  保持 OPEN。baseline 为
  Supervisor #919 merge `c97876e94a62d95a9f0428665c42b965716b5e56`，已包含 C13-F05 product #916
  `5c9db6f247663cd3fbdf3d6d8f2d89055f47efe5` 与 durable #917
  `3fa2e3a3b885a584237e0711b8e5266449b51035`。
- 当前任务：无；本 PM 不自行启动下一 Function。
- Active Worker：无。唯一正式 Worker Session `01a0522b-1042-7850-b8af-61d283bee53a`
  （`gpt-5.6-luna` / reasoning `max`）已归档；assigned worktree
  `/home/capi/.codex/worktrees/2035/xui`、本地/远端 product branch
  `pm05/c13-f11-build-blackhole-outbound-ir` 已 clean 回收。Worker task
  [`workers/c13-f11-build-blackhole-outbound-ir-920.md`](workers/c13-f11-build-blackhole-outbound-ir-920.md)
  保留完整启动、实现、Reference、验证、验收与清理证据。
- 合同边界：pinned Xray-core v26.7.28 的 Blackhole response 只支持 `none` 与 `http`；非法 response 和
  protocol mismatch 返回零值输出与稳定 typed error。不得改变既有 Freedom 行为或复制最终 Xray renderer。
- 组合边界：调用 C13-F12 时使用 `ProtocolBlackhole`、`transport.Config{}`、
  `security.SecurityConfig{Kind: security.KindNone}`、`advanced.FinalMaskConfig{}`；不修改 validator 或复制
  PM06 nested validation。
- 允许路径：产品仅 `internal/xraymodel/outbound/**`；Worker 文档仅 `docs/pm/PM05/workers/**`。PM 维护本
  README、#22、PM-owned archive/index 与 GitHub lifecycle。`internal/xraymodel/ir/**`、`transport/**`、
  `security/**`、`advanced/**`、`compiler/**` 只读；确需越界先报 Supervisor。
- 最小验证：none/http 映射、非法 response、协议不匹配、身份字段保留、确定性、输入不变；执行 outbound/full
  xraymodel tests、xraymodel vet、gofmt 与 diff check。
- Reference：固定 Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`；启动前实际核对
  `infra/conf/blackhole.go`、`proxy/blackhole/config.proto`、`infra/conf/blackhole_test.go`。采用 `none`/`http`
  typed response 与 absent-response evidence；当前产品合同只接受显式 `none`/`http`，拒绝未知 response、
  renderer Raw passthrough 与无关完整 Xray 校验。
- Ready/验收：Worker Ready head `d987d2bed8f58551210d111609915833fb2f7fa3`，实现 commit
  `c3af218c5672082d3fdab9e514e1fae6c9f23486`。PM fixed-head 已核对 allowlist、typed none/http、neutral
  identity、真实 C13-F12 调用、非法/空 response、protocol mismatch、错误零值、确定性与输入不变；现场通过
  outbound/full xraymodel tests、xraymodel vet、gofmt 与 full-branch diff check。技术债/blocker none。
- 已交付 provider：`ResolvedOutbound` 与 `OutboundIR` 新增 PM05-owned typed Blackhole arm；
  `BuildBlackholeOutboundIR` 显式映射 `none`/`http`，保留 ID/tag/protocol/send-through/dependency，真实调用
  C13-F12，错误返回零值。direct consumer C11-F04 尚未启动。
- 前序 C13-F05 current 已迁至
  [`2026-08-30_PM05_PRE_C13_F11.md`](../../archive/2026-08-30_PM05_PRE_C13_F11.md) 并同步 archive 索引。
- 不处理：C13-F06–F10、C11-F04、C16-F06、C15-F03、C17-F01/F02/F03、C23-F09、N05-F01；不预派
  后续链，不自行裁决 C13-F06 relay 标识或 C15-F03 冲突。
- merged-main `f88bcb5350213ada92b87147ff850e88e3568122` 已再次通过 outbound/full xraymodel tests、xraymodel vet、
  gofmt 与 diff check。PM docs-only closeout 由本 lifecycle 的 closeout PR 持久化；技术债/blocker none。
- 下一步：向 Supervisor 返回短证据包；不自行归档 PM，不启动下一 Function。
