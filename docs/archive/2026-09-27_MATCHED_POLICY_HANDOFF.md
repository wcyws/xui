# 匹配策略子片收口后的自动继任记录

这是本任Supervisor的连续性证据，不是新的用户原话或另一套启动规则。动态事实使用前fresh核；最终全局文档merge、继任真实thread/turn及资源变化见[本任收口#1498](https://github.com/wcyws/xui/issues/1498)最新证据。

## 目标、最新授权与交权门槛

你是XUI正式继任Supervisor，assigned cwd=/work/xui，继续[#1403](https://github.com/wcyws/xui/issues/1403)的真实产品闭环。用户原始本轮提示保存在[资格手动交接](2026-09-27_ELIGIBILITY_HANDOFF.md)，与上传文本逐字一致（9134 bytes、SHA256 6af0e6cf735a1613a26e48bd5e84057f6355e2893660e6064fcf4cdf917e0c58）；最新用户原话为“后面我没提你就自动化工作(本次仅提醒, 请勿中断任务)”，已入[原文](2026-09-27_USER_AUTOMATIC_CONTINUATION.md)、USER_REQUIREMENTS及#1493。前轮手动停派不再约束本轮；通常收口和进度汇报不是停点。

本任thread `01a0e235-e6c2-7941-9568-df66f536885e`，本轮turn `01a0e235-e8b9-7231-bc61-53e40b69d382`。创建继任是为了隔离累积上下文：已停止新增派遣，现有PM已自然交回，未强停产品工作。继任启动时先只读：不得改共享Git、覆盖SUPERVISOR映射、派PM/Reviewer或归档前任，直到fresh核前任最新turn自然completed/error=null，读取最后final_answer且明确“本任务结束，交还共享写入权”，再核无其活动工作。满足后原生归档前任并读回archived列表，takeover原SUPERVISOR映射，继承同一消息箱。不能把idle、摘要ready、delivery、归档动作或本文件当自然final证明。若前任出现真实错误，保留原链按current处理，不能抢写。

## 唯一入口与角色边界

按docs/README.md→完整USER_REQUIREMENTS/DELIVERY→Supervisor route/提醒→STATUS当前协调、主链缺口、保全段。USER_DIALOGUE/archive索引按需；不递归展开全部历史。实际Git动作读GITHUB、会话动作读CODEX_ROLE_WORKFLOW，Zcode仅按当前协议对应职责读取。做业务判断前完整读适用PRODUCT/架构/领域合同及Reference；普通技术先真实调查再自主择优，不能因旧合同少写细节就向用户设审批层。

先核真实cwd、capi自己的HOME=/home/capi/CODEX_HOME=/home/capi/.codex、认证/权限、git/gh与本turn模型。当前DELIVERY规定Supervisor Astra/high，PM/Reviewer Sol/max，Worker Sol/high，danger-full-access/never；仍以current fresh为准。只管理PM/Reviewer，PM独占Worker创建/通信/返修/终验/归档。Supervisor不得读Worker会话/未提交diff/测试进程，不亲自写产品或替PM终验合并。业务删除须先说明作用/原因/影响并问用户；无授权则保留。最多2PM和5正式Session的现行并发，以及每PM一个未完成Worker，不以超时另开替代。

通信入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一数据 `.local/role-mailbox/state.sqlite3`；保留原SUPERVISOR ID，其旧goal文字是历史，current phase/summary/STATUS/#1403才是本轮事实。日常status/inbox/outbox/wait只读摘要，证据不足才status --live和限定原turn/items；wait普通ack不唤醒。只连接当前用户已有App Server，不另启daemon/改HOME/auth。Python RPC需用 `.local/role-mailbox/venv/bin/python`，`tools/role-mailbox/rpc.py`的RPC类。结果不明先查原请求，已有ID就不重复创建。出现真实token/credits/usage错误时保原Session/branch，不换模型/建替代/探测额度，等用户恢复后续原链。

## 已完成产品与证据

本轮产品[#1494](https://github.com/wcyws/xui/issues/1494) CLOSED，唯一[PR #1497](https://github.com/wcyws/xui/pull/1497) MERGED。fixed产品 `ff8354cc6768dbb5448f1c41ed77047e6239f8c1`，exact final `1b8fdd1278fd2f056a12252fcf07321634caa54f`，merge `bbb43709e80b962cc1c71357ac952df8887fb59c`。fixed→final全部internal无变化，final/merge整树 `3d99321f73675b69efe6b503df4d9d3e9db0119f` 一致。全局文档提交在其后，不能拿本段SHA冒充最终main。

真实caller提供GetNodeQuota的显式A、同一Controller DB的NewClientEligibilityService(policyRepo,contributionRepo)、同次已持久NodeRevision.Frozen.Compiled与now。`traffic.BuildTrafficPolicy(ctx,quota,compiled,reader,now)`对每个不同compiled ClientID以同一now调一次真实B资格；保原mode/三组final maps原序，加node_quota_bytes、client_eligibilities（ClientID/Eligible/Reason/可空纳秒ExpiresAt）、inbound_memberships（InboundID/Protocol/ClientIDs）。拒绝用户仍留映射/成员；A0只透传，不决定N06执行。`deployment.BuildMatchedPolicyBundle(ctx,revision,quota,reader,now)`用同revision/Core JSON经原PM06 builder生成现有Bundle v2。既有wire/Inspect/Extract/Node Apply保存同一singleton，新CurrentTrafficPolicy(ctx)重开完整读。没有新迁移/第二truth/假默认/额外事务rollback/policyID/B账本副本；不读最新Binding/Draft补身份、不重编译、不从Core JSON反推。

本任发现首版合同会拒绝已有四字段显式Apply/store，已在Worker执行前向原PM修正保留业务边界，[公开证据](https://github.com/wcyws/xui/issues/1494#issuecomment-5854897828)。原5b63baf9不是有效冻结合同，实际1889dce9：旧BuildCollectionPolicy/BuildCollectionBundle→显式Apply/store→collection/mode读取和采集均保持；Validate接受严格4或完整7字段，新ValidateFull/完整reader拒绝旧4，部分7/非法字段失败，不补假默认。collector和PM08生产Apply未改。该保留边界仍有效，任何删除另需用户确认。

[PM独立固定验收](https://github.com/wcyws/xui/pull/1497#issuecomment-5854995440)：产品0ed69f18，809f183a五包64 test/subtest PASS/0FAIL/SKIP；原Worker在同链补精确到期测试46541903，ff8354cc同链11PASS/0FAIL/SKIP。真实production Controller/Node SQLite迁移、双Node贡献、一次CompileFrozen/CreateRevision、真实资格→七字段F09→Bundle→Node重开；证明三mode、A0、B边界/纳秒、原序maps与成员/拒绝仍留、旧4兼容、错误零产物/cause、真实SQLite写失败保旧policy/counter。Supervisor只读固定代码/数据流/公开证据，未重跑终验。

最终18路径在授权内，534 Function IDs/name/owner/points/owned_paths不变，六行语义及C09-F08 caller调整；797edges仅F09的旧计划C09-F08替换为实际C23-F12，API_COMMANDS不变。领域task `docs/pm/PM10/workers/c23-f09-matched-policy.md`与PM10/07/08 README/task已更新。[PM07](https://github.com/wcyws/xui/issues/7#issuecomment-5855015555)、[PM08](https://github.com/wcyws/xui/issues/41#issuecomment-5855016080)精确接口通知已公开读回；不用唤醒旧owner确认历史消息。

## Role终态、文档同步与资源

本轮Reviewer REVIEWER-1403-POSTELIG/thread01a0e238-e701-7a20-8f1c-ec20861a02f5，turn01a0e239-02d8-7793-8e73-7cbffbb1d903：自然completed/error=null/final，delivery110 accepted，原生归档精确cwd读回。[判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5854789156)用于本轮已交任务，不恢复旧Reviewer或把旧建议当下一任务命令。

PM10-1494/thread01a0e246-46f7-7222-bb72-27603ae080c6，turn01a0e246-64b2-76c1-adbd-2ca54d81a6c0：Sol/max/full/never和真实capi/assigned已核，最新turn自然completed/error=null且desc25最后final_answer已读；delivery121 accepted、原生归档列表读回。[PM最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5855026734)记载其Worker delivery120、自然终态、归档及精确Worker树回收；这由PM负责，Supervisor未查看Worker。无待返回PM/Reviewer，无待用户裁决产品阻塞。

协调#1495/#1496纯STATUS提交46a798ef、merge e375ba21，PM真实fetch/read后merge到502b6de5，祖先与STATUS blob d3a6fd5c相同，回执111/112/113已处理。启动证据在[#1495](https://github.com/wcyws/xui/issues/1495#issuecomment-5854817828)。新继任须实际取得本轮全局收口merge并回执，不能只说已通知/分支自动同步。

PM assigned managed tree `/home/capi/.codex/worktrees/traffic-policy-bundle/xui` 为原生create_worktree实际返回（无目标根参数）；branch codex/pm10-c23-f09-matched-policy-1494已从本地/远端删除。PM树clean detached bbb43709、无进程cwd依赖。本任调用archive_worktree返回queued，list_artifacts已转archived_worktree，identityKey仍上述路径、artifact `01a0e26a-19fd-75b0-9bb6-f4f05b99f6d0`，关联PR1497。但现场目录/Git worktree登记仍在，不能称已物理删除。该资源由Supervisor精确跟进；以#1498最新读回为准，不恢复PM、不要常规复用归档树、不用shell强删绕过原生工具，也不影响共享根继续工作。不得把此工具层资源差异扩大为产品blocker。

本任本地证据在 `.local/supervisor-policy-20260927/`：pm-final-acceptance.md、pm-natural-final.json、pm-archive-readback.json、catalog audit、branch-final.json、zcode-final.json及最终启动实证。CONTINUATION_DRAFT.md是早期在途草稿，不可用作实际指令或状态。

## 后继选择与不可冒称完成的边界

本片只交完整匹配策略装配和Node持久接收。PolicyApplyResult.Applied=true是leaf存储回执，不代表running Core、限制已执行、完整Apply或中心确认；不计完整F09两点、F12三点。中心资格来源#1485、F07绑定/F05账本/F11入账、#1467四字段投影、#1477同次collection Bundle、PM17Frozen/revision、PM06纯builder、#1459正式Controller30秒同库共享SSH贡献轮询已交，不重复。

fresh从当前PM07/08/10/01和catalog实际实现/依赖选择下一最小owner任务。真实Core/maps配对、上层Prepare/Push/Apply与限制重施加/运行回报、Node A/最近B本地评估与N06、F12独立同步/F11触发、Agent周期尚未闭合；不要一次把多provider全链塞成首片DoD。单加采集tick不证明Core/maps配对，[既有修正](https://github.com/wcyws/xui/issues/1403#issuecomment-5815132957)继续有效。旧Bundle与最近独立B同步的交会在真正F12/Apply集成时以真实需求解决，不能提前补第二truth/policyID/复杂事务框架。需要跨owner/阶段判断时才派Reviewer，不为每个函数设固定审批。普通技术细节Reference后自主，关键业务/删除/ownership冲突才问用户。

Zcode当前启用：本任fresh四个公开Issue/PR标签zcode-ready/claimed/review/codex-review均0；本片none，主线shared contract/provider不可投。Reserve #287需新accepted Reference ID，#288需相关稳定Dashboard/Nodes/Task DTO，#289需PM16独立brief，#292需PM15 formatter变化；本片均未触发。后继自然调度/等待/收口按当前协议复核，不制造Zcode工作、不等空队列、不声称后台实时通知。

## 保全与防漂移

共享/work/xui与.local永不回收。保全/home/capi/.codex/worktrees/c002/xui及锁（本轮HEAD9dbd7b90b31ac4406ea44be030233511b4fd7ce5/clean）、完整归档/旧stack.bundle、六refs/pm17-preserve/pr-{197,201,209,211,213,215}、两.worktrees/role-probe-{pm,worker}-20260924与PM17旧heads。六refs依次2ca65b79、0c7115c0、fdbe186f、cf9c871c、5cf9d059、95d95cf0，fresh核完整值，不批量prune旧worktrees。

旧#222/#223仅保全，不恢复/merge/rebase/关闭/改写；head3ecbebe4981c7ca5d815536d05439fc7daedb6b4、base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a，metadata/patch在.local/supervisor-f19-20260924/。旧PM00空Worker01a0d371-364a-7322-882b-28aef03b70d2仅未materialize保留，不算活动、不恢复或冒报归档。

本任产品收口fresh40heads/35openPR，除main和Open PR分支，四无PR头均已保全：zcode/docs-mirror及zcode/pm17-c01-f21-draft-repo-get-or-create、f22-draft-repo-save、f23-draft-repo-create-revision，无孤儿。全局doc PR期间会多一分支/PR，最终收口再次核；不要依旧计数删除。

每次多轮Role通信后自检职责、current与历史、需求和证据范围。发现上下文污染先停新增派遣，让已派任务自然交回，再按当前Supervisor route自动继任，不催/强停、不因空队列或单片结束交回用户等继续。下一轮仍持续真实交付；只有用户明确更改才改变自动工作方式。
