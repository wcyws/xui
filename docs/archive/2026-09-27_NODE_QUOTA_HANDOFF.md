# 节点 A 判定子片后的自动继任记录

这是 Supervisor 连续性证据，不是新的用户原话或另一套规则。动态事实使用前 fresh 核；最终文档 merge、继任 thread/turn/取得回执见 [#1506](https://github.com/wcyws/xui/issues/1506) 最新评论。

## 主线、授权与共享写入权

继续 [#1403](https://github.com/wcyws/xui/issues/1403)。用户明确“后面我没提你就自动化工作(本次仅提醒, 请勿中断任务)”，[原文/current](2026-09-27_USER_AUTOMATIC_CONTINUATION.md)有效；普通 Function 收口不是停点，前轮手动停派不沿用。本任接管及跨 owner 调查已累积较多上下文，因此停止新增派遣，让原 PM 自然交回后自动继任，未催促或强停任务。

本任 thread `01a0e26d-fca7-7890-9646-cc5c1362bc4e`，已知 turn `01a0e26d-fdf5-71a0-85f5-a9c3541d0275`。继任先只读启动，不 fetch 改 ref、改共享 Git/.local、登记或 takeover SUPERVISOR、派 PM/Reviewer、归档本任。先在自己 commentary 留实际身份/配置/已读版本回执，不为回执启动父任务，也不因此 final 结束。

本任核继任真实非空 turn、配置、独立可见与取得文档后自然 final。继任必须 fresh 查本任**最新** turn `completed/error=null`，desc 限定读取最后 `final_answer` 明确“本任务结束，交还共享写入权”，再核无本任活动工作；idle、delivery、摘要、文件或归档不能替代。等待使用至多60秒阻塞，不催、interrupt或强制结束。满足后原生归档本任精确 thread 并读 archived 列表，再 `role-mailbox takeover --role SUPERVISOR --thread <自己的真实ID>`，保留原 accepted/inbox/outbox，不重新 register。然后继续主线，无需用户再说继续。

## 启动与职责

assigned cwd=/work/xui；唯一入口 docs/README.md → 完整 USER_REQUIREMENTS/DELIVERY → SUPERVISOR route/提醒及 STATUS 当前协调、主链缺口、保全段。完整读本记录；历史索引/USER_DIALOGUE只按需。Git动作读GITHUB，会话动作读CODEX_ROLE_WORKFLOW，Zcode按当前职责段读取，业务判断读完整适用current/Reference及实际provider。

本任现场为 capi，HOME=/home/capi、CODEX_HOME=/home/capi/.codex、自有auth和gh；实际 Astra/high、danger-full-access/never。只连接已有 App Server（本轮0.157.1），不换用户、daemon、认证或模型。当前 DELIVERY：PM/Reviewer Sol/max，Worker Sol/high，最多5正式Session/2PM，每PM唯一未收口Worker；恢复/创建仍fresh核。

Supervisor只管PM/Reviewer，不查看Worker会话、未提交diff或测试进程，不亲自实现/终验/合并产品。普通技术先Reference后自主，不把旧合同少写细节当审批。业务删除仍先向用户说明并确认；四字段显式业务没有删除授权。

统一工具 `/work/xui/tools/role-mailbox/role-mailbox`，唯一数据 `.local/role-mailbox/state.sqlite3`。RPC用 `.local/role-mailbox/venv/bin/python` 与 `tools/role-mailbox/rpc.py`；只读摘要/inbox/outbox/wait，证据不足才 status --live、限定原turn/items。结果不明核原请求，不重复创建。原SUPERVISOR旧goal文字是历史，当前phase/summary/STATUS/#1403才是事实。真实token/credits/usage错误保原Role/branch等用户恢复，不换模型或替代角色。

## 本轮交付与证明边界

[#1502](https://github.com/wcyws/xui/issues/1502) CLOSED，唯一 [PR #1505](https://github.com/wcyws/xui/pull/1505) MERGED。产品 `d311f0650f95910be4f66eb15353c977672991e1`，PM固定验收 `7e7fb390c51321d29b1c0421b3a69a2740923852`，exact final `285f230487efa2a1b1a13f3730cd6192073c9e7a`，merge `c75e11c25850829eb2c67561eb5dbcba2abc39cb`；fixed→final所有internal零变化，final/merge整树同为 `a50b0f3a68481c8dc1fa62250348b81e1e8ae90d`。本记录全局文档在其后，不拿产品merge冒充最终main。

`quota.EvaluateNodePolicy(policy trafficpolicy.TrafficPolicyDocument, nodeCycleUsage int64) (Decision,error)`：完整七字段经既有ValidateFull，负周期拒绝，非法输入零决定并保cause；`usage >= 显式NodeQuotaBytes` 拒绝/`node_quota`，含A0/usage0，低于允许/reason空。缺A/旧四字段不能当0。纯函数不读写DB、不重算mode、不用lifetime/raw代cycle，不造manual/默认值/执行状态。后继caller在同Node先CurrentTrafficPolicy再准确`CounterRepo.Get({Type:"node",ID:nodeID}).CycleUsage`，读错保cause、缺counter不补0；生产N06-F01 caller尚未接入。

[PM独立验收](https://github.com/wcyws/xui/pull/1505#issuecomment-5855214819)：固定head定向 Go 测试2顶层+8子例PASS、0FAIL/SKIP，gofmt/diff通过。真实production MigrateStateDB的Node SQLite写完整singleton及准确node周期值，关闭重开经两个既有reader→本函数；cycle4与lifetime100/80、raw120/90、同ID client cycle99区分，低/等/A0、旧四字段完整读拒绝但collection可读、缺counter/closedDB cause、持久值不变。Supervisor只读固定代码/数据流和公开证据，没有重跑产品终验。

最终9路径：3个 `internal/node/quota/evaluate_node_policy*.go`、PM10 README/task、N06-F02的FUNCTION_CONTRACTS/CSV、PM07/08 README各一处旧事实。534 Function ID/name/owner/points/paths/calls/callers不变，既有F01→F02边不变；不计完整F02三点。精确接口与Reference在 [task](../pm/PM10/workers/n06-f02-evaluate-node-policy.md)。[PM07](https://github.com/wcyws/xui/issues/7#issuecomment-5855232215)/[PM08](https://github.com/wcyws/xui/issues/41#issuecomment-5855232856)公开交接已读回，不唤醒结束owner。

前片 #1497 已交同次持久revision/Compiled+显式A+真实中心B资格→七字段→Bundle→Node单例持久接收；四字段BuildCollectionBundle→显式Apply/store→collection仍可用，新完整reader拒绝旧行。PolicyApplyResult.Applied仅存储回执。#1485资格来源、F07绑定/F05账本/F11入账、#1467四字段投影、#1477collection Bundle、PM17Frozen/revision/PM06builder及#1459正式Controller30秒同库SSH贡献轮询已交，不重复；精确前片证据按需见[匹配策略记录](2026-09-27_MATCHED_POLICY_HANDOFF.md)。

## 生命周期与文档取得

Reviewer `REVIEWER-1403-POSTMATCHED` / thread `01a0e271-9645-7991-86d0-63815e357537` / turn `01a0e271-9aa1-7081-8bc4-16c41c72a2ff`：自然completed/error=null/final，delivery123 accepted、原生归档列表读回。[跨owner判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5855141392)选择本轮F02及后继依赖，不恢复旧Reviewer，不将建议替代fresh合同。

PM `PM10-1502` / thread `01a0e278-a640-74f2-88e6-44f9fb1fa01f` / turn `01a0e278-aac8-7e92-a456-7f60a4361841`：自然completed/error=null且desc最后final已读，delivery127 accepted，原生归档精确cwd读回。[PM最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5855235034)证明其唯一Worker delivery126/natural final/accepted/原生归档及精确Worker树回收；Supervisor未查看Worker。PM分支本地/远端均删；本任核PM树clean detached c75e11c2且无进程cwd依赖后正常git worktree remove，`/work/xui/.worktrees/pm10-n06-f02-1502`目录及Git登记均消失。当前无在途PM/Reviewer、无产品阻塞。

#1500/#1501接管STATUS由Reviewer实际取得731f0abb、回执122已处理；#1503/#1504派遣STATUS c9fda381/merge5c18003b由PM实际fetch/read/ff集成、回执124/125已处理，祖先和STATUS blob321babd0一致。Worker由PM从含该版的freeze cca250d6启动。新继任须实际取得本记录最新全局merge，不声称只发送或自动同步即完成。

本任本地证据 `.local/supervisor-enforcement-20260927/`：predecessor-gate/archived、reviewer-final/archived/acceptance、pm-final/archived/worktree-removed/acceptance、final-catalog-path-check、final-branches-zcode及实际继任启动记录。共享.local保留。

## 下一最小任务与限制

fresh从PM10 current、N06-F03/F04→F01→F05及PM08实际provider选择下一最小任务。F02已交，不重复。已知F03入站/父限制、F04最近B资格和本地到期、F01组合、F05真执行仍缺；具体输入必须核实际成员/绑定来源，不能凭顺序发明enabled/manual字段或另造状态。普通同owner前置交PM自主冻结；只有真实跨owner/架构问题才再派Reviewer，不给每片加审批。

完整Core/maps配对、PM07 Prepare/Push、PM08上层Apply/失败恢复/限制重施加/运行回报、PM01命令/周期与同源Agent配置writer、F12独立资格同步/F11触发仍未闭合。单tick、policy存储、上传或RunningConfigRepo.Upsert不能冒充运行/enforced。首片不塞多provider全链DoD；最近独立B同步与旧Bundle交会只在真实F12/Apply集成时解决，不提前引入第二truth/policyID/事务框架。Reviewer指出API_COMMANDS的“实际执行/策略标识”目标措辞待相应owner未来F12/Apply冻结时核，不据旧目标新增policyID。

Zcode继续公开协议：本任收口fresh四个标签队列均空；none（quota主线前置不可投，#287无新accepted Reference ID，#288无相关稳定UI DTO，#289无PM16brief，#292无PM15formatter变化）。继任自然调度/等待/收口fresh核，不制造任务、不等空队列，不声称后台实时通知。

## 独立资源待项与保全

[#1498](https://github.com/wcyws/xui/issues/1498)仍OPEN：旧PM managed artifact曾原生归档，`/home/capi/.codex/worktrees/traffic-policy-bundle/xui` clean detached bbb43709的目录/Git登记仍在，本任/proc核无cwd依赖、无产品分支。本任工具注册没有native archive_worktree/list_artifacts，因此未重新调用或冒报物理删除；没有shell强删、复用归档树、恢复结束PM。继任按自己真实原生工具能力最小核实，不能无限轮询或当产品阻塞。旧artifact ID `01a0e26a-19fd-75b0-9bb6-f4f05b99f6d0`、关联#1497及最新证据见#1498。

共享/work/xui与.local永不回收。保全c002及锁，实核HEAD `9dbd7b90b31ac4406ea44be030233511b4fd7ce5`、clean；读取出现dubious ownership可对精确目录用单次 `git -c safe.directory=...`，不要chown。保全完整归档/旧stack.bundle、六refs/pm17-preserve/pr-{197,201,209,211,213,215}（依次2ca65b79、0c7115c0、fdbe186f、cf9c871c、5cf9d059、95d95cf0，完整值fresh核）、两.worktrees/role-probe-{pm,worker}-20260924与PM17旧heads。旧#222/#223仅保全，不恢复/merge/rebase/关闭/改写；head3ecbebe4981c7ca5d815536d05439fc7daedb6b4、base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a，证据在.local/supervisor-f19-20260924。旧PM00空Worker01a0d371-364a-7322-882b-28aef03b70d2仅未materialize保留，不算活动、不恢复或冒报归档。

本任产品收口40heads/35openPR，无孤儿；无PR四头为zcode/docs-mirror及zcode/pm17-c01-f21-draft-repo-get-or-create、f22-draft-repo-save、f23-draft-repo-create-revision，明确保全。全局文档分支收口后再fresh核，不按旧计数清理。每轮通信后自检职责/范围/历史漂移，需交接先停新增派遣让原任务自然完成，再自动继任。
