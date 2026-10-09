# PM15 — Reuse, Static Export & Template Repository

- 建议波次：Wave 4
- 范围规模：33 个 Function ID / 91 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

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

1. `C01-F40` — `TemplateRepo.Create(ctx, template)`
2. `C08-F01` — `CreateTemplate(type, source)`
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

[#1984 单连接 Xray 客户端 JSON](workers/xray-client-json.md)已完成原源码实读与完整合同冻结，尚待实现/亲验：原Clients格式选择新增xray_json与显式本地SOCKS端口，F09一次F01→F06调用原F04一次受限URI→F08同artifact，完整单loopback SOCKS/单proxy JSON直接交固定Xray分别验证VLESS/HY2 marker。native叶pin命中先于CA/SNI，与已交官方HY2 URI仍需正常CA/SNI的边界分开；无pin正常CA/SNI。PM15-1984单写精确current/catalog，管理唯一正式Worker、独立集成/返修/亲验/合并及资源收口；完整例子、single writer、最小材料与PM新私有p2路径取唯一任务。 唯一产品draft [PR #1985](https://github.com/wcyws/xui/pull/1985)已创建；正式WORKER-PM15-1984从冻结3e10904d detached启动，真实thread `01a1203d-cf74-71a1-a1ee-ca6d7c104967`/首非空turn `01a1203d-d044-7302-ae23-fa08d7cf02bf`，PM亲核gpt-6.1-sol/xhigh、never/full、capi自有daemon与持久分页列表。原唯一request/result与本人核验存assigned `.local/xray-client-json/worker-{request,result,start-verified}.json`；运行回执不代替产品交付。

[#1982 静态订阅文件整体导入](workers/subscription-file-import.md)已接通并通过PM独立亲验：正常Clients原dialog选择raw/Base64；一次F01/source准备，F05调用原F04一次包装完整列表，再交F08同次preview/Blob。整份Blob原文本直接进入固定v2rayN7.25.4原AddBatchServers，导入自然退出后真实SQLite持久VLESS/HY2两Profile；其中导入VLESS经原ContextBuilder/Generator/Xray26.7.28连接marker，独立新p2实际退出0。原source/身份/限制/URI不变，HY2原TrimEx/清ALPN/pin转换与额外私有CA、隔离范围如实保留。首轮p1因REST文件名漏接退出1，decision985只准许该条件窄修；失败材料与新p1b/p2分开。PM15-1982管理唯一正式Worker、单写shared current/catalog，完整实现、取版回执、13/13单写路径和亲验证据取唯一任务；产品/Issue及Worker自然终态/accepted/archive/Git资源收口取#1982实际终包，PM自身clean树/分支留Supervisor。

[#1980 VLESS WS/gRPC/XHTTP 静态链接](workers/vless-transport-links.md)已接通原正常 Clients raw 导出；PM 已在全新私有 fixture 独立亲验同一 Blob 三行经固定原 v2rayN Resolve/InitApp/真实 Config/ContextBuilder/Generator → Xray 的三个 marker。最终 patch 与源 UUID 保真，XHTTP effective extra 替换后外层 host/path/mode 优先，TrimEx 改值精准 unsupported，gRPC 采用客户端本地调优；source/身份/限制/HTTP/root/同 artifact 继续取 #1978 共享合同。私有 CA 额外信任、proot 隔离、原始材料与精确产品/Worker/Git 收口入口见唯一任务及 #1980。完整自动推进授权已恢复，历史 #1978 手动暂停不约束后续；其余Template/Relay/all-clients缺口仍如下列范围；单连接client JSON本次冻结待交。

[#1978两P0 raw静态链接预览下载](workers/static-links.md)已接通正常 Clients →同库原 provider/HTTP/root→同次 preview/artifact Blob；PM已独立亲验下载文件经 v2rayN7.25.4原 Resolve/真实 Config/ContextBuilder→Xray26.7.28及官方 Hysteria app/v2.13.0 Config/client访问 marker。默认 applied 保原不可变 Frozen 的最终认证，显式 saved_draft 标未应用；当前 Binding/B/A与安全 Node运行事实分层，unknown不造执行，已知限制/来源冲突/unsupported无partial，策略差异仅提示待同步。输入/选择/身份或Binding Save使旧结果失效。精确运行输入、只读trace、私有CA额外信任和产品/Worker/Git收口取唯一任务与Issue。

[#1965 六非Relay已保存出站跨节点Copy](workers/cross-node-outbound-copy.md)已交：六类完整typed保存值，源非空dependency/dialer分别显式映射目标现存ID，保known typed悬空ID/tag、源local与目标旧配置，一次同库原Patch adapter保存，原控件/独立编辑Save/同DB-key重开/原Compile及显式目标路由闭合。严格四string HTTP/完整typed保值、原目标控件独立Save与同DB-key重开Compile的合同和证明取[任务](workers/cross-node-outbound-copy.md#pm-独立验收与交付)，精确生命周期取#1965。

只追加请求副本，不补默认Freedom、不重排旧出站、不自动路由；现Normalize排序可能改变隐式默认出口。C13-F01本次六类单值能力不实现历史节点默认Freedom集合意图，该缺口由PM05及相应节点集合caller owner后继接续。VLESS/Relay、其他Template/NodeClone不据此称完成；Base64整体文件导入及持久代表VLESS连接由 #1982 补齐，单连接客户端JSON由#1984冻结待实现/亲验，all-clients仍未交。

[#1962 已保存两P0入站跨节点Copy](workers/cross-node-inbound-copy.md)已交，原完整typed配置/同库Binding保存及原Compile身份/路由证明按原任务范围复用；旧standalone provider保持，不重验、不恢复accepted。原Copy结果没有获准未完成债；当前#1984能力仍待交。

## 接口与任务证据

- [#1984 唯一native合同与PM亲验路径](workers/xray-client-json.md)：显式本地端口、完整配置例子、受限URI到native映射、pin信任差异及原Blob固定Core两marker；当前合同冻结，实际交付待验。
- [#1982 唯一文件导入合同与 PM 亲验路径](workers/subscription-file-import.md)：整份原列表 Base64、同次 Blob/原 AddBatchServers/持久 Profiles/代表 VLESS marker、精确单写范围与消费者原局限；完整实现和PM独立亲验已通过，精确产品/Role/Git终态取#1982。
- [#1980 唯一 transport 合同与亲验路径](workers/vless-transport-links.md)：WS/gRPC/XHTTP final 字段、extra 优先级、TrimEx/local tuning 与 PM 独立同 Blob/固定原 consumer 三 marker 证明；原始材料和精确生命周期见任务及 Issue。
- [#1978唯一合同与PM独立亲验](workers/static-links.md)：raw DTO/历史source/当前限制/URI子集、同一文件两真实客户端消费、只读trace与必要来源反证；精确生命周期在原Issue。
- [#1965唯一合同、Worker材料与PM亲验](workers/cross-node-outbound-copy.md)：严格四string wire、完整carrier/目标引用与保留集合、原Tx保存/真实Web消费和最小证明；唯一产品PR及生命周期精确事实在原Issue。
- [#1962已交合同与PM验收](workers/cross-node-inbound-copy.md)：旧入站Copy/身份Binding的有效合同与稳定证据。
- [本人Reference实读](REFERENCE_NOTES.md)、[当前计划与完成边界](PLAN.md)。产品提交、PR Ready、PM产品亲验和Role/Git资源终态分别取证。
