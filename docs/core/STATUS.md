# XUI 当前状态

更新时间：2026-09-14。以下为 Supervisor 最近核对的高层事实；Git/GitHub/Role 与代码使用前仍须 fresh 查询。

## 当前量化与活动任务

工程实现估算 **32.9%**。[基线统计](PROGRESS_2026-09-13.md)为181/534项、479/1571点；前轮C10-F01交付后的估算为 **192/534项、517/1571点**。PM04 F12/F18及PM00两次HTTP装配属于已有能力补强，不重复增加Function或点数。这是可定位主线实现覆盖，不是逐合同重新终验或端到端完成率。

持久 Draft、PM04 同事务身份读取、C10-F06 真实编译预览、C10-F03 完整替换与 C10-F02 局部编辑保存服务已交付；C02-F18/F20 HTTP adapters及PATCH/compile的真实Controller/router装配也已交付；其他编辑服务、其余HTTP入口和UI、Profile来源、Push/Apply及中心确认仍有缺口，不把内部预览称为完整网页或节点部署完成。

当前 Supervisor `01a09e94-c565-7d73-9579-3846fe7f9e8c` 由用户手动开启，实际 assigned cwd 为 `/work/xui`。
已核验自身 Astra/medium/full-access/never、用户自有环境与认证 ownership、sudo 和 GH wcyws；无需另建
worktree。前任 `01a09c55` 最终 completed/error=null 后已归档；#1288 MERGED/#1287 CLOSED，
接管 `origin/main=129fa143b5b0a9c4ba473d995d1c38a183ea7bbc`。用户已要求修正文档歧义并开始工作，
旧轮停止调度不适用于本轮。[用户原文](../archive/2026-09-14_USER_SUPERVISOR_SCOPE.md)。

唯一全局文档任务 [#1291](https://github.com/wcyws/xui/issues/1291) 修正启动目录、职责、停止作用域与生命周期，
[检查范围和发现](REVIEW_2026-09-14_ROLE_WORDING.md)保留可复核证据。共享 HEAD/index/dirty 内容保持不变。

新 PM17 `01a09ead-fcd3-7732-88ae-992dcec52956` 已实际分配 `f5b7/xui`，真实 Astra/medium/full-access/never
已核验，负责 [C02-F17 / #1292](https://github.com/wcyws/xui/issues/1292)。原 Worker 启动403，PM已确认token模型组不含Luna；按用户授权在原Worker任务切换Terra max后已恢复运行，未重复创建。PM负责继续验收与收口，不以阶段final代替持续监控。PM00真实GET装配仍等待该provider。原C10-F01 #1290 MERGED/#1289 CLOSED及独立5项证据保留在[前轮交付](SUPERVISOR_HANDOFF_2026-09-14_DRAFT_READ.md)，不重做。

## Zcode 返回验收

ZSB-R06 / [#291](https://github.com/wcyws/xui/issues/291) 已由前轮正式 PM06 独立验收。[PR #1265](https://github.com/wcyws/xui/pull/1265) MERGED 到 `zcode/docs-mirror`，merge `e67df8db3882e33de85cab06d9733ae028e8f6b3`；固定验收 head `c19fa351e3810b0a5c87a66cae19f5bf245c2063`，仅7个 `zcode_docs/artifacts/ZSB-R06/` 文件。接受/合并 artifact subtree 均为 `570a7f3578580e0a2342ca9b5b6f115dceeac615`；#291 CLOSED、codex-review 已移除、任务 local/remote branch 已清理。

[PM 独立验收](https://github.com/wcyws/xui/pull/1265#issuecomment-5654506050)证明 exact source→真实 BuildNodeIR/CompileNode→四份核心产物逐字节重现、12条Trace指针回解析、nil patch失败零产物与HY2认证变化负控、官方固定Core两份配置检查通过。[生命周期](https://github.com/wcyws/xui/issues/291#issuecomment-5654525795)已回读。此为隔离示例，没有 main 产品采用、Worker、Push/Apply/运行确认或覆盖数字增加。

PM06 README 的失效下游说明由 owning PM 审定为[精确替换片段](https://github.com/wcyws/xui/issues/298#issuecomment-5654521973)，留给后继 owning PM06 正常领域任务落盘；不越过 #1265 artifact-only 与本 Supervisor 全局路径。Supervisor 持续在正常高层监控轮次核对返回，不声称后台实时唤醒。前轮F20为主线必需provider、PM00 composition禁投的none依据保留在交接。前轮PM17 F01为后继C02-F17必需provider，沿用3x-ui2730e4d且没有新Reference ID；#287触发条件与PM短回执已核验。本轮自然调度fresh查询无codex-review返回；F17是PM00下一步必需provider，不能外投等待。#287新增Reference ID条件未出现，不制造任务，不把旧#291再接回。

## 接管结果

本轮沿唯一启动链核对最新 main 的 current 文档和前轮 DRAFT_READ/COMPILE_HTTP 交接，读取相关
PRODUCT/ARCHITECTURE、PM17/PM00 current、精确 F17/F01/F08 与真实 app/router 依赖。没有重扫 Function
计数或重验已交付产品。共享 index SHA256、c002 原ref/完整归档 hash 与六个 PM17 保全ref一致；保全目录及
历任指定证据继续保留。前任的 assigned worktree 是其历史事实，不是本任务目录要求。

## 已交付能力

- **配置读取与初始化服务**：C10-F01 [#1290](https://github.com/wcyws/xui/pull/1290) MERGED `d88e0deb47d9284fb6ceaa9fa9bfcc65540fdcbb` / #1289 CLOSED。`NewGetService(DraftGetter,NodeClientLister).GetOrCreateDraft(ctx,nodeID)`返回持久Draft及独立NodeClients只读视图（JSON draft/node_clients），真实F21后F08各调用一次；缺行version1未配置空态，已有Draft不改Document/version/时间，身份不持久化且不含凭据。F08失败零view/原错误但已完成初始化保留，不承诺跨读取原子性。[PM独立验收](https://github.com/wcyws/xui/pull/1290#issuecomment-5655945670) fixed `d14f7b96`通过5项定向测试，真实migration/SQLite/F21/F08、reopen、身份刷新及错误边界均证明。验收/PR-final/merge drafts树均`250dd9fd4bf46525246de0b18385700f856684b8`，final/merge全树`9a9bc1805f5c6fdc9954ab9312af30fd5fc45427`。仅get.go/get_test.go及4授权文档；README F20已按#1286改为已消费。[最终包](https://github.com/wcyws/xui/issues/1253#issuecomment-5655961746)已回读，PM/Worker自然最终归档，分支无。HTTP GET/真实装配留后继，内部服务不表示UI/Push完成。

- **Controller真实编译预览入口**：PM00 C00-F04/C02-F01补强 [#1286](https://github.com/wcyws/xui/pull/1286) MERGED `0f51283f` / #1285 CLOSED。同一DB/transactor/Draft+Client repositories→既有PreviewService→Services.DraftCompiler→BuildRouter注册`POST /api/v1/nodes/{id}/draft/compile`。PM[独立验收](https://github.com/wcyws/xui/pull/1286#issuecomment-5655586117) fixed `af29b73f` 的17项相关测试通过：真实PATCH保存与真实Client/Binding→JSON/Config/Trace，成功/失败完整Draft不变、缺行不插入、重开一致，optional/API/SPA保持。验收/final/merge app树 `3511699b7ebb3f46f9d835ac1c2808e273c65e2b`、httpapi树 `a80899207a89d3ce1bda54b2b5ea56c80ade526e`一致，final/merge全树 `cc445e7933a4f21f47e1474ff7305c5cfb0af068`。4产品文件与5授权文档已进main，无新Function/DTO/provider/默认/override；[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5655651303)已回读。两Role自然最终归档、产品分支无；目录移除主体未核实。预览不改版本/applied，不代表UI/Push/Apply闭环。


- **配置编译预览HTTP适配器**：C02-F20 [#1284](https://github.com/wcyws/xui/pull/1284) MERGED `3788b987`、#1282 CLOSED。`NewCompileHandler(DraftCompiler)`一次消费真实F06，返回12项顶层snake_case产物；`json`为可读JSON对象，身份映射/Validation/Trace保持真实provider值。请求`{}`，不接受target/Core/API/patch override。PM[独立验收](https://github.com/wcyws/xui/pull/1284#issuecomment-5655362586) fixed `5a0dcb23` 的7项定向测试通过：真实HTTP→F06→迁移/SQLite/PM04→BuildNodeIR/CompileNode，最终JSON/config及真实身份/Trace指针，成功/失败保存值不变与reopen、缺Draft零插入。验收/final/merge adapter树 `2c42acb624d4570a015ded961e2a38cd1bcf0233`、final/merge全树 `5d518ed9dfa997aa62bb83b7b6c4cc64ca8167ad`一致；产品仅compile.go/compile_test.go。README/task/精确catalog及PATCH已装配纠正已进main，[最终包](https://github.com/wcyws/xui/issues/1253#issuecomment-5655383179)已回读。PM/Worker自然最终归档，产品分支无；Worker归档后目录消失主体未核实。生产compile router/app已由PM00 #1286实际接入，不表示Push/Apply或网页闭环。


- **Controller真实配置保存入口**：PM00 C00-F04/C02-F01补强 [#1280](https://github.com/wcyws/xui/pull/1280) MERGED `0ff2f4c7`、#1279 CLOSED。同一DB/transactor构造真实Draft repo/service→Services→BuildRouter注册`PATCH /api/v1/nodes/{id}/draft`。PM[独立验收](https://github.com/wcyws/xui/pull/1280#issuecomment-5655134613) fixed `e9fb388f` 的15项相关测试通过：真实HTTP四组保存version2、局部outbounds清空version3及未选组保持、数据库重开完整Draft含NodeID/时间戳一致，既有optional-component/API/SPA检查保持。验收/final/merge app树 `35c839cae61d384fad0d97b5c5488179dda825b2`、httpapi树 `8c9931788d8e9062367fab42a776b9de8eccb346`一致，final/merge全树 `1832ee5f8faa641717d9ead9ceb04e32e8ca578f`。4产品文件与4授权文档已合入，catalog仅C00-F04/C02-F01；provider/domain/store/common/handler/migration/go.mod不变，无新Function或拓扑。[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5655162562)已回读，PM/Worker自然最终归档、分支无；Worker归档后目录消失主体未核实。保存只代表中心持久化，不代表节点Apply、网页编辑或部署验收。


- **局部配置保存HTTP适配器**：C02-F18 [#1278](https://github.com/wcyws/xui/pull/1278) MERGED `99f94bda`、#1277 CLOSED。`httpdrafts.NewPatchHandler(DraftPatcher)`把四组可选HTTP输入适配到真实F02，成功返回实际持久Draft；未选保留、列表完整替换/空列表清空、RawPatch三态和大数保持。PM[独立验收](https://github.com/wcyws/xui/pull/1278#issuecomment-5654986123) fixed `da9aded4`，5项focused测试通过，证明真实HTTP→F02→迁移/repository→重开读回及必要错误路径。验收/Worker/final/merge adapter树均 `bb69302f64c074e02ea19bcc0a78a18da3ffe898`，final/merge全树 `acec176df7e85b596c7d6dc78724a9850911fa54`。产品仅handler.go/handler_test.go；PM README/task及精确catalog/API已进main，[最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5655007804)已回读，PM/Worker自然最终归档、产品分支已无。归档后Worker目录消失来源未核实。全局BuildController/BuildRouter已由#1280实际消费；不是Push/Apply或网页编辑闭环。


- **局部配置编辑保存**：C10-F02 [#1274](https://github.com/wcyws/xui/pull/1274) MERGED `94515d2c`、#1273 CLOSED。`NewPatchService(realRepository).PatchDraft(ctx,nodeID,Patch)` 仅替换显式提交的typed Inbounds/Outbounds/Core/RawPatch字段组，未选保留；F21读取/创建→已读Version+1→F22真实保存读回。新行首次patch为2、空patch仍递增；不接收Traffic Policy/Quota，不改F03显式版本合同、不推进applied。PM[独立验收](https://github.com/wcyws/xui/pull/1274#issuecomment-5654761002) fixed `e9d8987f` 的4项定向验证通过，证明真实迁移、连续保存、未选字段保持、重开读回与必要错误路径。验收/final/merge drafts树均 `e6b71099bc899a11d84d4fb820464d992a73c979`，final/merge全树 `d05d0e185e3fc66f604531e97c23925adb25ab32`。仅新增patch.go/patch_test.go，store未变；PM README/task/catalog已进main，[最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5654779740)已回读。PM/Worker自然完成归档、产品分支无；07ff目录归档后消失的执行者未核实。F18及真实Controller/router已由#1278/#1280接入；其他caller/Push尚未接入；两个repo调用各自事务，不声称跨调用原子性或CAS。


- **完整配置替换保存服务**：C10-F03 [#1270](https://github.com/wcyws/xui/pull/1270) MERGED `51b460e3`、#1269 CLOSED。`drafts.NewReplaceService(realRepository).ReplaceDraft(ctx,input drafts.Draft)` 在 schema 检查后一次消费真实 F22 Save，返回实际持久结果；目标 NodeID/完整 Document/显式 Version 由 caller 提供，保留数据库时间语义。失败零结果、保留 cause；不隐式建行、递增版本、merge/default 或推进 applied。PM [独立验收](https://github.com/wcyws/xui/pull/1270#issuecomment-5654590518) 在 `907261e5` 运行5项最小测试，真实迁移→创建→两份完整替换→重开读回及必要错误路径通过；验收/final/merge drafts 树均为 `170e41a5ed030e40b4f747a1926a2977f48bb1e7`，final/merge全树 `4631509c77d6c6c9fb407bdfb675517032adbca6`。仅新增 replace.go/replace_test.go，store未变；PM17 README、task及精确catalog已合入。三个后继caller、HTTP/app、Push仍未接入；F02已由#1274独立交付。[PM最终证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5654606196)已回读；PM/Worker自然完成并归档，本轮分支已无。

- **真实持久配置编译预览**：C10-F06 [#1264](https://github.com/wcyws/xui/pull/1264) MERGED `b4c8467b`、#1263 CLOSED。`drafts.NewPreviewService(tx,draftReader,clientReader).CompilePreview(ctx,nodeID)` 在一次短事务内通过 Draft GetTx 与 PM04 两个 Tx 入口读取真实持久配置、绑定、凭据和统计身份，结束事务后按实际成员/协议调用 BuildNodeIR→CompileNode，返回完整产物与 Trace。Core/target/API/patch 来自保存 Document；纯读不创建或推进版本/applied。PM [独立验收](https://github.com/wcyws/xui/pull/1264#issuecomment-5654339952) 的9项定向验证通过；验收/final/merge drafts 树 `be1773f2d6b7dc61317b8b86792d22516d02a57f`、store/drafts 树 `3ef2a243d20ab9058d70958da5b9a0a2477331bc` 一致，final/merge 全树 `22180390faec0a2f95dd536b377cde0c452e9f45`。产品仅 preview.go/preview_test.go、store/drafts/get.go/get_test.go；[最终证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5654355055)已回读，PM/Worker自然完成归档，本轮分支已无。Worker目录移除来源未核实，不推断主体。该编译预览已由#1284/#1286接入真实HTTP/app；已交付保存服务见上方，Push尚未接通；无 Profile provider 时保持真实解析错误。

- **同事务用户与绑定读取**：C01-F12/F18 补强 [#1266](https://github.com/wcyws/xui/pull/1266) MERGED `be7189c6`、#1262 CLOSED。显式 `GetTx`/`ListBindingsByNodeTx` 只使用 caller 提供的事务，返回原 GlobalClient/NodeClientBinding，保持真实凭据和独立统计身份；不生成身份、过滤资格或管理事务。PM [独立验收](https://github.com/wcyws/xui/pull/1266#issuecomment-5654167666) 通过真实 SQLite 未提交数据/已结束事务及既有直接读取链验证；验收/final/merge store/clients 树均 `d686215dd216f01086087edd3000c5d536dbb9da`，final/merge 全树 `c14db57ffce7a790e79de84e18b2b3f03434f0bd`。PM17 已由 #1264 实际消费；PM04 最终返回并归档，[生命周期证据](https://github.com/wcyws/xui/issues/830#issuecomment-5654184065)已核对。

- **持久 Draft 修改保存**：C01-F22 [#1259](https://github.com/wcyws/xui/pull/1259) MERGED `3181184a`、#200 CLOSED。`Save(ctx,input drafts.Draft) (drafts.Draft,error)` 真实 UPDATE 并在同事务读回，保存 caller Version、保留 DB CreatedAt、本次 UTC UpdatedAt，NotFound 不插入、失败零结果及 cause 保留。产品仅 save.go/save_test.go；PM [独立验收](https://github.com/wcyws/xui/pull/1259#issuecomment-5653885476)证明真实迁移→创建→保存→reopen 读回、typed/Core/patch与最小错误行为。验收/final/merge store/drafts 树均为 `5f58fe7c9b7e6bc5e98fd02a70ade07103b76025`，final/merge 全树 `02bc3f4097cf887fad8ab92372e21484a963d7a4`；[最终证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5653907999)已回读，PM/Worker自然返回归档、本轮分支已无。Worker目录/登记归档后消失的来源未核实，PM已[撤回未经核实归因](https://github.com/wcyws/xui/issues/1253#issuecomment-5653914535)。F01/F02/F03/F06与PATCH/compile已交付；未接入的读取HTTP/UI/Push见上方当前任务与下方能力缺口。
- **持久 Draft 初始化与读取**：C01-F21 [#1254](https://github.com/wcyws/xui/pull/1254) MERGED `36077d58`、#196 CLOSED。`storedrafts.NewRepository(db,tx)` 与 `GetOrCreate(ctx,nodeID) (drafts.Draft,error)` 使用一次真实事务读取/创建 typed Document；生产 migration 2008 已注册。Core 初始明确未配置，不生成业务身份/监听或默认元数据；patch absent/null/value 保留。PM [独立验收](https://github.com/wcyws/xui/pull/1254#issuecomment-5653764173) 覆盖生产迁移、创建/幂等/reopen 与 typed/patch 读回；8个产品文件从验收到 merge 未变，final/merge 全树同为 `26174ec398c14e4d2f276c4834b5be4d54c5e096`。[Supervisor 生命周期核对](https://github.com/wcyws/xui/issues/1253#issuecomment-5653794738)已落盘，PM/Worker自然完成归档、本轮分支已无。本片SQL seed仅证明读取；真实修改保存和预览分别由F22/F06交付，Push仍未闭合。
- **完整配置编译**：C17-F01 [#1246](https://github.com/wcyws/xui/pull/1246) MERGED `f5b411fc`、#1245 CLOSED。`CompileNode(CompileInput) (CompiledNode,error)`消费同次PM05聚合及显式统计身份、Core/version/APIAddress和patch presence/value，真实组合已有片段，返回一致的final Config/JSON、身份/成员映射与trace；错误零产物。PM独立定向验证和官方Xray26.7.28对未patch/合法patch完整配置的实际检查通过；验收/final/merge compiler树同为`522424634439410d8a1053e2254cf22e3e678388`。[最终证据](https://github.com/wcyws/xui/issues/298#issuecomment-5653521238)已回读，PM/Worker自然完成并归档，产品分支已无。当前renderer版本范围不等于永久产品版本限制，官方配置检查不等于节点Apply或中心确认。
- **完整节点输入聚合**：C11-F04 [#1242](https://github.com/wcyws/xui/pull/1242) MERGED `02f88452`、#1241 CLOSED。`xraymodel.BuildNodeIR(NodeBuildInput) (NodeIR,error)` 同次生成 resolved neutral、typed入站/出站、真实warnings/validation及neutral fingerprint；按stable ID和实际ClientRefs投影成员。PM独立验证真实compiler消费、跨协议身份、stream/advanced保留、错误零产物与输入不变；验收/final/merge产品树同为`d2d80b410f83ea898aa0201d4c2f756316a3f524`。[最终证据](https://github.com/wcyws/xui/issues/22#issuecomment-5653337409)已回读，PM/Worker自然完成并归档，产品分支已无。该片未包含总配置官方Core验收或保存/Push；总编译和预览能力见各自已交付条目。
- **最终配置追踪**：C17-F10 [#1233](https://github.com/wcyws/xui/pull/1233) MERGED `b1d25251`，#1231 CLOSED。`BuildCompileTrace(ir.NodeIR, finalJSON)`输出稳定对象ID到实际RFC6901路径，缺失/歧义返回nil+错误。PM独立验证真实compiler/patch输出、重排和路径回解析通过；merge全树与final相同，compiler subtree为`39bf55fcfe7b40ef44b9b5a7f6ce7ab5d077c852`。[#298最终证据](https://github.com/wcyws/xui/issues/298#issuecomment-5653042531)已核对，PM/Worker自然完成并归档、产品分支无；归档后Worker目录消失来源未核实。C17-F01已消费F10，PM17 C10-F06已由#1264接入并直接使用返回Trace。
- **高级配置合并与保护**：C11-F07 RFC7396 helper [#1226](https://github.com/wcyws/xui/pull/1226)，C17-F07 [#1228](https://github.com/wcyws/xui/pull/1228) 已合并。ApplyRawPatch 消费唯一 helper，保护必需本地 API、统计与中心管理的身份关系，合法高级字段保留，冲突返回字段错误和 nil。PM 原验收包含 Go1.27.1 定向测试与官方 Xray26.7.28 的配置/实际 StatsService、HandlerService 验证；本轮只核对交付与验收证据，不替 PM 重新终验。详见 [PM06](../pm/PM06/README.md)及其任务。
- **稳定身份与管理 API**：C17-F02 [#1212](https://github.com/wcyws/xui/pull/1212) 同次输出真实入站 JSON、持久 ClientID/CoreEmail 与精确成员映射；C17-F06 [#1216](https://github.com/wcyws/xui/pull/1216) 提供显式 loopback 管理 API 与前置规则片段。既有独立官方 Core 验证见[编译交接](SUPERVISOR_HANDOFF_2026-09-13_COMPILER.md)。
- **VLESS 认证移除**：N04-F08 [#1200](https://github.com/wcyws/xui/pull/1200) 与真实消费者 N06-F06 [#1205](https://github.com/wcyws/xui/pull/1205) 已交付；仅对给定真实 email/tag 执行热移除，不承诺存量连接全部断开或完整额度执行。
- **单运行配置基础**：Bundle v2/直接消费者 #1172、候选/Bundle检查 #1174/#1176、单运行状态存取及 IPC/PM09 读取 #1184、服务绑定 #1194 和 Core 启动原语 #1190 已交付。字段/接口及最小验证继续由 [PM07](../pm/PM07/README.md)、[PM08](../pm/PM08/README.md)持有；这些基础能力不等于完整 Apply。
- 文档全面集成 #1168 与后续参考优先/身份批准规则已进入主线；[审查范围](REVIEW_PROGRESS.md)只证明报告中的实际阅读和验证，不代表全产品完成。

## 尚未闭合与下一依赖

1. **中心编辑与入口接线**：typed Document/GetOrCreate/Save、PM04 Tx 读取和 PM17 C10-F06 同次冻结/预览已经交付。C10-F03 完整替换与 C10-F02 局部保存服务已交付；F18/F20 HTTP adapter与PATCH/compile的真实Controller/router装配已交付；仍缺其他 C10 service、其余Draft HTTP入口/UI及真实 Profile provider；没有 Profile provider 时按真实 resolver 报引用错误，不伪造配置。PM03→PM01 同源 Agent API 配置传写尚未接线，不能以已有 Agent config reader 冒充来源。继任按 fresh catalog/实际调用选择最小依赖闭合任务，不重做 C01-F21/F22、C11-F04、C17-F01、C10-F06/F03/F02、C02-F18/F20、C10-F01与两项真实装配。C10-F01已由#1290交付真实读取/初始化及独立只读绑定视图；下一步C02-F17及PM00真实GET装配，继续沿F21未配置空态，不造默认。
2. **策略与资格**：PM10 C23-F09 要消费同次最终编译产物、冻结身份及资格；N06-F01/F05 的评估/执行、跨节点用户贡献入账与资格同步、生产 Agent composition 仍未闭合。节点 counter/collection-policy 已有，不能再次写成持久层整体缺失。
3. **真正部署生效**：PM07/08 的 revision/Bundle 绑定、N07-F04/N08-F06、限制重施加及真实运行记录仍未闭合；N07-F08 缺可信 revision 来源。中心必须按真实节点运行结果推进已应用状态，unknown、上传、语法检查或 policy 落库都不是 Apply 成功。

上述是能力缺口，不是恢复旧stack的队列。PM17 README与API_COMMANDS的PATCH待装配已在#1284纠正，API_COMMANDS的F20消费状态已在#1286同步；PM17 README的F20生产装配待接段落本轮已由#1290按#1286替换为已消费。PM04旧“PM17待消费”下一owning PM04按#1264修正；PM06精确片段和更新责任见上方Zcode段。Supervisor不越权、不为记录另开旁支。继任fresh选择读取/其他编辑入口或其他真实依赖闭合任务，不重复F20。内部预览及HTTP接通不代表真实systemd节点部署、HY2 enforcement或端到端可用。

## 裁决与保全

中心保存/显式 Push、节点单运行配置、节点额度独立和用户额度跨节点、离线继续服务与补账、高级 patch 不改受管用户/认证关系均沿用 [PRODUCT](PRODUCT.md)。已批准并完成的旧 Bundle/A-B 状态迁移不重问；整个数据库、物理配置/二进制和失败恢复删除未授权。Zcode 公开异步接口按既有协议运行，历史 Zcode/Dependabot Open PR 不自动恢复为新任务。PM自然判断相关Reserve，Supervisor核验短回执，不专门找活。

共享 `/work/xui` 的 HEAD 保持 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，它不是产品最新基线。原 index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e` 已 fresh 复核；本 Supervisor 的实际 cwd 是该共享目录；仅以最新ref读取及独立临时index交付自身文档，不改共享HEAD/原index/dirty内容，不reset/clean/checkout/merge/rebase覆盖保全成果。前任 c002 目录此前缺失的原因未确认；原 ref 9dbd7b90 与完整文件树归档继续保全，不反复重建或推断清理来源。其他历史资源不清理。

前任原文档备份和接管证据位于 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65`。此前指定保全包继续保留，存在性在使用前核对，不从旧文档推断资源仍在。当前工具链位置由 owning PM 使用前自行核验。

PM17 六级旧 stack 的 exact heads、逐级独有提交与 base 关系已由 [#1253 保全记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)固定；`/tmp/xui-pm17-f21-preservation` 与 `refs/pm17-preserve/pr-*` 继续保留。旧 #197/#201 已关闭，其分支仍作为旧 stack 的依赖 base 暂停保留；#209→#211→#213→#215 尚未接管/验收，不因前序关闭强删或改写依赖。
