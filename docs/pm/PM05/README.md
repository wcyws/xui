# PM05 — Xray Domain & Protocol Model

## WARP 账户参数 provider 与 typed 接缝 #2147

[PM16 唯一合同](../PM16/workers/warp-wizard.md)冻结永久 PM05 的新 C13-F13 `PrepareWARPParameters(ctx,input)`，在 `internal/controller/warp` 直接移植固定 3x-ui 的单次注册/GET，调用原 C15-F05 并作 Std Base64 适配，返回同次账户原件与原 WireGuardConfig。provider 有上游网络副作用、零 DB/SSH/Compile/Apply；C13-F08 仍 pure，typed 只增 NoKernelTun/domain_strategy 两 scalar，经原 Save/Frozen/BuildNodeIR 透传。账户 token/device_id 不存 Document；运行 private_key 沿原 typed 明文 JSON，不声称 SecretCodec 加密。PM16 单写集成/独立亲验/同 PR current/catalog 与唯一 Worker，永久 owner 不变；注册/GET200、正常生产consumer/原Save重开/完整14字段Compile/显式Push-applied及真实WARP TCP与UDP、错误peer拒绝纠正恢复和PM不同账户全链已由PM16独立亲证；完整运行与原件保全取该唯一合同，永久PM05仍为29/74。

## 当前能力：普通 VLESS 上游 #2081

唯一 integrating `PM05-2081` 直属稳定 `SUPERVISOR`，沿原 [#1403](https://github.com/wcyws/xui/issues/1403)
周期交 [#2081](https://github.com/wcyws/xui/issues/2081)：现 Xray JSON typed 普通 id/level → 原 Save → 同 DB/key
新 Controller/browser 回读 → 原 Compile → 完整未改写官方 Core 上游 marker/错 id 负控。
[完整合同、计划、Reference 与证明入口](workers/vless-upstream-draft.md)冻结普通认证和内部 ServiceUUID 两用途，
保原内部 RAW+REALITY/canonical UUID gate、入口 GlobalClient/Binding/stat、旧数据与原显式 Push。
普通输入/presence/clone/诊断自主冻结，不新增表单/HTTP/schema/身份层；丰富 VLESS 编辑沿 PM16 current；DownloadSettings carrier/clone 增量取 integrating PM06 [#2095](../PM06/workers/xhttp-download-settings.md)。
普通保存源跨节点 Copy 由 integrating PM15 [#2117](../PM15/workers/cross-node-vless-outbound-copy.md)接续 C13-F01；当前单outbound模板 [#2119](../PM15/workers/vless-outbound-templates.md)沿同一未改pure接通普通snapshot/current/三引用caller，PM不同预封输入的首次正常生产/原Save/同库新PID-profile控件回读/full12及全库保全已通过，精确证明取该任务。shared node/整份模板/NodeClone 的普通 VLESS 四matching资格由 [#2121整份合同](../PM15/workers/vless-node-reuse.md)接续；仅快照资格/命名环境，完整Document和原三事务复用，不改普通/内部builder认证或renderer。完整内部Relay保持独立边界。PM负责唯一 Worker、完整材料审核、独立生产亲验、同PR文档、review/merge及收口。
派工前独立 gRPC+TLS 输入/oracle/新 DB-key 已在任务点名的受限本地目录封存 hash；Worker 默认 WS+TLS、材料参数化。
唯一正式 Worker 已完整交回实现与参数化材料；PM 审固定版本并独立亲验正常 production embedded SPA 的
gRPC+TLS/max level、新 DB-key 原 Save/同库新 Controller-browser 回读/完整 Compile、官方 Core marker 及仅错上游 id 新连接负控，结果通过。
四次 Save 仅目标 Draft 三列/版本推进，22 表/schema、内部旧值、入口/Binding/stat/A-B 历史及原 applied 保持；
Worker WS+TLS/level0 实跑与 PM gRPC+TLS 证明互补，RAW/XHTTP 不声明全高级参数网络效果。产品/Git/子链终态取原 Issue。
启动/config/取版及精确提交状态取原Issue与消息箱，证据根已在合同点名。

- 建议波次：Wave 1
- 范围规模：29 个 Function ID / 74 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

定义 Xray Neutral IR、Inbound、Outbound 和协议组合校验；不连接 SSH。

## 边界

**负责：**

- `internal/xraymodel/ir`
- `internal/xraymodel/inbound`
- `internal/xraymodel/outbound`
- `internal/controller/warp`：仅 C13-F13 账户参数 producer，不扩中心账户库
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

完整 XHTTP 入站字段由 integrating PM06 在 [#1859 合同](../PM06/workers/xhttp-inbound-fields.md)中接通。C11-F04/C12-F09 仍消费原 `Transport` 与同级独立 `XMUX`：新 XHTTP map、指针及 integer/range scalar 在 VLESS typed carrier 中隔离输入别名，交原 Compiler；不从最终 JSON 反建配置。共享出站 clone 随同类型适配，内部 ServiceUUID 出站 RAW+REALITY 限制保持；普通上游接续范围取 [#2081](workers/vless-upstream-draft.md)，普通出站 XHTTP27/同级 XMUX6 已由 #2091 接通；独立 DownloadSettings 按 [#2095](../PM06/workers/xhttp-download-settings.md)在 VLESS 聚合层一层 typed 保存/C13-F06与C13-F01 inactive arm 深clone，#2095时点原六协议 Copy gate保持；当前普通四matching完整pure/跨节点Copy由[#2117](../PM15/workers/cross-node-vless-outbound-copy.md)接续；#2117未扩模板，当前单outbound模板增量取[#2119](../PM15/workers/vless-outbound-templates.md)，pure/原builder-renderer保持，整份模板/NodeClone的ordinary资格取[#2121](../PM15/workers/vless-node-reuse.md)，内部Relay不扩。本题clone隔离和PM独立正常表单Save/新Controller-browser回读/完整Compile、TLS下载正负控已通过；旧QUIC wire未修及完整证明见该任务。其前述入站#1859原显式Push/Core证明按版本保留，不计为#2095 applied。

**主要交付：**

- 定义 Xray Neutral IR、Inbound、Outbound 和协议组合校验；不连接 SSH。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Neutral IR 与图校验** — C11-F01, C11-F02, C11-F03, C11-F04, C11-F05, C11-F06, C11-F07
2. **Inbound 模型** — C12-F01, C12-F02, C12-F03, C12-F04, C12-F05, C12-F06, C12-F08, C12-F09, C12-F10
3. **Outbound、最小路由与 WARP 参数来源** — C13-F01, C13-F02, C13-F03, C13-F04, C13-F05, C13-F06, C13-F07, C13-F08, C13-F09, C13-F10, C13-F11, C13-F12, C13-F13

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C11 | 7 | C11-F01, C11-F02, C11-F03, C11-F04, C11-F05, C11-F06, C11-F07 |
| C12 | 9 | C12-F01, C12-F02, C12-F03, C12-F04, C12-F05, C12-F06, C12-F08, C12-F09, C12-F10 |
| C13 | 13 | C13-F01, C13-F02, C13-F03, C13-F04, C13-F05, C13-F06, C13-F07, C13-F08, C13-F09, C13-F10, C13-F11, C13-F12, C13-F13 |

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

参考与提问顺序只按 [USER_REQUIREMENTS](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优执行并记录 commit、文件及采用/拒绝理由；本地无缓存不等于无参考。仍有需用户取舍的冲突或无适用参考时，携带证据报 Supervisor。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- [#2093 完整 RAW 合同](../PM06/workers/raw-transport-fields.md)扩展唯一 RawSettings 的十叶字段、可选对象、有序 Path 与多值 Headers。原 BuildVLESSInboundIR/BuildVLESSOutboundIR 和 CreateInbound/CreateOutbound 已支持 carrier 须完整深复制全部新增指针/map/每键 slice，含 inactive VLESS arm；保 nil/明确空值，不改变普通/内部认证；#2093原VLESS Copy排除保历史范围，当前pure普通资格取#2117。保存/冻结仍沿原 typed 链，不增加身份来源或业务 gate。

- [#1988模板实例化](../PM15/workers/outbound-templates.md)已接新增C08-F04集合caller，消费原C13-F01六类完整pure，仅四明确覆写；ID/tag/typed悬空引用与两独立target映射检查由F04在原事务承担。原pure/七arm深副本及renderer行为不改，产品及PM独立新p2原控件Save/重开Compile/显式route消费已通过；无默认Freedom集合/自动route/新内部凭据，该#1988六类时点保历史事实，当前ordinary单outbound模板caller由[#2119](../PM15/workers/vless-outbound-templates.md)接续；默认Freedom集合旧意图没有当前独立consumer，现显式Freedom/入口ID映射和完整Document复用已表达当前结果；内部 Relay 当前实现及完整验收状态取 [PM11唯一任务](../PM11/workers/normal-reality-relay.md)。

- [#1965历史六类](../PM15/workers/cross-node-outbound-copy.md)与[#2117当前普通VLESS四matching完整pure](../PM15/workers/cross-node-vless-outbound-copy.md)共用 `CreateOutbound(nodeID,CreateInput)(OutboundConfig,error)`：完整neutral/advanced/七typed arms/ordinary id-level/download深副本，仅明确ID/tag/dependency/common及显式下载tag覆写。ordinary service_uuid空、matching对象/pointer存在（{}可用），未完成id/level保typed presence，不加Compile认证gate；internal/dual/badmatching排除。#2117时点新增下载覆写未传的旧模板四参数caller完整保原inactive download值；F07跨Node和当前#2119单出站模板F04各自强制非空下载目标映射。集合ID/tag/dangling保留与三显式目标引用分别属C08-F07和当前单outbound模板C08-F04，下载精确tag仅其原Tx明确传入。单outbound普通shape/current合同取#2119；shared node/整份模板/NodeClone ordinary资格取[#2121](../PM15/workers/vless-node-reuse.md)，原builder-renderer认证保持。默认Freedom集合旧意图没有当前独立consumer；现显式Freedom与入口ID映射可随完整Document复用，不补Freedom/重排/自动route或保证implicit default；内部 Relay 由 [#2143](../PM11/workers/normal-reality-relay.md) 的 ownedConfigs 直接复用现 VLESS/Freedom provider，不把内部阶段造为独立 C20-F05 caller；原普通 Create/Copy gate 保持，完整运行验收取该任务；普通单outbound模板资格与完整caller由#2119接续，本题纯模型代码不改，实际实现/验收取其任务。当前实现/PM独立亲验精确状态取#2117，旧证明不改写成新结果。

- [#1962 C12-F01](../PM15/workers/cross-node-inbound-copy.md)实现 `inbound.CreateInbound(nodeID,CreateInput)(InboundConfig,error)`纯值完整两P0 carrier：深复制可变transport/security/advanced/RawMessage/Profile与UI引用，只覆写明确ID/tag/port/default outbound；空tag从ID稳定生成。依赖ir/transport/security/advanced，不import controller；PM15适配到唯一持久Draft。[#1990](../PM15/workers/inbound-templates.md)已接新增C08-F04配置模板caller，ID占用/目标tag-port/default/dialer引用核对在其原事务，必要dialer映射仅覆盖pure返回的独立副本，不改pure/旧Copy语义；实现与PM独立新p2的完整配置保存/真实身份路由Compile亲验已通过，精确证据取唯一任务。现builder/compiler不变，Profile引用保留不意味着provider存在，其他计划caller不冒称接通。

- C11-F04 聚合包含同次 `ir.NodeIR`、`[]inbound.InboundIR`、`[]outbound.OutboundIR`、同库 supplied-tx reader 核两端 owned 对象后给出的 `[]RelayProjection` 与 warnings/validation 信息，交给 PM06 渲染；不携带 Node A/B Slot产品选择。精确签名与输入来源已在 [C11-F04](workers/C11-F04.md) 冻结。
- 输入复用 `inbound.ResolvedInbound` 的 Transport/Security/Sockopt/FinalMask/XMUX，以及 `outbound.ResolvedOutbound` 的 Sockopt/XMUX/Mux 和相应协议 arm；不能从 opaque ProtocolConfig/Profile.Config、tag 或空值补出这些字段。VLESS/HY2 outbound arm 内的 stream/security/finalmask 来自同次 typed 配置。[普通 VLESS 上游](workers/vless-upstream-draft.md)的显式 id/可选 uint32 level 属于保存配置，不从入口 GlobalClient 取值；内部 ServiceUUID 保原 RAW+REALITY/canonical UUID 限制，RelayLink producer 与可信投影由 PM11 持有，服务通过独立 typed ServiceMember 进入 builder，普通身份仍只来自 PM04。
- 同一 Client 跨 VLESS/HY2 时，PM17 从同次 PM04 记录按入站分别投影 `Identity.uuid` / `Identity.hy2_auth`；PM05 对 builder 与 neutral trace 使用同一投影。持久统计身份另由 caller 传 PM06 `ClientStatIdentity`，不使用展示 label 或凭据生成。
- 现有 C11-F05 fingerprint 只覆盖 neutral 字段，不是包含 typed stream、API 与 raw patch 的完整编译缓存键；本片不新增缓存。
- Traffic Policy引用只指向 PM10独立状态，不拥有额度/累计值，不把旧 Inbound独立额度重新引入为目标能力。
- P0仅支持已明确的 Xray协议范围；core-neutral边界和官方 Core字段事实以 PRODUCT、ARCHITECTURE及 Reference为准。

## 当前状态

Tracking：[PM05 #22](https://github.com/wcyws/xui/issues/22)，本题普通 VLESS 上游 [#2081](workers/vless-upstream-draft.md)。领域文档复查 [#1305](https://github.com/wcyws/xui/issues/1305) / [PR #1309](https://github.com/wcyws/xui/pull/1309)，父任务 [#1303](https://github.com/wcyws/xui/issues/1303)已交；实际全文范围、修订及跨域交接见 [复查记录](DOCUMENT_REVIEW_1305.md)。本题 Worker 启动与终态由 #2081/消息箱记录。

[C11-F04 #1241](https://github.com/wcyws/xui/issues/1241) 已通过 [PR #1242](https://github.com/wcyws/xui/pull/1242) 交付；[精确合同与任务证据](workers/C11-F04.md)。

`xraymodel.BuildNodeIR(input NodeBuildInput) (NodeIR, error)` 已实现：Draft/Profiles + 按 stable ID 对齐的既有 typed carrier；入站 carrier.Clients 提供按入站协议投影的引用目录，仅 Draft.ClientRefs 选中成员。Draft 是 neutral 配置唯一来源，carrier 的其他 embedded neutral 字段不作为第二份配置。输出同次 Resolved、typed Inbounds/Outbounds、Warnings、Validation、NeutralFingerprint。

[PM 独立验收](https://github.com/wcyws/xui/pull/1242#issuecomment-5653320167) 固定 Worker head `d9f0e37a`，`internal/xraymodel` tree `d2d80b410f83ea898aa0201d4c2f756316a3f524`：Go1.27.1 的 `go test -count=1 ./internal/xraymodel`、`go test -run '^$' ./internal/xraymodel/compiler` 通过，gofmt/diff 检查通过。真实同 Client VLESS/HY2 成员、stream/advanced、七出站均可供现有 compiler 直接消费；stable ID 重排、引用/graph/builder 失败零产物与输入不变成立。未重跑 F10 或官方完整 Core 配置验收；后续文档集成保持产品树不变。merge SHA 与分支/worktree 最终清理由 #22 记录。

已交付 [C11-F07 #1225](https://github.com/wcyws/xui/issues/1225)，[合同与证据](workers/C11-F07.md)。
C11-F07 接口 `ir.MergeRawPatch(rendered, patch any) (any, error)` 返回独立 JSON 值树，支持完整 RFC7396 对象递归/null 删除/非对象替换，保留输入与 JSON 数字精度。[PM 独立验收](https://github.com/wcyws/xui/pull/1226#issuecomment-5652365130)：Go1.27.1 `go test -count=1 ./internal/xraymodel/ir ./internal/xraymodel/compiler`、gofmt 与 diff 检查通过；外部包示例证明 helper 返回值可直接由 compiler.RenderCanonicalJSON 消费。验收 ir tree `2de5d8ced8b1d797f019b9562eaa74d7fd6ae62b`。

PM06/C17-F07 已在 [PR #1228](https://github.com/wcyws/xui/pull/1228) 消费唯一 MergeRawPatch helper 并保护必需 API/统计/稳定身份；nil patch 表示 JSON null，并非未提供。

PM06 C17-F01 已消费聚合，另由 caller 提供同次 `ClientStatIdentity`、Core/version/APIAddress 和 patch presence/value。[PM17 CompilePreview #1264](https://github.com/wcyws/xui/pull/1264) 在同一事务读取持久 Draft、PM04 binding/完整客户端凭据及稳定统计身份；Core/target/API 来自同次持久 Document，初始允许未配置并由真实 compiler 报错。生产调用为 `PreviewService.CompilePreview → BuildNodeIR → CompileNode`；HTTP/app 装配已由 [#1286](https://github.com/wcyws/xui/pull/1286) 接通。C09-F08 是无凭据视图，不是该编译输入来源。

两入站与七出站 builder 已在 `node.go` 实际调用，typed carrier 已由 PM06 C17-F02/F03 消费。WireGuard 的 `Interface/Workers` 继续保留中性字段，当前 pinned compiler 不输出二者；[精确边界及Reference](workers/c13-f08-build-wireguard-outbound-ir-939.md)。

[#1865 Hysteria2 入站 masquerade](../PM06/workers/hysteria-inbound-masquerade.md)扩充原 Hysteria arm，C12-F10 在同次 typed 生成中复制 arm/对象/scalar pointers/headers，并将八字段完整交 C17-F02。BuildNodeIR 原持久来源与 PM04 身份/Binding 投影保持；同库 Save/重开/Compile 已证明 final JSON/maps/Trace，PM06 独立原网页 Push/官方 Core HTTP3与合法身份隧道终验通过。永久 PM05 owner 不变，文件目录/TLS/上游为披露的运行前提。

仍未闭合：真实 Profile 来源、Agent 同源 API 配置传写及完整 Push/Apply/运行确认。当前编译预览不保存 Draft、不产生节点应用成功。C12-F01已交两P0完整单值子集；C13-F01原六非Relay完整单值已交，当前ordinary四matching及完整指针/下载接续取[#2117](../PM15/workers/cross-node-vless-outbound-copy.md)实际状态；默认Freedom集合旧意图不作为独立缺口；现显式创建/入口ID映射及完整Document复用保持，含内部出站的整份拓扑复用仍由PM11/PM15按真实目标与两端身份依赖判断。C11-F06、C12-F02–F06、C13-F02–F04及未接caller规划继续保留在本页 Function 索引与 catalog；没有实现不等于规划失效，本轮不启动开发。无 workaround。

[#291/#1265 已验收的 mirror 证据](https://github.com/wcyws/xui/pull/1265#issuecomment-5654506050)仅为既有编译样例来源，不是待接任务或新产品交付。

## 接口与任务证据

以下链接直达本领域全部任务技术说明；函数签名/字段、Reference 与固定提交验证保留在各自文档。原始用户表达只按全局对话索引追溯。

- [C11-F04 BuildNodeIR](workers/C11-F04.md)
- [C11-F07 — MergeRawPatch](workers/C11-F07.md)
- [C12-F08 — ValidateInboundCombination](workers/c12-f08-validate-inbound-combination-860.md)
- [C12-F09 — BuildVLESSInboundIR](workers/c12-f09-build-vless-inbound-ir-863.md)
- [C12-F10 — BuildHysteria2InboundIR](workers/c12-f10-build-hysteria2-inbound-ir-866.md)
- [C13-F05 — BuildFreedomOutboundIR](workers/c13-f05-build-freedom-outbound-ir-915.md)
- [C13-F06 — BuildVLESSOutboundIR](workers/c13-f06-build-vless-outbound-ir-1016.md)
- [普通 VLESS 上游 typed Draft #2081](workers/vless-upstream-draft.md)
- [C13-F07 — BuildHysteria2OutboundIR](workers/c13-f07-build-hysteria2-outbound-ir-933.md)
- [C13-F08 — BuildWireGuardOutboundIR](workers/c13-f08-build-wireguard-outbound-ir-939.md)
- [C13-F09 — BuildSocksOutboundIR](workers/c13-f09-build-socks-outbound-ir-942.md)
- [C13-F10 — BuildHTTPOutboundIR](workers/c13-f10-build-http-outbound-ir-945.md)
- [C13-F11 — BuildBlackholeOutboundIR](workers/c13-f11-build-blackhole-outbound-ir-920.md)
- [C13-F12 — ValidateOutboundCombination](workers/c13-f12-validate-outbound-combination-910.md)
- [C13-F13 — PrepareWARPParameters](../PM16/workers/warp-wizard.md#冻结-http-与账户输入输出)
- [PM05 inbound advanced-stream carrier correction](workers/inbound-advanced-stream-carrier-1071.md)
- [C11 Neutral IR基础接口](workers/neutral-ir-foundation.md)
- [PM05 shared outbound typed carrier correction](workers/outbound-typed-carrier-1087.md)
