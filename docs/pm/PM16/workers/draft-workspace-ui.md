# 真实 Draft 网页工作区 — #1797

## 目标、职责与派遣

合同 v1，产品源基线 `2136b36affa77440b5062458667b80062a400963`；唯一实现 branch `codex/pm16-draft-workspace-1797`，唯一产品 [PR #1798](https://github.com/wcyws/xui/pull/1798)，由 PM 在 #1797/#5 登记。
Owner/integrating PM `PM16-1797`，直接上级 `SUPERVISOR`；唯一 Worker `WORKER-PM16-1797`，直接上级 `PM16-1797`。目标 [#1797](https://github.com/wcyws/xui/issues/1797)，领域 tracking [#5](https://github.com/wcyws/xui/issues/5)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。

可验收结果：现有 `/xray` 与 `/nodes/:nodeId/xray` 上选择持久 Node，编辑四组 typed Draft，显式保存并重读，刷新/DB重开保持编辑，显式校验并查看真实 Compiler 最终 JSON。之后可另行进入 `/deployments` 显式 Push。本次是 C29-F04 的生产消费子集，直接消费 C02-F08/F17/F18/F19/F20；本旧任务的生产子集不包含完整协议分栏、Client/Binding管理、Diff/Revision/Rollback；当前后继历史列表/恢复消费见文末。

PM assigned `/work/xui/.worktrees/pm16-draft-workspace-1797`。Worker assigned `/work/xui/.worktrees/worker-pm16-draft-workspace-1797`，由 PM 从包含本冻结合同的提交分配 **detached** 工作树；这是当前 DELIVERY 允许的明确模式，不创建第二 branch/PR。Worker 返回小步已验证 commits，由 PM 串行集成到唯一 branch。冻结 exact commit、真实 thread/turn 和配置在 #1797/#5 的启动回执与 PM `.local/pm16-1797/worker-created.json`。

Worker 初始 `gpt-6.1-sol/high`、never/full：普通跨前后端 consumer 的内聚实现用默认档；如自然新 turn 的实际难点需要升档，PM按 current DELIVERY 在原 thread内决定，禁止中断重建/恢复 accepted Role。PM actual `gpt-6.1-sol/max`，本轮是新目标新 Session。

通信仅 `/work/xui/tools/role-mailbox/role-mailbox`，消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`；本人与上级标识如上，操作按 [CODEX_ROLE_WORKFLOW通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。Worker首核实际env/config/auth权限/版本、thread/turn/model/effort/never-full、assigned detached/HEAD/allowlist后 `report --kind status`。只管理自己，无辅助agent授权。

## current合同与真实依赖

启动 [docs/README唯一链](../../../README.md) → USER_REQUIREMENTS/DELIVERY → 本任务；完整读本文件及 [PM16 current](../README.md)/[WEB](../WEB.md)。产品完整读取 PRODUCT“高级配置与用户身份”“中心保存与节点应用”“Agent配置合同”；框架读取 ARCHITECTURE“总体框架”“Xray配置有单一生成路径”“依赖方向”。四 Draft HTTP合同按 [API_COMMANDS](../../../catalog/API_COMMANDS.md#c02-f17-draft-get-http冻结)、PM17 README当前领域合同和下游示例读取；本任务消费合同不得改变 provider wire。

实际 provider/consumer：App 默认 `restApiClient` →现有 Xray routes →真实 Node list →GET/PATCH Draft → Controller同库真实PM17 Draft/PM04身份 →validate BuildNodeIR →compile同次保存模型/身份 BuildNodeIR/CompileNode →完整 JSON/maps/warnings/validation/trace。必要源码完整适用内容：`internal/controller/app/controller.go` 与 `httpapi/router.go` 的真实注册；`httpapi/drafts/{get,handler,validate,compile}.go`；`drafts/{document,types,get,patch,validate,preview,frozen_compilation}.go`；`store/drafts/{repository,save}.go`；`clients/list_node_clients.go`。nested carrier按 `types.go` 实际引用的 transport/security/advanced/outbound/ir structs 与 JSON tags，普通实现不能改大小写、漏原字段或做另一套schema。全部是只读既有provider；#1790/#1794仅定位依赖，不重做 Apply/Push验收。

## 完整消费行为

普通两P0入站专用显式local单删、已读Binding责任展示和原Clients明确取消单ID/原Save-同库新Controller/browser控件-完整Compile已接通，并经PM以原派前不同完整封存/新DB-key首次正常生产独立亲验；实际实现、完整证明及准备限制取[当前完整合同与验收](inbound-delete-form.md#pm-独立验收与产品边界)。原typed JSON/完整assign本已能表达业务；专用入口只改local，Binding独立Save、最后[]保行、disabled残留与Enabled悬空真实失败保持，运行仍须原显式Push；不实现C12-F03或managed来源猜测。

1. 公共 REST/动作边界：保留 `ok/request_id/data` 或 `error{code,message,details?}`；每次显式操作一次 same-origin fetch，Node ID 用路径编码，GET 无 body，PATCH JSON，validate/compile 固定 `{}`。ApiClient 返回既有 `Result<T>`，保 backend code/requestId/details，网络/无效响应显示实际错误；不应用 retry、polling、自动保存或 Push、mock fallback。选择来自真实持久 Node list（id/alias/host/ssh_port/credential_id/created_at/updated_at），不为当前缺失的 NodeDetail 造 online/region/版本。
2. **GET**：200 `DraftView{draft,node_clients}`。`draft` 是 `{node_id,draft_version,document,created_at,updated_at,last_applied_revision}`。Document schema 固定 `xui-draft/v1`，为 `{schema_version,inbounds,outbounds,core,raw_patch}`；Core 为 `{core_type,target_version,api_address}`；RawPatch 为 `{present,value}`。缺 Draft 由 F21 创建 version1、空列表、Core 三空字段、present=false/value=null 的未配置态；不补 API、Core、版本、监听、用户或 Profile 默认。F08 后续失败可保留已经提交的初始化，不能声称 GET 全过程原子回滚。已有 Draft GET 不写。
3. **nested carrier**：完全消费现有 `internal/controller/drafts/types.go` 与 F21 当前 typed 合同，不自造第二 schema。Inbound 编辑组保 `id/tag/protocol/listen/port/profile_refs/default_outbound_id/traffic_policy_ref/protocol_config/ui_only_fields/transport/security/sockopt/final_mask/xmux`；排除 managed Clients/ClientRefs 凭据副本。Outbound 是展平 neutral `ir.OutboundConfig` 加 `sockopt/xmux/mux/freedom/vless/hysteria2/wireguard/socks/http/blackhole` 的既有 typed arms，原未编辑字段、值、大小写和引用保持。`transport.Config`/`SecurityConfig` 等内层当前使用 `Kind/Raw/XHTTP/WS/GRPC/Hysteria`、`Kind/TLS/Reality`，不能擅自全转 snake_case。node_clients 当前实际为 `ClientID/Binding/XrayUserStatIdentity`，Binding 为 `NodeID/ClientID/InboundIDs/Enabled/CreatedAt/UpdatedAt`，原顺序只读展示，无协议认证凭据，不写入 Document。全局 Client/绑定、Quota/Traffic Policy 无本次 setter。
4. **PATCH**：只发四个可选组 `inbounds/outbounds/core/raw_patch`，沿 typed carrier；省略保留，显式完整值整组替换，`[]` 可清空；Core `{}` 合法未配置，组值 `null` 及顶层 null 拒绝。`{}` 合法且仍保存加一；新行首次 patch 为 version2。node_id/schema_version/draft_version/timestamps/last_applied_revision 不属于 Patch，不加别名或覆盖语义；unknown 依现有 handler 忽略，不自行改服务接受策略。F21读取→显式替换→已读 version+1→F22 真保存，两个 repo 调用无跨调用事务/CAS/并发合并承诺。成功200返回数据库实际 Draft，保原 applied ID、CreatedAt，本次 UpdatedAt；保存不 Push、不编译、不改身份/策略或节点状态。
5. **RawPatch/精度**：外组省略表示保留；`{"present":false,"value":null}` 表示取消；`{"present":true,"value":null}` 是显式 JSON null；`{"present":true,"value":<JSON>}` 原值保存。未知于编辑器的现存 typed 字段不得因打开再保存丢失；raw patch 的大整数 number 文本、false/0/null 不能被 JS 普通 parse/stringify 舍入或重写。保真 JSON/text 的最小实现由 PM16 自主选择；不为本次引入通用 schema/表单生成框架。高级 patch 不得绕开中心 managed 身份；实际 compiler 检查照常返回真实错误。
6. **validate**：POST `{}`，读的是后端已保存 Draft，不验证浏览器未保存文本，也不暗中保存。200 success data 是 `{valid,findings}`；配置失败仍可能 `ok:true,valid:false` 并含首个真实 finding，不能只看 envelope.ok。finding 为 `severity/code/message` 和可选 `object_id/object_type/path`；warning/路径原样，不承诺聚合全部错误。读取/事务故障没有报告，走 common error；缺 Draft404且不创建。模型校验不运行 Compiler，不表示 Core/API/raw patch/Push 检查已通过。
7. **compile**：POST `{}`，目标/Core/API/patch 全取同次保存 Document，无 browser override。200 data 完整保留十二字段 `node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/warnings/validation/trace`；`json` 是最终 JSON 对象，不是 base64/string 文件，不由 Web 重编译或根据 maps 拼回。maps 内层当前是 `ClientID/CoreEmail`、`InboundID/Tag/Protocol/ClientIDs`、`OutboundID/Tag/Protocol`；warnings 用 `code/message/object_id?/path?`，Validation 同上述 report，Trace 是 provider 原对象。成功失败均不创建/保存 Draft、改 version/time/applied、生成 revision 或 Push。缺 Profile 保真实 resolver 错误，不补假 Profile、不静默清引用。一个 validate 和另一个 compile 是两次独立后端读取，不能冒称跨请求原子快照。
8. **错误和 UI 状态**：坏 JSON/类型/尾随值经 backend 为400 `API_BAD_JSON`；通用 invalid400 `INVALID_ARGUMENT`、missing404 `NOT_FOUND`、unavailable503 `UNAVAILABLE`，私有码/未知500 `INTERNAL_ERROR`，保当前 common 映射而不新增 `API_DRAFT_*` code。浏览器 JSON 语法未完成时显示编辑错误并保文本，不发送坏 Save；保存失败保用户文本，不标已保存；validate/compile 错误不制造成功产物。明确分开本地未保存、中心保存、校验通过、编译预览和最近确认应用标识。`last_applied_revision` 非空不足以证明当前新编辑已应用；compile 回包没有源 Draft version 字段，不给它捏造版本绑定。显示为本次后端读取预览，后续编辑/保存使旧预览不能冒充新内容。实际 applied 继续只取已有 Push/Task 后端事实。

上述合同沿 current PRODUCT、PM17 README、API_COMMANDS 四段和实际 DTO；普通 editor 技术选择不需要用户再设计界面。保留既有 mock/rich UI 的业务代码；新增真实工作区不能被旧 getNode/getXrayConfig unavailable 遮挡。若 PM 决定删除旧业务区域，仍须沿原链遵守用户删除确认，本推荐没有该删除授权。


## 写入范围与冲突

Worker允许产品写入仅：

- `web/src/pages/XrayPage.tsx`；
- `web/src/api/ApiClient.ts`、`types.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`、`index.ts`；
- `web/src/styles.css`；
- `web/tests/restApiClient.contract.test.mjs`、`web/tests/XrayPage.component.test.mjs`（新）；
- `web/package.json`、`web/package-lock.json`仅在保真 JSON 确需直接依赖时，不升级无关依赖。

Worker仅在本任务“Worker证据”章节记录实际实现、Reference、验证/commits/证据入口；自有 ignored `.local/` 和现有 build ignored产物可写。PM 单写 README/WEB、本任务其他章节与以下授权catalog，共同进入同一产品PR。

PM catalog逐字段权限：`active_function_ownership.csv`/`FUNCTION_CONTRACTS.md` 中 C29-F04仅 input/output/calls/responsibility/debug_event/test/state_contract镜像，保完整后续目标，不改owner/points；C02-F08/F17/F18/F19/F20仅called_by_or_actor/Caller加入C29-F04，F18 output另补已有last_applied_revision；C10-F02仅debug_event/Result-debug纠正schema/NodeID/Version/time不属于Patch、显式Core整组替换、未提交保留、不隐式改target/API/不填默认。`active_call_edges.csv`仅 C29-F04→C02-F08/F17/F18/F19/F20五条直接边新增/去重；F08 callee永久PM02，四Draft callee永久PM17。`API_COMMANDS.md`仅四Draft endpoint增加Web consumer和Save/preview边界，不改wire。Supervisor已明确补授权真实Node选择F08边，以此为准。

禁止其他 tracked，尤其 cmd/internal/migrations/Go/shared contracts、其他pages/App/router、全局 PRODUCT/ARCHITECTURE/STATUS/DELIVERY、module map/reference manifest、旧stack/保全树/refs/bundles。无业务代码删除授权，保原rich snapshot/live Task/mock；新真实工作区不能被旧unavailable遮挡。新增 tracked路径若确需先给PM精确理由，PM沿Supervisor取得授权。禁止Bootstrap、Agent周期、资格同步、Profile provider、Diff/Revision/Rollback、丰富协议表单、unknown现场证明或跨调用成功cache。

conflict keys：`web.ApiClient.Draft`、`web.restApiClient`、`web.XrayPage`、`web.raw_patch.number_presence`及上述精确catalog字段/五条边/四API consumer文本。package两文件只在确需保真直接依赖时触碰；四Dependabot交集不同时合并、不接管。未授权删除/关键业务/ownership冲突按Worker→PM→Supervisor；错误前提带反证在原任务纠正，独立工作继续。

## Reference与实现自主性

PM已核定实读 MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/xray/XrayPage.tsx`（advanced组编辑/Save）、`frontend/src/hooks/useXraySetting.ts`（显式POST、保存后保存标记/重新查询）、`internal/web/controller/xray_setting.go`、`internal/web/service/{xray_setting,setting}.go`（真实保存/DB重读）。Worker须实际读取适用片段，源可从 `/work/xui/.local/supervisor-next-20261003/reviewer/reference-files.json` 定位固定文件/SHA256。
采用分组文本编辑、显式保存并重读；拒绝其保存即reconcile/restart、unwrap/healing/默认模板，普通JSON parse/stringify不满足XUI raw数值保真。编辑器的具体技术与最小lossless JSON方案由Worker结合现有API/组件测试自主选择；不预设实现，不引入通用schema/表单框架。无相关新Reference ID/pin授权。

## 足以完成的最小证据与生命周期

1. fixed head现有 `npm run typecheck`/`npm run build`，受影响 REST contract与新页面组件公共seam行为。证明四endpoint/路径编码/请求、保存只发修改组与raw三态大数保持、ok:true/valid:false保失败、真实backend compile错误无假产物、后续编辑使旧预览失效、原rich/mock代码保留。只做明确合同证明，不加覆盖率/lint/全仓/无关故障矩阵。
2. PM独立复核diff/生产注册/数据流并亲验：现有 `web/build-production.sh` 嵌入SPA→真实Controller/生产migrations/SQLite/PM04/IR/Compiler。浏览器修改明确字段，显式保存得到实际version/time；显式重读/刷新/DB进程重开同一结果；final JSON确实反映编辑。允许预备合法Node/Draft/Client/Binding，标清不是本次新建/Bootstrap能力。
3. 必要反证：一个持久但模型无效的配置产生真实valid=false/finding，修正保存后preview恢复；或真实缺Profile错误保持失败。raw presence/大数由实际新consumer序列化→真实保存读回，不只Go旧provider证明。
4. 读回/保存/validate/compile保持applied、Task/revision、身份/绑定/额度策略不变；已有 `/deployments` 链接可另行显式Push，Save/preview不自动Push，不重复Node Apply矩阵。空Draft可见且不补Core/API/Profile/default。
5. Worker按小步验证后commit，在原thread `report --kind delivered`（exact final head、commit顺序、最小验证和local证据）并自然final，不等待批准。PM独立验收、same-PR产品/领域/catalog整合、merge、Issue/current/tracking、Worker自然终态/accept/archive读回与干净detached树回收；全目标才对SUPERVISOR delivered并自然final。正常阶段status，不把PR Ready当完成。

Zcode：本轮fresh四公开label队列为空；这是主线核心consumer，DTO/fixture拆分无独立价值，不投递/等待。PM正常收口复核，Worker不管理/读取Zcode。

## Worker证据

- 首核：授权 detached `eaee57f977d80b45234916d6b78d3d3bac3e5955`、干净 assigned cwd；root、自有 `/root/.codex`、config/auth 0600、CLI 0.160.0。原 thread `01a0fe66-e879-71d2-8e95-0bf0c6548e99` / turn `01a0fe66-e96e-7633-b2c5-1fe6098da1dd`，live 与自有 rollout 核 `gpt-6.1-sol/high`、never/danger-full-access。
- Reference 实读固定 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`，manifest 五文件 SHA256 全相符：XrayPage advanced 分组/JsonEditor 与显式 Save；useXraySetting 的 saveMut POST、成功标记及 invalidate 查询；controller get/update、service SaveXraySetting 和 setting getSetting/saveSetting/GetXrayConfigTemplate。采用完整分组文本、显式保存、数据库重读及错误保留；拒绝保存即 RestartXray、read healing/unwrap、默认模板与保存修复。XUI 中保存不运行 Core，未配置态不补默认。
- 第一步接入 `ApiClient.getDraft/patchDraft/validateDraft/compileDraft`，原 unavailable/mock 显式不可用；真实注册和同库 BuildController→PM17/PM04→IR/Compiler 已实读。TypeScript 保 PM17 carrier 原大小写、protocol arms 及完整十二字段编译结果；不加入 managed ClientRefs。
- 保真直接依赖仅新增锁定 `lossless-json@4.3.0`，其他依赖锁未变；采用 parse/stringify 的所有 number 文本保存功能，见[官方 API](https://github.com/josdejong/lossless-json#parse-and-stringify)。响应不经普通 response.json，PATCH 不经普通 stringify，raw false/0/null 和大整数/小数词法保持；不引入表单/schema 框架。
- 第一步 `cd web && npm run typecheck`、`node web/tests/restApiClient.contract.test.mjs`、`git diff --check` PASS；公共 REST seam 证明四 endpoint、路径编码、GET 无 body、POST `{}`、PATCH 可选组与 raw 三态大数、valid:false、完整回包/error/code/requestId/details。第一提交 `8f98731f`。

- 页面在现有 `/xray`、`/nodes/:nodeId/xray` 内新增独立 Workspace：真实持久 Node 选择→完整四组 typed 文本编辑→显式 Save→显式 Reload→保存内容的 validate/compile。原 snapshot/live-task function/JSX/hooks 与授权起点逐字比较保持，仅插入工作区调用，旧 unavailable 不遮挡新区域。
- 清楚显示本地未保存、中心保存、只读 version/time/applied 标识、模型校验结果及本次后端读取预览；不会给 compile 编造 source version。编辑/保存/读取及新操作立即清除旧校验/预览；语法错误不发送 Save，失败保留用户文本，valid:false 为失败。完整 final JSON/maps/warnings/validation/trace 与 node_clients 原顺序只读可见。无默认填充/自动保存/重试/Push/身份或策略写入。
- 最终 ordinary 检查：`cd web && npm run typecheck && npm run build`、`node web/tests/restApiClient.contract.test.mjs`、`node web/tests/XrayPage.component.test.mjs`、`git diff --check` 全 PASS；新增组件公共 seam 实际通过 restApiClient，但 HTTP transport 为模拟，未冒称生产 Compiler/SQLite 验收。PM 的独立 production 验收见下一节。
- Worker原证据完整保全在 PM assigned `.local/pm16-1797/worker-evidence/{verification.md,final-delivery.json}`；原 Reference五文件 hash 核验与采用/拒绝见上。提交顺序、exact final committed head 见该包和 role-mailbox delivered 唯一记录，无分支/PR/合并操作。原 thread 自然 completed、已写 final，PM持有 `worker-natural-final.json`。

## PM独立验收与交付

- PM独立验收代码为 `5dc32dc998b6b28c648d7c25a9e6256ca3b963d7`，Web tree `eefa2c25d5ae5bb83742159ed7ce94f6c222bcee`，与 Worker final 的 Web tree相同。`web/build-production.sh`（含Web build与Go嵌入）、typecheck、REST contract、页面公共seam行为和diff检查均 PASS；之后仅同步本领域文档，最终产品 head 的 Web tree另在PR验收回执精确核对，不重复已验产品测试。
- production executable 在没有外置 `web/dist` 时服务嵌入 SPA，真实Controller运行生产migrations和隔离SQLite；PM亲验网页从真实持久Node选择进入四组编辑。准备两个Node及合法Draft/PM04 Client/Binding，来源在 `fixture-origin.md`/`seed.go` 明确；这些准备不证明网页新增Node、Bootstrap或实际运行Core。
- 浏览器将Inbound端口 `17971→17972`，显式 Save仅提交 `inbounds/raw_patch`，重读得到真实 version3/time；POST `{}` 的validate通过，compile返回完整十二字段，最终JSON包含修改端口和大整数 `900719925474099312345`。从保存、手动重读、网页刷新到Controller正常退出并重开同库，最终 version8/document/time/applied均保持，重开后再次真实编译成功。共25个浏览器API请求，无Push/Task/revision/身份/策略写请求，无HTTP拦截或mock。
- 必要反证来自网页保存真实缺失Profile引用：200 `ok:true,valid:false`、finding `xray.ir.validation_ref_missing` 指向 `inbounds[0].profile_refs[0].profile_id`；compile真实500 `INTERNAL_ERROR`，UI保失败且无假产物。显式修正并保存后validate与compile恢复；本地编辑立即使旧预览失效。
- raw 的外组省略保持原值、`true:null`、`false:null`、`true:value` 均经真实网页序列化→PATCH→SQLite→GET读回；大数、false/0/null保持。空Node GET初始化version1、空列表/Core三空字段/raw false:null，网页显示未配置，不填默认。Task/revision、节点、PM04 Client/Binding、额度策略、usage/watermarks等表与基线逐项相同，applied未变。
- 审核全部修改均在精确allowlist，无业务代码删除；catalog只改获准字段及五条唯一真实边，CSV/MD镜像、caller/callee和永久ownership已核。丰富协议/Client表单、Diff/Revision/Rollback、Profile provider、Bootstrap/Agent/持续限制/资格同步及unknown现场确认仍由现有owner完成。
- 持久入口为 PM assigned `.local/pm16-1797/{acceptance.md,production-proof.json,actual-http-records.json,candidate-checks.json,catalog-scope.json}`，浏览器截图/trace、DB重开对照、Controller日志与原Worker证据一并保全；测试Controller与浏览器均已正常关闭。精确merge/Worker accept/archive读回、干净资源回收及迁移入口只登记 [#1797](https://github.com/wcyws/xui/issues/1797)/[#5](https://github.com/wcyws/xui/issues/5) 最终包。

## 当前历史列表与恢复 consumer

后继 [#1849](https://github.com/wcyws/xui/issues/1849) 由 integrating PM17 在原工作区接通 `listRevisions`/`restoreDraft`：安全四字段历史、明确选版/确认、仅 Document 四组按原 F02 新保存，成功回真实 version/time/原 applied；列表/选择/取消/失败保本地文本和选择，成功失效旧 validation/preview/Diff。身份/凭据/Binding、策略账本/原历史保持，恢复不编译/Task/SSH/Apply；后续原显式 Push 新冻结当前身份与恢复 Document，原缺入站/raw 管理认证/Profile 失败不修复。正常 executable 嵌入 SPA/SQLite 的新保存重开及原 Push→真实 Node/官方 Core 新 revision 已由 PM17 独立亲验；完整合同、预备输入/隔离边界及最终 Git/Role/资源入口见 [恢复任务](../../PM17/workers/revision-restore.md#pm独立验收与交付)。本旧任务的原写入范围及证据保留，完整表单/Profile/直接历史 Task 部署仍留后继。

## 当前已有入站基础 consumer

[#1855](inbound-basic-form.md#实现与独立验收证据) 在同一 `texts.inbounds/outbounds` 上接入已有VLESS/Hysteria2四字段基础表单，明确选目标，id/protocol只读，提交只改目标明确字段；非编辑高级子树/大数/absent/null、其他入站和其他三组文本保持，原JSON入口不变。取消无写入，相关文本/pending/目标/API改变失效旧表单；原Save/GET/Validate/Compile以及用户原显式Push复用。正常嵌入SPA/SQLite两P0保存/同库进程页面重开/Compiler消费、实际SQL500保输入全表保全和原Push真实VLESS监听/routeA→B已由PM独立亲验；只有显式Push才应用。完整协议/transport/security表单仍后继，本旧任务合同及历史证明不扩大。

[#1861](xhttp-inbound-form.md#pm-独立验收与交付)在同一 `texts.inbounds` 上增加已有VLESS/XHTTP27字段与原唯一XMUX6字段的常用/高级表单，Keep/Set/Unset仅提交明确字段差异。原JSON、基础、历史/恢复/Diff与后端Save/Compile/显式Push保持；PM独立新生产SPA/SQLite的表单保存/失败保输入/重开及原Push实际新XHTTP连接已通过，客户端专属字段与XMUX仍只声明存储/输出。

[#1863](ws-grpc-inbound-form.md#pm-独立验收与交付)增加已有VLESS/WS5和gRPC8完整传输表单，仍只回写当前 `texts.inbounds`，原Save/Compile/显式Push不改。PM独立正常嵌入SPA/SQLite亲验新表单保存、实际SQL500保输入、同库进程与页面重开/Compile，原网页显式Push后两种官方Core新连接可用、旧参数拒绝；保存零隐式SSH/Apply。原基础/XHTTP/XMUX/history/restore/Diff与目标/pending隔离回归通过；其余协议、安全、出站/Profile仍后继。

## 后继 Hysteria 表单消费

[#1867](hysteria-inbound-form.md#pm-独立验收与交付)在同一local `texts.inbounds`增加已有Hysteria2/Hysteria timeout与完整Masquerade八字段，实际Version只读、对象/成员presence与数字token保持。原本表单/JSON/history/restore/Diff和原Save/Compile/显式Push不改；PM独立新生产SPA/SQLite的新表单保存/失败保输入/同库重开/Compile与一条原网页Push→真实HTTP3 status/header/body和原合法/错误身份新连接通过。原合同/ownership与历史证据保持，专用认证/TLS/Profile/文件分发/出站仍后继。

## 后继 TLS 表单消费

[#1880](inbound-tls-form.md)在同一local `texts.inbounds`增加已有VLESS/Hysteria2、Kind=tls的TLS16与证书6完整表单；身份/Kind只读，逐行数组/uint64/Keep-Set-Unset与原失效机制只回写明确局部差异。原Save/Compile/显式Push、其他表单/JSON/history/restore/Diff不改，入站side-filter与AllowInsecure=true原编译失败保持。实际独立证明/预备输入与生命周期取该任务，本旧合同与历史证据不扩大；REALITY九字段表单由下述#1889继续；中心生成/扩字段、出站/Profile/ACME/文件分发仍后继。

## 当前 REALITY 表单消费

[#1889](inbound-reality-form.md#pm-独立验收与交付)已增加同一local `texts.inbounds` 的已有VLESS/Kind=reality九字段表单。前四服务端成员沿原C15-F04输出、后五仅保存，Keep/Set/Unset/逐行string[]/隐藏私钥复用同源状态；原Save/Compile/显式Push和全部现表单/JSON/history/restore/Diff保持。PM独立新生产SPA/SQLite全九值表单Save、实际WAL500保local与状态、同库重开Compile及一条原网页Push亲验新ShortID/原合法身份可用、旧ShortID/错身份拒绝，保存编译零隐式SSH/Apply。真实链与prepared前提取本题合同，本旧workspace合同/历史证明不扩大；REALITY扩字段、出站/Profile仍后继。

## 当前中心 REALITY 配对生成 consumer

[PM06 #1892](../../PM06/workers/reality-keypair-form.md#pm-独立验收与交付)已按一次授权接入真实中心生成API与既有REALITY两字段编辑；旧#1889零HTTP/预备key边界由该task准确扩展。bodyless POST `/api/v1/security/reality/keypair`返回同Result配对，仅有效表单PrivateKey/PublicKey改为Set；原Submit/editGroup清旧结果、local/原Save/同DB重开/Compile/显式Push不变。PM独立正常embedded SPA/SQLite真实生成→两字段→原Save/同DB重开/Compile→原网页一条显式Push/官方Core对应公钥marker及不匹配公钥拒绝通过，生成/local/Save/Compile零隐式应用。失败/取消/手改/目标/相关文本/pending/Node/API失效与迟到响应隔离已定向验证，不自动Save/Push、ShortID/target扫描或出站/Profile。旧SQL500/全九字段及身份证明继续按原范围复用，不冒称覆盖新HTTP。

## 中心 ShortID 当前消费补充 #1896

[PM06 #1896](../../PM06/workers/reality-shortid-form.md#pm-独立验收与交付)增加真实HTTP生成与当前REALITY表单有效ShortIDs列表的单项追加。只变FieldEdits；原Submit/editGroup、Save、同SQLite重开/Compile保持。PM独立正常生产SPA/新库亲验新增链，生成/取消/Submit零写、Save仅Draft、Compile纯读；客户端ShortID/其他编辑/身份Binding/A-B/history/applied保持。现guard定向失败与迟到隔离通过；未变provider/renderer/Push复用#1889应用证明，不扩大本旧workspace合同或旧矩阵。

## 当前 Sockopt 表单合同 #1898

[本题](inbound-sockopt-form.md)已接当前同一local `texts.inbounds`的已有VLESS/Hysteria2同级Sockopt20/HE4/custom6表单，由C29-F04直接组织C29-F07，局部明确差异回原editGroup；原Save/同库重开/Compile/显式Push及所有原表单/history/restore/Diff保持。对象/列表/成员presence、TFO bool-number、HE uint64和原remount失效取本题完整合同；UI间接消费既有C16-F03，不改本旧workspace/provider合同。PM独立正常embedded SPA/14migrations/新SQLite两P0全字段保存、同DB新进程新页面实际local/控件回读与Compile已通过；Submit/Compile零写、Save仅Draft、原身份BindingA-B/历史保持。预备输入与normal polling/不可用SSH key/sentinel零连接披露；不重跑旧SQL500/TLS/SSH/VM或声称平台调优。

## 当前 FinalMask / QUIC 表单合同 #1900

[本题](inbound-finalmask-form.md#pm-独立验收与交付)已接同一 local `texts.inbounds` 的已有 VLESS/Hysteria2 同级 FinalMask TCP/UDP type+opaque settings JSON 有序列表和 QUIC14/nested typed UDP Hop；C29-F04 直接组织 C29-F07，明确差异回原 editGroup。presence、任意 JSON/原精确 number token、Go integer 表示与 nested 列表动作见完整合同；所有原表单含 no-op Submit 共用 remount 失效，原 Save/重读/Compile/history/restore/Diff 保持。PM 独立正常 embedded SPA/14 migrations/新 SQLite 两 P0 全控件 Save、同 DB 同 key 新进程新页面全部实际控件回读/Compile、真实 validator 失败修正恢复已通过；全表 Submit/Compile 零写、Save 仅 Draft/身份 BindingA-B/历史保持。预备输入与 normal polling/不可用 key/sentinel 限制明示；UI 间接消费原 C16-F06，不改 provider/Core/Push，不计网络效果或重跑旧矩阵。

## 当前 SOCKS5 / HTTP 出站五字段消费 #1903

[#1903](outbound-proxy-form.md#pm-独立验收与交付)通过 C29-F04→C29-F06 OutboundProxyEditor 明确选择同一 local `texts.outbounds` 已有 socks/http，五 snake_case 字段 Keep/Set/Unset 的 lossless 差异只回原 editGroup。入站/出站相关文本及所有原新表单 Submit 含 no-op 共用 remount 失效，core/raw 独立编辑保持。原 Save/GET/Compile/显式 Push 分工不变；PM 独立正常 embedded SPA/14 migrations/新 SQLite 亲跑两协议五控件 Save、同 DB/key 新进程新浏览器十实际输入回读/Compile，以及成对/空认证、真实业务失败纠正和全表持久边界。完整行为、预备材料/normal polling/key/sentinel 限制取本题；不扩大本旧 workspace 的历史应用证明、backend/provider 或完整出站/Profile 范围。

## 当前 Freedom / Blackhole 出站 consumer 合同 #1905

[#1905](outbound-direct-form.md)已接同一local `texts.outbounds`的C29-F06消费子集：已有Freedom四scalar/完整fragment三typed range和完整有序noises、Blackhole显式response.type none/http。只读身份、Keep/Set/Unset及对象列表Keep/Use/Unset、精确int32/uint32/稳定行和全部原新表单含no-op相互失效沿现控件/formsEditKey；final_rules 的全部现 typed 成员已由 [#2101](outbound-freedom-final-rules-form.md)接入原 Direct 同一 Submit：action string、network/ip 有序 string 列表、port uint32 from/to 有序对象列表、可选 block_delay int32 对象；原 #1905 保全证明仍按旧版本。本题 PM 以派前不同 Birch/Fir input/完整十二字段 literal、新 DB/key 正常嵌入 SPA 独立通过两完整规则全部控件/稳定 Add-Remove、两 Save、三个新 Controller PID/profile 回读、空列表 local []/typed 省略和七次完整 Compile；全 Document/46 schema/22表/42行/3 BLOB 纯操作零写，两 Save 仅目标三列各 +1，原件与 polling/准备限制取本题 [PM 独立验收](outbound-freedom-final-rules-form.md#pm-独立验收与交付)。原 Keep/Use/Unset 与 Keep/Set/Unset、稳定行/父动作/空值/token 保真沿现控件，空列表 omitempty、Action/端点零值和 renderer 范围串与 local 分开，不按 action 清 delay 或重建 Core validator。Submit只回原editGroup，原Save/同DB/key新进程新浏览器页面实际全控件回读/Compile分工保持；原未知/未编辑/presence/其他组和身份BindingA-B历史保持。Blackhole缺失或非法response保原错误并可显式纠正，Freedom现builder不代表Core完整业务校验。PM独立正常embedded SPA/14 migrations/新SQLite全字段保存、22实际控件同库新页面回读/Compile、none/http及一次原失败纠正通过，全表边界/预备输入/normalpolling隔离取[独立亲验](outbound-direct-form.md#pm-独立验收与交付)；不扩backend/API/renderer、其他协议/stream/Profile/创建删除复制或网络效果，不重验旧矩阵。

## 当前 WireGuard 出站 consumer 合同 #1911 / #2147

[#2147 正常 WARP](warp-wizard.md)在原 local 创建链增加 Generate/三账户字段 Import→同次 typed WG→明确 Add，仅新对象进入原 editGroup/formsEditKey；Prepare 不变 local，Save 才持久，原同库新PID-profile实际控件/完整Compile/显式入口路由-Push及真实出口各自实证。原 WG dialog 增 no_kernel_tun boolean/domain_strategy string Keep-Set-Unset，旧 zero 省略；账户 token/id 不入 Document，运行 private_key 保原明文 typed JSON。所有旧组/表单/no-op/两REALITY guard/Node-API-pending失效及 Interface/Workers 保持；旧 #1911 证明仍只属其原版本，不冒新 WARP 网络验收。

[#1911](outbound-wireguard-form.md#pm-独立验收与交付)已接同一local `texts.outbounds`的C29-F06子集：明确已有WireGuard，hidden private/PSK、稳定addresses/peers、原Base64 reserved和signed int32 mtu；成员/列表presence及全部十一表单含no-op失效沿原editGroup/formsEditKey。原Save/同DB-key新进程新浏览器实际控件回读/Compile仍唯一持久和生成链，Interface/Workers保原值不编辑不输出。PM独立正常embedded SPA/14 migrations/全新SQLite五组完整输入原Save、同DB/key新Controller新profile十一实际控件回读/Compile及空endpoint原失败显式纠正通过，纯读/Submit/Compile全表schema零写、三Save仅目标Draft。随交可运行材料、预备输入/normal polling隔离与typed规范化边界取本题独立验收；不扩大本旧workspace合同/历史应用证明、backend、完整WARP或隧道效果。

## 当前 Hysteria2 出站上游 consumer 合同 #1920

[PM06 #1920](../../PM06/workers/outbound-hysteria-auth.md#pm-独立验收与交付) 已接同一 local `texts.outbounds` 的 C29-F06 子集：已有 Hysteria2 endpoint address/port 与 transport Auth/UDPIdleTimeout 四成员，默认 Keep/Set/Unset，原 identity/实际 version/security Kind 只读、Auth 原摘要/password 控件隐藏。Submit 仅原 editGroup，十二原新表单含 no-op 双向失效及原文本/Node/API/pending/Save/重读/恢复/旧生成隔离保持；未编辑 TLS/FinalMask/高级字段/其他 arms 与三组文本不变。新增 typed Auth 仅 outbound 非空原值输出，入站 Client/Binding/validator 不变；原 Save/同 DB-key 新进程新浏览器四实际控件回读/Compile与未改写产物官方 Core 认证正负证明取本题最小材料/PM 亲验。PM06 已独立正常 production embedded SPA/14 migrations/新 SQLite 四实际控件保存重开/Compile、timeout1 原失败纠正及未改写官方 Core 认证正负亲验通过，全 schema/14 表纯读和四次仅目标 Draft Save 保原身份/非零账本历史；十二表单失效为公共组件证明，精确完整生命周期只取 #1920 终包，不扩大本旧 workspace 历史证明或完整 OutboundEditor 目标。

## 当前 Hysteria2 出站客户端 TLS consumer 合同 #1922

[#1922](outbound-hysteria-tls-form.md#pm-独立验收与交付) 已接同一 local `texts.outbounds` 的 C29-F06 十三客户端 TLS 成员：仅已有 Hysteria2/security.Kind=tls/TLS 普通对象，身份/相关 Kind/版本只读，Keep/Set/Unset 与逐行 string[] 的 lossless 明确差异回原 editGroup。十三原新表单 Submit 含 no-op 双向失效及原目标/text/Node/API/pending/Save/重读/恢复/生成 guard 保持；server-only 三成员、endpoint/Auth/timeout/FinalMask/其他 arm 与三组保持。原 Save/同 DB-key 新 Controller/新浏览器十三实际控件回读/Compile/side-filter、AllowInsecure 真失败显式 false 恢复沿原 provider。PM 已独立审完整 diff/链路/材料并亲跑正常 production embedded SPA/14 migrations/新 SQLite，十三控件 Save/同 DB-key 新进程新浏览器实际回读/Compile 与 AllowInsecure 失败显式 false 恢复通过；完整未改写产物正确叶 pin marker/仅表单错 pin 新 Core 新连接证书拒绝通过，16 次全表纯操作零写、5 次 Save 仅目标 Draft。材料、完整前提和本地消费边界取本题，不扩大本旧 workspace 历史应用证明或其他协议/advanced/Profile/Node 部署。

## 当前 Hysteria2 出站 FinalMask / QUIC consumer 合同 #1924

[#1924](outbound-hysteria-finalmask-form.md#pm-独立验收与交付) 已接同一 local `texts.outbounds` 的 C29-F06 新 consumer：只选已有 Hysteria2 普通对象，局部编辑 nested `hysteria2.final_mask` 的有序 TCP/UDP type+任意 opaque settings JSON、完整 QUIC14/typed UDP Hop。原 identity/version/transport/security 只读，Keep/Use/Unset、稳定列表、lossless/Go integer 范围、相关坏 shape 保 JSON及全部十四表单含 no-op 双向失效沿原控件/editGroup/formsEditKey。原 Save/同 DB-key 新 Controller/新浏览器全部实际控件回读/Compile仍唯一持久和生成链；PM独立完整diff/链路/八文件source输入审查及正常production全41实际输入Save/同DB-key新进程新profile回读/Compile、原congestion失败显式纠正通过；14 pure全表零写、3 Save仅目标Draft且version每次+1、身份BindingA-B非零账本历史保持，精确源材料/命令/全表保存边界取本题完整合同。旧 Auth/TLS与全部已交证明复用，不扩大本旧 workspace 历史证明、provider/Core/Push或mask/QUIC网络效果。

## 同级出站 Sockopt consumer 合同 #1926 / #2103 / #2105

同一 local `texts.outbounds` 的 C29-F06 同级 `outbounds[].sockopt` consumer 复用原20/HE4/custom6与有序XFF纯值控件。[#1926](outbound-sockopt-form.md#pm-独立验收与交付)已交 VLESS/Hysteria2，[#2103](../../PM06/workers/freedom-sockopt.md#pm-独立验收与产品收口)已交 Freedom，[#2105](../../PM06/workers/dialing-sockopt.md)在同一原 selector/dialog/Submit接SOCKS/HTTP/WireGuard及typed/C13-F08-F09-F10→C17-F03→唯一RenderSockopt，三个stream仅sockopt，旧保存/zero/原helper错误均消费；Blackhole不拨号不扩。identity五字段与VLESS/HY2实际matching Kind只读，其余四协议无伪造Kind；入站gate、原arms/内部service_uuid/HY2 Auth-TLS-FinalMask/xmux/mux/三文本、lossless/presence/稳定行、shared key/no-op双向失效与两guard保持。WG Interface/Workers中性仅存与sockopt.interface分开，HTTP仍TCP。原Submit仅local、Save才持久、同DB-key新Controller-profile全实际控件回读/完整Compile仍唯一链；HE absent/null与present-zero仅输出1/4，TFO bool-number/HE uint64保原类型和精确表示，typed/wire不推UDP/平台选项实效。

#2105由PM06独立亲审完整spec/diff/provider-consumer/五源材料与输入断言，用派前不同三目标/full12字段literal正常freshDB-key亲跑，实际结果与保全/准备限制取本题，PM94个value控件全回读/七次完整Compile、HE Unset/原HTTP失败恢复及四Save仅三列+1/全46schema-22表42行3BLOB保全已亲验。#2103原七次完整Compile/四Save/HE Unset与原HTTP失败显式恢复及46schema-22表42行3BLOB保全保持原任务；#1926两目标172实际控件Save/同DB-key重开/原Compile、16pure+2shutdown全表零写/三Save+1保持原时点，不冒新三协议证明或扩大旧workspace应用证明。

## 七 P0 出站同级 Mux 四字段 consumer 合同 #1930

[#1930](outbound-mux-form.md#pm-独立验收与交付) 已接 C29-F06 新同源 consumer：当前 `texts.outbounds` 明确选择已有七 P0，仅同级 mux 的 enabled/bool、concurrency 与 xudpConcurrency 完整 signed int16、xudpProxyUDP443 原 string。对象 Keep/Use/Unset、成员 Keep/Set/Unset 保未编辑 presence/token/空与未知 policy/disabled 其他成员，Cancel/no-op 原文；新表单挂原 editGroup/formsEditKey，与全部原表单含 no-op 双向失效。PM 已独立 normal production 七目标共同 Save/同 DB-key 新 Controller 新 browser 全部 28 实际值及 35 动作控件回读/原 Compile、非法 policy 显式纠正恢复和全表边界亲验通过，原 C17-F03/C16-F09 顶层 Mux 不变。完整 source/输入/断言/实际结果与 typed-local-renderer 限制取本题任务；不扩本旧工作区历史应用证明、协议/flow 运行兼容、Core/Push/网络矩阵或永久 owner。


## VLESS RAW+REALITY 出站连接 consumer 合同 #1936

[#1936](outbound-vless-connection-form.md)已接 C29-F06 同源 consumer：明确已有 VLESS RAW+REALITY matching 对象的 address/port/encryption/flow 与五客户端 Reality string，只把九成员明确 lossless 差异交原 editGroup/formsEditKey；PM 独立 normal production 亲验原 Save/同 DB-key 新 Controller新browser九实际控件回读/Compile、原空 encryption 显式纠正及全表边界通过。internal service_uuid 不新增显示编辑生成/Client入口，RAW+REALITY/provider/side-filter不改，全部十七表单双向含no-op失效及原两生成guard由公共组件验证。完整行为、随交最小 source/PM 亲验输入与资源收口见本题；不扩本旧工作区历史应用证明/Core网络/Push或永久owner。

## 已有普通 VLESS 上游六字段 consumer #2083

[#2083](outbound-vless-upstream-form.md)沿同一C29-F04/F06 local→editGroup/formsEditKey→原Save→同DB-key新Controller-browser实际控件→原完整Compile，维护已有普通RAW/XHTTP/WS/gRPC上游address/port/id/encryption/flow/可选uint32 level。共享Keep/Set/Unset、敏感摘要/password、lossless未改成员和全部实际表单Submit含no-op/两REALITY生成guard保持；本六字段参数表单实际Kind只读，原transport/security/全部arm和另三组保留；同源原Basic普通组合切换仅取[#2099](outbound-combination-form.md)。id absent/null/空仍能Set恢复，非空内部service_uuid/双来源不可转换，不生成或借GlobalClient。完整行为、随交材料、派工前PM不同输入/oracle和独立亲验只取新合同；#2081未改backend/Core网络证据按版本复用，不扩大本旧workspace/内部九字段/FinalMask历史验收或TLS-REALITY-DownloadSettings/完整Relay/Push范围。

## 普通 VLESS 与原内部出站 FinalMask current consumer #2107

[#2107完整合同](outbound-vless-upstream-finalmask-form.md)在原 C29-F06 FinalMask 同一selector/dialog/Submit追加普通 RAW/XHTTP/WS/gRPC matching 对象，复用成熟来源 reader；原内部 RAW+REALITY/HY2、只写所选nested final_mask、完整有序TCP4/UDP8 opaque settings/QUIC14/Hop、身份/独立download/原formsEditKey-noop双向失效/两REALITY guard 保持。原Save/同DB-key新Controller PID-profile全实际控件回读/完整12字段Compile仍唯一消费链，本次两文件实现和PM独立正常production亲验已通过：全45值控件与三精简transport、六次完整12字段严格type等值、TCP Unset及原congestion失败/显式恢复，全库pure零写/四Save仅目标三列+1；产品及必要current/catalog同[PR #2108](https://github.com/wcyws/xui/pull/2108)，完整原件取[本题验收](outbound-vless-upstream-finalmask-form.md#pm-独立验收与产品收口)。local/typed/renderer分开，nil settings Save/wire为own null、原控件Set回读null；无Go/API/Core/网络/Push/applied扩展。

原 [#1940独立验收](outbound-vless-finalmask-form.md#pm-独立验收与交付)已证明内部RAW+REALITY全部45值控件原Save/新PID-profile实际回读/原Compile及真实congestion失败恢复，全schema/14表pure零写/Save仅目标三列+1及身份独立A-B历史保全；原acceptance正文保持；本题普通四transport依据PM新的独立生产证明。完整新材料/独立预选与本次结果只取#2107合同。

## 普通 VLESS 出站组合 consumer #2099

[#2099](outbound-combination-form.md)在原共同Basic目标/dialog/Submit明确四transport/三security，与tag/send_through共同local写；只普通来源，最终实际改组建唯一空arm，未改侧/unknown/精确token/认证/内部身份/高级值保持。原matching参数表单完成→原Save→同DB-key新Controller-browser实际控件→完整十二字段Compile仍唯一生成链，所有Submit含no-op与两guard沿原formsEditKey。聚合download不随父Kind联清，原父XHTTP限制真实失败后由返回XHTTP/现下载表单明确Unset恢复。完整最小source、全Document/全表保全、派前不同PM输入/literal独立亲验与实际产品终态只取新合同，旧workspace历史验收和其他owner不变。

## 七 P0 出站共同基础 consumer #1942

[#1942](outbound-basic-form.md#pm-独立验收与交付) 已接 C29-F06 同源 consumer：只取当前texts.outbounds已有七P0，tag保原必有string的Keep/Set、send_through原string Keep/Set/Unset，仅明确差异回原editGroup。纳入原formsEditKey/全部原新Submit含no-op失效/两生成guard；原Save、同DB-key新Controller新browser十四实际值控件回读和Compile仍唯一持久消费链。默认入站ID不改，由C17-F04取新tag；raw/opaque自写tag引用不扫描改名、dependency仅graph。原专用advanced/内部service身份/BindingA-B历史保持，local保真与typed规范化/renderer省略/排序-fingerprint-trace派生分开；PM独立normalproduction/14migrations/新SQLite亲验七目标原Save、同DB-key新Controller新browser14实际inputValue回读/Compile及稳定ID默认路由新tag、原duplicate失败显式纠正通过。25browser pure+2shutdown全schema14表零写，3Save仅目标Draft/version/time每次+1，身份Binding/非零A-B历史/applied与其他完整compiled/maps-trace保持；十八编辑器no-op/两guard/Save失败为HTTP模拟。完整source/实际输入断言、准备与限制取本题，不扩本旧workspace历史应用证明/网络Push/Relay创建或永久owner。

## 当前出站本地创建 consumer：#1946 与 #2109

[#2109完整合同与PM独立验收](outbound-vless-create-form.md)已补原Add普通VLESS明确protocol/tag/transport/security与最小matching空arm，接现六连接/Basic/参数/advanced控件与原Save/同DB-key新Controller-browser全本次控件回读/完整十二字段Compile、原入站明确新ID路由；#2109时点Copy/Delete均原六集合/allVLESS排除，当前普通同节点Copy取下方#2111、Delete继续旧范围。PM派前不同四输入/五完整literal、新DB-key正常production独立亲跑四目标、原缺值失败恢复和全库保全通过；完整原件与限制取新任务。以下#1946原六创建已验正文与证明边界保持。

[#1946](outbound-create-form.md#pm-独立验收与交付)已接当前同源C29-F04/F06 local consumer：显式六协议/tag、node-scoped稳定ID、唯一最小arm追加→现协议/TLS表单补齐→原Save/同DB-key新Controller/newbrowser实际回读/原Compile及显式入站新ID默认路由。新入口沿原editGroup/formsEditKey/两生成guard，保原对象、unknown-null/大数和其他组；添加仅本地未保存、不自动改路由或应用。PM独立normalproduction亲验六UI创建/原控件输入、16实际值回读/完整Compile一致、原duplicate失败纠正和全表边界通过；完整source/输入断言/准备、local-typed-renderer限制取该任务。只证明本地/持久/原编译，不扩本旧workspace历史应用证明、C13-F01/内部VLESS/Relay/WARP/Profile/删除复制/backend/网络Push或永久owner。

## 两种 P0 入站本地创建 consumer #1951

[#1951](inbound-create-form.md#pm-独立验收与交付)已接 C29-F04/F05 同源 consumer：显式两协议/tag/port、VLESS 四 transport/适用三 security/decryption/optional flow，HY2 固定两版本2/Hysteria/TLS，首空闲 inbound-n 与最小 matching arms 尾追加→现表单→原 Save/同 DB-key 新 Controller/new browser 实际控件回读→现 Clients 显式已有 GlobalClient Binding→原 Compile/明确路由。新入口复用原 editGroup/formsEditKey/所有入口含 no-op/两生成 guard，不写 ClientRefs 或身份副本。PM 独立 normalproduction/14 migrations/新 SQLite 亲验五 UI 目标、十二控件记录、两 Binding 及真实身份 maps-trace-routing/duplicate 纠正通过，全表区分 pure/Draft Save/Binding Save；完整 source/输入与准备边界取该任务。只闭合本创建 consumer，不扩本旧 workspace 应用证明、C12-F01/出站内部身份/Relay/Profile/删除复制/Go-API-schema-依赖/Core 网络/Push 或永久 owner。

## 原 Basic 已有 VLESS 协议参数 consumer #1953

[#1953](inbound-vless-protocol-form.md#pm-独立验收与交付)复用当前 texts.inbounds/outbounds→原 Basic 已有目标/四基础字段+decryption/flow→同一 editGroup/formsEditKey→原 Save/同 DB-key 新 Controller/new browser 两实际控件回读→原 Compile。仅目标普通 protocol_config 两 string Keep/Set/Unset，不 trim/seed/清 unknown/null，非对象组不可编辑但原基础可用，敏感输入隐藏；相关原文本/目标/pending/Node/API/重读恢复/no-op Submit/两生成 guard 直接复用。真实中心 Client/Binding 决定 UUID/stat/CoreEmail/maps，flow用于每个实际绑定用户，不进 Document 第二身份源。原 Compile 只读保存值、空值由 renderer 省略，不证明全部 Core 取值合法；完整输入/随交 source/PM 亲验与全表最小边界见本题任务，无原 workspace 历史证明扩展或网络 Push 声明。

## 原 Basic 已有 VLESS 组合 consumer #1955

[#1955](inbound-combination-form.md)在原 Basic 目标/对话框/Submit 内增加 transport/security 显式组合，与原基础和协议字段共同回同 local；最终未改组完全保持，实际改变组才清已知 typed arms 并建唯一空 matching arm，unknown/另一侧/协议/高级字段保持。WS+REALITY仅本次实际改变时阻止并保选择供显式纠正，坏组保基础/协议可用，警告不回显敏感参数。现 matching 专用表单补齐后，原 Save/同 DB-key 新 Controller/new browser 实际 Kind/字段控件回读/原 Compile 中心身份保持；原失效/两生成 guard、Save 失败保 local、保存前 Compile 读旧不变。完整本题合同/随交 source/PM 亲验及边界取新任务，旧协议/创建/基础/网络验收不扩；id/protocol/身份 Binding/出站内部 service_uuid/provider 保持，完整协议转换/Relay/Profile/网络 Push仍后继。

## 当前同节点出站 Copy consumer：#1957 与 #2111

原同一Copy的[#1957六协议合同与证明](outbound-copy-form.md)继续保原范围；[#2111普通VLESS完整合同](outbound-vless-copy-form.md)补成熟reader接受的普通RAW/XHTTP/WS/gRPC matching来源，空service_uuid普通、内部/双来源/非string排除，缺/null/空upstream id可经原六连接显式恢复。明确新tag、全local IDs首空闲node-scoped ID、完整lossless独立副本尾追加仅改id/tag；现表单独立编辑→原Save/同DB-key新ControllerPID-browser实际回读→完整十二字段Compile。复制不改引用/路由，原入站明确副本ID才消费新tag；源与副本编辑互不联动，download/全部advanced与其他arms保留。

两者共用原editGroup/formsEditKey、受影响全部Submit含no-op与两生成guard；Copy/Submit零HTTP持久，打开选择Cancel原文保持，Save失败保local/code/request_id，未Save Compile仍旧，原duplicate失败由Basic明确纠正。local/typedDB规范化/renderer分列；Delete仍六集合且全部VLESS排除，身份Binding/非零独立A-B/history/内部/HY2/otherNode保持。新独立输入/完整literal与caller材料/亲验只取#2111，不扩大本旧workspace已交证明或C08-F07/C13-F01/跨节点/Relay/Core网络Push。

## 当前节点两种 P0 入站复制 consumer #1959

[#1959](inbound-copy-form.md)在同texts.inbounds明确选已有VLESS/Hysteria2与新tag/port，首空闲inbound-n完整独立副本只改id/tag/port；原现表单/失效/Save/同DB-key新Controller-browser实际回读/现Clients显式已有身份Binding保源关联/原Compile完整配置-真实身份-maps-trace-default-route沿原链。Document不写ClientRefs，不自动关联或重写引用。完整行为/精确允许路径/随交材料和PM亲验边界只取新合同；本旧工作区历史证明不扩，不计C08-F06/C12-F01/跨节点/Relay/Core网络Push，原provider/owner保持。

## 后继保存源跨节点出站Copy #1965 / #2117

[#1965](../../PM15/workers/cross-node-outbound-copy.md)新增保存view.draft六类的附属中心命令；[#2117](../../PM15/workers/cross-node-vless-outbound-copy.md)沿原入口接普通四matching完整carrier/三独立目标引用与optional下载映射，保源local/失败参数，原target表单独立Save/新PID-profile实际控件/full12 Compile和显式ID路由。当前证明只取#2117，旧local/workspace/六类历史证明保持；模板six gate/internalRelay/defaultFreedom集合缺口与Core网络矩阵不扩。
