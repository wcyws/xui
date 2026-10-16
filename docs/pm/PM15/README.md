# PM15 — Reuse, Static Export & Template Repository

- 建议波次：Wave 4
- 范围规模：33 个 Function ID / 91 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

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

- 模板/复制写入中心持久配置，不自动覆盖运行节点；生效须由PM07显式Push。
- 静态导出明确其中心配置/实际生效来源，不能把尚未Push或应用失败的配置当作已运行；复用PM04全局Client身份，用户B不按节点重新分配额度。
- 导出/模板不拥有账本、节点部署或限额执行，仍保持静态/LAN范围。

## 当前状态

原冻结 `de57fdd057061ddd20d842267dc694ca67627391` 已推送，唯一产品 [PR #1998](https://github.com/wcyws/xui/pull/1998)集成 Worker `6f4878e14aa22f076aeacaf24ccc80ab0f81a337` / `14344d1f9249506085136d4eeebc10838aa26b67` 为PM `92b01097bf26a53983c8179627e4e30a2ff68635` / `b4aab009a21823cf1b4af16e8afdc7cbe8fa7825`。唯一正式detached `WORKER-PM15-1997` 原thread `01a12868-39ee-7ef3-8d8e-95752f3a148c`、首turn `01a12868-3adb-7ef3-9b57-d22e6cc2b0b4`，Sol/xhigh、never/full，本人实读取版回执已核；自然completed/error=null后PM独立验收原delivered1082并精确archive读回原ID。原create request/result/materialization/close保存在PM本题 `.local/node-templates/replace-control/`。81必要Worker原件另加原manifest共82项37218084bytes实际source→stable字节/hash一致，稳定根 `.local/role-resources/pm15-node-template-replace-1997/worker/`；不含checkout/Gitadmin/cache。最终唯一PR合并/Issue、PM证据映射与干净树/Git收口取原Issue1997。

本任唯一 integrating `PM15-1997` 已实现并独立验收 [#1997 已有配置目标显式整份模板替换](workers/node-template-replace.md)：正常Templates新 `replace_document:true`/最终确认后，原一次caller tx读current template/已有target/全Binding空，以完整独立四组仅覆写APIAddress交原Patch/一次SaveTx/version+1/readback。允许旧applied及immutable revision且保持，Node/独立A-B/身份/账本/Task/snapshot/资源保持；缺target不初始化、不复制成员/策略、不自动SSH/Compile/Push。原无selector三字段node入口/未配置无applied全Binding空guard及两单值arm保持。唯一正式detached Worker已交固定实现并自然completed/error=null；PM本人独立新literal/freshDB-key、替换前完整oracle的正常embeddedSPA亲验27阶段通过，三Go包完整/REST-page/TS/normalbuild exit0。全15表与完整schema、原Save-Clients-新Controller/browser两P0Compile、target写后SQL500原cause/无data/request_id零partial及显式retry已核。Worker已独立accepted并精确archive，唯一产品PR1998及最终Git/资源终态取Issue1997。

原 integrating `PM15-1995` 已交 [#1995 新 Node 与完整保存配置克隆](workers/node-clone.md)。正常 Nodes 明确已保存 source 与新 alias/host/port/已有credential/Core APIAddress，一次原 caller tx 创建新 Node、F21 空 target 与原 F03 完整 Replace/SaveTx，并复制源存在的独立 A quota/mode（0原义，missing仍missing）。完整四组/内部ID-tag引用、typed/opaque/presence保值；不复制 source成员/身份/B/账本/信任/envelope/applied/Task/资源，不自动SSH/Bootstrap/Compile/Push。Node/F21/A的附属Tx入口已随同一生产consumer接通，原standalone保持；PM已独立验收正常Controller/SQLite/embeddedSPA完整关键链，精确实现、验收与Role/Git/资源终态取[#1995](https://github.com/wcyws/xui/issues/1995)和[PR #1996](https://github.com/wcyws/xui/pull/1996)。 原PR1996已合/Issue已闭，原证明按版本复用；其复制源A与本题保持目标A是不同命令。

唯一产品 [PR #1996](https://github.com/wcyws/xui/pull/1996)包含实现与全部相关current/catalog。唯一正式detached Worker已返回完整实现、tracked输入/oracle/命令与93项必要原件，并自然final/completed/error=null；PM独立验收后已accepted并精确归档原ID。93原件另加原manifest共94项/37604613bytes已由PM按source→stable逐字节/hash保存到 `.local/role-resources/pm15-node-clone-1995/worker/`，DB/key与实际正常可执行保留。原创建request/result、取版回执、PM完整新输入/验收及最后Git/树收口以原Issue/消息箱为准，PR1996已合/Issue已闭，pm124/38497879稳定映射及原DB-key/normalbinary保持。

原 [#1993 完整 node 模板](workers/node-templates.md) 产品[#1994](https://github.com/wcyws/xui/pull/1994)已合并、Issue已闭，完整配置载体与未配置目标独立实例化前提成立。原PM/Worker已accepted/archive/Git资源闭合；38阶段原Save/Clients/新Controller-browser两P0身份Compile、全15表含非零snapshot/SQL500零partial及Go/REST-page/TS/build的未变证明复用，不重验或唤醒accepted。稳定原163/20095113、closure11/53133及cleanup107 reuse101/new6/96376分别manifest，DB-key pm/pm-p2与精确来源取原Issue/任务。
原 [#1990 两 P0 inbound](workers/inbound-templates.md) 产品 [#1991](https://github.com/wcyws/xui/pull/1991) 与镜像修正 [#1992](https://github.com/wcyws/xui/pull/1992) 已合，全部子链 accepted/archive/资源闭合；正确完整配置合同和 PM 独立新 p2 的原 Save/Clients/新 Controller-browser Compile、48 阶段15表/schema/真实 SQL500 零 partial 证明只取原任务和 Issue，不沿用旧活动指令。原 [#1988 六类 outbound](workers/outbound-templates.md) 五字段 payload/3006 SQL/carrier-wire、CRUD/独立版本/同 tx 实例化/原 Save-重开 Compile 与保全证明按未变版本复用；最终202文件66255193bytes区别于181中途，五候选[继承/保全](https://github.com/wcyws/xui/issues/1988#issuecomment-6081498170)保持。

[#1965 六非 Relay 出站 Copy](workers/cross-node-outbound-copy.md)和[#1962 两 P0 入站 Copy](workers/cross-node-inbound-copy.md)已交；模板只复制配置，与 Copy 的独立 Binding 成员复制分开。新 node 源仅原两 P0 active inbound/六类 active outbound，inactive VLESS 保值；零Binding已有配置显式整份替换由#1997实现并通过PM独立亲验；有Binding覆盖、合并、完整内部VLESS/Relay、默认Freedom集合仍后继；原有界新NodeClone已实现并通过独立亲验，不宣称全NodeClone或全模板完成。

[#1986 多 Client ZIP](workers/all-clients-export.md)与[#1984 native](workers/xray-client-json.md)、[#1982 Base64](workers/subscription-file-import.md)、[#1980 三 transport](workers/vless-transport-links.md)、[#1978 raw](workers/static-links.md)已交，正确源/身份/限制/原字节/固定 consumer 与网络证明按未变版本复用，不重验或唤醒 accepted；PM134/Worker169稳定映射保持。

原#1995完整克隆合同、34 Worker/16 PM单写路径（含edge）、Reference、完整输入/独立oracle/实际命令只有 [node-clone](workers/node-clone.md)。原31路径按Supervisor原指令 `sup-1995-traffic-test-scope-1068` 窄扩三个现有store/traffic测试，仅修正迁移报告预期及对应失败文字，不改生产或业务断言、不skip；原decision1068、基线复现及修复验证随同一任务/Issue保留。PM本人从fresh f5668567核原授权、当前完整适用catalog/API及直接provider/consumer；普通DTO/Tx adapter/Go组织据真实provider自主选择。原polling保留并披露、不排除snapshot；PM独立新literal/fresh DB-key的原Nodes→Clone→Xray Save→Clients已有身份→新Controller/browser Compile，以及newNode已写后SQL失败全15表/schema零partial和显式retry，26阶段/31子命令均通过；九Go包完整无skip、REST-page/TS/normalbuild退出0。相关Go/REST-page/TS/normalbuild足够即止，不新Core/Push专项。

本题最多15 Worker/12 PM单写路径、严格wire/确认/完整输入-oracle/最小新proof模式只有 [node-template-replace](workers/node-template-replace.md)。本人实读真实provider/consumer与固定b22970cc updateNode后冻结；PM本人独立新literal/freshDB-key亲验已通过：正常Templates取消零写→完整替换保旧applied/独立状态→原Xray Save/Clients已有身份→同DB-key新Controller/browser两P0 Compile，以及target已UPDATE后SQL500/原cause/全15表schema零partial/显式retry。相关三Go包/REST-page/TS/normalbuild足够即止，原polling与snapshot保持，不新Core/Push专项。

本题同事务/DTO/页面确认同关键链没有合格划算Zcode旁包，不等292、不逐Function重复none，不交Worker管理Zcode。完整产品/亲验、同PR必要文档、唯一PR/Issue、Worker自然final/completed/error=null/accepted/精确archive、source→stable bytes/hash及干净树/Git/临时资源闭合后才delivered并立即自然final；PM自身clean assigned/唯一已合branch/原DB-key及必要证据留Supervisor。STATUS协作与保全原字节、1498/历史accepted未确认/paused保持。
## 接口与任务证据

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
- [#1965唯一合同、Worker材料与PM亲验](workers/cross-node-outbound-copy.md)：严格四string wire、完整carrier/目标引用与保留集合、原Tx保存/真实Web消费和最小证明；唯一产品PR及生命周期精确事实在原Issue。
- [#1962已交合同与PM验收](workers/cross-node-inbound-copy.md)：旧入站Copy/身份Binding的有效合同与稳定证据。
- [本人Reference实读](REFERENCE_NOTES.md)、[当前计划与完成边界](PLAN.md)。产品提交、PR Ready、PM产品亲验和Role/Git资源终态分别取证。
