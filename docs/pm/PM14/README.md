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

唯一integrating `PM14-2184`直属稳定`SUPERVISOR`，完整目标仍为正常System单Node整盘确认、完整包/计划持久保存、一次安装重启、真正最终系统识别、现Nodes信任确认、可信匹配管理基础/同Node恢复及首次当前限制。原[#2184](https://github.com/wcyws/xui/issues/2184)、branch `codex/pm14-dd-reinstall-2184`、唯一[Open Draft PR2186](https://github.com/wcyws/xui/pull/2186)保持，完整PM/Worker/DD未delivered/accepted、未合main。完整行为和原v1.3/2552/2566名单保于[原合同](workers/dd-reinstall.md)。

本段唯一预算权威仍为 `/work/xui/.local/supervisor-dd-download-diagnosis-20261025/scope-decision-2668.md`，原唯一download-only grant已执行一轮，CLI/Agent/Core原curl与digest各一次均0；PM独立核56原件和Source55项保持，执行权/stage已交回，原预算已用尽。2684只作PM同任务换任，唯一创建对/本任区间/身份理解在该目录`pm14-2684/`；当前正式capi PM `01a17072-8593-7403-be35-bd06821f48e7` 已实际换绑，直属稳定SUPERVISOR `01a17035-aa5c-7781-8c57-09620232ef33`。本任亲核sol/max never/full、assigned/branch/c882基线、非空turn和按cwd持久列表；旧3d最新turn58的对应交回、自然completed/errornull/queue0及独立archive complete分别已核，不复用原2668/2659/2622的创建对或旧release。原2684及takeover2687由直属据实际换绑处理。

唯一Worker `WORKER-PM14-2185` / Issue2185 / 原assigned `worker-pm14-dd-reinstall-2184`保持。原2657仅一次接续至旧capi1f、旧91归档complete，2657/2658/2665已handle；76ed两doc取版已旧PM独立核，前任PM亲核其短结论。该任到界原2672已由前任PM仅一次创建并实际换绑capi `01a17052-b3cb-7300-a446-a3136ce3a704`；前任PM亲核actual sol/max never/full、首非空turn/cwd fresh持久列表、1f4f3a5c真实fetch/read/ff及两Git字节/完整SHA，2672/2679/2681/2682及就绪2683/等待grant2685已前任PM handle。旧1f对应自然completed/errornull/queue0及archive complete分别取证；唯一本次创建对在PM `.local/dd-reinstall/diagnostic2668/worker-successor2672/`，实际身份理解/取版/执行材料只在Worker `download-only2668/`。不重建旧对象或唤醒ended旧任补普通ack。 本任fresh确认稳定Worker绑定仍52、parent PM14、sol/max、paused0/handoffnull；其当前7b turn已实取clean421d4dda，两完整doc SHA/六封存材料原字节由本PM独立核且2689已handle。同一grant封存driver仅一次，CLI/Agent/Core各curl/digest一次且原exit全0；本任独立核56原件，fresh其当前7b自然completed/errornull/queue0及SQL/SSH Close，stage已交回PM保留为私有原件，完整Worker/DD未delivered/accepted。

本任2684区间：沿原2684唯一同任务capi接续PM14，承接已实际换绑Worker52及已核c882合同/本地下载材料。仅补当前变化，fresh同Node-installation-Trust3、全Source全部members-B/九保全/H-R和单writer，Close只读连接并确认原2668新grant仍0后，给同一Worker一次download-only grant，独立核首个当前逐件原exit/双流/digest结果及Source保持。 本段只到一次当前download-only结果或无法进入的具体缺项/下一解除owner交清。先在原两文档当前段更正本任事实并核唯一Worker实际取得精确版本，再核现有材料命令及fresh前置，Close PM只读连接、确认grant0后唯一签发；产品全部只读，允许路径和完整原合同保持。

现场至多一轮：独占新0700 stage `/var/tmp/xui-dd-download-diagnosis2668`，已存在即冲突不覆盖；按`diagnostic2659/retained-facts.json`原冻结CLI→Agent→Core URL/digest和H21a原curl参数，每件至多一次，立即原digest校验后才下一件；首curl或digest失败即止，三件结束也止。逐件原exit/stdout/stderr及digest exit/双流/size/hash/time0600私存；SSH缺退出保持unknown，外层exit不冒curl码。PM独立核实际命令/原双流与metadata、Source前后保持，不做第二轮下载；取回并核原件后明确交回本stage，不清旧保全。

前任PM的本2668只读结果已完整承接：55项原件全同；完整9entries/全部1member-B/全部bindings-currentB、Node/Trust3/原包/H-R/plan同，current latestTask为原b167；installation/boot/vda/network/curl默认CA及容量同，stage absent，SQL/SSH Close与Source FD holder/32185 listener/本地Node连接为空分别取证。完整证据在本PM `diagnostic2668/`，现有Worker可运行材料已由前任review且c882编译/零grant入口成立。本任已亲核实际命令/provider/固定Reference，fresh同Source全部九entries/全部member-B和binding、Trust3/Taskb167/H-R及同目标/九保全均相符；55原件before/after保持，PM SQL/SSH Close且Source FD/32185/Node连接为空。原唯一grant dd2185-download-only2668-pm2684-sole 已由同Worker52执行一轮，原curl/digest均0，Core实际21356337B（原plan size0仅不指定）。真实SSH manifest59项含三payload/56证据；PM逐项亲核56原件SHA/size/mode/mtime与原双流/exit、原六命令行。下载后55项expected/prior metadata与Source完整字节保持，Worker7b completed/errornull/queue0、driver退出、SQL/SSH Close和可观测Source应用FD/32185/Node连接为空；入站login sshd FD限制明示。PM已接收执行权及新stage，保留为本次私有只读原件，不挡安全交接。完整核对/结论/处置在 diagnostic2668/current2684-current-download-originals-PM-verification.json、current2684-current-download-PM-conclusion.md、current2684-stage-receipt-and-disposition.json。

本段APT、Controller启动、ExecutePlan、CLI安装、Bootstrap/DDTask、POST、CAS、prepare/reboot/import均0，不运行下载binary、不改URL/代理/CA/策略、不改DD保护。与原事实冲突或需要第二现场尝试、第三依赖/产品日志接线、产品返修/业务恢复、未授路径或上下文承压，进入前直属新决定。新结果只证明当时下载，不补回旧stderr或指认原失败原因；准确结果/缺项及下一owner交清即反思，无充分连续收益同任务capi交接，完整DD未完成不延任。

原已验事实按未变版复用：产品/实际Controller H21a27bc6，首H779，公开H0541/R825/v0.1.5/Core26.9.9。正常下载前提实现与原APT update1/install1/curl7.88.1-10+deb12u15/CA及三HEAD200各保原时点；本任亲核十provider SHA/Git字节与H21a相同，下载后55项metadata/46现存文件及runtime WAL-SHM expected-absent仍相符；本次当前下载另列，不补旧历史stderr。固定Reference e741a4f原工具检查/包管理/main/download_xray原PM亲读，仅比较，不执行上游重试/安装。

原Controller/DD唯一grant已耗尽，start1/Root6ce POST1/body16B/HTTP202接受Taskb167，首自然failed/bootstrap/DDunknown/dd.bootstrap_not_complete；Bootstrap download_failed/Attempted1，CLI install/restoreprepare/import0。原Root首failed/wait-system/unknown/FinalSystemnull整行与新Task分列，installerprepare/archiveDownload/reboot各1不重放，旧SIGTERM1/waitexit0/六holder排空仅原观察。DBa6582db0/335872B、privateplan6d9b5fd4/23996B及27表tasks+1/logs+2、其余25表/Trust3/allmembers-B按原字节复用；runtime WAL-SHM absent与旧raw快照分列。

原诊断`diagnostic2659/{handover.md,conclusion.md,retained-facts.json,original-metadata-verification.json,final-publication.json}`保持，具体失败件/curl原exit和双流bytes/前序成功数在保留范围不可恢复；空Assets/HEAD200/poll127/时长不作原因，不再搜缺失历史stderr。Bootstrap已Attempted不重放，普通新DD原unknown/attempt gate保持。永久Bootstrap owner PM03不变，本PM负责本段独立核对。 本任当前一次结果及执行权/stage已核清，结束条件已到；后续业务范围与同任务PM继任由直属稳定SUPERVISOR决定，原预算不随换任刷新，完整DD未交未验不自动延任。

同Node9ace/installation0ca75/Debian12/amd64/vda/最终bootb40d、原网络/installer5c697ad，原c266/previous DB-WAL-SHM/上传计划/be5938dd cause unknown/晚8192未归因和九保全保持，入口沿原合同。完整05206fc5包9entries/全部1member-B/currentB，retainedeligibletrue/frozenenforcementfalse/currentBfalse分别保事实，不筛成员或改账本。原首独立现场review与0f308本地链依未变版本复用，不能用最终系统驱动补旧历史。

v0.1.5仍显式预发行，clean H0541cc2f/R825e36d5和原六资产保持；新Node产品须new clean H/new tag。完整DD/原root恢复、正常changed-key UI/新贡献去重/正常Controller-Task-browser中断、PM不同预封亲验、正式发行/main/current/catalog及全部生命周期均保留。本2668不授DD业务恢复或独立终验/merge。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
