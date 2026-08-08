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

- 状态：Wave 1 启动中，Neutral IR 机械基础层 PR #30 的 Review #4888031010 后续 findings 已修复并经 PM 复核，等待 Reviewer 复审
- 当前任务：无新 Worker；`NEUTRAL-IR-FOUNDATION-REVIEW-FIX` 已完成（未接续下一 Function）
- Active Worker：`NEUTRAL-IR-FOUNDATION`（C11-F01、C11-F02、C11-F03、C11-F05）
  - Branch：`pm05/neutral-ir-foundation`（从 `main` @ `c914ec8` 新建）
  - PR：#30；关联 tracking #22 与 worker #25
  - Worker 文件：[`workers/neutral-ir-foundation.md`](workers/neutral-ir-foundation.md)
  - Reviewer 状态：首轮 4 Important + 1 Minor 已在 `c1fee15` 修复；Review #4888031010 的普通数字/Profile.Name finding 已在 `c515966` 修复，oversized exponent 与文档格式缺口已在 `9430402` 修复
- 已完成能力（`internal/xraymodel/ir`，仅依赖标准库 + `internal/contracts/errors` + `internal/contracts/result`）：
  - `C11-F01 NormalizeDraft`：稳定处理顺序（inbound → outbound，按 tag/id/port 排序）、完整 warnings 确定性排序、空集合返回非 nil 空切片、补默认值（Listen 默认 `0.0.0.0`、SchemaVersion 默认 `xray-ir.xui/v1`）、清理 UI-only 字段；**不修改调用方输入**（深拷贝 slices/`RawMessage`）。
  - `C11-F02 ResolveReferences`：解析 client / default-outbound / 显式 profile 引用并输出 opaque resolved profiles；空或缺失引用返回 `result.Err`，error code 为 `xray.ir.validation_ref_missing`（`ErrValidationRefMissing`），`Context` 含 `object_id`/`object_type`/`ref`/`path`。
  - `C11-F03 ValidateGraph`：检查重复 ID/tag、悬空 outbound/default dependency、端口冲突、未设端口、真实 outbound dependency cycle、不可达 outbound（Freedom/Blackhole 例外），并强制 P0 inbound 仅 VLESS/Hysteria2；返回结构化稳定 `ValidationReport`，**不生成 Xray JSON**。
  - `C11-F05 ComputeIRFingerprint`：使用保留 `json.Number` 的 canonical JSON，并以“去零 coefficient + 任意精度 exponent”的结构化 scientific 形式规范数字；不经 `float64`、不按巨大 exponent 展开零。对 map/集合顺序、JSON key 顺序、空白和任意大正/负指数的等值表示稳定，对大整数、dependency edge、profile payload 等真实语义变化生成不同 SHA-256；`Profile.Name` 作为展示字段不进入 fingerprint。
  - 自有稳定 code：`xray.ir.validation_ref_missing` / `xray.ir.validation_graph` / `xray.ir.validation_normalize`（基于 PM00 `errors.Code`）。
- 阻塞/待协作：等待 Reviewer 对 PR #30 复审；PM 已复核 `c515966..9430402` 的允许路径与 diff，Standards/Spec 双轴审查在修正文档 import 证据后均无遗留 finding，并现场通过 oversized exponent targeted regressions、`go vet ./internal/xraymodel/ir/...`、IR tests 与 `go test ./... -count=1`。复审前不启动 PM05 后续 Worker。
- 下游交接（PM17 `C10-F05`/`C10-F06` 经 C11-F04、PM06 Compiler、PM07/PM15）：
  - 管道：`NormalizeDraft` → `ResolveReferences` → `ValidateGraph` → `ComputeIRFingerprint`（见 `example_test.go`，**不伪装 BuildNodeIR**）。
  - 错误匹配：`errors.Is(err, ir.ErrValidationRefMissing)`；读取上下文用 `errors.As` 取 `*errors.DomainError`，`Context` 提供 object id/type、ref、path。
  - Neutral IR 类型为本包自有最小视图，**不**别名 PM17 Draft repository、PM04 client repository、PM10 Traffic Policy 状态或 UI DTO；Traffic Policy 仅作为独立引用 ID（`InboundConfig.TrafficPolicyRef`）携带，不保存额度、不修改 Draft。
  - P0 入站协议仅 VLESS/Hysteria2；类型为二者预留中性扩展点（`Protocol` + 不透明 `ProtocolConfig`）。
- 限制/技术债：
  - 未实现 C11-F04 `BuildNodeIR`、C11-F06 `UpgradeIRSchema`、C11-F07 `MergeRawPatch`、C12 Inbound builder、C13 Outbound builder、PM06 Compiler、最终 Xray JSON、Traffic Policy 持久化与 Draft 修改；本任务不声称这些能力。
  - Neutral IR 当前只提供单个 `OutboundConfig.DependencyOutboundID` 建图边用于悬空/环校验；更丰富的 relay/route 语义仍属于后续 builder。
  - 未引入反射框架、通用 schema engine、插件系统或安全校验（按产品边界不做）。
- 建议下一项：待 PR #30 修复、复审并由 Supervisor 决定合入后，再决定是否启动 `C11-F04 BuildNodeIR`（依赖 Inbound/Outbound builder）或 C12/C13 首个 Worker；PM05 不自行推进。
