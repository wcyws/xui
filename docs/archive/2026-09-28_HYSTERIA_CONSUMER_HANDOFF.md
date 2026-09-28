# Hysteria 消费者与本轮手动交接

本记录归 [#1567](https://github.com/wcyws/xui/issues/1567)。PM已自然返回、验收及归档；本文记录实际完成边界，发布commit/main merge/blob由本Issue最终评论给出。接管仍须核本任最新自然final明确交权，不能只据本文判断。

## 用户原文与本轮边界

用户在本轮明确：

> PM自然停止后我手动交接

Supervisor 停止新增 Function/PM/Reviewer 派遣，不创建继任；PM10 #1564 已完成已授权任务及其唯一 Worker 链并自然返回，本任收口。不会因手动交接截断本任务，也不为最终全局交接版本唤醒已结束 Role。保留本 Supervisor 可见，随后由用户手动启动下一任。此停派只约束本轮。

## 本轮已核事实

- 本任 Supervisor `01a0e590-6ab1-7fd0-92c3-86966202b93e`，本轮 turn `01a0e590-6cb4-7ee0-8110-48f27a1d8161`；actual Astra/high、danger-full-access/never、capi 自有环境、cwd `/work/xui`。已读完整 current 启动链与[前任完整记录](2026-09-27_HYSTERIA_FUNCTION_FIRST_HANDOFF.md)，实际交接 blob `70136d4d15db80901bfbaa953f52c955b9905702` 与 #1562 发布一致。
- 前任最新 turn 自然 completed/error=null/最后 final 明确交权，27 个直属历史 Role accepted、未归档 PM/Reviewer 为零后 takeover；前任仍可见，[接管证据](https://github.com/wcyws/xui/issues/1403#issuecomment-5861610703)。未恢复旧 Role 或重做 N04-F09。
- 本片 [PM10 N06-F08 #1564](https://github.com/wcyws/xui/issues/1564)，thread `01a0e595-f2e0-7663-bf0c-22fc96502cde`、Sol/max；native managed assigned cwd `/home/capi/.codex/worktrees/hysteria-consumer/xui`，唯一分支 `codex/pm10-n06-f08-hysteria-1564`。PM独占产品/Worker，Supervisor未读取Worker会话或实施产品终验。
- 原 PM turn `01a0e595-f707-79f3-80ab-7948687d0073` 因 `stream disconnected before completion: The model relay timed out after dispatch` failed；不是额度或产品失败。统一 send 对 systemError 在发送前拒绝后，只对原 thread resume/turn-start，恢复 turn `01a0e5b2-f9be-7d80-b5ef-c17c1df06f10`，模型/权限/任务保持。恢复后重复启动读取和错误工具路径已沿原 PM 纠正；回执218仅证明理解，落实仍须冻结与交付证据，不用提醒结案。
- [#1566](https://github.com/wcyws/xui/pull/1566) 已合并，doc `7198ad12`、merge `a0000bfe4ba94d4d8b4ba157ff427bc996781f59`、STATUS blob `eb20f3b5b4734d2ef5d76811e7929ef0fcf1dd51`；PM已实际fetch/read/ff，Supervisor直接核其HEAD/blob；[#1565](https://github.com/wcyws/xui/issues/1565)关闭、文档分支回收。这仅是协调文档交付。

## 产品交付与验收纠正

N06-F08 冻结合同 `633de1b6ad555723c33c93791bab096cf898f822` 由 PM 实际读取 Reference、现有 provider 后确定；接口 `ApplyHysteriaClientChanges(ctx, provider, HysteriaClientChanges{Plan, Core, CompleteConfig})` 返回 `xray.ReplaceHysteriaUsersResult, error`。按实际 Hysteria tag 和统计 email 选择原始 client，保留 auth/email/level/其他字段和所有其他配置，一次调用生产 N04-F09。完整允许集合可为空，Plan/maps 不是认证来源。官方 Reference 仍是 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，无新 Reference ID。

初次产品 [#1569](https://github.com/wcyws/xui/pull/1569) 已合并，head `8cedb5e456ef06c062ad68ea64c97e8f505adc36`、merge `f2907718ae071b2b11a0ff28fa4c9c8e8d17e082`。Supervisor 核已提交集成证据时发现：`pinnedHysteriaConfigProvider` 仅执行 `xray.TestConfig` 并自行返回 `ConfigReplaced=true`；未消费生产 provider、未运行 Core，不能满足原 #1564 明定的真实 quota→provider→官方 Core 用户限制/恢复证明。[缺口已沿仍 active 的原 PM 纠正](https://github.com/wcyws/xui/issues/1564#issuecomment-5863063099)，ack224确认处理；当时未 accepted，不以测试名或已合并冒充完成，也未扩为 provider 错误矩阵或新 Function。补证据时 PM 开始直接修改集成测试，Supervisor按 current 职责矩阵要求保全并交原 Worker 完成，PM独立验收；ack225确认停止兼任实现。这是实际纠偏；PM随后将候选patch保全移交原Worker，恢复同一thread返修再独立验收。

真实链路补交 [#1570](https://github.com/wcyws/xui/pull/1570) 已合并：Worker runtime `914d2afdb54afee1afe1cd47b5953e6bc74fe8d7`、恢复 `9926fcab984813cc798a25475686a3a4e2d9af98`，Worker最终文档 `bef5c522794043139d155dca9eb709932a493da7`；PM固定产品 `07eb64dd536155d0b44175d6776ca511e4b4542d`、final `5d5f58bcdc4d75e6b8d12154e373828f2561f9c2`、merge `e8424eec3920b78295a0af3ce1b1d3dd7adc1486`。固定→final仅领域文档变化，final/merge整树均 `18bd6e0f06ba85729cce187e28c8f9fa54daf7c3`；补交仅integration-test和两份PM10领域文档。初次runtime补交仍缺恢复证明，经ack226原链补同一测试约25行；不是另开Function。随后 [#1571](https://github.com/wcyws/xui/pull/1571) 仅在两份领域文档记录已合并事实，doc `b4d61d865f76ac4a7599aabf4b57a358a0366277`、merge `8b90087e8d7e17049bc7d4e0cac4ec31ecda9caf`。

PM独立运行 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/node/quota -run '^TestApplyHysteriaClientChangesAgainstPinnedXray(Config)?$' -count=1 -timeout=180s -v`，配置检查与runtime两项PASS；定向F08与quota包回归PASS，gofmt/diff检查通过。真实测试实际调用 `xray.NewRuntimeStatusProvider().ReplaceHysteriaUsers`，官方Xray server/client认证及payload证明允许→拒绝→恢复，keep/control保持；每次返回真实 `ConfigReplaced=true`/正PID，合计两次restart和两次show。受控systemctl harness运行真实临时Core，**不证明生产systemd部署**。空允许集合与其他配置保持由配置/定向测试证明；真实runtime不冒称测试所有协议或上层ready。失败result/error/cause由F08直接透传及定向测试证明，未重做provider错误矩阵。Supervisor只核提交、消费和PM证据，未重跑产品终验。

高层核本片534条catalog仅N06-F08六语义字段变化，owner/points/calls/callers及其他行保持；最终合同与实际数据流、生产provider调用相符。F05生产caller仍未接入，因此不把本片、provider真实运行证明或所有单片计点当完整用户流程完成。

## 文档发布与实际取得

本轮初版手动交接 doc `3fab3dae2a3c62571cd35795908bc4f1c568e6aa` 在 #1568 发布。PM 实际 cherry-pick 为 `e9f21a4d21ae509f859fdfad3acb5a006b127e45`；三个 blob 直接核相同：STATUS `7a3ff23e153b11aebfc2019d89a4211d0ed2a336`、archive index `6950fb0b7b1bea1d2646d68252a5eee2d0576512`、本记录 `97e021d29be22d35bb78b128e189a93075ac8864`。Supervisor 曾因全局文档归属暂阻集成，随后撤销不必要等待，[明确指定 PM 为这三个既定版本的集成者](https://github.com/wcyws/xui/issues/1567#issuecomment-5862572016)，ack222确认；#1569 携带这三文件有精确授权，不授予 PM 后续全局编辑权。最终交接仍由 Supervisor 在 #1567/#1568 收口。

## Role 自然终态与收口

PM恢复turn `01a0e5b2-f9be-7d80-b5ef-c17c1df06f10` 先自然completed/error=null并返回delivery227；产品证据已通过高层核对，但fresh发现#1564仍OPEN、#715未更新本片交接、已合并远端head被推回且无Open PR。Supervisor没有将此包accepted，而是只恢复原PM补齐原合同收口，turn `01a0e66e-3ae2-7032-8fd3-c6b5d92366e2`；没有要求重跑产品或新增PR。此续跑是实际未完成交付，不是为了提醒或最终文档取版唤醒。

Worker始终由PM独占：同一thread `01a0e5fa-18e8-7a33-a237-f2c7705b81af`；两次必要返修turn `01a0e643-3142-73a2-808b-b2e73b5f45ae`、`01a0e651-b426-7233-9f80-d49f80c624f7` 均由PM核自然completed/error=null，最终 `bef5c522794043139d155dca9eb709932a493da7`。PM报告精确归档及回收 `.worktrees/pm10-n06-f08-worker-1564`；Supervisor只核PM交付与目录/Git登记消失，没有读取Worker会话。

PM最终turn `01a0e66e-3ae2-7032-8fd3-c6b5d92366e2` 自然completed/error=null、最后final明确收口；delivery229已accepted，原生归档并精确archived列表读回。28个直属历史PM/Reviewer均accepted，本轮未派Reviewer、无在途下级。[最终验收](https://github.com/wcyws/xui/issues/1564#issuecomment-5864055155)、[PM10交接](https://github.com/wcyws/xui/issues/715#issuecomment-5864089886)、[F05下游](https://github.com/wcyws/xui/issues/1403#issuecomment-5864097477)、[Supervisor高层验收](https://github.com/wcyws/xui/issues/1403#issuecomment-5864141121)均已发布读回，#1564 CLOSED；#1403继续OPEN。本任与前任Supervisor保持可见，不创建继任，不唤醒已结束角色取得最终文档。

PM managed树通过真实attachment identity调用native archive_worktree，返回queued，随后attachment已转为archived_worktree `01a0e685-60d9-7681-a30c-a5a8baf8b206`；但05:39 UTC两次fresh核 `/home/capi/.codex/worktrees/hysteria-consumer/xui` 目录/Git登记仍在，clean HEAD `8b90087e`，本地产品branch仍附于树，远端head已删除。归档前无进程以该目录为cwd；仅可再生.serena忽略配置。不能冒报物理回收，也不shell强删、反复归档或恢复归档树；[该差异并入独立#1498待项](https://github.com/wcyws/xui/issues/1498#issuecomment-5864155286)，不阻塞本片交付/本轮交接。

## 任务完成边界与资源

N06-F08 目标是同次完整真实配置与完整计划构造全部 Hysteria 允许用户集合，消费已交 N04-F09 并返回真实文件替换/运行结果；认证材料来自配置而非 Plan/maps。F05 负责 Core 重建后所有当前限制（含其他协议）重施加，全部成功才业务 ready。详细合同以 PM 发布的实际冻结版本为准，不以此摘要替代。完整 Apply/Push/Agent/资格同步仍未闭合，#1403 保持 OPEN。

共享 `.local`、c002及锁、PM17六refs、`/tmp/xui-pm17-f21-preservation/old-stack.bundle`、role-probe和四zcode heads继续保全。2026-09-28 04:00 UTC复核：c002 tracked clean、HEAD `9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；六refs与前任记录逐项一致，bundle为1618085字节，两role-probe目录保留。本轮本地证据 `.local/supervisor-hy-consumer-20260928/` 与既有共享 `.local` 均不回收；c002只用精确 safe.directory 只读，不 chown。#1498 独立OPEN：旧traffic-policy-bundle目录/Git登记仍在，本chat不含其旧artifact，不能跨chat按旧identity回收；不shell强删、不阻塞产品。

2026-09-28 05:39 UTC收口fresh核41远端heads/36openPR（含本轮文档#1568），无未解释孤儿，四个无PR zcode heads仍保全；四Zcode公开标签Issue/PR队列为空，N06-F08为quota enforcement必需前置不可投；#287/#288/#289/#292在本片无新Reference ID、相关稳定UI DTO、PM16资产brief、PM15 formatter触发。PM具体none已核与本片/Reserve条件一致；不冒报后台外部执行状态。

## 后继最小选择

N06-F08 完成本片并不等于 F05 已集成；生产 F05 caller 仍缺。后继 fresh 从 N06-F05 的实际剩余依赖 N06-F09/F10 及相关主链选最小 owner，不重做已交 N04-F07/F08/F09 providers、N06-F01–F04/F06/F07、N03-F15/F16/F17。F05 持有完整 EnforcementPlan，Core 重建后重施加**全部当前限制（含其他协议）**，全部成功才 ready；持久执行报告只证明最近 caller 报告，不证明当前 Core。

Core/maps 配对、Prepare/Push、完整 Apply/失败恢复/限制重施加/运行回报、Agent 周期与同源配置 writer、F12 资格同步/F11 触发仍缺。保留旧四字段 collection，不无授权删除，不造 fake/no-op/第二 truth/policyID、无需求事务或恢复系统。项目未做新全量进度盘点；9月22日旧估算 `577/1571=36.7%` 点、`211/534=39.5%` Function 是历史，不能当作当前分子或端到端完成率。

## 可复制手动接管提示词

```text
你是 XUI 正式继任 Supervisor，assigned cwd=/work/xui。用户手动启动本轮接管并授权继续主线 #1403；上一轮“PM自然停止后我手动交接”只约束上一轮，不沿用为本轮停派。先按 docs/README.md → 完整 docs/user/USER_REQUIREMENTS.md 与 docs/core/DELIVERY.md → docs/routes/SUPERVISOR.md、提醒及 STATUS 当前协调/主链缺口/保全 → 完整 docs/archive/2026-09-28_HYSTERIA_CONSUMER_HANDOFF.md。#1567 最终发布评论给精确文档版本，必须实际取得；旧记忆和摘要不能替代 current。

前任 thread=01a0e590-6ab1-7fd0-92c3-86966202b93e，已知 turn=01a0e590-6cb4-7ee0-8110-48f27a1d8161。只读核其最新 turn completed/error=null，desc 最后 final_answer 明确“本任务结束，交还共享写入权”，且无在途 PM/Reviewer；不能只按旧ID/idle/文件判断。核自己真实 thread、非空 turn、cwd、model/effort/权限/用户环境，简短回执实际取得后 takeover 原 SUPERVISOR 消息箱，保留 accepted/inbox/outbox，不 register 覆盖。本次手动交接保持前任会话可见，不自动归档它。以 #1567 最终状态核收口；主线 #1403 留实际接管证据后继续。

使用 capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex 及其 auth.json 和已有 AppServer，不换 daemon/用户/模型。按 current DELIVERY 核实际配置，只输出白名单元数据，不输出认证或完整 config。统一 tools/role-mailbox/role-mailbox；只读启动加 PYTHONDONTWRITEBYTECODE=1；RPC 用 .local/role-mailbox/venv/bin/python。日常短摘要/消息箱等待，缺证据才定向原 turn；不为提醒或文档取得唤醒已完成 Role。

持续防偏移落实在实际任务决策：职责、框架、spec、真实 provider/consumer、最小结果与必要证明；上级冻结不覆盖硬约束，冲突沿原 Role 链纠正。Supervisor 只管理 PM/Reviewer 和全局文档，不实现/终验/返修/合并产品，不管理或读取 Worker 会话/未提交 diff/测试进程。PM 独占 Worker 及产品验收合并。普通技术实际 Reference 后自主，关键业务/ownership/未授权业务删除才询问。文档理解后原位整理、保全原文、同步索引/实际版本，不简单追加提醒，不新设专项/审批/兜底/测试矩阵。

先取本文最终产品/Role/资源证据；#1564 CLOSED、#1569/#1570/#1571 MERGED、PM delivery229 accepted/自然final/归档，无在途PM/Reviewer；#1569 初次集成测试仅 TestConfig 的缺口及最终处理必须区分，不把 merge、mock 返回或配置语法当真实运行。N06-F08 子片与 F05 生产 caller 是不同完成边界，F05 持有完整计划并在 Core 重建后重施加全部当前限制（含其他协议），全部成功才 ready；Plan/maps 不是认证来源。下一项从 fresh 实际依赖中选最小 owner，不重做已交 provider/consumer。完整 Push/Apply/Agent/资格同步仍未闭合，#1403 继续 OPEN。

保全共享 .local、c002及锁、PM17六refs/old-stack.bundle/旧#222/#223、role-probe和四zcode heads；精确refs及旧资源归属按本文链接的前轮记录定向读取。#1498 独立 OPEN，旧 traffic-policy-bundle 以及本轮 hysteria-consumer managed artifact 已归档但目录/Git登记仍在；前者本chat无其attachment，后者有精确archived identity，不猜identity跨chat回收，不shell强删，不阻塞产品。Zcode 只按 current 协议 fresh 公共状态与本片 Reserve 触发；无符合项就说明具体 none，不制造任务。每轮通信后自检职责/范围/spec及历史偏移，普通 Function 完成继续主线，不自动停点。
```
