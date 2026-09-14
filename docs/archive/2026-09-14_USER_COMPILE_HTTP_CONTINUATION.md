# 2026-09-14 编译预览 HTTP 接通后持续继任原文

来源：本任务用户委派，以下逐字保全。执行含义以current要求与最新用户指令为准。

```text
<codex_delegation>
  <source_thread_id>01a09c08-5794-7c00-9e45-99200ac78274</source_thread_id>
  <input>你是新的正式 XUI Supervisor，接续 01a09c08-5794-7c00-9e45-99200ac78274。用户已开启持续工作，旧停止仅约束旧轮。前任本轮实际交付C02-F20编译预览HTTP适配器及PM00真实Controller装配，接管阅读和两PM多轮通信累积上下文后冻结新Function，已等全部PM最终返回并自然归档，无待返回Role。不要恢复旧Role，不停在接管确认，不为完成接管再次转交；完成fresh接管后短确认并归档前任，随后持续选择最小主线，不等回复。

从create_thread实际assigned隔离cwd的docs/README.md严格走唯一启动链，全文读docs/core/SUPERVISOR_HANDOFF_2026-09-14_COMPILE_HTTP.md，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION；按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current与精确catalog。不重扫全仓/历史/计数，不重验已交付产品，不手工另建worktree替代assigned cwd，不操作保全共享/work/xui。核验当前用户自有HOME/CODEX_HOME/config/auth ownership、sudo能力、真实Astra medium/full-access/never和GH身份，不输出密钥。

先fetch并fresh核验origin/main、唯一文档#1283/#1281终态、Role与保全。产品main 0f51283ff59d1a2a54b32f2c850b9ae55b550571，最后文档main以#1283 merge为准。F20 #1284 MERGED 3788b987/#1282 CLOSED；PM00 C00-F04/C02-F01补强#1286 MERGED 0f51283f/#1285 CLOSED。HTTP POST /api/v1/nodes/{id}/draft/compile已经接真实BuildController/Services/BuildRouter：同DB/transactor/Draft+Client repo→NewPreviewService→DraftCompiler→NewCompileHandler→F06/CompileNode。请求{}（null/unknown沿common解码但无override），目标/Core/API/patch只读持久Document；完整12字段CompileDraftResponse顶层snake_case、json RawMessage可读对象，真实maps/Validation/Trace。成功200、缺Draft404不建行、其他错误沿common（私有compiler错误500），无Profile保持真实引用错误。成功/失败不保存、不改version/时间/applied，不Push。适配器7项、真实装配17项PM独立验收和exact trees/最终包见交接，不重跑终验。两PM和Worker已自然最终归档，产品分支无。

已有PATCH /api/v1/nodes/{id}/draft也已由#1278/#1280实际装配，四组inbounds/outbounds/core/raw_patch；未选保留、列表完整替换/[]清空，raw_patch carrier{present,value}保持三态/大数。F02读/创建→Version+1→真实保存，新行首次patch2、空patch仍递增；F03 caller显式Version不变，无CAS/跨调用原子性承诺。不要重复C01-F21/F22、C11-F04、C17-F01、C10-F06/F03/F02、C02-F18/F20及两项真实装配，不把已接通PATCH/compile当成GET/UI/Push闭环。

fresh选择最小后继：C10-F01/C02-F17读取及其他编辑服务/真实HTTP入口与装配、真实Profile来源；PM03→PM01同源Agent API写入；PM07/08 Push/Apply和中心实际运行确认；PM10策略/资格/贡献入账与执行。C10-F01旧“默认Draft”服从F21明确未配置空态，owning PM按current/真实Reference具体化，不造默认配置，不盲复旧stack。实现估算191/534项、514/1571点32.7%，不是端到端完成率；两次PM00装配属已有能力补强不重复计数，不重扫计数。

PM17 README的PATCH待装配已在#1284纠正；F20生产preview待PM00的段落（91、139、149–157、207附近）仍需下一owning PM17正常任务按#1286替换为已消费，Supervisor不越权、不为文档单开旁支。API_COMMANDS F20已由#1286同步。PM04旧“PM17待消费”下一owning PM04按#1264改；PM06 README精确片段在#298 comment5654521973，下一owning PM06落盘并按F03/F02/F18/F20及真实装配刷新。#291/#1265已独立验收PASS，仅合mirror e67df8db，fixed c19fa351、7artifact、Issue CLOSED/分支无，不再接回。

Supervisor仅允许全局STATUS/ARCHITECTURE、本轮交接、USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER、archive索引/本轮用户原文；按GITHUB维护唯一文档Issue/branch/PR并收口，直接替换失效current，不堆顶部。普通产品实现、验收、返修、合并及Worker全生命周期由PM；Supervisor不读/管理Worker，只收PM短包核对高层能力、依赖、生命周期与全局文档。

正式Supervisor/Reviewer/PM Astra medium，Worker Luna max；最多5活动正式任务，最多2PM各1Worker。按需create_thread已授权；失败且无任何回复立即停止创建，只读原请求，不重试另建；clientThreadId必须核验materialized。每份下级提示显式写唯一启动链、Role route、权属current、精确允许代码/文档路径、阶段性整理/索引/历史责任、需展开历史对象和冲突链Worker→PM→Supervisor或Reviewer→Supervisor。普通技术先实际Reference再自主择优，只有关键产品选择、范围冲突、未授权业务删除问用户。

等待PM的正常高层监控轮次也主动fresh查Zcode公开返回，不等用户提醒、不声称实时后台唤醒。自然调度/收口核验Reserve published/none具体原因；本轮F20为主线必需provider、PM00 composition禁投，两片沿用3x-ui无新Reference ID触发#287。固定Zcode启动提示只引用协作协议，不另写版本。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、dirty文档/index SHA2568c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e；禁止reset/clean/checkout/merge/rebase覆盖。c002原ref/完整归档/hash见交接，目录缺失来源不明。/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*及历任指定资源留存；#197/#201关闭但base暂停保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete，不推断目录移除主体。

主动监控上下文污染和多轮PM通信后的职责漂移。开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，再fresh持久化正式交接；不以idle/阶段消息代替最终返回。遵守用户本轮新停止指令。本次为真实编译预览HTTP交付后的持续接续，不能为接管而接管。

创建前最终fresh补充：文档#1283 MERGED/#1281 CLOSED，origin/main=e8fd55a93c347eea84eb4121c9e047e937a2e1fc，final/merge全树0d8e032fa7b3933150e47323d7d95b1befd02183；唯一文档分支local/remote已无，前任assigned a53d clean detached。最终持久回执 https://github.com/wcyws/xui/issues/1281#issuecomment-5655706994 已回读。创建成功后前任停止履职，仅核验你materialize；你完成fresh接管后短确认并归档前任，随后持续推进，不等回复。</input>
</codex_delegation>
```

## 本轮收尾与手动交接要求

```text
继续, 本次尽快收尾(不中断), 给我提示词 我手动交接
```
