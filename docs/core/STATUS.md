# XUI 当前状态

当前协调核对：2026-10-05；能力证明按各原任务的核验范围使用。本页保存当前能力、主链缺口与保全入口；Git/GitHub/Role 和资源状态使用前 fresh 查询。角色职责、任务粒度、模型及通信规则只取 [DELIVERY](DELIVERY.md) 和其链接的操作文档。

## 当前协调与工作方式

用户要求停止新增任务、本轮收敛后暂停。原[#1880](../pm/PM16/workers/inbound-tls-form.md)及PM/Worker、资源尾项已闭合，Supervisor已显式暂停；[最终收口](https://github.com/wcyws/xui/issues/1403#issuecomment-5987455127)与[暂停回执](https://github.com/wcyws/xui/issues/1403#issuecomment-5987458694)为证据，恢复前核当前授权及真实状态。当前不派新能力，不唤醒accepted角色/旧fixture/VM。

[#1882](https://github.com/wcyws/xui/issues/1882)独立任务负责获批的连续性规则与有界只读工具改动，不接管生产Role。规则只取[DELIVERY](DELIVERY.md)，操作取[WORKFLOW](CODEX_ROLE_WORKFLOW.md)；发布、工具启用、生产实际取版分别留证，均不解除暂停。

Role事件推送与项目级十分钟机械检查已部署，[部署记录](../archive/2026-10-03_ROLE_EVENT_PUSH_DEPLOYMENT.md)保留授权和核查证据。恢复后能力选择只取[主链缺口](#尚未闭合的主链)及有关owner的fresh事实，以下已交证明按问题读取。

## 已有能力与证明边界

[#1880 已有VLESS/Hysteria2 TLS完整表单](../pm/PM16/workers/inbound-tls-form.md#pm-独立验收与交付)接同local typed Draft的TLS16/证书6与原Save/Compile/显式Push，身份/Kind只读、Keep/Set/Unset和行数组/uint64保未编辑presence及数字token。PM独立正常嵌入SPA/14migrations/SQLite由新表单输入两P0全部字段、实际WAL文件锁Save500保local/全表/schema/Node、解除锁原Save恢复及同库进程新页面重开/Compile；AllowInsecure=true可保存而原Compile真实失败/零Frozen，同表单false恢复。原网页一条显式Push整体succeeded/applied，真实SSH-SFTP/CLI-UDS/Agent/固定官方Core证书A→B与TLS1.2→1.3实变，TLS1.2负控和错误身份拒绝、原合法身份新连接保持。保存/编译零隐式SSH/Apply，原身份Binding/A-B/账本历史/旧Bundle及全部原表单/JSON/history/restore/Diff保持。六出站专属字段仅入站存储，证书/CA/目标路径与Node/身份/system-manager隔离为披露前提；REALITY/出站/Profile/ACME/文件分发不计交付。唯一PR1881/原Worker自然final-accept-archive/full资源及本轮停止位置取1880/tracking5终包，旧accepted角色/fixture/VM不唤醒。

[#1867 已有Hysteria2/Hysteria timeout与完整masquerade表单](../pm/PM16/workers/hysteria-inbound-form.md#pm-独立验收与交付)接同local typed Draft与原Save/Compile/显式Push，Version真实只读、对象/成员Keep操作保presence与数字token，全部原表单/JSON/history/restore/Diff保持。PM独立新正常嵌入SPA/14migrations/SQLite用新表单输入全部字段，实际SQL500保local与全表，同库进程新页面重开/Compile；一条原网页显式Push整体succeeded/applied后HTTP3从404变201及新header/多行body，原合法身份新隧道可用、错误身份拒绝。Save/Compile零隐式SSH/Apply，身份Binding/A-B/账本历史/旧Bundle保持；预备Node/TLS/身份与精确探针规则、system-manager隔离按实际披露，不重跑1865 mode矩阵/旧fixture-VM。其他完整协议/传输/认证/TLS/security/出站/Profile及文件分发仍后继；唯一PR/Worker自然final-accept-archive/full资源normal收口取1867/tracking5终包，旧accepted角色不唤醒。

[#1865 Hysteria2 入站 typed masquerade](../pm/PM06/workers/hysteria-inbound-masquerade.md#pm-独立验收与交付)已通过 PM06 独立新生产终验：八字段经原 JSON Save/同库进程新页面重开/Compile及原网页7次显式 Push全部新revision applied；Save/Compile只改Draft、零隐式SSH/Apply，实际SQL500保输入及14中心表/Node状态。固定官方Core的HTTP3 string状态/header/body、file内容、proxy上游TLS校验与rewriteHost正负控、unset默认404均实证；各模式原合法身份新隧道保持、错误身份无隧道。原PM04身份/Binding、A/B、账本和旧Bundle保持，timeout0仅输出60，无transport.Auth或第二口令。新Node/TLS/目标目录/HTTPS上游及精确本地Freedom探针规则、隔离system-manager边界明示；Hysteria专用表单已由上述1867消费，出站、TLS/Profile与文件分发仍后继。唯一PR/Worker自然final/验收归档/full资源normal回收只取1865/tracking298终包；旧accepted角色/fixture/VM不唤醒、不重跑。

[#1859 完整 XHTTP 入站字段](../pm/PM06/workers/xhttp-inbound-fields.md#pm-独立验收与交付)已由 integrating PM06 接通现有 typed Draft→保存/同库重开→Compile→原网页显式 Push→固定官方 Core：27 字段及原唯一 XMUX 保 authored presence/整数或范围类型和文本；现代 padding/session/seq/uplink/sc/header 参数到达完整配置。PM 独立正常嵌入 SPA/生产 SQLite 验证保存仅 Draft 改变、零隐式 SSH/Apply；原 Push succeeded/applied 后新官方 VLESS/XHTTP 连接可用，旧配置/错 session key/错 uplink 拒绝，padding/header 与 NoSSEHeader 实际生效。明确预备身份/Binding/A-B、隔离 system-manager 的实际 Core/CLI/UDS/Agent；客户端专属字段只证明存储/输出，完整出站 XHTTP/Relay、downloadSettings、完整表单及 Profile 仍后继。精确 PR/Role/资源收口取1859/tracking298，不恢复历史 accepted 角色。

[#1861 已有VLESS/XHTTP完整表单](../pm/PM16/workers/xhttp-inbound-form.md#pm-独立验收与交付)已由integrating PM16消费同一provider：27字段及原唯一XMUX6字段以常用/高级表单的Keep/Set/Unset提交明确差异到当前local文本，原JSON/基础/历史/恢复/Diff保留。PM独立新正常嵌入SPA/14生产migrations/SQLite验证新表单→原Save、真实SQL500保local、同库进程页面重开/Compile、原网页显式Push→官方Core新连接成功，旧参数/错session拒绝，padding/NoSSE实际生效。保存零隐式SSH/Apply，原身份/Binding/A-B/账本历史/applied保持；预备输入与system-manager隔离明示，客户端专属字段及XMUX仅存储/输出。完整其他protocol/transport/security、出站XHTTP/Relay/downloadSettings/Profile仍后继；唯一PR/Worker/Git/全部资源尾项取1861/tracking5，不恢复旧Role或重跑保全fixture/VM。

[#1863 已有VLESS WebSocket/gRPC完整传输表单](../pm/PM16/workers/ws-grpc-inbound-form.md#pm-独立验收与交付)接通WS5/gRPC8全部字段与同一local typed Draft，身份/Kind只读，Keep/Set/Unset保未编辑presence/numeric token，原JSON/basic/XHTTP/XMUX/history/restore/Diff保持。PM独立正常嵌入SPA/14生产migrations/SQLite验证新表单→原Save/实际SQL500保local→同库进程新页面重开/Compile→原网页显式Push：两transport新官方Core连接可用，旧参数及错WS Host拒绝。保存仅Draft变更、Compile只读、零隐式SSH/Apply，身份/Binding/A-B/账本历史/原Bundle保持；gRPC负timeout/window原样保存，仅原renderer输出归零。客户端专属字段只证明入站存储/输出，预备输入/system-manager隔离明示。Hysteria表单已由1867接通，其他protocol/transport/security、出站/Profile仍后继；唯一产品PR/Worker/Git/全资源终态取1863/tracking5，旧accepted Role与运行树不唤醒、不重验。

[#1811 / PR #1812](https://github.com/wcyws/xui/pull/1812)接通真实Nodes/Clients显式A/B策略入口：中心保存重读、A独立metadata命令/B原F12、同Node owner执行与逐Node partial/unknown；HTTP200只证明中心保存。公开InitNode为可证明新建状态建立准确Node零counter/空boot，已有状态不改，首次Push不再人工准备counter。raw先合法，安装前effective覆盖已收A/mode/B；mode仅影响后续增量。完整合同与PM独立嵌入SPA/同DB/SSH-CLI-UDS/Agent/固定官方Core证明见[任务](../pm/PM10/workers/explicit-policy-entry.md#执行与交付证据)。非systemd宿主仅隔离管理命令，不称完整Bootstrap；最终merge/Role/资源状态取Issue终包。

[生产跨节点资格同步 #1809](https://github.com/wcyws/xui/issues/1809)由integrating PM10在唯一[产品PR #1810](https://github.com/wcyws/xui/pull/1810)接通：真实production polling在原F11提交后，对成功snapshot distinct ClientID重算B并触达全部当前Binding，含disabled/空关联和duplicate补同步。节点同owner保存独立资格并按当前真实source/effective限制执行；后到旧Bundle运行替换前投影已收资格，raw来源保留。逐Node事实和partial/unknown不冒报成功，入账不双记。真实双Node/官方Core/新连接及PM独立验收见[任务证据](../pm/PM10/workers/client-eligibility-sync.md#执行与交付证据)；实际Git/Role/干净资源终态只取Issue终包。

[已Push节点持续自治 #1805](https://github.com/wcyws/xui/issues/1805)由新正式integrating PM10-1805独占产品集成，唯一[产品PR #1806](https://github.com/wcyws/xui/pull/1806)。生产Agent唯一owner串行Apply与多轮真实采集/当前A及最近B/本地到期执行；Controller离线继续，重启经原完整source和当前限制实际受控重建，partial保因且失败恢复有界，退出排空后关同库DB。合同、真实production Push/官方Core/Stats/DB证明及独立验收见[PM10任务](../pm/PM10/workers/node-traffic-autonomy.md)。Node身份/config/service与显式A/B为披露的前提，服务管理命令隔离实际Core，不称宿主systemd/Bootstrap已验。当前仅接通 traffic 子链；Bootstrap和unknown现场确认仍见下文，F12已由#1809接通。

[Client/Binding 网页工作区 #1801](https://github.com/wcyws/xui/issues/1801) 已由 integrating PM04 通过 [#1802](https://github.com/wcyws/xui/pull/1802) 交付：`/clients` 创建显式全局身份或按精确 ID 读取，选择持久 Node 与保存 Draft 的入站，明确启用/禁用并完整保存、重读独立 Binding。同一身份可在两个节点独立关联，原 Xray 工作区显式重新编译真实 VLESS/HY2 凭据、统计身份与 maps。新 assign HTTP 接同库真实 repository；保存不写 Draft/Traffic、不自动 Push。原按 ID/创建入口保持；[#1825 全局列表](../pm/PM04/workers/client-list-workspace.md#pm独立验收与交付)补齐同库八字段列表、显式刷新与真实 ID 选择，进程/页面重开保持，列表纯读且错误保输入；[#1833身份编辑](../pm/PM04/workers/client-identity-update.md#pm独立验收与交付)与[#1835全局删除](../pm/PM04/workers/client-delete-workspace.md#pm独立验收与交付)已接通，[#1852 独立 Node 解绑](../pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付)已接通，Binding partial 仍缺；新 Client 不自动创建 B 策略，后续 Push 仍需现有显式 A/B 前提。合同与独立生产证明见 [PM04 任务](../pm/PM04/workers/client-binding-workspace.md)。

[#1835 全局 Client 删除](../pm/PM04/workers/client-delete-workspace.md#pm独立验收与交付)已接通网页明确身份/确认、bodyless DELETE与同库身份/全部Binding原子清理，真实范围含disabled；失败保目标及输入，不半删。其他身份/Binding、Draft、A/B和历史累计/周期/贡献水位/raw保留，无自动Push/F12/Task。PM独立正常Controller嵌入SPA/SQLite实证与同库重开已通过；原Compiler排除目标，原显式Push前旧身份仍可用，成功Push后拒绝而其他身份可用。真实CLI/UDS/Agent/官方Core运行，systemctl/busctl隔离宿主，不扩Bootstrap/宿主systemd/保全VM。唯一产品与Worker终态取1835/tracking830，不计完整Clients UI。

[已保存配置对确认 applied 的 Diff #1837](https://github.com/wcyws/xui/issues/1837) 已接通正常 Controller 同库 CompileFrozen→原 GetRevision→两层 Diff→bodyless GET→原 Xray 工作区。显示业务对象/字段与最终 JSON 的真实增删改及双方来源；身份仅改凭据、DraftVersion未变也可见。比较只读后端保存内容，保留网页未保存文本；无 applied 显式无法比较，历史缺失404/错Node409/真实编译失败500不伪无差异。中心确认不证明 Node当前现场。integrating PM17 独立亲验生产 executable嵌入 SPA/14migrations/SQLite、8次网页Diff与缺Draft纯读、历史重开原Frozen字节一致；基线由原F06/F08/SetAppliedRevision准备，无Node Apply，普通启动polling回环port9拒绝。合同/终验证据及生命周期回执入口见 [PM17任务](../pm/PM17/workers/draft-applied-diff.md#pm独立验收与交付)。历史列表/Document 恢复已由 #1849 接通，Profile、完整表单及直接历史部署仍缺。

[历史 Document 恢复 #1849](https://github.com/wcyws/xui/issues/1849) 已接通当前 Xray 工作区真实安全历史列表、明确选版/确认→仅 Frozen.Draft.Document 四组按原 F02 保存为当前 version+1 的新 Draft。列表/选择/取消/失败保本地文本，成功刷新保存出处并清旧校验/预览/Diff；身份/凭据/Binding、策略账本/不可变历史/applied保持，恢复零编译/revision/Task/SSH/Apply。后续原显式 Push 新冻结恢复 Document 与当前身份；缺入站/raw 管理认证/Profile 错误不自动修复。PM17 独立亲验正常 executable 嵌入 SPA/SQLite、真实保存/重开、原缺入站HTTP500、显式关联修正后的 Push→真实 SSH/SFTP/Agent/官方 Core 新 revision/current 认证确认；预备输入及隔离 system-manager 边界见 [任务终验](../pm/PM17/workers/revision-restore.md#pm独立验收与交付)。本能力不含直接历史 Task 部署、完整表单/Profile；产品/Role/资源最终事实取原 Issue 终包。

[Draft 网页工作区 #1797](https://github.com/wcyws/xui/issues/1797) 已由 integrating PM16 通过 [#1798](https://github.com/wcyws/xui/pull/1798) 交付：在 `/xray` 或 `/nodes/:nodeId/xray` 选择持久 Node，编辑 `inbounds/outbounds/core/raw_patch` 四组 typed JSON，显式保存、重读、校验并查看真实 Compiler 最终 JSON。raw patch 三态与大整数保真；未配置 Draft 不补默认，缺 Profile 的真实校验/编译错误保持失败。保存与预览不 Push、不推进 applied，最近 applied 标识也不证明新编辑已应用。历史列表/明确 Document 恢复已由 #1849 接通；[#1855 基础表单](../pm/PM16/workers/inbound-basic-form.md#实现与独立验收证据)已在同local文本上接已有两P0四字段，经原Save/重开/Compile与用户原显式Push使真实监听/默认路由改变。完整协议表单及直接历史部署仍未交；Client/Binding 新入口见上文。Draft 合同和独立生产浏览器证据见 [PM16 任务](../pm/PM16/workers/draft-workspace-ui.md#pm独立验收与交付)。

[网页 Push #1793](https://github.com/wcyws/xui/issues/1793) 已由 integrating PM16 通过 [#1794](https://github.com/wcyws/xui/pull/1794) 交付：在 `/deployments` 选择真实持久 Node，显式 Push 中心已保存配置，保留 202/queued Task ID，手动按该 ID 读取真实结果。只有后端 `succeeded/applied` 才显示应用完成；实际执行后丢回包的 `failed/unknown` 仍显示未知，不轮询、不自动重放、不解释 opaque payload。旧 rich history/mock 行为保留，production rich provider 仍 unavailable，独立 Push 区域不被遮挡。合同与独立浏览器证据见 [PM16 current](../pm/PM16/README.md)、[本次任务](../pm/PM16/workers/saved-config-push-ui.md#pm独立验收与交付)。

正常中心生产 Push 已由 [#1789/#1790](https://github.com/wcyws/xui/pull/1790) 闭合：HTTP → 本次同库冻结/编译/revision/匹配策略 → Task → SSH/SFTP → CLI/UDS/Agent/官方 Core → 本次整体结果 → 中心 applied。成功、真实 partial/恢复和 shutdown 收尾沿 [PM07 合同与证据](../pm/PM07/workers/center-push-1789.md#pm独立验收与终包)，不重做已交 Node 入口或内部 Apply 分支。

**本次 Push 丢回执后的有限运行确认已通过独立生产验收**。#1823 / PR #1824 接通同一连续 owner 只读 provider→snapshot/CLI/SSH/parser→PM07；只在本人整体成功 Apply 的有效连续窗口内证明当前 revision 与已执行限制后，Task 为 succeeded/applied 且中心推进 applied。当前 A/B（含 A 删除 handler）、no_members、正常周期延续已实证；到期未执行、文件失配、重启及仅恢复窗口仍 unknown，读取无 mutation。原回包/partial、旧五段、Task 九字段与 opaque payload 保持。完整门槛、PM 固定 head 验收及隔离 system-manager 边界见 [任务](../pm/PM09/workers/runtime-confirmation.md)。不扫描历史 unknown、不重放、不强制收敛所有 unknown。

Draft 工作区独立验收直接加载生产 executable 的嵌入 SPA，运行真实 Controller/migrations/SQLite/PM04/IR/Compiler；浏览器编辑进入最终 JSON，正常重开同库后保持，真实缺 Profile 失败及修正恢复、raw patch 保真均有证据。Node/Draft/Client/Binding 是明确预备输入，本次没有执行 Node Apply。前序网页 Push 证明另见其任务：真实 SSH/SFTP/CLI/UDS/Agent/官方 Core，systemctl/busctl 隔离宿主且 Node 配置/service 预备。两者不证明 Bootstrap、实际宿主 systemd、完整表单/Profile 或所有 UI。Client/Binding 独立验收同样使用真实嵌入 SPA/Controller/SQLite；只预备 Node、其未使用 SSH 凭据引用与显式 Draft/Core/API，Client/Binding 从本次网页入口创建。双节点保存/重读、同库进程重开、原 Compiler 两协议投影、真实 409/404/错误引用失败及显式修正恢复均有证据，Draft/Traffic/Task/revision 等状态不被改写；不证明 Node Apply、策略配置或 Bootstrap。SHA、请求数量和精确 Role/资源终态留在各终包，后继 fresh 核对。

[#1855 已有入站基础表单](../pm/PM16/workers/inbound-basic-form.md#实现与独立验收证据)已由integrating PM16接入原Xray工作区：真实Node/已有VLESS或Hysteria2选择，id/protocol只读，四字段提交到同local typed文本，经原Save/GET重开/Validate/Compile及原显式Push。JSON与非编辑字段/大数/absent/null/其他组保持，取消无写入，坏相关文本阻止编辑，缺引用保原值。PM独立正常Controller嵌入SPA/SQLite两P0保存重开编译、实际SQL500保输入及14表/Node/runtime保持通过；保存零SSH/Apply，原Push前旧VLESS监听路由A仍可用，成功后新监听路由B可用且旧监听关闭。预备合法身份/Binding/A-B与隔离system-manager边界及精确产品/Role/完整资源终态取任务/#1855；完整协议/transport/security表单仍缺。

[#1852 指定Node解除Client Binding](../pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付)已通过PM独立正常Controller嵌入SPA/SQLite和两真实官方Core亲验：真实选择双方并确认、cancel零请求、实际SQL500保输入，14张中心表只少一个Binding，身份/其他关联/Draft/applied/A-B/资格/全部历史和两Node raw/runtime保持。成功report和同DB进程页面重开一致，原Compiler仅该Node排除；原显式Push前旧认证仍可用，成功后目标拒绝而另一Node同身份/目标其他Client保持。解绑零Task/SSH/F12/Apply，disabled/空Binding也可解除。prepared输入及隔离system-manager范围、唯一产品PR和Role资源终态取任务/Issue1852；partial仍缺。

[#1831 / 产品PR #1832](https://github.com/wcyws/xui/pull/1832)已通过PM独立验收：现Nodes按需SSH读取四scope持久计数；显式准确Node A cycle/manual epoch同事务提交后，同一owner按当前A/最近B/本地到期实际施限。真实VLESS耗尽拒绝→reset后允许用户新连接恢复，disabled/expired仍拒；history/raw/B保留、后续计量继续，丢回执unknown不重发，已提交但执行失败收据经非零CLI/Task保留。正常Controller嵌入SPA显式操作、手动Task与显式刷新及失败保编辑已验。读取只证明持久记录，read_at不是采集新鲜度；自动周期/完整中心snapshot/持久同步监控仍后继。最小证据及隔离system-manager边界见 [PM10任务](../pm/PM10/workers/node-a-traffic.md#pm独立验收与交付)，精确merge/Role/ignored保全与normal回收事实留原Issue。

[#1827 / PR #1828](https://github.com/wcyws/xui/pull/1828)将Client真实B周期/历史与全部节点已入账贡献接入现有`/clients`：同库身份检查→原GetClientLedger→bodyless GET→独立账本面板/显式刷新，lossless int64、Usage空/零与空/零水位、历史解绑贡献及原来源时间保持。刷新/失败不清身份/Binding/B输入，迟到目标响应不覆盖；读侧不写库或触发采集/资格/Push/reset。持久同步/执行状态仍无provider，明确无法由此读取确认。完整合同及PM独立同Controller/migrations/SQLite/F11/嵌入SPA证明见[PM10任务](../pm/PM10/workers/client-traffic-read.md)，精确产品/Worker/资源终态在[#1827](https://github.com/wcyws/xui/issues/1827)，永久owner不变。

[#1829 / 产品 PR #1830](https://github.com/wcyws/xui/pull/1830)接通显式Client B周期reset：现Clients选定身份→bodyless HTTP202/真实Task→同库只清cycle→当前F12/SSH/CLI/UDS/Agent/官方Core→本次逐Node事实、手动Task读取和显式账本刷新。PM独立证明B耗尽拒绝→reset后新连接可用、disabled仍拒、中心history/水位/原时间/Node A/raw保留，迟报与duplicate仍按原入账合同；同步失败保已提交与其他Node结果，旧Task/取消不重放。真实嵌入SPA成功、缺策略与网络失败保编辑已验。Node A reset见#1831；自动周期和持久同步监控仍缺；完整合同及证据见 [PM10任务](../pm/PM10/workers/client-b-reset.md#pm独立验收与交付)，精确合并/Worker/资源终态在原Issue，永久owner不变。

| 能力 | 已交付结果与当前边界 | 合同与证据入口 |
|---|---|---|
| 网页 Node 管理入口 | #1817在原/nodes保留list/A并接通凭据与持久Node创建/选择、显式fresh SSH、首次自动记key或变化/legacy UI确认、再测、明确版本/API的Bootstrap及手动exact Task；PM独立正常嵌入SPA/同库重开/真实SSH换key/隔离Debian12 amd64 systemd安装已验，只有本次succeeded/completed称管理完成。迁移保旧key、同库CAS及pool generation已闭合；无完整CRUD、凭据同ID事件链、rich Task或自动Push | [PM02合同与证据](../pm/PM02/workers/node-onboarding.md#10-当前进展与证据入口) |
| Bootstrap 管理接管 | #1813接通已有Node/SSH→HTTP Task→固定公共发行自下载/校验→同源Agent配置/原身份与新counter→真实Core/Agent启动→fresh health/snapshot→managed终态；隔离Debian12 amd64真systemd及后续显式Push已验。源码私有、公共发行H/R分开；两架构构建、单架构实跑。[#1815](../pm/PM03/workers/bootstrap-cli-mode.md)补齐新CLI显式0755；v0.1.3同次真实HTTP验收已逐项核三项二进制0755/两配置0600和managed终态，原Push证明有效。无业务Draft/A/B自动生成，unknown不重放 | [PM03任务](../pm/PM03/workers/bootstrap-managed-node.md)、[公开发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.3) |
| Controller 与基础 API | 启动、SQLite、密钥/HTTPS、嵌入 SPA、Task 读写/列表/重试及 Dashboard 持久快照装配已有实现；不据此宣称所有 UI 流程可用 | [PM00](../pm/PM00/README.md) |
| 保存、读取、校验与编译 | 真实持久 Draft、绑定读取、typed 聚合、CompileNode、raw patch 保护与 Trace 已被 GET/PATCH/validate/compile 生产入口消费；保存不推进节点已应用状态，编译不保存 Draft | [PM17](../pm/PM17/README.md)、[PM04](../pm/PM04/README.md)、[PM05](../pm/PM05/README.md)、[PM06](../pm/PM06/README.md)、[校验装配 #1324](https://github.com/wcyws/xui/pull/1324) |
| 冻结版本与 Bundle | 同次 Frozen、不可变 NodeRevision 持久化/创建、纯 Bundle 组装、四字段 collection 及七字段匹配策略 Bundle/Node 持久接收已交付；版本创建、上传或策略落库不表示节点已应用 | [PM17](../pm/PM17/README.md)、[PM06](../pm/PM06/README.md)、[PM07](../pm/PM07/README.md)、[匹配策略 #1497](https://github.com/wcyws/xui/pull/1497) |
| Node Apply 生产入口与内部链 | `xnode deploy apply --json --bundle <absolute path>` 经真实 Agent/同库/实际 Core 运行既有检查、单配置应用、限制执行、策略/来源/记录及必要恢复；共享串行窗口，每请求 Previous=nil，失败保持真实阶段及部分报告并非零退出。正常中心 Push/整体回包确认已由 #1790 接入，丢回执有限确认已由 #1823 接入，缺证仍 unknown | [PM08 当前合同](../pm/PM08/README.md#生产入口与-pm07-消费)、[PM10](../pm/PM10/README.md)、[生产入口 #1782](https://github.com/wcyws/xui/pull/1782) |
| Web Draft、Push 与结果读取 | Xray 四组typed JSON、已有两P0基础四字段与已有VLESS/XHTTP27+唯一XMUX6完整表单共用local文本，原保存/重读/校验/编译预览、确认applied两层Diff、安全历史列表/明确Document恢复消费真实后端；Deployments消费真实Node list、POST Push和按ID GET Task。保存/预览不应用；202仅接受，成功/失败/unknown保持后端事实，无自动重放。其他完整protocol/transport/security/Profile、直接历史部署、rich日志/stream与刷新后恢复操作仍缺 | [PM16](../pm/PM16/README.md)、[XHTTP表单 #1861](../pm/PM16/workers/xhttp-inbound-form.md#pm-独立验收与交付)、[网页Push #1794](https://github.com/wcyws/xui/pull/1794) |
| 策略与贡献账本 | Node A 与全局用户 B 策略存储、全局 B 资格只读判定、匹配策略生成、Node A/入站/成员评估、可调用限制执行已有实现；真实 Core 单次采集、SQLite 累计出口、中心 lifetime 水位事务入账和账本/绑定读取已交付，生产资格同步由#1809接通，#1811显式A/B保存/同步已接，#1829显式Client B周期reset已接；Node A读取/reset由#1831接通，自动周期仍缺 | [PM10](../pm/PM10/README.md)、[事务入账 #1396](https://github.com/wcyws/xui/pull/1396)、[账本读取 #1400](https://github.com/wcyws/xui/pull/1400) |
| Snapshot 与贡献传输 | 五来源 collector、本机组合、结构化服务、版本化 command/CLI/parser、生产 Agent snapshot 注册、单节点 SSH 拉取与成功 traffic 入账已交付；Controller 默认 30 秒同库/共享 SSH 调度已装配。不能扩大为完整latest/history/applied、完整poll或Agent其他命令；traffic周期由#1805单独接通 | [PM01](../pm/PM01/README.md)、[PM09](../pm/PM09/README.md)、[Agent #1435](https://github.com/wcyws/xui/pull/1435)、[Controller 调度 #1459](https://github.com/wcyws/xui/pull/1459) |
| 证书与本机观察 | 真实候选证书文件安装/同库记录、内容读取/collector，以及 Linux/Core 本机指标已有实现；不等于完整签发、续签、重载或生产部署 | [PM12](../pm/PM12/README.md)、[PM09](../pm/PM09/README.md)、[证书安装证明边界](https://github.com/wcyws/xui/issues/1030#issuecomment-5750140819)、[Core 指标证明边界](https://github.com/wcyws/xui/issues/805#issuecomment-5749990541) |

#1779 的 PM 独立核心场景实际运行官方 Xray checker/process/proc/API、生产 RunAgent/CLI/Apply 和同库仓库；busctl/systemctl 受控以隔离宿主 daemon，Bundle/七字段策略是 fixture。因此证明 Node 入口及核心状态转换，不冒报完整 compiler、实际宿主 systemd 或中心编排。已有内部 Previous 仍要求原成功收据、连续独占且无 Core/config mutation、同库/同 boot 门槛；生产独立请求不缓存收据，前置拒绝可保旧配置却返回 unknown/空运行 ID。

以下含义在后续组合中保持，精确接口仍取上述 owner 合同：

- Draft GET 缺行可初始化，后续读取失败仍可能保留初始化；validate 只读、不初始化，缺 Draft 为 404。已有保存/校验/编译入口不重复派遣，校验成功不替代 Core/API/raw patch 检查或 Push。
- TrafficContributionSnapshot 由 PM10 唯一拥有，PM09 消费并拥有外层。node 两 total、client lifetime、Node cycle 与中心 B cycle 分开；逐行 UpdatedAt 是持久写入时间，不证明在线/新鲜/完整。正常空、缺 node 及已解绑累计不伪装 ready 或确认零用量。
- 中心按同 nodeID+ClientID 的 lifetime 高水位计新增；旧/重复累计不倒退或重加，不按 boot/revision/新绑定另开账。B reset 保留 lifetime/raw/水位，迟报新增按中心收到时间计入当前周期；90 秒 readiness 不能丢弃未入账累计。Relay managed service identity 不进入普通 client maps，完整 Relay 计量仍未证明。
- 四字段显式 collection 业务保留，完整限制读侧拒绝缺字段；限制 Plan/动作完成、正 PID、阶段成功均不等于整体 ready、当前候选仍在运行或中心已应用确认。证书文件对与 SQLite 不是跨介质原子提交，安装记录也不证明签发/重载成功。

## 尚未闭合的主链

这些是当前产品缺口，不是自动派遣队列。恢复项目后按 [PRODUCT](PRODUCT.md)、[纵向交付阶段](DELIVERY_STAGES.md)、真实代码与 owner 合同判断可验收结果。

1. **有限确认之外的 unknown**：#1823 已闭合本次 Push 在有效连续 owner 窗口内的运行及当前限制确认；旧持久行、重启/恢复窗口、失效或当前限制未执行仍不能补原 Push。不扫描历史 Task、不自动重放，不把这些 unknown 作为本题未交债。门槛与证据见 [PM09 任务](../pm/PM09/workers/runtime-confirmation.md)。
2. **Agent其他命令**：#1813已闭合同源canonical配置writer、production health与Bootstrap真实安装启动。已观察inactive返回成功查询的unhealthy，取消/无法执行/Stats协议失败仍保partial+error；管理成功不证明业务revision/限制Complete。cert/cleanup/reset、配置重载等其余目标仍按 [API 合同](../catalog/API_COMMANDS.md)、[PM01](../pm/PM01/README.md)处理。
3. **资格同步与策略入口**：#1805已闭合实际Core/source/API/maps配对、Agent连续计量与当前限制执行；跨节点F11→F12资格同步由#1809接通；显式A/B setter与管理入口由#1811接通；#1829显式Client B reset已接，Node A读取/reset由#1831接通，自动周期仍后继。离线节点只执行最近收到资格，不表示中心B新变化已及时到达；生产成功贡献轮询现触发实际同步；策略编辑及显式Client B reset复用当前同owner语义；离线目标保真实未知，不因中心提交宣称已执行。见[PM10](../pm/PM10/README.md)。
4. **其余编辑与展示**：Draft四组typed JSON、已有两P0基础四字段和已有VLESS/XHTTP27+唯一XMUX6完整表单/原保存重读校验Compile、确认applied两层Diff、安全历史列表/明确 Document 新保存恢复及网页 Push/单 Task 手动读取已交。Client/Binding 的全局列表/明确选择、创建、按 ID 读取、[#1833 四字段身份编辑](../pm/PM04/workers/client-identity-update.md#pm独立验收与交付)、[#1835 全局身份及全部Binding原子删除](../pm/PM04/workers/client-delete-workspace.md#pm独立验收与交付)、[#1852 独立Node解绑](../pm/PM04/workers/client-unassign-workspace.md#pm独立验收与交付)与完整关联保存/编译消费已接通，B策略入口及真实B周期/历史/全部节点贡献只读展示见#1811/#1827；完整协议表单、Binding partial、持久同步/执行展示、自动周期管理、直接历史部署、rich 日志/stream 与真实 Profile 来源仍缺；缺 Profile 保留真实解析错误。完整 snapshot latest/history/applied 与相应展示仍有缺口，见 [PM16](../pm/PM16/README.md)、[PM17](../pm/PM17/README.md)、[PM09](../pm/PM09/README.md)及各 UI owner。

旧 Function/points 覆盖数是固定基线的实现估算，不是用户流程完成率；按需查 [进度基线](PROGRESS_2026-09-13.md)与[历史索引](../archive/README.md)，本页不沿用旧百分比描述当前交付。

## 协作与保全

Zcode 协作取 [唯一协议](ZCODE_COLLABORATION.md)。本轮#1811显式策略入口包含composition、生命周期、并发和enforcement，留Codex主线；公开队列在自然规划/收口核对，无独立低风险产品包，不拆source getter/mock/fixture填队列。后续恢复按实际范围 fresh 核公开状态和独立结果价值，不把本轮 `none` 或旧 Reserve 观察当未来结论；不填队列或等待异步结果。

资源保全与任务是否结束分开处理；恢复角色不授权回收或改变这些资源：

- [#1498](https://github.com/wcyws/xui/issues/1498)资源待项仍 OPEN。既有证据记录：旧 PM managed artifact 已归档，但 clean detached `bbb43709` 目录/Git 登记仍在；hysteria-consumer 的 attachment `01a0e685-60d9-7681-a30c-a5a8baf8b206` 已由 native 工具归档，`8b90087e` 目录/Git 登记及 local 分支当时仍在、远端已删。后续 chat 未取得旧 artifact identity，未完成物理回收；不能把归档等同目录消失，也不 shell 强删或复用归档树。实际残留使用前核验，不阻塞产品。
- c002 曾缺失，已从完整校验归档恢复；保留其锁、原 HEAD/ref、完整归档及旧 bundle 校验材料，不改写为目录始终存在。PM17 六个 preservation refs、旧 stack/#222/#223、role-probe、共享 `.local/`、历史 native 树、指定保留 PM 树与明确 heads 继续保全。精确资源见[既有保全证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)和[最近终包](https://github.com/wcyws/xui/issues/1769#issuecomment-5950342086)。
- 该终包记录的四个无 PR head 为指定保留的 Zcode docs-mirror 与 PM17 F21/F22/F23；历史远端 head/PR 数量不作 live 常量。共享根 `/work/xui` 不回收；本地 main 名曾被旧归档 managed 树占用，不覆盖/删除旧树取名，任何更新前先核实际归属和未提交成果。

逐轮提交/tree/blob、取版回执、模型/session、验收日志与已完成 Role 生命周期按[现有历史索引](../archive/README.md)定位，不进入通用启动链。9月文档专项的范围与验证分别见 [#1303/#1304](https://github.com/wcyws/xui/issues/1303)、[#1297 最终回执](https://github.com/wcyws/xui/issues/1297)及[审查索引](REVIEW_PROGRESS.md)；旧待办不作为新派遣授权。
