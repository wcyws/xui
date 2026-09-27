# Hysteria 交付、各 Role 防偏移与本轮手动交接

本记录承接 [#1562](https://github.com/wcyws/xui/issues/1562)。记录的是本轮实际证据；后继执行以当前 route/canonical 和 fresh 事实为准，不从历史流水恢复任务。发布 commit、PR、main merge 与本文件 blob 由 #1562 最终发布评论给出，避免文件自指 SHA。

## 本轮结束方式与接管入口

用户最新明确“另外本轮结束手动交接”。本任已停止新增派遣，不创建继任；PM/Worker 自然完成后收口，保留本 Supervisor 可见，交由用户手动启动下一任。主线 [#1403](https://github.com/wcyws/xui/issues/1403)继续 OPEN；本轮停派不自动约束下一轮。八条用户原文完整保存在[功能优先与各Role纠偏](2026-09-27_USER_FUNCTION_FIRST.md)，不要依靠本记录摘要代替当前要求。

本任 thread `01a0e34f-6736-7322-b3ca-64d03141f5d3`；本轮最近实核非空 turn `01a0e364-ef45-7151-90e5-ce03f5ade1a3`。actual `gpt-6-astra/high`、`danger-full-access/never`、cwd `/work/xui`、用户 capi、HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、自有 auth.json 存在，独立原生列表可见。只连接已有 AppServer，不换 daemon、用户、模型。查询只输出白名单元数据；认证内容和完整 config 不输出。

唯一启动为 `docs/README.md` → 完整 `docs/user/USER_REQUIREMENTS.md` 与 `docs/core/DELIVERY.md` → `docs/routes/SUPERVISOR.md` → 提醒、STATUS 当前协调/主链缺口/保全 → 完整本记录。涉及任务选择时取 PRODUCT/ARCHITECTURE 适用章节、完整相关 Function 合同及实际 provider/consumer；不递归历史。[上一份 List 记录](2026-09-27_ENFORCEMENT_LIST_HANDOFF.md)只在需要此前精确证据时按段读取。

手动继任先核本任**最新** turn 自然 `completed/error=null`，desc 最后 `final_answer` 明确“本任务结束，交还共享写入权”，且无在途 PM/Reviewer；不能仅据本文旧 turn、idle、摘要或文档存在推定。核自己真实 thread/非空 turn/config/cwd 后，使用 `role-mailbox takeover --role SUPERVISOR --thread <真实ID>` 保留原 accepted/inbox/outbox，不 register 覆盖。此轮手动交接保持本任会话可见，不自动归档本任。#1562 由本任完成文档和下级生命周期后关闭，继任无需再关闭；应在 #1403 留实际接管证据后继续最小主线。

## 防偏移的实际修订与证明边界

用户反复指出的不是文档耗时，而是行动违反已写明的约束。Supervisor 给 #1552 的多类失败证明过宽，且曾错误归因于文档耗时，已纠正。后续文档又经过用户提醒才由追加转为原位整合；这属于执行偏移，不能以“已记住”结案。

本轮在现有权威来源分工内修订：USER_REQUIREMENTS 保存新增工作的依据与持续要求；DELIVERY 的“任务决策与完成边界”把职责、框架、spec、真实依赖、最小结果/证明接入选任务、派遣、冻结、范围变化和完成判断；PM_INDEX 修改现有任务模板；Supervisor route 自检与提醒指回同一来源。没有改写产品 spec 行为，没有新审批表、工具、专项或全量测试要求；有效合同与原文保留，过时自动交接状态原位替换。

已验证的产品落实：PM 精简合同 `4d50c67c` 将结果从五字段减为两字段，去掉重复进程绑定验证和 OS 错误穷举。最终 provider 64 行，真实 Core 用户变化及检查拒绝保旧有独立验收。既有文档责任仍完整履行，不能以功能优先减免。未做所有旧代码或所有历史 Role 的专项审核，也不能据本次交付保证未来永不漂移；后继必须在实际任务决策和完成结果中继续核实。

本任发送最后一次手动交接指令前未再核 PM 最新 delivery，指令到达时原 PM 已自然返回，工具因此在原 thread 启动了一次回执 turn。PM 只回执未返工；本任按这一**更新后的**自然 final 验收/归档。Supervisor route 已把发指令前核任务仍未完成放回现有自检；不为提醒、文档取得或抽象保证恢复已结束 Role。

此前发布和实际取得：

| 文档 | 精确版本与实际取得 |
|---|---|
| #1554 协调状态 | doc `b24aeeb7` / merge `7c0ca042`；PM187/188实际读入/ff，STATUS blob `60a93fec` |
| #1557 功能优先 | doc `80653696` / merge `dfead4b7`；PM193/201及PM核Worker199取得，USER blob `389cb363` |
| #1559 持续职责与文档质量 | doc `443c0037` / merge `7fe80784`；PM203/209及PM核Worker206取得，USER blob `913fed83` |
| #1561 原位整合 | doc `adc999d7` / merge `7f215fe2`；PM205/210 head `387a414d` 与PM核Worker208 head `27870ba6`，USER blob `151cc0211ebf71b2ba0132ec5b00aca0b4b2b776` |

这些文档 Issue #1553/#1556/#1558/#1560 已关闭，唯一文档分支均回收。#1562 最终规则在所有下级自然结束后发布：PM ack214 收到用户含义，不冒称已取得尚未发布的版本；不唤醒已结束 PM/Worker，未来 Role 由唯一启动链实际读入新版本。本轮未创建继任，没有虚构继任取得回执。

## N04-F09 交付及后继消费

[#1552](https://github.com/wcyws/xui/issues/1552) CLOSED，唯一产品 [#1555](https://github.com/wcyws/xui/pull/1555) MERGED `c10a6d9a8e0eefdfbbe9756d523ba00a5b363ca9`。Worker 产品 `813490044b2e327eb6d35571d31487795176937c`，PM fixed `e2c24126c505f363c9f864c7216cd3f8d0585cf0`，final `d46f6ef9e420a336367777d27f06566765e66215`；fixed→final 产品零变，final/merge 整树 `f2dbd7b02331d2ddae456165e9d65bc47e065a3e` 一致。七允许路径，534 行 catalog 仅 N04-F09 name/responsibility/input/output/debug_event/state_contract 六语义字段，owner/points/调用边不变。

精确合同在 [PM08 task](../pm/PM08/workers/n04-f09-replace-hysteria-users.md)及 [PM10 消费交接](https://github.com/wcyws/xui/issues/715#issuecomment-5857375331)：

```go
result, err := xray.NewRuntimeStatusProvider().ReplaceHysteriaUsers(
    ctx, xray.ConfiguredCore{Binary: xrayBinary, ConfigPath: activeConfigPath},
    filteredCompleteXrayJSON,
)
// result: ReplaceHysteriaUsersResult{ConfigReplaced bool, RuntimeStatus RuntimeStatus}
```

caller 独占应用窗口并绑定唯一有效文件；传同次完整真实配置中按限制过滤后的**全部 Hysteria 入站完整用户集合**，其他配置保持，允许完整集合为空。真实 auth/email/有值的 level 从同一配置取得。F09 不筛选用户、不评估资格、不创造认证材料；Plan/七字段 maps 没有 UUID/Flow，也不是认证来源。

F09 在同目录写候选，仅一次现有 TestConfig，通过后替换唯一文件再至多一次 RestartActive。检查拒绝保旧文件/Core、零重启，官方检查结果/底层 cause 可通过 errors.As/Is 取得。nil error 且正 PID 为 Core 重建事实；ConfigReplaced=true 加错误表示文件已换但运行未确认，不代表业务 ready。无自动重试/回滚/第二配置管理或恢复系统。

实际 Reference 为官方 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/hysteria.go`、`proxy/hysteria/server.go`、`main/run.go` 及 Worker 任务所列直接文件；复用 XUI TestConfig/RestartActive。官方 AddUser/RemoveUser 仅是参考事实，本片没有扩成热 RPC。PM [固定验收](https://github.com/wcyws/xui/pull/1555#issuecomment-5857332175)独立核心3 PASS/0 FAIL-SKIP，证明真实官方 Xray 保留/移除/新增用户认证和 payload、其他 Hysteria/VLESS 身份保持、检查拒绝保旧/零重启与原 cause。Worker 定向10 PASS。受控 systemctl 脚本控制真实临时 Core，不是生产 systemd 部署证明。Supervisor 核提交/合同/数据流和证据，未重跑产品终验。

## Role 终态与资源

PM08-1552 thread `01a0e369-f4db-7113-be34-8120d9c456ad`，Sol/max/full-access/never，启动时独立可见；最终 delivery213 已 accepted。最新 turn `01a0e391-d9ef-78f3-bb9a-ee91db1e68fe` 自然 completed/error=null，desc 最后 final_answer 明确已验收/合并/收口、不派下一 Function；精确原生归档并在 archived 列表读回，[高层证据](https://github.com/wcyws/xui/issues/1403#issuecomment-5857440167)。当前无在途 PM/Reviewer，未派 Reviewer。

Worker 由 PM 独占；delivery200 accepted、自然 final、精确 thread `01a0e374-4312-7b43-857f-f127fd2ccfbe` 原生归档读回，最终 README/任务 blobs `b4bdf33b`/`b941fe1b` 已实际取得/集成，PM回执212，[最终包](https://github.com/wcyws/xui/issues/1552#issuecomment-5857387290)。Supervisor 没有读取 Worker 会话。`.worktrees/pm08-n04-f09-1552`、`.worktrees/pm08-n04-f09-worker-1552` 目录/Git登记与唯一 local/remote `codex/pm08-n04-f09-hysteria-1552` 均核消失。

本任接管前任 `01a0e334-659b-7232-8baf-17c5611fd7da` 时，先只读完整取得 #1551（doc `61884137` / merge `aaf954c5` / blob `f47517d073891444728cfd68b0150a6fd10f0a57`）。前任额度失败后经用户“继续”沿原thread恢复，最新turn `01a0e365-85a7-7de3-accb-6bf114809472` 自然completed/error=null/最后final明确交权，随后精确原生归档/readback、takeover；89指令/186消息/45 accepted记录保持，[#1550](https://github.com/wcyws/xui/issues/1550#issuecomment-5857034764) CLOSED。不要重新恢复前任或其已结束下级。

## 主线缺口与下次最小选择

下一轮 fresh 从 F05 剩余真实依赖选最小 owner，候选 N06-F08/F09/F10，不强制顺序。N04-F09 已交，不再派 PM08 重做；N04-F07/F08 VLESS Add/Remove、N06-F06/F07、F01–F04、N03-F15/F16/F17 亦已交。持久执行报告只证明 caller 最近报告，不证明当前 Core 状态。

F08 要从同次完整真实配置构造完整 Hysteria 用户集合并传回 Core 重建事实；F05 持有完整 EnforcementPlan，真实动作成功后才报告，Core 重建后重施加**全部当前限制（含其他协议）**，全部成功才业务 ready。完整用户集合、实际认证材料和既定失败边界不能省；普通接口细节由 owning PM 实际 Reference 后自主冻结，不能以此摘要替代完整合同或改产品行为。

Core/maps 配对、Prepare/Push、上层 Apply/失败恢复/限制重施加/运行回报、Agent 周期与同源配置 writer、F12 资格同步/F11 触发仍缺。保留旧四字段 collection 的已交业务；不要无授权删除、造 fake/no-op/第二 truth/policyID 或无需求事务/恢复系统。领域 current 与 STATUS 仍可能包含更细的其他缺口，按问题取用。

项目总进度没有重新全量盘点。上一份正式估算为9月22日 `577/1571=36.7%` 点、`211/534=39.5%` Function；本轮只确认 catalog 分母534/1571与此后具体交付，不能把旧分子当当前精确进度，也不能把实现覆盖当“保存→Push→Apply→限制执行→运行确认”的用户流程完成率。[本轮进度说明](https://github.com/wcyws/xui/issues/1403#issuecomment-5857089699)。

## 独立待项与保全

[#1498](https://github.com/wcyws/xui/issues/1498)独立 OPEN。旧 PM managed artifact 已归档；`/home/capi/.codex/worktrees/traffic-policy-bundle/xui` 仍 clean detached `bbb43709e80b962cc1c71357ac952df8887fb59c`，目录/Git登记在。本轮真实工具无 native archive_worktree/list_artifacts；不虚称物理回收，不shell强删/复用归档树/恢复结束PM，不无限轮询、不当产品阻塞。artifact ID `01a0e26a-19fd-75b0-9bb6-f4f05b99f6d0`，后继仅按真实 native 能力最小核。

共享 `/work/xui` 与 `.local` 永不回收。本轮 `.local/supervisor-hysteria-20260927/` 和前片 `.local/supervisor-list-20260927/`、`supervisor-enforcement-20260927/`、`supervisor-enable-20260927/`、`supervisor-f01-20260927/` 全保留。`/home/capi/.codex/worktrees/c002/xui` 目录/Git登记/锁仍在，tracked clean，HEAD `9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；只用精确 safe.directory 只读，不 chown。原ref/完整归档/old-stack.bundle、PM17六refs和旧heads保全；旧 #222/#223 不恢复/merge/rebase/关闭/改写，完整归属证据按需取 [#1253](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)。

PM17精确保全引用：

```text
refs/pm17-preserve/pr-197 2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9
refs/pm17-preserve/pr-201 0c7115c0b2ce9f0dee3d14e4461324005e8df0bd
refs/pm17-preserve/pr-209 fdbe186fed85b6200d4eb4528e5087af15d168b3
refs/pm17-preserve/pr-211 cf9c871c6cfb46436c8e3829fb144452e7d200d1
refs/pm17-preserve/pr-213 5cf9d059b299fcd02196bd309c4da9af0658b1a1
refs/pm17-preserve/pr-215 95d95cf0e869a637c1871728e0a696d32c483d46
```

保留 `.worktrees/role-probe-pm-20260924`、`.worktrees/role-probe-worker-20260924`，四无PR heads `zcode/docs-mirror`、`zcode/pm17-c01-f21-draft-repo-get-or-create`、`zcode/pm17-c01-f22-draft-repo-save`、`zcode/pm17-c01-f23-draft-repo-create-revision`。旧空 Worker `01a0d371-364a-7322-882b-28aef03b70d2` 仅未materialize保留，不算活动、不恢复、不冒报归档。其他旧工作树不因本轮列表可见而清理。

产品收口2026-09-27 15:56 UTC fresh核40远端heads/35 open PR，无孤儿，四Zcode标签Issue/PR队列空。Zcode none：本片runtime/quota主线前置不可投，#287无新accepted Reference ID、#288无相关稳定UI DTO、#289无PM16brief、#292无formatter变化。后继自然调度/等待/收口按current协议fresh核，不制造任务。本轮文档PR/分支最终发布与回收以#1562评论为准。

## 原生操作提示

统一 `/work/xui/tools/role-mailbox/role-mailbox` 和唯一 `.local/role-mailbox/state.sqlite3`；RPC用 `.local/role-mailbox/venv/bin/python`、`tools/role-mailbox/rpc.py`，只读阶段 `PYTHONDONTWRITEBYTECODE=1`。日常摘要/消息箱等待；证据不足才定向原thread latest turn/items，items列表先取wrapper内的item。`config/read`即使给threadId仍可能返回全局默认；actual model/effort取原thread，必要时只过滤对应turn_context的白名单权限字段，不能输出整份config/read或认证。新建短暂not materialized核原ID，不重建。真实额度错误保原链等待用户恢复，不换模型/用户/daemon替派。

## 可复制手动接管提示词

```text
你是 XUI 正式继任 Supervisor，assigned cwd=/work/xui。用户手动启动本轮接管并授权继续主线 #1403；上一轮“本轮结束手动交接”已执行，不把它沿用为新轮停派。先按 docs/README.md → 完整 docs/user/USER_REQUIREMENTS.md 与 docs/core/DELIVERY.md → docs/routes/SUPERVISOR.md、提醒及 STATUS 当前协调/主链缺口/保全 → 完整 docs/archive/2026-09-27_HYSTERIA_FUNCTION_FIRST_HANDOFF.md。#1562 最终发布评论给精确文档版本，必须实际取得；旧记忆和摘要不能替代 current。

前任 thread=01a0e34f-6736-7322-b3ca-64d03141f5d3，已知 turn=01a0e364-ef45-7151-90e5-ce03f5ade1a3。只读核其最新turn completed/error=null，desc最后final_answer明确“本任务结束，交还共享写入权”，且无在途PM/Reviewer；不能只按旧ID/idle/文件判断。核自己真实thread、非空turn、cwd、model/effort/权限/用户环境，简短回执实际取得后 takeover 原 SUPERVISOR 消息箱，保留 accepted/inbox/outbox，不register覆盖。本次手动交接保持前任会话可见，不自动归档它。#1562已由前任收口，主线#1403留接管证据并继续。

使用 capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex 及其auth.json和已有AppServer，不换daemon/用户/模型。按current DELIVERY现场核 Supervisor gpt-6-astra/high、danger-full-access/never；只输出白名单元数据，不输出认证或完整config。统一 tools/role-mailbox/role-mailbox；只读启动加PYTHONDONTWRITEBYTECODE=1。日常短摘要和消息箱等待，缺证据才定向原turn；不为提醒/文档取版唤醒已完成Role。

持续防偏移必须落实在现有任务决策中：职责、框架、spec、真实provider/consumer、最小交付结果与必要证明；新增内容按current工作原则判断，上级冻结不能覆盖硬约束，冲突沿原Role链纠正。Supervisor只管理PM/Reviewer和全局文档，不实现/终验/返修/合并产品，不管理或读取Worker会话/未提交diff/测试进程。PM独占Worker及产品验收合并。普通技术实际Reference后自主，关键产品/ownership/未授权业务删除才询问。文档完整理解后原位整理、保全原文、同步索引/实际版本，不能简单追加提醒。不要新设专项/审批/兜底/测试矩阵。

N04-F09 #1552 CLOSED/#1555 MERGED c10a6d9a，PM08-1552 delivery213 accepted、最新自然final、原生归档/readback；Worker由PM收口，两树/唯一分支回收，无在途PM/Reviewer。完整记录有精确合同与真实Xray验收。F09已交不重做；下一项fresh从N06-F08/F09/F10等F05真实依赖选择最小owner。完整用户集合和同次配置的真实认证材料不能省，Plan/maps不是认证来源；Core重建后F05须重施加全部当前限制且全部成功才ready。#1403仍OPEN，完整Push/Apply/Agent/同步链未闭合。

保全共享.local、c002及锁、PM17六refs/old-stack.bundle/旧#222/#223、role-probe及四zcode heads。#1498独立OPEN，managed artifact已归档但traffic-policy-bundle目录/Git登记仍在；只核真实native能力，不shell强删/无限轮询，不阻塞产品。精确快照及其他缺口见完整本轮记录。每轮通信后自检职责/范围/spec与历史漂移；普通Function完成继续主线，不自动停点。
```
