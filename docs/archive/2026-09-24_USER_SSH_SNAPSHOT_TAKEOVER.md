# 2026-09-24 SSH snapshot 主线自动接管原文

本页逐字保全本轮输入；执行状态返回 [STATUS](../core/STATUS.md)，规则只认 current。

## 用户原文

你是XUI正式继任Supervisor。本轮由前任按current route因长上下文自动交接，继续用户已授权的产品主线；普通Function完成不是停点，不把旧手动停派或工具专项延伸成本轮停令。前任thread01a0d2ba-32e2-7bc2-bfe9-e66b21b65abd，当前turn01a0d2ba-36af-7ea0-b833-c919c37ecf3e。你可立即只读启动；前任将核你的实际非空turn/model/effort/cwd/权限/列表可见，在#1436留证后自然final。共享目录/GitHub写入、消息箱takeover或产品派遣前，必须用同一App Server thread/read(includeTurns=true)核前任最新turn completed/error=null以及最后final明确交还共享写入权，再归档并读回。只输出必要metadata/最新turn状态/最后final；App Server agentMessage phase是final_answer，不得过滤错名称漏读final。不凭idle/notLoaded判终态，不为回传启动前任；仍inProgress就有界等待并保持沟通，不重复创建。

assigned cwd=/work/xui，共享根永不回收。capi自有HOME=/home/capi、CODEX_HOME=/home/capi/.codex，gh=wcyws、sudo；gpt-6-astra/high、danger-full-access/never，现场核真实turn_context/config/cwd/user。唯一启动docs/README.md：完整README/USER_REQUIREMENTS/DELIVERY，再Supervisor route/提醒及STATUS只取当前协调/主链缺口/保全；GitHub/会话动作时读GITHUB/CODEX_ROLE_WORKFLOW，已读同版本不重载。不默认全读USER_DIALOGUE/archive索引/全部STATUS/所有PM；业务前必须完整读适用PRODUCT/合同/Reference，摘要不替代。

当前main=origin/main=f749884b98026f91b1ba8a4c17a436acc76b6986，tracked clean，唯一未跟踪.local为保全。#1432 CLOSED/#1434 MERGED为本轮启动文档；#1436 CLOSED/#1437 MERGED为本轮收口和自动交接，#1403 OPEN且body已更新为当前交付/下一候选，无旧F07停令。无活动产品PM/Worker、无待返回Reviewer，无本轮遗留产品/文档branch，fresh远端无未归属head。全部正式Role统一/work/xui/tools/role-mailbox/role-mailbox，共享/work/xui/.local/role-mailbox/state.sqlite3。SUPERVISOR当前仍映射前任；核终态交权后takeover --role SUPERVISOR --thread 你的实际ID并读inbox/outbox，保留既有accepted关系，不重register/伪造前任消息。goal继承较早F07文字，当前phase/summary、STATUS/#1436才是任务事实，不能据旧goal重派。现有daemon0.156.1按CODEX_ROLE_WORKFLOW连接，不另起server或试旧桌面创建；读摘要，异常或验收不足才限定原turn/items。

本轮产品PM01 / N01-F01生产snapshot Agent入口子片：#1433 CLOSED/#1435 MERGED f7aa0df9e4ccd88e2c639829edd1a889ec7ea22f。新增cmd/xnode-agent/main.go与internal/node/agent/run.go及两个必要测试文件。main只一次严格LoadAgentConfig(/etc/xui/agent/config.json)，SIGINT/SIGTERM context交RunAgent(ctx,AgentConfig) error；以配置路径打开/迁移同一Node SQLite，Meta.GetMeta(core.NodeIDMetaKey)取非空持久node.id，不生成身份；真实system/Xray、running repo/service、CounterRepo→N05-F07/traffic、同Meta PM12证书reader五源→N10-F07→N02-F08，在registry仅注册snapshot并用既有UDS listener/ServeCommands，退出释放listener/DB。源段失败保其他成功段、旧/解绑累计/原逐行时间和原DTO；错误保cause，不推ready/applied/确认零用量，不新增计量/策略/第二账本/其他命令/scheduler。ServeCommands及handler context/连接语义沿既有common，没有drain框架。

完整任务docs/pm/PM01/workers/n01-f01-production-snapshot-agent.md。PM独立固定验收3 PASS/0 SKIP，真实Agent+真实CLI的隔离canonical配置进程链：同库身份/running/四scope计数/本地PEM安装来源，五段、request关联、原大整数9007199254740993、旧解绑累计、缺PEM仍保traffic、启动错误和实际Agent PID SIGTERM清理均通过。准备UID/GID1002:0、配置0600、socket父目录0700、DB0640、PEM0644/key0600，宿主配置未动。证据 https://github.com/wcyws/xui/pull/1435#issuecomment-5811767561 ；最终包 https://github.com/wcyws/xui/issues/21#issuecomment-5811814033 ；PM09交接 https://github.com/wcyws/xui/issues/805#issuecomment-5811800568 。产品代码fixed940dc332bd13c524b26847e21ed5d95d7956a9c2/final1f8c30bad774cf3d21eca9dd70a428874fa8244d/merge四产品blob一致；final/merge整树c8a29bbe1f4d4fbf7ed01598624d8012b7c84980一致。十路径授权准确：四Go、PM01README/task、三catalog和PM09README；catalog仅N01-F01/N03-F04/N02-F08/N10-F07字段及三条新N01-F01→N03-F04/N02-F08/N10-F07，原七目标calls保持，534IDs/owner/points不变。Supervisor只核文档/GitHub/实际消费/证据/生命周期，没有重跑产品终验。

PM01 thread01a0d2be-2ea6-7430-8b34-41cef544c75a，turn01a0d2be-3474-78e1-a4d8-2f6869124679已自然completed/error=null且final返回，消息34 accepted、原生归档列表读回、精确干净PM树移除，产品本地/远端branch删除。Worker由PM独占完成验收/原thread归档读回/干净detached树移除；不恢复任何已完成Role。前任的上一Supervisor01a0d295-24a5-7dc1-a92a-a56201e6f5dc也已按同一交权门槛归档。原F19/F07/F04及所有repository交付保留，不重做；完整F05/F11/F12和节点实际执行仍缺。

唯一下一建议来自已接受的只读Reviewer https://github.com/wcyws/xui/issues/1403#issuecomment-5811887616 ，原文副本/work/xui/.local/supervisor-agent-20260924/reviewer-next-conclusion.md，接受边界 https://github.com/wcyws/xui/issues/1436#issuecomment-5811908529 。Reviewer thread01a0d2ce-1ad7-78d1-919c-531a12fbdd37/turn01a0d2ce-20a7-7df0-a81d-06c2ed89a644已自然completed/error=null、final、消息35 accepted、原生归档列表读回及干净只读树回收。它在产品merge f7aa0df9 fresh复读，不是原F04/F19/F07重评。报告RunAgent链接起始L24有效，末行实际L71（原链接终点L78不影响判断）。不要恢复此Reviewer。

下一候选PM09 / C22-F02“单节点snapshot SSH拉取→既有traffic入账”最小子片；尚未派遣/实现/修改canonical。用注入真实PM03 C05-F04 (*ConnectionManager).Run(ctx,nodeID,command,stdin)(CommandResult,error)，以本次持久目标执行固定xnode snapshot --json；先核SSH error/ExitCode，再原stdout交C22-F03，凭CLI已验证request_id和本次SSH目标关联，最后一次交C22-F04 traffic步骤。成功返回原NodeObservation（非三字段readiness NodeSnapshot）；transport/退出/解析/目标/traffic错误不入账，F11原cause保留，其余源error保观察且不阻断成功traffic。唯一持久副作用为现有同库Controller F11 client lifetime高水位/历史/当前B周期，不改raw/Node DB、不新建账本。既有Node/凭据/hostkey、Run、Agent/CLI、F03/F04/F11及读回provider已交。继任先fresh读完整判断、PM09 current/#805和公开Issue/PR排重、完整适用合同/Reference/真实providers，再冻结精确签名、失败输出与路径，创建独立PM09由其冻结task/独占Worker/验收/产品合并。

Reviewer建议产品internal/controller/telemetry/poll_node_snapshot.go及必要定向测试；文档PM09README/newtask、FUNCTION_CONTRACTS/active_function_ownership中C22-F02的实际子片状态和输出。现有F02→C05-F04/F03/F04及反向caller已齐，不改active_call_edges、不加F02→F11/N02-F08假直边；C05-F05与C22-F01→F02保留完整目标/计划。具体文档状态消费字段若需扩展必须由继任核完整合同后给精确授权，不把“其他边按实际”当无限授权。建议最小证明：显式准备的真实Agent/CLI/config/权限节点，经持久Node/SSH凭据和真实Run拉五段→F03/F04/F11，同Controller DB的F05读见旧/解绑累计/全局B水位，重复不重计、失败不入账；不以测试SSH stub冒称实际远端链。完整输入输出及失败返回由PM按已决合同自主择优，不把普通实现细节问用户。

下一片不计完整C22-F02三点。events.list/ack仍仅目标：Node event repo/service/handler、xnode转发和Agent注册未生产接通，因此只有snapshot不等于完整poll。C22-F01 30秒调度/PM00 production注入、F04完整Observation latest/history/实际applied、三字段readiness写入仍缺。Agent周期traffic/health/cert/cleanup/限制及其他命令、Bootstrap同次Core/API→canonical config writer/User=xui实际写DB权限、发布/节点自下载都未闭合；本次只证明显式准备配置/权限下的真实snapshot进程，不称自动Bootstrap/systemd部署或周期采集。完整F05/F11/F12/资格/节点执行/HTTP/UI仍缺；四字段collection policy不是完整额度/资格，Binding.Enabled/已入账水位不是synced/enforced/applied/eligible。0额度/缺policy资格、API_COMMANDS eligibility→N08-F04落差留真正消费者需要才上提，当前候选无新业务裁决阻塞。

Supervisor轻量，只管理PM/必要Reviewer和高层依赖/全局文档/生命周期，不查看/联系/启动/终验/替换Worker，不抢PM产品合并。PM/Reviewer gpt-6-sol/max；Worker由PM用gpt-6-sol/high。创建者先分配项目.worktrees工作树/冻结入口，再核实际非空turn/config/cwd/列表；未知创建结果只查原请求，不重建。全部Role在ownership内维护current/证据/索引；文档发布及时给在途Role精确commit，实际fetch/read/集成回执后继续依赖。正式通信/RPC/ack/report/status/wait/accept/archive按当前CODEX_ROLE_WORKFLOW；只读摘要，异常或验收不足才限定原turn/items。普通技术先Reference自主，关键业务/授权冲突才到用户。多轮通信后自检职责/范围/历史污染；长上下文冻结新派遣，让已有下级自然完成再按route自动交接；若有用户新停令/手动要求，以最新为准。

保全共享/work/xui与.local、/home/capi/.codex/worktrees/c002/xui及锁（本轮最终复核HEAD9dbd7b90b31ac4406ea44be030233511b4fd7ce5/clean）、六refs/pm17-preserve/pr-{197,201,209,211,213,215}、完整归档/旧stack.bundle、.worktrees/role-probe-{pm,worker}-20260924。旧F19#222/#223只保全/继承，本輪API复核head3ecbebe4981c7ca5d815536d05439fc7daedb6b4/base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a仍open，metadata/patch在.local/supervisor-f19-20260924/old-*；不恢复/merge/rebase/关闭/改写。PM17旧stack三个远端head有明确保全，不当孤儿删除。只回收本任完成Role的精确干净树/任务分支，共享根永不回收。

Zcode公开协议启用，最终fresh四公开队列为空，Reserve none（无新accepted Reference ID、相关Dashboard/Nodes/Task DTO、PM16brief或PM15formatter变化；本片主线composition/lifecycle及下一SSH拉取依赖不适合投递）。自然调度仍fresh核返回/Reserve，不为队列找活、不从空队列停止主线。请直接按交权门槛接管继续，无需逐项向用户重请普通接管、派遣或文档收口批准。

## 额度恢复时的用户原文

继续

处理事实见 [STATUS](../core/STATUS.md#当前协调与工作方式)与[#1444](https://github.com/wcyws/xui/issues/1444)：保留原继任thread续跑，更新前任最新turn交权门槛；产品任务范围不变。
