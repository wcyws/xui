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

- 状态：C13-F09 `BuildSocksOutboundIR(outbound)` lifecycle 已完成。Function Issue #942 CLOSED；唯一产品 PR
  #943 以 merge commit `38a912cb1f69cc94f3d0ec30031c1bd15e90fb15` 合入 `main`；PM tracking #22
  保持 OPEN。upstream baseline 为 `0bae4d06d393271f1f6cead3600eb7b97b79a2e0`。
- 当前任务：无；本 PM 不自行启动下一 Function。已交付 typed neutral SOCKS client arm，映射单一 server
  endpoint 的 address、port、可选 username/password 认证与 user level。依据 pinned Xray-core
  `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/socks.go` 与
  `proxy/socks/config.proto`；validator-first，保持 neutral identity、确定性与输入不变，错误返回 zero output
  typed error；不扩展 client-side UDP/runtime 行为。
- Active Worker：无。唯一正式 Worker Session `01a0529d-4bc0-77f3-9615-ab50241a9107`
  （`gpt-5.6-luna` / reasoning `max`）已归档；assigned worktree
  `/home/capi/.codex/worktrees/e77e/xui`、本地/远端 branch `pm05/c13-f09-build-socks-outbound-ir` 已 clean
  回收。task [`workers/c13-f09-build-socks-outbound-ir-942.md`](workers/c13-f09-build-socks-outbound-ir-942.md)。
- 调用边：direct callee 为 C13-F12 `ValidateOutboundCombination`；future direct caller 为 C11-F04，本轮不启动。
- 允许路径：产品仅 `internal/xraymodel/outbound/**`；Worker 文档仅本 task。PM 维护本 README、#22、
  archive/index 与 GitHub lifecycle。
- 最小验证：完整 endpoint/auth/level 映射、无认证、协议不匹配、validator failure、字段错误、caller-shaped
  seam、确定性/输入不变；focused outbound/full xraymodel tests、xraymodel vet、gofmt 与 allowlist diff。
- Ready/验收：产品实现 commit `401d84af027a0b1c9715646d6a90476b3b52fd67`，Worker Ready/PM accepted head
  `946c87e8e47890f89cd8dac7d2240d64b552688b`。PM fixed-head 已核对单 endpoint typed surface、真实 C13-F12
  调用、auth pairing、neutral identity、zero-output no-leak error、确定性/输入不变与 exported caller seam；
  现场通过 outbound/full xraymodel tests、xraymodel vet、gofmt 和完整 branch diff/allowlist。
- 排除：client-side UDP/runtime、C13-F10/C13-F06/C11-F04、renderer/compiler、relay 裁决与 C13-F08
  Interface/Workers 返工；不删除 fallback、备用、降级或兼容业务逻辑。
- 仍消费的 provider：C13-F12 outbound validator，以及 C13-F05/F11/F07/F08 的 typed builder/error/caller-seam
  形态。C13-F08 lifecycle 已迁至
  [`2026-08-30_PM05_PRE_C13_F09.md`](../../archive/2026-08-30_PM05_PRE_C13_F09.md) 并同步 archive 索引。
- provider/consumer：本任务完成后 C11-F04 可消费 typed SOCKS arm，但仍等待 C13-F06/F10；本轮不启动 caller。
- merged-main `38a912cb1f69cc94f3d0ec30031c1bd15e90fb15` 已复验通过 outbound/full xraymodel tests、xraymodel vet、
  gofmt 与 diff check；无 fallback、备用、降级或兼容业务逻辑被删除，技术债/blocker none。
