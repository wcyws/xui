# PM02 — Node Inventory, Credentials & Repositories

## Node A 固定周期详情与 Clone #2048

正常 NodeDetail 从同库最近完整 raw 安全投影可缺 `node_a_cycle`：已收到计划、历史计划ID、last逻辑边界/实际commit/那次execution及观察时间；关闭时当前plan/next为null，最近进度标历史。成功段核真实NodeID，畸形仅本段不可用，64位间隔/时长沿十进制字符串；GET纯读、不SSH或改账。Clone仍只复制源A quota/mode，清当前及最近reset plan，不给新Node继承周期。行为与正常同DB-key新进程/browser证明见 [PM10 #2048](../PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)。


## 即时管理与逐入口代理检查 #2056

原bodyless `POST /nodes/{id}/probe` 经C02-F14→C03-F07/C22-F08返回202真实node.probe Task；同进程admission、原Dispatcher执行管理poll和该Node已选入口，失败/未知保真实结果，不改配置或从旧payload重放。附属GET/PUT probe-selections只读/完整替换明确选择，不扩Node PATCH。实际DTO、状态与完整限制见[PM09合同](../PM09/workers/node-health-probe.md)及[API](../../catalog/API_COMMANDS.md#节点卡与逐入口检查-2056)。

## 当前 Node 最近完整观察与正常详情 #2011

#2292（原 PM07 集成）扩同份已存安全详情：可缺 `sing_box_runtime` 仅 node_id/source/core_version，原实例失败/缺段也可独立读可信采样版本；Node 身份/代际冲突和独立失败明确未知，节点运行段无时钟，不假当前/ready/applied。原读、写、时间与其它段保持，现行接口、固定候选与发布状态取 [本次 #2292](../PM07/workers/sing-box-2271.md#从已保存观察读取独立运行版本-2292)。

由 integrating PM09-2011 交付，永久领域 ownership 不变。原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。完整合同、独立输入/正常生产亲验和收口见 [Node 最近完整观察与正常详情 #2011](../PM09/workers/node-latest-details.md)。

DeleteUnused原同tx保护含node_observations及[#2065](../PM09/workers/node-traffic-history.md)新增node_traffic_history任意行（含损坏raw），证书 #2127 再将 typed `hostnames` 与 `certificate_profiles` 任意行纳入同一事务，共十二来源；原#2009八来源、#2011与#2065证明保持各自版本，本题只补证书持久引用/FK证明，不级联清历史。详情缺Node404、无观察200/null、真实读取/解析错误500，不隐去失败。[最近在线身份 #2075](../PM09/workers/node-online-observation.md)从同份raw另投影独立可缺 `xray_online`：原Node/revision/Core/version/观察时间及精确去重ClientID列表，数量由列表得出；可消费成功段核目标、畸形仅该段不可用，安全原因不出IP/boot/file/credential。原观察/接收/读取时间分列，旧缺段/未启用/失败不填0；GET不SSH或写入。

[PM10 #2016](../PM10/workers/client-observation.md)已接通附属 Clients B 观察 consumer，直接复用本 C03-F04 `GetNodeDetail` 的原安全持久投影/目标校验，当前 Binding 节点含disabled，仅读取该 Client B 与原时间。原 Node GET、Node/凭据资源、DeleteUnused 和持久读侧不改；历史 B 相同/不同不确认当前同步/执行，真实读取失败不变空成功。PM独立新literal/DB-key的正常生产及真读失败恢复亲验已通过，原件与边界取该任务，永久 PM02 ownership 保持。

[#2127证书结果](../PM12/workers/node-certificate-autonomy.md)另外沿同份raw安全投影可缺 `certificate_autonomy`；只在段NodeID匹配时给真实收到/操作/check与时间，畸形/错误独立不可用。Node详情仍纯读同库已存观察，不触发SSH/续签或根据历史结果确认当前运行。

## 正常 Nodes 删除未投入使用的空 Node #2009

[本能力 #2009](https://github.com/wcyws/xui/issues/2009)由唯一 integrating `PM02-2009` 负责，直属稳定 `SUPERVISOR`，永久 [#38](https://github.com/wcyws/xui/issues/38)、相关 Web [#5](https://github.com/wcyws/xui/issues/5)。正常 Nodes 明确核 exact ID/alias/host/port，最终确认后一次 bodyless DELETE；同DB原事务核存在及当前十二来源（原八表、node_observations、node_traffic_history、hostnames、certificate_profiles）无任意附属行，才只删该 Node，并返回单字段同 ID 报告和真实列表。empty/disabled/zero/历史终态也占用409，缺失404，SQL/事务失败保原500/cause/request_id。

PM同Role继任已绑定并精确归档前任，沿原授权独立完整审 fixed/provider/最新四份 source、外部派工前 input/expected/oracle。以原不同 literal `pm02-2009-personal-4b92d713`、新 DB/key/正常 binary 亲跑正常 embedded SPA→原 HTTP→真实 SQLite 通过：40项浏览器结果、19完整快照、15非空表/所有行列/BLOB/完整schema，真实误建/取消/精确单删、empty Draft和zero A占用拒绝、AFTER DELETE非FK先写后ABORT零partial及原确认显式恢复、同DB-key新Controller/browser幸存控件回读。12正常子命令与runner均exit0；原五Go/七Web成功日志按未变代码复用，原失败143单列。

真实settle互斥/迟到隔离、失败保确认/unknown不重放、幸存Clone确认回执/Task原Node/独立A-history保全通过。31产品测试+task/全部13适用文档、七完整MD/48cells同 [唯一 PR2010](https://github.com/wcyws/xui/pull/2010)；完整输入/source/命令、原交接与证明限制取 [唯一任务](workers/unused-node-delete.md#pm-独立验收与收口)，精确Git/Issue/Worker accepted-archive及必要材料收口只取#2009和原消息箱。原generic Delete/schema/common/sharedSSH/polling保持，无级联/远端卸载/自动解绑或附属、credential删除；完整Node CRUD仍后继。

- 建议波次：Wave 2
- 范围规模：41 个 Function ID / 113 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

管理 Node、SSH 凭据、连接测试、节点探针入口及对应 Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/nodes`
- `internal/controller/credentials`
- `internal/controller/httpapi/nodes`
- `internal/controller/httpapi/credentials`
- `internal/controller/store/nodes`
- `internal/controller/store/credentials`
- `migrations/controller/nodes`
- `migrations/controller/credentials`

**不负责：**
- SSH transport 细节
- Bootstrap 阶段实现
- Node 主动回连

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM03 SSH transport interface for connection-test functions

**主要交付：**
- 管理 Node、SSH 凭据、连接测试、节点探针入口及对应 Repository/REST adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Node Repository** — C01-F06, C01-F07, C01-F08, C01-F09, C01-F10
2. **Credential Repository 与加密材料** — C01-F57, C01-F58, C01-F59, C01-F60, C01-F61
3. **Node/Credential 领域服务** — C03-F01, C03-F02, C03-F03, C03-F04, C03-F05, C03-F06, C03-F07, C03-F08, C03-F09, C03-F10, C04-F01, C04-F02, C04-F03, C04-F04, C04-F05, C04-F06, C04-F07, C04-F08, C04-F09
4. **REST adapters** — C02-F08, C02-F09, C02-F10, C02-F11, C02-F12, C02-F13, C02-F14, C02-F71, C02-F72, C02-F73, C02-F74, C02-F75

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 10 | C01-F06, C01-F07, C01-F08, C01-F09, C01-F10, C01-F57, C01-F58, C01-F59, C01-F60, C01-F61 |
| C02 | 12 | C02-F08, C02-F09, C02-F10, C02-F11, C02-F12, C02-F13, C02-F14, C02-F71, C02-F72, C02-F73, C02-F74, C02-F75 |
| C03 | 10 | C03-F01, C03-F02, C03-F03, C03-F04, C03-F05, C03-F06, C03-F07, C03-F08, C03-F09, C03-F10 |
| C04 | 9 | C04-F01, C04-F02, C04-F03, C04-F04, C04-F05, C04-F06, C04-F07, C04-F08, C04-F09 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM03 SSH transport interface for connection-test functions

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## PM02/PM03 起步配合

- PM02 先给出不暴露明文的 `CredentialRef` / `AuthMaterial` 结构。
- PM03 给出 `Dial/Run/Ping` 的小型 transport interface。
- PM02 的连接测试调用该 interface；Node/Credential CRUD 不等待完整 Bootstrap。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node/Host 对象关系 | `remnawave/panel` | 观察中心节点清单和状态字段；拒绝 Node 主动回连 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `C04-F06` + `C04-F07` — `SecretCodec.Encode/Decode`；这是可作为一个最小内聚任务的成对函数。
2. `C04-F05` — `MaskCredential(entity)`
3. `C01-F57` — `CredentialRepo.Create(ctx, credential)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- [#2009未使用Node受限删除](workers/unused-node-delete.md#pm-独立验收与收口)已接通C29-F02→C02-F12→C03-F03→同库C01-F09 DeleteUnused：原事务核存在和八类任意附属行为空才删一Node。PM独立正常SPA/HTTP/SQLite、true AFTER DELETE先写后ABORT零partial/原确认恢复及同DB-key新Controller-browser亲验通过，40结果/19完整快照/全15非空表schema与行列BLOB仅明确Node差量；generic Delete/schema/sharedSSH保持。
- [#1995 新NodeClone](../PM15/workers/node-clone.md)由 integrating PM15-1995 接通并独立验收：C03-F09在caller tx核source Node，通过原C03-F01/NodeCreator与窄CreateTx生成全新ID/本次时间；alias/host/port/已有credential全取明确请求，GetTx/CreateTx复用原验证/SQL/error。Node记录不继承source endpoint/credential/trust/资源/计数，完整Document及可选源A由F05同一tx编排；原standalone Create/Get保持，无自动SSH/Bootstrap。Tx入口已随真实consumer实现，PM独立原Nodes/Save-Clients/新Controller-browser Compile及新Node写后真实SQL全15表/schema零partial/retry通过；完整证明/产品与Role收口取原Issue #1995/PR #1996。
- 中心持久化 Node 与 Credential，向 PM03提供精确 endpoint、CredentialRef 与内存 AuthMaterial；不承载配置草稿、用户额度或用量账本。
- 同ID凭据认证变化按 [#2003唯一合同](workers/credential-invalidation.md#唯一结果与行为合同)：成功提交后 PM02来源以原context一次NodeRepo.List精确CredentialID映射，PM00 C00-F08本Controller绑定逐Node调用原PM03 CloseConnection；后续正常consumer读新持久认证。name-only/保存失败不失效，已提交映射/close失败保saved view与安全cause诊断；不能把Close leaf或SSHTest成功当整条证明。
- 首次 SSH 接入自动记录 host-key；key/endpoint 变化后的 re-accept 必须经 UI 确认；不得把旧阶段的全部 transport细节一概当成待用户审批。
- CredentialView 的 [API 目标](../../catalog/API_COMMANDS.md#http)统一为 `id/name/type/updated_at`，不得输出秘密；生产投影已补齐该四字段。
- [PM16 #2005](../PM16/workers/credential-edit.md#pm-独立验收与交付)已接通正常 Nodes 既有凭据 editor→原 C02-F74：只变化 name/type，可选非空新 username/secret 原 UTF-8，空替换省略保持。同 ID 安全 view/真实 list，关联管理局部互斥及认证保存成功/可能提交 unknown 后旧前提失效，name-only/明确失败保有效输入，旧 Task 保原目标。无 username/secret 回读、新 provider 或保存自动管理请求；PM本人新literal/freshDB-key的正常embedded SPA/真实SQLite、真保存失败恢复、15非空表/schema及同key新Controller-browser安全控件回读通过；原显式新password/private_key SSHTest仅证认证消费，#2003原失效矩阵保持。

- [PM16 #2007](../PM16/workers/credential-delete.md#pm-独立验收与交付)已接通并独立亲验原凭据删除 provider：正常 Nodes 已读安全目标/最终确认→原 bodyless exact-ID C02-F75→C04-F03→C01-F61/真实 SQLite RESTRICT→同 ID DeleteReport和真实 safe list/创建-NodeEdit-Clone选择更新。原 service/repo/handler/root 已存在；引用私有码经 common 实际为500 INTERNAL_ERROR/generic，无新Go/common/schema/pool失效或自动解绑/删Node/级联。PM16本人不同新literal/freshDB-key正常SPA/HTTP/SQLite亲验Cancel零写、两种无引用删除、真实Node引用原500及AFTER DELETE abort零partial/原确认恢复、同key新Controller/browser两幸存ID/三个safe控件，25结果/16完整快照/15非空表与fullschema通过；八组focused/TS/normalbuild通过，管理输入/typed信任候选-旧endpoint-version/Task原Node/独立A及幸存Clone回执保全。#2005及原Node/认证证明保持各自边界。

## 当前状态

已交付 Node/Credential repository、codec与基础 service/adapter；当前 `BuildController`/`BuildRouter` 已接通 [Node List](workers/c02-f08-handle-list-nodes.md)、[SSH test](workers/c02-f13-handle-test-node-ssh.md)、[PATCH](workers/C02-F11.md)、[#2009受限Delete](workers/unused-node-delete.md#pm-独立验收与收口) 和凭据 CRUD。PATCH 仅接受 alias、host、ssh_port、credential_id，并返回大写完整 persisted Node；[C03-F02](workers/C03-F02.md) 保原 Get→presence merge→Update→连接字段实际变化后 CloseConnection，close失败不回滚已保存值。host/port变更只在原repo事务将既有trust confirmed=false/version+1；credentialID-only清pool不改host trust，alias-only保持。[#2001正常已有Node editor](../PM16/workers/node-edit.md#pm-独立验收与交付)已由PM16接通并独立亲验消费该provider：只变化字段、真实列表/管理目标和同DB-key新进程控件回读、完整15表/schema保全。编辑与同目标管理互斥，API换源先取本源列表/安全凭据，连接资料变化清旧SSH/challenge/安装输入、旧Task保原关联；无新后端或保存自动运行。List 仅返回七字段持久元数据；最近完整观察与正常详情已由#2011接通；筛选/排序仍是有效后继规划。C28-F01 当前直接读 C01-F10，不经过 C03-F05。

[#1817](workers/node-onboarding.md) 已接通网页凭据创建/选择、持久Node创建/选择、显式fresh SSH、首次自动记key及已有key/endpoint/legacy确认、显式Bootstrap和手动exact Task终态。2014迁移保留旧key，未知endpoint待确认；同库CAS与pool snapshot/generation阻止过期确认和late dial。同ID认证保存后的来源/精确Node映射/C00-F08失效由独立 [#2003](workers/credential-invalidation.md)实现和证明，不能借用1817显式SSHTest的主动Close当本题缓存失效证据；完整CRUD UI/Probe/health与rich Task仍不在本能力内。

PM tracking：[Issue #38](https://github.com/wcyws/xui/issues/38)。已交 `PM02-2003` 周期及唯一 [#2003合同与独立验收](workers/credential-invalidation.md#pm-独立验收与交付)保留原证明，不恢复旧活动指派。原同ID认证保存后的同步来源/精确映射/C00-F08注册解除及shared失效已接通；PM本人不同新literal/fresh32-byte key在正常BuildController/StartController/原Router执行PATCH→SQLite→真实SSH正常Run，两个关联Node旧close/新auth、另一Nodecache、name-only/真实保存失败/late generation和完整15表/schema保持均通过。相关source/失败/生命周期/原wire三包focused和Controller编译通过，无前端变化不重跑旧矩阵。唯一Worker已自然final/completed/error=null；独立验收、唯一产品PR/Git与accepted/archive/必要材料stable收口的精确结果取Issue/原消息箱，不预写终态。永久PM02/03/16/00 ownership不变；现 [PM16 #2005](../PM16/workers/credential-edit.md#pm-独立验收与交付)有界凭据编辑UI与关联管理状态已接通且独立亲验通过；无引用凭据单删已由 [#2007 完整任务与独立验收](../PM16/workers/credential-delete.md#pm-独立验收与交付)接通并通过PM16不同新输入的正常SPA/HTTP/SQLite、真实失败恢复/全部15非空表schema及同key新Controller/browser亲验，完整Node CRUD仍后继，无保存自动远端动作。旧文档整理证据见 [第二轮修复报告](DOCUMENT_REPAIR_1303.md)。

## 接口与任务证据

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [网页无引用凭据单删与原provider消费](../PM16/workers/credential-delete.md)
  - [同ID凭据更新与SSH失效](workers/credential-invalidation.md)
  - [C02-F11 PATCH](workers/C02-F11.md)
  - [C03-F02 UpdateNode](workers/C03-F02.md)
  - [C02-F08 Node List HTTP](workers/c02-f08-handle-list-nodes.md)
  - [C03-F05 Node List service](workers/c03-f05-list-nodes.md)
  - [C02-F13 SSH test HTTP](workers/c02-f13-handle-test-node-ssh.md)
  - [C03-F06 SSH test service](workers/c03-f06-test-node-ssh.md)
  - [C05-F02 host-key provider](workers/c05-f02-host-key-provider.md)
  - [C04-F06-F07-secret-codec](workers/C04-F06-F07-secret-codec.md)
  - [c01-f06-node-repo-create-136](workers/c01-f06-node-repo-create-136.md)
  - [c01-f07-node-repo-get-190](workers/c01-f07-node-repo-get-190.md)
  - [c01-f08-node-repo-update-617](workers/c01-f08-node-repo-update-617.md)
  - [c01-f09-node-repo-delete-407](workers/c01-f09-node-repo-delete-407.md)
  - [c01-f10-node-repo-list-178](workers/c01-f10-node-repo-list-178.md)
  - [c01-f57-credential-repo-create-75](workers/c01-f57-credential-repo-create-75.md)
  - [c01-f58-credential-repo-get-81](workers/c01-f58-credential-repo-get-81.md)
  - [c01-f59-credential-repo-update-112](workers/c01-f59-credential-repo-update-112.md)
  - [c01-f60-list-94](workers/c01-f60-list-94.md)
  - [c01-f61-credential-repo-delete-125](workers/c01-f61-credential-repo-delete-125.md)
  - [c01-f61-fk-conflict-145](workers/c01-f61-fk-conflict-145.md)
  - [c02-f09-handle-create-node-314](workers/c02-f09-handle-create-node-314.md)
  - [c02-f71-list-credentials-101](workers/c02-f71-list-credentials-101.md)
  - [c02-f72-handle-create-credential-109](workers/c02-f72-handle-create-credential-109.md)
  - [c02-f73-get-credential-92](workers/c02-f73-get-credential-92.md)
  - [c02-f74-update-credential-122](workers/c02-f74-update-credential-122.md)
  - [c02-f75-delete-credential-161](workers/c02-f75-delete-credential-161.md)
  - [c03-f01-create-node-311](workers/c03-f01-create-node-311.md)
  - [c04-f01-create-credential-106](workers/c04-f01-create-credential-106.md)
  - [c04-f02-update-credential-117](workers/c04-f02-update-credential-117.md)
  - [c04-f03-delete-credential-155](workers/c04-f03-delete-credential-155.md)
  - [c04-f04-resolve-auth-84](workers/c04-f04-resolve-auth-84.md)
  - [c04-f05-mask-credential-87](workers/c04-f05-mask-credential-87.md)
  - [c04-f08-get-credential-89](workers/c04-f08-get-credential-89.md)
  - [c04-f09-list-credentials-97](workers/c04-f09-list-credentials-97.md)
