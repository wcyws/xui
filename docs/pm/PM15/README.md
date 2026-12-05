# PM15 — Reuse, Static Export & Template Repository

## 当前任务

[#2375 管理员反馈](https://github.com/wcyws/xui/issues/2375)覆盖克隆到新目标、中心编辑与显式下发，以及用户、模板、证书、自存命令等表单的可编辑默认值和灰色示例。PM15 负责集成，PM16 负责节点接入、SSH 凭据、系统宿主页及公共样式。同版绿联发行由 [#2373](https://github.com/wcyws/xui/issues/2373) 办理。

| 管理员操作 | 成果与实测范围 |
| --- | --- |
| 节点清单选源克隆 → 新目标完成接入 → 编辑草稿、保存重开 → 审核并明确下发 | [克隆合同](workers/clone-apply-2378.md)及 [#2380](https://github.com/wcyws/xui/pull/2380) 在其版本验证 Xray 新目标运行修订，原源保全。sing-box 原生配置不在该克隆范围。发行版需重新核已获管理资格目标的入口及实际运行。 |
| 用户清单创建 → 保存 → 重开编辑及绑定 | [用户表单](workers/client-form-2381.md)与 [#2382](https://github.com/wcyws/xui/pull/2382) 验证桌面和手机的默认值、认证遮盖、稳定身份及编译对应。 |
| 配置模板选来源和成员 → 选目标、手改、保存 → 回到目标草稿 | [模板与入站](workers/template-forms-2383.md)与 [#2384](https://github.com/wcyws/xui/pull/2384) 验证来源、标签、端口和实际中心写入；组合版未接入目标会转到接入办理。 |
| 证书清单按节点或主机名新建 → 保存后查看设置；系统维护不选节点 → 自存命令建改重开；用户详情 → B 额度与周期 → 明确保存并重开 | [三处专用表单](workers/ordinary-forms-2387.md)与 [#2388](https://github.com/wcyws/xui/pull/2388) 记录实际来源、旧数据、两宽嵌入版及核库。签发、执行命令由管理员另行发起。B 保存遵循原绑定资格和同步合同。 |

部署和统计的现有选择、日期与批量按[实际盘点](https://github.com/wcyws/xui/issues/2375#issuecomment-7428221202)交给同版验证。

## 当前能力

[#2232 HY2 mkcp-legacy UDP FinalMask](workers/hy2-mkcp-legacy-native.md)已经接入原同次Clients native JSON/ZIP，保完整原数组/值、来源、历史身份和当前资格。真实SQLite/HTTP及PM自有封存的一次VM23完整Save/重开/两14字段Compile/唯一Push六阶段applied/官方Core原Blob与ZIP第二文件双向/AES负控恢复/Y-历史X链已独验，PM最终产品审查合格；原失败/封存、固定及对比Reference按版保留。PM负责最终产品review、原PR合并与唯一W验收，SUP核完整PM交付并接受PM，实际产品/Role生命周期见[原Issue](https://github.com/wcyws/xui/issues/2232)和消息箱；VM23已由SUP接回，writer=null。完整合同、原件及证据取原Task。[计划与领域边界](PLAN.md)

VLESS 有序 TCP mask 已接通正常 FinalMask Save、显式 Push 与 Clients 原 Blob/ZIP。原 native `xray_json` 保同次 PreparedEndpoint 内 Sudoku/header-custom 的完整顺序、重复和原值，来源、历史认证与当前资格沿原合同。固定 Core 的 RAW/TLS 有效阶段和 PM 精确头 WS/TLS 整场各有原件。[产品合同与独验证据 #2230](workers/vless-tcp-mask-chain-native.md) · [当前计划](PLAN.md)

### HY2 有序 UDP mask #2228

同次 Clients native/ZIP 支持合法 HY2 有序 UDP mask 组合，保完整数组、重复和多层 standalone，按固定 Core 的既有叶规则及 Sudoku 末位约束判定。原有来源、资格及 raw/Base64 格式限制保持。Lichen 与 integrating PM 独立 Garnet 以不同预封输入完成正常 Save、重开 Compile、显式 Push、原文件与 ZIP 消费及错序恢复。[合同、验收与收口](workers/hy2-udp-mask-chain-native.md)

## 逐入口监测的原导出消费者 #2056

PM09执行时经app adapter调用原C24-F09，固定applied/xray_json、单selection及本地SOCKS端口；F01当前Binding/B/A与历史源认证、F06 native限制及来源诊断保持，不另编协议。GET卡片和选择不调用含SSH观察的exporter；结果只存安全来源revision，不存artifact/认证。完整[消费合同](../PM09/workers/node-health-probe.md)不扩大原导出支持矩阵。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Template/Clone/Copy、Template Repository、分享链接、静态订阅和导出 REST。

## 边界

**负责：**
- `internal/controller/templates`
- `internal/controller/export`
- `internal/controller/httpapi/templates`
- `internal/controller/httpapi/export`
- `internal/controller/store/templates`
- `migrations/controller/templates`

**不负责：**
- 公网订阅服务
- 模板自动覆盖节点
- Xray 字段事实定义

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM02 node inventory
- PM04 client contract; PM17 draft contract
- PM05 protocol model

**主要交付：**
- 实现 Template/Clone/Copy、Template Repository、分享链接、静态订阅和导出 REST。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Template 与复制复用** — C08-F01, C08-F02, C08-F03, C08-F04, C08-F05, C08-F06, C08-F07, C08-F08, C08-F09, C08-F10, C08-F11
2. **静态链接/订阅导出** — C24-F01, C24-F02, C24-F03, C24-F04, C24-F05, C24-F06, C24-F07, C24-F08, C24-F09
3. **Template Repository** — C01-F40, C01-F41, C01-F42, C01-F43, C01-F44
4. **REST adapters** — C02-F16, C02-F55, C02-F59, C02-F60, C02-F61, C02-F62, C02-F63, C02-F64

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 5 | C01-F40, C01-F41, C01-F42, C01-F43, C01-F44 |
| C02 | 8 | C02-F16, C02-F55, C02-F59, C02-F60, C02-F61, C02-F62, C02-F63, C02-F64 |
| C08 | 11 | C08-F01, C08-F02, C08-F03, C08-F04, C08-F05, C08-F06, C08-F07, C08-F08, C08-F09, C08-F10, C08-F11 |
| C24 | 9 | C24-F01, C24-F02, C24-F03, C24-F04, C24-F05, C24-F06, C24-F07, C24-F08, C24-F09 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM02 node inventory
- PM04 client contract; PM17 draft contract
- PM05 protocol model

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 分享链接与导出 | `MHSanaei/3x-ui` | VLESS/HY2 链接和交互 |
| 模板/节点/配置关系 | `remnawave/panel` | 观察对象关系；不建立公网订阅 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `C01-F40` — `TemplateRepo.Create(ctx, template)`（本六类模板已接线，见当前状态）
2. `C08-F01` — `CreateTemplate(ctx, input)`（三类型已交；当前显式整份替换取#1997完整任务）
3. `C24-F01` — `BuildClientEndpoints(ctx, request)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- [#2204 已有 TLS 域名绑定消费](../PM12/workers/hostname-binding.md)在原 Selection 增加明确 `endpoint_source=hostname_binding`：公开地址/SNI只来自同一次所选 saved Frozen 或 immutable applied Frozen.Draft，认证与限制仍原 final/member；省略/manual继续手填，公开端口始终明确。缺旧绑定不借当前保存值，原 raw/Base64/native/ZIP/Blob 与高级 unsupported 边界保持，integrating PM12 负责完整结果。 [#2291 普通 sing-box RAW TLS](../PM07/workers/sing-box-2271.md#普通-raw-tls-所选身份静态客户端下载-2291) 在原同一 PreparedEndpoint 识别该合法 native TLS 形态，沿相同 hostname/手填及信任输入/原文件消费，永久 owner 与原资格/来源不变。
- 模板/复制写入中心持久配置，不自动覆盖运行节点；生效须由PM07显式Push。
- 静态导出明确其中心配置/实际生效来源，不能把尚未Push或应用失败的配置当作已运行；复用PM04全局Client身份，用户B不按节点重新分配额度。
- 导出/模板不拥有账本、节点部署或限额执行，仍保持静态/LAN范围。

## 当前状态

[#2226 HY2 单 UDP header-custom](workers/hy2-udp-header-custom-native.md)已按固定版经真实 Save、Compile、显式 Push、Clients 原 Blob 及同次两 Client ZIP 双向消费。独立 Alder/Rowan、原失败和保管入口见原任务。产品 [PR #2227](https://github.com/wcyws/xui/pull/2227) 已合，原 Issue 及 PM/Worker 已收口，按已验版本复用。

[#2171 既有 VLESS Encryption 静态导出与真实消费](workers/vless-encryption-export.md#pm-独立验收结果)已接通所选 final decryption → 公开 encryption → 原 URI/native/Base64/ZIP/Clients Blob，保 none、原身份/限制与 immutable applied。唯一 Worker 先证两认证的官方 Core 握手/负控，再交正常生产材料；integrating PM15-2171 完整审产品与材料，以派前不同 Juniper/X25519/26.9.9、Saffron/ML-KEM768/26.7.28 输入和完整 native oracle、新 DB-key/profile 自构建亲跑通过。正常 Save/Compile/完整 Binding/显式 Push succeeded、原 Blob 握手及仅换公钥失败/恢复成功、applied X 与 Save-only Y/同库新 Controller-browser、各格式字节和当前 Binding 阻断均闭合；每组 13 次导出零持久写，原 poll 独立写分开记录。授权 current 与三 catalog 行同唯一 [PR2172](https://github.com/wcyws/xui/pull/2172)集成，精确产品 head/merge、Worker 验收归档和原件保全 owner 取该任务、Issue #2171 与原消息箱。没有新监测执行、宿主 systemd 或公网信任声明；#2165/#2168 保持原接受结果。

已交 [#2121 普通 VLESS 整份 node 配置复用](workers/vless-node-reuse.md)：完整保存 Document 含 RAW/XHTTP/WS/gRPC matching，经 node 模板 CRUD/current、原未配置实例化/最终确认全 Binding 空整份替换和正常 Nodes 新 Clone 复用；只明确 APIAddress 覆写。替换保目标 A，Clone 只源 quota/mode、不带 fixed/recent 计划；Clone REST 精确四键/reset_policy:null 消费与实际 provider 对齐。唯一 detached Sol/high Worker 已交，PM 完整审 spec/provider/固定 Reference/最终产品与全部材料，以派前不同十一完整 Document/八 full12 literal/本人新 DB-key 首次正常 embedded SPA 独立亲跑通过，原二十二封存文件/作者/key 零修订。source Save/current/旧实例与 Delete 保全、三目标原控件独立 Save/新 PID-profile 四 matching-rich download 回读、15 次完整十二字段 Compile/显式 ID 路由和 46 schema/22 表54行4 BLOB 保全闭合，原三事务/身份/其余状态保持。三产品路径、定向验证、十四行八字段 current/catalog、精确 review/merge/Worker 验收及必要原件映射只取完整任务、[Issue2121](https://github.com/wcyws/xui/issues/2121)/[PR2122](https://github.com/wcyws/xui/pull/2122)和原消息箱；旧成果按未变版复用。

已交 [#2119 普通 VLESS 单出站模板](workers/vless-outbound-templates.md)。正常 Templates 从保存 RAW/XHTTP/WS/gRPC matching 建立独立 current snapshot，完整 CRUD、三独立目标引用及原一次 Tx/target Patch-Save 实例化；source Save不追随、显式 Update/Delete不改旧实例。单出站 gate 与普通 reader/pure matching一致，原六保持；该 #2119 历史时点 shared nodeProtocols/整份模板/NodeClone 为两inbound/六outbound；当前增量由下列 #2121 承接。七产品/六定向测试及原生产材料已交，PM以派前不同Juniper/Marigold/Opal/Saffron/Larch、12完整Document/9份full12 literal/5snapshot和本人新DB-key首次正常embedded SPA亲验通过，原30文件/source/seal零修订。四matching实例、source Save不追随/stale→显式Update current-v2/旧实例及Delete保全、原控件独立Save/同DB-key新PID-profile六实例回读、10次完整十二字段Compile及显式ID路由、两directHTTP失败与两真实UI冲突/写后rollback全部闭合；46schema/22表49行7BLOB和非零独立A-B/身份历史/key保持。完整输入、材料、验收和精确PR/Role/资源事实只取该任务与原Issue。

已交 [#2117 普通 VLESS 保存源跨节点完整 Copy](workers/cross-node-vless-outbound-copy.md)：正常 Xray 页面从保存源 RAW/XHTTP/WS/gRPC matching，显式另 Node/新 tag/三目标引用，原一次 Tx→完整 pure carrier→原 target Patch/Save。下载一层引用独立目标 ID→精确 tag并保目标 dangling tag，普通id/level/全部nested carrier独立、源local/全库独立状态保持。该版本的普通模板六gate是历史时点，本次仅单出站模板扩展；内部Relay/默认Freedom集合/Core/网络/Push边界保持。

五产品/八定向测试范围及必要十六文档已按合同接通，唯一正式 Worker 交完整参数化材料并自然结束。PM 已独立审完整 spec/provider/diff/全部 source-input-assertion，以派前 Iris/Nectar/Quartz/Topaz/Cobalt、9完整 Document/7 full12 literal、新 DB-key 首次正常生产亲跑通过，原预期零修订。四 Copy/三不同引用、原目标控件独立 Save、新 PID/profile 全本次控件/完整 Compile/显式 ID 路由、下载失败/冲突/真实写后 rollback 及全46schema/22表45行3BLOB和非零独立 A-B 保全闭合；focused Go/HTTP/component/REST/Page/正常build通过。精确 review/merge、验收归档与资源事实只取[本任务](workers/cross-node-vless-outbound-copy.md#pm-独立验收与交付)、[Issue #2117](https://github.com/wcyws/xui/issues/2117)、[PR #2118](https://github.com/wcyws/xui/pull/2118)及原消息箱。

原 [#1965 六类跨节点出站 Copy](workers/cross-node-outbound-copy.md) 的完整未变业务/原保存链复用，旧六类证明只属历史版本，普通 VLESS 本次扩展不以白名单代替完整复制。已交 [#1997 显式整份模板替换](workers/node-template-replace.md)、[#1995 新 NodeClone](workers/node-clone.md)、[#1993 完整 node 模板](workers/node-templates.md)、[#1990 两 P0 inbound](workers/inbound-templates.md)、[#1988 六 outbound](workers/outbound-templates.md)、[#1962 两 P0 inbound Copy](workers/cross-node-inbound-copy.md) 按原合同与稳定映射复用，accepted不恢复。模板和 NodeClone 原事务/状态边界保留，普通 VLESS 资格由 #2121 接续；有 Binding 覆盖/合并及含内部出站的整份拓扑复用仍受限，后者须由 PM11/PM15 按真实新 link/两端身份与保存目标判断；正常 Relay Create/Update/顺序部署已由 #2143 接通。默认 Freedom 集合旧意图没有当前独立 consumer，现显式创建/入口 ID 映射与完整 Document 复用已表达当前结果，仍不补 Freedom、不自动路由或重排；不宣称全模板/全 NodeClone 完成。

历史 #1997 PR1998及81必要Worker原件+原manifest82项37218084bytes在 `.local/role-resources/pm15-node-template-replace-1997/worker/`；#1995 PR1996原Worker94/37604613bytes与pm124/38497879bytes、#1993 163/20095113及closure11/53133、cleanup107 reuse101/new6/96376、#1990/#1988final202及原DB-key/normalbinary保持，精确来源取各任务/Issue。原 [#1986 多 Client ZIP](workers/all-clients-export.md)、[#1984 native](workers/xray-client-json.md)、[#1982 Base64](workers/subscription-file-import.md)、[#1980 transport](workers/vless-transport-links.md)、[#1978 raw](workers/static-links.md) 的正确源/身份/消费者/原件与未变证明保持，PM134/Worker169映射只读复用。

PM独占产品集成/返修/独立亲验/review-merge/current/catalog和Worker子链收口；同PR必要文档、完整能力、Worker自然终态/验收/archive/原件映射/精确干净树回收后才delivered并自然final，PM自身tree/branch留Supervisor。原#2115/#2113/#2111/#2109/#2107 own-null/r2/失败证据及六Sockopt、c002/PM17/old-stack/其它refs与trees保持，不改治理/memory、不全局prune；仅归档pending独立待办。

## 接口与任务证据

- [#2171 唯一 VLESS Encryption 导出合同](workers/vless-encryption-export.md)：最终来源公开派生、默认 client profile、原文件真实消费与来源隔离，派前独立输入/最小材料/精确路径和新本地资源边界。

- [#2121 唯一普通 VLESS 整份复用合同](workers/vless-node-reuse.md)：node current/两原目标分支/新 NodeClone、完整配置及内部引用保值、独立 A 边界与原 controls-Save/重开-full12 消费；PM 派前独立输入封存，具体实现/亲验与生命周期按实际记录。

- [#2119 唯一普通 VLESS 单出站模板合同](workers/vless-outbound-templates.md)：原完整 CRUD/current/单Tx/独立实例化、普通shape与三目标引用、派前独立输入/完整Document-full12及同DB-key新PID-profile/原控件/全库保全；实现和PM首次独立正常生产亲验已通过，精确收口取本任务/Issue。
- [#2117 唯一普通 VLESS 跨节点 Copy合同](workers/cross-node-vless-outbound-copy.md)：完整typed深复制、三引用/optional wire/presence、原一次目标保存、正常控件与独立新literal/全库保全；当前工作与最终证据仅此任务。
- [#1997 唯一显式整份替换合同](workers/node-template-replace.md)：严格selector/原guard、同tx全Binding只读与四组Patch、正常确认、完整新输入/oracle/最小材料；完整实现与PM独立27阶段亲验、三Go包/REST-page/TS/normalbuild已通过；精确产品/Role/Git资源收口取Issue1997/PR1998。
- [#1995 唯一新NodeClone合同](workers/node-clone.md)：完整请求/结果、同caller tx原记录-F21-F03及独立A、正常Nodes与原消费者、tracked输入/oracle/实际命令；有界实现及PM独立26阶段亲验已通过，精确收口取原Issue/PR。
- [#1993 唯一整份 node 模板合同](workers/node-templates.md)：第三互斥 arm/完整四组/未配置 target/只明确 APIAddress、原 Save/Clients/新 Controller-browser Compile 与完整 caller input/oracle/实际命令；完整产品及 PM 新 p2 的38阶段生产亲验已通过，实际输入/命令/证据与剩余能力边界取该任务。
- [#1990 唯一两P0入站模板合同](workers/inbound-templates.md)：新inbound schema/strict arm、安全view、同tx只读Binding/深副本/原Patch，原Save/Clients关联/新Controller-browser Compile及最小可运行亲验；实现与PM独立新p2亲验已通过，精确输入/命令、全表比较及运行限制取该任务。
- [#1988 唯一六类模板合同与独立亲验](workers/outbound-templates.md)：真实 CRUD/当前快照/同tx显式实例化、正常页面与原表单Save/重开Compile、旧候选承接与可运行材料；实现和PM独立新p2亲验已通过，精确产品/Role/资源终态取#1988。
- [#1986 唯一集合/ZIP合同与独立亲验路径](workers/all-clients-export.md)：逐项原F09、完整原结果/文件字节、正常Clients临时集合与同次ZIP Blob、两真实不同认证Client及解出原文件消费；实现与PM独立新p2亲验已通过，精确合并/资源终态取#1986。
- [#1984 唯一native合同与PM亲验路径](workers/xray-client-json.md)：显式本地端口、完整配置例子、受限URI到native映射、pin信任差异及原Blob固定Core两marker；实现及PM独立新p2两marker已通过，精确产品与Role资源终态取原Issue。
- [#1982 唯一文件导入合同与 PM 亲验路径](workers/subscription-file-import.md)：整份原列表 Base64、同次 Blob/原 AddBatchServers/持久 Profiles/代表 VLESS marker、精确单写范围与消费者原局限；完整实现和PM独立亲验已通过，精确产品/Role/Git终态取#1982。
- [#1980 唯一 transport 合同与亲验路径](workers/vless-transport-links.md)：WS/gRPC/XHTTP final 字段、extra 优先级、TrimEx/local tuning 与 PM 独立同 Blob/固定原 consumer 三 marker 证明；原始材料和精确生命周期见任务及 Issue。
- [#1978唯一合同与PM独立亲验](workers/static-links.md)：raw DTO/历史source/当前限制/URI子集、同一文件两真实客户端消费、只读trace与必要来源反证；精确生命周期在原Issue。
- [#1965历史六类合同、Worker材料与PM亲验](workers/cross-node-outbound-copy.md)：严格四string wire、完整carrier/目标引用与保留集合、原Tx保存/真实Web消费和最小证明；唯一产品PR及生命周期精确事实在原Issue。
- [#1962已交合同与PM验收](workers/cross-node-inbound-copy.md)：旧入站Copy/身份Binding的有效合同与稳定证据。
- [本人Reference实读](REFERENCE_NOTES.md)、[当前计划与完成边界](PLAN.md)。产品提交、PR Ready、PM产品亲验和Role/Git资源终态分别取证。
