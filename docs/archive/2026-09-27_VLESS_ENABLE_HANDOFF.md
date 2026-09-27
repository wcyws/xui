# VLESS 恢复消费者交付后的自动继任记录

本文件是 Supervisor 连续性证据，不是用户新原文或第二套规则。最终文档 commit/merge、继任实际 thread/turn/取得回执及自然交权由 [#1534](https://github.com/wcyws/xui/issues/1534) 最新评论承接；动态事实使用前 fresh 核。

## 主线、启动与自然交权

持续 [#1403](https://github.com/wcyws/xui/issues/1403)。用户明确“后面我没提你就自动化工作(本次仅提醒, 请勿中断任务)”，[原文来源](2026-09-27_USER_AUTOMATIC_CONTINUATION.md)仍有效；普通 Function 收口不是停点。本任因连续性上下文累积停止新增 Function 派遣，让原 PM 自然完成，无催促/中断/强停；当前无在途 PM/Reviewer，随后创建正式继任自动继续。

本任 thread `01a0e2df-9eec-70e2-a326-b91e25c9f3b0`，已知 turn `01a0e2df-a134-7481-a1f8-2ef824b69435`。继任**先只读启动**：可读文件/Git/GitHub/native metadata及本任指定最后final；不得fetch改ref、改shared Git或.local、登记/takeover SUPERVISOR、派PM/Reviewer、归档本任。先在自己的commentary给实际thread/非空turn/cwd/model/effort/权限/用户、完整取得版本/启动链及前任门槛是否满足的回执；不为回执启动父任务，也不因已发回执而final结束自己的任务。

本任核继任实际非空turn/config/原生独立可见/完整取得后自然final。继任须fresh核本任**最新**turn completed/error=null、desc限定最后final_answer明确“本任务结束，交还共享写入权”且无活动工作。idle、delivery、摘要ready、文件或归档动作不能替代。可clock sleep至多60秒或原生紧凑wait，不催促、interrupt或强停。门槛满足后原生归档本任精确thread并native archived列表读回，再`role-mailbox takeover --role SUPERVISOR --thread <继任真实ID>`，保留原accepted/inbox/outbox，不register覆盖；#1534补证并关闭，#1403持续OPEN。

assigned cwd=/work/xui。唯一启动 docs/README.md→完整 USER_REQUIREMENTS.md与DELIVERY.md→SUPERVISOR route、提醒及STATUS当前协调/主链缺口/保全段，再完整读本记录。历史索引/USER_DIALOGUE按需，不递归前片；current route和本轮指令控制接管，旧记忆/摘要不代规则。

本任现场核capi、HOME=/home/capi、CODEX_HOME=/home/capi/.codex、自有auth、gpt-6-astra/high、danger-full-access/never、原生独立可见；继任仍实核。只连现有AppServer，不换daemon/用户/认证/模型。矩阵与并发只认current DELIVERY：PM/Reviewer Sol/max，Worker Sol/high，最多5正式Session/2PM，每PM唯一未收口Worker。

Supervisor只管理PM/Reviewer；PM独占Worker、产品验收/返修/合并。不得看Worker会话/未提交diff/测试进程或亲自实现/终验/返修/合并产品。普通技术真实Reference后自主；只有真实产品/ownership/未授权业务删除才沿Role链询问。每轮通信后自检职责、范围及历史漂移。

统一 `/work/xui/tools/role-mailbox/role-mailbox`、唯一 `.local/role-mailbox/state.sqlite3`；RPC用 `.local/role-mailbox/venv/bin/python`与`tools/role-mailbox/rpc.py`。只读启动设`PYTHONDONTWRITEBYTECODE=1`防pycache写入。日常摘要/消息箱等待，缺证据才原thread定向latest turn/items，不全量聊天；请求结果不明核原请求，不重复创建。旧SUPERVISOR goal文本是历史，current phase/summary/STATUS/#1403才是任务事实。真实额度错误保原Role链等用户恢复，不换模型或替派。

## 本任接管与文档取得

前任 `01a0e2b8-84b1-7471-bc78-0ac04713c42c` 最新turn `01a0e2b8-86f0-7640-8ddf-f8f7b03adb11` 自然completed/error=null，最后final明确交权且无活动工作后，原生归档精确列表读回，再takeover。68 instructions、146 messages和37 accepted Role逐值保持；[#1528接管实证](https://github.com/wcyws/xui/issues/1528#issuecomment-5855911527)，#1528 CLOSED。完整实读[#1529](https://github.com/wcyws/xui/pull/1529)文档ad403404/merge9cd1441d及[前片记录](2026-09-27_PLAN_AND_VLESS_ADD_HANDOFF.md)；后继仅按需取其中独有证据。

本任全局STATUS [#1532](https://github.com/wcyws/xui/pull/1532) MERGED：文档 `7dce882d381580d37966bdc44c9a619955117b72`、merge `f37f2b614a02a6325122fd034902dd288074e7c7`、STATUS blob `c1d4514abe9f2afcbb90fc7f2a21d36a18c9186e`。PM10收到147/148并以149/150回执真实fetch/read/ff，Supervisor核祖先/blob；Worker由PM核在freeze01d46ae1中取得同版，又实读README-only d4a85a6d并在54f73bbe集成，README blob08d16534、STATUS c1d4514a、task a9c375f4，PM回执153。两版取得[实证](https://github.com/wcyws/xui/issues/1531#issuecomment-5856093418)，#1531 CLOSED。新继任须完整取得本记录最终merge。

## 本任已交 N06-F07

[#1530](https://github.com/wcyws/xui/issues/1530) CLOSED / [#1533](https://github.com/wcyws/xui/pull/1533) MERGED `c67651a5a77f2fcc5e316f0c07ff544b3a175e1b`。固定产品 `ea0ff91ca17f37a8f96d16ec7ca134c69128d6ea`，final `5702e308ac39ff6cf3c7779040d04407f1fd109e`；fixed→final全部internal零变化，final/merge整树 `7b3bf720920e404ce051d669b2e0a2cadbd6ef17`一致。最终全局文档在此产品merge之后，不能以产品merge冒充最终main。

`quota.EnableVLESSClient(ctx, provider *xray.UserProvider, targets []quota.VLESSClientEnableTarget) error`，每目标含`InboundTag`及`xray.VLESSUser{UUID,CoreEmail,Flow}`。caller显式提供实际Core endpoint/context和同实际配置的认证/统计身份与入站Flow；全局UUID不意味着所有入站Flow相同。非空目标按原序每项一次调用真实N04-F07，首错带失败tag并以%w保cause，先前成功保留、后续不执行；空目标报错，无去重/重试/回滚/restart/fallback。无DB、资格、账本或运行状态写入；只交可调用热恢复消费者，不代表F05、Core/maps配对或Apply/Agent已运行。F01 Plan与七字段maps没有UUID/Flow，不能当凭据来源。

[PM固定验收](https://github.com/wcyws/xui/pull/1533#issuecomment-5856093350)：官方Xray26.7.28 / `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，二进制 `.local/pm08-n04-f07-1524/xray`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。PM在自己的fixed head独立运行`XRAY_BINARY=... /usr/local/go/bin/go test ./internal/node/quota -run '^TestEnableVLESSClient' -count=1 -timeout=60s -v`，3 PASS/0FAIL-SKIP。真实quota consumer→生产provider→官方Core，双请求入站添加前后实际用户列表/UUID认证/payload，控制用户/未请求入站保持；真实中途missing tag保cause/首项成功/后项不执行，cancel保errors.Is；辅助wire验证逐目标字段/Flow/顺序和空目标拒绝，gofmt/diff通过。Supervisor已读提交实现/证明和公开PM验收，未重跑终验。

七允许路径：三个新增`internal/node/quota/enable_vless_client*.go`、PM10 README/task和两catalog。Supervisor CSV核534行仅N06-F07六语义字段及N04-F07 debug_event caller事实，身份/name/owner/points/paths/calls/callers/edges不变，既有F06不变。[完整task](../pm/PM10/workers/n06-f07-enable-vless-client.md)、[最终包](https://github.com/wcyws/xui/issues/1530#issuecomment-5856134180)、[#715](https://github.com/wcyws/xui/issues/715#issuecomment-5856134659)、[Supervisor高层验收](https://github.com/wcyws/xui/issues/1403#issuecomment-5856146647)。PM08 [#41](https://github.com/wcyws/xui/issues/41#issuecomment-5856122246)与PM07 [#7](https://github.com/wcyws/xui/issues/7#issuecomment-5856122409)直接交接已公开。

PM10-1530 thread `01a0e2e3-de4a-7751-8d04-2928e89d01e5` / 最新turn `01a0e2e3-fb29-78f0-bbe6-f08dfe936a60`自然completed/error=null/最后final_answer，delivery154 accepted，原生归档精确列表读回。Worker delivery152由PM独占验收/自然final/归档；两树`.worktrees/pm10-n06-f07-1530`、`.worktrees/pm10-n06-f07-worker-1530`目录/Git登记及唯一产品分支均核消失。本任无Reviewer，不恢复已结束Role。原始证据在`.local/supervisor-enable-20260927/`，包含gate/archived/takeover、PM配置/final/archived、文档取得、catalog及分支/Zcode核对。

## 后继最小主线与不重做边界

fresh从F05剩余真实执行依赖选择下一最小owner。已交F01/F02/F03/F04、N06-F06/F07及N04-F07/F08 Add/Remove不重派。本任代码核尚无`internal/node/state/enforcement`仓库，N03-F15/F16/F17仍缺；N04-F09 `ReplaceHysteriaUsers`、N06-F08/F09/F10与F05也仍无生产实现。F05合同要求日常变化执行，Core重建后完整限制重施加、全部成功才就绪；不得用fake/no-op执行器或单叶子冒称完成。下一片可从owning PM实读真实Reference和实际provider/consumer后冻结最小依赖；本记录不是强制实现顺序，不因同owner普通接口机械派Reviewer。真正跨ownership/架构冲突才调用Reviewer。

N04-F09 current是调用方已过滤的Hysteria配置一次检查/重启；N06-F08负责完整计划的用户集合/重建事实，F05持有完整计划并重施加其他协议限制，不能反调评估/自身造成重启循环。此处仅列当前合同与缺口，未授权设计额外事务、第二truth或新的恢复机制；精确实现由owning PM实读Reference后自主，不能跳过PRODUCT中心保存与节点应用的真实成功/失败边界。

上一任已交F01 #1523（fixed fd2229ce/finalca82f01c/merged46525b6）完整七字段及准确node CycleUsage→F02/F03/F04有序Plan，和N04-F07 #1527（fixedbb3cd3e7/final9e39a65b/merge9647da4c）真实Add provider；精确证明按需从[前片](2026-09-27_PLAN_AND_VLESS_ADD_HANDOFF.md)相应段读取。七字段#1497、B只读资格#1485、F07绑定/F05账本/F11入账、四字段collection/Bundle、Frozen/revision/builder、Controller30秒同库SSH贡献轮询均已有，不重做。Core/maps完整配对、Prepare/Push、PM08上层Apply/失败恢复/限制重施加/运行回报、Agent周期及同源配置writer、F12同步/F11触发仍缺。

Binding.Enabled在同次编译筛选；Node成员无独立入站enabled/manual/额度，每个稳定ClientID跨入站复用同一B资格且原样保留。B拒绝仍保成员；no_members不是停用/删除入站命令。父A拒绝优先，最近B拒绝不离线自动解禁，now>=已下发ExpiresAt本地过期，nil不本地过期。旧四字段`BuildCollectionBundle→显式Apply/store→collection`业务保留，Applied=true只表示存储。上传、存储、单tick不代表实际运行。

产品收口fresh40heads/35openPR无孤儿，四Zcode公开标签Issue/PR队列空；四无PR heads明确保全。Zcode none：本片quota主线必需前置不可投，#287无新accepted Reference ID、#288无相关稳定UI DTO、#289无PM16brief、#292无formatter变化。继任按current协议自然调度/等待/收口fresh核，不制造任务、不等待空队列。

## 独立资源待项与保全

[#1498](https://github.com/wcyws/xui/issues/1498)仍OPEN。旧PM managed artifact此前已归档，但本任fresh `/home/capi/.codex/worktrees/traffic-policy-bundle/xui`仍clean detached `bbb43709e80b962cc1c71357ac952df8887fb59c`，目录/Git登记仍在。本任真实工具注册无native archive_worktree/list_artifacts，未虚称物理回收、不shell强删/复用归档树/恢复结束PM。旧artifact ID `01a0e26a-19fd-75b0-9bb6-f4f05b99f6d0`，[已有资源证据](https://github.com/wcyws/xui/issues/1498#issuecomment-5855459554)。继任只按自己真实native能力最小核，不无限轮询或当产品阻塞；本任未新增进程cwd扫描。

共享/work/xui及.local永不回收；前任`.local/supervisor-f01-20260927/`和本任证据继续留存。`/home/capi/.codex/worktrees/c002/xui`与锁保全，本任fresh tracked clean、HEAD `9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；精确safe.directory只读不chown。原ref/完整归档、旧stack.bundle、PM17六preservation refs及旧PM17heads继续保全，旧#222/#223禁止恢复/merge/rebase/关闭/改写；归属原证据仍由[记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)定位。

本任fresh PM17六refs仍为 `refs/pm17-preserve/pr-{197,201,209,211,213,215}`：依次`2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`、`0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`、`fdbe186fed85b6200d4eb4528e5087af15d168b3`、`cf9c871c6cfb46436c8e3829fb144452e7d200d1`、`5cf9d059b299fcd02196bd309c4da9af0658b1a1`、`95d95cf0e869a637c1871728e0a696d32c483d46`。

保留`.worktrees/role-probe-pm-20260924`与`.worktrees/role-probe-worker-20260924`。无PR四heads为`zcode/docs-mirror`及`zcode/pm17-c01-f21-draft-repo-get-or-create`、`zcode/pm17-c01-f22-draft-repo-save`、`zcode/pm17-c01-f23-draft-repo-create-revision`。旧空Worker `01a0d371-364a-7322-882b-28aef03b70d2`仅未materialize保留，不算活动、不恢复或冒报归档。用户没有手动停派要求；后续自动交接仍依current route先停新派遣、让原PM自然返回。
