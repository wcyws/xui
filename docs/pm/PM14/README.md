# PM14 — DD/Reinstall & Backup/Restore

- 建议波次：Wave 5
- 范围规模：16 个 Function ID / 93 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Controller/Node 备份恢复、DD 状态机、重连、重新 Bootstrap 和状态恢复。

## 边界

**负责：**
- `internal/controller/dd`
- `internal/controller/backup`
- `internal/controller/httpapi/recovery`

**不负责：**
- 常规系统升级
- 云厂商全生命周期管理
- 自动执行破坏性动作

## 输入与交付

**主要输入：**
- PM00 task/store core
- PM03 transport/bootstrap
- PM17 draft import/export
- PM09 telemetry/probe
- PM12 certificate restore where applicable

**主要交付：**
- 实现 Controller/Node 备份恢复、DD 状态机、重连、重新 Bootstrap 和状态恢复。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **DD/Reinstall 工作流** — C26-F01, C26-F02, C26-F03, C26-F04, C26-F05, C26-F06, C26-F07, C26-F08, C26-F09
2. **Backup/Restore** — C27-F01, C27-F02, C27-F03, C27-F04, C27-F05, C27-F06
3. **Recovery REST adapter** — C02-F54

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 1 | C02-F54 |
| C26 | 9 | C26-F01, C26-F02, C26-F03, C26-F04, C26-F05, C26-F06, C26-F07, C26-F08, C26-F09 |
| C27 | 6 | C27-F01, C27-F02, C27-F03, C27-F04, C27-F05, C27-F06 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task/store core
- PM03 transport/bootstrap
- PM17 draft import/export
- PM09 telemetry/probe
- PM12 certificate restore where applicable

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| DD/Reinstall | `bin456789/reinstall` | 网络、磁盘、引导和重连 |
| 重装后 Xray 布局 | `XTLS/Xray-install` | 目录和 systemd |
| Controller SQLite 备份恢复 | `MHSanaei/3x-ui` | 本题固定源码的上传暂存、校验、保原库与失败重开、附件与文件上传 UI；XUI 原在线备份直接调用，必要不足按 REFERENCES 功能映射取其它来源 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## Node 完整能力与后续边界

[正常 Node 完整自治备份恢复](workers/node-recovery.md#pm-独立验收与交付)已形成同一正常入口结果：C27-F03/F04、真实 Node 生命周期、累计衔接和首次当前限制均由 PM 以派前不同输入独立亲验。DD/Reinstall 仍由相应 owner 独立承接。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-10-20）

- Controller 正常 System 导出完整 SQLite 状态包及安全配置/版本/依赖说明；目标原 SecretCodec key、listen/path/TLS 外部输入不被源配置替换。包含密文等敏感状态，导入前实际 integrity/schema/全部 SSH/CF 解密预检，preview 无 Task/live 写，明确确认再验并接受原 Task。
- DB-owning root 实际排空旧 HTTP/SSE、Task/Dispatcher、C22、B、proxy/probe 和 SSH，再关 DB/保原件/安装/重开/全依赖重建；同一恢复 Task ID/created_at 可回读，旧 Task 不重放。整轮纯 F11 补账后原周期检查及 F12，partial/unknown 与 DB 已安装分开。用户 R1-A 以备份中心身份/Binding/启停/配额/周期为权威，接受后续中心编辑和 manual B reset 丢失。
- Controller 恢复保持 Node 现运行配置/累计/counter-source/A/到期/ACME，不隐式 Push、清零或重装。Node backup/restore已由#2139统一交付；DD/重连/Bootstrap的完整后继由下方#2184统一集成，复用PM07/08单配置、PM10账本及PM12证书规则，不恢复旧A/B Slot管理。
- 本轮 Node 恢复按 [PRODUCT 状态权威](../../core/PRODUCT.md#node-完整备份恢复的状态权威)：当前本地事实可读先保全，真灾损从包内 A/用量/周期/进度继续并披露未保存区间；当前中心身份/Binding/B/账本保留。按包全部普通 members 核当前身份/Binding；[Relay services](../PM11/workers/normal-reality-relay.md)另核当前 link/version/角色/owned inbound-outbound/认证 SHA，Node 同时从完整源重派生校验。无 Relay 的旧包兼容，MembersVerified 仍仅普通 members；删除/不兼容服务不补造恢复。首次业务重建前施加当前限制，显式持久恢复关联使旧包之后真实新增立即准确计入原账本，也供较旧 Controller 原纯 F11 消费。

## 已交 Node 能力 #2139

[#2139](https://github.com/wcyws/xui/issues/2139) 正常包下载/预检/取消/确认、同逻辑 Node 原机或已准备替代目标、真实退出重建/首次当前限制与原账本衔接已经接受。完整合同、PM不同输入的独立亲验及原件保全只取 [node-recovery.md](workers/node-recovery.md) 和原Issue/消息箱终包；不唤醒旧Role或重做已验矩阵。DD复用该真实provider，既有结果不证明公开发行/清盘/最终系统已闭合。

## 当前 DD/Reinstall 能力 #2184

唯一 integrating `PM14-2184` 直属稳定 `SUPERVISOR`，在 [#2184](https://github.com/wcyws/xui/issues/2184) 交付正常System单Node的整盘确认、完整包与计划持久保存、一次安装/重启、真正最终系统识别、现Nodes信任确认及可信匹配管理基础/同Node恢复；首次业务即当前限制，原Task/缺口与显式安全继续闭合。唯一完整行为、精确代码/文档名单、材料/PM亲验及本任区间在 [dd-reinstall.md](workers/dd-reinstall.md)，永久owner不变。唯一正式 Worker任务为 [#2185](https://github.com/wcyws/xui/issues/2185)，创建/非空turn/配置/cwd/list的实际回执取原任务及PM assigned `.local/dd-reinstall/worker-result.json`，未核前不冒Active。当前尚未完成运行/产品验收，不把第一兼容接缝或PR Ready当交付。

当前已有可信[v0.1.5显式预发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.5)，clean source H=`0541cc2f1145ec0e5c712c8089c40fb12f258c2b`、metadata R=`825e36d5cd653859f34671aa161fceea64de5d28`，PM已独立核匿名六资产与build/API/manifest/VCS/版本/CGO配对；amd64版本实跑，arm64仅构建。最终冻结CLI/代际收据、Controller持久取回及同步恢复provider均已review正常集成，唯一[PR #2186](https://github.com/wcyws/xui/pull/2186)仍Draft、未合main/未晋级正式。

真实 `final-freeze-01` 原freeze0623取得完整包c2668c8e，早包fc0aa15d后两方向新增10591/41024，保真实cut/stop与旧Agent退出，原ID只读取回且Controller持久绑定。PM继任已独立核最终包全部10个archive成员、每项SHA/size、两SQLite integrity/schema/计数及A/可读cycle保全；两退役静态archive全部成员已读取/hash。准确输入、方法与边界在PM assigned `.local/dd-reinstall/final-freeze-review-2492/review.json`，不是不同预封输入独立终验。该Controller provider helper中断不冒正常DD Task/Controller/browser中断，manual/automatic非空进度未造矩阵。

同包target唯一Bootstrap be5938dd的core-start unknown/start_attempted=true保持，一次隔离原provider诊断未重现，底层cause未证，未改shared start/verify或重放/手工start补成功。原正常HTTP preview现已一次真实返回200/compatible、全部1名成员核验；PM亲核四边界13项权威/Task摘要保持、Task仍3条。主DB/既有配置/owner/boot/Core1471565/Agent0与管理scope值保持，实际新增canonical WAL0B/SHM32768B均0600，原cleanup据差量exit1保留；后续纯读确认原Controller/CLI/staging/监听排空，writer已交回none，未删sidecar。准确证据在PM assigned `.local/dd-reinstall/target-preview-review-2518/review.json`。本任原preview区间已到点，稳定Supervisor decision2520已明确有界接续一次同包首次正常restore/B0/原账本补差去重及交回；PM先同步唯一合同并管理原Worker实际取版，再核fresh准入/单写。此段不含installer/新发行，尚未执行prepare/import/首次B0或重装，仍原OS。唯一Worker按原Role/Issue2185/assigned detached接续，不新产品任务/分支/PR。

原[v0.1.4首接缝](https://github.com/wcyws/xui-releases/releases/tag/v0.1.4)及Hba1/R647保留；其两次managed/同包125da071 preview/restore complete及首次B0是历史Worker实跑+原PM核原件，不能冒新最终包恢复/OS重装。完整正常System、单DD Task、真实最终OS/changed-key、原恢复及准确新增去重/正常中断回看、PM不同输入独立亲验、正式发行/main merge/current/catalog与Worker/资源生命周期均待完整交清。
[最新用户原问答](https://github.com/wcyws/xui/issues/1403#issuecomment-6379491398)授权10.1.2.22本题必要清盘/重装及PM/Worker分时亲验，覆盖旧保全冲突；其它机器/.3/全部旧树refs及原件继续保全。PM已只读核root、实际系统盘/boot/网络并开始离机保全，现场写权按原任务资源记录单写交接。只有实际缺的外部动作才沿PM→Supervisor请求，不重问同项许可或等待新目标票。

先证可信公开精确发行→真实干净管理基础→同包target preview→首次B0拒绝。原公共Bootstrap严格26.7.28与ValidateTarget/原恢复准入保持；上级v1.3保留既有bootstrap-managed两固定Core、纯unit renderer及本次原0644保证，新增DD专用最终冻结CLI组合；原安装/恢复/旧输入保持。发行只由PM依PM03 v2公开四binary/manifest/SHA256SUMS及metadata，H/R分开、新tag不覆旧，Worker不发布。Worker随完整结果交可运行最小材料，PM派前独立input/oracle已封存；PM本人独立发行/亲验/review-merge/必要current及Worker生命周期负责到底。checkpoint报告后继续原授权，无新增审批等待。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
