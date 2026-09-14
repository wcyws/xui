# Supervisor 交接：编译预览 HTTP 实际入口（2026-09-14）

Supervisor `01a09c08-5794-7c00-9e45-99200ac78274`在实际assigned `a53d/xui`接管，已交付C02-F20与PM00真实编译预览Controller装配。接管阅读和两PM多轮通信累积上下文负担后冻结新Function，已等全部PM最终短包返回；native completed/error=null和归档均核验，无待返回Role。唯一全局文档#1281/PR#1283收口后正式继任，持续工作授权不停止。

[本轮完整用户委派](../archive/2026-09-14_USER_DRAFT_HTTP_CONTINUATION.md)已逐字保全；前轮PATCH交付证据见[HTTP保存交接](SUPERVISOR_HANDOFF_2026-09-14_DRAFT_HTTP.md)。继任从assigned docs/README.md走唯一启动链，全文读本交接，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION，按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current与精确catalog；不重扫全仓/历史或重验已交付产品。

## 接管与职责

本任务真实rollout `gpt-6-astra/medium/danger-full-access/never`，capi自有HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth ownership、sudo uid0及GH wcyws均已核验。前任01a09bcb已短确认归档。接管main `21412d1da82143e688ba96dd670e27da4b2673a4`，#1276 MERGED/#1275 CLOSED，全树28a9dfcf，最终回执5655218179已回读。

产品最新main `0f51283ff59d1a2a54b32f2c850b9ae55b550571`；最后文档main以#1283 merge为准，继任fresh核验#1283/#1281终态。Supervisor只处理全局文档、PM派遣、关键裁决及高层证据；实现、终验、返修、产品合并与Worker生命周期归PM。本轮未越级处理Worker或重跑产品终验。

## F20适配器交付

PM17 `01a09c0d-cdd2-7e22-8af9-275fda494e00`，assigned f96d/xui。#1282 CLOSED / [#1284 MERGED](https://github.com/wcyws/xui/pull/1284) `3788b987ac21ce16236f9c3c74dad3d73f375f1c`。仅新增 `internal/controller/httpapi/drafts/compile.go`、`compile_test.go`，既有PATCH/common/domain/store/compiler/router/app/migration不改；README/task/精确catalog与授权F18 API_COMMANDS失效句纠正均已main。

`NewCompileHandler(DraftCompiler)`一次调用 `CompilePreview(context.Context,string)(compiler.CompiledNode,error)`。POST `/api/v1/nodes/{id}/draft/compile`，客户端body `{}`；common空DTO解码保留null/unknown的原生接受语义，但不形成override，空/错误类型/尾随body400。成功200，完整12项顶层snake_case：node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/warnings/validation/trace；json以RawMessage输出最终对象，其余嵌套provider值原样。NotFound404，其他沿common映射（private compiler code500），直接方法保留cause/writer error。无保存、创建、版本/时间/applied修改或Push；缺Profile保持真实resolver失败。

[独立验收](https://github.com/wcyws/xui/pull/1284#issuecomment-5655362586) fixed `5a0dcb23bf1885ebb86830d44b64fe749cefd8a4`，fresh `go test -count=1 -v ./internal/controller/httpapi/drafts -run '^TestHandleCompileDraft'` 7项PASS；真实HTTP→F06→production迁移/SQLite/PM04→BuildNodeIR/CompileNode，JSON/config等价、真实身份与Trace指针、成功失败持久不变/reopen、缺Draft零插入、缺Profile真实错误。gofmt/diff-check通过，无重复Core终验。日志 `/tmp/xui-pm17-f20-evidence/pm-tests.log` 已核验存在。

Worker final `2d4053b502c2b5829d4ff52ba2673a4b4a9875c2`、PM验收、PR final `dcfc0069d587fe5f5221aebdd69d98b34fc9c145`和merge的adapter树同为 `2c42acb624d4570a015ded961e2a38cd1bcf0233`；final/merge全树 `5d518ed9dfa997aa62bb83b7b6c4cc64ca8167ad`。Supervisor已fresh核对树/metadata/current并回读[最终包](https://github.com/wcyws/xui/issues/1253#issuecomment-5655383179)。Worker `01a09c13-301c-7232-b0d0-e667df78958a`自然最终归档，PM native最终后Supervisor归档并回读；产品分支 `codex/pm17-c02-f20-1282` local/remote无。a6f6目录归档后消失主体未核实。

## 真实Controller装配

PM00 `01a09c14-7297-7182-9a1e-e853ac2793f9`，assigned e4e2/xui，先只读准备，F20最终合并核验后获放行实施。#1285 CLOSED / [#1286 MERGED](https://github.com/wcyws/xui/pull/1286) `0f51283ff59d1a2a54b32f2c850b9ae55b550571`。这是C00-F04/C02-F01补强，不增加Function计数。

真实链：同DB/transactor/Draft+Client repositories→既有 `NewPreviewService`→`Services.DraftCompiler`→`BuildRouter`注册POST→F20/F06/CompileNode。仅4产品文件controller.go、draft_compile_test.go、router.go、router_test.go；5授权文档为PM00 README/task、两catalog仅F04/F01字段、API_COMMANDS仅F20实际消费状态。无新DTO/provider/默认/override/Profile/迁移/调用拓扑。

[PM独立验收](https://github.com/wcyws/xui/pull/1286#issuecomment-5655586117) fixed `af29b73f9d7a9e6b03029809784748018fec42d8`：`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`，app9/router8共17项相关测试PASS。真实迁移/SQLite、已有PATCH保存Document及真实Client/Binding→正式POST，最终JSON/Config/Trace含真实凭据与独立统计身份；成功与真实raw-null失败完整Draft不变、缺行不建、重开一致，optional-component/API/SPA与route_count18保持。不是部署/Apply或全Core终验。

Worker fixed `0807cabd36529919d21dbc8f0b8f40db65f6a853`、final `3d89c49a50cca89e77243b489d9034d04ba94a0e`，PR final `248930faa31dca660ec01cd3460a6b9aafef25c5`。验收/Worker-final/PR/merge app树 `3511699b7ebb3f46f9d835ac1c2808e273c65e2b`、httpapi树 `a80899207a89d3ce1bda54b2b5ea56c80ade526e`一致；final/merge全树 `cc445e7933a4f21f47e1474ff7305c5cfb0af068`。Supervisor已fresh核对并回读[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5655651303)。

Worker `01a09c2f-72b0-7be1-824d-f226bbf6dcac`自然completed/error=null，clean final后由PM归档并回读；215d目录/登记消失的主体未独立核实。PM native completed/error=null后Supervisor归档并回读。原分支 `codex/pm00-draft-compile-composition-1285` local/remote无；PM归档前clean detached at merge。两PM/Worker均使用自有capi环境、真实规定模型权限，无待返回Role。

## 后继与文档责任

实现估算191/534项、514/1571点32.7%，仅在前轮基线上增加F20一项三点；两次PM00装配不重复计数，不是端到端完成率，不重扫计数。PATCH与compile均已实际接通，不得继续写成全部HTTP/app缺失，也不能当作GET/UI/Push完成。

fresh选择C10-F01/C02-F17读取、其他编辑服务及真实HTTP入口、真实Profile；或同源Agent API writer、PM07/08 Push/Apply/中心确认、PM10策略/资格/贡献账本。F01旧“默认Draft”服从F21明确未配置空态，不造默认。F02版本递增与F03显式版本边界沿前轮交接，无CAS/跨调用原子性承诺。

PM17 README中F20生产装配待接段落（91、139、149–157、207附近）由下一owning PM17正常领域任务按#1286替换；API_COMMANDS F20已同步。PM04旧“PM17待消费”按#1264修正；PM06[精确替换片段](https://github.com/wcyws/xui/issues/298#issuecomment-5654521973)由下一owning PM06落盘并按F03/F02/F18/F20及真实装配刷新。Supervisor不越权领域文档、不为这些记录单开旁支。

## Zcode与保全

本轮每个正常等待/调度/收口轮次主动fresh检查返回，最终无codex-review/zcode-ready项；不声称后台实时通知。F20是PM00必需provider，PM00 composition禁投，两片沿用3x-ui `2730e4d`且无新Reference ID触发#287，none理由已核对。#291/#1265已由前轮PM06独立验收，仅合mirror `e67df8db3882e33de85cab06d9733ae028e8f6b3`，fixed `c19fa351e3810b0a5c87a66cae19f5bf245c2063`、7个artifact路径，Issue CLOSED/分支无，不再接回。固定启动提示只引用ZCODE_COLLABORATION。

共享 `/work/xui` HEAD `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`、index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`收口再次一致，dirty文档保全；禁止reset/clean/checkout/merge/rebase覆盖。

c002原ref `codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；完整归档 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65/predecessor-c002-full-tree-9dbd7b90.tar.gz`，SHA256 `bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66`再次一致。目录缺失来源不明，不重建或猜主体。

`/tmp/xui-pm17-f21-preservation`与六个`refs/pm17-preserve/pr-*`仍在：197=`2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`，201=`0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`，209=`fdbe186fed85b6200d4eb4528e5087af15d168b3`，211=`cf9c871c6cfb46436c8e3829fb144452e7d200d1`，213=`5cf9d059b299fcd02196bd309c4da9af0658b1a1`，215=`95d95cf0e869a637c1871728e0a696d32c483d46`。#197/#201关闭但保全依赖base，#209→211→213→215仍OPEN且独有提交未处置；不盲复/rebase/delete。旧PM04等stack同样保全。

前轮指定证据和本轮F20日志存在；`/tmp/xui-pm17-f02-evidence`、`/tmp/xui-pm17-f03-evidence`、`/tmp/pm06-r06-acceptance-ncu5i15e`再次确认。其他历任指定材料留存。工具链变更：F20 Worker报告安装/usr/local/go1.25（启动时PATH缺Go），无go.mod变更；PM00独立验收使用既有Go1.27.1。下一PM按实际环境核验，不因普通环境问题升级用户。

本轮辅助材料 `/home/capi/.codex/task-artifacts/xui-supervisor-01a09c08`。全局收口证据由#1281/#1283最终回执承载。

## 该次继任提示

以下任务目标/状态属于该次交接，不是新的启动规则。目录、Role 和生命周期直接按 current DELIVERY；Supervisor 不以独立 worktree 为前提。原始用户消息另存 archive，不受此执行说明修订影响。

```text
你是新的正式 XUI Supervisor，接续 01a09c08-5794-7c00-9e45-99200ac78274。用户已开启持续工作，旧停止仅约束旧轮。前任本轮实际交付C02-F20编译预览HTTP适配器及PM00真实Controller装配，接管阅读和两PM多轮通信累积上下文后冻结新Function，已等全部PM最终返回并自然归档，无待返回Role。不要恢复旧Role，不停在接管确认，不为完成接管再次转交；完成fresh接管后短确认并归档前任，随后持续选择最小主线，不等回复。

从本任务实际分配cwd的docs/README.md严格走唯一启动链，全文读docs/core/SUPERVISOR_HANDOFF_2026-09-14_COMPILE_HTTP.md，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION；按相关性读PRODUCT/ARCHITECTURE、PM17/PM00 current与精确catalog。不重扫全仓/历史/计数，不重验已交付产品，不手工另建worktree替代assigned cwd，不覆盖共享/work/xui的保全成果。核验当前用户自有HOME/CODEX_HOME/config/auth ownership、sudo能力、真实Astra medium/full-access/never和GH身份，不输出密钥。

先fetch并fresh核验origin/main、唯一文档#1283/#1281终态、Role与保全。产品main 0f51283ff59d1a2a54b32f2c850b9ae55b550571，最后文档main以#1283 merge为准。F20 #1284 MERGED 3788b987/#1282 CLOSED；PM00 C00-F04/C02-F01补强#1286 MERGED 0f51283f/#1285 CLOSED。HTTP POST /api/v1/nodes/{id}/draft/compile已经接真实BuildController/Services/BuildRouter：同DB/transactor/Draft+Client repo→NewPreviewService→DraftCompiler→NewCompileHandler→F06/CompileNode。请求{}（null/unknown沿common解码但无override），目标/Core/API/patch只读持久Document；完整12字段CompileDraftResponse顶层snake_case、json RawMessage可读对象，真实maps/Validation/Trace。成功200、缺Draft404不建行、其他错误沿common（私有compiler错误500），无Profile保持真实引用错误。成功/失败不保存、不改version/时间/applied，不Push。适配器7项、真实装配17项PM独立验收和exact trees/最终包见交接，不重跑终验。两PM和Worker已自然最终归档，产品分支无。

已有PATCH /api/v1/nodes/{id}/draft也已由#1278/#1280实际装配，四组inbounds/outbounds/core/raw_patch；未选保留、列表完整替换/[]清空，raw_patch carrier{present,value}保持三态/大数。F02读/创建→Version+1→真实保存，新行首次patch2、空patch仍递增；F03 caller显式Version不变，无CAS/跨调用原子性承诺。不要重复C01-F21/F22、C11-F04、C17-F01、C10-F06/F03/F02、C02-F18/F20及两项真实装配，不把已接通PATCH/compile当成GET/UI/Push闭环。

fresh选择最小后继：C10-F01/C02-F17读取及其他编辑服务/真实HTTP入口与装配、真实Profile来源；PM03→PM01同源Agent API写入；PM07/08 Push/Apply和中心实际运行确认；PM10策略/资格/贡献入账与执行。C10-F01旧“默认Draft”服从F21明确未配置空态，owning PM按current/真实Reference具体化，不造默认配置，不盲复旧stack。实现估算191/534项、514/1571点32.7%，不是端到端完成率；两次PM00装配属已有能力补强不重复计数，不重扫计数。

PM17 README的PATCH待装配已在#1284纠正；F20生产preview待PM00的段落（91、139、149–157、207附近）仍需下一owning PM17正常任务按#1286替换为已消费，Supervisor不越权、不为文档单开旁支。API_COMMANDS F20已由#1286同步。PM04旧“PM17待消费”下一owning PM04按#1264改；PM06 README精确片段在#298 comment5654521973，下一owning PM06落盘并按F03/F02/F18/F20及真实装配刷新。#291/#1265已独立验收PASS，仅合mirror e67df8db，fixed c19fa351、7artifact、Issue CLOSED/分支无，不再接回。

Supervisor产品主线常规文档范围为全局STATUS/ARCHITECTURE、本轮交接、USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER、archive索引/本轮用户原文；按GITHUB维护唯一文档Issue/branch/PR并收口，直接替换失效current，不堆顶部。普通产品实现、验收、返修、合并及Worker全生命周期由PM；Supervisor不读/管理Worker，只收PM短包核对高层能力、依赖、生命周期与全局文档。

正式Supervisor/Reviewer/PM Astra medium，Worker Luna max；最多5活动正式任务，最多2PM各1Worker。按需create_thread已授权；失败且无任何回复立即停止创建，只读原请求，不重试另建；clientThreadId必须核验materialized。每份下级提示显式写唯一启动链、Role route、权属current、精确允许代码/文档路径、阶段性整理/索引/历史责任、需展开历史对象和冲突链Worker→PM→Supervisor或Reviewer→Supervisor。普通技术先实际Reference再自主择优，只有关键产品选择、范围冲突、未授权业务删除问用户。

等待PM的正常高层监控轮次也主动fresh查Zcode公开返回，不等用户提醒、不声称实时后台唤醒。自然调度/收口核验Reserve published/none具体原因；本轮F20为主线必需provider、PM00 composition禁投，两片沿用3x-ui无新Reference ID触发#287。固定Zcode启动提示只引用协作协议，不另写版本。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、dirty文档/index SHA2568c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e；禁止reset/clean/checkout/merge/rebase覆盖。c002原ref/完整归档/hash见交接，目录缺失来源不明。/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*及历任指定资源留存；#197/#201关闭但base暂停保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete，不推断目录移除主体。

主动监控上下文污染和多轮PM通信后的职责漂移。开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，再fresh持久化正式交接；不以idle/阶段消息代替最终返回。遵守用户本轮新停止指令。本次为真实编译预览HTTP交付后的持续接续，不能为接管而接管。
```
