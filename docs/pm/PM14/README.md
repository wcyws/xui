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

唯一integrating `PM14-2184`直属稳定`SUPERVISOR`，在[#2184](https://github.com/wcyws/xui/issues/2184)负责正常System单Node整盘确认、完整包/计划持久保存、一次安装重启、真正最终系统识别、现Nodes信任确认、可信匹配管理基础/同Node恢复及首次当前限制。唯一完整行为/精确代码文档名单/材料与本人独立亲验合同在[dd-reinstall.md](workers/dd-reinstall.md)。原Issue/分支/唯一[PR2186](https://github.com/wcyws/xui/pull/2186)保持，仍Draft/未合main，完整DD未delivered。

PM已沿唯一原auto2591实际换绑至capi01a16e99-c0cc-7340-b5fb-904a4c5f1584，直属稳定SUPERVISOR当前01a16e92-bb7f-73f0-852c-5b6e047faa41；本人非空首turn/sol-max never-full/own账号与按cwd持久列表、旧PM latest90 completed/error=null/空队列/无业务执行及原ID归档complete已核，直属dd2184-pm2591-takeover-confirm2595确认原接续安排。唯一request/result、identity/understanding和本任区间入口为`/work/xui/.local/supervisor-dd-first-site-20261024/pm14-2591/`。唯一Worker仍[Issue2185](https://github.com/wcyws/xui/issues/2185)，原auto2589已唯一创建并实际换绑至capi01a16ea9-e52c-75e1-a2f9-f5d954b6d269，parent为PM14-2184、原assigned及sol/max never/full均已核；Worker先取得/read/integrate6b1d65ef，再正常fetch/read/ff集成clean7792448f与两文档完整SHA，PM独立核后handle原2589，尚非完整Worker验收。旧01a16e2a/first41ea completed/error=null/notLoaded、空队列与原ID归档complete证据、clean0f308及原2588本地结果保持。新Worker区间/唯一request-result入口为PM assigned `.local/dd-reinstall/worker-successor-2589/`，不复用2570/2558/2533，不唤醒旧Worker补ack。

本任`pm-interval-2591.md`是首个新H正常DD真实现场段：先原位更新当前合同正常push、核唯一Worker实际fetch/read/integrate，再由PM本人完整provider/固定Reference阅读及fresh .22目标/credential-endpoint-Trust/CAS-test/完整Source全部members/同Node-Binding-B/OSarch-rootdisk-boot/RAM空间/NIC IPv4-IPv6-DNS访问/必要救援/保全排空，签一个新单writer grant。正常capture/freeze/prepare/同次私有保存取回/reboot/Bootstrap/restore自动到一次自然结果；PM独立核同次kernel/raw/index/逐包/mod/实际条件firmware-EFI、rdisc6 ELF闭包/driver ABI/RA与最终OS-root-installation-boot，准确成功或failed/unknown/缺口与owner交清即checkpoint反思。第二独立实机、扩大返修、不同预封终验、发行merge先直属重定，不以旧grant/本地段/完整目标扩段。

本PM本人完成当前直接provider/固定Reference、九采用字节与两完整diff，原2589正常Source初始完整27表/WAL一致视图已独立核；同一DB/key正常Trust CAS1→2/fresh test、实时全部members/current Binding-B、实际.22目标/OSarch-rootdiskboot/RAM网络、五旧原件离盘保全/必要访问及排空后，只签一个新grant。当前实际正常Controller H7792448f/产品0f308的一次DD Task6ce00aa958557fb711dc37779978932d已自然 **failed/wait-system/outcome unknown，dd.trust_confirmation_required**；capture/freeze/prepare各1完成，原archive89,794,560B Download1/Retrieved持久后reboot1 accepted，Bootstrap/restore0。原SIGTERM1/exit0、PID消失/非终态Task0，外部writer none、grant耗尽；VM自主installer/最终OS未确认。

原2573 PM完整独立审12允许文件并ff0f308，亲跑11DD、normal HTTP/同SQLite/单Dispatcher/认证SSH-SFTP成功-取消保2MiB-原archive显式继续、SHA-size持久确认先于一次reboot、旧Bundle未attempt拒绝/unknown不重prepare/旧artifact-free首次import保持原basis贡献；Go1.27.1/VCS0f308/modified=false正常Controller build通过。精确原件只取 assigned `.local/dd-reinstall/capi-scope-2573/PM-review-0f30881d/{review.json,source-review.json,first-site-handback.md}`，本任已核原件，不冒本人重跑。kernel/initrd/package/OS/Bootstrap仍fixture，raw39/mod54无rdisc6 ELF、driver是fixture，verify/partial不证明真实installer/VM或不同预封终验。原2573本地段已到界，实际同次保全机制在本段复用，七helper/debian.cfg460b/shared/owner/迁移/账本和完整DD未交边界不变。

已审合的原40c0恢复同步执行体、CLI最终冻结/代际收据和Controller取回/只读provider不重做。[v0.1.5显式预发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.5)的clean H=`0541cc2f1145ec0e5c712c8089c40fb12f258c2b`、metadata R=`825e36d5cd653859f34671aa161fceea64de5d28`，匿名六资产/build/API/manifest/VCS/CGO配对已核，amd64版本实跑、arm64仅构建。新Node产品须新clean H/new tag，不覆盖原资产；正式晋级与产品main尚未完成。原v0.1.4首接缝只按其历史版本/证明边界复用。

最终freeze0623原c266完整10成员/两SQLite/source/A/可读cycle、早包后10591/41024、真实cut/stop/旧Agent退出和原ID持久取回已PM完整原件核读；入口为assigned `.local/dd-reinstall/final-freeze-review-2492/review.json`。原be5938dd Bootstrap core-start unknown/cause原件缺失，隔离probe未重现，shared start/status/verify未扩；后来的active/恢复不补原managed成功。helper SIGKILL不冒正常DD Task/Controller/browser中断。

同c266/Node9ace正常preview一次compatible后，原2520一次首恢复Task e71 complete、首次B0配置clients0/真实curl52、原F11补10591/41024到21170/82048和同snapshot重复Updates空，PM原件/活owner/SQL核读在assigned `.local/dd-reinstall/first-restore-review-2529/review.json`。该结果不是PM不同预封输入终验。晚时点Node/inbound各8192、Client/outbound未增，未归因；previous.db/WAL/SHM、完整source/owner与upload704304641/c266/plan静态accepted原件保留，不删不重放。

原2531 PM已完整核正常DD直接provider/consumer、固定5c697ad的适用boot/network/helper/GPL，记录沿2572交回包按未变版复用，九份实际采用字节与源核对（七份原样、reinstall.sh/debian.cfg必要适配），完整采用、生产缺口、最小材料和单写安排原位记在唯一[合同执行段](workers/dd-reinstall.md#本任2531worker2533的capi接续与采用)。首提交1cd68已实现正常System/REST→严格DD/resume HTTP→同SQLite TaskCreator/唯一Dispatcher node.dd→原同步provider；1999仅DD域保原typed SSHTrustRequired并立即交显式确认，临时不可达仍原有界wait。PM已完整独立review并ff集成两个提交；single Dispatcher/provider pollMu一次、原public输入和shared权保持。

PM在1999新私有副本亲跑本地装配：Task4→6、prepare1、原unknown与root/installation_id保持，正常Controller取消排空及同DB/key新Controller GET零Node调用；原始结果在 `capi-scope-2531/first-production-PM-local/`。Node命令/发行是隔离fixture，VM未执行。PM的typecheck、REST/System/DD组件、DD/HTTP检查、正常SPA/Controller生产脚本及Node/Agent构建通过，Go1.27.1/三个产物1999/modified=false；app全包一条未变迁移测试仍失败，定向1371原app overlay复现同一7条/当前13条断言，日志保留，不冒全包PASS。PM另独立CPIO/readelf核原Debian12/amd64 initrd中的rdisc6及解释器/libc，只证原输入，不证准备后installer/网络。

首本地实现的必需ApiClient方法曾触发TS2420/TS2739：稳定Supervisor decision2552只补mockApiClient.ts一行type import及两个unavailable同名委托；原Worker实际取1371版本并在1cd68实施，PM已核三行实际差量、unavailable行为及类型/正常构建。无模拟DD/删除或其它mock行为改变，原v1.3授权原件/SHA及其它名单保留，不由单点通过推全链完成。

现场writer none、旧grant耗尽。原2531/2572交回包中该次strict SSH观察为Node9ace、Agent1486613/Core1486652正常active/NRestarts0、原Debian12/boot，x86_64/BIOS/KVM、约1GB RAM、5GiB vda/持久vda1、root可用1093660672B，CLI DB/Core healthy；B0复用2529原已验，不把health改写旧unknown。accepted previous.db/WAL/SHM与upload704304641的plan/c266包已只读离盘收存，5/5 size/SHA与2529相符，保远端原mode且私有副本统一0600，SSH关闭；原远端静态原件不删除/重放，该观察时点不代新现场准入。用户[原问答](https://github.com/wcyws/xui/issues/1403#issuecomment-6379491398)已授权.22必要清盘/重装及PM/Worker分时亲验，实际盘/boot/network/救援、保全和单写安排归PM，不重问同项许可；其它机器/.3/旧树refs与原件保全。本任2591已获首真实DD有界区间，PM本次fresh/保全/排空后才能发一个新grant，不复用旧grant、Agent0/空管理或历史观察作fresh。

PM已完整审/ff集成168ef2ac的原prepare后未attempt import最短消费，并在新DB/WAL/SHM副本亲核prepare1/import1、同原basis/贡献、后续不重放、缺Alignment零Node调用及unknown仅原ID只读；DD/backup、该本地用例与Controller构建通过（Go1.27.1、VCS168/modified=false）。Node命令与先前最终系统/Bootstrap仍是隔离fixture，最终verify/partial，不冒VM或完整DD。

Supervisor2566窄权已由唯一Worker实际取505/merge531后实施667，PM完整审/ff集成，三个生产文件与328行提案字节相同。PM亲跑类型、实际System/NodeDD/原独立Controller恢复组件、REST合同和正常SPA/Controller构建通过，Go1.27.1/VCS667/modified=false、四SPA成员与staging一致；同页互斥、Cancel/切换后原Promise settle释放、迟到隔离及Controller无Node选择、queued Task不占请求窗已证。一次不存在Node独立测试入口的命令失败保留为invalid attempt，不冒该用例PASS；不新增矩阵。原v1.3/SHA与2552/2566精确权保持。

本次同次原件PM独立review在assigned `.local/dd-reinstall/pm2591-first-site/PM-review-7792448f/{review.json,source-review.json,first-site-handback.md}`：9项manifest、真实kernel/raw/两个完整index及全部3deb-udeb匹配，raw2387/mod1376；rdisc6解释器/DT_NEEDED/GLIBC闭包、NIC八模块依赖与真实kernel6.1.0-50 ABI及来源已核，两个无线监管文件同bytes/BIOS条件保持，实际network caller匹配fresh参数。完整冻结全members/Source与Binding-B/Client21170/82048保留。真正根盘驱动运行、RA执行、最终OS/root/installation/boot及后续正常Trust四字段CAS/fresh-test/原root显式继续仍unknown；Bootstrap/restore、真实新贡献/去重/正常中断、PM不同预封终验和正式发行/main/current/catalog/全生命周期未完成。原v1.3/SHA、2552/2566、七helper/debian.cfg460b、当前Bundle仅!Prepare.Attempted、shared/owner/迁移/账本不扩。首自然结果与准确review/缺口owner已可交清，本任2591及Worker2589首现场区间到界；向直属checkpoint并同任务capi交接，下一业务段由直属重定，不将局部材料核对或checkpoint作完整验收。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
