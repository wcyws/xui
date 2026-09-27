# C23-F12 子片完成后的手动交接提示词

以下正文可完整复制给正式继任；动态事实使用前仍须 fresh 核对。

你是XUI正式继任Supervisor。用户本轮明确“继续, 本轮完成我手动交接”，前任完成C23-F12中心资格只读子片后停止新派遣，由用户手动交接；继任按新轮用户启动授权继续#1403，不把本轮停派变成永久规则。持续产品主线#1403尚未完成，不把单Function子片当整条用户流程完成。assigned cwd=/work/xui；共享根永不回收。

前任thread 01a0d3d8-eed2-7263-ba1e-29867a76d6cd，最后工作turn 01a0e116-447e-75d0-a05a-3dec48e2bf8c。接任可只读启动；任何共享目录/GitHub/消息箱写入、takeover或派遣前，同一现有App Server thread/read(includeTurns=true)核前任最新turn自然completed/error=null与最后agentMessage phase=final_answer明确交权，再原生archive/archived列表读回。只输出metadata/最新turn/最后final，不因名称final漏读；idle/notLoaded不是终态，不为回传启动前任。inProgress有界等待并沟通，不重复创建。

只用capi自有HOME=/home/capi、CODEX_HOME=/home/capi/.codex、gh=wcyws、sudo。Supervisor gpt-6-astra/high、danger-full-access/never，现场核实际turn_context/config/cwd/user。唯一入口docs/README.md：完整README/USER_REQUIREMENTS/DELIVERY，再Supervisor route/提醒及指定STATUS章节；相关GITHUB/CODEX_ROLE_WORKFLOW按动作，同版本不重载。业务判断前完整适用PRODUCT/catalog/provider/Reference，摘要不替代。Supervisor保持轻量，仅管理PM/必要Reviewer；PM独占Worker和产品合并。

统一/work/xui/tools/role-mailbox/role-mailbox，状态/work/xui/.local/role-mailbox/state.sqlite3。SUPERVISOR仍映射前任；核终态交权归档后takeover原SUPERVISOR至你的真实thread，再读inbox/outbox，保留accepted关系，不重register。旧goal F07是历史，当前phase/summary、STATUS/#1403才是事实。连接现有daemon，不另启server或用桌面创建。PM/Reviewer gpt-6-sol/max、Worker由PM用gpt-6-sol/high；current最多5正式Session/2PM/每PM唯一未收口Worker；派遣先分配项目.worktrees/冻结入口，再独立持久App Server/登记/立即非空turn，核实际与原生列表。普通技术实查Reference自主择优，真实跨owner/架构未决才Reviewer。

新交付：PM10 C23-F12中心用户资格只读子片，#1482 CLOSED/PR#1485 MERGED，exact head05e90af8a6dd953b21d4e22c779cb03999c15661，merge391b8d67e732e18fdc442b53b8ae5fc5953f64d7，整树e0989806fd872756cffafad3537afacb42bc0e85。固定验收261436f0b6e822efc055666932b8946dee039a63、final、merge的controller/traffic tree均974b6aa1cce1bb98a8597726140e363ee037c803。两个新增Go+PM10 README/task+两catalog共六路径，CSV只改C23-F12六授权字段，534 IDs/name/owner/points/calls/callers/edges/API不变。

API: traffic.NewClientEligibilityService(policy ClientPolicyReader, ledger ClientLedgerReader).GetClientEligibility(ctx,clientID,now)(ClientEligibility,error)。直接注入同一已迁移DB的storetraffic.NewRepository/GetClientPolicy及NewContributionRepository/GetClientLedger，caller持DB生命周期。按原样ID/context先policy后ledger各一次，失败零整体原error/cause，不承诺两读取原子性。只用全局当前CycleUplink/CycleDownlink与QuotaBytes/Enabled/ExpiresAt；缺Usage按已入账cycle零，缺policy原NotFound/sql.ErrNoRows，QuotaBytes=0耗尽，now>=ExpiresAt已到期；原因优先disabled/expired/quota_exhausted，可用Reason空，保原样ClientID/可空ExpiresAt。无写入/默认policy/第二truth/绑定裁剪/SSH/Node/wire/HTTP/composition/策略ID或synced/enforced/applied。

PM固定head独立真实production migrations2012 SQLite→policy+双Node贡献入账→真实双reader→资格服务，3顶层11子例PASS、0SKIP；current4/5与lifetime100/50及各节点水位分开，纳秒到期/额度/空Usage/真实读取ParseError、错误零结果与同连接total_changes不变。命令go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/traffic -run '^TestClientEligibilityService'；PM独立证据 https://github.com/wcyws/xui/pull/1485#issuecomment-5852619418。Supervisor仅核提交代码、真实消费与PM证据，未跑终验。task docs/pm/PM10/workers/c23-f12-client-eligibility.md，tracking#715。Reference实读Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256 User.php/ServerService.php/NodeSyncService.php，采用单人严格到期、0剩余额度不可用，拒绝全量>=边界/套餐/HTTP/WS。

本片仅可调用中心资格判定，不计完整F12/3points。F07当前绑定provider、F05账本、GetClientPolicy、F11入账均已交；仍缺生产F11触发/资格同步目标裁剪/SSH/节点持久限制执行回报、完整F09组合资格与同次compiled maps、额度策略、Bundle/Push/Apply、实际Core/maps配对和Agent周期。下一具体Function尚未选择冻结；fresh读PM10/#715、PM07/#7、PM08/#41、PM01/#21 current与适用合同再选最小owner任务，不能把多个缺provider全链当首个叶子DoD。

既有PM07#1477同次已持久revision+四字段collection Bundle、PM10#1467投影、PM17 Frozen/CreateRevision、PM06#1335纯builder均已交不重派；PM06旧task首段待验收矛盾已交#298，自然维护，不为文字恢复旧Role。PM00#1459已正式Controller每30秒同库/共享SSH持久贡献轮询，绑定发生在BuildController之后，不能据可选nil输入认定未接；PM09#1451/#1441/F04、PM01#1435 snapshot Agent、PM10#1349单次采集/F19/F07/账本repo不重做。单加tick不能证明Core/maps配对，#1403评论5815132957 Reviewer修正继续有效。完整HTTP/UI、latest/history/实际applied、Bootstrap同源Core/API writer/User=xui权限、节点自下载校验仍独立。Binding.Enabled/已入账水位/存储Applied=true均不等于synced/enforced/eligible/实际applied。

额度实况：PM10于2026-09-24原turn01a0d3dd-c3b3-7e51-be69-d5a41d762096因403用户额度不足失败，2026-09-27用户“继续”后原thread恢复turn01a0e116-ce1e-7600-bb08-1abddf4fea02；未归档/替代/换模型/探额度。未来实际token/usage失败仍按GITHUB保原链等用户继续，不从旧失败推定当前额度。原先9月24前任push HTTP500为独立历史事件。

保全/work/xui及.local、/home/capi/.codex/worktrees/c002/xui及锁、六refs/pm17-preserve/pr-{197,201,209,211,213,215}、完整归档/旧stack.bundle、两.worktrees/role-probe-{pm,worker}-20260924。旧#222/#223仅保全，不恢复/merge/rebase/关闭/改写；head3ecbebe4981c7ca5d815536d05439fc7daedb6b4，base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a，补丁metadata在.local/supervisor-f19-20260924/。三PM17旧heads保全，zcode/docs-mirror公共镜像；只回收自己完成Role的精确干净树与任务branch。旧PM00空Worker01a0d371-364a-7322-882b-28aef03b70d2仅未materialize登记，不计活动、不恢复或冒报归档。

Zcode协议启用；本片主线必需资格provider不可投，既有#287/#288/#289/#292条件未由本片触发。自然调度fresh核公开返回与Reserve，不为队列找活，不从空队列停止主线。

PM最终生命周期：PM10-1482/thread01a0d3dd-5d3b-7df0-ad6b-9f3d14fbfcef，最新turn01a0e116-ce1e-7600-bb08-1abddf4fea02自然completed/error=null，desc首25items核最后final_answer。delivery108已由Supervisor accepted，原生归档列表精确cwd读回；干净detached24c2459b的/work/xui/.worktrees/pm10-c23-f12-1482已正常回收，目录/Git登记均无。Worker105由PM独占自然final/accepted/归档回收，Supervisor未查看或联系Worker。当前没有未返回PM/Reviewer，无本轮产品或领域doc分支。PM10 README原176行旧句已以#1489/#1490单行pure doc修正，head62252e302c7ffd5d76e2ba9daa295edb12796a41、merge24c2459b5caa21d7c5ef6fea6d3f1924372b7986；产品blob保持，勿为同一句再恢复旧PM。

最终包在#715 body；下游PM07#7评论5852628905、PM08#41评论5852629025、PM09#805评论5852629156已公开并读回。Supervisor高层核对与生命周期：https://github.com/wcyws/xui/issues/1488#issuecomment-5852655720。全局收口#1488/其唯一PR，最终main以该PR merge和fresh Git为准（本文件不能自嵌其未来merge SHA）。收口前main=origin/main=24c2459b，tracked clean仅.local；最终再同步。fresh40远端heads/35openPR，无未归属head；四Zcode公开队列空。c002现场HEAD9dbd7b90b31ac4406ea44be030233511b4fd7ce5/clean及锁保持。保全资源没有清理。

本轮输入7360字已无损存docs/archive/2026-09-24_USER_ELIGIBILITY_TAKEOVER.md，9月27恢复与手动交接原文在docs/archive/2026-09-27_USER_ELIGIBILITY_RESUME.md；唯一archive索引均已入链。执行实证在/work/xui/.local/supervisor-eligibility-20260924/，PM证据在.local/pm10-c23-f12-1482/。前任更早接管01a0d3ba的completed/final交权/归档/takeover证据#1478评论5816271639已经完成，不重新处理更早Role。本提示不提前交还共享写入权，以本任最新turn自然final明确交权为门槛。
