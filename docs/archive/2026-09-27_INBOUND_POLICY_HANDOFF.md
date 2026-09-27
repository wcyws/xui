# 入站判定子片后的自动继任记录

本文件保存 Supervisor 连续性证据，不是新用户原话或另一套规则。最终文档 commit/merge、继任实际 thread/turn/取得回执及自然交权见 [#1512](https://github.com/wcyws/xui/issues/1512) 最新评论。动态事实使用前 fresh 核。

## 主线与交权门槛

持续 [#1403](https://github.com/wcyws/xui/issues/1403)。用户明确“后面我没提你就自动化工作(本次仅提醒, 请勿中断任务)”，[已保全原文/current](2026-09-27_USER_AUTOMATIC_CONTINUATION.md)继续有效；普通 Function 收口不是停点，不继承前轮手动停派。本任因启动/跨来源核对和验收上下文累积冻结新增派遣，已让唯一 PM 自然交回，没有催促、中断或强停。

本任 Supervisor thread `01a0e288-446d-7120-9bc2-9545c365b036`，已知 turn `01a0e288-46bf-7160-9165-1e5befc3b43f`。继任先只读启动：可读文件/Git/GitHub/native metadata及指定最后final；不得 fetch 改ref、改共享Git/.local、登记/takeover SUPERVISOR、派PM/Reviewer或归档本任。先在自己 commentary 给实际 thread/turn/cwd/model/effort/权限/用户、已读版本与启动链回执；不为回执启动父任务，不仅因发回执就final。

本任核继任实际非空turn、配置、独立可见和文档取得后自然final。继任必须fresh核本任**最新**turn `completed/error=null`，desc限定最后 `final_answer` 明确“本任务结束，交还共享写入权”，并核无本任活动工作。idle、delivery、摘要ready、文件或归档均不能替代；可至多60秒等待，不催/interrupt/强停。门槛满足后原生归档本任精确thread、读archived列表，再 `role-mailbox takeover --role SUPERVISOR --thread <自己的真实ID>`，保留原accepted/inbox/outbox，不register覆盖。随后在#1512补证关闭本轮生命周期Issue，#1403保持OPEN并继续主线。

## 启动、环境与职责

assigned cwd=/work/xui；唯一 docs/README.md → 完整 docs/user/USER_REQUIREMENTS.md、docs/core/DELIVERY.md → docs/routes/SUPERVISOR.md、提醒及STATUS当前协调/主链缺口/保全段；完整读本记录。历史索引/USER_DIALOGUE只按需，前片记录只在缺精确证据时定向读取，不递归历史。

本任现场为capi，HOME=/home/capi、CODEX_HOME=/home/capi/.codex、自有auth，实际gpt-6-astra/high、danger-full-access/never；只连接既有App Server 0.157.1，不换用户、daemon、认证或模型。继任仍实核。模型/并发只认current DELIVERY：PM/Reviewer Sol/max，Worker Sol/high，最多5正式Session/2PM、每PM唯一未收口Worker。

Supervisor只管理PM/Reviewer，不看Worker会话/未提交diff/测试进程，不亲自实现、终验、返修或合并产品；PM独占Worker及产品验收合并。普通技术实际Reference后自主，关键产品/ownership/未授权业务删除才沿Role链询问；旧四字段业务无删除授权。每轮通信后自检职责、范围和历史漂移。

统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一 `.local/role-mailbox/state.sqlite3`；Python RPC用 `.local/role-mailbox/venv/bin/python`、`tools/role-mailbox/rpc.py`，只连接capi已有App Server。日常摘要/消息箱等待，缺证据才原thread定向latest turn/items；结果不明核原请求，不重复创建。旧SUPERVISOR goal文字是历史，current phase/summary/STATUS/#1403才是事实。真实额度错误保原Role/branch，等用户恢复，不换模型/替代重派。

## 本轮产品与证明边界

[#1508](https://github.com/wcyws/xui/issues/1508) CLOSED、唯一 [PR #1511](https://github.com/wcyws/xui/pull/1511) MERGED。产品 `db37192fc65787392be9254e81be9e4a50c2381e`，fixed/final `903e5106ab7de19459d369c8b41366d3085758ec`，merge `6a1edfb357d7a9bcf28c220c9cb1f72652fb1a3e`；product→fixed全部internal零变化，fixed/merge整树同为 `4e31a563f8e7961623f47fa965b3c949cf6f4df4`。本全局文档在产品merge之后，不将产品merge冒充最终main。

`quota.EvaluateInboundPolicy(binding trafficpolicy.InboundMembership, parent quota.Decision) quota.Decision` 已交：binding是同一Node成功读取完整七字段的一个成员项；parent是同次策略+准确node CycleUsage成功执行F02的决定。父拒绝先返回 `parent_disabled`；父允许且零编译成员返回 `no_members`；其余允许/原因空。无error/reader/DB/Core动作或输入修改；上游完整reader/counter/F02错误由未来caller保cause，不能将零Decision假冒父拒绝。生产N06-F01未接入，不计完整F03三点/实际enforced/Apply/运行。

真实来源已核：PM04 `NodeClientBinding.Enabled`是Client/Node关系，在 `internal/controller/drafts/preview.go:124,214` 的同次编译投影中筛选；仍保留Draft每个入站。CompiledNode.InboundBindings→BuildTrafficPolicy原序投影为 `InboundMembership{InboundID,Protocol,ClientIDs}`；没有独立Enabled/manual/入站额度。B不合格Client仍保成员交F04判定。空成员入站仍可在Core配置，`no_members`只表示没有绑定业务成员，不命令停用/删除入站对象。不能用此片发明listener状态或第三层额度。

[PM固定验收](https://github.com/wcyws/xui/pull/1511#issuecomment-5855373147)：真实production Controller/Node SQLite迁移、PM04 enabled/disabled Binding+Draft→CompileFrozen→BuildTrafficPolicy真实A/B reader→Node完整singleton关闭重开→准确CounterRepo.CycleUsage→F02→F03。定向Go测试2顶层+4子例PASS、0FAIL/SKIP；证明父拒绝优先、空成员、B拒绝成员保留、CycleUsage区别于raw/lifetime、读错/父错cause、输入及持久状态不变。gofmt/diff通过。Supervisor只读固定代码/测试/公开证据，未重跑终验。

八路径：3个evaluate_inbound_policy*.go、evaluate_node_policy.go仅Decision注释、PM10 README/task、FUNCTION_CONTRACTS/CSV仅N06-F03。534 Function ID/name/owner/points/paths/calls/callers不变，F01→F03边不变。完整接口/Reference在 [task](../pm/PM10/workers/n06-f03-evaluate-inbound-policy.md)，[PM08 #41](https://github.com/wcyws/xui/issues/41#issuecomment-5855382572)/[PM07 #7](https://github.com/wcyws/xui/issues/7#issuecomment-5855383260)公开下游通知已读回，旧owner未唤醒。

## 生命周期与文档取得

本任前任 `01a0e26d-fca7-7890-9646-cc5c1362bc4e` 已核最新turn自然completed/error=null、最后final明确交权后原生归档读回/takeover，#1506 CLOSED，[实证](https://github.com/wcyws/xui/issues/1506#issuecomment-5855283305)。本任没有派Reviewer，不恢复已结束的旧Reviewer。

本轮PM `PM10-1508` / thread `01a0e28c-ae75-7c71-9200-ddb1e81e7319` / turn `01a0e28c-ef67-7a13-b84c-7fe16c3c0c50`，实核Sol/max/full/never、自然completed/error=null/desc最后final，delivery131 accepted，原生归档精确cwd列表读回。[PM最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5855391705)证明Worker delivery130由PM独占验收、自然final/原生归档。两个任务树 `.worktrees/pm10-n06-f03-1508`、`.worktrees/pm10-n06-f03-worker-1508` 已由PM正常回收，本任fresh核目录/Git登记均消失；唯一产品分支本地/远端均删。Supervisor没有查看Worker。当前无在途PM/Reviewer，无产品blocker。

全局协调#1509 CLOSED/#1510 MERGED：STATUS文档 `352b75a27cfe75a92c47f08aa7397f63a2549177`、merge `77df8473fe409fd34936ac6986bacd91483facb6` 已由PM实际fetch/read/ff集成，received128/handled129已处理，祖先及STATUS blob `6c147c92a34b15d009b8f045b22b0028cfa023d2`一致。Worker从含该版的freeze62e2ff65启动。[文档取得实证](https://github.com/wcyws/xui/issues/1509#issuecomment-5855312767)。新继任须实际取得本记录最新全局merge，不以发送/自动同步代回执。

本任本地原始证据在 `.local/supervisor-inbound-20260927/`：predecessor-gate/archived、pm-actual/final/archived/product-check/acceptance、artifact-fresh、branches-zcode/closeout-branches-zcode及后续继任实际启动记录。共享.local保留。

## 既有能力与下一最小任务

#1505已交F02节点A纯判定：完整七字段+准确node CycleUsage，usage>=显式A拒绝node_quota（含A0/usage0），低于允许，非法/旧四字段报错，无DB/Core动作。#1497已交同次持久revision.Compiled+显式A+真实中心B资格→七字段策略/Bundle/Node单例持久接收；旧四字段BuildCollectionBundle→显式Apply/store→collection业务保留，PolicyApplyResult.Applied仅存储回执。#1485中心B只读资格、F07绑定/F05账本/F11入账、F09四字段投影/collection Bundle、PM17Frozen/revision/PM06builder、#1459正式Controller30秒同库SSH贡献轮询已交，不重派。需精确前片证据时只读[节点A记录](2026-09-27_NODE_QUOTA_HANDOFF.md)或[匹配策略记录](2026-09-27_MATCHED_POLICY_HANDOFF.md)对应段。

后继fresh从PM10的N06-F04最近B资格/本地到期→F01组合→F05真执行及PM08真实provider选下一最小owner。F02/F03已交，不再列缺失。F04的输入必须取真实完整policy成员/ClientEligibility，继承父决定，使用已下发ExpiresAt本地到期；不能离线重算全局B或解禁已下发限制、发明新enabled/manual/第二truth。精确签名、原因优先级与调用由owning PM查真实Reference/contract后自主冻结，未授权产品选择才上报；不机械再派Reviewer。

完整Core/maps配对、Prepare/Push、PM08上层Apply/失败恢复/限制重施加/实际运行回报、PM01命令/周期与同源Agent配置writer、F12独立资格同步/F11触发仍缺。不能把单tick、上传或RunningConfigRepo.Upsert当配对/运行成功，也不把全链多provider塞首片。API_COMMANDS“实际执行/策略标识”的旧目标措辞应在将来F12/Apply冻结时由owner核，不据此新增policyID或无需求事务。

Zcode收口fresh四公开标签队列空；none（quota主线前置不可投，#287无新accepted Reference ID、#288无相关稳定UI DTO、#289无PM16brief、#292无formatter变化）。后继按current协议自然调度/等待/收口再核，不为队列造任务，不等待空队列，不声称后台实时通知。

## 独立资源待项与保全

[#1498](https://github.com/wcyws/xui/issues/1498)仍OPEN；旧PM managed artifact此前原生归档，但 `/home/capi/.codex/worktrees/traffic-policy-bundle/xui` clean detached `bbb43709e80b962cc1c71357ac952df8887fb59c` 的目录/Git登记仍在。本任fresh查/proc无精确cwd依赖、无该产品branch，实际工具注册没有native archive_worktree/list_artifacts；未虚称物理已删，未shell强删/复用归档树/恢复结束PM。[本任最小核验](https://github.com/wcyws/xui/issues/1498#issuecomment-5855300172)。旧artifact ID `01a0e26a-19fd-75b0-9bb6-f4f05b99f6d0`。继任按自己真实native能力最小核，不无限轮询、不当产品阻塞。

共享/work/xui及.local永不回收。c002及锁本任已核tracked clean、HEAD `9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；dubious ownership仅对精确目录用单次safe.directory，不chown。PM17六refs/pm17-preserve/pr-{197,201,209,211,213,215}本任实核依次2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9、0c7115c0b2ce9f0dee3d14e4461324005e8df0bd、fdbe186fed85b6200d4eb4528e5087af15d168b3、cf9c871c6cfb46436c8e3829fb144452e7d200d1、5cf9d059b299fcd02196bd309c4da9af0658b1a1、95d95cf0e869a637c1871728e0a696d32c483d46，完整归档/旧stack.bundle与旧PM17heads继续保全。旧#222/#223仅保全，禁止恢复/merge/rebase/关闭/改写；head3ecbebe4981c7ca5d815536d05439fc7daedb6b4、base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a，精确证据在.local/supervisor-f19-20260924。两.worktrees/role-probe-{pm,worker}-20260924保持。旧PM00空Worker01a0d371-364a-7322-882b-28aef03b70d2仅未materialize保留，不算活动、不恢复或冒报归档。

产品收口fresh40heads/35openPR，无孤儿；无PR四heads为zcode/docs-mirror及zcode/pm17-c01-f21-draft-repo-get-or-create、f22-draft-repo-save、f23-draft-repo-create-revision，明确保全。全局文档收口后再fresh核，不能用旧计数清理资源。需要后续连续性时先停新增派遣、让原PM自然返回，再按route自动继任。
