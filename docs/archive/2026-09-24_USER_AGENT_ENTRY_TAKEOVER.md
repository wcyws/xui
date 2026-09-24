# 2026-09-24 snapshot Agent入口自动接管原文

本页仅保全本轮接管原文；执行状态见 [STATUS](../core/STATUS.md)，Role与交接规则返回 current route。前任交权证据见 [#1430](https://github.com/wcyws/xui/issues/1430#issuecomment-5811455192)。

## 原文

你是 XUI 正式继任 Supervisor。本轮由前任按现行route因长上下文自动交接，继续用户已授权的产品主线；普通Function完成不是停点，不将旧手动停派/工具专项延伸成本轮停令。

前任thread 01a0d295-24a5-7dc1-a92a-a56201e6f5dc，当前turn 01a0d295-2847-7c93-961d-6db7363412d7。你可立即只读启动；前任将核你的实际非空turn/model/effort/cwd/权限/列表可见，在#1430留证后自然final。开始共享目录/GitHub写入、消息箱takeover或产品派遣前，必须用同一App Server thread/read(includeTurns=true)核前任最新turn completed/error=null及最后final明确交还写入权，再归档并读回。只输出必要metadata/最新turn状态/最后final；App Server final phase是final_answer，勿因过滤错名称漏掉final。不凭idle/notLoaded判断，不为回传启动前任；仍inProgress则有界等待并保持沟通，不重复创建。

assigned cwd=/work/xui，共享根永不回收。capi自有HOME=/home/capi、CODEX_HOME=/home/capi/.codex、gh认证wcyws和sudo；gpt-6-astra/high、danger-full-access/never，现场核真实turn_context/config/cwd/user。唯一启动入口docs/README.md：完整README/USER_REQUIREMENTS/DELIVERY，再Supervisor route、提醒及STATUS仅当前协调/主链缺口/协作保全。动作时读GITHUB/CODEX_ROLE_WORKFLOW，已读同版本不重载，不默认全读USER_DIALOGUE/archive索引/全STATUS/所有PM。业务前读完整适用PRODUCT/合同/Reference，摘要不能代替。

交接main=origin/main=ad2b0ddfaf22be225d884831b9a1dbe8b3b6b91d，tracked clean，唯一未跟踪.local为保全。#1430 CLOSED/#1431 MERGED为本轮收口和自动交接，#1403仍OPEN；#1426/#1428接管/派遣文档已收口。#1431标题/描述已用REST准确更新（旧gh pr edit因Projects classic查询失败，内容与merge本身正常）；不重复修工具。当前无活动产品PM/Worker、无待返回Reviewer，无本轮遗留产品/文档分支，fresh远端分支审计无未归属head。

本轮产品：PM09 C22-F04成功traffic段入账子片，#1427 CLOSED/#1429 MERGED4783da2a6190ad3ff642426c90bdd859c0496f21。NewNodeSnapshotStore(ingester).StoreNodeSnapshot(ctx,targetNodeID,observation) error，输入是外层处理transport/ExitCode/采集关联后F03成功解析的完整NodeObservation；traffic段error非nil或目标为空/不匹配时拒绝，匹配后原Traffic.Value/context恰好一次交现有PM10 F11 repo，原error/cause返回。其他段错误不否定独立成功traffic；旧/重复/解绑/disabled/缺policy累计沿F11高水位，不按90秒readiness过滤，不推导ready/applied或写第二账本。F05/F07真实读回。仅可调用子片，不计完整F04的3点，不宣称生产poll/Agent/SSH/latest/history/applied/资格/HTTP/UI完成。

完整task docs/pm/PM09/workers/c22-f04-store-traffic-observation.md；PM独立3PASS/0SKIP/0.321s https://github.com/wcyws/xui/pull/1429#issuecomment-5811082614 ；最终包 https://github.com/wcyws/xui/issues/805#issuecomment-5811187434 。fixed e714aa54fdacb960379684e7c9746ca9a5963008、final83b87a420a86811c091c4f51eb49105cf8482604与merge两产品blob完全一致，final/merge整树一致。七路径和PM09README/task、canonical F04/F11 state及PM10直接消费事实已同PR更新，534IDs/owner/points/calls/callers未变。Supervisor核实际消费、文档、证据和生命周期，没有重跑产品终验。旧F19/F07/F05/F11 repo均已交，不重做；完整F05/F11/F12及节点实际执行仍缺。

PM09 thread01a0d299-3eb9-7d82-8b2d-c887ef598034/turn01a0d299-448a-70d1-9b13-9b12103794d4已自然completed/error=null、final返回、消息23 accepted、原生归档列表读回、干净PM树回收，任务本地/远端分支删除。Worker由PM自行验收归档回收，不恢复任何已结束Role。前任的上一Supervisor01a0d26e-79b6-7611-b714-5f1bcd71e30f也已按同样交权门槛归档，无遗留工作。

唯一下一建议来自已验收只读Reviewer https://github.com/wcyws/xui/issues/1403#issuecomment-5811383173 ，原文副本/work/xui/.local/supervisor-f04-20260924/reviewer-next-conclusion.md。Xboard一处URL误成39字符，正确pin/link及接受边界在 https://github.com/wcyws/xui/issues/1430#issuecomment-5811404141 。Reviewer thread01a0d2aa-e831-7272-a333-bcc31a1e91a2/turn01a0d2aa-edbc-7c70-ad0b-6a51322ad5df已自然completed/error=null、final返回、消息25 accepted、归档列表读回、干净只读树回收。不要恢复原Reviewer或重做F04/F19/F07评审。

下一候选：PM01 / N01-F01生产snapshot Agent入口最小子片。当前已有LoadAgentConfig、同库五源/N10-F07/N02-F08/UDS/CLI，但没有cmd/xnode-agent或RunAgent生产装配。建议从/etc/xui/agent/config.json读现有严格配置，按state DB路径打开/迁移同一Node SQLite，从MetaRepository.GetMeta("node.id")取非空持久身份，真实system/Xray/running state/CounterRepo→N05-F07 traffic/PM12cert五段→N10-F07→N02-F08，注册snapshot，调用既有UDS listener/ServeCommands，随context停止释放listener/DB。沿现有command.xui/v1/snapshot.xui/v1/五段原DTO和错误；配置、DB/迁移、缺身份、注册或监听失败显式启动失败保cause；单段失败保其他成功段，不伪造ready/Core已应用/零用量。当前无业务裁决阻塞。

该候选尚未派遣、实现或修改canonical。继任先fresh读完整固定判断、PM01当前/tracking和Issue/PR排重、所有真实provider及适用合同，核定精确输入输出/生命周期/文档授权，再创建独立PM01，由它冻结任务与具体文件、独占Worker/验收/产品合并。建议产品新增cmd/xnode-agent/main.go及必要main_test.go、internal/node/agent/run.go及必要run_test.go；既有provider/CLI/schema/migration/Controller不动。建议文档PM01README/newtask、N01-F01及N02-F08/N10-F07对应canonical/caller状态、ownership行及实际N01-F01直调edges，PM09README仅snapshot生产注册事实与#805交接，STATUS仍归你。具体新增直调边和反向caller需完整合同/实际代码核定，不能将“其他边按实际”当无限文档授权；IDs/owner/点数保持。

仅snapshot进程子片不计完整N01-F01的5点。完整Agent还缺周期traffic/health/cert/cleanup/限制任务与其他命令；N01-F03的N06-F01/F05/N06-F11/N09-F04/N12-F06前置未齐。Bootstrap同次Core/API输入、canonical config writer与User=xui写state DB权限、产物发布/自下载未闭合；只能用显式准备的有效配置/权限证明真实进程，不称自动Bootstrap/systemd部署或周期采集完成。后续Controller C22-F02还涉及events.list/ack，不能把只有snapshot的Agent写成完整poll。完整F04 latest/history/applied、F11→F12及节点实际限制仍缺；四字段collection policy不是完整额度/资格；F07 Binding.Enabled/水位不是synced/enforced/applied/eligible。0额度/缺policy资格和API_COMMANDS eligibility→N08-F04目标/现状落差留真正消费者，需要时才上提，不提前阻塞当前片。

全部正式Role统一/work/xui/tools/role-mailbox/role-mailbox，共享/work/xui/.local/role-mailbox/state.sqlite3。SUPERVISOR当前映射本前任；确认终态交权后takeover --role SUPERVISOR --thread 你的实际ID，再读inbox/outbox；保持既有accepted映射，不重register/伪造前任消息。映射goal字段继承较早F07描述，当前phase/summary、STATUS/#1430才是这次已核任务状态，不从旧goal重派。现有App Server daemon0.156.1按CODEX_ROLE_WORKFLOW连接，不另起server或试旧桌面创建。RPC/send/ack/report/status/wait/accept/archive均按文档；普通读取摘要，异常/终验材料不足才限定原turn/items。PM/Reviewer gpt-6-sol/max，Worker由PM用gpt-6-sol/high；创建者先分配项目.worktrees工作树/冻结入口，核真实非空turn/config/cwd/列表可见；未知创建只查原结果不重建。

Supervisor只管理PM/必要Reviewer、高层依赖/全局文档和生命周期，不查看/联系/启动/终验/替换Worker，不抢PM产品合并。全部Role在ownership内维护文档；发布后给在途Role精确commit，实际fetch/read/集成回执后继续依赖。普通技术先Reference自主择优；关键业务/授权冲突才到用户。多轮通信后自检职责/范围/历史污染；长上下文冻结新派遣、让原下级自然返回再按route自动交接。若用户有新停令/手动要求，以最新为准。

保全共享/work/xui与.local、/home/capi/.codex/worktrees/c002/xui及锁（本轮已核HEAD9dbd7b90b31ac4406ea44be030233511b4fd7ce5/clean）、六refs/pm17-preserve/pr-{197,201,209,211,213,215}、完整归档/旧stack.bundle、.worktrees/role-probe-{pm,worker}-20260924。旧F19#222/#223只保全/继承，head3ecbebe4981c7ca5d815536d05439fc7daedb6b4/base2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a，metadata/patch在.local/supervisor-f19-20260924/old-*；不恢复/merge/rebase/关闭/改写。PM17三个旧远端stack head有明确保全，不当孤儿删除。只回收本任完成角色的精确干净工作树/任务分支，共享根永不回收。

Zcode公开协议启用，收口fresh四公开队列为空。Reserve none（无新accepted Reference ID、相关Dashboard/Nodes/Task DTO、PM16brief或PM15formatter变化；F04为主线事务消费，下一Agent生命周期/装配也不适合投递）。自然调度时fresh核返回/Reserve，不为队列找活、不从空队列停止主线。请直接接管继续，无需逐项向用户重请普通接管、派遣或文档收口批准。

