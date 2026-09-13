# PM05 — Xray Domain & Protocol Model

- 建议波次：Wave 1
- 范围规模：28 个 Function ID / 71 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

定义 Xray Neutral IR、Inbound、Outbound 和协议组合校验；不连接 SSH。

## 边界

**负责：**
- `internal/xraymodel/ir`
- `internal/xraymodel/inbound`
- `internal/xraymodel/outbound`
- `internal/xraymodel/node.go`、`internal/xraymodel/node_test.go`：C11-F04 已交付薄聚合；不扩大到父目录其他文件

**不负责：**
- Transport/Security 最终渲染
- SSH/部署
- Web 表单
- Traffic Policy/Binding 的保存、额度生命周期和 Node enforcement

## 输入与交付

**主要输入：**
- PM00 common result/error contracts
- PM17 同次冻结的 Draft/引用、按 stable ID 对齐的 typed inbound/outbound carrier，以及按实际入站协议投影的 PM04 持久身份；不是由 IR 读取 DB

**主要交付：**
- 定义 Xray Neutral IR、Inbound、Outbound 和协议组合校验；不连接 SSH。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Neutral IR 与图校验** — C11-F01, C11-F02, C11-F03, C11-F04, C11-F05, C11-F06, C11-F07
2. **Inbound 模型** — C12-F01, C12-F02, C12-F03, C12-F04, C12-F05, C12-F06, C12-F08, C12-F09, C12-F10
3. **Outbound 与最小路由模型** — C13-F01, C13-F02, C13-F03, C13-F04, C13-F05, C13-F06, C13-F07, C13-F08, C13-F09, C13-F10, C13-F11, C13-F12

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C11 | 7 | C11-F01, C11-F02, C11-F03, C11-F04, C11-F05, C11-F06, C11-F07 |
| C12 | 9 | C12-F01, C12-F02, C12-F03, C12-F04, C12-F05, C12-F06, C12-F08, C12-F09, C12-F10 |
| C13 | 12 | C13-F01, C13-F02, C13-F03, C13-F04, C13-F05, C13-F06, C13-F07, C13-F08, C13-F09, C13-F10, C13-F11, C13-F12 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 common result/error contracts

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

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

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- C11-F04 聚合包含同次 `ir.NodeIR`、`[]inbound.InboundIR`、`[]outbound.OutboundIR` 与 warnings/validation 信息，交给 PM06 渲染；不携带 Node A/B Slot产品选择。精确签名与输入来源已在 [C11-F04](workers/C11-F04.md) 冻结。
- 输入复用 `inbound.ResolvedInbound` 的 Transport/Security/Sockopt/FinalMask/XMUX，以及 `outbound.ResolvedOutbound` 的 Sockopt/XMUX/Mux 和相应协议 arm；不能从 opaque ProtocolConfig/Profile.Config、tag 或空值补出这些字段。VLESS/HY2 outbound arm 内的 stream/security/finalmask、Relay 内部 ServiceUUID 均由实际领域来源提供。
- 同一 Client 跨 VLESS/HY2 时，PM17 从同次 PM04 记录按入站分别投影 `Identity.uuid` / `Identity.hy2_auth`；PM05 对 builder 与 neutral trace 使用同一投影。持久统计身份另由 caller 传 PM06 `ClientStatIdentity`，不使用展示 label 或凭据生成。
- 现有 C11-F05 fingerprint 只覆盖 neutral 字段，不是包含 typed stream、API 与 raw patch 的完整编译缓存键；本片不新增缓存。
- Traffic Policy引用只指向 PM10独立状态，不拥有额度/累计值，不把旧 Inbound独立额度重新引入为目标能力。
- P0仅支持已明确的 Xray协议范围；core-neutral边界和官方 Core字段事实以 PRODUCT、ARCHITECTURE及 Reference为准。

## 当前状态

Tracking：[PM05 #22](https://github.com/wcyws/xui/issues/22)。[C11-F04 #1241](https://github.com/wcyws/xui/issues/1241) 在唯一 [PR #1242](https://github.com/wcyws/xui/pull/1242) 完成实现与 PM 独立验收；[精确合同与任务证据](workers/C11-F04.md)。PM `01a09ab0-7225-7a92-9733-0b98c553e3ef`（assigned b77d/xui，实际 Astra medium/full-access/never）；Worker `01a09ab5-3485-79e3-8dc0-225ceabf4447`（assigned 3a3f/xui，实际 Luna/max/full-access/never）均核验当前 capi 自有环境与 sudo。Worker 已自然最终返回；native wait 核验 completed/final，无错误，归档成功。无 Active 或待返回 Worker；分支/worktree 终态见 #22。

`xraymodel.BuildNodeIR(input NodeBuildInput) (NodeIR, error)` 已实现：Draft/Profiles + 按 stable ID 对齐的既有 typed carrier；入站 carrier.Clients 提供按入站协议投影的引用目录，仅 Draft.ClientRefs 选中成员。Draft 是 neutral 配置唯一来源，carrier 的其他 embedded neutral 字段不作为第二份配置。输出同次 Resolved、typed Inbounds/Outbounds、Warnings、Validation、NeutralFingerprint。

[PM 独立验收](https://github.com/wcyws/xui/pull/1242#issuecomment-5653320167) 固定 Worker head `d9f0e37a`，`internal/xraymodel` tree `d2d80b410f83ea898aa0201d4c2f756316a3f524`：Go1.27.1 的 `go test -count=1 ./internal/xraymodel`、`go test -run '^$' ./internal/xraymodel/compiler` 通过，gofmt/diff 检查通过。真实同 Client VLESS/HY2 成员、stream/advanced、七出站均可供现有 compiler 直接消费；stable ID 重排、引用/graph/builder 失败零产物与输入不变成立。未重跑 F10 或官方完整 Core 配置验收；后续文档集成保持产品树不变。merge SHA 与分支/worktree 最终清理由 #22 记录。

已交付 [C11-F07 #1225](https://github.com/wcyws/xui/issues/1225)，[合同与证据](workers/C11-F07.md)；旧 Worker 已自然最终返回并归档，本次不恢复旧 Role。
C11-F07 接口 `ir.MergeRawPatch(rendered, patch any) (any, error)` 返回独立 JSON 值树，支持完整 RFC7396 对象递归/null 删除/非对象替换，保留输入与 JSON 数字精度。[PM 独立验收](https://github.com/wcyws/xui/pull/1226#issuecomment-5652365130)：Go1.27.1 `go test -count=1 ./internal/xraymodel/ir ./internal/xraymodel/compiler`、gofmt 与 diff 检查通过；外部包示例证明 helper 返回值可直接由 compiler.RenderCanonicalJSON 消费。验收 ir tree `2de5d8ced8b1d797f019b9562eaa74d7fd6ae62b`。

PM06/C17-F07 已在 [PR #1228](https://github.com/wcyws/xui/pull/1228) 消费唯一 MergeRawPatch helper 并保护必需 API/统计/稳定身份；nil patch 表示 JSON null，并非未提供。

后继 PM06/C17-F01 消费本次聚合，另由 caller 提供同次 `ClientStatIdentity`、Core/version/APIAddress 和 patch presence/value；neutral Resolved 留给 routing/stats/trace。PM17 持久 Draft/typed 投影、同次凭据/统计身份冻结及中心 metadata provider、Agent 同源配置写入仍未接线；PM04 身份仓库和 C09-F08 已存在，但后者不返回凭据。本片仅完成显式完整输入纯构建，不能宣称保存到 Push 或完整配置编译已闭合。无 workaround。

Zcode: none(#291完整编译及最终输出尚未验收；#287本次仅补既有Reference ID证据，无新增ID)。
## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM05/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [neutral-ir-foundation](workers/neutral-ir-foundation.md)

- [C11-F04 BuildNodeIR 合同与验证](workers/C11-F04.md)
- [C11-F07 MergeRawPatch 合同与验证](workers/C11-F07.md)
