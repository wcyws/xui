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

- 状态：`C12-F08 ValidateInboundCombination(inbound)` lifecycle 已完成；普通产品 PR #861 以 merge commit
  `d3e16098916582b0d68bc98cb5c48c9963d6ca36` 合入 `main`，Function Issue #860 CLOSED，PM tracking #22
  保持开放。启动 baseline 为
  `70105b0c68289912c20014f907b6dcd7106a03df`；唯一 branch 为
  `pm05/c12-f08-validate-inbound-combination`。
- 当前任务：无；本 PM 不自行启动下一 Function。C12-F09/F10、C13、C11-F04、compiler、raw patch、identity
  maps、C23-F09 与 N05-F01 均未启动。
- Active Worker：无。唯一 Worker Session `01a05075-7c3c-7fb0-8fad-52af3bdc8986`（`gpt-5.6-luna` /
  reasoning `max`）已归档；唯一 Worker task 为
  [`workers/c12-f08-validate-inbound-combination-860.md`](workers/c12-f08-validate-inbound-combination-860.md)；
  assigned worktree `/home/capi/.codex/worktrees/bfb3/xui`，用户 `capi`（uid/gid `1002/0`），HOME
  `/home/capi`、CODEX_HOME `/home/capi/.codex`、GitHub token/auth 可用，danger-full-access、approval never、
  sudo root capability 已验证。初始 detached materialization 已在同一 Worker 内附着到唯一 branch；合并后
  clean worktree `/home/capi/.codex/worktrees/bfb3/xui` 与本地 branch 已回收，远端产品 branch 已删除。
- 输入/输出：PM05-owned inbound aggregate 包含 `ir.ProtocolKind`、PM06 `transport.Config` 与
  `security.SecurityConfig`；输出确定性、non-nil `ValidationReport`。不修改输入，不静默替换、降级或补选
  用户配置，不返回 corrected config。
- 冻结矩阵：VLESS 接受 RAW/XHTTP/WS/gRPC + None/TLS；REALITY 只接受 RAW/XHTTP/gRPC。Hysteria2 只接受
  Hysteria transport + TLS。其他 protocol 或矩阵外组合返回稳定 code + 精确字段 path。
- 依据：current/source 已明确 P0 protocol、transport/security 分层与 `hysteria2_tls`；精确 Reference
  `XTLS/Xray-core@c1958dba04ba065cd82a05b65bfe877e2323f0cc` 的
  `infra/conf/transport_internet.go` 明确 REALITY 仅支持 RAW/XHTTP/gRPC。不存在需自行发明的剩余业务歧义。
- 允许路径：产品仅 `internal/xraymodel/inbound/**`；Worker 文档仅 `docs/pm/PM05/workers/**`。PM 维护本
  README、#22、archive/index 与 PR lifecycle；不得修改 PM06、catalog、其他 PM current 或 Supervisor current。
- 最小验证：VLESS 合法组合、Hysteria2 合法/非法组合、unsupported protocol、stable findings order、合法
  输入 non-nil empty findings、输入不变；Worker Ready head `725eff8356a720e51016d5b1ebe0ea0d1caed3b6`
  与 final PR head `f9284b20e184aeab82f4a6c652e2d59a62d96024` 已通过 PM 现场 focused test、race、vet、build、
  gofmt 与 diff/path check。
- 已交付能力：`internal/xraymodel/inbound.Config` 组合 PM05 `ir.ProtocolKind` 与 PM06 typed
  `transport.Config`/`security.SecurityConfig`；`ValidateInboundCombination` 只读校验冻结矩阵并返回现有
  `ir.ValidationReport`。稳定 code 为 `inbound.protocol_unsupported`、`inbound.transport_unsupported`、
  `inbound.security_unsupported`、`inbound.transport_security_incompatible`，path 为 `protocol`、
  `transport.kind`、`security.kind`；合法结果包含 non-nil empty findings。
- 已完成能力与旧 lifecycle：Neutral IR C11-F01/F02/F03/F05 仍是有效 provider；详细旧状态已迁至
  [`2026-08-30_PM05_PRE_C12_F08.md`](../../archive/2026-08-30_PM05_PRE_C12_F08.md)，不作为恢复旧 Worker 或
  启动相邻 Function 的入口。
- 依赖/解除边界：PM06 C15-F01 已通过 #857/#858/#859 提供 typed SecurityConfig。C12-F08 完成仅解除
  C12-F09/F10 的共同 validator blocker；不直接解除 C17-F02、完整 NodeIR、C17-F01、C23-F09 或 N05-F01。
- 下一步：仅向 Supervisor 返回短证据包。C12-F08 只解除 C12-F09/F10 的共同 validator blocker；是否启动
  后续 Function 由 Supervisor fresh 重评，本 PM 不自行推进。
