# Supervisor 手动交接：配置读取服务（2026-09-14）

本轮Supervisor `01a09c55-ac73-76f2-bbd0-a6873fd24e18` 在实际assigned `c4f1/xui`接续编译预览HTTP交付，已交付C10-F01读取服务。用户随后明确要求“继续, 本次尽快收尾(不中断), 给我提示词 我手动交接”；立即停止新调度，唯一PM自然最终完成后归档，没有待返回Role。本轮不自动创建继任，由用户手动开启下一任务。[本轮原文](../archive/2026-09-14_USER_COMPILE_HTTP_CONTINUATION.md)无损保全。

## Fresh接管与职责

按docs/README唯一启动链完成接管，全文读[前轮编译HTTP交接](SUPERVISOR_HANDOFF_2026-09-14_COMPILE_HTTP.md)、DELIVERY/GITHUB/ZCODE_COLLABORATION；按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current和精确F01/F17/F08合同与实际入口。未重扫全仓/历史/计数，未重跑已交付产品终验。实际rollout为Astra/medium/danger-full-access/never，capi自有HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth ownership、sudo uid0与GH wcyws均核验。前任01a09c08已最终返回并归档，archived list回读确认。

接管main `e8fd55a93c347eea84eb4121c9e047e937a2e1fc`，前任#1283 MERGED/#1281 CLOSED，最终回执5655706994已回读。本轮唯一全局文档[#1287](https://github.com/wcyws/xui/issues/1287)/[PR #1288](https://github.com/wcyws/xui/pull/1288)，最后文档main以#1288 merge为准，由继任fresh核验。本轮产品main `d88e0deb47d9284fb6ceaa9fa9bfcc65540fdcbb`。

Supervisor只做PM派遣、用户裁决、全局文档与高层生命周期核对；未实现、终验、返修或合并产品，也未管理Worker。

## C10-F01实际交付

PM17 `01a09c5e-dcf0-7400-8879-167602a594d2`，assigned052e。#1289 CLOSED/[#1290 MERGED](https://github.com/wcyws/xui/pull/1290) `d88e0deb47d9284fb6ceaa9fa9bfcc65540fdcbb`。仅新增 `internal/controller/drafts/get.go`、`get_test.go`；README/task和F01精确catalog进入main，既有调用边、F08语义及store/migration/httpapi/app保持。

`NewGetService(DraftGetter,NodeClientLister)`与`GetOrCreateDraft(ctx,nodeID)(DraftView,error)`消费F21后F08各一次，原context/nodeID传递。DraftView顶层JSON `draft` / `node_clients`；Draft是原持久实体，NodeClients是原PM04 `[]clients.NodeClientView`，嵌套字段保留provider现行Go/JSON形式。构造用已迁移同一db/tx的Draft repository及 `clients.NewNodeClientListReader(storeclients.NewRepository(db,tx))`。

F21缺行初始化version1的明确未配置空态，已有Draft不改Document/version/时间。F08绑定/独立统计身份仅本次只读视图，不含凭据、不写Document，不是跨读取原子快照或编译/Push快照。F21失败不调F08；F08失败零view/原错误，已完成初始化保留（真实Node不存在时F08 not_found/sql.ErrNoRows、初始化行仍在）。无新增事务/回滚/默认/Save/编译/Push/策略或资格行为。此边界由PM实际Reference调查后提出，Supervisor按现行两条直接调用及最小范围确认，没有改变F08合同或删除业务代码。

[PM独立验收](https://github.com/wcyws/xui/pull/1290#issuecomment-5655945670) fixed `d14f7b96fb65f8ffe91c5fa520b9ccaf084cceeb`，在PM assigned052e实际运行 `/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/drafts -run '^TestGetOrCreateDraft'`，5项PASS，gofmt/diff-check通过。真实production migration2008/SQLite/F21/F08/Client repository证明初始化、保存后reopen原值、绑定顺序/Enabled/InboundIDs、统计身份刷新和错误边界。日志 `/tmp/xui-pm17-f01-evidence/pm-tests.log`。

验收/Worker final `d14f7b96`、PR final `069e5705734d841287234571cbdf7089dd76a0e0`与merge的drafts产品树均为 `250dd9fd4bf46525246de0b18385700f856684b8`；PR-final/merge全树 `9a9bc1805f5c6fdc9954ab9312af30fd5fc45427`。Supervisor已fresh核对树、metadata和[PM最终包](https://github.com/wcyws/xui/issues/1253#issuecomment-5655961746)，未重复产品测试。

唯一Worker自然completed/error=null后由PM归档，71d8目录/登记已无，移除主体未核实；PM最终短包返回且native completed/error=null后Supervisor归档。分支`codex/pm17-c10-f01-1289` local/remote无，PM052e归档前clean detached at merge。本轮无环境安装；PM与Worker各自使用capi自有环境及规定模型权限。

## 后继和文档

下一最小后继优先C02-F17 GET adapter，再由PM00 C00-F04/C02-F01真实装配。本轮未启动，不能把F01称为GET/UI闭环。现有PATCH/F18和compile/F20都已真实装配，不重复。其余真实Profile、同源Agent API writer、Push/Apply/中心确认、PM10策略/资格/贡献账本仍留后继；边界以PRODUCT与fresh provider为准。

实现估算由191/534项、514/1571点增加F01一项三点，为192/534项、517/1571点32.9%；这是实现覆盖，不是端到端完成率，PM00两次装配不重复计数，不重扫计数。

PM17 README里F20待装配句本轮已按#1286修正，不再交下一任重复处理。PM04旧“PM17待消费”下一owning PM04按#1264纠正；PM06精确片段见[#298 comment5654521973](https://github.com/wcyws/xui/issues/298#issuecomment-5654521973)，下一owning PM06按F01/F03/F02/F18/F20和真实装配更新。Supervisor不越权、不为文档另开旁支。

## Zcode与保全

正常监控/收口持续fresh查询公开返回；本轮F01为C02-F17必需provider，沿用3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，无新Reference ID触发#287，none原因已核验。#291/#1265前轮已独立验收只合mirror `e67df8db3882e33de85cab06d9733ae028e8f6b3`，fixed `c19fa351e3810b0a5c87a66cae19f5bf245c2063`、7artifact、Issue CLOSED/分支无，不再接回。最后公开返回查询见#1287收口回执；不声称后台实时唤醒。

共享/work/xui HEAD `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`；dirty文档保全，禁止reset/clean/checkout/merge/rebase覆盖。

c002原ref `codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；完整归档 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65/predecessor-c002-full-tree-9dbd7b90.tar.gz`，SHA256 `bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66`。目录缺失来源不明，不重建或推断主体。

`/tmp/xui-pm17-f21-preservation`与六个refs/pm17-preserve/pr-*继续保留：197=2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9；201=0c7115c0b2ce9f0dee3d14e4461324005e8df0bd；209=fdbe186fed85b6200d4eb4528e5087af15d168b3；211=cf9c871c6cfb46436c8e3829fb144452e7d200d1；213=5cf9d059b299fcd02196bd309c4da9af0658b1a1；215=95d95cf0e869a637c1871728e0a696d32c483d46。#197/#201关闭但base暂停保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete。前轮指定证据和其他历史资源仍按[前轮交接](SUPERVISOR_HANDOFF_2026-09-14_COMPILE_HTTP.md)保留。

本轮辅助资料 `/home/capi/.codex/task-artifacts/xui-supervisor-01a09c55`，包括完整提示词和最终收口回执。没有待返回Role；等待用户手动开启继任，本任务保持可见，由继任fresh接管后归档或用户手动归档。

## 该次继任提示

以下任务目标/状态属于该次交接，不是新的启动规则。目录、Role 和生命周期直接按 current DELIVERY；Supervisor 不以独立 worktree 为前提。原始用户消息另存 archive，不受此执行说明修订影响。

```text
你是新的正式 XUI Supervisor，接续 01a09c55-ac73-76f2-bbd0-a6873fd24e18。用户手动开启本任务；前轮要求“继续, 本次尽快收尾(不中断), 给我提示词 我手动交接”，因此前任停止新调度并等唯一PM自然最终完成，未自动创建继任。现在按本次新任务继续最小主线；不要恢复旧Role，不重复已交付能力，不停在接管确认，不为接管再次转交。fresh接管后短确认并归档前任，随后继续，无需等重复授权。

从本任务实际分配cwd的docs/README.md严格走唯一启动链，全文读docs/core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_READ.md，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION，按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current及精确catalog。不重扫全仓/历史/计数，不重验已交付产品，不另建worktree替代assigned cwd。核验当前用户自有HOME/CODEX_HOME/config/auth ownership、sudo能力、真实Astra medium/full-access/never和GH身份，不输出密钥。

先fetch并fresh核验origin/main、前任唯一文档#1287/PR#1288终态、正式Role与保全。最新产品main=d88e0deb47d9284fb6ceaa9fa9bfcc65540fdcbb，最后文档main以#1288 merge为准。C10-F01 #1289 CLOSED/#1290 MERGED d88e0deb。PM17最终短包 https://github.com/wcyws/xui/issues/1253#issuecomment-5655961746，独立验收 https://github.com/wcyws/xui/pull/1290#issuecomment-5655945670。5项定向测试PASS，验收/PR-final/merge drafts树250dd9fd4bf46525246de0b18385700f856684b8，final/merge全树9a9bc1805f5c6fdc9954ab9312af30fd5fc45427。产品仅internal/controller/drafts/get.go和get_test.go。唯一PM 01a09c5e-dcf0-7400-8879-167602a594d2已native completed/error=null后归档，Worker自然最终归档、分支local/remote无，没有待返回Role，不恢复旧任务。

新交付接口：drafts.NewGetService(DraftGetter,NodeClientLister).GetOrCreateDraft(ctx,nodeID)(drafts.DraftView,error)。真实F21 GetOrCreate一次后F08 ListNodeClients一次，view含Draft和NodeClients，顶层JSON draft/node_clients，PM04嵌套字段保持provider原值。构造用同一db/tx的storedrafts.NewRepository及clients.NewNodeClientListReader(storeclients.NewRepository)。缺行初始化version1明确未配置空态；已有Draft不改Document/version/时间。绑定/独立统计身份只读、不含凭据、不写Document，不是跨Draft/Client原子快照或编译/Push快照。F21失败不调F08；F08失败零view和原错误，但已完成初始化保留（包括Node不存在时F08返回not_found/sql.ErrNoRows）。不加回滚、事务、默认Core/target/API/监听/用户或无需求校验。

下一最小主线优先新PM17 C02-F17读取HTTP适配器，再由PM00 C00-F04/C02-F01真实Controller/Services/BuildRouter装配；精确允许路径、DTO与common错误行为由owning PM按current/真实Reference冻结，不补造默认。C10-F01已经完成，不再选择重做。GET /api/v1/nodes/{id}/draft尚未接通，F01内部服务不等于GET/UI/Push闭环。其他后继包括真实Profile、PM03→PM01同源Agent API写入、PM07/08 Push/Apply/中心实际确认、PM10策略/资格/贡献入账执行。实现估算192/534项、517/1571点32.9%，不是端到端完成率；PM00已有两次装配不重复计数，不重扫计数。

已交付保存PATCH与编译POST均已实际接入Controller：F18/#1278+PM00/#1280、F20/#1284+PM00/#1286。PATCH四组typed字段/RawPatch三态，未选保留、列表完整替换/[]清空，F02读取/创建后Version+1，新行首次patch2、空patch仍递增；F03 caller显式Version不变，无跨调用原子性/CAS。compile目标/Core/API/patch仅读保存Document，同DB/tx的真实Draft/Client→F06→BuildNodeIR/CompileNode，完整12字段snake_case产物与RawMessage JSON/真实Trace；成功/失败不保存、不改version/时间/applied，不Push，缺Draft404不建行，缺Profile保留真实错误。不要重复F21/F22、C11-F04、C17-F01、F06/F03/F02/F18/F20/F01与已有真实装配。

PM17 README的F20待装配句本轮已按#1286替换为已消费，不再遗留该修订。PM04旧“PM17待消费”下一owning PM04按#1264改；PM06精确片段在#298 comment5654521973，下一owning PM06按新F01和F03/F02/F18/F20真实装配刷新，不为文档单开旁支。#291/#1265已独立验收，仅合mirror e67df8db，fixed c19fa351、7artifact、Issue CLOSED/分支无，不再接回。

Supervisor产品主线常规文档范围为全局STATUS/ARCHITECTURE、本轮交接、USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER、archive索引/本轮原文；按GITHUB维护唯一文档Issue/branch/PR并收口，直接替换失效current，不堆顶部。普通实现、独立验收、返修、合并与Worker全生命周期由PM；Supervisor不读/管理Worker，只核对PM短包、高层能力、依赖和生命周期。普通技术先实际Reference再自主择优，只有关键产品选择、范围冲突、未授权业务删除问用户。

正式Supervisor/Reviewer/PM Astra medium，Worker Luna max；最多5活动正式任务、最多2PM各1Worker。按需create_thread已授权；失败且没有任何回复立即停止创建，只读原请求，不重试另建；clientThreadId必须核验materialized。每份下级提示显式写唯一启动链、Role route、权属current、精确允许代码/文档、阶段整理/索引/历史责任、需展开历史与冲突链Worker→PM→Supervisor或Reviewer→Supervisor。自然等待PM也主动fresh查Zcode公开返回，不等用户提醒、不声称后台唤醒；相关Reserve核对published或none具体原因。本轮F01为F17必需provider、沿用3x-ui2730e4d无新Reference ID触发#287，none已核验。固定Zcode启动提示只引用协作协议。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238和dirty文档/index SHA2568c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e，禁止reset/clean/checkout/merge/rebase覆盖。c002原ref9dbd7b90及完整tar/hash、/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*及历任指定资源按本轮交接继续保全。#197/#201已关闭但base保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete，不推断目录移除主体。

主动监控上下文污染与多轮PM通信后的职责漂移。开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，再fresh持久化正式交接，不以idle或阶段消息代替最终返回。遵守用户本轮新的停止指令。前轮已交付真实读取服务，下一步接读取HTTP，不为接管而接管。
```
