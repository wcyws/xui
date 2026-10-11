# PM00 — Controller Platform, Store Core & Task Runtime

## 当前 Node 最近完整观察与正常详情 #2011

由 integrating PM09-2011 交付，永久领域 ownership 不变。原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。完整合同、独立输入/正常生产亲验和收口见 [Node 最近完整观察与正常详情 #2011](../PM09/workers/node-latest-details.md)。

BuildController只装配同DB/transactor的NodeDetailReader；生产polling注入完整writer，原消费者/资源生命周期保持。现迁移最高3007/create_node_observations，保原2001..2014及3006身份；#2011 GET注册时共54路由，#2016新增一路至55。

[PM10 #2016](../PM10/workers/client-observation.md)已接通同 caller DB 原 ClientNodeReader/ClientEligibilityService/安全 NodeDetailReader 的薄组合与 `Services.ClientObservationReader`：附属 bodyless `GET /api/v1/clients/{id}/observation` 接 C02-F40，新路由54→55，constructor仅注入不执行业务。原 `/traffic`、Node detail、default polling/共享SSH、DB/migration/Dispatcher与资源生命周期保持；正常生产/嵌入SPA、同key新进程-browser/真读失败恢复、16表及GET零写零SSH的PM本人亲验已通过，原件与限制取任务，永久 PM00 ownership 不变。

## 中心 REALITY ShortID 附属 HTTP 装配 #1896

[PM06 #1896](../PM06/workers/reality-shortid-form.md#pm-独立验收与交付)新增 `Services.RealityShortIDGenerator` 直绑既有 `security.GenerateRealityShortID`，BuildController仅注入，BuildRouter注册bodyless POST `/api/v1/security/reality/short-id`，计数40→41。原common Result/no-store返回一个short_id，缺seam503/生成失败500；生成无DB/SSH/保存或应用。PM独立生产嵌入SPA/新SQLite生成、原Save、同库新进程新页面重开/Compile通过；精确合同、材料和限制取任务，永久平台owner不变。

## 中心 REALITY 配对生成附属 HTTP 装配 #1892

integrating PM06在本任正式单写授权下接入 `Services.RealityKeyPairGenerator` 直接注入真实 `security.GenerateRealityKeyPair`，BuildRouter注册bodyless POST `/api/v1/security/reality/keypair`，计数39→40。BuildController仅装配、不执行生成，handler沿现common Result返回两字段/no-store，缺seam503/生成失败500；无新DB/Dispatcher/资源，原Save/Compile/Push生命周期不改。真实DI/HTTP及PM独立正常embedded SPA/SQLite生成、同DB重开/Compile/原网页显式Push/官方Core新配对正负控已通过，完整合同/产品与限制取 [唯一task](../PM06/workers/reality-keypair-form.md#pm-独立验收与交付)，永久平台owner不变。

## Node A 读取与 reset 装配 #1831

BuildController由同库NodeRepo/共享SSH注入NodeTrafficReader，原telemetry parser通过函数适配避免循环依赖；读取仅投影成功traffic段，不入账。NodeResetService复用原Task creator/store/registry/唯一Dispatcher；Services实际注册bodyless GET `/nodes/{id}/traffic`和POST `/nodes/{id}/traffic/reset`，router共33条。StartController在Push、Bootstrap、Client reset、Node reset四域旧任务分类后只Start一次；Node reset旧queued/running保收到的commit事实并标failed/unknown，不重放，退出排空再关SSH/DB。永久ownership不变；见[PM10合同与独立验收](../PM10/workers/node-a-traffic.md#pm独立验收与交付)。

- 建议波次：Wave 1
- 范围规模：41 个 Function ID / 114 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 显式策略入口 #1811

四条A/B策略GET/PATCH已由同库`PolicyService`接入，该片router共26条。保存先核Node/Client身份，再Put/readback，随后复用共享SSH：A独立命令、B原F12；不依赖polling开关、不创建新DB或任务队列。HTTP200仅表示中心保存，GET只读中心事实；同步错误和逐Node结果原样保留。永久平台owner仍PM00；合同与证明见[唯一任务](../PM10/workers/explicit-policy-entry.md)。

## Node SSH信任装配 #1817

BuildController 用原同DB Node repository/HostKeyProvider/唯一SSH manager装配 HostKeyConfirmer，Services.NodeHostKeyConfirmer 注册独立confirm adapter；NodeSSHTester注入同manager CloseConnection作fresh测试准备。不增DB/pool/Dispatcher，不启动确认后的测试/安装。合同及证据只见 [PM02唯一任务](../PM02/workers/node-onboarding.md)。

同ID认证失效按 [PM02 #2003唯一合同](../PM02/workers/credential-invalidation.md#唯一结果与行为合同)：同库原CredentialUpdater注入PM02窄同步来源，其提交后一次List精确映射由C00-F08绑定到同manager CloseConnection。BuildController在可能失败的构建步骤后仅注册一次、不启动SSH或依赖optional polling；Controller保存实际unsubscribe。原HTTP/取消/Dispatcher排空后先解除再关闭manager，caller再关DB；解除后的新更新不调用旧pool。来源/映射归PM02、接线/进程生命周期归PM00、pool归PM03，不新增全局监听/队列/DB资源。

## Bootstrap 共享Task接线 #1813

BuildController沿同库Node/Task repo、原加密credential/hostkey/SSH manager装配PM03 Bootstrap service与node.bootstrap handler。Push独立Start/Shutdown兼容入口保留，生产composition不再借Push重复启动dispatcher；Task九字段/状态与GET投影不变，未知旧任务只分类不重放。实际代码、发行及固定head验收见[PM03任务](../PM03/workers/bootstrap-managed-node.md)。

#1829 产品PR以原同库Client/Contribution repo、当前F12和Task repo/creator装配ClientResetService及exact `client.traffic.reset`，与Push/Bootstrap共用原registry/runner/唯一Dispatcher。新增bodyless reset POST后router为31条；StartController在三域旧queued/running分类后只Start一次，reset已确认提交与已知sync保留，旧payload不转执行输入；退出取消排空再关SSH，caller随后关DB。平台实现/协议及optional polling不改，完整领域合同和实际验收边界见 [PM10任务](../PM10/workers/client-b-reset.md)。

## 任务目标

建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。

## 边界

**负责：**
- `go.mod`
- `cmd/xpanel-controller`
- `internal/contracts/result`
- `internal/contracts/errors`
- `internal/contracts/task`
- `internal/controller/app`
- `internal/controller/tasks`
- `internal/controller/httpapi/common`
- `internal/controller/httpapi/tasks`
- `internal/controller/store/core`
- `internal/controller/store/tasks`
- `migrations/controller/core`
- `migrations/controller/tasks`

**不负责：**
- 领域业务 Repository/handler
- Node 运行时实现
- Xray 语义与编译

## 输入与交付

**主要输入：** 当前产品和架构基线；领域装配消费已交付的对应 PM provider。

**主要交付：**
- 建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 启动与生命周期** — C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08
2. **SQLite 与迁移核心** — C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34
3. **Task Engine 与任务编排** — C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10
4. **HTTP common 与 task adapters** — C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57, C02-F76

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C00 | 8 | C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08 |
| C01 | 13 | C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34 |
| C02 | 10 | C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57, C02-F76 |
| C06 | 10 | C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：** 平台基础无业务 PM 前置；已交付 Draft GET/PATCH/validate/compile 装配消费 PM17 HTTP/service 及 PM04 Client/Binding provider，与同一 DB 的 Draft/Client repositories。

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Controller 状态与任务信息流 | `remnawave/panel` | 观察中心化节点管理对象和任务反馈；不采用其通信拓扑 |

实现前先实际查阅适用参考源码/模板，优先复用已登记缓存；结合 XUI 合同择优，记录 commit、文件与采用/拒绝原因。参考冲突或查后仍无法决定才沿 Role 链升级。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- [#1995 新NodeClone](../PM15/workers/node-clone.md)在唯一同库root使用现transactor/NodeRepo/DraftRepo/trafficRepo构造NodeCloner并注入Services；原planned POST /api/v1/nodes/{id}/clone真实接C02-F16→一次F05，route_count从51到52。构建仅装配，不执行source读取/创建/策略/SSH或启动consumer，不新增DB/migration/Dispatcher；原polling、资源/进程生命周期与standalone保持。新Tx接缝已随本真实consumer实现；PM独立正常Controller/embeddedSPA新库完整关键链及九Go包/REST-page/TS/normalbuild通过，输入/oracle/命令与精确收口取原任务Issue #1995/PR #1996。
- [#1988六类outbound模板](../PM15/workers/outbound-templates.md)已接同一caller DB/transactor/DraftRepo与TemplateRepo/Service六API，原45路由增加到51，原14迁移前向注册3006/create_templates精确SQL；原独立SPA/SQLite/Save/新进程重开Compile与迁移证明按未变版本复用。[#1990两P0inbound模板](../PM15/workers/inbound-templates.md)已把现同库clientRepository的ListBindingsByNodeTx只读reader显式注入原TemplateService，六route/51计数、五字段仓储/3006 SQL和旧wire不改；实现与PM独立正常Controller/SQLite/嵌入SPA新p2及同DB-key新进程重开亲验已通过。BuildController仅组装，不执行template读取/CRUD/实例化、开新DB/资源或启动Dispatcher/consumer，constructor业务Calls与生命周期保持；Binding writer不进入新模板seam。

- [#1978静态导出](../PM15/workers/static-links.md)已装配原同 DB/repos/transactor/PreviewService 的 get-only applied reader，同 Node/共享 SSH 的 observation，现 B/A getter与纯原因供 static exporter；root只组装/注入，不执行读取，不开新 DB/资源/Dispatcher/消费者。C02-F55 POST `/api/v1/subscriptions/export`已注册，原route_count=44；[#1986](../PM15/workers/all-clients-export.md)已用同一export.NewService实例同时注入StaticExporter/AllClientsExporter，附属POST `/api/v1/subscriptions/export/all-clients`实际增加一路至45；同实例/原路由定向检查及PM独立新p2正常Controller原Push/SPA同ZIP原文件消费已通过；源/资格/URI规则仍归原领域，正常嵌入SPA/同库/原Push与真实文件消费已由PM独立亲验，完整证明和隔离限制取唯一任务。

- [#1965保存出站Copy](../PM15/workers/cross-node-outbound-copy.md)仅从现同DB/transactor/DraftRepo构造 `templates.NewOutboundCopier` 并注入 `Services.OutboundCopier`；附属POST outbound copy真实注册，该交付时production route_count=43。不另开DB/资源/消费者，原copy_inbound/provider和进程生命周期保持；完整链/PM亲验取任务。

- [#1962 跨节点Copy](../PM15/workers/cross-node-inbound-copy.md)由现同一DB/transactor与Draft/Client repositories构造 `templates.NewInboundCopier` 并注入 `Services.InboundCopier`；附属POST source-node/inbound copy真实注册，该交付时生产route_count为42。构造只注入，无新DB/资源/消费者/迁移，原standalone调用和进程生命周期保持。

- 平台提供 caller-owned DB、唯一迁移 runner、Task 及 HTTP composition；领域配置持久化由 PM17、额度账本由 PM10负责，PM00不吸收领域规则。
- Push/API 的接收或 Task 建立不等于节点已生效；Task 必须承载 PM07/PM08 返回的真实阶段与结果，最终结果通过真实 HTTP/IPC 链路交给 PM16。
- #1789 在 `BuildController` 注册真实 `node.push` handler并复用同库 Draft/revision/A/B 与共享 SSH；`StartController` 启动进程 Dispatcher，已接受任务按进程顺序执行，浏览器结束不取消任务。退出先取消并收完任务再关闭 SSH，caller随后关闭DB；旧进程 queued/running Push 保 unknown且不重放。生产入口和获准 unknown 后继债见 [PM07 task](../PM07/workers/center-push-1789.md)。
- Controller 离线不使节点服务退出；polling/telemetry 缺失或初始化失败不阻塞 HTTP/API/SPA；read side 按实际可信快照判断，缺少可信数据时明确 unavailable。

## 当前状态

[#1825 全局 Client 列表](../PM04/workers/client-list-workspace.md) 由 integrating PM04 在原同一已迁移 DB 的 `clientRepository` 上构造 `NewClientListReader` 并注入 `Services.ClientListReader`，router 新增 bodyless `GET /api/v1/clients`（28→29 routes）。repository/service/HTTP/真实 `/clients` 列表选择已连通，原 Create/Get/assign/B 与 API/SPA、资源生命周期保持；不新建 DB/迁移、默认状态或后台消费者，不依赖 optional polling。PM 亲验正常 executable 嵌入 SPA/SQLite 的真实创建、刷新、同库重开、不同 ID 原目标与网络错误保输入，见[验收](../PM04/workers/client-list-workspace.md#pm独立验收与交付)。永久平台 owner 仍 PM00；精确 Git/Role 收口取原 Issue。

[#1809 / PR #1810](https://github.com/wcyws/xui/pull/1810)由integrating PM10在同一生产polling装配中复用caller DB、原贡献repo、B/Binding reader与共享SSH，接通F11提交后F12；默认30秒串行scheduler与Controller资源/启动边界不变。逐Node保存/适用/执行事实由Store消费，完整合同与真实双Node独立验证见[唯一任务](../PM10/workers/client-eligibility-sync.md)。永久平台owner仍PM00。

[#1801 / PR #1802](https://github.com/wcyws/xui/pull/1802)由integrating PM04新增`POST /api/v1/clients/{id}/assign`，该片router为22条route（#1811四条策略接口接入后该片为26条）；`BuildController`用现同库clientRepository构造`clients.NewClientAssigner`并注入Services，不新建DB/迁移或旁路writer。六字段创建/按ID读取、完整Binding保存重读与原Compiler已有生产网页consumer；PM亲验正常Controller嵌入SPA、同库双Node/重开/真实JSON/错误恢复，无Draft/Traffic/Task/revision写入。精确合同、固定head与最终Role/Git回执只见[PM04任务](../PM04/workers/client-binding-workspace.md#pm独立验收与交付)与[tracking #830](https://github.com/wcyws/xui/issues/830)；永久平台owner仍PM00，不扩大为Bootstrap/节点应用或全C29-F08完成。

本次跨域接入由 integrating PM07 [#1789 / PR #1790](https://github.com/wcyws/xui/pull/1790) 完成生产 Push/Task 与 applied 的实现和独立真实链验证，永久平台 owner 仍为 PM00；正式 Worker与最终收口只在 [PM07当前入口](../PM07/README.md#当前状态) 维护，下列 #1456 等记录保留各自证据边界。

领域 tracking：[Issue #17](https://github.com/wcyws/xui/issues/17)。本轮唯一任务为 [#1456 C00-F04正式Controller生产轮询组装](https://github.com/wcyws/xui/issues/1456)，冻结执行合同和交付证据见[本任务](workers/c00-f04-production-node-polling.md)。本轮新PM沿唯一分支 `codex/pm00-c00-f04-production-polling` 从 `e9bdb6ddf6d9ef9195feb4f9528ab69d2d0765dc` 启动，原task固定 `6f9fad09222bcb1403f3f5b2d74c4060c4ffa05a`；已实读并集成最新纯STATUS main `9f43b1217ff22a04e7d8d781236d01a828782e7b`。生产constructor、五条产品允许路径与命令级验收在 `2abb96aa6cdddb99c3a82a16b604c78b593c7120` 冻结。旧#1323完成后的暂停仅属于旧轮，不限制本轮已授权#1456。

唯一实际执行Worker为 `WORKER-PM00-1456-R2` / thread `01a0d373-95e6-7331-9de7-368c2750ca03`，非空turn `01a0d373-9753-7990-804c-afde8c7f04b8`；已核 `gpt-6-sol/high`、`danger-full-access/never`、`capi`自有环境、App Server原生列表与干净detached `/work/xui/.worktrees/worker-pm00-c00-f04-1456` 启动HEAD `2abb96aa6cdddb99c3a82a16b604c78b593c7120`。Worker已fetch/read并实际集成PM00 README `f795196b5bc6d7d979eb474990dd56c8125321eb` 与 `8b8917673bcdf73e932cb955d905d7ace32b87a0`，两条消息箱指令均handled。Worker仅五条授权产品路径及本task交付 fixed `969403033656584886579bbde246f473313b6baa`；原turn自然completed/error=null，PM按交付66独立验收并accepted。唯一产品 [PR #1459](https://github.com/wcyws/xui/pull/1459) 集成该固定产品与本轮领域文档。

PM在 fixed 产品head真实构建SPA并独立运行正式 `runController` 与 `StartController` 定向测试：命令2项、app6项PASS，0 SKIP；既有可信persisted readiness及`BuildController`再各1项PASS，0 SKIP。命令级两持久Node/加密凭据/host key经隔离Agent与真实CLI/SSH进入同库F11，F05/F07读回正B；第二个默认30秒轮次以后继Node真实SSH exec证明前一Node F04/F11已返回，再核前一Node的B、两向水位及`ReceivedAt`不变，取消后完整下一周期无新exec。HTTP/SPA可服务，同步首次List失败保cause且不阻断；贡献入账不伪造三字段readiness。仅交正式Controller已持久贡献轮询，Agent周期/maps、VPS自动部署、完整F01/F02/F04/latest/history/applied/readiness、资格/限制均未随本片完成。

首个空会话的原 `rpc thread/start` 明确返回thread `01a0d371-364a-7322-882b-28aef03b70d2` / `gpt-6-sol/high` / never/full；原 `rpc turn/start` **直接**向此ID提交1条3064字的非空input和显式同配置，却同步返回 code `-32600`、message `thread not found: 01a0d371-364a-7322-882b-28aef03b70d2`，不是结果不明或`send`失败。定向`thread/read`为`notLoaded`、`turns=[]`，原rollout文件不存在，原`thread/turns/list`报`invalid paginated history lineage: missing source rollout`，`thread/resume`与`thread/archive`均报`no rollout found for thread id`；原工作树未有第二个执行者。确认无原turn后才在同一干净detached树用同任务启动R2，立即取得非空turn并核列表。原消息箱行保留为未materialize异常元数据，工具无法归档无rollout的原ID；不重发原请求、不创建第三会话或把原行计为活动Worker。

前项 [Draft 校验生产装配 #1323](https://github.com/wcyws/xui/issues/1323) 已由唯一 [PR #1324](https://github.com/wcyws/xui/pull/1324) 交付，增强 C00-F04/C02-F01 而不增加 Function 计数。产品固定 `b9e211b51a2d7f25d80388f821d0fb6cde0fe1e5`，Worker final `3868bb3cb726089bf4a8c09887fa993619f0597b` 仅多任务文档，产品树一致。21 项 focused app/router 测试通过，见 [验收](https://github.com/wcyws/xui/pull/1324#issuecomment-5732967458) 与 [task](workers/draft-validate-composition.md)。旧文档复查有效证据留在 [复查记录](DOCUMENT_REVIEW_1310.md)。

- **Controller**：配置、持久密钥、HTTP/HTTPS、编译时嵌入SPA与真实命令入口已交付。正式命令现以同一已迁移DB、`BuildController`的Node repository及共享SSH manager组装C22-F01/F02/F03/F04→F11已持久贡献轮询；`StartController`以原child context启动，退出取消/排空后按 [#2003生命周期](../PM02/workers/credential-invalidation.md#唯一结果与行为合同)先解除本Controller凭据失效绑定，再关闭自身SSH manager，DB及注入资源由caller持有。`web/build-production.sh`已验证真实SPA构建；配置/资源边界见[启动合同](workers/controller-runnable-config-startup-contract-640.md)。
- **SQLite**：唯一Migrator/Transactor、Health和WAL一致性backup已交付。`RunControllerMigrations`显式组合credentials/nodes/clients/tasks/snapshots/drafts/traffic，#1789 的2013/add_node_applied_revision保持；#1817前向2014/add_node_ssh_trust_endpoint保旧key/first_seen_at，legacy endpoint=NULL、confirmed=false、trust_version=1。既有migration身份与旧Draft行applied为空保持。
- **Task**：Repository Create/Get/UpdateStatus/List及本次安全结果 `UpdatePayload` 已接生产 Push。domain仍为queued/running/success/failed；RunTask读取handler更新后的phase/progress再写终态，失败保handler与持久化cause。Push的unknown用failed状态下的phase/payload表达，不扩公共九字段、日志或重试协议。Retry既有函数保留旧Task并创建新queued Task，未注册HTTP且不自动运行。
- **Task HTTP**：详情C02-F56与通用列表C02-F76（必填正整数limit）已接真实持久化链，列表经C28-F04→C06-F09→C01-F34。九字段DTO只将success映射为succeeded，其余状态/payload保持；PM16独立`/tasks`页面消费通用列表，不把Task混入Dashboard summary。
- **Dashboard**：[#1156](https://github.com/wcyws/xui/pull/1156)已将真实NodeRepo.List与persisted Snapshot reader接入命令/HTTP；缺少或不可信快照为unavailable，可信完整集合按实际状态返回ready/not_ready。polling缺失不阻断HTTP，也不单独决定已有快照的可用性；#1456只接生产贡献拉取，不由此生成三字段readiness。
- **Draft HTTP**：[PATCH #1280](https://github.com/wcyws/xui/pull/1280)、[compile #1286](https://github.com/wcyws/xui/pull/1286)、[GET #1296](https://github.com/wcyws/xui/pull/1296)及[validate #1324](https://github.com/wcyws/xui/pull/1324)均已装配。GET初始化缺行且F08失败保留已提交初始化；PATCH只保存中心；compile读取保存Document并保持Draft/version/applied不变；validate只读保存配置与同事务PM04身份，返回模型报告（配置失败仍为200/data.valid=false/findings，缺Draft404且不创建）。完整接口、独有Reference与固定验证分别留在下方任务；这些历史装配证据不扩大范围。现Draft网页、Client/Binding网页与独立Push/Apply消费分别见PM16 #1797、本包#1801及PM07 #1789。

## 尚未闭合的主链

- #1789 已接通 `node.push` 的Task创建/注册/进程执行与结果读取；其他Task的生产调度、Retry HTTP、SetPhase、Task日志/events/artifact、取消及相应持久化/HTTP仍为独立规划，不因本次结果删除。
- Dashboard持久读侧已接通；正式命令现接入#1456已持久贡献轮询，仍独立读取可信三字段快照。完整observation latest与正常只读详情已由#2011接通；持续可信三字段快照写入及history/applied仍由对应provider后继闭合，贡献入账不推导ready。
- 已有Draft GET/PATCH/validate/compile不重复派遣；#1789 消费保存输入，已接通固定revision/Bundle→真实Apply回包→中心applied。现Draft工作区与本包Client身份/完整Binding网页已消费既有接口；完整协议/身份管理、差异/Revision/Rollback、Profile/Bootstrap来源及unknown的现场运行证据确认仍由对应owner后继完成。保存、上传、接受命令或unknown不等于节点生效。

## 接口与任务证据

以下索引包含本领域所有任务说明。有效函数签名、输入输出、错误、Reference与固定验证保留；旧执行权限和阶段状态不形成第二启动链。原始交付差异可按各任务Issue/PR固定提交追溯。

- [c00-f02-open-controller-db-50](c00-f02-open-controller-db-50.md)
- [C01-F27](workers/C01-F27.md)
- [C01-F28](workers/C01-F28.md)
- [C01-F29](workers/C01-F29.md)
- [C01-F34](workers/C01-F34.md)
- [C02-F56](workers/C02-F56.md)
- [C02-F76](workers/C02-F76.md)
- [C06-F01](workers/C06-F01.md)
- [C06-F02](workers/C06-F02.md)
- [C06-F03](workers/C06-F03.md)
- [C06-F08](workers/C06-F08.md)
- [C06-F09](workers/C06-F09.md)
- [C06-F10](workers/C06-F10.md)
- [C28-F01-production-composition](workers/C28-F01-production-composition.md)
- [c00-f01-controller-config-644](workers/c00-f01-controller-config-644.md)
- [c00-f02-foreign-keys-correction-130](workers/c00-f02-foreign-keys-correction-130.md)
- [c00-f03-nodes-composition-140](workers/c00-f03-nodes-composition-140.md)
- [c00-f03-run-controller-migrations-78](workers/c00-f03-run-controller-migrations-78.md)
- [c00-f04-build-controller-172](workers/c00-f04-build-controller-172.md)
- [c00-f04-production-node-polling](workers/c00-f04-production-node-polling.md)
- [c00-f05-f06-embedded-command-652](workers/c00-f05-f06-embedded-command-652.md)
- [c00-f05-f06-start-controller-646](workers/c00-f05-f06-start-controller-646.md)
- [c00-f05-https-coordinator-650](workers/c00-f05-https-coordinator-650.md)
- [c00-f05-startup-preflight-648](workers/c00-f05-startup-preflight-648.md)
- [c01-f01-migrate-45](workers/c01-f01-migrate-45.md)
- [c01-f02-withtx-52](workers/c01-f02-withtx-52.md)
- [c01-f03-backup-controller-db](workers/c01-f03-backup-controller-db.md)
- [c01-f05-health-48](workers/c01-f05-health-48.md)
- [c02-f01-build-router-165](workers/c02-f01-build-router-165.md)
- [c02-f01-c00-f04-node-create-composition-320](workers/c02-f01-c00-f04-node-create-composition-320.md)
- [c05-f02-host-key-provider-migration-integration](workers/c05-f02-host-key-provider-migration-integration.md)
- [common-result-error](workers/common-result-error.md)
- [concrete-http-server-631](workers/concrete-http-server-631.md)
- [controller-runnable-config-startup-contract-640](workers/controller-runnable-config-startup-contract-640.md)
- [dashboard-summary-router-wiring-627](workers/dashboard-summary-router-wiring-627.md)
- [draft-compile-composition](workers/draft-compile-composition.md)
- [draft-get-composition](workers/draft-get-composition.md)
- [draft-validate-composition](workers/draft-validate-composition.md)
- [draft-patch-composition](workers/draft-patch-composition.md)
- [http-common-adapters](workers/http-common-adapters.md)
