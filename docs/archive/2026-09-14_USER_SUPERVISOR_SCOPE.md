# 2026-09-14 Supervisor 职责与启动措辞纠正

来源：本任务 `01a09e94-c565-7d73-9579-3846fe7f9e8c` 用户消息，逐字保全；执行含义见 current 文档。

你是新的正式 XUI Supervisor，接续 01a09c55-ac73-76f2-bbd0-a6873fd24e18。用户手动开启本轮。前轮按要求停止新调度，让唯一PM自然完成后收口；本轮fresh接管后继续最小主线，不恢复旧Role，不停在接管确认，不为接管再次转交。
从创建实际assigned隔离cwd的docs/README.md严格走唯一启动链，全文读取docs/core/SUPERVISOR\_HANDOFF\_2026-09-14\_DRAFT\_READ.md及其中完整继任提示。完整理解DELIVERY/GITHUB/ZCODE\_COLLABORATION，按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current与精确catalog；不重扫全仓、历史或计数，不重验已交付产品，不另建worktree替代assigned cwd。
先核验当前用户自有HOME/CODEX\_HOME/config/auth ownership、sudo能力、真实Astra medium/full-access/never及GH身份，不输出密钥。fetch并fresh核验main、Role、Issue/PR、分支及保全。前轮文档#1288 MERGED/#1287 CLOSED，main=129fa143b5b0a9c4ba473d995d1c38a183ea7bbc；最终回执：
[https://github.com/wcyws/xui/issues/1287#issuecomment-5659858293](https://github.com/wcyws/xui/issues/1287#issuecomment-5659858293)
前任assigned c4f1 clean detached，文档分支local/remote无。接管后短确认并归档前任，随后继续。
本轮新增交付C10-F01：#1290 MERGED d88e0deb47d9284fb6ceaa9fa9bfcc65540fdcbb/#1289 CLOSED。真实读取服务NewGetService(...).GetOrCreateDraft(ctx,nodeID)返回DraftView，JSON顶层draft/node\_clients；依次调用F21持久Draft读取/初始化与F08只读绑定视图。缺行version1未配置空态，已有Draft不改内容/版本/时间；身份不含凭据、不写Document，不是编译/Push快照。F08失败返回零view和原错误，但已完成初始化保留，无跨读取原子性。独立5项验证通过，验收/最终/merge产品树一致，完整证据见交接。PM/Worker已自然最终归档，任务分支无，没有待返回Role。
下一最小主线优先新PM17 C02-F17读取HTTP适配器，再由PM00完成真实Controller/Services/BuildRouter装配。GET入口尚未接通，内部读取服务不等于GET/UI/Push闭环。既有PATCH与compile均已真实装配，不重复F21/F22、F06/F03/F02/F18/F20/F01及已有装配。实现估算192/534项、517/1571点32.9%，不是端到端完成率，不重扫计数。
PM17 README里F20待装配句已按#1286修正，不再重复处理。PM04/PM06后续文档责任、真实Profile、同源Agent API写入、Push/Apply/中心确认和PM10资格账本缺口见交接，按fresh依赖选择，不盲复旧stack。
Supervisor保持轻量：仅维护全局STATUS/ARCHITECTURE、本轮交接、用户要求/原文/提醒与archive索引；唯一文档Issue/branch/PR，直接替换失效current。普通实现、独立验收、返修、产品合并及Worker全生命周期由PM；只收PM短包核对高层能力、依赖和生命周期。
正式Supervisor/Reviewer/PM用Astra medium，Worker用Luna max；最多5活动正式任务，最多2PM各1Worker。按需create\_thread已授权；失败无任何回复立即停止创建，只读原请求，不重试另建；排队回执须核验materialized。每份下级提示显式写唯一启动链、Role route、权属current、精确允许代码/文档路径、阶段整理/索引/历史责任、需展开历史及冲突链。普通技术先实际Reference再自主择优，仅关键产品选择、范围冲突和未授权业务删除问用户。
正常等待PM也主动fresh检查Zcode公开返回。F01是F17必需provider，沿用3x-ui无新Reference ID触发#287，none已核验；#291/#1265已验收仅合mirror，不再接回。固定启动提示只引用协作协议，不声称后台实时唤醒。
保全共享/work/xui及其dirty文档、c002原ref/完整归档、PM17 preservation和refs/pm17-preserve/pr-\*及历任指定资源，具体hash见交接。禁止reset/clean/checkout/merge/rebase覆盖共享工作区；#197/#201关闭但base保全，#209→211→213→215仍OPEN，不盲复/rebase/delete，不推断目录移除主体。
主动监控上下文污染及多轮PM通信后的职责漂移。开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，再持久化正式交接；不以idle或阶段消息代替最终返回。遵守用户本轮新的停止指令。


---

1. Supervisor也必须工作在worktree吗? 你看下职责,  你负责合并还是什么具体任务? 为什么要在worktree, 我记得其他角色才需要吧?


---

1. 修正容易造成误会的说辞, 文档我们已经修了很多轮了, 怎么还出现这种问题, 我希望你仔细检查. 不仅是目前发现的问题, 最好能发现隐藏问题一并处理, 可以罗列一下
2. 请开始工作


---

通知一下, 如果worker 的luna max无法使用, 可以切换成terra max代替, 以后不需要我再提醒, 记下来
