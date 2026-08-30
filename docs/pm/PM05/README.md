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

- 状态：`C12-F09 BuildVLESSInboundIR(inbound, clients)` lifecycle 已完成。唯一普通 Function Issue #863
  CLOSED；唯一产品 PR #864 以 merge commit `3db5c63ac1949b0f438281f80d70b354c37389ea` 合入 `main`；
  PM tracking #22 保持 OPEN。启动 baseline 为 `de6dfd7f0eed95b7654ed845f6a7f3a8e637b242`。
- 当前任务：无；本 PM 不自行启动下一 Function。C12-F10、C11-F04、C13、C17-F02、C23-F09、N05-F01
  及其他 Function 均未启动。
- Active Worker：无。唯一正式 Worker Session `01a0508a-6167-7a73-ab91-649a9a2bb776`
  （`gpt-5.6-luna` / reasoning `max`）已归档；任务文件为
  [`workers/c12-f09-build-vless-inbound-ir-863.md`](workers/c12-f09-build-vless-inbound-ir-863.md)，assigned
  worktree `/home/capi/.codex/worktrees/7471/xui` 已 clean 回收，本地/远端产品 branch 已删除。用户 `capi`
 （uid/gid `1002/0`）、HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、GitHub auth/token、
  danger-full-access、approval never 与 sudo root capability 均已验证。
- 冻结输入/输出：输入为 resolved inbound 与 clients；输出 PM05-owned typed `InboundIR`。保留稳定
  inbound ID/tag/listen/port/default outbound/policy 引用及 typed transport/security；clients 确定性映射
  stable client ID、VLESS UUID 与 email；decryption 与 flow 独立表达。不生成、替换或猜测凭据，不写最终
  Xray JSON alias，不修改输入。
- 冻结失败语义：组合错误、非 VLESS、缺失/非法 UUID 或 payload 错误返回 zero output + typed error；错误
  包含稳定 inbound/client ID 和 field path，但不得包含 UUID、payload 或其他凭据。无 partial、fallback 或 retry。
- 允许路径：产品 `internal/xraymodel/inbound/**`；共享输出类型只有确有必要时才可精确修改
  `internal/xraymodel/ir/types.go` 及直接测试；Worker 文档仅 `docs/pm/PM05/workers/**`。PM 维护本 README、
  #22、archive/index 与 PR lifecycle。
- 最小验证：双 client RAW+REALITY、另一合法组合、WS+REALITY 在 C12-F08 停止、非 VLESS、UUID 错误、
  deterministic、input unchanged、error no-leak，以及 caller-shaped 外部使用无 import cycle。
- Ready/验收：唯一产品 PR #864，Worker Ready head
  `66762a5dee11b1bd551b7f98cb405fb30f47812f`。PM fixed-head 已核对 allowlist、调用链、zero-output typed
  error/no-leak、typed transport/security 与 identity/reference 数据流，并现场通过 focused test、race、vet、
  build、gofmt、diff check；final PR head `0276b82dd79e6611538f9ecae08f2ca62a88a56d` 与 merged-main
  `3db5c63ac1949b0f438281f80d70b354c37389ea` 复验通过。
- 已交付依赖：C11-F01/F02/F03/F05 与 C12-F08 仍是有效 provider；C12-F08 旧 lifecycle 已迁至
  [`2026-08-30_PM05_PRE_C12_F09.md`](../../archive/2026-08-30_PM05_PRE_C12_F09.md)。
- 已交付能力：`BuildVLESSInboundIR` 使用 inbound-package `ResolvedInbound` 聚合 neutral resolved inbound 与
  typed transport/security，先调用 C12-F08，映射 typed `InboundIR`/`ClientIR`。失败返回 zero output 与
  `xray.inbound.vless_invalid` typed error；context 只含稳定 ID/path，不泄漏 UUID/payload/凭据。
- 下一步：仅向 Supervisor 返回短证据包；不自行启动下一 Function。
