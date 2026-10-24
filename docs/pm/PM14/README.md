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

唯一integrating `PM14-2184`直属稳定`SUPERVISOR`，在[#2184](https://github.com/wcyws/xui/issues/2184)负责正常System单Node整盘确认、完整包/计划持久保存、一次安装重启、真正最终系统识别、现Nodes信任确认、可信匹配管理基础/同Node恢复及首次当前限制。唯一完整行为/精确名单/材料和本人独立亲验合同在[dd-reinstall.md](workers/dd-reinstall.md)；原Issue、branch `codex/pm14-dd-reinstall-2184`及唯一[Draft PR2186](https://github.com/wcyws/xui/pull/2186)保持，尚未合main或完整delivered/accepted。

原auto2622已沿唯一创建对实际换绑capiPM `01a16f70-e7e7-7131-b607-363a70372a7f`，直属稳定SUPERVISOR当前 `01a16f6b-e824-7fa3-af13-cc0562a67308`；本人核own账号/native sol/max never/full、非空turn/按cwd持久列表及启动05f，旧PM2611对应latest turn自然completed/error=null/queue0和交回原件已核，finish分别返回实际绑定/归档complete，2622已由直属handle。唯一request/result和本任identity/understanding在 `/work/xui/.local/supervisor-dd-bootstrap-prerequisite-20261025/pm14-2622/`，本段范围取同包 `pm-interval-2622.md`。唯一Worker原2609已按其到界交回由本PM登记唯一2632并实际换绑capi `01a16f91-9bae-7772-b5e6-16d47ab7712e`/Issue2185，parent PM14保持；旧30对应e545自然completed/errornull/queue0与交回已核、归档独立complete。原2609/2617/2618已处理，不重建或补旧ack；旧95/05f取版/亲读回执已核，当前新任适用版本/差量须本人实际取得。原2632请求/结果及当前子区间在PM `.local/dd-reinstall/worker-successor-2632/`，初始curl区间保历史，新CA反证只由PM事前明确下方两依赖区间。PM独占子区间/实现review/产品核对，普通取版不加审批或取消交接。完整PM/Worker未delivered/accepted。

本任只补**正常Bootstrap最小curl/HTTPS CA下载前提与至多一次原root继续**：PM本人已亲读实际downloadScript/ExecutePlan/DD先记Bootstrap.Attempted不重放及适用PRODUCT/ARCHITECTURE/PM03/固定Reference单元。本段起始本人fresh只读另核默认CA库/ca-certificates也缺，APT simulation明确禁推荐只装curl会漏它；当时两候选可见但现场未安装。原2622真实下载依赖范围内，当前两依赖子区间由PM事前明确：既有下载provider在原环境/冲突/staging检查后检查curl与默认CA库，两者齐备零APT，任一缺失仅一次Debian apt-get update/install curl ca-certificates准备；包管理输出stderr，已知失败原download阶段单安全receipt停止，HTTPS/冻结digest/安装/unknown不重放保持。精确仅 `internal/controller/bootstrap/download.go`、真实必要的 `service.go`、对应既授测试和现 `tools/verification/dd-reinstall.py`/任务.local材料；不增加provider/public输入/重试/平台、不装无消费工具、不补旧bytes/宿主库或动七helper。PM在原DD合同/README本段与点名PM03两下载合同文件原位发布；Worker开始前实际fetch/read/integrate并亲核版本。新依赖实现已按本PM事前明确的子区间完成最小实现/必要真实shell本地材料及独立review；该本地段Worker现场仍零，PM实际准备结果取下段。

最小实现cleanH `21a27bc655b9bf91da68f3c2f95a998803eeaa94` 只download.go与既有测试，已由PM本人review/快进集成；自有Go1.27.1亲跑原ExecutePlan/完整隔离sh，缺任一下载前提先prepare、两者齐备零APT，已知准备失败单stdout receipt/stderr分离且零资产；原架构/HTTPS/digest-before-execute、unknown不重放及同Dispatcher inline Task检查通过。安装/APT/curl为fixture，未冒现场。唯一Worker正常fetch/read/ff-only至6d，PM亲核四合同完整SHA/Git字节及34条本人provider版本覆盖，单次材料只改四处路径，原封件保持；完整Source9entries/allmembers-B/currentBfalse/公开H-R与原DB/key/plan/九原件在临grant检查时保持，准确材料在 `.local/dd-reinstall/pm2622-bootstrap-prerequisite/`。

本PM已于21:08—21:09在原2622最小前提处理范围独占原shared完成一次正常两依赖准备：update/install各1，curl7.88.1-10+deb12u15与ca-certificates20250419~deb12u2已装，三冻结CLI/Agent/Core HTTPS HEAD均200/exit0；Close=true/Trust3 unchanged。HEAD仅证明该时点访问，未取完整bytes/digest，本地缺项分支已先亲证。21:56临执行再次fresh同目标/credential-Trust3/boot-disk-network、完整Source所有members-B/H-R、九原件和原DB-key-plan、实际curl/CA及Close后单writer均通过，原件在PM-minimum-preparation-01和fresh-admission-at-sole-original-root-grant.json。正确新Controller H21a/modified=false/SHA29717a9d已PM独立核；首次worktree错误VCS输出保留并拒绝，进程级assigned Git路径纠正。唯一grant `dd2185-original-root-sole-resume-grant2622` 已于22:02签发，原2632创建对不改；正常Controller实际启动1、原root POST实际1/body16B，HTTP202接受同root/previous/installation的新Task `b16779527aeec75da2ebad370c1121f5`。

新Task首次自然结果已由PM独立核：**failed/bootstrap/DD outcome unknown，dd.bootstrap_not_complete**；Bootstrap receipt为failed/download/download_failed。原capture/freeze/installer prepare/archive Download保持各1，不发送新reboot；旧accepted reboot在同installation/newbootb40d真正最终系统核对后变complete。仅Bootstrap新增attempt1，未进入Node CLI install、restore prepare或import，不冒完整管理/恢复成功。正常SIGTERM1、actual wait exit0、六holder drain、PID/原Source holder/32185 listener/Node连接消失及WAL/SHM absent均亲核。原首Task整行与全部既有Task/log保持；27表中仅tasks新增一条和task_logs新增两条，其余25表含Trust3/所有Source-B/账本相同，九份保全与key/config SHA-size-mode保持，工作DB/private plan仅记录本次真实结果。独立原件在 `.local/dd-reinstall/pm2622-bootstrap-prerequisite/PM-independent-sole-original-resume/review.json`，Worker原件沿2632/one-original-resume。

本2622的一次继续预算已消耗，准确下一障碍是正常冻结HTTPS资产下载的 `download_failed`。现存安全receipt和原Task日志未指明哪件资产或curl原因，不能据此前HEAD200推实际下载成功或补造具体网络结论；原下载脚本退出时按既有trap清私有stage，未执行Node安装。下一owner仍PM14：独占管理原唯一Worker、保全本次Task/原件并在直属重定后决定该正常下载障碍的下一有界处理；第二resume/更大返修不在本任范围。当前只收口原已授只读原件交回、版本发布与PM独立结果核对，准确failed/unknown/缺口owner交清即反思；没有继续修复的充分连续收益时沿同任务capi交接，不以完整DD未完或Worker active延任。完整DD/不同预封独立终验/新贡献/正常中断/发行merge和生命周期保留。

一次正常HTTP POST的原Task `6ce00aa958557fb711dc37779978932d`、installation `0ca75cfa12ddec87d0d1792a4e88de8c`、Node `9acece2f9024a0f05e04c73819d0aa56`、OS12/amd64/整vda，实际正常Controller H7792448f/产品0f308，首自然 **failed/wait-system/outcome unknown，dd.trust_confirmation_required** 历史保持。capture/freeze/prepare各1完成，原archive89,794,560B/df857ae5仅Download1/Retrieved持久后reboot1 accepted；原Task FinalSystem仍null、Bootstrap/restore/import0。前任PM2611已通过正常Nodes候选HTTP409、明确四字段CAS仅1次Trust2→3和fresh-test HTTP200四阶段true；独立亲核真正最终Debian12/amd64、PID1systemd、vda1 ext4真实根盘、同Node/installation/installer5c697ad成功late标记及newboot b40d96e8，同原MAC/IP/gateway，final cloud50已运行virtio_blk/scsi_mod、SLAAC动态地址/default proto ra与accept_ra2/autoconf1已见，finalOS无rdisc6未补工具。该原2611 checkpoint时原Controller退出/外部writer none、全部旧grant耗尽、PM SSH已闭；前任独立只读实见curl不存在、当时原Bootstrap下载不先安装curl，DD先记录Bootstrap已尝试且不重放。原resume技术校验可满足，当时现场缺下载前提，原2611未授新grant、实际resume0，未冒API拒绝或已执行失败；本2622最小实现、实际准备、唯一grant及新Task自然结果取上段；原首Task历史与最新同root结果分列。当前安装成功不冒完整DD/恢复或浏览器changed-key UI已验。

前任PM2591同次独立核验四份原件入口保持，本任完整核其当前结论/证明边界；真实kernel/raw2387/mod1376、两完整index/全部3包/rdisc6 ELF-GLIBC闭包/357ko同6.1.0-50及NIC八依赖等未变成果复用。原installer raw/mod/builtin无virtio_blk/scsi、matching50 storage UDeb仅index声明及当时具体取得/加载过程unknown保持，不因当前finalOS驱动运行补旧历史。当前独立Trust/真正最终系统/原件保全与完整Source核验在 `.local/dd-reinstall/pm2611-trust-resume/`；9条目、1 ordinary member/0 services经原ValidatePackageMembers全部通过，关键Source/Binding-B/Client21170/82048保持，retained eligible=true/frozen enforcement=false quota_exhausted/currentB false分别保事实，不筛members/归一化/改账本。原WorkerDB/key/Task接续，不重建空DB或移交PM不同预封输入；原2611因准确curl障碍/解除owner可交清而到界反思，原件入口 `.local/dd-reinstall/pm2611-trust-resume/original-resume-barrier.md`；本2622已由直属明确最小正常下载前提区间；未变已验成果按原版本/证明边界复用，当前新grant前另fresh。

已审合的原恢复同步执行体、CLI最终冻结/代际收据、Controller原包取回/只读provider和0f308同次产物保全不重做。原0f308本地11DD/四normal HTTP-同SQLite-单Dispatcher-认证SFTP/取消保2MiB/旧Bundle阶段与首次import结论只按原fixture边界复用，入口 `.local/dd-reinstall/capi-scope-2573/PM-review-0f30881d/`；不冒真实installer或不同预封终验。原v1.3/SHA、2552/2566精确名单、七helper/debian.cfg460b、Bundle仅!Prepare.Attempted比较、shared/ValidateTarget/owner/迁移/账本和全部保全边界保持。

原c266完整包/previous DB-WAL-SHM/upload704304641 plan已离盘保全，入口 `.local/dd-reinstall/capi-scope-2531/accepted-c266-originals/manifest.json`；旧首恢复e71 complete/首次B0拒绝及F11补10591/41024到21170/82048、重复Updates空只是原已验结果，不是本次新贡献或PM不同预封终验。原be5938dd core-start cause缺失unknown/一次隔离probe未重现、晚8192未归因保持，不补managed。前任 `pm-handover.md` 当前段只到2531历史标题之前，其旧元数据不代消息箱2611/2609当前事实。

[v0.1.5显式预发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.5)仍是clean H0541cc2f1145ec0e5c712c8089c40fb12f258c2b/metadata R825e36d5cd653859f34671aa161fceea64de5d28；匿名六资产/实际build/API/manifest已配对，amd64实跑、arm64构建分列。新Node产品须new clean H/new tag，不覆盖旧资产。本段不发行/merge。完整DD/原root恢复、真实changed-key正常UI/新贡献去重/正常Controller-Task-browser中断、PM不同预封亲验/正式发行/main/current/catalog和Worker-PM全生命周期继续归原完整目标，创建/换绑/checkpoint均非完成。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
