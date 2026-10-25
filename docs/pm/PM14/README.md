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

唯一 integrating `PM14-2184` 直属稳定 `SUPERVISOR`，完整目标仍为正常 System 单 Node 整盘确认、完整包/计划持久保存、一次安装重启、真正最终系统识别、现 Nodes 信任确认、可信匹配管理基础/同 Node 恢复及首次当前限制。原 [#2184](https://github.com/wcyws/xui/issues/2184)、branch `codex/pm14-dd-reinstall-2184`、唯一 [Open Draft PR2186](https://github.com/wcyws/xui/pull/2186) 保持，完整 PM/Worker/DD 未 delivered/accepted、未合 main；原 v1.3/2552/2566 全合同及产品名单保于 [dd-reinstall.md](workers/dd-reinstall.md)。

本2790正式capi PM `01a17290-2062-72b1-954b-f34f148b4788` 已沿唯一原创建对 `/work/xui/.local/supervisor-dd-ingress-input-continuation-20261025/pm14-2790/request.json`、`result.json` 实际换绑稳定PM14-2184，直属稳定SUPERVISOR86 `01a17286-b967-76a2-ba6f-031da5eb3056`。前任64最新aa8b自然completed/error=null、queue空与本人对应控制交回无冲突，原result finish-handoff返回绑定本任及前任archive complete，未代release、不复用2781已完成result。actual gpt-6.1-sol/max、never/danger-full-access、capi自有HOME/CODEX_HOME/daemon及非空turn/cwd持久列表已核；启动基线clean2c98670，原Issue2184/branch/唯一Open DraftPR2186/Worker52不变，无create/register/辅助agent。身份、原request三字段、19项精确必读版本与理解在该唯一目录 `successor-identity.json`、`successor-understanding.md`、`successor-required-version-check.json`；绑定/归档取 `successor-finish-handoff.json`。原e451技术范围和一次上限保持，具体新grant未发。

用户2026-10-25最新原话“你把它弄关机了 我已经重新打开, 管理地址依然是10.1.2.22, 你试着自己找地址”，完整原件 `/work/xui/.local/supervisor-dd-ingress-input-continuation-20261025/user-powered-on-original22-update.md` 已亲读；稳定Sup指令 `sup2792-pm2790-bound-powered-on22` 已handled。原入口的新资料条件已满足，旧未答/待用户IPv6前置失效；沿原.22自行核下一最小连接/地址事实，不再问同一问题。此前“参考项目怎么做的？实在不行你可以用远端的VS去尝试，全部授权，记得保护ssh密钥，避免后续无法登陆”及 `sup2708-user-authorized-precli-resume-20261025`/完整 `user-authorized-reference-resume.md` 仍为本题局部例外来源，remote VS指原VM，不换host或重问旧授权。scope2707与旧grant只为已耗尽历史；本任区间只取2790原request三字段，新现场仍须原e451全部fresh前置和实际具体sole grant。开机原话不证明SSH认证、远端保护或solewriter。

唯一Worker `WORKER-PM14-2185` / capi `01a17052-b3cb-7300-a446-a3136ce3a704`、parent稳定PM14-2184、原assigned/Issue2185保持，只由本PM管理。原2774 local2c45项执行manifest SHA `97171e5464466ba23080a75538fa6d8cac623b81b49d00a7e9b23787adb6ec78`、44项UID库存 SHA `86e7fac7e0f40eecca6e07cc6853036d59cbdc0d87c437dc7492a857b2992240`、ready SHA `aa207b69991ecabb6c4b9f2a1cb3f7c11482031ba800adc7fd936df03dfb19b2` 已由原PM2762实际逐件核版/元数据/完整字面派生；旧3d/29/167与正常83 binary保持，不预派生45套或重跑7+14。本任实际绑定后只发 `pm2790-capi90-original52-owner-only`，原52本人handled2798、最新9b自然completed/error=null、queue空、真实handoff=null，亲自交管理owner、SourceSQL/SSH/Controller及现场业务句柄/在途0；未fetch/派生/重封/改旧材料。原local creator区间已经可靠收尾，旧expected ID只标识原材料；owner通知、封包或AST/help/compile均不授新field权。Source/原22 SSH/Controller/solewriter与grant仍PM控制，下一field必须creator明确可靠区间、全部fresh前置和本PM实际具体sole grant。控制原件取本2790目录 `original52-owner-only-latest-turn.json`、`original52-after-owner-only-queue.json`、`PM2790-current-inbox.json`。完整Worker/DD未delivered/accepted；真实交接不撤销/重建/强迫扩段，Sup不越级联系或验收Worker。

原v1.3“只接续确未执行且有新明确准入的步骤”和DD“已开始/unknown的脚本或Bootstrap不以重试补证明”的具体冲突保持为原历史。原可信 `failed/download/download_failed` 证明CLI未调用，Bootstrap仍已Attempted1；本次用户选择正是允许该精确安装前失败例外，不以普通failed `node.bootstrap`/公共26.7.28代替本题DD私有26.9.9，不洗白旧unknown。现 [DD公开请求与Task条款](workers/dd-reinstall.md#唯一公开请求与-task-结果) 原位限定：同Root/Node/installation/精确Plan/完整Source，经原resume新显式请求及fresh准入，关联旧attempt消费一次DD私有新Bootstrap尝试；missing/mismatch/Bootstrap operation unknown/install/Started或可能运行拒绝，新尝试未知不可退回旧failed再放行。GET、Controller重开和持久payload不生成准入，Root6ce仍为owner，公共Bootstrap/Node/sharedTask/ValidateTarget/provider/owner迁移/账本不改。

原2707结果只改五个已授DD文件；ed7由原Worker交，原PM在assigned独立核完整production diff/spec/consumer并亲跑4核心转换、9关键拒绝、2原Run双流/exit知识子例，均exit0、无skip。隔离链实际消费 ResumeDDTask→pending→LoadAndDelete→execute→ExecutePlan，NodeOS/Run与一处Core digest leaf为明确fixture；另用字节原DB/plan复制件、真实Core digest和05206fc5九entries完整源包，独立证明真实failed-download准入、原Root/前Task关联、fresh initial/management全字段DeepEqual及全Source所有client-B/currentbindings。原预封oracle未改，真实Controller二进制Hed7/modified=false、SHA `7fa5d835e6c4d3b63014d2da44768d5fe78bfd6e17c97d704de87ef01d79693a` 无overlay。材料入口为assigned `.local/dd-reinstall/precli-resume-20261025/PM-independent-local-review.json` 与Worker同名私有目录 `LOCAL-RESULT.md`；不重跑旧诊断/全矩阵，无业务删除。Reference固定Xray-install e741a4f与reinstall 5c697ad适用完整单元已亲读，采用安装前明确失败后的新显式尝试，不执行上游安装器。

本地关键证明/PM独立核后，PM于04:43–04:51 fresh绑定实际clean候选/完整Source/Root6ce/原Taskb167/真正Plan.ID5537、全部members-B/currentbindings/Trust3/九保全及独立新SSH，发唯一grant `dd2185-authorized-precli-resume-20261025-once`。实际normalController1、latest b167 resume POST1/body17B含newline、HTTP202/新Task `29232cf5332e1910d7e60850283928bf`、Bootstrap ExecutePlan/Run1；首准确结果Task **failed/bootstrap**、DD **unknown/dd.bootstrap_not_complete**、新Bootstrap **failed/download/download_failed**、Attempted=true/未complete，CLI安装/Restore均未进入。此grant已耗尽，当前ed7的continuation已消费，不能凭该旧grant从旧b167或新292再Bootstrap、回退旧failed或清零本次attempt。原Root仍为安装owner，latestTask不是owner。

本次历史上限是POST/linkedTask/ExecutePlan各1、CLI/Agent/Core各curl+digest最多一轮、原curl/defaultCA条件APT最多一组update/install、CLIinstall≤1；managed后仅记录明确未尝试Restore preparation/alignment/import各首次≤1。已耗尽一次grant，未用条件分支不转为第二尝试，该已耗尽历史grant的剩余现场预算全部0：第二POST/CAS/prepare/ExecutePlan/诊断下载轮/安装/Restore、新DD/OSprepare/archiveDownload/reboot/freeze、发行/merge均0，旧download-only grant1/round1仍耗尽。生产normalController无overlay，VCS H=`ed7c0550f2f3ea95a7be7a81c5d979e955cb838a`/modified=false、SHA `7fa5d835e6c4d3b63014d2da44768d5fe78bfd6e17c97d704de87ef01d79693a`。真实driver于05:02:33.694862UTC交回，driver920049/Controller920057消失、正常SIGTERM/actualwait0/drainedtrue、Source应用FD0/32185无listener/WAL-SHM absent、SQL/SSH已Close；native active不代表现场writer，driver/Controller exit0不冒远端Run exit0。

本次原Run SSH shell exit1，stdout71B/SHA `6f07570174f8c2da6fe9dc91f39cee0340406a8ccbf6a526f852a6979f32eca0`、stderr86B/SHA `75478b26781d254e6485febefae55340583da0136675dd3a969d7fd5bf9915bd`；当前原stderr是 `curl: (18) HTTP/2 stream 1 was not closed cleanly before end of the underlying stream`。具体失败asset/逐curl-digest退出/实际条件APT次数未单独捕获则unknown，不用当前字节补旧b167 asset/exit/stderr/cause或冒网络根因已证。PM独立逐字核Source原件与Worker copy一致，证据 `PM-independent-current-Run-originals-review.json` / Worker `field-once/ExecutePlan-original-raw-receipt.json`；同Source `node-dd-plans/6ce00aa958557fb711dc37779978932d/bootstrap-29232cf5332e1910d7e60850283928bf/{stdout,stderr,result.json}`0700/0600只存原Run字节/exit知识，不存stdin/auth，不成共享日志或新Source权威。失败后零第二尝试，不冒完整DD/新贡献/正常中断/不同预封终验/发行或main。

原已耗尽一次执行前后独立新root SSH均成功，此段仅历史。实际入口为原root/password、private_key=false、authorized_keys/authorized_keys2为空或不存在；不称私钥登录，不为本例新建key或改SSH入口。PM保留本次原会话，post亲核新连接、原服务器SSH keys/sshd配置/端口22/权限/Trust3和boot保持后才正常release keeper907518/session47159，当次SourceSQL/SSH/Controller句柄0；03:30旧keeper只历史。客户端私钥/认证秘密仅留capi授权私有存储，不打印/不入Git/GitHub/普通日志或归档、不读复制root Codex认证；非预期hostkey变化沿原信任确认停依赖，不关闭校验/清known_hosts/静默替换。证据 `PM-independent-post-SSH-and-stage-review.json` / `PM-keeper-release-after-post-pass.json` 在assigned本次私有材料目录。

原scope2668唯一download-only grant1/round1仍耗尽，三件成功不补旧asset/exit/stderr/cause。stage `/var/tmp/xui-dd-download-diagnosis2668`0700、3payload+56证据记录+manifest共60files0600/59原manifest entries，PM独立核本次前后全部60SHA相同；无活动租约，仅PM14私有只读保全随稳定Role接收，不执行/清理/消费。原 `diagnostic2668/current2684-boundary-handover.md/json`、2692/2693/原stage disposition和assigned `after-download2695/local-conclusion.md`、`current2695-boundary-handover.md/json`及最新d3 mechanical handback按未变版本复用，不重跑旧证据矩阵。

全部Source所有members-B/currentbindings、Trust3、05206fc5完整九entries/H0541-R825/v0.1.5/Core26.9.9与九保全/key/config保持。PM独立核原Root6ce/b167整行、全部旧6Task16log、原Bootstrap failed receipt/Attempted1/DDunknown与原capture/freeze/prepare/reboot步骤原样；当前7Task18log，仅新增292 Task1/log2，27表其余25全部相同。原DBa6582db0/335872B和privateplan6d9b5fd4/23996B字节复制件留assigned `original-before-admission/`；当前生产DB `57f1afc53f5d28e67c5c50d8833d987e81c350ed37c5a629b74cf48aa37235a8`/348160B、privateRecord `7603ef7125ef065ccb2bedfc711b14e77657b16c316fa5080eab282b940d0641`/25683B合法新增本次结果，不冒旧当前文件SHA未变。Bootstrap ownerRoot6ce，真Plan.ID `5537ca665e8b420c7d822bfb997c7071722459f179dbe717c56b3f804505b04e` 与private文件SHA分列，initial/management/完整包不变；c266/previous DB-WAL-SHM/be5938dd unknown/晚8192未归因不洗白。原件依据 `PM-independent-first-field-Source-review.json`，完整Source保护不禁止授权Task正常写自身新状态。

原2707本地独立证明、唯一292首准确结果和post新SSH/全Source/旧历史/九保全已交清，原短包/反思在assigned `.local/dd-reinstall/precli-resume-20261025/`，旧一次grant永久耗尽。当前沿原Sup85 `/work/xui/.local/supervisor-dd-http2-result-continuation-20261025/next-scope-decision.md` 已冻结[HTTP/1.1与最新失败接续](workers/dd-reinstall.md#当前2740-http11与最新可信失败接续)：仅共享download.go及测试、DD recovery/execute/service及同名测试八路径上限，实际不需要者不动。沿现单个continuation正常前进，新Task关联当前最新可信安装前失败，旧Root/b167/292 Task链及原raw保全，不硬编码292、不清零/回退、不加第二历史源。PM03仅原下载HTTP1.1说明；catalog仅C07-F03 state_contract、C26-F09 input/output/state_contract/test及同ID镜像，永久owner/其它字段/边不变。本地材料只本assigned与原Worker `.local/dd-reinstall/http1-latest-resume-20261025/`，0700/0600。

当前clean产品候选 `83e4c2be9d4909ba48ee243bd1f5e76653ecd4d1` 已由原Worker52交2754 checkpoint并由PM快进集成，仅download.go/test与DD recovery.go/test四路径。原PM2740已亲读完整差量/真实consumer并亲跑三资产HTTP1.1/逐digest/首失败CLI0共7场景，以及当前DB57f/record7603/052完整包+真实固定Core digest的14个DD场景，无overlay、零FAIL/SKIP；真实Resume→pending→LoadAndDelete→execute→ExecutePlan单消费、旧7Task18logs/其它25表/allmembers-B/currentBindings/Trust3/完整initial-management与旧raw保持。NodeOS/SSH/Node所有权、curl/APT/CLI边界如实为fixture，不冒现场网络成功。证据本assigned `http1-latest-resume-20261025/PM-independent-candidate-review.json`、两份PM-proof receipt；Worker 167份原件SHA/mode经PM独立逐项核同，正常clean候选Controller绑定83/无overlay/modified=false且未启动。原PM2762已核原52实际取版/ff-only clean2c及正式2774 local2c45/44封包、旧29/167和普通83 Controller；本任只复用该已验版本与上述fixture结论，未重跑、未实质再派生。原local已可靠交回，当前owner-only回执不是新的现场准入，旧expected ID不能代e451具体新grant。

当前原22首个新连接事实（2026-10-25 10:31 UTC）：用户重新开机后，本任从原10.1.2.4/eth0 on-link对10.1.2.22:22只做一次有界TCP连接，成功约0.0003秒；neighbor由FAILED变为REACHABLE，MAC `52:54:00:f0:d0:29` 与原VM历史ens3一致。已找到响应的原IPv4管理入口；现有IPv6邻居无该MAC匹配项，未认证/未读取远端接口，不能声称已取得VM当前IPv6或fresh SSH同VM身份。未探另一入口、未重复旧timeout、未改路由/SSH-key/hostkey/authorized_keys/sshd/trust/Source端点/OS，socket已关闭、远端命令0；旧07:10/09:47不达/超时只为历史。共享manager/Source `node_ssh_host_keys` 仍唯一信任；本地known-hosts可读范围不替代该记录或构成已证认证根因。10:32本任完整字节和SHA/size/mode/UID/GID/mtime/非symlink重新核16项current保护原件及2项旧a658/6d9独立副本，18项全部同已验版。原current DB57f/348160B、record7603/25683B、05206fc5完整九entries包/key-config/旧raw/九保全保持；07:59完整27表/7Task18logs/其它25表/allmembers-B/currentBindings/Trust3/initial-management结论仅按整DB/record/包字节一致复用，本任未开SQL。current WAL/SHM absent、32185无listener、capi可读Source应用FD0；本机入站sshd PID4139511 FD目录root0500/capi errno13限制单列，不冒全用户FD0或remote idle。PM与原52本人SourceSQL/SSH/keeper/Controller/在途现场动作0；独立新SSH认证/保会话、远端keys/authorized_keys/hostkeys/sshd/stage60保护、可靠field区间和现场solewriter仍未验，reported exit0不代shell exit。e451具体新grant/POST/Task/ExecutePlan/下载/APT/install/restore全部0。首事实及完整控制原件在本2790目录 `powered-on-original22-first-observation.json`、`PM2790-current-complete-Source-and-SSH-control.json`，当前结果取 [原Issue current](https://github.com/wcyws/xui/issues/2184#issuecomment-6394172303)。本任先交首准确结果/current/完整SourceSSH并按DELIVERY三项反思；下一必要点为原Source信任下fresh SSH认证、读取同VM当前接口地址与保护事实，由稳定Sup明确下一有界安排、PM执行，不从TCP成功自动扩大或预派生field材料。若实际需新host/控制面/外部动作或信任/路由/OS变化，停受影响依赖沿原链交对象/理由/owner；全部fresh前置及原52可靠实际区间/材料齐才发原e451一次，不冒完整DD/Worker验收。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
