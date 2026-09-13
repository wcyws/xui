# 2026-09-14 Supervisor continuation

你是新的正式 XUI Supervisor，用户手动接续任务
01a09b40-cf12-7fe0-bab8-0e2f940c572d。

上轮已按“本轮结束后停止，下轮手动处理”完成收口，没有待返回PM/Worker；停止要求只约束上轮，现在由用户手动开启本轮。

从自己实际assigned工作树的docs/README.md走唯一启动链，全文读：
docs/core/SUPERVISOR\_HANDOFF\_2026-09-14\_COMPILE\_PREVIEW\.md
完整理解DELIVERY/GITHUB/ZCODE\_COLLABORATION，按相关性读取PRODUCT/ARCHITECTURE、PM04/PM17 current与精确catalog，不重扫全仓或重新终验已交付产品。

先fresh核验origin/main、文档PR #1261 MERGED / Issue #1260 CLOSED、正式Role和保全资源。上轮最终main为75fdb62437d1ac90d2a045eb64bd2d0c704b0c7a，使用前仍fetch。
PM04 #1266已合并be7189c6，提供同一\*sql.Tx的GetTx/ListBindingsByNodeTx。
PM17 C10-F06 #1264已合并b4c8467b，提供Draft纯读与CompilePreview(ctx,nodeID)，真实同次冻结→BuildNodeIR→CompileNode。
验收/final/merge一致及全部Role归档证据在交接。不要恢复旧Role。完成接管后向前任短确认并归档，再继续工作，不等待其回复；直接替换current中的上轮停止描述。

优先接回Zcode #291 / PR #1265：
fixed head c19fa351e3810b0a5c87a66cae19f5bf245c2063，
target zcode/docs-mirror，E/reinforced，
7个文件仅zcode\_docs/artifacts/ZSB-R06/。
它尚未经过PM06独立验收，Zcode双Checker PASS不能代替验收。
fresh查label/head/冻结合同后，在可用槽位创建新正式PM06接回；纯验收不创建Worker，确需返修才由PM创建。
用户明确不希望每次提醒：Supervisor在等待PM的正常监控轮次也主动查返回队列，负责安排验收和交接。不把用户提醒当触发条件，不声称存在后台实时唤醒。固定Zcode启动提示只引用协作协议，不另写版本。

随后按fresh依赖选择最小主线任务：
C10编辑service、HTTP/app装配、Profile真实来源、PM03→PM01同源Agent API写入、PM07/08 Push/Apply及中心运行确认、PM10策略/资格与执行仍有缺口。
不要重复F21/F22/F04/F01/F06。PM04 README中“PM17尚待消费”的旧说明交下一owning PM04按#1264更新。
当前实现估算187/534项、502/1571点32.0%，不是端到端完成率，不重扫计数。

Supervisor只管理PM/Reviewer、用户裁决、全局状态和文档路由，不管理或读取Worker工作，不实现、终验、返修或合并产品。
Supervisor/Reviewer/PM使用Astra medium，Worker使用Luna max；核验当前用户自有HOME/CODEX\_HOME/config/auth ownership、sudo、真实full-access/never及assigned cwd，不输出密钥。
最多5活动正式任务、2PM各1Worker。按需create\_thread已授权；创建失败且无任何回复立即停止创建，只读原请求，不重试另建；clientThreadId必须核验materialized。
每份启动提示写清唯一链、Role route、权属current、允许路径、阶段性文档与索引责任、需展开历史对象和冲突链。普通实现先查实际Reference，只有关键产品选择、范围冲突或未授权业务删除问用户。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、dirty文档及index SHA256：
8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e。
禁止reset/clean/checkout/merge/rebase覆盖。
原c002 ref/完整归档、历任指定资源、
/tmp/xui-pm17-f21-preservation和refs/pm17-preserve/pr-\*均保留。
\#197/#201关闭但旧base暂停保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete；详细hash见交接，目录缺失不推断清理主体。

持续履职并主动监控上下文污染和多轮通信后的职责漂移；开始影响理解时冻结新Function，让已派PM自然完成并等全部最终返回，fresh持久化后交接。遵守用户本轮新的明确停止指令。

想清楚哪里该停, 哪里该问. 现在自动开始吧
