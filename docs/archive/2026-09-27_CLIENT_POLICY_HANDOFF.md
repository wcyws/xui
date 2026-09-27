# 用户资格判定子片后的自动继任记录

本文件保存 Supervisor 连续性证据，不是新用户原话或另一套规则。最终文档 commit/merge、继任实际 thread/turn/取得回执及自然交权见 [#1518](https://github.com/wcyws/xui/issues/1518) 最新评论。动态事实使用前 fresh 核。

## 主线与交权门槛

持续 [#1403](https://github.com/wcyws/xui/issues/1403)。用户明确“后面我没提你就自动化工作(本次仅提醒, 请勿中断任务)”，[原文/current](2026-09-27_USER_AUTOMATIC_CONTINUATION.md)继续有效；普通 Function 收口不是停点，不继承前轮手动停派。本任因启动/跨来源核验上下文累积冻结新增派遣，已让唯一 PM 自然交回，没有催促、中断或强停。

本任 Supervisor thread `01a0e29f-c7b5-71e1-a763-460766128876`，已知 turn `01a0e29f-ec4a-7393-ba72-2ed348898806`。继任先只读启动：可读文件/Git/GitHub/native metadata及指定最后final；不得 fetch 改ref、改共享Git/.local、登记/takeover SUPERVISOR、派PM/Reviewer或归档本任。先在自己 commentary 给实际 thread/turn/cwd/model/effort/权限/用户、已读版本与启动链回执；不为回执启动父任务，不仅因发回执就final。

本任核继任实际非空turn、配置、独立可见和文档取得后自然final。继任必须fresh核本任**最新**turn `completed/error=null`，desc限定最后 `final_answer` 明确“本任务结束，交还共享写入权”，并核无本任活动工作。idle、delivery、摘要ready、文件或归档均不能替代；可至多60秒等待，不催/interrupt/强停。门槛满足后原生归档本任精确thread、读archived列表，再 `role-mailbox takeover --role SUPERVISOR --thread <自己的真实ID>`，保留原accepted/inbox/outbox，不register覆盖。随后在#1518补证关闭本轮生命周期Issue，#1403保持OPEN并继续主线。

## 启动、环境与职责

assigned cwd=/work/xui；唯一 docs/README.md → 完整 docs/user/USER_REQUIREMENTS.md、docs/core/DELIVERY.md → docs/routes/SUPERVISOR.md、提醒及STATUS当前协调/主链缺口/保全段；完整读本记录。历史索引/USER_DIALOGUE只按需，前片记录只在缺精确证据时定向读取，不递归历史。

本任现场为capi，HOME=/home/capi、CODEX_HOME=/home/capi/.codex、自有auth，实际gpt-6-astra/high、danger-full-access/never；只连接既有App Server 0.157.1，不换用户、daemon、认证或模型。继任仍实核。模型/并发只认current DELIVERY：PM/Reviewer Sol/max，Worker Sol/high，最多5正式Session/2PM、每PM唯一未收口Worker。

Supervisor只管理PM/Reviewer，不看Worker会话/未提交diff/测试进程，不亲自实现、终验、返修或合并产品；PM独占Worker及产品验收合并。普通技术实际Reference后自主，关键产品/ownership/未授权业务删除才沿Role链询问；旧四字段业务无删除授权。每轮通信后自检职责、范围和历史漂移。

统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一 `.local/role-mailbox/state.sqlite3`；Python RPC用 `.local/role-mailbox/venv/bin/python`、`tools/role-mailbox/rpc.py`，只连接capi已有App Server，只读启动用 `PYTHONDONTWRITEBYTECODE=1` 避免pycache写入。日常摘要/消息箱等待，缺证据才原thread定向latest turn/items；结果不明核原请求，不重复创建。旧SUPERVISOR goal文字是历史，current phase/summary/STATUS/#1403才是事实。真实额度错误保原Role/branch等用户恢复，不换模型/替代重派。

## 本轮产品与证明边界

[#1514](https://github.com/wcyws/xui/issues/1514) CLOSED、唯一 [PR #1517](https://github.com/wcyws/xui/pull/1517) MERGED。PM固定产品 `871fe74de6ebd5d4630d38f973ff38fda46ca5ae`，final `f39d68220dd46cce4f3ed55da6401a41eb98d36b`，merge `b638c812fb3a314db94b1da7072c2a5f03bae7a0`；fixed→final全部internal零变化，final/merge整树同为 `a04dcbf0ddc0edd71d41d118fe96ddb5fceda040`。本全局文档在产品merge之后，不将产品merge冒充最终main。

`quota.EvaluateClientPolicy(binding trafficpolicy.InboundMembership, received trafficpolicy.ClientEligibility, parent quota.Decision, now time.Time) (quota.Decision,error)` 已交。binding/received来自同一次成功完整七字段读取；按原样稳定ClientID确认资格属于该入站成员，错配（含空成员）为零Decision/error，不trim/case-fold。合法配对后父拒绝优先 `parent_disabled`；最近 `!Eligible` 保原 `disabled/expired/quota_exhausted`；否则在已下发 `ExpiresAt` 的 `now>=` 时本地 `expired`；其余允许/原因空。nil到期不本地过期。不离线重算完整B，也不自动解禁已下发拒绝。

parent是同次完整策略及准确node `CycleUsage` 成功执行F02→F03的决定。未来F01须在完整reader、准确counter及F02任一失败时保完整cause，不能用零Decision假冒拒绝；F04无reader/DB/Core动作，不修改输入/持久状态。生产F01未接入，仅可调用子片，不计完整F04三点/实际enforced/Apply/Agent。

真实成员来源仍是中心PM04 Client/Node `Binding.Enabled` 在同次Draft编译筛选；Node成员只有InboundID/Protocol/ClientIDs，无独立enabled/manual/入站额度。B拒绝Client仍保成员，同一Client跨入站使用同一已下发资格，按ClientID取值而非CoreEmail/数组位置；no_members不命令停用或删除入站对象。

[PM固定验收](https://github.com/wcyws/xui/pull/1517#issuecomment-5855520405)：Go1.25.0定向 `go test ./internal/node/quota -run '^TestEvaluateClientPolicy' -count=1 -v`，2顶层+12子例PASS、0FAIL/SKIP；gofmt/diff通过。真实production Controller SQLite Client/Binding/Draft→CompileFrozen→真实A/B政策与GetClientPolicy/GetClientLedger→GetClientEligibility→BuildTrafficPolicy完整七字段→Node singleton/counter关闭重开→准确node CycleUsage→F02/F03/F04。证明允许、最近拒绝在时间推进后保持、到期等号/纳秒边界、父限制优先、错配、输入与持久不变、真实reader/counter/F02错误保cause。Supervisor只读固定代码/测试/公开证据，未重跑终验。

七允许路径：3个evaluate_client_policy*.go、PM10 README/task、两catalog仅N06-F04六适用字段。534 Function ID/name/owner/points/paths/calls/callers与edge不变，无其他业务代码修改/删除。完整Reference、接口和后继边界在 [task](../pm/PM10/workers/n06-f04-evaluate-client-policy.md)。[PM08 #41](https://github.com/wcyws/xui/issues/41#issuecomment-5855544158)/[PM07 #7](https://github.com/wcyws/xui/issues/7#issuecomment-5855544824)下游通知已读回，旧owner未唤醒。

## 生命周期与文档取得

本任前任 `01a0e288-446d-7120-9bc2-9545c365b036` 已核最新turn自然completed/error=null、最后final明确交权后原生归档读回/takeover，#1512 CLOSED，[实证](https://github.com/wcyws/xui/issues/1512#issuecomment-5855442381)。本轮没有派Reviewer，不恢复已结束旧Role。

本轮PM `PM10-1514` / thread `01a0e2a3-4bbd-7a90-9a22-47392aa402e5` / turn `01a0e2a3-4fc9-7ff3-a884-c135d7d66b23`，实核Sol/max/full/never、自然completed/error=null/desc最后final，delivery135 accepted，原生归档精确cwd列表读回。[最终包](https://github.com/wcyws/xui/issues/1514#issuecomment-5855566614)、[#715](https://github.com/wcyws/xui/issues/715#issuecomment-5855566831)、[本任验收/归档](https://github.com/wcyws/xui/issues/1518#issuecomment-5855579388)。Worker delivery134由PM独占验收、自然final/原生归档；两个任务树 `.worktrees/pm10-n06-f04-1514`、`.worktrees/pm10-n06-f04-worker-1514` 已由PM正常回收，本任fresh核目录/Git登记消失，本地/远端唯一产品分支删除。Supervisor未查看Worker。当前无在途PM/Reviewer，无产品blocker。

全局协调#1515 CLOSED/#1516 MERGED：STATUS文档 `d2777d692c6a72c359cc97ba1fa7ca13eb58391a`、merge `1cc9c6417ce7966747d4b74c1eeef8e2343ecd5a` 已由PM实际fetch/read/ff集成，handled132已处理，祖先和STATUS blob `d9829d903c9e7c1b92655a4b2cf2339312530ec9`一致。[取得实证](https://github.com/wcyws/xui/issues/1515#issuecomment-5855460899)。Worker从含该版的freeze `6e315270cc42446cb72dea337984c550de615b0e`启动，后续README-only ae9c55d8由PM核Worker实际read/ff/回执133。新继任须实际取得本记录最新全局merge，不以发送代取得。

本任原始证据在 `.local/supervisor-client-policy-20260927/`：predecessor-gate/archived、pm-created/actual/final/archived/product-check、acceptance、dispatch/closeout-branches-zcode及后续继任实际启动记录。共享.local保留。

## 既有能力与下一最小任务

F02#1505完整七字段+准确node CycleUsage→节点A纯判定、F03#1511编译成员/父限制、F04#1517最近B/本地到期均已交，不重派。#1497同次持久revision.Compiled+显式A+真实中心B资格→七字段策略/Bundle/Node单例持久接收；#1485中心B只读资格、F07绑定/F05账本/F11入账、四字段投影/collection Bundle、PM17Frozen/revision/PM06builder及#1459正式Controller30秒同库SSH贡献轮询已交。旧四字段BuildCollectionBundle→显式Apply/store→collection业务保留，PolicyApplyResult.Applied仅存储回执。

后继fresh从PM10 N06-F01组合→F05真执行及PM08真实provider选下一最小owner。本任定向核main没有EvaluateAllPolicies/ApplyEnforcementPlan生产实现；PM08已有VLESS热移除provider及PM10 F06消费者，但上层Apply/限制重施加仍缺。F01应消费同一次完整策略/准确counter/F02/F03/F04并保错误cause；具体EnforcementPlan与直接consumer边界由owning PM真实Reference后冻结，不因普通细节未写就机械请示或每片派Reviewer。若新鲜证据发现真正跨owner/架构冲突才用Reviewer；不要用占位执行器或假provider凑组合。

Core/maps完整配对、Prepare/Push、PM08上层Apply/失败恢复/限制重施加/实际运行回报、PM01命令/周期与同源Agent配置writer、F12独立资格同步/F11触发仍缺。不能把上传、单tick或RunningConfigRepo.Upsert当配对/运行成功，不把所有执行/Agent塞首片。API_COMMANDS“实际执行/策略标识”的旧目标措辞在将来F12/Apply冻结时由owner核，不据此新增policyID/无需求事务。前片精确证据仅在需要时取[入站](2026-09-27_INBOUND_POLICY_HANDOFF.md)、[节点A](2026-09-27_NODE_QUOTA_HANDOFF.md)或[七字段](2026-09-27_MATCHED_POLICY_HANDOFF.md)对应段，不递归历史。

产品收口fresh四Zcode标签Issue/PR队列空，40heads/35openPR无孤儿；四个无PR heads为zcode/docs-mirror及zcode/pm17-c01-f21-draft-repo-get-or-create、f22-draft-repo-save、f23-draft-repo-create-revision，明确保全。Zcode none：quota主线前置不可投，#287无新accepted Reference ID、#288无相关稳定UI DTO、#289无PM16brief、#292无formatter变化。全局文档收口后再fresh核；后继按current协议自然调度/等待/收口，不制造任务、不等待空队列、不声称后台通知。

## 独立资源待项与保全

[#1498](https://github.com/wcyws/xui/issues/1498)仍OPEN；旧PM managed artifact此前原生归档，但 `/home/capi/.codex/worktrees/traffic-policy-bundle/xui` clean detached `bbb43709e80b962cc1c71357ac952df8887fb59c` 的目录/Git登记仍在。本任fresh查/proc无精确cwd依赖，实际工具注册没有native archive_worktree/list_artifacts；未虚称物理已删，未shell强删/复用归档树/恢复结束PM。[本任最小核验](https://github.com/wcyws/xui/issues/1498#issuecomment-5855459554)。旧artifact ID `01a0e26a-19fd-75b0-9bb6-f4f05b99f6d0`。继任按自己真实native能力最小核，不无限轮询、不当产品阻塞。

共享/work/xui及.local永不回收。c002及锁本任已核tracked clean并保全，HEAD `9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；dubious ownership仅对精确目录用单次safe.directory，不chown。PM17六refs/pm17-preserve/pr-{197,201,209,211,213,215}本任实核依次2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9、0c7115c0b2ce9f0dee3d14e4461324005e8df0bd、fdbe186fed85b6200d4eb4528e5087af15d168b3、cf9c871c6cfb46436c8e3829fb144452e7d200d1、5cf9d059b299fcd02196bd309c4da9af0658b1a1、95d95cf0e869a637c1871728e0a696d32c483d46；完整归档/旧stack.bundle与旧PM17heads继续保全。旧#222/#223仅保全，禁止恢复/merge/rebase/关闭/改写；前任精确证据在.local/supervisor-f19-20260924（head3ecbebe4981c7ca5d815536d05439fc7daedb6b4、base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a），使用前fresh核。

两.worktrees/role-probe-{pm,worker}-20260924保持。旧PM00空Worker01a0d371-364a-7322-882b-28aef03b70d2仅未materialize保留，不算活动、不恢复或冒报归档。任何后续连续性先停新增派遣、让原PM自然返回，再按route自动继任；用户没有手动停派要求。
