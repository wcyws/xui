# 2026-09-24 节点定时拉取主线接管原文

本页逐字保存本轮入口及恢复补充；动态事实见 [STATUS](../core/STATUS.md)，执行只认 [current入口](../README.md)。协调 [#1446](https://github.com/wcyws/xui/issues/1446)，产品子片 [#1447](https://github.com/wcyws/xui/issues/1447)。

## 原文 1

你是XUI正式继任Supervisor。本轮由前任按current route因长上下文自动交接，继续用户已授权产品主线；普通Function完成不是停点，旧手动停派/工具专项不沿用。前任thread01a0d2db-43e8-7863-9766-6b1395461aaa，当前turn01a0d2db-47c6-7fd0-9f6a-327c20f5c97f。可立即只读启动；前任将核你实际非空turn/model/effort/cwd/权限/列表，在#1442留证后自然final。共享目录/GitHub写入、消息箱takeover或产品派遣前，必须用同一App Server thread/read(includeTurns=true)核前任最新turn completed/error=null及最后agentMessage phase=final_answer明确交还共享写入权，再归档读回。只输出必要metadata/最新turn状态/最后final；不得误用final名称漏读。不能据idle/notLoaded推终态，不为回传启动前任，inProgress有界等待保持沟通，不重复创建。

assigned cwd=/work/xui，共享根永不回收。capi自有HOME=/home/capi、CODEX_HOME=/home/capi/.codex，gh=wcyws、sudo，gpt-6-astra/high、danger-full-access/never；现场核实际turn_context/config/cwd/user。唯一启动docs/README.md：完整README/USER_REQUIREMENTS/DELIVERY，再Supervisor route/提醒，STATUS仅当前协调/主链缺口/保全；GitHub/会话动作取GITHUB/CODEX_ROLE_WORKFLOW，同版本已读不重载。不默认全读USER_DIALOGUE/archive/全部STATUS/全部PM；业务前完整适用PRODUCT/合同/Reference，摘要不替代。

当前main=origin/main=018ceb2b1c1488711cdf771f60302a1e54ff0e4d，tracked clean，唯一未跟踪.local为保全。#1438 CLOSED/#1440 MERGED为本轮启动文档，#1442 CLOSED/#1443 MERGED为本轮收口和自动交接，#1403 OPEN且body更新为已交/下一候选。无活动产品PM/Worker/待返回Reviewer，无本轮遗留产品/文档branch，fresh远端无未归属head。

全部正式Role统一/work/xui/tools/role-mailbox/role-mailbox，共享/work/xui/.local/role-mailbox/state.sqlite3。SUPERVISOR仍映射前任；终态交权归档后takeover --role SUPERVISOR --thread 你的实际ID并读inbox/outbox，保留accepted关系，不重register/伪造消息。旧goal继承F07文字，current phase/summary、STATUS/#1442才是事实。现有daemon0.156.1按workflow连接，不另启server/试桌面创建；日常摘要，异常/证据不足才限定原turn/items；thread/items/list返回data的每行为{turnId,item}，final在row.item.phase=final_answer，按cursor翻页只输出必要final，避免误过滤。

本轮产品PM09/C22-F02单节点SSH snapshot拉取→既有traffic入账子片：#1439 CLOSED/#1441 MERGED68c600aec6fecd40518b80ae29ff1365703c10ee。新internal/controller/telemetry/poll_node_snapshot.go、poll_node_snapshot_test.go、poll_node_snapshot_integration_test.go。NodeSnapshotRunner.Run签名完全兼容真实*sshtransport.ConnectionManager；NewNodeSnapshotPoller(runner,store *NodeSnapshotStore)，PollNode(ctx,nodeID)(NodeObservation,error)。一次Run(ctx,nodeID,"xnode snapshot --json",nil)，先transport error/ExitCode，再原stdout一次C22-F03，再原ctx/目标/完整观察一次C22-F04。所有失败零Observation并保cause，成功原五段NodeObservation。CLI已核自己生成request_id，加本次持久SSH目标和F04 traffic.NodeID检查关联，不虚构Controller请求ID。traffic段错误/目标不符不入账，其他源error保留且不阻断成功traffic；唯一用量持久副作用为既有F11同ControllerDB事务client lifetime水位/历史/当前B周期，无第二账本/重试/缓存/协议变化。旧/解绑/disabled/缺policy累计、原DTO、大整数、逐行时间保留。

完整任务docs/pm/PM09/workers/c22-f02-poll-node-snapshot.md。PM独立固定final head b20e7000cee18ab5b2be16bc2a7493f725f2fbb3验收3顶层+6子场景PASS、0SKIP，2.241s；真实t.TempDir隔离root、canonical config0600、CGO_ENABLED=0构建真实Agent/CLI，sudo chroot --userspec=当前UID:GID启动，loopback SSH server只认证/session/exit-status并实际执行xnode（不是造JSON回包），6次远端exec。持久Node/加密凭据/hostkey→真实Run→F03/F04/F11→同DB F05/F07，原9007199254740993、2020行时间、旧解绑/disabled、重复旧报、真实running_config表缺失源Error仍让成功traffic7→8、实际远端CLI缺config退出不入账、SQLite第二写失败全事务回滚/原cause均证实。宿主canonical未动；仅显式准备的真实进程链，不宣称VPS自动部署/systemd/周期运行。验收https://github.com/wcyws/xui/pull/1441#issuecomment-5812529626，最终包https://github.com/wcyws/xui/issues/805#issuecomment-5812580561；PM00#17评论5812557500/PM10#715评论5812557515/PM03#269评论5812557501已交接。

产品fixed a62b9c35fb627de7d7cbec06d783981b1e7f8720/final/merge三Go blob完全一致；final/merge整树3a5858c47d0299e7466652af0693f5856a641e97一致。七路径准确：三Go、PM09README/task、两catalog。C22-F02只name/input/output/debug_event/test/paths/responsibility/state_contract，C22-F04/C23-F11只state_contract实际消费措辞；MD同三节，534IDs/owner/points/calls/callers及active_call_edges不变。Supervisor核已提交调用链/文档/GitHub/证据/生命周期，未重跑产品终验。

PM09 thread01a0d2f2-1fe7-73e1-9114-447cb01dcfbe/turn01a0d2f2-25bd-76a2-a7b0-d97187541735已自然completed/error=null、final返回，delivery43 accepted，原生归档列表读回，精确干净PM树/work/xui/.worktrees/pm09-c22-f02-1439回收，产品本地/远端branch删除。Worker由PM独占验收/原thread归档读回/干净detached树回收；Supervisor未检查或恢复Worker。旧Agent#1435、F04/F19/F07/repository均保留，不恢复任何已完成Role。前任的上一Supervisor01a0d2ba-32e2-7bc2-bfe9-e66b21b65abd亦按同一交权门槛归档，证据#1436评论5812332878。

唯一下一建议来自已接受只读Reviewer https://github.com/wcyws/xui/issues/1403#issuecomment-5812744588 ，原文副本/work/xui/.local/supervisor-poll-20260924/reviewer-next-conclusion.md（SHA256625334d7ee9b0ba000838ef289446f16bffee866ac717cfa03f56928582dd9bb，公开同文）；接受边界 https://github.com/wcyws/xui/issues/1442#issuecomment-5812761638 。Reviewer thread01a0d306-4ab9-7d53-ba5d-64f4d38587df/turn01a0d306-50b7-7393-bbac-f36caf0153bd已自然completed/error=null、final、delivery45 accepted、原生归档列表读回、精确只读干净树回收。它以产品68c600ae和纯STATUS a18e2676 fresh复读，不是前轮重评；不恢复。

下一候选PM09/C22-F01“节点已持久贡献默认30秒定时拉取”最小子片，尚未派遣/实现/修改canonical。caller-owned context，真实C01-F10 NodeRepo.List(ctx,NodeFilter{})每轮持久Node全集，现C22-F02 PollNode及同库F11；启动/注册失败返回保cause error，运行list失败保cause诊断不伪空，单节点失败诊断并继续其他Node，取消context停止。注册成功nil仅后台已开始，不是ready/applied。实际可调用组装证明持久贡献按时入账/重复不重计；不计完整F01三点，PM00既有NodePollingScheduler/StartController seam存在但生产main仍nil，必须后续由PM00正式注入。Agent RunAgent只注册snapshot，CollectTrafficOnce尚无生产周期装配且maps须对应实际Core，因此不能称实时采集。完整events/offline观察/fullF04/readiness/资格等仍独立。

继任先fresh读完整Reviewer判断、PM09 current/#805和公开排重，完整适用PRODUCT/F01合同/provider/Reference，再冻结精确constructor/signature、首轮/启动/失败输出和diagnostic路径，创建独立PM09由其task/唯一Worker/独立验收/产品合并。普通实现细节按Reference自主，不提给用户。建议代码internal/controller/telemetry/schedule_node_polling.go、schedule_node_polling_test.go、必要integration_test.go；文档PM09README/newtask及FUNCTION_CONTRACTS/active_function_ownership的C22-F01/C22-F02精确状态/证据字段。具体字段需要继任读完整合同后明确授权，不能把“状态按实际”当无限修改权；已有C00-F05/C27-F02→F01→C01-F10/F02→F03/F04→F11边和534IDs/owner/points不改，不加跨层直边。PM00 app/cmd生产注入后续独立，当前不改其产品路径。

建议最小证明：同一已迁移ControllerDB的两持久Node，已交真实Agent/CLI/SSH→F02/F11至少一轮默认30秒调度，一失败另一成功入账且保cause，F05/F07读回B正新增/水位，再同累计不重计，取消停止；仅调度边定向证明，不重复#1441全矩阵、不引入配置/队列/重试/账本。Reviewer实读Xboard4f48e61a TrafficFetchJob/ServerService及Remnawave backend b22970cc88481a7e278b5767721672a18f8b2ada的src/scheduler/enqueue/record-nodes-usage/record-nodes-usage.task.ts；只借鉴独立定时入口，不采HTTP push/Redis/queue/online-only筛选/直接累加。无新的用户业务裁决或额度阻塞。

本片不计完整C22-F02三点。events.list/ack仍缺Node event repo/service/handler、CLI转发/Agent注册；C22-F01 30秒调度/PM00注入、完整F04 observation latest/history/真实applied/三字段readiness写入、Agent周期/限制/其他命令、Bootstrap同次Core/API→canonical writer/User=xui写DB权限、发布/自下载都未闭合。完整F05/F11/F12/资格/节点执行/HTTP/UI仍缺；四字段collection policy不等于完整额度资格，Binding.Enabled/已入账水位不是synced/enforced/applied/eligible。0额度/缺policy与API_COMMANDS eligibility落差只在真正消费者需要时核决，不据旧缺口扩大本片或重复已交付。

Supervisor轻量，只管理PM/必要Reviewer和高层依赖/全局文档/生命周期，不联系/启动/终验/替换Worker，不抢PM合并。PM/Reviewer gpt-6-sol/max，Worker由PM用gpt-6-sol/high。创建者先分配项目.worktrees/冻结入口，再核实际非空turn/config/cwd/列表；未知结果只查原请求，不重建。Role在ownership维护current/证据/索引，发布文档立即通知精确commit，接收者fetch/read/实际集成回执后继续依赖。正式通信/RPC/ack/report/status/wait/accept/archive只按current workflow；日常摘要，异常才限定原turn。普通技术先Reference自主，关键业务/授权冲突才到用户。多轮通信自检职责/历史污染，长上下文冻结新增派遣，已有下级自然返回后按route自动交接；用户新停令优先。

保全共享/work/xui/.local、/home/capi/.codex/worktrees/c002/xui及锁（实核HEAD9dbd7b90b31ac4406ea44be030233511b4fd7ce5/clean）、六refs/pm17-preserve/pr-{197,201,209,211,213,215}、完整归档/旧stack.bundle、.worktrees/role-probe-{pm,worker}-20260924。旧F19#222/#223只保全/继承，前轮API核head3ecbebe4981c7ca5d815536d05439fc7daedb6b4/base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a仍open，metadata/patch在.local/supervisor-f19-20260924/old-*；不恢复/merge/rebase/关闭/改写。PM17旧stack三个remote heads有明确保全；zcode/docs-mirror为公共镜像，其余remote heads都对应openPR，无未归属head。本任只回收自身完成Role精确干净树和任务branch。

Zcode公开协议启用，fresh四公开队列为空；Reserve none（无新accepted Reference ID/相关Dashboard、Nodes、Task DTO/PM16 brief/PM15formatter触发，本片主线polling不可投）。自然调度仍fresh核返回/Reserve，不为队列找活或从空队列停主线。直接按交权门槛接管继续，无需重请普通接管/派遣/文档收口批准。


## 原文 2

用户最新明确“继续”。你的首个turn因额度不足failed；按当前GITHUB额度恢复规则沿原thread继续，不新建/替代、不换模型、不另探额度。完整原启动提示仍是本任务入口；必要可读/work/xui/.local/supervisor-poll-20260924/SUCCESSOR_HANDOFF.md。先只读核实际环境与current chain，等前任01a0d2db-43e8-7863-9766-6b1395461aaa最新turn自然completed/error=null且最后final_answer明确交还共享写入权，才归档读回/takeover或共享写入；不能只检查旧turn编号。前任当前实际turn为01a0d33e-ae3c-7363-ac5a-b93965f95e2f。前任会核本次恢复实际非空turn/config/cwd/列表，再写#1442纠正证据并自然final。你的task未交付，不归档、不重复创建。无需启动父turn回传。

## 原文 3

恢复交权文档#1444/#1445已合并关闭，共享main已由前任快进至0b9c0cca93705ca20c484d3a3695b038df671bbc。只改STATUS最新turn/恢复事实和原文追加“继续”，产品合同/下一C22-F01不变。请只读实际HEAD及相关两文件；当前仍不能共享写入/takeover。前任最新turn现为01a0d33e-ae3c-7363-ac5a-b93965f95e2f，必须核此最新turn completed/error=null及final_answer交还写入权；不要据旧首turn或#1442首次materialize记录判成功。原继任thread未变，首turnfailed额度已有纠正。前任即将自然final，不为回传启动父turn。
