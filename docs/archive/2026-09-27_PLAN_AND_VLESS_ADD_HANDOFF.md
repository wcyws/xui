# 限制计划与 VLESS 热添加后的自动继任记录

本文件是 Supervisor 连续性证据，不是新增用户原话或第二套规则。文档最终 commit/merge、继任实际 thread/turn/取得回执及自然交权只见 [#1528](https://github.com/wcyws/xui/issues/1528) 最新评论；动态事实使用前 fresh 核。

## 主线、启动与交权门槛

持续 [#1403](https://github.com/wcyws/xui/issues/1403)。用户“后面我没提你就自动化工作(本次仅提醒, 请勿中断任务)”授权继续有效，[current 原文来源](2026-09-27_USER_AUTOMATIC_CONTINUATION.md)；普通 Function 收口不是停点。当前两片均已交付，本任因累积连续性上下文停止新增 Function 派遣，让已派 PM 自然返回，无催促/中断/强停；本任无在途 PM/Reviewer，随后自动创建正式继任继续主线。

本任 Supervisor thread `01a0e2b8-84b1-7471-bc78-0ac04713c42c`，已知 turn `01a0e2b8-86f0-7640-8ddf-f8f7b03adb11`。继任**先只读启动**：可读文件/Git/GitHub/native metadata 和本任指定最后 final；不得 fetch 改 ref、改共享 Git/.local、登记/takeover SUPERVISOR、派 PM/Reviewer 或归档本任。先在自己的 commentary 给实际 thread/非空 turn/cwd/model/effort/权限/用户、已读版本与启动链回执；不为回执启动父任务，也不因发了回执便 final 结束自己的任务。

本任核继任真实非空 turn、配置、独立可见和文档取得后自然 final。继任必须 fresh 核本任**最新** turn `completed/error=null`，desc 限定最后 `final_answer` 明确“本任务结束，交还共享写入权”，且无本任活动工作；idle、delivery、摘要 ready、文件或归档均不能替代。可 clock sleep 至多60秒或原生紧凑等待，不催促、interrupt 或强停。满足后原生归档本任精确 thread、读 native archived 列表，再 `role-mailbox takeover --role SUPERVISOR --thread <继任真实ID>`，保留原 accepted/inbox/outbox，不重新 register。补证关闭 #1528，#1403保持OPEN并自动继续。

assigned cwd=/work/xui。唯一启动 docs/README.md → 完整 USER_REQUIREMENTS.md、DELIVERY.md → SUPERVISOR route、提醒及 STATUS 当前协调/主链缺口/保全段；完整读本记录。历史索引/USER_DIALOGUE 按需，不递归前片记录。当前 route 与本轮指令优先于旧记忆/交接摘要。

本任已现场核 capi、HOME=/home/capi、CODEX_HOME=/home/capi/.codex、自有 auth，实际 `gpt-6-astra/high`、`danger-full-access/never`、独立可见；只连接现有 App Server，不更换 daemon/用户/认证/模型。继任仍实核。角色矩阵/并发仅认 current DELIVERY：PM/Reviewer Sol/max，Worker Sol/high，最多5正式Session/2PM，每PM唯一未收口Worker。

Supervisor只管理PM/Reviewer，不看Worker会话、未提交diff或测试进程，不亲自实现/终验/返修/合并产品；PM独占Worker和产品验收/合并。普通技术真实Reference后自主，关键产品/ownership/未授权业务删除才沿Role链请示。每轮通信后自检职责、范围和历史漂移。

统一 `/work/xui/tools/role-mailbox/role-mailbox`，唯一 `.local/role-mailbox/state.sqlite3`；RPC用 `.local/role-mailbox/venv/bin/python` 与 `tools/role-mailbox/rpc.py`。只读启动设 `PYTHONDONTWRITEBYTECODE=1` 防pycache写入，只连接capi已有App Server。日常摘要/消息箱等待，缺证据才原thread定向latest turn/items，不全量聊天；请求结果不明核原请求，不重复创建。旧SUPERVISOR goal文字是历史，current phase/summary/STATUS/#1403才是任务事实。真实额度错误保原Role/branch等待用户恢复，不换模型或替代重派。

## 已交 F01：完整策略评估组合

[#1520](https://github.com/wcyws/xui/issues/1520) CLOSED / [#1523](https://github.com/wcyws/xui/pull/1523) MERGED `d46525b6d15641f4f0710a868c6902653c238326`。固定产品 `fd2229ce6af4031ceb1cf1c7a5de846113892770`、final `ca82f01c222d85956a9663b34fe63184fd03af78`；fixed→final全部internal零变化，final/merge整树 `b10d466616adb0c616b6f3bd9a75c4f846e3fb78`。

`quota.EvaluateAllPolicies(ctx,nodeID,policyReader,counterReader,now) (quota.EnforcementPlan,error)` 一次从同一Node singleton读取完整七字段 `CurrentTrafficPolicy(ctx)`，再准确读取 `CounterRepo.Get({Type:"node",ID:nodeID}).CycleUsage`，成功才组合F02→每入站F03→每成员F04；nodeID由caller取同Node Meta。两读没有新增事务/原子快照。Plan保NodeID/节点决定、每入站InboundID/final XrayTag/Protocol/决定和每成员ClientID/final XrayUserStatIdentity/决定，保持原序。成员与最近资格按原样ClientID匹配，同Client跨入站复用同一资格，不按CoreEmail/数组下标误配；入站tag按InboundID映射。

reader/counter/F02/F04任一失败零Plan且保cause，不用零Decision冒充父拒绝。空成员仍保入站计划，不命令停用/删除入站；B拒绝Client仍保成员。F02/F03/F04的父拒绝优先、最近中心拒绝保持、本地下发到期等号起expired仍不变。F01无Core/DB写入、B离线重算或第二truth；仅可调用组合，不是实际enforced、Core/maps已配对或完整Apply/Agent。

[PM独立固定验收](https://github.com/wcyws/xui/pull/1523#issuecomment-5855695514)：Go1.25 `TestEvaluateAllPolicies` 3顶层PASS、0FAIL/SKIP，gofmt/diff通过。真实production Controller Client/Binding/Draft/A/B ledger→CompileFrozen/BuildTrafficPolicy七字段→Node SQLite持久/关闭重开→真实reader/准确counter→生产F01/F02/F03/F04；证明周期与lifetime/raw分离、双入站稳定身份、最近拒绝/到期/父限制/空成员、真实读错保cause及持久不变。7允许路径，534 Function身份/name/owner/points/paths/calls/callers/edge不变；两catalog仅授权F01六语义字段与F02/F03/F04 caller事实。

[task](../pm/PM10/workers/n06-f01-evaluate-all-policies.md)保存完整签名/Reference/最小证明；[最终包](https://github.com/wcyws/xui/issues/1520#issuecomment-5855727938)、[#715](https://github.com/wcyws/xui/issues/715#issuecomment-5855728560)、[Supervisor高层验收](https://github.com/wcyws/xui/issues/1403#issuecomment-5855739248)。PM08 #41 / PM07 #7直接下游已发布并读回；Supervisor未重跑产品终验。

## 已交 N04-F07：真实 VLESS 热添加 provider

[#1524](https://github.com/wcyws/xui/issues/1524) CLOSED / [#1527](https://github.com/wcyws/xui/pull/1527) MERGED `9647da4c7bc9cd77665f96ead104ab5dd899434c`。固定产品 `bb3cd3e736c650a0a14ae0f04c05b71982472b4c`、final `9e39a65b68f91a278d45977d74131aa33bd42647`；fixed→final全部internal零变化，final/merge整树 `93d05b8f8aeccc741df776166eb41eb27ed97263`。最终全局文档在该产品merge之后，不能把产品merge冒充最终main。

`xray.NewUserProvider(endpoint).AddVLESSUser(ctx,inboundTag,xray.VLESSUser{UUID,CoreEmail,Flow}) error` 由caller显式提供实际配置与运行Core对应的endpoint/tag/认证UUID/统计CoreEmail/Flow。F01 Plan和七字段policy maps只有目标/决定，没有UUID/Flow，不能用它们推导认证材料。当前XUI compiler没有用户level，官方wire User.level为零；其余三字段原样传递，空CoreEmail在RPC前拒绝。官方 `AddUserOperation→User→VLESS Account` 两层TypedMessage，一次 `HandlerService.AlterInbound`；dial/编码/RPC错误带阶段并保cause，无CLI/retry/restart/fallback、资格/账本/运行状态写入。它不是N06-F07/F05或完整恢复/Apply。

[PM独立固定验收](https://github.com/wcyws/xui/pull/1527#issuecomment-5855817621)：官方Xray26.7.28 / `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，本地二进制 `.local/pm08-n04-f07-1524/xray`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。真实双VLESS入站：目标添加前认证/echo失败，生产Go provider添加后仅指定入站真实Core用户存在且payload成功，两控制用户与未请求入站保持；真实unknown tag/cancel/空CoreEmail与官方wire证明，连同原Remove定向7 PASS、0FAIL/SKIP。三个pb由提交proto以protoc33.5/protoc-gen-go1.36.11独立再生逐字节一致，gofmt/diff通过。Supervisor读已提交provider/proto/证明及公开证据，未重跑终验。

14允许路径（9产品+5文档）；既有Remove/Stats/Runtime、PM10 quota、go.mod/migration和其他业务不变。534 Function身份/owner/points/calls/edges不变，两catalog仅N04-F07六语义字段与N06-F07实际凭据来源说明。PM08获本片明确授权修正PM10 README的F01旧缺口措辞并加入直接provider交接，永久owner未变。[task](../pm/PM08/workers/n04-f07-add-vless-user.md)、[最终包](https://github.com/wcyws/xui/issues/1524#issuecomment-5855843892)、[#41](https://github.com/wcyws/xui/issues/41#issuecomment-5855845387)、[PM10 #715直接交接](https://github.com/wcyws/xui/issues/715#issuecomment-5855845381)、[Supervisor高层验收](https://github.com/wcyws/xui/issues/1528#issuecomment-5855855668)。

## 生命周期与实际文档取得

本任接管前任 `01a0e29f-c7b5-71e1-a763-460766128876` 时，核最新turn自然completed/error=null、最后final明确交权且无活动工作后原生归档读回，再takeover；原accepted/messages/instructions逐值保留，#1518 CLOSED，[实证](https://github.com/wcyws/xui/issues/1518#issuecomment-5855621687)。

- PM10-1520 thread `01a0e2bc-acad-7c71-9157-d6118e8e022d` / turn `01a0e2bc-b0cd-7e52-989d-81f197b2d442`：自然completed/error=null/desc最后final，delivery140 accepted，[原生归档精确列表读回](https://github.com/wcyws/xui/issues/1403#issuecomment-5855740698)。Worker delivery139由PM独占验收/自然final/归档；两树 `.worktrees/pm10-n06-f01-1520` 与 `.worktrees/pm10-n06-f01-worker-1520`，目录/Git登记和唯一产品分支均核消失。
- PM08-1524 thread `01a0e2cc-af7f-7bc2-8a98-db0a76003dd4` / turn `01a0e2cc-b396-76c0-bd2f-780943fcdd56`：自然completed/error=null/desc最后final，delivery146 accepted，[原生归档精确列表读回](https://github.com/wcyws/xui/issues/1528#issuecomment-5855857157)。Worker delivery145由PM独占验收/自然final/归档；两树 `.worktrees/pm08-n04-f07-1524`、`.worktrees/pm08-n04-f07-worker-1524` 和唯一产品分支均核消失。

本任无Reviewer，没有在途PM/Worker链，不恢复旧Role；Supervisor未查看Worker会话/未提交diff/测试进程。PM创建与管理Worker的短证据由相应tracking保存。

#1522 STATUS文档 `087c8d1c1bab03402fa1ddea5d25319d9386eb6f` / merge `9ad3a7c8ec990a37a4877540e786d4ec465d2b69` 已由PM10真实fetch/read/ff，回执136/137及祖先/STATUS blob `b5d240238c60a353204c1b845d248959508c4ae8`已核，[取得实证](https://github.com/wcyws/xui/issues/1521#issuecomment-5855645450)。其Worker由PM核含此版freeze `8b7c34e2` 和README-only `b745e3cd`实际取得。

#1526 STATUS文档 `b2b4ce68`/`97b68ba9`，merge `f896c9efe4945c49865462506d4650d8a856b073` 已由PM08真实fetch/read/ff，回执141/142及祖先/STATUS blob `87b8016f61eeffd876c18692faeb6068ff8db0bc`已核，[取得实证](https://github.com/wcyws/xui/issues/1525#issuecomment-5855766936)。其Worker由PM核含此版freeze `fe603419` 和README-only `a43130ac`实际取得（README blob `51ae7d84b2a5e2b8fd12efefba07843b43bfa625`）。新继任须实际取得本记录最终merge。

本任原始证据统一 `.local/supervisor-f01-20260927/`：前任gate/archived/takeover、PM10创建/实际配置/final/archived/产品核对、PM08同类证据、两次doc取得、各批次分支/Zcode、后续继任真实启动记录。共享.local保留。

## 下一最小任务与产品边界

本任现场确认 N06-F07 `EnableVLESSClient` 与F05没有生产实现；新N04-F07已给真实Add provider，旧N04-F08 Remove与PM10 N06-F06真实移除消费者继续存在。继任fresh从PM10 N06-F07真实消费者及F05所需其余真实provider选择下一最小owner，不重做F01、F02/F03/F04或Add/Remove。普通接口由owning PM实际Reference后冻结，不能每片机械派Reviewer；只有真实跨ownership/架构冲突才用。不能把F01 Plan当认证来源，不能用fake/no-op执行器或单一叶子声称完整限制执行；完整F05其余依赖须按现场代码核，不塞所有Apply/Agent进首片。

中心Binding.Enabled在同次CompileFrozen筛选，Node成员只有InboundID/Protocol/ClientIDs，无独立enabled/manual/入站或每绑定额度。父A拒绝先于B；B最近拒绝不得因离线/时间推进自动解禁，已下发ExpiresAt在now>=时本地过期；nil到期不本地过期。no_members不是停用/删除入站命令。原始身份不可trim/case-fold。

已交的七字段F09/Bundle/Node持久接收#1497、中心B只读资格#1485、F07绑定/F05账本/F11入账、四字段collection投影/Bundle、Frozen/revision/builder及Controller30秒同库SSH贡献轮询不重派。旧四字段 `BuildCollectionBundle→显式Apply/store→collection` 业务保留，`Applied=true`只表示存储。F01及新Add都是可调用能力，Core/maps完整配对、Prepare/Push、PM08上层Apply/失败恢复/限制重施加/真实运行回报、Agent其余命令/周期与同源配置writer、F12独立资格同步/F11触发仍缺。上传、存储、单tick不证明已运行；不新增第二truth/policyID/无需求事务。

本轮产品收口fresh40远端heads/35openPR无孤儿；无PR四heads为 `zcode/docs-mirror` 和 `zcode/pm17-c01-f21-draft-repo-get-or-create`、`zcode/pm17-c01-f22-draft-repo-save`、`zcode/pm17-c01-f23-draft-repo-create-revision`，明确保全。四Zcode标签Issue/PR队列空，none：两片都是quota主线前置不可投，#287无新accepted Reference ID、#288无相关稳定UI DTO、#289无PM16brief、#292无formatter变化。全局文档收口后再fresh；后继按current协议自然调度/等待/收口，不制造任务或等待空队列。

## 独立资源待项与保全

[#1498](https://github.com/wcyws/xui/issues/1498)仍OPEN；旧PM managed artifact此前已原生归档，但 `/home/capi/.codex/worktrees/traffic-policy-bundle/xui` 本任fresh仍是clean detached `bbb43709e80b962cc1c71357ac952df8887fb59c` 的目录/Git登记。本任工具注册没有native archive_worktree/list_artifacts，未虚称物理回收，不shell强删/复用归档树/恢复结束PM。前任最小实证仍在[资源评论](https://github.com/wcyws/xui/issues/1498#issuecomment-5855459554)，旧artifact ID `01a0e26a-19fd-75b0-9bb6-f4f05b99f6d0`。继任按自己真实native能力最小核，不无限轮询、不当产品阻塞。本任未重做进程cwd扫描。

共享/work/xui及.local永不回收。`/home/capi/.codex/worktrees/c002/xui`与其锁仍保全，本任fresh tracked clean，HEAD `9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；dubious ownership仅可对精确目录单次safe.directory读取，不chown。PM17六个 `refs/pm17-preserve/pr-{197,201,209,211,213,215}` 本任fresh仍为 `2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`、`0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`、`fdbe186fed85b6200d4eb4528e5087af15d168b3`、`cf9c871c6cfb46436c8e3829fb144452e7d200d1`、`5cf9d059b299fcd02196bd309c4da9af0658b1a1`、`95d95cf0e869a637c1871728e0a696d32c483d46`。完整归档、旧stack.bundle和旧PM17heads继续保全；旧#222/#223禁止恢复/merge/rebase/关闭/改写。

`.worktrees/role-probe-pm-20260924`、`.worktrees/role-probe-worker-20260924`保留。旧PM00空Worker `01a0d371-364a-7322-882b-28aef03b70d2`仅未materialize保留，不算活动、不恢复或冒报归档。前轮的历史产品精确证据只有需要时从[用户资格交接](2026-09-27_CLIENT_POLICY_HANDOFF.md)对应段取得，不递归加载。任何后续自动交接仍先停止新增派遣、让原PM自然返回，再依current route办理；用户没有手动停派要求。
