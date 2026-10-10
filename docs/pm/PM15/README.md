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
2. `C08-F01` — `CreateTemplate(ctx, input)`（原六类outbound已交；两P0 inbound当前范围取#1990）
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

本任唯一 integrating `PM15-1990` 承接 [#1990两P0已保存入站模板](workers/inbound-templates.md)：正常 `/templates` 增加 VLESS/Hysteria2 `inbound` 独立完整配置CRUD/当前版本，同tx明确实例化一个目标保存入站；原Xray实际控件独立编辑/Save、原Clients关联已有GlobalClient、同DB/key新Controller/新browser重开Compile消费真实身份及明确路由。当前合同已冻结，产品/PM独立亲验尚待完成。新schema仍在原五字段payload，原3006 SQL/旧outbound载体wire保持；newID避目标全部Binding含disabled/悬空，reader只读、不复制成员/身份。完整DTO/引用/秘密/GET/25路径与最小材料、亲验边界只在唯一任务；PM单写16current/catalog，唯一detached Worker，唯一产品PR/Issue与全部子链/Git/资源闭合才delivered/自然final。

唯一正式 `WORKER-PM15-1990` 已在 `/work/xui/.worktrees/worker-pm15-inbound-templates-1990` detached 启动，真实 thread `01a1213a-b801-7342-8b5c-ec253ec74be3`、当前非空 turn `01a125b8-3a34-7762-919b-0d237413717a`，实际 `gpt-6.1-sol/high`、never/full；现有provider和明确合同适用默认档。原request/result留PM assigned `.local/inbound-templates/worker-create/`。Worker已实际fetch/read/集成冻结v1.1 `c65e6d68508b56772f2cad853af77ab19e57de06`（任务sha256 `b42ea12ce2fff2f243139256c301386027968db5ce35c62653d67d57529f51c4`，消息箱回执1046）；正在完成产品与可运行材料，尚未delivered或被PM验收。当前启动与恢复事实取[#1990](https://github.com/wcyws/xui/issues/1990#issuecomment-6097390642)，不把旧turn额度失败当当前故障。

原[#1988六类outbound模板](workers/outbound-templates.md)已交CRUD/独立版本/同tx实例化/原Save与同库新进程重开Compile，PM独立新p2及15表保全/SQL失败证明按未变版本复用；正确完整合同和旧五候选[继承/保全](https://github.com/wcyws/xui/issues/1988#issuecomment-6081498170)取原Issue，不重开候选或复制旧活动流水。#1988最终202文件66255193bytes与旧181中途区别保持，新任不从旧树回收推定遗失。

[#1965 六非Relay已保存出站跨节点Copy](workers/cross-node-outbound-copy.md)已交完整typed/目标两引用/原Patch/原控件保存编译消费；旧outbound只做新分支触及兼容，不补Freedom/重排/自动路由。#1990沿[#1962两P0pure和原保存/身份消费者](workers/cross-node-inbound-copy.md)接配置模板，区别于Copy的源成员复制；只读取目标Binding占用集合，实例后由用户原Clients独立关联。完整内部VLESS/Relay、全节点模板、NodeClone、默认Freedom集合仍未交。

[#1986 多Client静态文件ZIP](workers/all-clients-export.md)及[PR #1987](https://github.com/wcyws/xui/pull/1987)已交并由原PM独立新p2亲验：逐Client完整原F09结果、同次完整ZIP、标准解出原native的VLESS/HY2两marker及认证/原字节隔离。旧[#1984 native](workers/xray-client-json.md)、[#1982 整体Base64](workers/subscription-file-import.md)、[#1980 三transport](workers/vless-transport-links.md)、[#1978 raw](workers/static-links.md)与[#1962 入站Copy](workers/cross-node-inbound-copy.md)按未变版本复用；原source/身份/限制、客户端字段转换、CA/pin与隔离边界保持，不重验/唤醒accepted。精确终态及稳定材料取各原Issue/任务，不复制旧Worker活动流水。

模板快照与实例独立；source/local/保存/Compile/运行分开，显式保存不自动Push或身份/账本写。PM自身clean assigned/唯一branch及原证据留Supervisor，STATUS指定保全、1498 OPEN及两未确认历史accepted/paused保持；#1986 PM134/Worker169稳定映射不改。PM自然规划/收口按Zcode核职责/准入/公开状态：本题shared DTO/schema/事务/SPA同关键链，无划算旁包、不等#292；Worker route只取自己任务，不承接PM的Zcode管理。自动授权有效，无独立工作自然结束。

## 接口与任务证据

- [#1990 唯一两P0入站模板合同](workers/inbound-templates.md)：新inbound schema/strict arm、安全view、同tx只读Binding/深副本/原Patch，原Save/Clients关联/新Controller-browser Compile及最小可运行亲验；当前已冻结，产品与验收待完成。
- [#1988 唯一六类模板合同与独立亲验](workers/outbound-templates.md)：真实 CRUD/当前快照/同tx显式实例化、正常页面与原表单Save/重开Compile、旧候选承接与可运行材料；实现和PM独立新p2亲验已通过，精确产品/Role/资源终态取#1988。
- [#1986 唯一集合/ZIP合同与独立亲验路径](workers/all-clients-export.md)：逐项原F09、完整原结果/文件字节、正常Clients临时集合与同次ZIP Blob、两真实不同认证Client及解出原文件消费；实现与PM独立新p2亲验已通过，精确合并/资源终态取#1986。
- [#1984 唯一native合同与PM亲验路径](workers/xray-client-json.md)：显式本地端口、完整配置例子、受限URI到native映射、pin信任差异及原Blob固定Core两marker；实现及PM独立新p2两marker已通过，精确产品与Role资源终态取原Issue。
- [#1982 唯一文件导入合同与 PM 亲验路径](workers/subscription-file-import.md)：整份原列表 Base64、同次 Blob/原 AddBatchServers/持久 Profiles/代表 VLESS marker、精确单写范围与消费者原局限；完整实现和PM独立亲验已通过，精确产品/Role/Git终态取#1982。
- [#1980 唯一 transport 合同与亲验路径](workers/vless-transport-links.md)：WS/gRPC/XHTTP final 字段、extra 优先级、TrimEx/local tuning 与 PM 独立同 Blob/固定原 consumer 三 marker 证明；原始材料和精确生命周期见任务及 Issue。
- [#1978唯一合同与PM独立亲验](workers/static-links.md)：raw DTO/历史source/当前限制/URI子集、同一文件两真实客户端消费、只读trace与必要来源反证；精确生命周期在原Issue。
- [#1965唯一合同、Worker材料与PM亲验](workers/cross-node-outbound-copy.md)：严格四string wire、完整carrier/目标引用与保留集合、原Tx保存/真实Web消费和最小证明；唯一产品PR及生命周期精确事实在原Issue。
- [#1962已交合同与PM验收](workers/cross-node-inbound-copy.md)：旧入站Copy/身份Binding的有效合同与稳定证据。
- [本人Reference实读](REFERENCE_NOTES.md)、[当前计划与完成边界](PLAN.md)。产品提交、PR Ready、PM产品亲验和Role/Git资源终态分别取证。
