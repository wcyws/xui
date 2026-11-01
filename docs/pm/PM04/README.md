# PM04 — Clients, Node Bindings & Repositories

- 建议波次：Wave 2
- 范围规模：28 个 Function ID / 74 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现全局 Client、节点绑定及 Client Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/clients`
- `internal/controller/httpapi/clients`
- `internal/controller/store/clients`
- `migrations/controller/clients`

**不负责：**
- Draft/Revision 生命周期
- Xray JSON 编译
- Traffic Policy/Quota 的保存、额度/到期/reset 生命周期
- C09-F07 当前绑定与已入账 lifetime 只读视图（归 PM10；本 PM 保留 C01-F19 provider）
- Node 本地配额执行

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM05 client identity field contract

**主要交付：**
- 实现全局 Client、节点绑定及 Client Repository/REST adapters。
- Client Binding 只维护 ClientRef、Inbound 关联和 enabled 等非 Traffic 字段；quota/expiry/reset 的执行请求必须交给 PM10，PM04 不把这些字段写入 Draft。`C09-F09` 只构造 reset request DTO，不执行 reset。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Client/Binding Repository** — C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20
2. **Client 与节点绑定服务** — C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12
3. **Client REST adapters** — C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 10 | C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20 |
| C02 | 7 | C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31 |
| C09 | 11 | C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM05 client identity field contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

领域参考 [Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md) 与 [1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md) 提供固定commit、文件与采用/拒绝理由；按具体接口问题精读，不照搬商业模型或通信拓扑。

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Client/Node/Binding | `remnawave/panel` | 观察多节点 Client 关系 |
| Client 字段与交互 | `MHSanaei/3x-ui` | 观察常用字段和管理交互 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- [#1962 跨节点入站Copy](../PM15/workers/cross-node-inbound-copy.md)新增 `UpsertBindingTx(ctx,tx,binding)`供原F04的transaction-bound adapter消费。原standalone完整upsert、校验/回调/时间/error保持；成员合并属于PM15 F08，保目标既有关联/Enabled/CreatedAt，仅新Binding显式bool。全局身份与B不复制；全部写入由F06同库事务提交。[#1990配置模板](../PM15/workers/inbound-templates.md)已接C08-F04同tx仅消费现ListBindingsByNodeTx全部target Binding占用集合，含disabled/悬空，避新ID意外激活原关联；不读源成员/GlobalClient或调用writer，既有身份/Binding原状态不变。用户随后原Clients显式关联已有GlobalClient，原Compile投影真实UUID/HY2Auth/stat；实现与PM独立新p2的占用集合保全/原Clients关联和新进程Compile亲验已通过，永久owner及原写侧语义不变。 [#1993 node模板](../PM15/workers/node-templates.md)已接F04在同tx只读全部target Binding并要求整个集合为空；disabled/空InboundIDs/悬空记录仍计存在，不能过滤、清除或合并。无source成员/GlobalClient读取或Binding writer，实例后仍原Clients显式关联已有身份/原Compile投影；reader及永久owner/原写侧不变；PM独立新p2已验证空配置但disabled/空IDs Binding真实409零写、原Clients显式关联两个P0 ID/enabled与同DB-key新Controller/browser原Compile消费真实UUID/HY2Auth/stat，完整38阶段15表含snapshot保全通过。

- 一个全局 Client身份可绑定多个节点；Binding只负责 Client/Inbound关联与启用状态，用户 B总额度按全局 Client跨节点累计，不能复制为每节点独立额度。
- PM10唯一拥有额度、到期、reset及账本副作用；PM04向 PM10提供稳定全局身份与节点关联只读视图。`C09-F09`只构造请求，不执行 reset。 [#2050 B fixed](../PM10/workers/client-b-auto-cycle.md)在 F03/附属 F08 取得同库写权后消费原 GetTx 核当前真实身份；GetTx 使用 supplied tx，无自有事务/DB lifecycle。删除后保留的 policy/ledger/history 不作为中央候选，不改身份/Binding 删除本义。
- C09-F07 的当前绑定 + 已入账 lifetime 只读组合已按 [#1419](https://github.com/wcyws/xui/issues/1419) 转属 PM10；本领域 C01-F19 只提供完整 Binding，不解释 B 账本或节点运行状态。
- 保存 Client/Binding不隐式改写节点运行配置；配置相关变更经中心持久化与明确 Push生效，运行限制同步由 PM10合同定义。
- [#1978静态导出消费](../PM15/workers/static-links.md)已接通读取当前真实 Client 与完整 persisted Binding，但 applied 链接认证来自原不可变 Frozen 的最终所选成员；当前身份只作变化诊断，不覆盖历史。Binding present/enabled/所选 IDs 与当前中心 B 是独立限制，原源成员不能覆盖当前开关。saved_draft 才经原 CompileFrozen 使用当前身份并标未应用；不调用身份/Binding setter，不把 lifetime 水位或当前 B=true 当 Node 执行。正常同库/历史身份与saved新认证的PM独立证明取唯一任务。

## 当前状态

[#2218 单节点既有 Binding 局部编辑](workers/node-client-binding-patch.md)由唯一 integrating PM04-2218 冻结：已有 exact pair 的两字段 presence PATCH，false/[]有效、遗漏保留、缺行不建；只保存启停不受旧引用阻断，原完整 assign/解绑保留。实际 capi/thread `01a19612-bd2b-7ce2-b120-c77ae98e1dfe`、`gpt-6.1-sol/max`、never/full、assigned/branch/base及非 fork 持久首 turn/列表已核。本人完整实读适用产品/架构/合同/provider/consumer/固定-fresh Reference，框架2219已实际合入 `fefdc4e0` 无冲突；现场3475交清，PM不同Cobalt输入/预期/key先封存。同事务现provider的真实SQLite探针已验保旧数组/CreatedAt和写后失败回滚，尚不代表产品通过；唯一Worker W04-binding-patch-2218/#2220已从ca24d426 detached创建，原线程目录反证3482经本人恢复，当前新turn实际assigned/Sol-high/never-full已核；PM当前新turn默认pwd及turn-context亦恢复，旧额度403保持failed。PM已亲读新事务/路由/Clients与API实现及必要Go测试，八个Function目录行与十个适用双镜像/两调用边对齐；W阶段router-SQLite日志与首正常Compile500原响应/cause已亲读并保全。W正常完整链与PM集成/SPA/重启/完整Compile/Push/Core链未验；原W已3494恢复现场、停新增并登记同任务交接，原HEAD/源码/三失败根保全，可靠PM继任承接原唯一W控制与未决。本能力完整目标保持；本任于2026-11-01T09:52Z因正常材料/判断链增长与上下文可靠性不足选择原任务auto交接，原派后续任理由失效，未报产品delivered/accepted。原三字段、最后安全状态、唯一W/现场顺序owner、已读缺项及具体下一接续点取Task最高current所指 `.local/binding-patch/handover3493.md` 和本树 `startup.json`；checkpoint非审批，W仅归本PM，领域/current/catalog单写，#2217框架不争写。

[#1852 指定 Node 解除 Client Binding](workers/client-unassign-workspace.md#pm独立验收与交付)接通完整 `/clients` 实际Client/Node确认→单条精确持久DELETE→真实单Node report及同库重开→原Compiler仅该Node排除→原显式Push移除远端。全局身份/凭据、其他关联、Draft/version/applied、A/B/资格与全部账本历史保持，disabled/空Binding可解除，无自动SSH/F12/Task/Push。PM独立正常嵌入SPA/SQLite与两真实官方Core已验取消零请求、实际SQL500保输入、14表只少目标Binding、重开、Push前可用后拒绝且另一Node同身份/目标其他Client可用；隔离服务管理与预备输入见任务。唯一正式Worker Sol/high自然交付，PM独占集成/验收/合并/收口；具体启动、唯一PR与Role/resource终态取 [Issue1852](https://github.com/wcyws/xui/issues/1852) / [tracking830](https://github.com/wcyws/xui/issues/830)。不计完整C29-F08或partial。

[全局 Client 删除 #1835](workers/client-delete-workspace.md#pm独立验收与交付)已接通真实网页明确目标/确认→同库原子身份及全部 Binding 删除→实际节点范围→原 Compiler 与显式 Push。bodyless DELETE返回真实 DeleteReport，含disabled、空Binding空数组，缺失404、失败不半删；保留其他身份/Binding、Draft、A/B与全部历史，无自动Push/F12/Task。PM独立亲验正常Controller嵌入SPA/SQLite真实失败、网页保输入、同库进程/页面重开及原Compiler/显式Push前可用后拒绝且其他身份可用；system-manager隔离边界见任务。永久owner不变，不计完整C29-F08，唯一产品与正式Worker最终生命周期取1835/tracking830。

[#1833 Client 身份编辑](workers/client-identity-update.md)由 integrating PM04 同唯一产品 PR 承担：真实四字段中心保存、完整 Binding 节点待显式 Push、原 Compiler/Push 消费，稳定 ID/stat/创建时间及全部账本保持。当前合同与单写者见任务，[当前计划](PLAN.md)仅保存能力边界；正式 Worker 与最终生命周期取 Issue/tracking830。

[#1825 全局 Client 列表](workers/client-list-workspace.md) 接通同库 repository/service/bodyless `GET /api/v1/clients` 与既有 `/clients`：完整八字段、ID 升序、空数组，识别行只展示 ID/name/email；首次、显式刷新与创建成功重读，明确选择真实 ID 后沿原 Get 进入身份/Binding/B 工作区。刷新与错误保留当前目标及未提交输入，迟到列表/身份回包隔离；纯读无默认状态、filter/search/pagination、自动选择或 Push/poll。PM04-1825 已独立亲验正常 executable 的嵌入 SPA、HTTP/SQLite 网页创建两个 Client、刷新、同库进程/页面重开、不同 ID 的原 Binding/B 目标和真实网络错误保输入，见[验收](workers/client-list-workspace.md#pm独立验收与交付)。旧 #206/PR207 有效空 filter/纯读/排序/空集成果已适配 current 八字段完整承接；旧 Update/Delete 栈及 PR217 所需 ref 保全。唯一产品 PR、Worker 验收归档与资源回执只取 [1825](https://github.com/wcyws/xui/issues/1825) / [tracking830](https://github.com/wcyws/xui/issues/830)；不计全 C29-F08，永久 ownership 不变。

[#1801](workers/client-binding-workspace.md) / [唯一PR #1802](https://github.com/wcyws/xui/pull/1802)接通`/clients`六字段显式创建、按精确ID读取、持久Node/已保存Draft入站选择、明确Enabled/Disabled与完整Binding保存重读。同一身份在双Node独立关联，原Xray页由用户显式重新compile消费真实身份。F04仅调用F16；F30精确三字段必填，false/[]有效，时间保留F16真实readback。PM04已独立亲验嵌入SPA→正常Controller/SQLite→双Node保存/重读/进程重开→真实VLESS/HY2 JSON/stat/maps及错误恢复；唯一Worker已自然返回并经PM验收，最终Git/Role资源回执只见[#1801](https://github.com/wcyws/xui/issues/1801)与[tracking #830](https://github.com/wcyws/xui/issues/830)。本包不等于全C29-F08，永久ownership不变。

[Tracking #830](https://github.com/wcyws/xui/issues/830) 保存任务生命周期。[文档清理 #1298](https://github.com/wcyws/xui/issues/1298) 已结束。[#1411 C01-F19](workers/c01-f19-list-bindings-by-client-current.md) 的唯一产品 [PR #1413](https://github.com/wcyws/xui/pull/1413) 交付按全局 Client 只读枚举完整节点绑定的 repository provider，含 disabled、按 node_id 排序；C09-F03 已以同一删除事务消费 Tx 入口，PM10 [C09-F07 #1419](../PM10/workers/c09-f07-client-node-view.md) 已在 [PR #1423](https://github.com/wcyws/xui/pull/1423) 真实调用本 provider。PM 验收固定实现提交 `7ab8ea9b19db65bf234b3ae43d5255f4ffa790b1`，正式 Worker `01a0d230-6154-7322-b603-b8b2af706ecf` 已自然完成；实际配置、文档同步、验证和生命周期回执见任务文件与 tracking。已实现能力与证据如下，不能按旧起步顺序重复派遣。

| 已交付能力 | 接口与验证证据 | 合并 PR |
|---|---|---|
| C01-F11 Client Create | [创建与 migration 2003](workers/c01-f11-client-create.md) | [#834](https://github.com/wcyws/xui/pull/834) |
| C01-F12 Client Get | [完整身份读取](workers/C01-F12.md) | [#843](https://github.com/wcyws/xui/pull/843) |
| C01-F16 Binding Upsert | [绑定与 migration 2004](workers/c01-f16-client-binding-upsert.md) | [#837](https://github.com/wcyws/xui/pull/837) |
| C01-F18 Binding List by Node | [真实绑定读取](workers/c01-f18-list-bindings-by-node.md) | [#840](https://github.com/wcyws/xui/pull/840) |
| C01-F19 Binding List by Client | [完整跨节点绑定读取](workers/c01-f19-list-bindings-by-client-current.md) | [#1413](https://github.com/wcyws/xui/pull/1413) |
| C01-F12/F18 事务读取补强 | [GetTx / ListBindingsByNodeTx](workers/c01-f12-f18-tx-read.md) | [#1266](https://github.com/wcyws/xui/pull/1266) |
| C09-F01 / C09-F11 | [CreateClient](workers/C09-F01.md) / [GetClient](workers/C09-F11.md) | [#1057](https://github.com/wcyws/xui/pull/1057) / [#1053](https://github.com/wcyws/xui/pull/1053) |
| C09-F08 | [ListNodeClients 身份视图](workers/C09-F08.md) | [#846](https://github.com/wcyws/xui/pull/846) |
| C02-F26 / C02-F27 | [POST client](workers/C02-F26.md) / [GET client](workers/C02-F27.md)，均含真实装配 | [#1059](https://github.com/wcyws/xui/pull/1059) / [#1055](https://github.com/wcyws/xui/pull/1055) |
| C09-F04 / C02-F30 / C29-F08身份关联子集 | [真实Client/Binding网页、同库保存重读与Compiler消费](workers/client-binding-workspace.md#pm独立验收与交付) | [#1802](https://github.com/wcyws/xui/pull/1802) |
| C01-F13 / C09-F02 / C02-F28 / C29-F08身份编辑子集 | [真实四字段持久编辑/全部绑定范围/原Compiler与显式Push转换](workers/client-identity-update.md#pm独立验收与交付) | [#1833唯一产品记录](https://github.com/wcyws/xui/issues/1833) |
| C01-F14 / C09-F03 / C02-F29 / C29-F08删除子集 | [真实网页确认/同库原子身份及全部Binding删除、历史保全及原Compiler/显式Push](workers/client-delete-workspace.md#pm独立验收与交付) | [#1835唯一产品记录](https://github.com/wcyws/xui/issues/1835) |
| C01-F20 / C09-F06附属HTTP / C29-F08独立解绑子集 | [只解除一个Node Binding、全状态保全/重开/原Compiler与双Core显式Push](workers/client-unassign-workspace.md#pm独立验收与交付) | [#1852唯一产品记录](https://github.com/wcyws/xui/issues/1852) |

本表之外的独立绑定Get、partial绑定编辑服务与其余REST adapters尚未交付；独立解绑F20/F06附属HTTP由#1852接通，页面读取沿现DraftView/List。全局身份删除及全部Binding原子清理由 #1835 接通。全局列表已由 #1825 交付；四字段身份更新及现Compiler/Push消费由 #1833 接通。完整Binding保存与Draft GET重读已接通，不计其余未来接口完成。旧 Zcode PR 不等于 main 交付，#1825 的 206/207、#1833 的 202/203 与 #1835 的 204/205 仅在各自成果完整承接后收口，其依赖所需旧 ref/head 均保全，其他旧栈不处理。

### C01-F19 下游交接

生产迁移后的同库 `storeclients.NewRepository(db, tx)` 可调用 `ListBindingsByClient(ctx, clientID)`；本次读取不使用 `tx`。返回完整 `[]clients.NodeClientBinding`，按 `NodeID` 升序，disabled 保留，存在 Client 无绑定给非 nil 空集；缺 Client 是保留 `sql.ErrNoRows` cause 的 NotFound。PM10 #1419 已在 [client_nodes.go](../../../internal/controller/traffic/client_nodes.go) 用此完整 Binding 与 `GetClientLedger` 独立组合；C09-F03 已在同一短 WithTx 中使用 ListBindingsByClientTx 核身份及完整删除范围，见 #1835。本 provider 不计算资格或额度，不承诺跨其他读取的事务快照。 #2050 自动中央提交不由 Binding 决定；事务外仍由原 F12 将全部当前 Binding（含 disabled/空关联）作为实际目标，水位/历史不补目标，不把中心清 B 当节点放行。

## PM17 生产消费

- **编译预览已消费事务读取**：[PM17 #1264](https://github.com/wcyws/xui/pull/1264) 已交付 Draft.GetTx 纯读与 `drafts.NewPreviewService(tx,draftReader,clientReader)`。在一个短 WithTx 中依次读取 Draft、PM04 `ListBindingsByNodeTx` 和每个完整 GlobalClient 的 `GetTx`；成功结束事务后才按 Enabled、显式 InboundIDs 和实际协议投影，调用 BuildNodeIR→CompileNode。凭据与独立统计身份保持分离。读取或提交失败返回零产物。
- **真实 HTTP 已接通**：预览经 [#1284](https://github.com/wcyws/xui/pull/1284) / [#1286](https://github.com/wcyws/xui/pull/1286) 接入 `POST /api/v1/nodes/{id}/draft/compile`；[配置读取服务 #1290](https://github.com/wcyws/xui/pull/1290) 经 [GET adapter #1294](https://github.com/wcyws/xui/pull/1294) / [真实装配 #1296](https://github.com/wcyws/xui/pull/1296) 接入 `GET /api/v1/nodes/{id}/draft`。
- **配置 GET 是独立视图**：`NewGetService(draftRepository, NewNodeClientListReader(clientRepository))` 先 GetOrCreate Draft，再调用 C09-F08，返回 `DraftView{Draft, NodeClients}`。NodeClients 仅含 ClientID/Binding/XrayUserStatIdentity，没有 display/协议凭据，不进入持久 Document，不读取节点运行状态，不承诺跨 Draft/Client 原子性。第二次读取失败返回零 view/原 error，已提交初始化保留。

可直接使用已交付生产服务，无需再定义 `readDraft`：

```go
// db 为 caller 持有、已完成 Controller migrations 的数据库。
transactor := core.NewTransactor(db)
clientRepo := storeclients.NewRepository(db, transactor)
draftRepo := storedrafts.NewRepository(db, transactor)
preview := drafts.NewPreviewService(transactor, draftRepo, clientRepo)
compiled, err := preview.CompilePreview(ctx, nodeID)
```

实际实现见 [preview.go](../../../internal/controller/drafts/preview.go)、[Draft GetTx](../../../internal/controller/store/drafts/get.go)、[GetService](../../../internal/controller/drafts/get.go)；真实装配见 [controller.go](../../../internal/controller/app/controller.go) 与 [router.go](../../../internal/controller/httpapi/router.go)。PM17 仍拥有冻结与协议投影，compiler 不读数据库、不临时生成身份。预览不创建缺失Draft、不保存版本/运行状态。现[PM16 Draft网页](../PM16/workers/draft-workspace-ui.md)、本包`/clients`及[PM07生产Push](../PM07/workers/center-push-1789.md)已消费保存输入；Client/Binding保存不自动Push，不自动生成B policy。当前 B getter、资格同步和显式 A/B 保存/同步已由 [PM10原入口](../PM10/README.md#当前领域合同)接通；完整 Client 管理、Profile 与持久执行展示等剩余目标仍按永久 owner 后继闭合。

## 接口依据与跨域项

- [Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646) 保留稳定身份 provider 依据；[#1249](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308) 保留事务 ownership 裁决。普通 Get/List 直接读取 DB，外包 WithTx 不会使它们加入同一事务。
- [PM06 C17-F02](../PM06/workers/c17-f02-stable-identities.md) 的投影 helper 保留为最初验证示例；真实生产 consumer 现为上述 PM17 PreviewService。
- Catalog 调用关系由本轮 [#1297](https://github.com/wcyws/xui/issues/1297) 统一修正：删除 bodyless GET 的 C02-F27→C02-F02 错误边并同步反向 caller；Reviewer 对照 PRODUCT 身份合同及 CreateClient 源码确认删除旧 C20-F03→C09-F01 依赖，同步 CSV 与完整合同。保留 C20-F03 Function、点数及 C20-F01→C20-F03 规划关系，不补造未来 provider。

2026-09-14 的 #1298 文档整理覆盖当时 README 与上表 10 份 task，按相关性分批阅读并对照实际 provider/consumer 和合并 metadata；跨 PM 文档仅定向扫描。删除旧 Session/启动/派遣指令、重复阶段日志和错误待实现状态，保留有效合同、Reference pin、固定提交与独有验证（包括当时 full-suite 环境限制）。当轮只检查文档链接、diff 和允许路径，未重跑产品测试。
