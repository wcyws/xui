# PM09 — Telemetry, Events & Dashboard Read Models

## 已交 Statistics 在线身份接收历史与当前后继

[#2077/#2078](workers/node-online-history.md)已在正常 Statistics 原资源面板接通 `xray_online`：复用原完整 raw 和原安全投影、固定上界续页，每点原 ClientID/身份数及 source/revision/Core/version、observed_at/received_at/read_at完整可读。按实际接收时间画离散点，可信成功空才0，旧缺段null/失败不画0；历史身份不按当前 Binding 裁剪，不推连续在线、时长或现在在线。原 v2 第三 resource、同页恢复/新上界和同 DB-key 重开保持，无新 writer/schema/采集/endpoint。原 Alder 新输入的正常 embedded SPA/default30s poll/官方Core亲验、SQL500恢复、完整DB与资源保全及生命周期只取[唯一验收正文](workers/node-online-history.md#实际实现材料与-pm-独立验收)和原 Issue/消息箱，旧成果不重做或恢复 accepted。

[#2079 后继消费](../PM16/workers/dashboard-online-overview.md#实际实现材料与-pm-独立验收)已由 integrating PM16在 Dashboard 各卡已有同次详情上形成跨 Node 最近已保存原身份并集及完整来源/三时间/覆盖范围，PM不同Cedar/Larch、新DB-key正常生产亲验及资源恢复已通过；PM09 保来源与历史永久 ownership，本片不增加采集或跨域裁决。不同 Node 观察不要求同一瞬时，缺错不能填零或局部冒完整。当前 capi 自动安排只取 STATUS/#1403，原 #2077 root 周期的手动接续限制不延伸本新链。自然人数需独立身份规则；精确连接/入口归属、F07专属traffic来源及calendar/reset/当前执行仍原owner。

## 已交 Dashboard 最近在线 Client 身份观察 #2075

[#2075/#2076唯一合同及原独立亲验](workers/node-online-observation.md)已交固定官方 Core GetAllOnlineUsers 来源：新 Compiler 开启 online 能力，原 Agent owner 只读核同代/实际flag/配对身份→独立xray_online段→原默认30秒poll/raw/latest→原Node详情GET→Dashboard同份GET。每Node原ClientID排序去重列表/数量及observed_at/received_at/read_at保持；同代来源可信且成功空才0，缺段/未启用/来源缺证/失败独立不可用，不冒自然人数/IP/连接数或现在在线。读取不恢复/采集/改window或blocked，不以RuntimeConfirmation/配额成功作在线定义，不改旧计量/Apply gate或自动Push旧revision。

原双协议/代际证明、产品/Worker/资源终态按其固定版本与原Issue/消息箱复用，不恢复accepted。已交每Node接收历史见[#2077](workers/node-online-history.md)，当前跨Node消费由[#2079](../PM16/workers/dashboard-online-overview.md)承接；自然人数/精确连接及缺专属connection/traffic来源保原owner。

## 中央 Client B 正入账范围 consumer #2071

[唯一合同](../PM10/workers/client-b-history.md)由 integrating PM10-2071 完整实现并独立亲验，永久 owner 保持。原 F11 在同一个 SQLite 事务保存真实正新增/水位/usage和原Node/Client/source/来源时间/中央接收时间；PM10新历史provider → 本域 C28-F03 ClientTrafficHistoryReader → C02-F01附属 bodyless/no-store `GET /api/v1/traffic/client-history` → 正常 Statistics 独立 B 面板。C28-F03 仅安全投影，不读当前Client/Node/Binding/readiness，不从Node raw/lifetime差分，不建立第二资格账本。

范围按原F11接收时刻UTC `[from,to)`，独立kind/version cursor绑定范围/初始event上界/最后时间-ID，真实keyset续读；ID/delta精确decimal string，原时间与read_at分列。history_migration_at只读本库2017 applied_at秒精度记录，不冒writer精确启用/首笔/完整过去。历史身份保留、空[]/非法400/provider503/真实SQL-parse500分开，无部分成功。[#2073 Web总览](../PM16/workers/client-b-overview.md)直接复用同一分页provider/GET，在相同已加载原事件上做全体/按精确ClientID/按精确来源NodeID双向BigInt分组，ID字符串升序/无topN，各组求和与全体一致；保原历史单Client跨Node明细。三视图有cursor/续页失败仅已加载小计，耗尽只称本范围、本次记录上界内全部已记录入账合计/分组；重读清旧页/组取新上界。来源Node只指中央B来源贡献，不是Node A/接口/服务商或发生期；启用前不回填，不把接收范围当Node发生期、当前cycle/施限或未上报已追平。原 #2071 来源链已由 PM10 用预先不同输入/新 DB-key 亲跑正常原轮询/SSH-CLI-Agent、嵌入页面/真实 SQL 失败恢复及同库新进程/browser；其证明与限制取原合同，#2073 总览及 PM16 独立亲验取本题合同，生命周期各取原 Issue/消息箱。

原F11→提交后distinct F12→独立latest/raw history及本域Node/三scope/system/Xray reader保持，reset不清这份正入账历史。总览的材料与PM独立亲验取#2073合同，不新增后端聚合/writer/API；人数、F07缺专属来源、calendar/reset轨迹与当前全局执行保证仍归原owner后继；永久ownership保持。

## 正常 Statistics 三类 scope 接收观察历史 #2069

Integrating `PM09-2069` 直属稳定 `SUPERVISOR`，唯一 [#2069](https://github.com/wcyws/xui/issues/2069)，原目标 [#1403](https://github.com/wcyws/xui/issues/1403)。[唯一执行合同](workers/node-scope-history.md)冻结原完整 raw/QueryTraffic→client/inbound/outbound 安全范围读→bodyless GET→正常 Statistics 对象发现/选择、精确行与真实时间离散点、续页/重读和同 DB-key 重开。原 Node/system/Xray 历史/current mode 保持；三 scope 本地 cycle 非中心 B，不按当前 Binding 过滤历史，缺行不补零，不把累计 SUM/差分为区间消费。

本 Role 直接读完整适用 spec/生产链与固定 Reference，维护同产品 PR 的必要 current/catalog；只创建 `WORKER-PM09-2069`（默认 sol/high，来源/语义已核清的有界集成），Worker 单写产品/可运行材料，PM 单写合同/文档并用派工前不同输入/新 DB-key 本人亲验后合并及收口。PM assigned `/work/xui/.worktrees/pm09-node-scope-history-2069`，唯一 `codex/pm09-node-scope-history-2069`，基线 `e6fbd02cd4189e0035b06777099c06b894d5d52d`；root 自有 sol/max、never/full、真实 thread/非空 turn/列表和 clean HEAD 已核，启动/Worker实际回执取本题 Issue/消息箱。完整产品、精确路径、不同输入、材料/VM串行与结束边界只取唯一合同；checkpoint 不作审批，整个能力才 delivered，无辅助 agent、无获准债，不恢复 accepted/不管理独立文档链。中央 B 范围由 #2071、其同事件全体/Client/来源Node总览由 [#2073](../PM16/workers/client-b-overview.md)承接；人数及 F07 缺专属来源仍由原 owner 后继。

本能力已实现并通过PM本人预先不同两批三scope多ID/大整数/零/旧row时间、新DB-key正常生产亲验：原default polling两次真实接收、历史对象发现/选择/缺行、精确raw-DB-HTTP-DOM、真续页/实际时间点图、真实SQL500后显式恢复、同DB-key新Controller/browser及GET完整schema/21表保全通过。原Node/resource基本回归、公共Go/REST/组件迟到、TS/normalbuild通过。完整接口、材料、本人命令与证明限制只见[唯一验收正文](workers/node-scope-history.md#实际接口材料与-pm-独立验收)；全部获授权current/catalog随[唯一PR #2070](https://github.com/wcyws/xui/pull/2070)，精确merge/Worker验收归档和资源终态取原Issue/消息箱。fixture非真实用户业务B，原F11提交/F12资格失败与GET分列，不推当前执行。

## 已交 Statistics 系统与 Xray 接收观察历史 #2067

Integrating `PM09-2067` 直属稳定 `SUPERVISOR`，唯一 [Issue #2067](https://github.com/wcyws/xui/issues/2067)，原持续目标 [#1403](https://github.com/wcyws/xui/issues/1403)。[唯一 Worker 合同](workers/node-resource-history.md)冻结原完整 raw history→系统/Xray安全范围读→bodyless GET→正常 Statistics 离散点/精确详情/真实续页→同 DB-key 重开；复用已交 #2066 writer/schema/采集和固定上界 keyset，不重做 #2060/#2062/#2064/#2066。原 Node 流量查询和当前 mode 保持；三类scope范围由[本题 #2069](workers/node-scope-history.md)承接，中央B范围及同事件分组分别由#2071/[#2073](../PM16/workers/client-b-overview.md)承接；人数及C22-F07无专属连接/traffic来源仍后继。

本 Role 要求与提醒：直接读完整 spec、实际 provider/consumer 与固定 Reference；未知/段错/字段 unavailable/真实零与空分别呈现，原 received_at/read_at/单位和精确整数保持，网卡累计不冒速率、listeners 不冒活跃连接，旧观察不确认现在 ready/应用/施限。普通实现自主，随交可运行材料、PM 派工前独立输入亲验；checkpoint 不作审批，关键冲突沿原链，不扩大范围或删除业务。

Assigned `/work/xui/.worktrees/pm09-node-resource-history-2067`，唯一 `codex/pm09-node-resource-history-2067`，初始 `671016d66154d34b0b30f22c29c07c1c334415aa`；PM root 自有 `gpt-6.1-sol/max`、never/full，原生持久 thread/非空 turn/配置/权限/列表与 fresh Git 已核，证据在本题 PM 根/消息箱。只创建正式 `WORKER-PM09-2067`，默认 `gpt-6.1-sol/high`：来源/语义已核清，余下有界读侧集成；唯一正式 Worker 的真实 thread/非空 turn、sol/high、never/full、持久列表及启动理解回执已核，取[本题启动证据](https://github.com/wcyws/xui/issues/2067#issuecomment-6212257290)与消息箱。Worker 单写产品/材料，PM 单写合同/current/catalog，负责独立正常生产亲验、唯一 PR 合并及 Worker/必要资源收口；整个目标才 delivered。无辅助 agent、不恢复 accepted、不管理独立文档 Supervisor；VM 单写者串行，原件与指定资源保全。

本片已实现并通过 PM 本人派工前不同输入、新 DB/key 的正常生产亲验：原默认 polling 真正建立资源点，系统/Xray真实范围/续页、20个本次VM指标/精确完整详情、真实SQL失败显式恢复和同库新Controller-browser回看通过；完整原raw/DB/HTTP/DOM字段、GET全schema/21表保全及旧服务/进程退出已核。新公共 API/REST/组件迟到与原Node历史基本回归、TypeScript/正常build亦通过；完整行为、Reference、材料/命令和证明限制见[唯一验收正文](workers/node-resource-history.md#实际接口材料与-pm-独立验收)。同一[PR #2068](https://github.com/wcyws/xui/pull/2068)交代码/current/catalog，精确merge/Worker验收归档和Git收口取原Issue/消息箱；不据本结果完成其余scope/B范围或F07缺来源目标。

## Node A fixed 可缺历史观察 #2048

原完整snapshot新增独立可缺 `node_a_cycle`，同 owner 只读提供当前/最近计划及last/commit/next、当次execution/安全阶段/observed_at；IPC只投影安全九字段，不泄内部cause。坏段只使本段不可消费，成功NodeID在直接read及default raw保存两入口均核目标。原五段/确认、F11→提交后F12→独立完整raw保存仍各保真实结果；正常GET仅读同库，旧complete不确认当前在线或施限。实现和PM本人不同输入、原poller/零写零SSH/同key新进程-browser亲验见 [PM10 #2048](../PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。


## 按需 Node 持久计数消费者 #1831

PM10 NodeTrafficReader经共享SSH按需执行原snapshot命令，由composition调用原ParseNodeSnapshot，只消费成功traffic段并核source/目标。原六字段及行时间保留，另加Controller read_at；它不证明采集新鲜度或完整性，Node=null仍保方向组。其他段独立错误不抹去有效traffic；不写中心snapshot、不触发F11/F12、不改变polling、readonly runtime_confirmation或Dashboard readiness。见[PM10合同与独立验收](../PM10/workers/node-a-traffic.md#pm独立验收与交付)。

当前 #1823 的 snapshot 保留原五段及可缺的独立 typed runtime_confirmation 段；旧缺段为 unavailable，新段坏只使确认不可消费。确认经同一连续 owner 只读观察当前运行及限制，不从旧持久行推断成功；PM07 本次 Push 的一次 observeUnknown 沿原完整门槛，不扫描历史 unknown。[#1978静态导出](../PM15/workers/static-links.md)的附属只读 consumer 已接入，另按同条来源安全投影当前观察，不能由中心 applied 或旧确认推断运行，也不推进 applied。原 provider/窗口/逐阶段证明见 [运行确认任务](workers/runtime-confirmation.md)。

- 建议波次：Wave 3
- 范围规模：42 个 Function ID / 113 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

建立 Node 指标/事件/状态导出、Controller snapshot 持久化与解析、Dashboard read model。

## 边界

**负责：**
- `internal/controller/telemetry`
- `internal/controller/dashboard`
- `internal/controller/httpapi/dashboard`
- `internal/controller/store/snapshots`
- `migrations/controller/snapshots`
- `internal/node/metrics`
- `internal/node/events`
- `internal/node/ipc/telemetry`
- `internal/node/state/events`
- `migrations/node/events`

**不负责：**
- 配额和到期 enforcement
- 业务 Draft 修改
- 商业监控功能

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM01 node state core
- PM02 node inventory
- PM03 transport for remote snapshots
- PM08单运行配置标识/runtime snapshot contract

**主要交付：**
- 建立 Node 指标/事件/状态导出、Controller snapshot 持久化与解析、Dashboard read model。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Snapshot Repository** — C01-F35, C01-F36, C01-F37, C01-F38, C01-F39
2. **Controller Polling/状态解析** — C22-F01, C22-F02, C22-F03, C22-F04, C22-F05, C22-F06, C22-F07, C22-F08
3. **Dashboard Read Models** — C28-F01, C28-F02, C28-F03, C28-F04, C28-F05
4. **Node Metrics 与事件** — N10-F01, N10-F02, N10-F03, N10-F04, N10-F05, N10-F06, N10-F07, N12-F01, N12-F02, N12-F03, N12-F04, N12-F05, N12-F06
5. **Event State 与 adapters** — N03-F18, N03-F19, N03-F20, N03-F21, N03-F22, N02-F08, N02-F20, N02-F21, N02-F22, N02-F23, C02-F58

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 5 | C01-F35, C01-F36, C01-F37, C01-F38, C01-F39 |
| C02 | 1 | C02-F58 |
| C22 | 8 | C22-F01, C22-F02, C22-F03, C22-F04, C22-F05, C22-F06, C22-F07, C22-F08 |
| C28 | 5 | C28-F01, C28-F02, C28-F03, C28-F04, C28-F05 |
| N02 | 5 | N02-F08, N02-F20, N02-F21, N02-F22, N02-F23 |
| N03 | 5 | N03-F18, N03-F19, N03-F20, N03-F21, N03-F22 |
| N10 | 7 | N10-F01, N10-F02, N10-F03, N10-F04, N10-F05, N10-F06, N10-F07 |
| N12 | 6 | N12-F01, N12-F02, N12-F03, N12-F04, N12-F05, N12-F06 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM01 node state core
- PM02 node inventory
- PM03 transport for remote snapshots
- PM08单运行配置标识/runtime snapshot contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

既有 [Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md) 与 [1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md) 提供固定commit、文件与采用/拒绝理由；按具体接口问题精读，不照搬商业模型或通信拓扑。

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 多节点状态与 Dashboard | `remnawave/panel` | 观察聚合对象和信息架构 |
| 状态/统计字段 | `MHSanaei/3x-ui` | 观察常用管理展示 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `N03-F18` — `EventRepo.Append(event)`
2. `N12-F01` — `AppendEvent(type, payload)`
3. `N10-F01` — `CollectSystemMetrics()`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 已交：Statistics 的 Node 接收观察历史 #2065

Integrating `PM09-2065` 直属 `SUPERVISOR`；唯一 [Issue #2065](https://github.com/wcyws/xui/issues/2065)，分支 `codex/pm09-node-traffic-history`，初始 `73d93417f5941ae36287bb2e27c4a09f19d307fa`。[唯一 Worker 合同](workers/node-traffic-history.md)冻结真实共用 polling→同库追加→按中心接收时间 `[from,to)` 纯读→正常 Statistics 点图/精确表/真实续读及同 DB/key 重开，并同时确定 Worker 可运行材料与 PM 预先不同输入的本人亲验。

本Role要求与提醒：仅交 node scope 原 inbound_total/outbound_total/cycle_usage；保原管理健康、F11/F12、latest、Task 和代理周期。累计不是区间消费，当前 mode 独立读取且不回算历史；零、空范围、缺行、段错误与来源不匹配分别展示，无补零/插值/假时间/ready或执行推断。系统/Xray历史由[系统/Xray历史 #2067](workers/node-resource-history.md)承接；三类scope范围由[本题 #2069](workers/node-scope-history.md)承接，中央B范围及其总览由#2071/[#2073](../PM16/workers/client-b-overview.md)承接，其它Dashboard聚合仍后继，不称完整 C28-F03/C29-F11。通用要求取[USER_REQUIREMENTS](../../user/USER_REQUIREMENTS.md)与[DELIVERY](../../core/DELIVERY.md)。

PM root自有环境 `gpt-6.1-sol/max`、never/full，原生thread/非空turn/权限/列表与fresh指定HEAD已核；启动证据取原Issue/消息箱。仅创建 `WORKER-PM09-2065`，默认 `gpt-6.1-sol/high`：产品含义/直接链已核清，余下为有界schema/范围读/Web集成。所有产品及材料由该Worker单写，PM负责合同/current/catalog、独立产品验收、合并及生命周期/资源收口；唯一正式Worker实际启动、非空turn/配置/列表及v1.1取版回执已核，证据取[原Issue启动记录](https://github.com/wcyws/xui/issues/2065#issuecomment-6211072722)与消息箱。#2060/#2062/#2064、accepted、暂停与指定保全资源保持，不管理独立文档Supervisor。

本片已实现并经PM本人冻结前不同输入/新DB-key亲跑：原默认polling建立真实接收点，正常Statistics真实续页/时间点图/精确表与同库新进程-browser回读、SQL失败显式恢复及纯读保全通过；阶段隔离/第十引用与必要Go-Web/TS/normalbuild亦通过。完整材料、证明边界和剩余scope见[本题验收](workers/node-traffic-history.md#实际接口材料与-pm-独立验收)，精确PR/Worker生命周期取原Issue/消息箱。

## 已交：管理健康与逐入口真实代理检查 #2056

Integrating `PM09-2056` 直属 SUPERVISOR，唯一 [#2056](https://github.com/wcyws/xui/issues/2056)、tracking [#805](https://github.com/wcyws/xui/issues/805)/[#1403](https://github.com/wcyws/xui/issues/1403)，分支 `codex/pm09-node-health-probe-2056`。[唯一任务](workers/node-health-probe.md)给出完整适用spec入口、冻结行为、精确allowlist及材料；摘要不替代正文。

本Role要求与提醒：贯通真实管理健康writer、全部Node卡、逐入口真实代理请求及持久结果、纯读刷新、手动Task和正常Docker/Linux客户端依赖。管理ready与代理可用性分开；每个待监测入口显式选一个现有用户连接、正常计量、每10分钟且错开，不自动选用户、不采用旧研究单Node样本或30秒代理频率。须先读完整适用spec与实际Reference，不能以冻结或已有实现代替要求；PM独立对照spec、生产调用链和亲跑结果验收，文档同PR并完成合并/生命周期收口，不能止于A或PR Ready。来源：[用户原文](../../archive/2026-10-16_USER_NODE_HEALTH_PROBE.md)、[PRODUCT](../../core/PRODUCT.md#dashboard-persisted-snapshot-readiness)、[本轮规则纠正](https://github.com/wcyws/xui/issues/1403#issuecomment-6208047351)；通用约束取[DELIVERY](../../core/DELIVERY.md#责任矩阵)。

管理health writer、全Node卡片、逐入口10分钟真实代理检查及手动Task已实现，PM已以独立新DB/key/用户身份、Lantern/Harbor、真实VM与正常浏览器亲验成功/端口及协议失败/恢复、unknown summary不遮卡、纯读和重开，并核正常Docker及Linux依赖。完整能力/未交范围与验收证据见[唯一任务](workers/node-health-probe.md#pm独立验收与交付)；精确产品合并、唯一Worker验收归档及资源状态取原Issue/消息箱，不据旧会话元数据重派。

原productionProbeSource已实际调用同一C24-F09的applied/xray_json并直接取artifact，不要求URI；[#2208 GECKO native](../PM15/workers/hy2-gecko-native.md)因此沿原接缝消费，成功可uri=null，资格/unsupported仍阻断，不另编协议、存认证或新增监测成功声明。原链亦消费[#2171](../PM15/workers/vless-encryption-export.md)所补F04有效VLESS Encryption公开参数范围；本域不另编协议或存artifact/认证。入口选择、10分钟/手动调度、GET纯读和来源/时间/unknown含义保持。#2171证明的是原导出文件的固定官方Core消费，不据此声明本域新增监测运行成功或当前全局可用。

原productionProbeSource亦经同一F09/F06消费[#2222 VLESS单TCP header-custom](../PM15/workers/vless-tcp-header-custom-native.md)的完整native artifact及URI-null，不另编协议、来源或认证。原applied/显式endpoint/当前Binding-B-A/runtime、选择/十分钟调度/GET及unknown语义保持；本题Worker RAW/TLS和PM独立WS/TLS的原Blob正常链不构成本域新增十分钟监测执行证明。

原productionProbeSource经同一F09/F06自然取得[#2214 VLESS单TCP Sudoku](../PM15/workers/vless-tcp-sudoku-native.md)完整native输入及URI-null；仍先核applied/显式endpoint/当前Binding-B-A/runtime，只读provider与telemetry→app注入的依赖方向保持。原probe选择/十分钟执行与Docker固定客户端配置不改，本题PM3457完整Blob正常链不宣称新增PM09十分钟监测亲验。


## 已交：Node 最近完整观察与正常详情 #2011

原同份已存安全详情的可缺 `sing_box_runtime` 投影仅有 node_id、source、core_version。#2292 的独立运行观察保留原实例失败或缺段后的可信版本，Node 身份或代际冲突明确未知。原 runtime 与实例段接受清单中裸版本 1.14.4、1.14.5、1.14.6，独立运行另核该版 native 摘要；实例仍保绑定 Node、原次来源、绝对字节与节点 UTC。独立段无节点时钟，中心接收时间按原来源读回。字段及历史兼容不变，由用户在正常 Node 详情读取。 [原 #2292](../PM07/workers/sing-box-2271.md#从已保存观察读取独立运行版本-2292) · [#2306](../PM07/workers/sing-box-managed-runtime-2306.md#独立现场与接续) · [固定 .31 同节点 1.14.6](../PM07/workers/sing-box-2271.md#固定-31-的-sing-box-1146-冷初始化)

Integrating `PM09-2011` 直属 SUPERVISOR，唯一 [#2011](https://github.com/wcyws/xui/issues/2011) / [tracking #805](https://github.com/wcyws/xui/issues/805)，唯一分支 `codex/pm09-node-latest-details`。完整结果、授权路径、生产阶段与安全投影、派工前独立 oracle 和必要亲验材料见 [唯一任务](workers/node-latest-details.md)。本次已接通原 30 秒 polling/共享 SSH/CLI/Agent/parser → 同库最近完整观察 → 只读 GET → 正常 Nodes 详情与同 DB/key 重开；原 readiness、F11/F12 及历史运行确认语义保持。Integrating PM16 的 [#2061 Dashboard资源](../PM16/workers/dashboard-node-resources.md)与 [#2063 最近计量/中心A](../PM16/workers/dashboard-node-traffic.md)复用同份安全GET的system/Xray及traffic四scope，按原30秒纯读显示原精确值/单位、逐行updated_at和received_at/read_at、独立未知/错误；A设置另从原中心纯GET读取，历史cycle不与当前quota相减。Node client行不冒中心B或人数，不改本域采集/投影、健康代理或永久ownership，旧值不证明现在执行。

唯一正式 Worker 已交回固定产品和可复跑材料；PM本人审真实diff/provider/consumer，以派工前独立预期、新DB/key亲跑正常生产链、真实阶段失败及同DB-key重开，修正材料命名覆盖后独立核七份完整快照通过。产品与全部授权current/catalog同 [唯一PR #2014](https://github.com/wcyws/xui/pull/2014)；合同、输入/命令/证明限制见唯一任务，精确merge/Worker验收归档/Git资源终态取原Issue/消息箱。

原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。完整latest保存由PollNode独立调用C01-F35附属UpsertObservation；F04仍是原traffic入账阶段。Node接收历史由[#2065](workers/node-traffic-history.md)另调C01-F37追加，不改latest；system/Xray由[系统/Xray历史 #2067](workers/node-resource-history.md)复用原完整raw；client/inbound/outbound由[三类scope历史 #2069](workers/node-scope-history.md)复用同份raw范围consumer；applied与events仍须各自真实来源，不据此完成。

## 当前领域合同（2026-09-12）

- [#2165](../PM07/workers/normal-core-update.md#同次-apply旧-pair限制与确认)只扩26.7.28/26.9.9与对应fixed commit的在线段身份核验及API DTO；原采样/完整raw/历史时间/计量与段隔离保持。Task/Node detail/GET Draft回看安装与原Push来源，最近观察不冒当前确认；重启/恢复不补旧window，无新观测writer或第二部署真相。PM独立核新目标实际online身份和新Agent生命周期，原同库保存观察按其时间/来源回看，最后原probe持久真实新版本；完整原件与边界取同一合同。

- [Node完整自治恢复 #2139](../PM14/workers/node-recovery.md)由唯一integrating PM14贯通本域N03-F21/F22、N12-F04/F05、N02-F20/F21与直接消费者，永久ownership不变。包保存实际完整原件；state.import活动handler仅准备交回，真正换库在外层CLI。原同一manual/scheduled probePoller.WithRecovery排空Read→F11→F12后恢复caller使用原纯贡献repo，完成后回正常poll/store/观察；traffic可缺recovery仅搬运Node持久坐标依据，不改真实scope/cycle/time或建立第二账本。
- [PM10 #2016](../PM10/workers/client-observation.md)已接通并经PM独立生产亲验最近持久观察的新只读 consumer：当前 Binding（含disabled）节点的原 C03-F04 安全详情，仅取精确 Client 的可用确认 `client_eligibilities` 三字段、原 observed_at/received_at 与本次 read_at，和中心当前 B 比较历史值。缺观察/可用确认/Client 未知，真实存储/完整解析失败保原错误；不从 decisions/traffic/running 行推 B，不改本域 parser/poller/完整 writer/F11-F12，不建立第二账本或当前执行保证。正常嵌入SPA/同key重开、真读取失败恢复、16表纯读及原positive raw来源/hash的PM亲验原件与限制取该任务。
- 采集和传送节点实际运行配置标识、状态、用量观察与来源/时间；[正常 Relay](../PM11/workers/normal-reality-relay.md)的 runtime_confirmation 决定 scope.type=service，与普通 Client B 分开；online 仅排除同代可信 service map 精确命中的 Core key，其它未知 key 仍 unavailable，安全 client_ids/时间/历史语义保持；为 PM07未知回执提供真实状态核对，为 PM10补账提供节点持久累计观察。
- 本次 Push 丢回执复用一次真实 SSH snapshot/parser；原 running_config 持久行和日常 StoreNodeSnapshot traffic 入账不推进 applied。#1823 独立运行确认须来自本人整体成功 Apply 的有效连续 owner 窗口，完整证明当前 revision 与已执行限制才由 PM07 推进 applied；重启/恢复、失效或限制未执行仍 unknown，不扫描历史或重放。完整门槛与证明见 [当前任务](workers/runtime-confirmation.md)，[#1789 原债](../PM07/workers/center-push-1789.md#首轮-provider-反证与-unknown-边界)保留历史。
- PM10是全局B账本与去重归并唯一owner；PM09不建立第二份可裁决额度账本。中心离线后的旧快照不能显示成实时全局额度或节点已执行的新限制。 [#2050 B fixed](../PM10/workers/client-b-auto-cycle.md)由 PM10/PM00 正常 root 独立中央检查 current Client/plan；不由本域 NodeList/poll/SSH 成功驱动。原 F11/manual/due 沿同 DB 成功写提交顺序，晚到 delta 入当前 cycle，原 F11→F12→独立 raw 保持；普通 F12 不修改旧自动周期结果。
- Dashboard消费真实 read model；provider缺失返回unavailable，单节点离线可报告可信not_ready，不阻塞Controller或其他节点服务。

## 当前状态

领域 tracking：[Issue #805](https://github.com/wcyws/xui/issues/805)。前次 [C22-F01 已持久节点贡献默认 30 秒定时拉取子片](workers/c22-f01-schedule-node-polling.md) / [#1447](https://github.com/wcyws/xui/issues/1447) / [唯一产品 PR #1451](https://github.com/wcyws/xui/pull/1451) 由独立 `PM09-1447` / thread `01a0d345-b650-7d63-b85e-423c3072129b` 在唯一分支 `codex/pm09-c22-f01-schedule-1447` 集成；源基线 `98532277` 已取得 Supervisor 仅 STATUS `6884661d`，task/README 先以 `923a4a93599856e8d06522d77c405c5a51b9ef2a` 冻结。唯一正式 `WORKER-PM09-1447` / thread `01a0d34a-2934-7b71-a681-181ad936ce67` 从项目 detached 树启动；实际 gpt-6-sol/high、完全访问/never、capi 自有环境与 App Server 列表均已核。Worker 最终 fixed `f6dbf1596b9b9b736df82333a7e6958ca68f36d8`，返修 turn `01a0d356-5a99-7412-9458-3377c25b21dd` 自然 completed/error=null；PM 已按交付 53 accepted。产品合并与 Worker 精确归档/回收终态由 #805/#1447 保存。

PM 在 fixed `f6dbf159` 的唯一产品分支独立运行 `GOCACHE=/work/xui/.local/pm09-c22-f01-1447/gocache TMPDIR=/work/xui/.local/pm09-c22-f01-1447/tmp CGO_ENABLED=0 /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=3m -run '^Test(ScheduleNodePolling|NodePollingScheduler)' -v ./internal/controller/telemetry`：4 顶层 PASS、0 SKIP、包 64.479s；gofmt 与 diff check PASS。真实两持久 Node、动态第三 Node、隔离 Agent/CLI/SSH→F11 同库入账，一节点真实失败仍保 cause 且另一节点正 B 与水位由 F05/F07 读回；实际默认 30 秒第二轮 F11 返回 0 新增，取消后再等完整周期无轮询。真实 NodeRepo 首次 List 时间戳失败保 `time.ParseError`，运行 List 失败/下轮恢复另由定向测试证明。只有调用方组装后可用的已持久贡献定时拉取；PM00 生产注入、Agent 周期、完整 F01/F02/F04/ready/applied 均未闭合，不计完整 F01 三点。此 fixed 验收本身不代表产品 PR 已合并。

上述为 #1447 fixed 时点。当前生产消费由 PM00 [#1456](https://github.com/wcyws/xui/issues/1456) / [PR #1459](https://github.com/wcyws/xui/pull/1459) 接通：正式 `runController` 在迁移及 `BuildController` 后，复用同一 DB、现 Node repository 与共享 SSH manager 组装 C22-F01/F02/F03/F04→F11；现 `StartController` 以原 child context 启动，取消先于 owned SSH 关闭。PM 独立定向验收两持久 Node/隔离 Agent/真实 CLI/SSH 的默认 30 秒第二轮完成屏障，F05/F07 正 B、水位与重复不重计，命令2项加 app6项 PASS、0 SKIP；任务证据在[PM00 本片](../PM00/workers/c00-f04-production-node-polling.md)。这是已持久贡献轮询的生产入口，Agent 周期、完整 F01/F02/F04、三字段 readiness 与 applied 仍独立。

前次 [C22-F02 单节点 SSH snapshot→既有 traffic 入账](workers/c22-f02-poll-node-snapshot.md) / [#1439](https://github.com/wcyws/xui/issues/1439) / [唯一产品 PR #1441](https://github.com/wcyws/xui/pull/1441) 已完成并合并。正式独立 PM `PM09-1439` / thread `01a0d2f2-1fe7-73e1-9114-447cb01dcfbe` 集成的产品 fixed/head、真实 SSH/Agent/CLI→同 Controller DB F05/F07 的 3 顶层+6 子场景 PASS、0 SKIP、Worker 自然归档与资源收口见 [#805 最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5812580561)及[固定验收](https://github.com/wcyws/xui/pull/1441#issuecomment-5812529626)。只闭合单节点 Run→F03→F04→F11 traffic 子片，不计完整 F02 的 3 点，不宣称 scheduler/latest/readiness/applied。

前次 [C22-F04 成功 traffic 段入账子片](workers/c22-f04-store-traffic-observation.md) / [#1427](https://github.com/wcyws/xui/issues/1427) / [唯一产品 PR #1429](https://github.com/wcyws/xui/pull/1429) 由正式独立 PM `PM09-1427` / thread `01a0d299-3eb9-7d82-8b2d-c887ef598034` 集成。分支 `codex/pm09-c22-f04-store-traffic-1427` 已取得 Supervisor 纯 STATUS 的 main `dbe4e65447c1ac6128b21ba425301e91ae767134`，冻结 task `c05747489761bcac81fdaf0b21feffabbd2201c8`。唯一正式 Worker `WORKER-PM09-1427` / thread `01a0d29e-25a1-7401-b3df-6af3d1bafb67` 在项目内 detached 工作树交付 fixed `e714aa54fdacb960379684e7c9746ca9a5963008`；非空 turn `01a0d29e-7c8a-7d91-87c9-ef3b515a0e8a` 自然 completed/error=null，模型/权限/列表与 capi 自有环境已核，PM 在消息箱 accepted。PM [固定产品验收](https://github.com/wcyws/xui/pull/1429#issuecomment-5811082614) 独立运行三项定向 PASS、0 SKIP、包 0.321s；合并与精确资源终态见 #805/#1429。本片不代表完整 F04 或生产 polling。

前次 [C22-F03 版本化纯解析](workers/c22-f03-parse-node-snapshot.md) / [#1390](https://github.com/wcyws/xui/issues/1390) / [PR #1391](https://github.com/wcyws/xui/pull/1391) 已结束，包含 N02-F08 唯一必要的 data 版本补充，只新增 C22-F03 的2点。完整 response raw→同源五段 typed NodeObservation 已通过 [PM独立验收](https://github.com/wcyws/xui/pull/1391#issuecomment-5751158115)：3 parser + 4 handler顶层PASS、0 SKIP，0.450s/0.657s。Worker fixed `db00b718`，PM fixed `e31f08e8`，两处产品树一致；合并/精确回收终态见 #805/#1391。

前次 C22-F03 的 PM `01a0bfa4-3987-7552-af4e-bf296656aa75`、Worker `01a0bfa6-7aca-7e91-94b4-61074a91e5c2` 均已自然结束；其历史模型、路径、验收与归档证据见[任务记录](workers/c22-f03-parse-node-snapshot.md)和 #805，不作为当前派遣状态。原手动停止只属于旧轮。

PM01 snapshot CLI已由 [#1389](https://github.com/wcyws/xui/pull/1389)交付，main `a789d0c9`已对齐。其公共envelope检查与原字节写出不解码或过滤data，因此可承载本片实际版本字段；未重复其验收。

[N02-F08](workers/n02-f08-handle-snapshot.md) 原 #1385/#1386 已合并 `1be5af57505f8386102abbde511ce5859f3932cf`；[独立验收](https://github.com/wcyws/xui/pull/1386#issuecomment-5750889644)及[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750914656)保存原五段 wire、4 PASS/0 SKIP、自然归档及资源回收。旧 PR 未提供 data.schema_version；版本补充只属于本次 #1390。

[N10-F07](workers/n10-f07-get-node-snapshot.md) 已沿 #1381/#1382 交付，merge `551861995ac6c567de2a8295e76992124452b1ef`；[独立验收](https://github.com/wcyws/xui/pull/1382#issuecomment-5750760469)证明真实五源服务，2 PASS、0 SKIP。原 PM/Worker 自然完成归档、50c4/a2f0 与唯一分支已回收；[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750773385)保留 fixed/final/merge、额度恢复及自然生命周期，不恢复旧 Role。

[N10-F06](workers/n10-f06-build-node-snapshot.md) 已沿 #1379/#1380 交付，merge `40f41f8b930767d8c961f61125aa96c0c6c1886d`；[独立验收](https://github.com/wcyws/xui/pull/1380#issuecomment-5750483090)证明真实五来源与原 DTO/error，3 PASS、0 SKIP。原 PM/Worker 已自然完成归档、4116/9b10 与唯一分支已回收，详见 [最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750497059)，不得恢复重做。

[N10-F05](workers/n10-f05-collect-certificate-snapshot.md) 已沿 #1375/#1376 交付并自然收口，merge `db93e933b31cc0e8f582ea2a681167469f3a174a`；原 Worker/PM 均已自然完成归档，最终 Git/回收证据见 [#805 最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750368332)。同 DTO/error、真实安装→F07→collector 和限制见 task。
[N10-F02](workers/n10-f02-collect-xray-metrics.md) 已沿 #1365/#1366 交付并自然收口，[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749990541)保留固定树与生命周期；实际 Core/proc 及 systemd/IPv6 验证限制仍见本页末和 task。

[N10-F01](workers/n10-f01-collect-system-metrics.md) 已沿 #1360/#1361 交付并自然完整收口，真实系统来源和验证限制见 task，[最终生命周期包](https://github.com/wcyws/xui/issues/805#issuecomment-5749752428)。

[N10-F04](workers/n10-f04-collect-traffic-snapshot.md) 已沿 #1357/#1359 交付并完整收口，真实 Node SQLite/provider 两项验证与旧 Role 生命周期见 [#805 最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749632046)；本轮不重验。第二轮文档修复有效证据保留于 [修复报告](DOCUMENT_REPAIR_1303.md)。

- **持久 Dashboard 读链已装配**：C01-F35/F36 [SnapshotRepo](workers/c01-f35-f36-snapshot-repository.md)（#1150）、C28-F01 [PersistedSummaryReader](workers/c28-f01-persisted-summary-reader.md)（#1153）均已合并。PM00 `RunControllerMigrations` 注册 migration 2007；`cmd/xpanel-controller/main.go` 用同一 DB 构造 NodeRepo/SnapshotRepo 和 reader，经 `BuildController` → `Services` → `BuildRouter` → C02-F58 对外服务，PM16 production REST 消费真实 summary。
- **已持久贡献 polling 已被生产消费**：#1447 提供真实持久 Node 全集的默认 30 秒调度，PM00 #1456 已在正式命令中接入同库 F11 与共享 SSH。`StartController` 对缺失或同步失败的可选组件仍记录 `APP_COMPONENT_UNAVAILABLE/component=node_polling` 并继续 HTTP；persisted reader 的可信性仍由 Node 全集和实际 Snapshot/freshness 独立决定。
- **最近任务已被消费**：C28-F04 [RecentTaskReader](workers/c28-f04-recent-tasks.md) 已随 #1115 合并，PM00 `TaskListReader`/C02-F76 `GET /api/v1/tasks?limit=...` 已接通；PM16 独立 TasksPage 使用真实列表。Task 数据不进入 C28-F01/C02-F58 summary。
- **N10-F03 已迁移**：#1184 已用 `RunningConfigSnapshotCollector` 替换旧双槽 collector；PM08 为该片 integrating owner，永久 owner 仍为 PM09。它只读持久状态，不确认真实进程已运行。

N02-F08 snapshot JSON wire 已沿 #1386 合并 `1be5af57`，本地 F07→handler→现有 command 入口已独立验证。C22-F03 纯解析、PM01 snapshot CLI、F04 成功 traffic 入账、C22-F02 单节点 SSH、#1447 可调用定时调度及 PM00 #1456 正式命令的已持久贡献轮询依次接通。PM01 [#1433](https://github.com/wcyws/xui/issues/1433) 已把同一迁移 Node DB/Meta 身份及真实五源装配到 `xnode-agent` 的 `snapshot` UDS，并以隔离真实 Agent→CLI 进程链验证；配置、DB、PEM 和 socket 目录须预备。最近完整观察保存和正常纯读详情已由#2011接通；仍需闭合完整 polling 与 history/applied 编排；Node 生产注册/发布、事件导出及其余 Agent 命令/周期；本次 Push 有限运行确认已按 #1823 接入 PM07，完整 polling/history 编排仍独立。证书真实 producer 与 reader 已交付：PM12 N09-F05 [#1370](https://github.com/wcyws/xui/pull/1370)生产文件安装与同库 Meta 记录，N09-F07 [#1374](https://github.com/wcyws/xui/pull/1374)读取指定 PEM/fullchain，提供 PM12 永久所有的 CertificateSnapshot/CertificateSnapshotError/InstallationResult，见 [F07 task](../PM12/workers/N09-F07.md) 与[最终包](https://github.com/wcyws/xui/issues/1030#issuecomment-5750283006)。N10-F05 已交付并独立验收原样委托同一 DTO/error；当前 PEM 事实与最近持久安装结果非跨介质原子，不推断签发/续签/Core-loaded/ready。三字段 readiness Snapshot 不承载完整运行配置、用量贡献或事件合同；这些目标继续按 PRODUCT/catalog 推进，不由局部 collector 交付代替实现。

### C28-F01/C02-F58 dashboard summary read-side HTTP contract — Issue #625 / PR #626

本节保存 summary consumer 合同；#625/#626 为 seam/handler 的交付来源，后继实现与装配见上方当前状态。

#### Contract IDs

- `PM09-DASHBOARD-SUMMARY-HTTP`
- `PM09-DASHBOARD-SUMMARY-DTO`
- `PM09-DASHBOARD-STATE-MACHINE`
- `PM09-DASHBOARD-READER-SEAM`
- `PM16-DASHBOARD-REST-HANDOFF`

#### HTTP and DTO contract

- Exact route：`GET /api/v1/dashboard/summary`。成功经 common envelope 返回 HTTP 200；`data` 仅含 `state=ready|not_ready`、`generated_at`、`source.kind=persisted_node_snapshots` 与 `source.observed_at`。时间为 Go `time.Time`，wire 为 RFC3339/RFC3339Nano；不虚构统计数量。
- 已实现的 `telemetry.NodeSnapshot` 为 `node_id/state/observed_at`，单节点 `state` 接受 `ready/not_ready/offline`；`offline` 参与可信聚合时产生 `not_ready`，不成为顶层 DTO state。
- reader 枚举完整配置 Node 集合，freshness 固定 90 秒。无配置 Node、任一观测缺失/不完整/未来/过期、不可信或 list/read failure 均返回 `CodeUnavailable`；完整 fresh 集合任一 `offline/not_ready` 则 `not_ready`，否则 `ready`。`source.observed_at` 取最早观察；`generated_at` 为本次生成时间。
- reader 缺失/typed-nil、失败或不可信 provenance 不得变为空成功；domain `CodeUnavailable` 经公共映射为 HTTP 503 / `UNAVAILABLE`。handler 保留 reader 和 response-writer cause。
- readiness 产品目标以 [PRODUCT](../../core/PRODUCT.md#dashboard-persisted-snapshot-readiness) 为准；持久数据可读不证明采集持续正常或真实运行已确认。

#### Signatures

```go
dashboard.SummaryReader.GetDashboardSummary(context.Context) (dashboard.Summary, error)
httpapi/dashboard.NewSummaryHandler(reader)
(*SummaryHandler).HandleDashboardSummary(http.ResponseWriter, *http.Request) error
```

#### Handoffs and reachability

- PM00 已完成 `SummaryReader` → `Services` → `BuildRouter` 注册；HTTPServer lifecycle、composition、cancel/wait 和资源责任仍由 PM00 管理。
- PM16 production REST 已消费本 route 和 common envelope；200 显示 readiness/provenance，503 显示 unavailable，不使用 mock counts或fallback；#2056每30秒纯读summary/cards，GET不触发采样或重试。
- route、REST 与 concrete HTTP lifecycle 分别由 #628、#630、#632 接通；后继真实 command 与 embedded 生产产物已经交付。接口证据见 [summary task](workers/dashboard-summary-read-contract-625.md)。

### C22-F01 polling/provider availability contract — Issue #621

#621 是已结束的 polling seam 合同来源；PM00 consumer 的固定来源为 #619/#620、merge `36f172102f5708af395dfb2aa67b6e25a46fba82`。当前领域 tracking 为 #805。#1447 已交可调用的 `NewNodePollingScheduler(nodes.NodeLister, *NodeSnapshotPoller)`；#1456 正式命令在 `BuildController` 后注入同库/共享SSH的生产 scheduler。本节按现行代码描述。最小三字段 Snapshot 已存在；N02-F08 已交付完整五段命令 JSON，见本页命令出口合同；版本化纯解析见下方 C22-F03；完整存储编排仍为后继目标。

#### Contract IDs

- `C22-F01-PROVIDER-SEAM`：provider 同步初始化/注册 seam。
- `PM09-READINESS-SOURCE`：持久 read model 的真实可用性来源。
- `PM09-CONSUMER-CONTRACT`：PM00/PM16 消费边界。

#### C22-F01-PROVIDER-SEAM

- 构造器只绑定调用方给出的持久 Node 全集 source 与现 F02 poller；同步首次 List 失败保 cause 且不启动。成功后首轮立即异步，后续固定每 30 秒重读全集并串行 PollNode；运行 List/poll 失败用 `NODE_POLL_SCHEDULE` 的 `phase`、`node_id`（poll）及原 `cause` 诊断，单节点失败继续，取消停止。真实双 Node/同库 F11 入账与读回、重复不重计见 [#1447 task](workers/c22-f01-schedule-node-polling.md)。
- `ScheduleNodePolling(context.Context) error` 使用 caller-owned lifecycle context；provider 观察取消，不取得额外生命周期所有权。
- 返回 nil 只表示真实 node source/poll dependency 完成同步初始化/注册、后台工作开始并随 context 取消停止；不表示已有 Snapshot、节点 online、telemetry fresh 或 Dashboard ready。成功启动后，具体 scheduler 的 `Wait()` 等待 done 真正关闭，`StartController` 在取消后实际 join，再关共享 SSH/交 caller 关闭 DB；[#2133 Controller 恢复](../PM14/workers/controller-recovery.md)沿此屏障换库，不把 cancel 或 nil 当工作已完成。
- 缺失或 typed-nil scheduler、同步初始化失败均不阻塞 Controller HTTP/API/SPA；PM00 diagnostics 保留原始 cause。HTTP lifecycle/cancel/wait/resource close 仍由 PM00 管理；完成屏障只供实际已启动 scheduler 使用，不新增生命周期 owner。
- C22-F02 仍需形成真实单节点 offline/not_ready 观察并继续其他节点；provider-wide 故障若导致持久 read model 不可信或过期，读侧按实际数据返回 unavailable。scheduler 初始化结果不能代替独立 reader 的可信性判断。
- 已交可调用 scheduler 的默认 30 秒周期不同于 reader 的 90 秒 freshness。本节不新增 retry/backoff 或冻结额外恢复策略，也不宣称 full polling 已实现。 #2050 的 1 秒中央 B loop 为独立消费者，不新增 C22→reset 调用；本域原 cadence/provider 及最近观察历史本义保持。

#### PM09-READINESS-SOURCE

- Dashboard 的现行来源是 C01-F10 配置 Node 全集与 C01-F36 persisted Snapshot provenance/freshness，按上方状态机判断；不是 scheduler 返回值、空 snapshot 或 mock/no-op。
- polling 组件自身缺失/失败仍须如实显示 unavailable/not-ready，不能用可信历史观察冒充后台组件健康。当前 startup 仅记录诊断，summary DTO 只表述持久 Snapshot readiness；完整采集和组件状态展示仍需后续闭合。N10-F04 的持久累计贡献不适用上述 90 秒 freshness：旧累计仍可能尚未入账，三字段 readiness 不承载这些贡献。
- `CodeUnavailable` → HTTP 503 / `UNAVAILABLE`；PM16 只显示真实 API 结果。

#### Ownership boundary

- PM09：C22-F01 orchestration、C22-F02 poll、C22-F03 typed NodeObservation parser、C22-F04 存储编排、C01-F35/F36 独立readiness与完整观察persistence、read-model provenance。F04保原traffic→F11/F12，#2011由F02另调完整观察保存；最近完整观察/只读详情已接通，可信三字段由#2056独立management_health写入；#2065追加完整raw供Node范围读，#2067消费system/Xray，#2069补client/inbound/outbound范围，#2077沿原resource-history增加xray_online身份历史与正常Statistics；不代表applied或完整F04。
- PM00：composition root、HTTP lifecycle/cancel/wait/resource close；PM16：production REST/UI；PM03：SSH。已有 command/lifecycle/REST 不再列作未来 blocker。
- C01-F35/F36只负责readiness/latest，#2065的C01-F37/F38负责独立Node接收观察历史与真实范围读，不替代PM10账本或PM07 applied核对。#2067系统/Xray、#2069三类scope与#2077在线身份历史复用同份raw范围读；中央B正入账范围由[PM10 #2071](../PM10/workers/client-b-history.md)专属同tx历史provider供C28-F03消费，不从raw回填或扩为第二份账本；完整聚合仍后继。

#### PM09-CONSUMER-CONTRACT

PM00 以两个独立依赖接入可选 `NodePollingScheduler` 和 `SummaryReader`；正式命令在 `BuildController` 后赋入真实 production scheduler，仍保留缺失/同步失败的可选能力合同。前者的启动诊断不覆盖后者可信数据，HTTP 不因 polling 缺失停止。PM16 通过 C02-F58 读取 readiness，区分 ready/not_ready/unavailable；本合同不新增 endpoint、DTO 或 schema。

## N10-F03 单运行状态交接（#1182 / #1184）

`RunningConfigSnapshotCollector.CollectRunningConfigSnapshot()` 经 `RunningConfigService.GetRunningConfig()` 返回原始 `*RunningConfigState,error`；缺记录 nil,nil，未核实 source 与读取错误原样保留，不把旧 active 当作运行成功。完整字段与迁移依据见 [PM08 唯一任务](../PM08/workers/running-state-1182.md)，PM09 当前 collector 合同与固定历史证据见 [N10-F03](workers/n10-f03-collect-slot-snapshot.md)。本片未接中心 polling、Dashboard 或生产 Agent composition；其他 state、raw baseline、配置/二进制和必要失败恢复合同保持有效。

## 接口与任务证据

以下本地技术说明可直接恢复相关接口；固定历史验证仅证明对应提交，不是本轮产品测试或现行整链验收。

- [C22-F01 已持久节点贡献 30 秒定时拉取](workers/c22-f01-schedule-node-polling.md)
- [SnapshotRepo C01-F35/F36](workers/c01-f35-f36-snapshot-repository.md)
- [PersistedSummaryReader C28-F01](workers/c28-f01-persisted-summary-reader.md)
- [RecentTaskReader C28-F04](workers/c28-f04-recent-tasks.md)
- [Dashboard summary HTTP](workers/dashboard-summary-read-contract-625.md)
- [C22-F02 单节点 SSH snapshot 与 traffic 入账](workers/c22-f02-poll-node-snapshot.md)
- [C22-F04 成功 traffic 段入账](workers/c22-f04-store-traffic-observation.md)
- [C22-F03 版本化纯解析](workers/c22-f03-parse-node-snapshot.md)
- [N02-F08 命令 JSON 出口](workers/n02-f08-handle-snapshot.md)
- [N10-F07 结构化快照服务](workers/n10-f07-get-node-snapshot.md)
- [N10-F06 单次节点快照组合](workers/n10-f06-build-node-snapshot.md)
- [N10-F05 证书快照 collector](workers/n10-f05-collect-certificate-snapshot.md)
- [N10-F02 本机 Core 指标](workers/n10-f02-collect-xray-metrics.md)
- [N10-F01 本机系统指标](workers/n10-f01-collect-system-metrics.md)
- [N10-F04 累计贡献 collector](workers/n10-f04-collect-traffic-snapshot.md)
- [N10-F03 单运行配置 collector](workers/n10-f03-collect-slot-snapshot.md)
- [N10-F03 migration consumer 断言修正证据](workers/n10-f03-v5-consumer-assertion.md)
- [第二轮逐文件修复报告](DOCUMENT_REPAIR_1303.md)

## N10-F04 累计贡献边界

N05-F07 已交付；N10-F04 `NewTrafficSnapshotCollector(provider).CollectTrafficSnapshot()` 只委托同一 provider，直接保留 PM10 `TrafficContributionSnapshot` 与 error。caller 从同库 node.id 构造真实 snapshotter，collector 不管理 DB、不覆盖 NodeID。四 scope lifetime/cycle/逐行 UpdatedAt 原值保留；node 两 total 是 inbound-total/outbound-total，client 本地 cycle 不代表中心 B 周期。正常 node:null/三[] 表示没有持久观察，不能推定 ready 或实际零流量；失败不能掩盖为空成功。旧行、解绑 client、缺 node 的 client 均保留。Source/UpdatedAt 仅持久来源/逐行写入时间，不证明在线、实时、完整批次或统一采样时间。

外层 N10-F06 已组合原贡献 DTO/error 与各段 duration，见下方接口；采集传输编排仍独立，不扩三字段 readiness，不宣称 IPC/SSH/production polling/中心持久贡献已通。PM10 拥有累计源及中心 B 账本，F11 lifetime 水位/F12 资格与完整策略/Push/Apply 独立，不能把旧累计按 raw-reset ComputeDelta 重加。

## N10-F01 本机系统指标边界

`CollectSystemMetrics() SystemMetrics` 返回八段 nullable typed 观察和分段 `Unavailable` 原因；读取失败不伪装 0、不短路无关段。CPU 为本次 100ms aggregate busy（排除 idle/iowait）；load 为 1/5/15 分钟原值；memory/swap/根文件系统为 bytes，disk free 使用 Bavail；全部网卡逐项累计 rx/tx bytes，含 loopback/virtual、不合计；uptime 秒、kernel release。Linux sysinfo 为 load/swap/uptime 来源，uname 为 kernel 来源；CPU/memory/disk/net 使用固定 gopsutil v4.26.8，详细 provider 口径、依赖和 Reference 采用/拒绝见 task。

系统各段为近邻只读观察，不宣称原子统一时刻、完整遥测已通或用户 B 账本值；无历史缓存/EMA/daemon/重试/网络探测。N10-F06 已原样组合系统观察；`snapshot` IPC/Agent 生产装配见 PM01 #1433，SSH/polling 与完整 Agent 仍独立，原 N10-F03/F04 与 readiness/TrafficContributionSnapshot 不变。

## N10-F02 本机 Core 指标边界

`NewXrayMetricsCollector().CollectXrayMetrics(ctx) XrayMetrics` 只读固定 `xray.service`，单次复用 PM08 N04-F05 的 PID/RSSBytes/StartedAt/ExitStatus。活进程版本来自 `/proc/<pid>/exe version`；同PID fd inode及net表给出IPv4/IPv6 TCP LISTEN和未连接、已绑定端口的UDP，不含其他进程socket。`AutomaticRestartCount` 是systemd NRestarts的自动重启计数，非手动/历史重启总数，服务下次非自动start或reset-failed可清零；collector不改计数。

四个nullable段加`Unavailable`原因文本：失败不伪装0，独立成功保留；PID0是合法runtime，版本和监听明确不可用；正常无socket是非nil空列表。近邻观察非跨源原子快照，PID/版本/监听不证明配置应用或业务ready。无新依赖/cache/daemon/retry/公网探测/系统修改；F01/F03/F04不变。真实官方Core/proc验证已通过，当前容器PID1为supervisord，systemd成功接口使用明确protocol fixture，未注入真实失败另验；不宣称真实systemd部署验收。完整接口、Reference及可复查证据见[本片task](workers/n10-f02-collect-xray-metrics.md)。F06 已原样组合 Core 观察；`snapshot` 传输/Agent 生产装配见 PM01 #1433，其他命令、SSH/polling 仍独立。

## N10-F05 证书快照消费边界

`NewCertificateSnapshotCollector(provider).CollectCertificateSnapshot() ([]cert.CertificateSnapshot, error)` 一次调用 N09-F07，保留同一切片、字段与原 error；PM12 永久拥有 DTO/CertificateSnapshotError/InstallationResult。caller 用同库 Meta 构造 `cert.NewCertificateSnapshotReader(meta)`；collector 不直接碰 Meta 或文件、不复制类型、不扫描、不读 key、不缓存/重试/fallback。正常无记录保非 nil 空；Meta/decode/read/parse 失败保 nil 与 typed cause。

真实本地生成 PEM/key → 生产 F05 安装 → 同库 Node migration/Meta → F07 → collector 的测试及 PM 独立运行证明实际字段、持久结果时间、正常空、query_only 只读/字节不变、reopen、缺文件与真实 SQLite 错误。切片和错误身份/一次调用另有最小薄委托证据；未重做 F05/F07 全矩阵，未做 CA/DNS/生产安装。当前证书内容与最近持久安装结果不是跨 DB/文件原子观察，不推断签发/续签/Core-loaded/ready。N10-F06 已原样组合证书观察；`snapshot` IPC/Agent 生产入口见 PM01 #1433，SSH/polling/完整 Agent 与自治仍独立，collector 与外层仅提供本机调用能力。完整 Reference、证据和收口见 [task](workers/n10-f05-collect-certificate-snapshot.md) 与 #805。


## N10-F06 单次节点快照组合

`BuildNodeSnapshot(ctx, NodeSnapshotCollectors) NodeSnapshot` 同步调用已绑定的 System/Xray/RunningConfig/Traffic/Certificates 五来源各一次，保原Value/独立Duration/Err、内部Unavailable与合法空；失败不短路其他独立段，nil外层Err不表示完整成功或ready。已绑定的 CertificateAutonomy、ManagementHealth、RuntimeConfirmation、NodeACycle及[XrayOnline #2075](workers/node-online-observation.md)各自组合为可缺独立段；只有online段表达固定Core同代/能力/身份映射后的最近ClientID集合，不推广为整份snapshot统一观察时间。来源DTO与原cause不转换，不以在线段失败否定原计量/进程/健康。

真实生产 Node SQLite/Meta node.id→运行配置 service/collector、CounterRepo→累计出口/collector，与本机系统/Core 和真实本地证书安装→F07→证书collector，已经由三个定向用例及 PM 独立运行证明组合调用。包含原持久证书结果/时间、旧四scope累计及不同逐行时间、只读、缺 PEM、具体 SQLite cause、独立成功和一次调用/耗时证据。此 Go DTO 没有 wire/error 编码或新身份/统一时间；未改 Controller `node_id/state/observed_at` readiness，不宣称原子观察、完整遥测/Agent/ACME/Core-loaded 或真实 systemd 部署。Reference、固定提交、命令及生命周期见 [task](workers/n10-f06-build-node-snapshot.md)。

[证书 #2127](../PM12/workers/node-certificate-autonomy.md)的独立可缺 `certificate_autonomy` 由 Node cert.Service 收集，沿同一 value/duration_ns/error 组合、IPC、parser及持久安全详情投影。它分别保 policy 收到时间、最近实际操作、当前/中断操作与最近 check；F07 原 PEM/install 段不变。扩展失败或 NodeID 错配只使本段不可消费，不据旧 success/NotAfter/PID确认续签或当前运行。完整 wire 与外部证明边界取该任务和 API_COMMANDS。

## N10-F07 结构化快照服务出口

`NewNodeSnapshotService(collectors NodeSnapshotCollectors)` 只绑定caller提供的五源及可缺扩展collector，constructor不采样、不拥有DB/provider生命周期；`GetNodeSnapshot(ctx)` 每次原样调用F06一次，保同context与各段Value/Duration/Err。包括[XrayOnline #2075](workers/node-online-observation.md)在内的可缺段每次重新观察，缺源/错误和可信成功空分开；原五源/health/confirmation/cycle含义保持，无cache、统一时间或ready推断。

同一 service 的真实空→填充→缺 PEM→SQLite cause 与最小 context/once/identity 用例已独立验证。来源为本机 OS/Core 真实观察或 Unavailable、同库 Node migration/Meta node.id/运行配置/CounterRepo，以及实际本地安装→PM12 F07→证书 collector；旧累计/解绑行、逐行时间、原证书安装结果保留，query_only 与 readback 证明只读。仅本机结构化 Go 服务，不含 JSON/error codec、stdout、IPC/SSH/polling/生产 Agent、CA/full ACME/Core-loaded 或实际 systemd 部署。实现、Reference、固定证据与生命周期见 [task](workers/n10-f07-get-node-snapshot.md)。


## N02-F08 命令 JSON 出口

`telemetry.NewSnapshotHandler(NodeSnapshotProvider) command.Handler` 绑定真实 `*metrics.NodeSnapshotService`，一次请求调用一次 `GetNodeSnapshot(ctx)`。命令 `snapshot` 使用既有 `command.xui/v1` 信封，示例 `{"schema_version":"command.xui/v1","request_id":"snapshot-1","command":"snapshot","payload":{}}`；无业务参数。PM01 #1433 已在生产 `xnode-agent` 中绑定真实五源并注册该 handler；信封/版本/分帧仍由 PM01 common 处理，其他命令与调度另片。

实际 `data.schema_version="snapshot.xui/v1"` 由本次 #1390/#1391 增补，区别于request的 `command.xui/v1`，不追记为旧#1386提供。JSON 五段 `system/xray/running_config/traffic/certificates` 各含 `value`、`duration_ns`（int64 纳秒）、`error`（null 或原 Error() 文本）。可缺 `xray_online` 沿同一形态独立编码，成功保Node/source/revision/Core/version/observed_at/原ClientID去重集合，失败仅安全原因码而内部cause保持；不输出IP/boot/file/endpoint/credential。Value 使用原 DTO/JSON 字段和单位，不复制 PM10/PM12 来源真相。F01/F02 的内部 Unavailable 保留；正常空与实际错误区分，段错误和其他成功数据一起传输。handler 只在请求解码或 JSON 编码失败时返回 error；正常输出的 command `ok=true` 不代表节点 ready。Current PEM 与持久 LastResult.Time、旧累计/解绑 client/逐行 UpdatedAt 原样保留，多源与 DB/文件非原子，无90秒过滤或完整 NodeDTO 覆写三字段 readiness。

冻结合同、实际实现/验收与固定生命周期由 [本片 task](workers/n02-f08-handle-snapshot.md) 和 #805/#1386 保存。真实生产 SQLite/本地证书安装→F07→handler→registry/net.Pipe 已独立验证正常空、原数据/持久时间、真实文件和 SQLite cause 及独立成功；4 PASS、0 SKIP。CLI已由PM01 #1389交付，C22-F03纯解析及F04成功traffic入账见下节；`snapshot` 生产注册/Agent入口由 PM01 #1433 接通。其余命令与 Agent 周期仍独立；#1447 可调用 Controller 定时调度已由 PM00 #1456 接入正式命令的已持久贡献轮询。本次单节点 SSH→中心 traffic 入账见下方 C22-F02。

## C22-F03 版本化纯解析

`ParseNodeSnapshot(raw []byte) (NodeObservation, error)` 在Linux直接引用现metrics、stateslots、PM10 traffic与PM12 cert类型。输入实际完整CommandResponse raw，核type/显式ok/request_id、实际data版本及五段必要字段。缺/未知版本或不完整数据报错；失败信封保留现CommandError code/message/context及raw/request_id，不构造观察。五段Value/int64 DurationNS/nullable Error保内部Unavailable、合法空、部分失败与独立成功；可缺 `xray_online` 沿[#2075](workers/node-online-observation.md)独立解析，缺段/畸形只使在线不可消费，完整raw与原必要五段校验保持。成功online NodeID在原完整保存/读取共用guard核真实目标；安全投影不给任意cause/内部来源。无default/fallback、采集、状态写入或Go cause重建。 受管 sing-box runtime 和实例是可缺独立段，采用同一清单的裸管理版本。runtime 另核对应官件摘要、正 PID/boot、配置 SHA 和回环字段，实例保来源、代际、Node 标识、原节点 UTC 及非负绝对字节。F02 和安全详情沿原同 Node 归属及代际比对消费，独立失败不影响其他合法段。

同 Function 的 [#1978附属 ReadNodeObservation](../PM15/workers/static-links.md)已在薄 adapter 执行原 Node.Get/共享 SSH Run，一次固定 `xnode snapshot --json`、nil stdin，先处理 transport/exit 再一次未改 parser。internal 保同条 raw/read_at，核可用 Traffic/RuntimeConfirmation 的 NodeID；原 RunningConfig 持久行无 NodeID，不能替代独立 runtime confirmation；导出仅安全关联原 revision/core/observed_at/A-B/所选入站组决定。缺段、失效窗口或离线为 unknown，不合成 request_id 关联、ready/applied/执行；不 Poll/F11/F12/写中心 snapshot/Task/同步。原 parser 五段与隔离规则不改，PM独立原Push/实际确认与只读trace证明取唯一任务。

完整Raw和RequestID供关联，不宣称已与发出request匹配。NodeObservation不合成node_id/observed_at/ready/applied/confirmed-zero，不改变三字段readiness。保PM10旧/解绑累计与逐行UpdatedAt、PM12当前PEM和完整LastResult.Time，多源非原子；duration不是采样时间。真实生产五源/F07→版本化F08→registry→parser已独立验证，具体签名、Reference、错误与固定证据见[本片task](workers/c22-f03-parse-node-snapshot.md)。C22-F04成功traffic段已直接消费既有PM10 F11 repository；C22-F02 单节点 SSH caller 已在 #1439 接续；#1447 的 C22-F01 可调用调度已消费 F02，PM00 #1456 已接入正式命令。C03-F08 production caller、applied与其余Agent命令仍按各自合同；完整latest及正常详情由#2011独立保存/只读consumer接通，#2065复用原parser补独立Node接收历史与正常Statistics，[系统/Xray历史 #2067](workers/node-resource-history.md)与[三类scope历史 #2069](workers/node-scope-history.md)继续复用同份raw与原完整校验，不改parser。

## C22-F02 单节点 SSH snapshot→既有 traffic 入账子片

Controller恢复首轮复用从原PollNode提取的 `ReadNodeSnapshot`：真实SSH/exit/parser/目标匹配的纯读取；普通PollNode继续原F04/完整观察/history调用。恢复caller直接把所有Node的成功traffic交原纯ContributionRepository，整轮后才周期/F12，不能用逐Node普通coordinator或no-op synchronizer替代。该新增consumer的实际partial/unknown与换库生命周期取[PM14合同](../PM14/workers/controller-recovery.md)，本域原采集/失败/可选启动语义保持。

`NewNodeSnapshotPoller(runner NodeSnapshotRunner, store *NodeSnapshotStore).PollNode(ctx, nodeID) (NodeObservation, error)` 使用与真实 `*sshtransport.ConnectionManager.Run` 匹配的 `Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)`。每次对持久 Node 只运行一次固定 `xnode snapshot --json`、nil stdin；先处理 transport error 和 ExitCode，再将原 stdout 一次交 F03，随后将原观察、ctx 与真实目标 nodeID 一次交 F04。成功返回原完整观察；失败返回零观察、保留原 cause，不从失败 stdout 补成功，不生成未发出的 Controller request ID。CLI 自核本次 request_id；F04 再核 traffic NodeID 与真实目标，其他段的原 Error/Unavailable 不阻断成功 traffic。

PM 在固定 `74ae1592` 独立运行 `GOCACHE=/work/xui/.local/pm09-c22-f02-1439/gocache TMPDIR=/work/xui/.local/pm09-c22-f02-1439/tmp CGO_ENABLED=0 /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=90s -run '^TestPollNode' -v ./internal/controller/telemetry`：3 个顶层测试和 6 个失败子场景 PASS，0 SKIP，包 2.244s。真实链以临时隔离 root/0600 canonical 配置运行实际 Agent 和 CLI 进程，经 SSH 认证/远端 exec 6 次；持久 Node/加密凭据/host key → Run → 五段/F03/F04/F11 → 同一 Controller SQLite 的 F05/F07 读回。原 `9007199254740993` 大整数、2020 年逐行时间、旧解绑/disabled、无 policy 的贡献保留；重复和较旧快照不重计。真实 running_config SQLite 源错误原文保留且同次 traffic 成功入账；真实远端 CLI 配置失败不入账；F11 trigger 失败使整事务不提交并保留 SQLite cause。测试不修改宿主 canonical 配置；准备和复现细节见 [task](workers/c22-f02-poll-node-snapshot.md)。

该#1439历史子片只证明F03/F04/F11，不新增账本或ready/applied事实。当前#1456接正式默认30秒调度，#1809接提交后F12，#2011接独立latest，#2056接管理health；#2065在同一共用poller另调C01-F37追加Node接收观察，并由C01-F38→C28-F03 Node子入口→正常Statistics消费。系统/Xray由[系统/Xray历史 #2067](workers/node-resource-history.md)的范围consumer承接；client/inbound/outbound由[三类scope历史 #2069](workers/node-scope-history.md)沿原QueryTraffic接独立范围consumer；events与applied不据此完成。

## C22-F04 成功 traffic 段入账子片

`NewNodeSnapshotStore(ingester).StoreNodeSnapshot(ctx, targetNodeID, observation) error` 位于 `internal/controller/telemetry`。输入是外层已处理 transport/ExitCode/本次采集关联后，由 C22-F03 成功解析的完整 `NodeObservation` 和 caller 掌握的真实目标 NodeID；回包 RequestID 不能代替外层关联。`Traffic.Error != nil` 或目标为空/与 `Traffic.Value.NodeID` 不符时返回错误、不调用 F11。匹配时原 `Traffic.Value` 与ctx交同DB生产F11 coordinator，原repository入账方法/事务不变；成功提交后同步snapshot distinct ClientID，含duplicate/迟报。Store消费完整GlobalUsageUpdate，成功与失败均记录Ingested、原Contribution和逐Node安全事实；同步失败保已入账结果并返回同步阶段cause；其他段 Error/Unavailable 不否定独立成功 traffic。Store不自行计算资格或生成第二账本；#1809的F12使用真实当前B与全部Binding，经共享SSH/CLI/UDS由同owner保存/执行，完整合同和独立双Node证明见[唯一任务](../PM10/workers/client-eligibility-sync.md)。无90秒过滤、parser/协议重写或readiness/applied推断。

同一真实 Node SQLite/Meta/CounterRepo→N05-F07/N10-F04/F07→版本化 N02-F08/registry→C22-F03→本步骤→同一 Controller SQLite F11→F05/F07 读回已由 [PM 固定验收](https://github.com/wcyws/xui/pull/1429#issuecomment-5811082614)证明：>90 秒来源仍入当前 B cycle，disabled/无当前绑定/缺 policy 的已发生贡献保留，旧/重复不重加；失败 traffic/目标不符不调用，repo 原 SQLite cause 保留。3项 PASS、0 SKIP、0.321s；其他段错误在本步定向注入，F03 wire/解析由其已交证据证明。Reference 实读 Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 TrafficFetchJob/UserService/StatServerJob/NodeSyncService，采用中心单账本与节点累计分工，拒绝直接增量、Redis队列、商业倍率和推送即应用；详见[任务证据](workers/c22-f04-store-traffic-observation.md)。

该#1427历史子片不计完整F04；其固定测试证明范围保持，精确merge/Worker收口取#805/#1429，不恢复旧Role。当前F04只保原traffic→F11/F12；[#2168](../PM10/workers/client-sync-readback.md)由原F12自身通过本代同库recorder保存最近成功登记的普通尝试，Store不另写一份。原SQL记录错误与F12业务cause分列，不回滚F11已提交事实；raw仍是F12之前实际snapshot，不能被后续收据改写。latest及#2065 Node接收历史均由C22-F02分别独立写入，不把规划边冒实调；系统/Xray范围consumer由[系统/Xray历史 #2067](workers/node-resource-history.md)独立承接；client/inbound/outbound由[三类scope历史 #2069](workers/node-scope-history.md)承接；applied仍后继。原正常scheduler、Task和健康/代理链保持。
