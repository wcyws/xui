# PM17 — Drafts, Revisions & Configuration Workspace

## 已保存 Draft 的 JSON/YAML 只读消费者 #2243（保原#2237）

Integrating PM14-2243的C27-F05沿#2237直接在同库一次WithTx消费C01-F21.GetTx，完整持久Draft六字段经encoding/json输出；YAML复用原JSON作固定Node薄转换，保Document全部typed/default/inactive/raw presence-null/精确数值和列表次序，不建第二源或改原decoder/schema/provider。C10-F01仍为原页面加载初始化/读NodeClients，下载不调用它。缺行/坏存储/事务/编码保原cause与零输出；不建行/Save/改时间或applied，导出各窗口全schema/table/row/BLOB纯读。原Save/Compile/Push与#2239 JSON导入保持。完整合同/六材料、派前不同输入的原版本normal2与首P1/P2证明、完整R3判断/PM产品验收及唯一PR实际收口事实取 [唯一任务](../PM14/workers/draft-yaml-export.md)，永久Draft ownership/原调用边不变。

- 建议波次：Wave 2
- 范围规模：23 个 Function ID / 65 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Node Draft/Revision 生命周期、校验/编译预览/差异及 Draft Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/drafts`
- `internal/controller/httpapi/drafts`
- `internal/controller/store/drafts`
- `migrations/controller/drafts`

**不负责：**
- 全局 Client 身份管理
- 最终 Xray 字段事实
- 部署执行

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM05 Xray IR contract
- PM06 compiler contract for validation/preview

[#1859 完整 XHTTP 入站字段](../PM06/workers/xhttp-inbound-fields.md)沿原 typed Document 的 `InboundConfig.Transport.XHTTP` 保存，不另建 metadata/schema/migration。可选字段区分未提供与显式空字符串/false/0/空 headers，integer/range 保 authored JSON 类型和文本；`XMUX` 仍是同级唯一来源。原 PATCH/Save/GET 与同库 CompileFrozen 消费扩展类型，交 C11-F04→C12-F09→C17-F02；保存/预览不改身份、Binding、A/B、历史或 applied，应用仍需原显式 Push。PM 已独立验证正常嵌入 SPA 与同库进程/页面重开，保存仅 Draft 改变、零隐式 SSH，原显式 Push 后官方 Core 才采用新配置；证据统一见该任务，不扩完整出站、Profile 或表单目标。

**主要交付：**
- 实现 Node Draft/Revision 生命周期、校验/编译预览/差异及 Draft Repository/REST adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Draft/Revision Repository** — C01-F21, C01-F22, C01-F23, C01-F24, C01-F25, C01-F26
2. **Configuration Workspace 服务** — C10-F01, C10-F02, C10-F03, C10-F04, C10-F05, C10-F06, C10-F07, C10-F08, C10-F09, C10-F10, C10-F11
3. **Draft/Revision REST adapters** — C02-F17, C02-F18, C02-F19, C02-F20, C02-F21, C02-F23

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 6 | C01-F21, C01-F22, C01-F23, C01-F24, C01-F25, C01-F26 |
| C02 | 6 | C02-F17, C02-F18, C02-F19, C02-F20, C02-F21, C02-F23 |
| C10 | 11 | C10-F01, C10-F02, C10-F03, C10-F04, C10-F05, C10-F06, C10-F07, C10-F08, C10-F09, C10-F10, C10-F11 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM05 Xray IR contract
- PM06 compiler contract for validation/preview

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- Draft/Revision Repository 和基础 patch/replace 可以先实现。
- PM05 [C11-F04](../PM05/workers/C11-F04.md) 与 PM06 [C17-F01](../PM06/workers/c17-f01-compile-node.md) 已分别由 #1242/#1246 交付；C10-F06 直接消费 CompileNode 的 final JSON/maps/warnings/Validation/Trace，不重调 F10。
## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node/Config/Revision 关系 | `remnawave/panel` | 观察配置对象和版本关系 |
| 编辑与 round-trip | `MHSanaei/3x-ui` | 字段编辑、Raw JSON 和预览 |

按 USER_REQUIREMENTS 的参考优先顺序，遇到实现细节先阅读适用 Reference 源码/模板，再结合 XUI 需求择优；仅在查证后仍存在具体产品取舍时上报。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 本轮交付

唯一能力 [#1849](https://github.com/wcyws/xui/issues/1849)，tracking [#1253](https://github.com/wcyws/xui/issues/1253)，母目标 [#1403](https://github.com/wcyws/xui/issues/1403)：现 Xray 工作区发现历史、明确选版并确认，仅将历史 Frozen.Draft.Document 四组恢复为新的中心已保存 Draft，后续沿原显式 Push。

完整合同及唯一 Worker [#1850](https://github.com/wcyws/xui/issues/1850) 见 [revision-restore](workers/revision-restore.md)，步骤见 [PLAN](PLAN.md)，源码依据见 [REFERENCE_NOTES](REFERENCE_NOTES.md)。integrating PM `PM17-1849` 直属 SUPERVISOR；唯一产品 branch `codex/pm17-revision-restore-1849`，源基线 `e82d4808a10a8f4ec0289106b98e14049509dcce`。PM 独占本结果代码/文档/catalog 集成、产品终验与合并及 Worker 生命周期；永久 ownership 不变。

合同 v1 已实现，唯一 Worker #1850 已自然交付；PM 独立亲验正常 Controller/SQLite/嵌入 SPA 的历史选择、明确确认、新保存及重开、当前身份编译与原显式 Push 创建并确认新 revision。最小证据与预备输入边界见 [任务终验](workers/revision-restore.md#pm独立验收与交付)；启动事实见 [#1849 回执](https://github.com/wcyws/xui/issues/1849#issuecomment-5977239516)，唯一产品 PR、Worker/Git 与资源最终事实统一取 [#1849](https://github.com/wcyws/xui/issues/1849)，不以阶段报告代替能力收口。

恢复复用原 GetRevision 与 F02 新保存/readback，只恢复 Document；当前身份/Binding、applied、策略与账本保持。当前认证和恢复 Document 在下一次原 Push 中冻结为新的历史；保存成功不保证可编译，缺入站/raw认证冲突/Profile 失败仍沿真错误。直接历史 Task 部署及完整表单/Profile 留后继。

已交 #1837 GetRevision/两层 Diff、F06/F23/F08 与原 Push 只读复用，不恢复 accepted Role；Diff 合同和独立生产证明见 [原任务](workers/draft-applied-diff.md#pm独立验收与交付)。旧 #212/#213 的按 Node 纯读、真实空[]、UTC/错误无 partial 成果已承接，旧 revision_number/opaque payload 栈不合当前 typed schema；精确 supersede 收口取 #1849。#215 依赖 #213 head，远端 head 及全部指定旧树/ref/bundle/VM/shared.local 保全。Zcode none：本题恢复/共享装配和 provider-consumer 都是同一主线必需结果。

## 本轮接口交接

[#1865 Hysteria2 入站 masquerade](../PM06/workers/hysteria-inbound-masquerade.md)由原 Document 的 `transport.Hysteria.Masquerade` typed carrier 保存八字段及 presence；原 PATCH/GET/CompileFrozen 已完整消费，无 API/DB schema/服务改动。PM06 独立正常 SPA/同 SQLite DB 进程新页面重开与 Compile、原网页显式 Push/官方 Core HTTP3 已通过；timeout0保存原值仅输出60，认证仍同次原 PM04 identity/Binding。Save/Compile零隐式应用，永久 PM17 owner与原冻结/版本语义不变。

新增 [#1855 基础表单consumer](../PM16/workers/inbound-basic-form.md#实现与独立验收证据) 只在原Xray当前local typed Draft上编辑已有两P0的tag/listen/port/default_outbound_id；与原JSON共用同一文本，非编辑字段/大数/absent/null和其他组保持。原PATCH整组保存、GET同库重开、Validate/CompileSaved及显式Push合同不变，保存不写身份/Binding/账本/applied/历史，不新增provider/API。两P0正常嵌入SPA/SQLite保存重开/编译及原Push真实监听/默认路由由integrating PM16独立验；完整协议表单继续后继。

`Repository.ListRevisions`→`NewRevisionListService`→bodyless `GET /api/v1/nodes/{id}/revisions` 返回安全四字段元数据；`POST /api/v1/nodes/{id}/draft/restore` 只接收 `revision_id`，F09 附属 HTTP 调 `NewResetService`，以 F24 核归属后四组交原 F02 保存，返回实际 Draft/version/time/原 applied。`restApiClient.listRevisions/restoreDraft` 已由现 Xray 工作区显式列表/选版/确认消费，列表不是全部已应用历史；missing404、异 Node409、实际保存失败沿原 code/cause，失败保网页四组输入及选择。成功失效旧 validation/preview/Diff，保存不应用；后续原 Push 新冻结当前身份。完整接口、参考及最小证据见 [本结果合同](workers/revision-restore.md)。

`storedrafts.Repository.GetRevision(ctx, revisionID) (drafts.NodeRevision,error)` 纯读原 typed Frozen，无 TxRunner；`drafts.NewDiffService(previewService,draftRepository).DiffAgainstApplied(ctx,nodeID) (drafts.DraftDiff,error)` 只复用一次 CompileFrozen 的完整源和 LastAppliedRevision。实际生产入口 `GET /api/v1/nodes/{id}/draft/diff` 无 body，返回公共 envelope 的 DraftDiff；`restApiClient.diffDraft(nodeId)` 在 `/xray` 或 `/nodes/:nodeId/xray` 的持久 Node 选择后由显式 Compare 按钮调用。业务与最终 JSON 分层展示 applied→saved 的增删改、双方 Node/version/时间与历史 revisionID；中心确认不证明 Node 当前现场。没有 applied 返回200/no_applied_revision/changed=null，缺 Draft/历史404、错Node409、真实编译失败500，不能伪装无差异。完整字段、number/presence和示例以 [唯一合同](workers/draft-applied-diff.md#diffservice-与两层差异) 为准。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- [#2204 已有 TLS 域名/证书绑定](../PM12/workers/hostname-binding.md)在同形纯值/typed InboundConfig 增加可选 `advertised_address`，旧空值兼容，原纯复制/Frozen.Draft完整保留；它是明确客户端地址元数据，不进入 server IR/Listen。客户端 SNI 复用 TLS.ServerName，服务端证书仍原 renderer。F10 用 caller-owned TxRunner/GetTx 短只读已存目标，结束后原 standalone Patch 只传完整 Inbounds，保原空 Tag及其他三组/身份 Binding/A-B/history/applied；无跨调用原子性/CAS。C24-F01 从同一次所选 Frozen.Draft 消费 address/SNI，applied get-only 不借新 saved 值，不另开库或来源；永久 PM17 owner 与原 Save/Compile/Push分界保持。
- [#2147 WARP 合同](../PM16/workers/warp-wizard.md)复用原 `outbound.WireGuardConfig` 在 Document、Patch、Save/Get、CompileFrozen/outboundCarriers 中透传 NoKernelTun bool / DomainStrategy string；无需第二 DTO、schema 或迁移。账户 token/device_id 不进 Document，派生运行 private_key 仍按现 typed 明文 JSON 保存，不冒 SecretCodec 加密；原 Save≠Compile≠Push、身份/Binding/A-B/历史及 applied 保持。

- [#2095 独立 DownloadSettings](../PM06/workers/xhttp-download-settings.md#实际实现材料与-pm-独立验收)已复用原 typed Document Save/Get、CompileFrozen→BuildNodeIR 的 VLESS 聚合传递；one-level download_settings用原叶类型，不改 Save/Frozen/schema/API/身份来源。PM独立正常表单全authored保存、新Controller/profile回读和完整十二成员Compile已通过；全46schema/22表42行含BLOB保持，Save仅目标document/version/time各+1。原short transaction/applied/revision/Client-Binding/独立A-B/历史保持，nil/null按原typed规范化；空对象保存后的空Kind可经明确Use正常恢复。TLS下载正负控不推Node applied，旧QUIC wire未修边界取任务。
- [#2093 完整 RAW 合同](../PM06/workers/raw-transport-fields.md)沿原 typed Document Save/Get、同库重开、CompileFrozen→BuildNodeIR→C17-F02/F03→C14-F04 消费新增 RAW 十叶/多值 headers。可选 nil/null 由 typed 编码省略，明确 false/空串/[]/{} 保留；local 词法保真不等于 DB 原文保真。无新保存 API/schema/迁移/身份来源；身份/Binding、独立 A-B、历史/applied/revision/Task 及 Save≠Compile≠Push 保持。

- [#1978静态链接来源合同](../PM15/workers/static-links.md)在 C10-F06 同 Function 增加 get-only `ReadAppliedExportSource`：短事务只读已有 Draft 的 LastAppliedRevision，事务后原 GetRevision 读取不可变 Frozen 并核目标 Node；原认证、版本/记录时间与读取时间保持。无指针、缺修订、错 Node 给源诊断，真实存储失败保 cause；不初始化或 Compile 当前 Draft，当前可解码而不可编译不阻断历史。显式 saved_draft 仍一次原 CompileFrozen、标未应用，原 CompilePreview/不可变/Save≠Push 不变。已接入正常静态导出，PM独立原Push形成applied、历史认证/当前不可Compile及saved新认证证明取唯一任务。

- [#1995 新NodeClone](../PM15/workers/node-clone.md)由F05拥有一次原WithTx，source GetTx纯读已有保存行，不调用F01/身份初始化；F21附属GetOrCreateTx在相同tx只为本命令的新Node初始化EmptyDocument/version1。F05以target新envelope、完整独立source Document仅改APIAddress和显式Version2，经原F03/ReplaceService+copyDraftTx调用SaveTx/readback。F03不读源、不初始化、不自动增版；F21旧GetOrCreate和F22原Save/SaveTx独立合同保持，原applied由库中保存行决定。缺行/SQL失败zero result/原cause，全命令rollback；无Client/Binding/Compile/Push写。产品及PM独立完整原消费者亲验已通过：完整四组保值、原Save/Clients已有身份关联、新Controller/browser原Compile、新Node写后SQL全15表/schema零partial/retry。原F03/SaveTx不增版/建行，既有模板/Copy证明复用；完整原件与收口取原Issue #1995/PR #1996。
- [#1997已有配置目标显式整份模板替换](../PM15/workers/node-template-replace.md)由integrating PM15-1997实现并独立亲验：正常Templates明确 `replace_document:true`/最终确认，原一次caller tx读current template/已有target/全部Binding为空，完整独立四组仅APIAddress覆写→原Patch/一次SaveTx/version+1/readback。旧applied指针/immutable revision与Node/独立A-B/身份/账本/Task/snapshot/资源保持；无selector仍原未配置/无applied/全Binding空guard，disabled/空IDs/悬空Binding计存在，缺target404不初始化。最多15 Worker/12 PM路径/完整输入-oracle/新proof模式只取任务；实现与PM本人独立新literal/freshDB-key正常embeddedSPA亲验27阶段通过：确认/Cancel零写→完整替换保原状态→原Save/Clients→同DB/key新Controller/browser两P0Compile、target UPDATE后SQL500原cause/无data/request_id全15表完整schema零partial/显式retry。三Go包完整/REST-page/TS/normalbuild exit0；唯一PR1998及产品/Role/Git/资源终态取Issue1997。无新provider/迁移/CAS/cache或自动SSH/Compile/Push，永久owner保持。

- 原[#1988六类outbound模板](../PM15/workers/outbound-templates.md)已接原GetTx/SaveTx、copyDraftTx/C10-F02仅完整Outbounds追加/Version+1；独立新p2与15表保全证明按未变版本复用。[#1990两P0inbound模板](../PM15/workers/inbound-templates.md)已接同一caller-owned tx读当前template/target和全部target Binding只读占用集合，C12-F01完整独立配置后仅给完整Inbounds追加恰一个，原Patch/GetTx/SaveTx一次Version+1/readback；实现与PM独立新p2亲验已通过，完整15表/schema逐阶段及真实SQL失败零partial见唯一任务。Create/Update只取明确保存源，不初始化，模板更新/删除不回写实例/后来关联；其他组/metadata/身份/历史保持，不改standalone独立事务语义或编译/Push。GET可独立初始化/F08失败不回滚继续披露；身份由用户随后原Clients关联、原CompileFrozen投影，模板不写Binding。

- [#1965保存出站Copy](../PM15/workers/cross-node-outbound-copy.md)复用原同tx `copyDraftTx`：纯GetTx读取最新保存源/目标，原PatchService仅接完整目标Outbounds列表→原GetTx/SaveTx。一次WithTx只改目标Document/version+1/UpdatedAt，缺行不初始化；源及其他组/applied/身份Binding/账本保持。无新provider或standalone保存责任变化，中心保存后仍由原控件独立Save/重开/Compile消费。

- [#1962 跨节点Copy](../PM15/workers/cross-node-inbound-copy.md)增加 `SaveTx(ctx,tx,Draft)`复用原编码/三列UPDATE/readback，只用显式tx。F06在同一事务通过窄adapter调用原F02（GetOrCreate委派GetTx、Save委派SaveTx），缺保存行不创建，Version仍由F02加1。原standalone Save/Patch事务与错误合同保持；Copy独有Draft+Binding原子边界不扩为全局CAS，Profile缺provider保持真实失败。 [#1993 node模板](../PM15/workers/node-templates.md)已接C08-F04新增分支：同caller-owned tx读current template/已有未配置target/全部空Binding，解码完整Document仅明确APIAddress，copyDraftTx传四个完整非nil组→原Patch/SaveTx一次Version+1/readback；保target NodeID/CreatedAt/applied，失败零result/原cause/rollback。原standalone两个repo独立事务及旧两模板单组追加保持，不新增root/provider装配；相关Go实证同caller tx读current template/target/全部Binding、一次SaveTx与save后失败整体rollback，PM独立新p2的38阶段正常SPA/原Save-Clients-新进程身份Compile和SQL500全15表零partial已通过。

- 中心服务持久保存Node配置与修订，UI缓存不是唯一来源；保存返回已保存内容/标识但不更改节点运行配置。
- PM17 保存并向 PM05 提供按 stable ID 对齐的完整 typed inbound/outbound carrier，包括实际 transport/security/advanced 及协议 arm；opaque Profile.Config 不自动成为字段 provider，不发明 profile 覆盖优先级。[普通 VLESS 上游 #2081](../PM05/workers/vless-upstream-draft.md)的显式 id/可选 uint32 level 与原内部 service_uuid 由同一 VLESSConfig 保存、回读并直接交 Frozen/BuildNodeIR，入口 GlobalClient 仍由 PM04 独立提供。PM05 独立正常生产新 DB-key 原 Save/同库新 Controller-browser/完整 Compile 和未改写官方 Core gRPC+TLS marker/错 id 负控已通过，22 表/schema及原状态保全证据见同题。原 Save 三列写入、短事务/版本/applied 与来源含义保持；没有新凭据来源或 schema。
- 本次编译冻结 PM04 普通凭据、绑定与统计身份；同 Tx 由 [RelayReader](../PM11/workers/normal-reality-relay.md)核 link/两端 owned 对象再给 typed Relays。Validation/Preview/Frozen 共用 snapshot→buildInput→BuildNodeIR，BuildController 真实注入，旧三参 caller 保持。Frozen.Relays 沿原不可变 JSON revision 保留；Validate 只读不 Compile/Save/改 applied，HTTP request/response 保持。按实际 inbound/protocol 投影 VLESS `Identity.uuid` 或 HY2 `Identity.hy2_auth`，保持 ClientID；同次 `ClientStatIdentity` 另传 PM06。C09-F08 不含凭据且不是跨 Draft/Client 原子快照，所需读接口由 PM04 提供，不让 compiler 再查 DB。
- 配置/编译输入所属持久记录承载显式 Core type、target version、APIAddress 与 raw patch presence/value（未提供不同于 JSON null）；PM07 Push 固定这些值。API 地址同源交 PM03→PM01 写入 canonical Agent config，不补默认端口、不扩张 PM02 Node patch 字段。
- 向PM07提供本次Push所选的确定配置内容与标识，编译/差异由PM05/PM06提供；已保存目标与节点实际运行标识分开，应用结果不能覆盖未Push的新编辑。
- #1789 applied直接接入采用前向2013迁移：Draft增加 `last_applied_revision`，既有GET/PATCH返回该持久字段。`SetAppliedRevision(ctx,nodeID,revisionID)`同事务核revision归属后仅更新标识，不改Document/version/编辑时间；保存忽略caller该字段且保库内原值。成功证据由PM07本次整体回包判断，失败/unknown不推进；接口/真实链证据见 [PM07 task](../PM07/workers/center-push-1789.md)，唯一产品 [PR #1790](https://github.com/wcyws/xui/pull/1790)。
- Draft/Revision不拥有用户身份、额度账本或部署执行；Traffic策略由PM10独立保存，节点手工配置不反向合并中心。

## 当前状态

C02-F17 已合并于 PR #1294，PM 验收 HEAD `3f220d107a1f5802f92f23fc9111153605645b6f`，adapter tree `8b7f97d1a8a894e22153bbab7fc5d51734840aa9`。任务已收口，Worker 已自然完成归档，任务分支已合并删除。验收命令、三项注入测试的边界和后续生产装配证据见 [F17 task](workers/c02-f17-get-draft-http.md)。PM00 #1296 已接通真实 router/app，merge `cf1a399b`。

F20 [PM独立验收](https://github.com/wcyws/xui/pull/1284#issuecomment-5655362586) fixed `5a0dcb23bf1885ebb86830d44b64fe749cefd8a4`：assigned f96d fresh运行7项TestHandleCompileDraft*、gofmt/diff-check PASS。真实HTTP→F06→生产migration/SQLite/PM04→BuildNodeIR/CompileNode，最终JSON与config等价、真实UUID及Trace精确指针、成功和失败持久不变/reopen、缺Draft零插入、缺Profile真实失败均证明。Worker final与验收adapter树同为 `2c42acb624d4570a015ded961e2a38cd1bcf0233`；final与验收差异仅task文档，无产品变化。日志 `/tmp/xui-pm17-f20-evidence/pm-tests.log`。两产品文件compile.go/compile_test.go；domain drafts/store/既有PATCH/common/router/app/migration不变。

F20 README/task/catalog已随#1284收口，生产preview已由#1286消费。前轮PM/Worker自然结束归档及分支/worktree终态见[tracking最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5655383179)。全局STATUS/archive由Supervisor维护。

F18 / #1277 CLOSED / [#1278 MERGED](https://github.com/wcyws/xui/pull/1278) `99f94bda`；[PM独立验收](https://github.com/wcyws/xui/pull/1278#issuecomment-5654986123) fixed `da9aded44d86689342ee68ad94065bbf993011b8`，5项HTTP测试证明真实保存、版本2至7、RawPatch三态大数、坏输入不写。验收/final/merge adapter树 `bb69302f64c074e02ea19bcc0a78a18da3ffe898`，前轮Role与分支已收口，完整合同和证据见[F18 task](workers/c02-f18-patch-draft-http.md) / [最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5655007804)。该handler已被PM00 #1280实际消费，merge `0ff2f4c795fef5f804ab82dbe89a8a70db9cbe16`；[装配验收](https://github.com/wcyws/xui/pull/1280#issuecomment-5655134613)与[收口](https://github.com/wcyws/xui/issues/17#issuecomment-5655162562)为持久依据。

C10-F02 / #1273 CLOSED / [#1274 MERGED](https://github.com/wcyws/xui/pull/1274) `94515d2c`，[F02 task](workers/c10-f02-patch-draft.md)保留独立验收fixed `e9d8987f`、真实连续patch→reopen及4项测试证据；drafts树 `e6b71099bc899a11d84d4fb820464d992a73c979`。前轮PM/Worker已结束归档，本轮不重新实施。

C10-F03 / #1269 CLOSED / [#1270 MERGED](https://github.com/wcyws/xui/pull/1270)，merge `51b460e3471036dba287cd9c2e0dbba2d4dbdf2f`；完整替换保留caller Version，真实保存与独立验收见 [F03 task](workers/c10-f03-replace-draft.md) 和tracking。旧Worker自然完成并归档；不会重新实施。

[C10-F06 / #1263](workers/c10-f06-compile-preview.md) 与 [PR #1264](https://github.com/wcyws/xui/pull/1264) 已合并收口；固定验收/产品树/生命周期见 task 与 tracking [最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5654355055)。无旧 Active Worker。

已实现 `drafts.NewPreviewService(tx, draftReader, clientReader)` 与 `CompilePreview(ctx,nodeID) (compiler.CompiledNode,error)`；store/drafts 新增 `GetTx(ctx,tx,nodeID)` 纯读。同一 WithTx 读取持久 Document 和 PM04 真实 bindings/GlobalClient，成功结束后按 Enabled/显式 InboundIDs 与实际协议投影，独立统计身份另传，再一次 BuildNodeIR→CompileNode。Core/target/API/patch 来自同次 Document；旧未实现 target 参数依据 #1249/F21 持久同源合同精确化，不引入 override。没有 Profile provider 时保留真实 resolver 引用失败，不捏造 Profile。完整路径/边界/最小验证见 task。

C01-F22 / [#200](https://github.com/wcyws/xui/issues/200) / [PR #1259](https://github.com/wcyws/xui/pull/1259) 已合并收口，独立验收见 [task](workers/c01-f22-save-draft.md) 和 tracking；无旧 Active Worker。

`Save(ctx context.Context, input drafts.Draft) (drafts.Draft,error)` 已实现真实单次 WithTx UPDATE 并读回，保存 caller Version、数据库 CreatedAt 和本次 UpdatedAt；NotFound 不插入，结构/编码失败不改原行，错误零值且保留 cause/不回显 document。RawPatch absent/null/value、大数文本、typed/Core 原值保存；不编译、不补默认或推进 applied。产品仅新增 store/drafts/save.go、save_test.go，repository.go/F21/types/schema/app 均未改。

F21 [#1254](https://github.com/wcyws/xui/pull/1254) 已 MERGED、#196 CLOSED，交付 `storedrafts.NewRepository(db,tx)`、`GetOrCreate(ctx,nodeID) (drafts.Draft,error)` 与生产 migration 2008。实体及 Document 字段、schema/serialization 见 [F21 task](workers/c01-f21-persistent-draft.md)。新建明确未配置空态，无 Core/版本/API/用户/监听默认值；RawPatch 三态与大数文本保持。F21 独立验收及已结束 Role/清理证据留在 task 和 tracking，不恢复旧 Role。

PM05 BuildNodeIR、PM06 CompileNode 已交付。PM04 #1262 已补事务读取，C10-F06 已实际消费；完整替换 service C10-F03 已交付；PATCH的HTTP/app已由#1280装配；preview已由#1286生产装配；PM07 #1789 已接同次冻结/revision的生产Push与独立applied读取，见上述交接。其余 C10 编辑服务及PM03→PM01 同源 Agent writer留后继。F22 保存不推进 applied、不改 PM04/PM10，preview 同样无持久副作用。

## 接口与任务证据

- F22 固定验收 head `7e46aa629e73fa13b779b521c8f0cb8b995fd6a3`、Worker final `eadb0086b22faa37c7303b75087b543c64f1c7c4` 与 merge store/drafts tree 同为 `5f58fe7c9b7e6bc5e98fd02a70ade07103b76025`；真实迁移→创建→保存→reopen、typed/Core/patch、失败保行通过，证据见 [F22 task](workers/c01-f22-save-draft.md) / [PM 验收](https://github.com/wcyws/xui/pull/1259#issuecomment-5653885476)。旧 Role 归档、本轮旧分支已清理，不恢复。
- 六级 stack exact heads/逐级独有提交及base关系见 [F21 task](workers/c01-f21-persistent-draft.md#旧-stack-保全) 和 [tracking保全记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)。F21/F22 保全时 bundle verify complete history，GitHub 与 refs exact；`/tmp/xui-pm17-f21-preservation` 和 `refs/pm17-preserve/pr-*` 保留。#197/#201 分支及后四级不自动 rebase/清理，不称已验收。
- C10-F06 Reference 证据实读 3x-ui `2730e4d` 的 xray.go/setting.go，采用持久配置与中心身份分离、逐入站协议投影，拒绝默认端口/展示身份/资格副作用/healing；详见本次 task。无新 Reference ID、无 pin 变更、无 workaround。

## 下游最小消费示例

C10-F08 直接保存一次编译冻结整体；caller处理两个步骤的错误：

```go
tx := storecore.NewTransactor(db)
repository := storedrafts.NewRepository(db, tx)
preview := drafts.NewPreviewService(tx, repository, storeclients.NewRepository(db, tx))
frozen, err := preview.CompileFrozen(ctx, nodeID)
if err != nil {
    return drafts.NodeRevision{}, err
}
revision, err := drafts.NewRevisionService(repository).CreateRevision(ctx, frozen)
```

C10-F08只生成一次opaque ID并把原ctx/完整frozen交C01-F23，返回真实持久 `NodeRevision{RevisionID,Frozen,CreatedAt}`。repository生成UTC创建时间，完整源/身份/Compiled保留；同源可保存不同ID，重复ID由repository拒绝覆盖。服务不重读/补全/重编译，不保存Draft、推进applied或保存策略/usage。Go返回值可编辑而不改变持久记录；F08自身不提供历史读取/HTTP/Push/Bundle/Apply；GetRevision/Diff已由本轮1837接通。见 [F08 task](workers/c10-f08-create-revision.md) 与 [F23 task](workers/c01-f23-create-revision.md)。

C10-F06 的内部整体入口已供C10-F08 revision及PM07 #1789 Prepare使用，现有compile HTTP仍只消费CompilePreview：

```go
tx := storecore.NewTransactor(db)
preview := drafts.NewPreviewService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
frozen, err := preview.CompileFrozen(ctx, nodeID)
// 成功后 frozen.Draft / Bindings / Clients / Compiled 来自同一次读取与编译。
```

该返回值保留源 Document/version、完整引用身份与 final JSON/maps/Validation/Trace；源 DB 后续编辑不会改变已返回结果。值只在本次调用内固定，不新增可编辑身份存储或缓存。所有失败零整体并保留cause；不初始化/保存/revision ID/applied。C01-F23 typed revision持久化已由本轮#208/#1329交付；C10-F08已生成ID并保存这个整体，见 [F08 task](workers/c10-f08-create-revision.md)。#1789 Push消费整体及同次Validation，不把独立F05/F06重读拼接。旧#209已保全关闭，由本轮#208重新冻结typed范围；[精确合同与证据](workers/c10-f06-frozen-compilation.md)。

C10-F05 校验 service 已由 C02-F19 HTTP handler 消费，PM00 #1323 已生产装配到 BuildController/BuildRouter；#1789 Prepare消费CompileFrozen自带Validation，不独立调用F05，原HTTP校验职责保留：

```go
tx := storecore.NewTransactor(db)
validator := drafts.NewValidationService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
report, err := validator.ValidateDraft(ctx, nodeID)
```

必须已有持久 Draft。服务同一事务读取 Draft/PM04 身份，结束后复用协议投影并调用 BuildNodeIR；成功原样返回 `ir.ValidationReport{Valid,Findings}`，包含 provider 的 warning。配置失败返回 `Valid:false`、首个真实 finding 与原 error；读取/事务等运行失败返回零 report 与原 error。finding 含 severity/code/message/object_id/object_type/path；provider 的 `validation_code` 优先，明确的 inbound_id/outbound_id 薄映射对象，路径保持 provider 的 JSON-ish/UI field 表示。调用者必须处理 error，不能只看 report.Valid；不承诺全部错误聚合。缺 Profile 保留真实 resolver 错误，不编造来源。Xray 校验不运行 CompileNode、不保存/初始化、不推进 applied；模型成功不表示 Core/API/raw patch 或 Push 已通过。sing-box 同次冻结后用原 renderer，非 TLS 保中心固定官方校验；[原 #2271/#2290](../PM07/workers/sing-box-2271.md#普通-raw-tls-已保存草稿目标节点官方校验-2290) 合法普通 RAW TLS 经生产 `ConfigureSingBoxNodeCheck(connectionManager)`，既有 C05-F04 在所选 Node 核已装固定官方 native 程序、将同次编译原字节交其实际校验。真实官方拒绝为 finding/valid=false，未能执行为零 report/503；原签名、旧 caller 不变，私钥/诊断不回传、不保存或应用。Compile/Frozen 仍纯读无 SSH。见 [原 F05 task](workers/c10-f05-validate-draft.md)。

C02-F19 的 caller 装配形状（PM00 #1323 已复用同一 DB/transactor 和 Draft/Client repositories 生产接通）：

```go
validator := drafts.NewValidationService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
mux.Handle("POST /api/v1/nodes/{id}/draft/validate", httpdrafts.NewValidateHandler(validator))
```

请求 `{}`，只读已保存配置。200 common data 为 `ir.ValidationReport`；有配置错误时 `valid:false` 与首个 finding 原样返回，成功 warning 保留。`ok` 表示取得报告，不表示配置通过；无报告的读取/事务故障仍为 common error。直接 `HandleValidateDraft` 保留 provider/writer cause，不回显运行故障文本。接口不改变草稿/初始化/applied/Push；Xray 为原模型、sing-box 按上述同次渲染及官方校验，无额外业务状态，完整 wire 见 [F19 task](workers/c02-f19-validate-draft-http.md)。

F01 已由 C02-F17/#1294 消费，PM00 #1296 已接通 GET 的真实 HTTP/router/app：

```go
tx := storecore.NewTransactor(db)
reader := drafts.NewGetService(
    storedrafts.NewRepository(db, tx),
    clients.NewNodeClientListReader(storeclients.NewRepository(db, tx)),
)
view, err := reader.GetOrCreateDraft(ctx, nodeID)
```

`db` 由caller迁移和持有。`DraftView`仅 `Draft drafts.Draft`（JSON `draft`）与 `NodeClients []clients.NodeClientView`（JSON `node_clients`）；嵌套身份复用PM04原字段/顺序，不包含协议凭据。编辑保存使用 `view.Draft`；NodeClients只读、不进入Document。F21缺行创建version1未配置空态，已有配置/version/时间原样；其后F08读取失败返回零view和原error，已经提交的初始化保留。无跨调用原子性或编译/Push快照承诺，不调用Save或推进applied。完整合同及最小验证见[F01 task](workers/c10-f01-get-or-create-draft.md)。

F20 已由PM00 #1286在真实Controller中接线：

```go
tx := storecore.NewTransactor(db)
preview := drafts.NewPreviewService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
mux.Handle("POST /api/v1/nodes/{id}/draft/compile", httpdrafts.NewCompileHandler(preview))
```

PM00 #1286已在Services注入 `httpdrafts.DraftCompiler`，BuildController用同一已迁移DB/transactor构造preview，BuildRouter注册上述method/path。handler本身不创建依赖。请求body `{}`；common.DecodeJSON解码空结构，unknown字段与null依既有decoder接受但不成为override；空body/错误类型/尾随值400。成功200 common envelope的data保留全部12项CompiledNode，顶层snake_case，`json`为最终JSON对象（RawMessage）、其余嵌套结构按provider原值；包含真实config/maps/warnings/validation/trace。错误沿common映射且直接方法保留cause，不增加API_DRAFT_COMPILE错误码。真实HTTP/DB验证及自然收口见[F20 task](workers/c02-f20-compile-draft-http.md)。

F18 HTTP adapter 已由 PM00 #1280 在真实Controller中接线：

```go
repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
patcher := drafts.NewPatchService(repository)
handler := httpdrafts.NewPatchHandler(patcher)
mux.Handle("PATCH /api/v1/nodes/{id}/draft", handler)
```

`httpdrafts` 为 `internal/controller/httpapi/drafts`。PM00 #1280已在 `httpapi.Services` 注入 `DraftPatcher`，在 `BuildController` 使用已迁移的同一DB和现有transactor构造repository/service，在 `BuildRouter` 注册上述method/path。handler不会创建repository或数据库；真实Controller HTTP保存与reopen由该PR独立验收。

body例：`{"outbounds":[],"raw_patch":{"present":true,"value":null}}`；其他两组保留，`[]`清空出站，raw patch明确为JSON null。移除raw patch用 `{"raw_patch":{"present":false,"value":null}}`；省略raw_patch保留原组。成功data为真实 `drafts.Draft`，snake_case字段与typed Document保持一致；空body错误，空对象则保存递增。四组null拒绝，未知字段按既有adapter忽略而不修改身份/策略/版本。详细错误/版本/事务边界见[F18 task](workers/c02-f18-patch-draft-http.md)。


局部编辑保存：

```go
tx := storecore.NewTransactor(db)
repository := storedrafts.NewRepository(db, tx)
patcher := drafts.NewPatchService(repository)
saved, err := patcher.PatchDraft(ctx, targetNodeID, drafts.Patch{
    Outbounds: &editedOutbounds,
})
```

`db` 为已完成真实Controller migration的数据库；caller明确提供目标和编辑后的完整typed outbound列表。其余Inbounds/Core/RawPatch保持已保存值，F02读取版本后加一并持久返回；指向空列表可清空，nil字段保留。Core与RawPatch同样按完整字段组显式替换。Patch无Version/Schema/Traffic Policy/Quota/PM04身份字段；F18/#1280已把该service接入真实Controller HTTP；保存不发Push，独立Push入口见PM07 #1789。F21缺行初始化为1，本次patch保存为2；空Patch仍递增。两个repo调用各自事务，无跨调用原子性/CAS或并发合并保证。

完整替换保存：

```go
tx := storecore.NewTransactor(db)
repository := storedrafts.NewRepository(db, tx)
replace := drafts.NewReplaceService(repository)
saved, err := replace.ReplaceDraft(ctx, drafts.Draft{
    NodeID: targetNodeID, Version: version, Document: document,
})
```

`db` 为已迁移的真实 Controller DB，目标 Draft 必须已存在；需要初始化时由 caller 显式调用 GetOrCreate。caller 决定目标 NodeID/Version，Document 整份替换；返回数据库实际值，missing 返回 NotFound。C08-F05/C10-F04 的原 caller 接入责任保持，不由本 provider 片实现。[#2239 C27-F06](../PM14/workers/draft-json-import.md)已在原同库 WithTx 中以 GetTx 读既有目标，显式提供目标当前 Version+1 和完整 source.Document，经原 F03 的 importDraftTx.Save→SaveTx 一次保存/读回；不初始化或恢复源 metadata，保目标 CreatedAt/applied，UpdatedAt 仍由数据库生成。原 standalone/provider 合同不变。基础 schema 可保存尚未可编译的编辑，实际编译检查仍由预览承担。

既有编译预览：

```go
tx := storecore.NewTransactor(db)
preview := drafts.NewPreviewService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
compiled, err := preview.CompilePreview(ctx, nodeID)
```

`db` 为已完成真实 app migration 的同一 Controller DB。Draft 必须已由 GetOrCreate/Save 配置；目标/Core/API/patch 从保存值读取。接口返回完整 `compiler.CompiledNode`，无外部 Profile provider 时传播真实引用错误。此示例是可用的 repository 配套形状；F20消费该service，preview生产router/app已由PM00 #1286接入。

## Client 身份更新的现消费者

[#1833](../PM04/workers/client-identity-update.md#pm独立验收与交付)只新增 PM04 同库身份更新及 Clients 入口。现 CompilePreview 原 GetTx/ListBindingsByNodeTx 短事务读取更新后的 VLESSUUID/HY2Auth，仍使用稳定 ClientID/XrayUserStatIdentity 生成 maps；本题没有修改 Compiler/Push 源码。中心保存不改 Draft/applied、Binding/A/B 或原历史快照；只有用户原显式 Push 才改变 Node 配置。
