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

1. `C01-F40` — `TemplateRepo.Create(ctx, template)`（本六类模板已接线，见当前状态）
2. `C08-F01` — `CreateTemplate(ctx, input)`（原两类型已交；当前 node 能力取#1993完整任务）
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

本任唯一 integrating `PM15-1993` 承接 [#1993 整份保存 node 模板](workers/node-templates.md)：正常 `/templates` 第三类型独立快照整个已保存 typed Document、CRUD/current version，同 tx 明确实例化到已有 EmptyDocument、无 applied、全部 Binding 为空的 target。完整保四组/内部 ID/tag/顺序/引用，仅明确覆写 target Core APIAddress；不复制 source 成员/身份/envelope/Node 资源，不自动 Push。完整产品和 PM 独立新 p2 亲验已通过：正常 SQLite/Controller/embedded SPA 38 阶段 node CRUD/v1-v2-v3、原 Xray 独立 Save、原 Clients 明确关联已有身份及同 DB/key 新 Controller/browser 两 P0 Compile，真实 SQL500 无 data/原 cause/全部15表含非零 snapshot 零 partial；相关三 Go 包、REST/page、TypeScript 和正常 build 均 exit0。唯一 detached Worker 从冻结70ae5a7f交回连续 product654e6b21/task143b9456，实际20/23路径；PM 单写13 current/catalog，完整 input/oracle/命令和限制取唯一任务。

原 [#1990 两 P0 inbound](workers/inbound-templates.md) 产品 [#1991](https://github.com/wcyws/xui/pull/1991) 与镜像修正 [#1992](https://github.com/wcyws/xui/pull/1992) 已合，全部子链 accepted/archive/资源闭合；正确完整配置合同和 PM 独立新 p2 的原 Save/Clients/新 Controller-browser Compile、48 阶段15表/schema/真实 SQL500 零 partial 证明只取原任务和 Issue，不沿用旧活动指令。原 [#1988 六类 outbound](workers/outbound-templates.md) 五字段 payload/3006 SQL/carrier-wire、CRUD/独立版本/同 tx 实例化/原 Save-重开 Compile 与保全证明按未变版本复用；最终202文件66255193bytes区别于181中途，五候选[继承/保全](https://github.com/wcyws/xui/issues/1988#issuecomment-6081498170)保持。

[#1965 六非 Relay 出站 Copy](workers/cross-node-outbound-copy.md)和[#1962 两 P0 入站 Copy](workers/cross-node-inbound-copy.md)已交；模板只复制配置，与 Copy 的独立 Binding 成员复制分开。新 node 源仅原两 P0 active inbound/六类 active outbound，inactive VLESS 保值；已有目标覆盖/合并、NodeClone、完整内部 VLESS/Relay、默认 Freedom 集合仍未交，不宣称全模板完成。

[#1986 多 Client ZIP](workers/all-clients-export.md)与[#1984 native](workers/xray-client-json.md)、[#1982 Base64](workers/subscription-file-import.md)、[#1980 三 transport](workers/vless-transport-links.md)、[#1978 raw](workers/static-links.md)已交，正确源/身份/限制/原字节/固定 consumer 与网络证明按未变版本复用，不重验或唤醒 accepted；PM134/Worker169稳定映射保持。

PM 本人已审 fixed diff、完整 provider/consumer、Reference 与 runner input/oracle，51个全部新 literal/fresh DB-key 的独立原件逐阶段核对通过；完整来源、输入/命令、运行限制和必要证据取唯一任务。自然规划与收口判断：shared schema/DTO/tx/SPA 同关键链无合格划算旁包，不等292或逐 Function重复 none；Worker 不承接 PM 的 Zcode 管理。产品与全部必要 current/catalog 同唯一 PR，精确 merge/Issue、Worker 自然 completed/error=null/accepted/archive 及 source→stable bytes/hash/Git/临时资源终态只取 [#1993](https://github.com/wcyws/xui/issues/1993) 和原消息箱；全部尾项闭合才 delivered 并立即自然 final。PM 自身 clean assigned/唯一 branch/原 DB-key 与证据留 Supervisor；STATUS指定保全/1498/两历史 accepted 未确认/paused 原样。

## 接口与任务证据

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
