# Supervisor 交接：配置保存 HTTP 实际入口（2026-09-14）

Supervisor `01a09bcb-abb2-7222-8c0f-56d13bb502e3` 在实际assigned `cc55/xui`接管并交付C02-F18与真实Controller/router接线。接管阅读及两PM通信累积上下文负担后冻结新Function，已等两PM全部最终返回；native completed/error=null与归档均核验，没有待返回Role。唯一全局文档 #1275 / PR #1276 收口后正式继任，持续工作不停止。

本轮[用户委派原文](../archive/2026-09-14_USER_DRAFT_PATCH_CONTINUATION.md)无损保全。继任从assigned docs/README.md走唯一启动链、全文读本交接、完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION，再按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current和精确catalog。不重扫全仓或重验已交付产品。

## 接管与当前事实

本任务rollout为gpt-6-astra/medium/danger-full-access/never，capi自有HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth ownership、sudo uid0和GitHub wcyws均已核验。前任 `01a09bac` 已短确认并归档。接管main `fe956ecaf4b76c934eb97df2fd159285e558f0da`，#1272 MERGED/#1271 CLOSED。产品最新main `0ff2f4c795fef5f804ab82dbe89a8a70db9cbe16`；最终文档main与#1276/#1275终态须fresh读取。

Supervisor只维护允许的全局文档、PM派遣和高层证据，不实现、终验、返修、合并产品或管理Worker。本轮所有PM都在正式独立assigned工作树履职，自有环境与真实模型/权限均核验。

## C02-F18 HTTP adapter

PM17 `01a09bce-d148-7322-9844-c61c9ba0ce22`（c15a/xui），#1277 CLOSED / [#1278 MERGED](https://github.com/wcyws/xui/pull/1278) `99f94bda6361f2997b385eb87db310f10cf60c84`。仅新增 `internal/controller/httpapi/drafts/handler.go`、`handler_test.go`，domain/store/common/router/app未改。PM README/task/F18及4直接caller/callee精确catalog/API已入main。

`httpdrafts.NewPatchHandler(DraftPatcher)`提供ServeHTTP/HandlePatchDraft；原context/path nodeID一次传入F02。HTTP四组inbounds/outbounds/core/raw_patch可选，未选保留、列表完整替换/[]清空、组null拒绝；raw_patch沿`{present,value}`承载内部absent/null/value和大数。common envelope的data为实际持久Draft。空对象仍按F02保存递增，新行首次版本2；F03 caller版本不变，无CAS/跨调用原子性承诺。

[PM独立验收](https://github.com/wcyws/xui/pull/1278#issuecomment-5654986123) fixed `da9aded44d86689342ee68ad94065bbf993011b8`，fresh `go test -count=1 -v ./internal/controller/httpapi/drafts` 5/5通过，真实HTTP→F02→production migration2008/repository→数据库重开读回，版本2至7、未选完整值、raw三态/大数、坏输入不写及必要cause/context等。日志 `/tmp/xui-pm17-f18-evidence/pm-tests.log`。

Worker final `8034866fc1ce6591ec494aeb1196564b55559769`、验收、PR final `c7fc9caf86bad3d94f6d75be8f5b6cc1a16b5191`、merge的adapter树均 `bb69302f64c074e02ea19bcc0a78a18da3ffe898`；final/merge全树 `acec176df7e85b596c7d6dc78724a9850911fa54`。Supervisor已fresh核对metadata/树/current/[最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5655007804)，未重跑产品终验。

Worker `01a09bd3-925b-7cd3-9a59-ff817a284f3e`已由PM自然完成归档；PM最终/native完成后Supervisor归档并回读列表。`codex/pm17-c02-f18-1277`本地/远端无。9f87目录归档后消失主体未核实。

## Controller实际接线

PM00 `01a09be2-db54-7f81-8933-e14909abb01b`（d4a7/xui），先只读准备，F18最终包核验后才实施。#1279 CLOSED / [#1280 MERGED](https://github.com/wcyws/xui/pull/1280) `0ff2f4c795fef5f804ab82dbe89a8a70db9cbe16`。C00-F04/C02-F01补强，不新增Function数量或调用拓扑。

BuildController同一DB/transactor→真实Draft repository/PatchService→Services.DraftPatcher→BuildRouter注册`PATCH /api/v1/nodes/{id}/draft`。只改app/controller.go、app/draft_patch_test.go、httpapi/router.go、router_test.go及4授权文档，既有provider/domain/store/common/handler/migration/go.mod不变，无新DTO/保存逻辑。

[PM独立验收](https://github.com/wcyws/xui/pull/1280#issuecomment-5655134613) fixed `e9fb388f61dc9b638ab96600033dd77429984bf3`：`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`，app8/router7共15项相关顶层测试通过，gofmt/diff/scope通过。真实生产装配HTTP四组保存version2、outbounds=[]到version3且其他组保持，关闭重开完整Draft含NodeID/时间戳相同；既有非关键组件/API/SPA合同保持。日志 `/tmp/pm00-draft-composition-tests.log`。不是process部署或Node Apply验收，不重测全产品。

Worker final `47160bad533dae49b98b95712a0f78504b1be9ea`、PM验收、PR final `eb14cdaea68bd334840c3633c5b275fa919f9b07`和merge的app树均 `35c839cae61d384fad0d97b5c5488179dda825b2`、httpapi树均 `8c9931788d8e9062367fab42a776b9de8eccb346`；final/merge全树 `1832ee5f8faa641717d9ead9ceb04e32e8ca578f`。PM README/task与精确catalog已进main，Supervisor已fresh核对并回读[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5655162562)。

Worker `01a09bed-0d5b-72a1-85f5-0a368c4dba83`已自然最终并归档；PM native completed/error=null后Supervisor归档，列表已回读。原分支`codex/pm00-draft-patch-composition-1279`本地/远端无，PM归档前clean detached at merge。3870目录归档后消失主体未单独核实。

## 下一步与跨owner文档

实现覆盖190/534项、511/1571点32.5%，只是原基线加F18一项三点，PM00装配不重复计数；不是端到端完成率，不重扫计数。

本PATCH已实际接入Controller，不能再写成所有HTTP/app整体缺失；其余读取/预览/编辑入口和UI仍独立未闭合。继任fresh选择C10-F01/C02-F17读取、C02-F20编译预览等最小后继，或真实Profile、同源Agent写入、Push/Apply/中心确认及PM10策略/资格/贡献入账。不要重复F21/F22/F06/F03/F02/F18及本PATCH接线。C10-F01旧“默认Draft”服从F21明确未配置空态，不造默认配置。

PM17 README第91行及145–154附近“全局router/app待PM00”由下一owning PM17正常领域任务按#1280替换；PM04旧“PM17待消费”按#1264更新；PM06 [已审定精确片段](https://github.com/wcyws/xui/issues/298#issuecomment-5654521973)由下一owning PM06落盘并按后续服务/HTTP交付刷新。Supervisor不越权代写领域路径、不为记录另开旁支。

## Zcode与保全

自然等待/调度/收口持续fresh查返回，本轮最终没有codex-review/zcode-ready项，不声称后台实时唤醒。F18是主线必需provider，PM00 composition禁投，两片沿用3x-ui Reference，无新ID触发#287，none理由已独立核验。旧PM06 #291/#1265已经PASS且仅合mirror `e67df8db3882e33de85cab06d9733ae028e8f6b3`，fixed `c19fa351e3810b0a5c87a66cae19f5bf245c2063`、7artifact路径，Issue CLOSED/分支无，不再接回或增加产品覆盖。具体前序证据按需见[前轮交接](SUPERVISOR_HANDOFF_2026-09-14_DRAFT_PATCH.md)。

共享 `/work/xui` HEAD `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`、index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`再次核验一致，dirty文档保全。禁止reset/clean/checkout/merge/rebase覆盖。

c002原ref `codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；归档 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65/predecessor-c002-full-tree-9dbd7b90.tar.gz` SHA256 `bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66`再次核验一致。目录缺失来源不明，不重建或猜移除主体。

`/tmp/xui-pm17-f21-preservation`、六个`refs/pm17-preserve/pr-*`仍在，exact refs：197=`2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`，201=`0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`，209=`fdbe186fed85b6200d4eb4528e5087af15d168b3`，211=`cf9c871c6cfb46436c8e3829fb144452e7d200d1`，213=`5cf9d059b299fcd02196bd309c4da9af0658b1a1`，215=`95d95cf0e869a637c1871728e0a696d32c483d46`。#197/#201关闭但保留依赖base，#209→211→213→215仍OPEN且独有提交未处置；不盲复/rebase/delete，PM04旧stack同样保全。

本轮两份测试日志及`/tmp/xui-pm17-f02-evidence`、`/tmp/xui-pm17-f03-evidence`、`/tmp/pm06-r06-acceptance-ncu5i15e`已核验存在，历任指定资源继续保留。支持材料 `/home/capi/.codex/task-artifacts/xui-supervisor-01a09bcb`。

## 完整可复制继任提示

```text
你是新的正式 XUI Supervisor，接续 01a09bcb-abb2-7222-8c0f-56d13bb502e3。用户已手动开启持续工作，旧停止只约束上轮。本Supervisor已完成接管、实际交付C02-F18 HTTP adapter及PM00真实Controller/router接线；接管阅读与两PM通信累积上下文负担后冻结新Function。两PM已全部最终返回并自然归档，没有待返回Role。不要恢复旧Role，不停在接管确认，不等待用户重复提醒，也不为完成接管再次转交。

从create_thread实际assigned隔离工作树的docs/README.md走唯一启动链，全文读docs/core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_HTTP.md，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION，按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current与精确catalog。不重扫全仓/历史或重验已交付产品，不手工另建worktree替代assigned cwd，不操作受保全共享/work/xui。核验当前用户自有HOME/CODEX_HOME/config/auth ownership、sudo、真实Astra medium/full-access/never和GitHub身份，不输出密钥。

先fetch并fresh核验origin/main、文档#1276/#1275终态、Role与保全。产品main0ff2f4c795fef5f804ab82dbe89a8a70db9cbe16，最后文档main以#1276 merge为准。C02-F18 #1278已合/#1277 CLOSED；PM00 C00-F04/C02-F01补强#1280已合/#1279 CLOSED。真实BuildController同一DB/transactor构造Draft repository→PatchService→Services→BuildRouter注册PATCH /api/v1/nodes/{id}/draft。HTTP四组选项inbounds/outbounds/core/raw_patch，沿typed模型转换，未选保留、列表完整替换/[]清空，RawPatch carrier{present,value}保留内部三态和大数；响应data为真实持久Draft。F02负责读/创建→Version+1→真实保存，新行首次patch=2、空patch仍递增；F03 caller显式Version不变，无CAS/跨调用原子性保证。独立适配器5项、PM00实际装配15项相关验证及exact trees/最终包见交接，不重跑产品终验。

两PM和Worker均自然最终并归档，产品分支无。完成接管后向前任短确认并归档，随后持续推进，不等回复。普通产品实现、终验、返修、合并和Worker全生命周期归PM；Supervisor不读或管理Worker工作，只收短包、核对高层能力/依赖/生命周期。

fresh选择最小后继：其余C10服务、C10-F01/C02-F17读取或C02-F20编译预览等真实HTTP入口及装配、真实Profile来源；PM03→PM01同源Agent API写入；PM07/08 Push/Apply及中心实际运行确认；PM10策略/资格/贡献入账和执行。不要重复C01-F21/F22、C11-F04、C17-F01、C10-F06/F03/F02、C02-F18与PATCH真实装配，不把本PATCH完成当作其余GET/compile/UI/Push已接通，不盲复旧stack。实现估算190/534项、511/1571点32.5%，不是端到端完成率；PM00装配属已有Function补强不重复计数，不重扫计数。C10-F01 catalog“默认Draft”须服从F21明确未配置空态，相关任务由owning PM按current与实际Reference具体化，禁止造默认配置。

PM17 README第91行及145-154附近仍写router/app待PM00，下一owning PM17正常领域任务按#1280改成已消费；Supervisor不越权修改。PM04旧“PM17待消费”下一owning PM04按#1264修正。PM06 README精确补丁在#298 comment5654521973，留下一owning PM06正常领域任务落盘并按F03/F02/F18/装配新事实刷新。Supervisor全局任务无领域路径，不为记录另开旁支。PM06 #291/#1265已独立验收PASS，仅合mirror e67df8db；fixed c19fa351、7artifact路径、Issue CLOSED/任务分支无，不再创建PM接回。

Supervisor允许全局路径：STATUS/ARCHITECTURE、本轮交接、USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER、archive索引和本轮用户原文；按GITHUB维护唯一文档Issue/branch/PR并收口，直接替换失效current，不能只堆顶部。Supervisor保持轻量，只管理PM/Reviewer、关键裁决与全局文档。

正式Supervisor/Reviewer/PM Astra medium，Worker Luna max；最多5活动正式任务，2PM各1Worker。按需create_thread已授权；失败且无任何回复立即停止创建，只读原请求，不重试另建，clientThreadId必须核验materialized。每份下级提示显式写唯一启动链、Role route、权属current、精确允许路径、阶段性整理/索引/历史责任、需展开历史对象和冲突链Worker→PM→Supervisor或Reviewer→Supervisor。普通技术先读实际Reference再自主选择；只有关键产品选择、范围冲突、未授权业务删除问用户。

等待PM的正常高层监控轮次也主动fresh查Zcode返回，不等用户提醒、不声称后台实时唤醒。自然调度/收口核验相关Reserve published/none具体原因；本轮F18为主线必需provider，PM00 composition禁投，两片均沿用Reference无新ID，#287未触发。固定Zcode启动提示只引用协作协议，不另写版本。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、dirty文档/index SHA2568c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e，禁止reset/clean/checkout/merge/rebase覆盖。c002原ref/完整归档及hash见交接，目录缺失来源不明。/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*、历任指定资源留存；#197/#201关闭但base暂停保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete，不猜目录消失主体。本轮PM/Worker归档后目录消失不推断主体。

主动监控上下文污染，尤其多轮PM通信后自检职责漂移。开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，再fresh持久化正式交接。遵守用户本轮新的明确停止指令。本次为实际HTTP入口交付后的正式接续，不为接管而接管。
```
