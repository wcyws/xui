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

原e451一次现场段已到首准确结果与Source/SSH控制交清点（2026-10-25 UTC）：稳定SupCF `sup2806-after2813-minimal-owner-field-interval` / 决定 `/work/xui/.local/supervisor-dd-owner-admission-continuation-20261025/PM2813-next-owner-admission-scope.md`（SHA `eb48fde492aaa6e3d4ec3337a7b580c6998da7d181a3cea92d817950039e1c3c`）下，原PM90/原52完成六项必要owner/current/adapter绑定；现场合同clean-pushed `ab5e2928047ec9a3a8290a8d62ddc53fd4bdc6fa`、唯一grant `dd2185-http1-latest292-pm2790-once`于13:04:57发送，原52本人ACK2819后执行。唯一POST202生成51968，界内未得自然终态，正常drain后Source failed/wait-system、DDunknown；完整Source、独立post SSH保护和本人keeper释放均已核清，POST/driver额度已耗。现稳定Sup82 `sup2828-bound-final8b3-and-finalsystem-readonly`明确原PM90下一有限只读区间：收清原59最终8b3取版后，仅沿51968.previous292/Root6ce/Node9ace/installation0ca/真Plan5537的现consumer和已有安全原件核FinalSystem/WaitSystem首准确谓词事实或缺证、owner/必要动作，连同current/完整SourceSSH/control出版交清即止。新现场、修复、第二尝试或Source/信任/OS/owner/可靠性变化停受影响依赖交原链。原2790 request/result三字段不改；当前区间取原2790目录 `PM2790-current-finalsystem-readonly-work-interval.json`，原field区间及原52 creator仅保历史，不授新SSH/Controller/driver/POST/下载/install/restore/产品改或新证明，不为文档唤醒无依赖原52。

唯一 integrating `PM14-2184` 直属稳定 `SUPERVISOR`，完整目标仍为正常 System 单 Node 整盘确认、完整包/计划持久保存、一次安装重启、真正最终系统识别、现 Nodes 信任确认、可信匹配管理基础/同 Node 恢复及首次当前限制。原 [#2184](https://github.com/wcyws/xui/issues/2184)、branch `codex/pm14-dd-reinstall-2184`、唯一 [Open Draft PR2186](https://github.com/wcyws/xui/pull/2186) 保持，完整 PM/Worker/DD 未 delivered/accepted、未合 main；原 v1.3/2552/2566 全合同及产品名单保于 [dd-reinstall.md](workers/dd-reinstall.md)。

本2790正式capi PM `01a17290-2062-72b1-954b-f34f148b4788` 已沿唯一原创建对 `/work/xui/.local/supervisor-dd-ingress-input-continuation-20261025/pm14-2790/request.json`、`result.json` 实际换绑稳定PM14-2184，原2790接管时直属稳定SUPERVISOR86 `01a17286-b967-76a2-ba6f-031da5eb3056`；同稳定SUPERVISOR曾沿唯一auto2806接至capiCF `01a172cf-b56c-79b3-bbd0-a9ef1f65c22e`，现已沿唯一auto2828实际接至capi82 `01a17382-7826-7e32-8cdd-cb1dcfbc991d`、前任CF归档complete；原PM90/原52及任务对象不变。前任64最新aa8b自然completed/error=null、queue空与本人对应控制交回无冲突，原result finish-handoff返回绑定本任及前任archive complete，未代release、不复用2781已完成result。actual gpt-6.1-sol/max、never/danger-full-access、capi自有HOME/CODEX_HOME/daemon及非空turn/cwd持久列表已核；启动基线clean2c98670，原Issue2184/branch/唯一Open DraftPR2186/Worker52不变，无create/register/辅助agent。身份、原request三字段、19项精确必读版本与理解在该唯一目录 `successor-identity.json`、`successor-understanding.md`、`successor-required-version-check.json`；绑定/归档取 `successor-finish-handoff.json`。原e451技术范围和一次上限保持；本次实际具体grant已发并消费一次，首unknown与当前SourceSSH/control见下。

用户2026-10-25最新原话“你把它弄关机了 我已经重新打开, 管理地址依然是10.1.2.22, 你试着自己找地址”，完整原件 `/work/xui/.local/supervisor-dd-ingress-input-continuation-20261025/user-powered-on-original22-update.md` 已亲读；稳定Sup指令 `sup2792-pm2790-bound-powered-on22` 已handled。原入口的新资料条件已满足，旧未答/待用户IPv6前置失效；本任已沿原Source一次新认证自行核当前接口/地址，事实如下，不再问同一问题。此前“参考项目怎么做的？实在不行你可以用远端的VS去尝试，全部授权，记得保护ssh密钥，避免后续无法登陆”及 `sup2708-user-authorized-precli-resume-20261025`/完整 `user-authorized-reference-resume.md` 仍为本题局部例外来源，remote VS指原VM，不换host或重问旧授权。scope2707与旧grant只为已耗尽历史；2790创建request/result三字段保历史不改。接管及10:31首TCP结果已按2802/2803交清，稳定Sup随后沿 `sup2792-after2802-original-ssh-once` 明确同PM90下一有界SSH区间并已本人handled2804，完整三字段在本2790目录 `PM2790-current-original-SSH-work-interval.json`，开始前本人三项可靠续任依据已写入 `successor-understanding.md`。以下e451历史现场当时须授前Source/信任/SSH保护/控制等前置与本人具体sole grant；开机消息本身不代认证或保护，已完成的新SSH证据见下，现POST额度已耗且只读区间不授新现场。前段 `sup2806-current-closeout-only` 已handled2807：Sup86自身唯一auto2806交接不改变可靠PM90/原52，当时本PM仅出版读回与原52取版/SourceSSH控制收口；原2813收口及随后材料/field段均已结束，本任现只读界以本页Sup82有限段为准。

唯一Worker `WORKER-PM14-2185` / capi `01a17052-b3cb-7300-a446-a3136ce3a704`、parent稳定PM14-2184、原assigned/Issue2185保持，只由本PM管理。原2774 local2c45项manifest SHA `97171e5464466ba23080a75538fa6d8cac623b81b49d00a7e9b23787adb6ec78`、44项UID库存 SHA `86e7fac7e0f40eecca6e07cc6853036d59cbdc0d87c437dc7492a857b2992240`、ready SHA `aa207b69991ecabb6c4b9f2a1cb3f7c11482031ba800adc7fd936df03dfb19b2`及旧29/167原件保留。本次原52本人承接PM明确creator，FA完成最小六项材料与ab5e两current实际取版；PM独立核全部字面差异/原guard、适用引用及原件metadata后才发具体grant。原52实际2a/sol-max/never-full在原assigned可靠独占本次现场，13:19:20正常drain后以2821/2822交原结果、完整Source与执行权给PM，并原位发布 [Issue2185结果](https://github.com/wcyws/xui/issues/2185#issuecomment-6398242267)。PM13:48 fresh核2a自然completed/error=null、queue空、paused0、handoff=null，Controller/driver/wrapper实际PID均消失；交回后原52新增SourceSQL/SSH/Controller/POST为0。原2798/2800 owner-only/历史取版、AST/help/compile或expected标识均不代现场许可；唯一grant已耗，现执行权无在途，最终两current取版回执单列，不重建Role或重绑已消费field封版。完整Worker/DD未delivered/accepted，Sup不越级联系或验收Worker。

原v1.3“只接续确未执行且有新明确准入的步骤”和DD“已开始/unknown的脚本或Bootstrap不以重试补证明”的具体冲突保持为原历史。原可信 `failed/download/download_failed` 证明CLI未调用，Bootstrap仍已Attempted1；本次用户选择正是允许该精确安装前失败例外，不以普通failed `node.bootstrap`/公共26.7.28代替本题DD私有26.9.9，不洗白旧unknown。现 [DD公开请求与Task条款](workers/dd-reinstall.md#唯一公开请求与-task-结果) 原位限定：同Root/Node/installation/精确Plan/完整Source，经原resume新显式请求及fresh准入，关联旧attempt消费一次DD私有新Bootstrap尝试；missing/mismatch/Bootstrap operation unknown/install/Started或可能运行拒绝，新尝试未知不可退回旧failed再放行。GET、Controller重开和持久payload不生成准入，Root6ce仍为owner，公共Bootstrap/Node/sharedTask/ValidateTarget/provider/owner迁移/账本不改。

原2707结果只改五个已授DD文件；ed7由原Worker交，原PM在assigned独立核完整production diff/spec/consumer并亲跑4核心转换、9关键拒绝、2原Run双流/exit知识子例，均exit0、无skip。隔离链实际消费 ResumeDDTask→pending→LoadAndDelete→execute→ExecutePlan，NodeOS/Run与一处Core digest leaf为明确fixture；另用字节原DB/plan复制件、真实Core digest和05206fc5九entries完整源包，独立证明真实failed-download准入、原Root/前Task关联、fresh initial/management全字段DeepEqual及全Source所有client-B/currentbindings。原预封oracle未改，真实Controller二进制Hed7/modified=false、SHA `7fa5d835e6c4d3b63014d2da44768d5fe78bfd6e17c97d704de87ef01d79693a` 无overlay。材料入口为assigned `.local/dd-reinstall/precli-resume-20261025/PM-independent-local-review.json` 与Worker同名私有目录 `LOCAL-RESULT.md`；不重跑旧诊断/全矩阵，无业务删除。Reference固定Xray-install e741a4f与reinstall 5c697ad适用完整单元已亲读，采用安装前明确失败后的新显式尝试，不执行上游安装器。

本地关键证明/PM独立核后，PM于04:43–04:51 fresh绑定实际clean候选/完整Source/Root6ce/原Taskb167/真正Plan.ID5537、全部members-B/currentbindings/Trust3/九保全及独立新SSH，发唯一grant `dd2185-authorized-precli-resume-20261025-once`。实际normalController1、latest b167 resume POST1/body17B含newline、HTTP202/新Task `29232cf5332e1910d7e60850283928bf`、Bootstrap ExecutePlan/Run1；首准确结果Task **failed/bootstrap**、DD **unknown/dd.bootstrap_not_complete**、新Bootstrap **failed/download/download_failed**、Attempted=true/未complete，CLI安装/Restore均未进入。此grant已耗尽，当前ed7的continuation已消费，不能凭该旧grant从旧b167或新292再Bootstrap、回退旧failed或清零本次attempt。原Root仍为安装owner，latestTask不是owner。

本次历史上限是POST/linkedTask/ExecutePlan各1、CLI/Agent/Core各curl+digest最多一轮、原curl/defaultCA条件APT最多一组update/install、CLIinstall≤1；managed后仅记录明确未尝试Restore preparation/alignment/import各首次≤1。已耗尽一次grant，未用条件分支不转为第二尝试，该已耗尽历史grant的剩余现场预算全部0：第二POST/CAS/prepare/ExecutePlan/诊断下载轮/安装/Restore、新DD/OSprepare/archiveDownload/reboot/freeze、发行/merge均0，旧download-only grant1/round1仍耗尽。生产normalController无overlay，VCS H=`ed7c0550f2f3ea95a7be7a81c5d979e955cb838a`/modified=false、SHA `7fa5d835e6c4d3b63014d2da44768d5fe78bfd6e17c97d704de87ef01d79693a`。真实driver于05:02:33.694862UTC交回，driver920049/Controller920057消失、正常SIGTERM/actualwait0/drainedtrue、Source应用FD0/32185无listener/WAL-SHM absent、SQL/SSH已Close；native active不代表现场writer，driver/Controller exit0不冒远端Run exit0。

本次原Run SSH shell exit1，stdout71B/SHA `6f07570174f8c2da6fe9dc91f39cee0340406a8ccbf6a526f852a6979f32eca0`、stderr86B/SHA `75478b26781d254e6485febefae55340583da0136675dd3a969d7fd5bf9915bd`；当前原stderr是 `curl: (18) HTTP/2 stream 1 was not closed cleanly before end of the underlying stream`。具体失败asset/逐curl-digest退出/实际条件APT次数未单独捕获则unknown，不用当前字节补旧b167 asset/exit/stderr/cause或冒网络根因已证。PM独立逐字核Source原件与Worker copy一致，证据 `PM-independent-current-Run-originals-review.json` / Worker `field-once/ExecutePlan-original-raw-receipt.json`；同Source `node-dd-plans/6ce00aa958557fb711dc37779978932d/bootstrap-29232cf5332e1910d7e60850283928bf/{stdout,stderr,result.json}`0700/0600只存原Run字节/exit知识，不存stdin/auth，不成共享日志或新Source权威。失败后零第二尝试，不冒完整DD/新贡献/正常中断/不同预封终验/发行或main。

原已耗尽一次执行前后独立新root SSH均成功，此段仅历史。实际入口为原root/password、private_key=false、authorized_keys/authorized_keys2为空或不存在；不称私钥登录，不为本例新建key或改SSH入口。PM保留本次原会话，post亲核新连接、原服务器SSH keys/sshd配置/端口22/权限/Trust3和boot保持后才正常release keeper907518/session47159，当次SourceSQL/SSH/Controller句柄0；03:30旧keeper只历史。客户端私钥/认证秘密仅留capi授权私有存储，不打印/不入Git/GitHub/普通日志或归档、不读复制root Codex认证；非预期hostkey变化沿原信任确认停依赖，不关闭校验/清known_hosts/静默替换。证据 `PM-independent-post-SSH-and-stage-review.json` / `PM-keeper-release-after-post-pass.json` 在assigned本次私有材料目录。

原scope2668唯一download-only grant1/round1仍耗尽，三件成功不补旧asset/exit/stderr/cause。stage `/var/tmp/xui-dd-download-diagnosis2668`0700、3payload+56证据记录+manifest共60files0600/59原manifest entries，PM独立核本次前后全部60SHA相同；无活动租约，仅PM14私有只读保全随稳定Role接收，不执行/清理/消费。原 `diagnostic2668/current2684-boundary-handover.md/json`、2692/2693/原stage disposition和assigned `after-download2695/local-conclusion.md`、`current2695-boundary-handover.md/json`及最新d3 mechanical handback按未变版本复用，不重跑旧证据矩阵。

以下仅原2707→292现场历史，当前51968/Source新差量以本页下方本次记录为准。全部Source所有members-B/currentbindings、Trust3、05206fc5完整九entries/H0541-R825/v0.1.5/Core26.9.9与九保全/key/config保持。PM独立核原Root6ce/b167整行、全部旧6Task16log、原Bootstrap failed receipt/Attempted1/DDunknown与原capture/freeze/prepare/reboot步骤原样；该历史收口时7Task18log，仅新增292 Task1/log2，27表其余25全部相同。原DBa6582db0/335872B和privateplan6d9b5fd4/23996B字节复制件留assigned `original-before-admission/`；该历史收口时生产DB `57f1afc53f5d28e67c5c50d8833d987e81c350ed37c5a629b74cf48aa37235a8`/348160B、privateRecord `7603ef7125ef065ccb2bedfc711b14e77657b16c316fa5080eab282b940d0641`/25683B合法新增本次结果，不冒旧当前文件SHA未变。Bootstrap ownerRoot6ce，真Plan.ID `5537ca665e8b420c7d822bfb997c7071722459f179dbe717c56b3f804505b04e` 与private文件SHA分列，initial/management/完整包不变；c266/previous DB-WAL-SHM/be5938dd unknown/晚8192未归因不洗白。原件依据 `PM-independent-first-field-Source-review.json`，完整Source保护不禁止授权Task正常写自身新状态。

原2707本地独立证明、唯一292首准确结果和post新SSH/全Source/旧历史/九保全已交清，原短包/反思在assigned `.local/dd-reinstall/precli-resume-20261025/`，旧一次grant永久耗尽。当前沿原Sup85 `/work/xui/.local/supervisor-dd-http2-result-continuation-20261025/next-scope-decision.md` 已冻结[HTTP/1.1与最新失败接续](workers/dd-reinstall.md#当前2740-http11与最新可信失败接续)：仅共享download.go及测试、DD recovery/execute/service及同名测试八路径上限，实际不需要者不动。沿现单个continuation正常前进，新Task关联当前最新可信安装前失败，旧Root/b167/292 Task链及原raw保全，不硬编码292、不清零/回退、不加第二历史源。PM03仅原下载HTTP1.1说明；catalog仅C07-F03 state_contract、C26-F09 input/output/state_contract/test及同ID镜像，永久owner/其它字段/边不变。本地材料只本assigned与原Worker `.local/dd-reinstall/http1-latest-resume-20261025/`，0700/0600。

当前clean产品候选仍为 `83e4c2be9d4909ba48ee243bd1f5e76653ecd4d1`，仅download.go/test与DD recovery.go/test四实际路径；此前必要适配仅两current及六项私有绑定材料，本次只读收口仅更新两current，产品/共享合同未改。原PM2740亲读完整差量/真实consumer并亲跑7个HTTP1脚本场景、14个原DB57f/record7603/052完整包+真实固定Core digest的DD场景，exit0/无FAIL或SKIP；NodeOS/SSH/Node所有权与curl/APT/CLI明确为fixture，无Core overlay。原证据 `http1-latest-resume-20261025/PM-independent-candidate-review.json`、两份PM-proof receipt及旧29/167按未变字节复用，没有重跑证明。普通83 Controller SHA `0b74b763c8e84f445bcf10a839edb08be4b274020d5c88bf235080867193b4e5`/36277677B/clean83/modified=false/无overlay，本次实际启动1次并正常drain；因ExecutePlan0，本轮没有新增现场HTTP1三资产成功证明。原local2c45/44已验且保留；新增六项足够适配实际PM90/native/currentab5e/唯一原52，51项manifest仅原45引用+原45manifest+五个必要输入、自身不计。原52实际field区间/solewriter及授前Source/身份/信任/SSH保护/材料条件在PM安全receipt中逐项核清；当时未比较保存FinalSystem与当前boot相等，不能据此称完整FinalSystem准入已过；取版ACK或编译不构成许可，已消费的ab5e绑定不随最终current出版再派生。

本次实际新SSH前后保护（原10.1.2.22:22，2026-10-25 UTC）：PM12:59:10独立建立新认证主会话及既定第二新登录，均transport_error=false/remote shell exit0；本人保留主会话直至现场交回。执行后13:44:28.951633046–13:44:29.421819195Z又作独立新登录和完整只读保护，成功exit0；22类保护记录逐完整行及重复计数与本人12:59直接before核同。共享SSH provider/原Source Node/credential/confirmed Trust3未变，信任为原 `ecdsa-sha2-nistp256` / `SHA256:XyVT/PuIoMjBx1rwcieFcw3Xvo8Cu+PEKffUFNffwNU`，password-auth存在/private-key-auth=false、authorized_keys为空或不存在。凭证只在capi授权内存/私有存储，immutable Source SQL在SSH前关闭，不进Git/GitHub/普通日志，不读复制root Codex认证；本地known-hosts不替代Source信任，未改key/hostkey/authorized_keys/sshd/端点/路由/OS，认证失败不自动重试。旧11:11认证属于已释放历史，原keeper raw的D7 PM_thread是历史字段，当前真实owner由PM90/native/process证据确定。

用户开机后已自行读取并在本次执行前后核同原VM ens3：MAC `52:54:00:f0:d0:29`、IPv4 `10.1.2.22/27`、全局IPv6 `240e:39a:384:5530:5054:ff:fef0:d029/64`、link-local `fe80::5054:ff:fef0:d029/64`。Debian12/x86_64/systemd、root `/dev/vda1`、disk PTUUID `1a4b802e`、installation `0ca75cfa12ddec87d0d1792a4e88de8c`/Node `9acece2f9024a0f05e04c73819d0aa56` 和开机后boot `53bc32ca-fb8f-4b02-9efb-ee6e04dc07f4`保持；SSH服务active、有效端口22/配置、keys/authorized_keys状态、3个hostkey指纹、27个保护路径全部同执行前直接基准。stage `/var/tmp/xui-dd-download-diagnosis2668`0700/60files0600/59原manifest entries，完整60份SHA及size/mode/UID/GID/mtime前后核同，仍只读保全不执行/清理/消费。地址是本次接口事实，未另连IPv6、猜IP/扫描、改Source入口或再probe；旧待用户IPv6欠项已解除。

本PM13:38本段亲做一次完整readonly immutable Source SQL并关闭：27表全列/行数/typed全行SHA逐表与原52after核同，原52before亦与本人授前12:22全27表精确相同；当前8Task20logs，仅新增51968 Task1及其logs2，旧7Task18logs按完整行SHA与重复计数保留，其它25表全部不变。Root `6ce00aa958557fb711dc37779978932d`仍安装owner，Node9ace/installation0ca/真Plan.ID `5537ca665e8b420c7d822bfb997c7071722459f179dbe717c56b3f804505b04e`保持，latest51968、newTask.previous292、单currentContinuation三方相同。当前DB SHA `a671af7a42e77cb74ee7194d677bf24a10f9c9543d25bdc5efde3bd88a894cd8`/360448B，privateRecord SHA `461f8f22f97e3b2792c0a16867ab5c979807a6b047d47232b46b4033fd9c3262`/24303B；两文件仍0600/UID1002/GID0/非symlink，仅授权新Task正常差量，private顶层仅latest_task_id/result/bootstrap_continuation变化，原8保护字段/5旧attempt完整保留。16项current保全+旧a658/6d9独立副本共18项逐SHA/size/mode/UID/GID/mtime/非symlink核清；除上述DB/private正常差量外其余16项完整七字段不变，执行后SSH及13:47释放后再次核18项与本次SQL直接字节基准全同，语义据此复用，不重复SQL。原授前DB57f/348160B、record7603/25683B的实际before复制件保留，旧a658/335872B和6d9/23996B不冒current。05206fc5/40842826B完整九entries/H0541-R825/v0.1.5/Core26.9.9、全members-B/currentBindings/Trust3/initial-management、九保全/key/config及旧raw全保；CLI HTTP2原stderr仍仅旧292历史，未回滚/清洗Source、改中央身份/Binding/B或重跑fixture。

前一11:11 SSH段发现的旧PM2762/native01a171fb/current2c/旧expected绑定阻断，已按本次Sup有限安排由原52本人作最小六项适配并由PM独立核齐：`run-production-once-PM2790.py`、`verify-login-PM2790.go`及binary、`candidate-binding-PM2790.json`、`work-interval-PM2790-material-field.json`、`materials-sha256-PM2790.json`，实际current合同ab5e和原52接收者绑定准确，原控制guard/执行语义未删改、未伪装旧owner。helper沿原本地Go cache/provider构建，原45/44/29/167及封存2c文件不改、不预派生整套；51项只增加必要输入/引用。PM本人实际授前亲核fresh全Source、原Root-latest292/Plan、普通83/既验proof、原52可靠creator/实际执行权、独立新SSH和保会话/远端保护/solewriter齐，实际grant SHA `7bb39a78abb46a869b676c061b3fe1877faa155126087813a0f62539dec6a023`才唯一发送；现已消费并以本次首unknown停止，旧download-only/precli grants均仍耗尽。

本次唯一e451首准确结果：原292 `29232cf5332e1910d7e60850283928bf` 的resume POST1 / HTTP202，13:09:19.306997613Z生成新Task `51968c6b670dc89c5e97fe66ecf5be35`，previous_task_id仍292、Root6ce仍installation owner。600个原观测中第1个为queued/bootstrap/0%，随后599个为running/wait-system/40%，界内没有自然success/failed；13:19:20正常SIGTERM/drain后，实际Source Task为failed/wait-system/40%，DD outcome=`unknown`、error_code=`dd.final_system_not_confirmed`。新 `bootstrap_continuation.attempt` 的id=51968、attempted=false/completed=false/outcome空，本次continuation无result字段、无新Bootstrap Run双流/exit目录；queued的bootstrap阶段标签不代表ExecutePlan。旧Root/292 failed/download/download_failed及原Run是受保护历史，不补为本轮下载结果。actual driver1、normal Controller start1、resume POST/newTask各1；Bootstrap ExecutePlan、CLI/Agent/Core各curl+digest、APT、CLIinstall及所有Restore均0。唯一POST/driver预算已消费，首unknown即停受影响现场；未知只核原关联，不回退旧failed、不重发POST/driver、另probe或补下载/安装。原条件e451（SHA `e4510cdd55c9455271d8beb10d2657047422bc5cc3dbd2e3550f74ce4b53fcf8`）上限未改，未调用的分支不转成第二现场额度。具体FinalSystem/WaitSystem首准入冲突和运行证据界按下方本次只读核对；Source `missing_interval`仅原早包/最终切点丢失区间通用说明，不是新具体欠字段证据。

本次FinalSystem首准确只读事实（稳定Sup82区间）：原Source执行前/后非空 `result.final_system.boot_id` 均为 `b40d96e8-9a69-43d3-91b7-95be767e4495`，本PM12:59与13:44独立SSH原件的当前boot均为 `53bc32ca-fb8f-4b02-9efb-ee6e04dc07f4`。正常83 consumer `internal/controller/dd/execute.go:502` 要求已确认final boot与当前 `readTarget` boot相同，否则返回 `previously confirmed final boot changed`；已证存储确认值与独立观察值冲突。若运行consumer读到该53bc且前序谓词通过，则这项guard会拒绝；已有原件未保存每轮consumer返回值/末次具体cause，不能认定它是唯一实际运行根因。

| 现consumer谓词 | 已有原字段/证据与可证界 |
| --- | --- |
| `recovery.go:390`、`execute.go:136`：Node/endpoint/credential和confirmed Trust等于原Target/Trust | 原27表/18项和12:59/13:44保护原件已核，POST202证明初始正常准入；逐轮运行值未留。 |
| `execute.go:31`、`:59`、`:487`：root/systemd/native Debian/dpkg架构/整盘背书根盘/PTUUID/boot/8字段 | `recovery.go:564`实际新认证readTarget成功后才POST202；本人原观察有root0/systemd/Debian12/x86_64/vda1/PTUUID/boot，未留生产8字段或逐轮dpkg输出。Resume丢弃返回Target，未在enqueue前核完整FinalSystem。 |
| `execute.go:491`：OS/架构匹配，boot不同于原pre-install Target | Options12/Target amd64、原Target boot=`ca7561ae-0470-4d4b-9d9b-1b66f43d3c2c`，独立当前12/amd64/53bc与此谓词相容；不冒逐轮通过。 |
| `execute.go:494`、`:499`、`reference.go:86`：原installation marker关联 | 前后原marker的0ca/9ace/12/amd64/vda/installerCommit `5c697ad66f686ced595a556bfc0691732e7db4fa`逐字段相同，符合现marker比较；无新TaskID要求，Root安装owner未变。逐轮命令exit/读回未留。 |
| `execute.go:502`：已保存FinalSystem boot必须等于当前boot | Source非空b40d与两次独立53bc确切冲突；不清零FinalSystem、改历史或删除guard取通过。 |
| `execute.go:28`、`:324`、`:333`、`:510`：wait-system与通用unknown | consumer等待30分钟/轮询10秒；600个原API观测是driver界限，正常SIGTERM/drain不证明自然30分钟超时。新Task仅两条通用running/handler error日志，保存的通用code不足以分辨逐轮readTarget/marker/boot错误与取消；Bootstrap仍未attempt。 |

授前fresh Source/SSH保全核同和POST202不等于完整FinalSystem准入；本PM此前未把保存final boot与开机后当前boot作这项直接比较，本次只读补出该冲突。具体owner为PM14的DD FinalSystem准入/Source合同，稳定SUPERVISOR决定同一installation换boot后如何保原关联作必要重新确认的下一有限安排；所需新运行证据、产品修正、Source写或现场尝试均在本段外，不自行选择关键业务行为。原22地址/授权资料欠项已解，不重问用户；e451已耗，未执行分支不添预算。完整谓词/源码SHA/安全原字段与证据界在原2790目录 `PM2790-FinalSystem-first-admission-fact-readonly.json`（SHA `fbd5e09aad58a5e21a42ae5ce8a4906dc6c5222db2e8e9ee570c4f9f66565cb6`）；本段新SQL/SSH/现场/材料派生/产品改/证明运行均0。

本次控制收口已亲核：原52Controller1352352/driver1352344/wrapper1352343正常SIGTERM/drain/wait0且PID消失，32185无listener，Source应用FD无holder/无未观察者、SQL关闭、WAL/SHM absent。13:44执行后独立新SSH及全保护核同后，本PM13:46:31.040901141Z只释放本人keeper1343431，actual unified-exec wait0/PID absent/原认证连接关闭；当前无保认证会话或现场writer。本任已核受保护本机入站sshd1427966（capi@notty）/root0500的FD目录并单列，旧4139511已消失；观察范围是capi Source应用，不冒全用户FD0、VM idle或以该限制推solewriter。旧keeper1247988于11:15:29已释放且未复用。原现场段首unknown与完整SourceSSH已收清；本次已授权只读段到上方首准入事实/证据界，完成原两current/同Issue评论/唯一DraftPR准确出版及control交清即止，新运行证据或修复归直属下一有限安排。本段未新开SQL/SSH或现场，不授第二POST/driver/下载/install、新DD/OSprepare-reboot或发行merge。

原52最终8b3取版/control已沿原唯一事件收清：本人59自然completed/error=null、queue0、真实handoff=null，clean detached `8b3a704b7bc26caf3d868ebf5398758101df6a42`；README全SHA `77c838a8d89a3b8ff2d4d5d074b0c5efb0cdea0a293250ffc8d14ccba2d14f99`/34703B，DD全SHA `bd3ae5a21e098c853734b6ac38f0d076e39bc75ca356048386f5dbe77f34fd69`/147653B。原2825/2826完整receipt SHA `3ad605e8411a061c8659bcbc0493820f903b109a373c1e7c1fe56c51684c10ad`、PM独立review SHA `b625ac1d2d2ddc2a574cda05dc16ba0c6fb7ffb8f54f9947542f1e9be60c6b09`已核两doc/历史tail、全部11差量块/7相关段、57封存和18Source精确字段；2827仅机械自然final提示。原52在途0/execution authority none，已消费ab5e六材料/grant/field-once不改不重绑；59回执只证8b3，不冒本人取得本次只读文档更新。本次更新无新field依赖，不再唤醒原52，也不accept完整DD/Worker。

本2790目录当前原件：`PM2790-e451-all-fresh-before-sole-grant.json`、`PM2790-e451-sole-grant-dispatch.json`、`PM2790-e451-independent-first-result-full-Source-review.json`（SHA `e46917d711790733cb89e008936889bc637fb74a2f4c39967e6bdb5a0ad9cc4c`）、`PM2790-e451-independent-post-SSH-and-release-ready.json`（SHA `890ce7d37ec8c556abaf80570a09a08d58e5d2b618bdf29274d1bffb5263ed9c`）、`PM2790-e451-final-Source-SSH-control.json`（SHA `849bade45e462a8f0ee5570c91e2ca56e22b576faf8f9a6420e9b9f3d5b21c3a`）和 `original-e451-field-SSH-preservation-20261025/`。原52HTTP1私有目录 `PM2790-e451-first-accurate-result-and-handback.json` / SHA `64b192bc5d80c80ab73e8fba279cdce053628c0029ada9602527882fc7932240`、原 `field-once/execution-result.json` / SHA `0debda43826534c6897591ad33d676e635cff88ab3a473a2285ea36d80f92846`及622原输出全部由PM独立核完整metadata；600观察逐件读取，本轮无Run而旧Run完整保留。结果与下一owner取 [原Issue current](https://github.com/wcyws/xui/issues/2184#issuecomment-6394172303)。11:11 SSH/11:14 SQL/11:15旧release及10:31 TCP原件明确保为历史，不补旧curl具体asset/exit/cause。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
