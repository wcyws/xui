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

[#1986 多 Client 静态文件 ZIP](workers/all-clients-export.md)已接通并由PM15-1986在独立新p2亲验通过：两真实不同认证Client同次ZIP标准解出原native，固定Xray分别VLESS/HY2 marker；raw/Base64混包原字节也保持。正常 Clients 明确加入不同 Client 各自现有 Binding 的原连接请求，C24-F07按序逐项原F09一次，返回逐Client完整原结果；全部可导出才有同次完整ZIP，任一blocked/unsupported整包null，mandatory保cause/零整体结果。ZIP entry保原raw/Base64/native字节，页面只解外层Base64为Blob，不重建文件或另POST。

唯一 PM15-1986负责本能力产品集成/亲验/唯一PR与Issue、唯一正式Worker及资源收口；PM先提交完整冻结与current，Worker取得实际提交后单写27个产品/新任务最大路径，PM单写14个current/catalog路径。完整DTO/文件名/页面失效、精确字段与调用边、最小Worker材料和PM独立新p2输入/亲验只在唯一任务；冻结及能力checkpoint后继续。PM自身clean assigned/唯一branch与原证据留Supervisor，STATUS全部保全保持。

唯一正式WORKER-PM15-1986已实际创建：thread `01a12081-67c3-7463-9b3c-a7b5f8c7d393`、非空首turn `01a12081-6895-7423-8687-5aa85ea5bd0b`，Sol/xhigh、never/full、自有环境及assigned分页持久列表已核，detached `9d8464ac839348cc68ed28d986098bf2fbd13997`。Worker实际取得/实读冻结9d8464ac并将文档8b5ad41f实际集成为5cc3afa0，任务措辞修7e1bba6e；连续产品0c15cdc3/2fd41d15及固定产品新p3材料已交PM，PM集成为9188e3b2/df0fded0并在本人新p2通过。实际启动/源码与PM独立证明在各自本题私有目录和唯一任务；后续文档取版、[唯一PR #1987](https://github.com/wcyws/xui/pull/1987)及Worker验收归档/必要证据迁移与资源终态取[#1986](https://github.com/wcyws/xui/issues/1986)，不从报告推定自然终态。

[#1984 单连接 Xray 客户端 JSON](workers/xray-client-json.md)已接通并由PM在独立新p2亲验：正常Clients显式选择一个persisted Binding连接及本地SOCKS端口→同次完整JSON预览/原Blob→固定Xray26.7.28直接运行，分别VLESS/HY2 marker。F09一次F01准备，F06调用原F04一次受限URI投影，F08同artifact；一个loopback SOCKS/唯一proxy，无新来源或身份。native leaf pin命中先于CA/SNI，无pin正常CA/SNI；已交官方HY2 URI仍正常CA/SNI加pin，二者边界分开。

原raw/Base64能力保持：applied取原不可变Frozen的最终认证，saved_draft一次CompileFrozen标未应用；当前Binding/B/A与安全Node观察分层，unknown不造执行、任一已知限制/来源冲突/unsupported不给partial。VLESS支持RAW/WS/gRPC/XHTTP的final参数子集，XHTTP effective extra替换后外层host/path/mode优先，原TrimEx改值拒绝与gRPC本地调优边界不扩。所有格式预览与下载取同次artifact，格式/输入/身份或Binding Save使旧结果失效；导出不初始化/Save/Push/同步。

旧证明按版本复用：[#1978](workers/static-links.md)正常root/原Push/嵌入SPA同Blob经原v2rayN/Xray及官方HY2到两个marker；[#1980](workers/vless-transport-links.md)同Blob三个VLESS transport经固定原v2rayN完整生成/Xray三个marker；[#1982](workers/subscription-file-import.md)完整Blob进入原AddBatchServers、导入自然退出后真实SQLite持久两Profile及其中VLESS原生成/Xray marker。额外私有CA、proot/service bridge隔离与原consumer HY2 TrimEx/清ALPN/pin转换局限保持，失败与成功run分别取原任务，不重跑旧完整矩阵。完整自动推进授权已恢复，历史#1978手动暂停不约束本题。

原native唯一[PR #1985](https://github.com/wcyws/xui/pull/1985)/[Issue #1984](https://github.com/wcyws/xui/issues/1984)及稳定材料保持已交来源；只在有问题时按指定handoff追原证据，不重验/唤醒accepted或把旧PM树回收视作材料丢失。

[#1965 六非Relay已保存出站跨节点Copy](workers/cross-node-outbound-copy.md)已交：六类完整typed保存值，源非空dependency/dialer分别显式映射目标现存ID，保known typed悬空ID/tag、源local与目标旧配置，一次同库原Patch adapter保存，原控件/独立编辑Save/同DB-key重开/原Compile及显式目标路由闭合。严格四string HTTP/完整typed保值、原目标控件独立Save与同DB-key重开Compile的合同和证明取[任务](workers/cross-node-outbound-copy.md#pm-独立验收与交付)，精确生命周期取#1965。

只追加请求副本，不补默认Freedom、不重排旧出站、不自动路由；现Normalize排序可能改变隐式默认出口。C13-F01本次六类单值能力不实现历史节点默认Freedom集合意图，该缺口由PM05及相应节点集合caller owner后继接续。VLESS/Relay、其他Template/NodeClone不据此称完成；Base64整体文件导入及持久代表VLESS连接由 #1982 补齐，单连接客户端JSON由#1984补齐正常Clients同次原Blob直接固定Core的VLESS/HY2两marker；多Client集合/ZIP由#1986接通并独立新p2亲验原文件消费，完整产品/Role终态取该Issue。

[#1962 已保存两P0入站跨节点Copy](workers/cross-node-inbound-copy.md)已交，原完整typed配置/同库Binding保存及原Compile身份/路由证明按原任务范围复用；旧standalone provider保持，不重验、不恢复accepted。原Copy结果没有获准未完成债；#1984仅补单连接客户端文件，未扩大Copy范围。

## 接口与任务证据

- [#1986 唯一集合/ZIP合同与独立亲验路径](workers/all-clients-export.md)：逐项原F09、完整原结果/文件字节、正常Clients临时集合与同次ZIP Blob、两真实不同认证Client及解出原文件消费；实现与PM独立新p2亲验已通过，精确合并/资源终态取#1986。
- [#1984 唯一native合同与PM亲验路径](workers/xray-client-json.md)：显式本地端口、完整配置例子、受限URI到native映射、pin信任差异及原Blob固定Core两marker；实现及PM独立新p2两marker已通过，精确产品与Role资源终态取原Issue。
- [#1982 唯一文件导入合同与 PM 亲验路径](workers/subscription-file-import.md)：整份原列表 Base64、同次 Blob/原 AddBatchServers/持久 Profiles/代表 VLESS marker、精确单写范围与消费者原局限；完整实现和PM独立亲验已通过，精确产品/Role/Git终态取#1982。
- [#1980 唯一 transport 合同与亲验路径](workers/vless-transport-links.md)：WS/gRPC/XHTTP final 字段、extra 优先级、TrimEx/local tuning 与 PM 独立同 Blob/固定原 consumer 三 marker 证明；原始材料和精确生命周期见任务及 Issue。
- [#1978唯一合同与PM独立亲验](workers/static-links.md)：raw DTO/历史source/当前限制/URI子集、同一文件两真实客户端消费、只读trace与必要来源反证；精确生命周期在原Issue。
- [#1965唯一合同、Worker材料与PM亲验](workers/cross-node-outbound-copy.md)：严格四string wire、完整carrier/目标引用与保留集合、原Tx保存/真实Web消费和最小证明；唯一产品PR及生命周期精确事实在原Issue。
- [#1962已交合同与PM验收](workers/cross-node-inbound-copy.md)：旧入站Copy/身份Binding的有效合同与稳定证据。
- [本人Reference实读](REFERENCE_NOTES.md)、[当前计划与完成边界](PLAN.md)。产品提交、PR Ready、PM产品亲验和Role/Git资源终态分别取证。
