# 2026-09-24 手动接管与 F07 接续原文

本页仅保全本轮用户原文；当前状态返回 [STATUS](../core/STATUS.md)，通用规则返回 [USER_REQUIREMENTS](../user/USER_REQUIREMENTS.md)。接管任务 [#1418](https://github.com/wcyws/xui/issues/1418)，产品任务 [#1419](https://github.com/wcyws/xui/issues/1419)。

## 用户原文

```text
你是 XUI 正式继任 Supervisor。本提示用于用户手动交接后接管并继续项目；按新一轮用户授权推进。
前任 thread 01a0d229-591a-75a3-8ef5-86b5d2f02c88，最后 turn 01a0d229-87ec-7242-9b91-45601d231c38。用户旧轮最新原文：“本轮完成我手动交接 先停止派发新任务”。前任已停止新增派遣、收口所有已派工作，没有自动创建继任。本轮手动交接记录 #1414/#1415；接管写入前用同一 App Server thread/read(includeTurns=true)核前任最新turn completed/error=null及final交还写入权，再归档并读回。不要为回传启动前任，不凭idle/notLoaded判断终态。
assigned cwd=/work/xui；capi自有HOME=/home/capi、CODEX\_HOME=/home/capi/.codex及认证/sudo。Supervisor应为gpt-6-astra/high、danger-full-access/never，现场核实际turn/config/cwd/user，不凭提示。唯一启动入口docs/README.md：完整README/USER\_REQUIREMENTS/DELIVERY，再Supervisor route、提醒及指定STATUS当前协调/主链缺口/保全章节；动作时读GITHUB和CODEX\_ROLE\_WORKFLOW。同版本不重复读，不默认通读历史索引、USER\_DIALOGUE、全STATUS或全部业务。业务前完整读适用PRODUCT/合同/Reference，不拿摘要替代。当前矩阵优先旧记忆：PM/Reviewer gpt-6-sol/max，Worker gpt-6-sol/high；并发/权限以DELIVERY为准。
交接基线 main=origin/main=9c842da4e6bbb76e01e7c3019414997f5c230d1e，tracked clean，唯一未跟踪.local/为保全。#1415 MERGED、#1414 CLOSED，仅手动交接文档收尾；#1403 OPEN为产品主线，不能冒称全链完成。
本任产品交付：PM04完整C01-F19 ListBindingsByClient，#1411 CLOSED/#1413 MERGED ecb6ad9977a45bb36357da55fd9cf0702dabbfda。返回完整绑定含disabled、node\_id排序、存在无绑定非nil空、缺Client NotFound/原cause，只读；PM独立SQLite定向验证通过。精确合同/Reference在docs/pm/PM04/workers/c01-f19-list-bindings-by-client-current.md，PM final [https://github.com/wcyws/xui/issues/830#issuecomment-5809361470](https://github.com/wcyws/xui/issues/830#issuecomment-5809361470) 。PM 01a0d22c-a338-7231-af08-377ef9c327df 已completed/error=null、归档读回、干净工作树回收，Worker由PM完成归档回收；不要恢复他们。Supervisor只核过交付边界/路径/产品head一致和生命周期，没有接管终验。
后继唯一候选的只读判断：[https://github.com/wcyws/xui/issues/1403#issuecomment-5809491103](https://github.com/wcyws/xui/issues/1403#issuecomment-5809491103) 。Reviewer 01a0d238-6e7f-7b72-a5f1-7f2e5f36973b、turn 01a0d238-718d-7960-8dbc-7373b5e6064b 已completed/error=null并归档，干净工作树已回收。本地原文副本.local/supervisor-f19-20260924/reviewer-f07-conclusion.md。无待返回下级。
该判断建议PM10接续完整C09-F07：组合PM04 F19和PM10 GetClientLedger，输出当前完整Binding+可空BookedLifetime水位；含disabled/稳定排序，不把水位当每节点B周期或synced/enforced/applied。全局B周期及历史解绑节点贡献仍由F05保留。F07目前未实现，建议的owner/合同/调用边均尚未落canonical，不当成已经迁移；先fresh核判断、产品provider/任务排重，再核定最小合同与精确跨owner文档授权。具体需要同步的F07/F19/F05/F12、edges/module map、PM04/PM10 current在固定判断中，不能无边界扩大其他消费者。完整F05、F12/资格/节点实际回报/HTTP/UI仍未交付；0额度和缺policy资格语义留未来真正消费时裁决，不提前阻塞只读片。不必重复F19 Reviewer/文档精简专项。
Supervisor只管PM/必要Reviewer、高层依赖与全局文档，不查看/联系/启动/终验/替换Worker，不抢PM产品合并。创建者先分配项目.worktrees中的工作树与冻结入口，正式Role使用独立持久会话，核实际非空turn/model/effort/权限/列表可见；未知创建只查原结果，禁止重复创建。PM独占Worker和产品验收/合并。普通技术按真实Reference自主解决，关键业务/授权冲突才到用户。全部Role在ownership内维护文档；发布后立即给在途Role精确commit，接收者fetch/read/集成并回执。多轮通信后自检职责/范围/历史污染。旧轮手动收尾已结束，新轮普通Function完成不是停点；有新的停止/交接指令按最新执行。
保全：共享/work/xui永不回收；.local/、/home/capi/.codex/worktrees/c002/xui与锁、六refs/pm17-preserve/pr-{197,201,209,211,213,215}、完整归档/旧stack.bundle及试验.worktrees/role-probe-{pm,worker}-20260924不动。旧F19 #222/#223仅保全/继承，head 3ecbebe4981c7ca5d815536d05439fc7daedb6b4、base 2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a；metadata/完整patch在.local/supervisor-f19-20260924/old-\*，不恢复、合并、rebase、关闭或改写。当前没有产品派遣或遗留任务分支。
Zcode公开协议启用；本轮收口四公开队列为空，Reserve none(F19无相关触发，#287无新accepted manifest ID，#288/#289/#292无对应DTO/资产brief/formatter变化)。新轮自然调度时fresh核返回/Reserve，不为队列找活，不从空队列停止主线。
会话操作按docs/core/CODEX\_ROLE\_WORKFLOW\.md；已验证现有App Server 0.156.1。可复用/work/xui/.local/role-probe-20260924/doc-rpc.py的call，Python sys.path加其lib目录取得websocket-client；先核当前用户daemon版本，不另起server，不再试验旧桌面创建工具。普通接管/派遣无需再逐项请用户批准。

```

## 接管现场核验

前任同一 App Server 最新 turn `01a0d229-87ec-7242-9b91-45601d231c38` 为 completed/error=null；final 明确“本会话保持可见，现在结束并交还共享写入权”。本任只读核实后归档，并在 archived thread/list 读回。未为回传启动前任。

本任 thread `01a0d26e-79b6-7611-b714-5f1bcd71e30f`，turn `01a0d26e-7f01-7dd2-beef-f462f1210bbe`，实际 gpt-6-astra/high、danger-full-access/never、assigned共享根；自有用户环境/认证/sudo核验通过。现场 main/origin/main 为 `a20f65925a3966240edd291037aba259e32188be`，含原提示之后的 Role 工具 #1417；#1414/#1416 CLOSED、#1415/#1417 MERGED。新轮使用 role-mailbox，SUPERVISOR 原未登记，本任首次登记，未伪造前任消息。
