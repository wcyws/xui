# 两 P0 已保存入站模板 — #1990

## 授权、唯一结果与启动入口

唯一 Issue [#1990](https://github.com/wcyws/xui/issues/1990)，tracking [#1403](https://github.com/wcyws/xui/issues/1403)。正式 integrating `PM15-1990` 直属稳定 `SUPERVISOR`，assigned `/work/xui/.worktrees/pm15-inbound-templates-1990`，唯一 branch `codex/pm15-inbound-templates-1990`，产品基线 `c608471af4caf4fb40805217f4c5d15210c513d1`。原完整授权为 `/work/xui/.local/supervisor-inbound-templates-20261009/assignment.md`，SHA256 `e8caded3ead0ec71760d7d7d598523195c7ad2260ead91cb719fd82d37df12c1`；配套 path-audit/catalog-comparison/dedup-decision 已完整读取，公开 Issue 正文保同一授权。

本任务一个结果：正常 `/templates` 在原六类 outbound 之外增加 VLESS/Hysteria2 的 `inbound` 独立保存配置模板 CRUD/当前版本，显式同事务实例化一个目标保存入站；随后用户在原 Xray 控件独立编辑/Save，在原 Clients 显式关联已有 GlobalClient，同 DB/key 新 Controller/新 browser 重开，由原 Compile 消费真实身份与明确目标路由。模板更新/删除不改变实例及其后来关联。保存、Compile、运行分开。

冻结 v1.1：本文定义新类型 DTO/schema、引用、错误、写边界、Worker 材料与 PM 亲验；default ID沿#1962存在性规则，仅dialer要求唯一ID/唯一非空tag。尚未实现或验收的能力不称已交。PM 已先提交本合同及必要 current，推送唯一 branch，从原冻结42b8e696创建唯一正式 detached `WORKER-PM15-1990`，不使用辅助 agent。Worker 默认 `gpt-6.1-sol/high`、never/full：现 carrier、pure、仓储与消费链已核清，所需类型分支/只读引用集合和页面闭环有明确合同，默认档适用；原 request/result 与实际配置回执由 PM 保存，修订版本按精确提交实际取得/集成。

Worker assigned `/work/xui/.worktrees/worker-pm15-inbound-templates-1990`，detached 于 PM 实际推送的冻结提交；精确 SHA 取原创建请求。唯一启动链为 `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/core/DELIVERY.md` → 本任务。本文是 Worker route；不移交 PM 的 Zcode 管理。先核真实非空 thread/turn、实际 model/effort/never/full、自有 capi HOME/CODEX_HOME/auth 权限/socket/sudo、assigned/detached/HEAD、完整分页持久列表及允许路径，再沿统一入口向 PM status。必须实际 fetch/read/integrate 原冻结 SHA，并回执实际 HEAD、本文及 current 版本，不用收到通知代替取得。

## 必读范围与实际依赖

PM 已按 PM_INDEX → PM15 current 读取启动链、PRODUCT 适用定义/P0/配置身份分离/保存应用/内部 Relay/非目标、ARCHITECTURE 总体/单生成/依赖方向、适用 catalog 双镜像与六 API 正文。Worker 自己读相同适用章节、本任务、PM15 README/PLAN/REFERENCE_NOTES，以及 [#1988 完整模板合同](outbound-templates.md) 和 [#1962 完整入站 Copy 合同](cross-node-inbound-copy.md)。不递归扫 accepted 会话、全部 docs 或无关历史；旧网络证明仅按未变固定版本复用。

直接链本人实读、Worker 必须自己实读：`templates/{types,doc,service,instantiate,copy_inbound,copy_clients,copy_outbound}.go`、原 Template repository；`drafts/{types,patch,get,preview}.go`、`store/drafts/{repository,get,save}.go`、`store/clients/list.go`；`inbound/create.go` 及所用 clone provider；HTTP `templates.go`、`app/controller.go` 的实际注入；API DTO/client/REST decoder、完整 TemplatesPage 和原 Xray/Clients Save/Binding/Compile 消费入口。正常 Controller/SQLite/embedded SPA 原证明组织仅定向读取 `tools/outbound-templates-proof/{prepare.go,run.mjs}`，不修改它们。

共享 Reference 只读，分别核实际 HEAD/干净树/文件并记录自己的采用拒绝，不能沿用 PM 或旧 Role 的实读回执：

| 固定来源 | 完整适用函数/直接 provider | 采用与拒绝 |
|---|---|---|
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` | config-profile.service get/list/create/updateTransactional；config-profile.repository create/findByUUID/update/getConfigProfileByUUID；converter 与 ConfigProfiles/ConfigProfileInbounds/ToNodes 模型 | 配置定义、节点关联、身份分离及真实持久查询；不采用 finalJSON 来源、清 clients/healing、全删重建关系、cache/squad/自动重启/实时 Profile 引用 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `frontend/src/lib/xray/inbound-clone.ts` 完整 clone 及直接 JSON coercion provider | 独立配置复用、成员与配置分开；不采用清 listen、默认 disabled、随机 port、计数重置/普通 JS JSON clone 或自动应用 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `infra/conf/xray.go` InboundDetourConfig/Build；`transport/internet/dialer.go` 显式 DialerProxy handler 查找 | 入站配置与 dialer tag/路由 ID 独立，沿原 renderer；不改变 Core/网络行为或把 Compile 当运行 |

## 持久载体、版本与安全 DTO

原 `Template{ID,Name,Payload,CreatedAt,UpdatedAt}` 五字段、TemplateFilter、repository、3006/create_templates 精确 SQL 与迁移身份不变。原 `OutboundTemplateSchema`、`TemplateSource`、`OutboundSnapshot` 的结构/JSON tags/完整六类 carrier 不变；旧行不改写，新类型不另建表、版本历史/cache/CAS/第二真相。

新增 `InboundTemplateSchema = "xui-inbound-template/v1"` 和完整 typed `InboundSnapshot`：

```go
type InboundTemplateSource struct {
    NodeID string `json:"node_id"`
    InboundID string `json:"inbound_id"`
    DraftVersion int64 `json:"draft_version"`
    SavedAt time.Time `json:"saved_at"`
}
type InboundSnapshot struct {
    SchemaVersion string `json:"schema_version"`
    Type string `json:"type"`
    Version int64 `json:"version"`
    Source InboundTemplateSource `json:"source"`
    Inbound drafts.InboundConfig `json:"inbound"`
}
```

只从显式保存 source Node/inbound 的 GetTx 取得，所选 ID 必须恰一个，protocol 仅 vless/hysteria2；不读 source Binding/GlobalClient，也不接 local/finalJSON/payload/auth body。首版1；Update 在同 tx 读取当前 definition、要求请求 type 与原 type 相同，再取明确保存 source，形成当前 version+1，保 ID/created_at；可更换该类型内源入站/协议，不能 inbound↔outbound 隐式转换。源后来保存、删除或关系变化不追随；实例化不回读源。Delete 只原 repository 删除一条定义，现有实例与关联保持。

普通 Create/Update/Get/List 使用 tagged `TemplateView`，共有字段保持 `id,name,type,schema_version,version,protocol,source,created_at,updated_at,references,environment`。outbound 输出与原 wire 完全相同，包括 source.outbound_id 和两个 bool；inbound source 恰 `node_id,inbound_id,draft_version,saved_at`，references 恰 `{dialer_proxy_required:bool}`，不含 outbound_id/dependency_required。Go 可用窄 view source/refs 带选中分支的指针成员，保证旧 outbound false/空值字段仍按原样输出；原持久 snapshot/source 不受 view DTO 调整影响。TypeScript 用 type/schema/protocol/source/references 的两个判别 union，不用 any 配置或泛化反射。

inbound environment 白名单为原实际非空 `Listen`、`Sockopt interface`、`Masquerade type`、`Masquerade file directory`、普通 `REALITY target`、按原顺序各 `Certificate N certificateFile/keyFile`。带 `://` 或 `@?#` 的白名单值沿原规则显示 `Configured; value hidden. Inspect in the original editor.`；不展示 DialerProxy 源字符串，非空需求仅 bool。私钥、ECH/auth、headers/content/opaque、内嵌证书、credential URL 不 dump。完整配置仍持久且实例化返回真实授权目标 Draft；safe DTO 不据“无成员”清除 transport/security/opaque 中任何已有配置。地址/文件适用性由用户处理，不搬文件/生成 key/探测。

typed 保全以 source.GetTx 后的完整 InboundConfig 为基准：protocol RawMessage/opaque/max整数/指针零/空-null/presence、有序序列、ProfileRefs/TrafficPolicyRef/UI metadata、所有 transport/security/sockopt/finalmask/XMUX 保持。原 DB 的 typed/float64/omitempty 规范化与 local 数字词法是不同边界，不宣称恢复保存前词法；原 Profile provider 缺项继续真实 Compile 失败，不补 provider。

## 六 API 精确请求、响应与错误

原六 routes、同一 TemplateService/HTTP common 与 route_count=51 不增：POST templates/Create、PATCH templates/{id}/Update、DELETE 同路径/Delete、GET templates/List、GET templates/{id}/Get、POST templates/{id}/instantiate。无新订阅、Copy/安全/身份 API。

POST/PATCH 新 inbound 恰四 required/non-null string 字段：

```json
{"type":"inbound","name":"VLESS saved snapshot","source_node_id":"literal-source","source_inbound_id":"literal-vless"}
```

旧 outbound 恰原四字段，原接受边界不变：

```json
{"type":"outbound","name":"HTTP snapshot","source_node_id":"saved-source","source_outbound_id":"http-1"}
```

name/source IDs 必须非空，无 trim/normalize；所选 type 必须 inbound/outbound，其他 arm 的 key 即使为 null/空也属 mixed-arm，拒绝；不接受 payload/protocol/配置/身份字段。`TemplateInput` 只增加 SourceInboundID；Type 决定使用哪一源 ID，service 不隐式补 type 或取首个源。

新 inbound instantiate 恰六 required/non-null 字段，五 string 加一 JSON integer：

```json
{"type":"inbound","target_node_id":"literal-target","tag":"new-vless","port":24443,"default_outbound_id":"target-route-id","dialer_proxy_outbound_id":"target-dialer-id"}
```

无显式默认出口必须用户明确选择空字符串 `default_outbound_id:""`；源 dialer 为空则请求 dialer 必须空。port 必须 integer1..65535，string/小数/超 Go int 是 API_BAD_JSON，0/负值/65536 是 INVALID_ARGUMENT。旧 outbound instantiate 仍恰原四 required/non-null string：

```json
{"target_node_id":"saved-target","tag":"new-http","dependency_outbound_id":"","dialer_proxy_outbound_id":""}
```

旧请求不新增 type；显式 `type:"outbound"` 仍属未知字段拒绝。新 inbound 不能携带 dependency_outbound_id，旧请求不能携带 port/default/type；missing type 的入站 arm 不猜类型。`InstantiateInput` 新增 Type/Port/DefaultOutboundID，Type 空表示原 outbound wire，Type inbound 表示新 arm；事务中核 actual snapshot type 与所选 arm 一致，不在事务外另查一次模板。

成功 common envelope 均 HTTP200 `{ok:true,request_id,data}`：普通命令 data 为上述 safe view，List 是真实 ID 升序/空[]，Delete 是 `{template_id}`。inbound instantiate 恰 `{template_id,template_version,inbound_id,draft}`，outbound 仍恰原 `{template_id,template_version,outbound_id,draft}`；不加 type/另一 ID/null 字段，不伪造回读或 version。Go result 可增加 omitempty InboundID，OutboundID 的选中分支必须保旧 wire，TypeScript 用互斥 ID 结果。失败无 data/零 service result，保 code/request_id 及原 cause；handler 保 domain+writer 错误。

| 前提 | HTTP / code | 写边界 |
|---|---|---|
| required missing/null、unknown/mixed-arm、未知 type/类型不符、空 name/source/target/tag、port 范围错 | 400 INVALID_ARGUMENT | 零写 |
| 非对象/坏 JSON/空 body/尾随对象/字段 JSON 类型错误/1MiB 超限 | 400 API_BAD_JSON | 零写，沿原 DecodeJSON |
| 缺 template/已保存 source/target/所选 inbound、缺独立 dialer target ID | 404 NOT_FOUND | 不借 GET 初始化 |
| 所选 inbound ID/所选 dialer目标 ID 歧义、unsupported protocol、源非空 dialer未映射或源空却映射、dialer tag 空/重复 | 400 INVALID_ARGUMENT | 零写，不修复配置 |
| 明确非空 default ID 不在目标 Outbounds | 400 INVALID_ARGUMENT | 沿 #1962 原引用规则；不改成初始化/猜对象 |
| 新 tag 与任何目标 inbound tag相同，或新 port 与任何非零目标 inbound port相同 | 409 CONFLICT | 零写；不修复其他对象 |
| 必要 seam 不可用 | 503 UNAVAILABLE | 无假成功；Binding reader只在 inbound instantiate 必需 |
| 坏持久 snapshot、SQL/readback/commit/internal错误 | 500 INTERNAL_ERROR | 原 tx rollback、零结果/cause；safe message不回显配置 |

default 非空ID只沿#1962检查存在于目标Outbounds，不新增歧义检查或修复其他坏配置；空默认映射可用。仅dialer映射要求所选目标ID唯一及其tag唯一非空。新tag不额外引入跨 outbound tag/opaque 扫描规则，沿 #1962 入站冲突范围。bodyless三个 API 不 DecodeJSON 或读取 query，bodyful三个只解一个对象；不加重试、通用安全框架或新 debug 事件。

解码按实际选中arm核key集合后再解该arm typed字段；valid JSON中的旧unknown key无论其值类型均保持INVALID_ARGUMENT，不能因新共享DTO字段预解码而改变旧outbound未知字段错误。新inbound要求的string/int值类型仍沿DecodeJSON映射API_BAD_JSON；不设第二body读取或额外模板查询。

## 同事务实例化与身份边界

在原 Service 增加唯一窄 `BindingReader`，仅 `ListBindingsByNodeTx(context.Context,*sql.Tx,string)([]clients.NodeClientBinding,error)`，不含 GetClient/Upsert writer。`NewService(tx,drafts,templates,bindings)` 显式四依赖，BuildController 把现同库 clientRepository 作为 reader 注入；原 outbound/CRUD 不新增 reader gate，constructor 不执行业务/开 DB/起消费者。catalog 业务边只新增 C08-F04→C01-F18/C12-F01，其余已有边/534永久 ID、owner/points 不变。

一次 caller-owned WithTx 内：

1. 原 template.GetTx 读确定当前 schema/type/version，原 target.GetTx 读已有保存 Draft；target 可为原 source Node。不存在直接失败，不初始化。
2. reader 在同一个 tx 只读取目标所有 Binding，含 disabled/悬空/空/重复 InboundIDs；不读取源成员。occupied 是所有目标 inbound IDs 与这些全部 Binding InboundIDs，分配首空闲 `inbound-N`，不借新 ID 激活原关联。
3. 核明确 tag/port/default，非空 source Sockopt.DialerProxy 必须另选 target 唯一 outbound ID，取其唯一非空 tag。default 是 ID，dialer 是 tag，不能按同字符串猜同对象；保其他所有 references/对象/顺序/坏配置，不克隆依赖或自动 route/Freedom。
4. 原 `inbound.CreateInbound` C12-F01 完整深复制，只给明确新 ID/tag/port/default。pure 没有 dialer 参数，在得到的独立模板副本上只覆写该明确 dialer tag；不改 pure 或旧 Copy。
5. 克隆目标 Inbounds slice、追加恰一个；原 `copyDraftTx` + `drafts.NewPatchService` 只传非 nil 完整 Inbounds，其他 Patch 组 nil。原 GetTx/SaveTx 一次，已读 Version+1、database updated_at/readback，commit 后返回真实 Draft 与实际 template version。所有失败零 result/原 cause，不能发布未提交 saved。

仅 target Document.Inbounds/version/updated_at 改变，保 CreatedAt/LastAppliedRevision/其他组与原所有入站/出站/Node/模板行/GlobalClient/Binding Enabled/顺序/成员/A-B/账本/history/applied/Task/revision/snapshots。模板创建/更新只对应 definition；List/Get 纯读，Delete 只 definition。此前独立 GET 的初始化不归本命令 rollback。

原 Xray 保存与 Clients 关联是后续两个独立动作：原实际控件编辑/Submit 只 local，原 Save 才写 Draft；原 Clients 原已存在 GlobalClient 明确入站选择及 Enabled 保存 Binding；CompileFrozen 此后按真实同库 GlobalClient UUID/HY2Auth/stat 与关联投影。新实例没有本操作新增成员，原source成员不继承。原 enabled 悬空 Binding 的 Compile 失败不被修复；生产亲验 fixture 的悬空 witness 为 disabled，以保留真实正常 Compile 消费。

## 正常页面

原 TemplatesPage 混合列表、独立查看真实 type/protocol/source/current version；Create/Update 显式 type、Node 与匹配保存 inbound/outbound。两 P0 不开放身份/认证编辑器。Update 请求保所选定义类型；Delete 原确认说明只定义/旧实例保留。新 inbound target/tag/空白 port、default 未选择→明确空或 ID、必要 dialer 独立选择；不预选/自动映射端口或路由。仅有有效 saved source/view/target 与完整输入可提交；失败保输入/实际 code/request_id，不自动重试。

类型/源 Node/源入站或出站/目标/模板/API、Reload、Cancel、新编辑沿原 generation token 使旧 selection/preview/saved/notice/error/pending 失效，迟到成功和失败都不能覆盖新目标/类型或留下旧“保存成功”。取消不发新请求；已发送操作结果不明须保持真实边界。成功只摘要实际新 inbound ID/template version/中心保存，给原目标 Xray 和 `/clients` 显式入口，不自动导航/覆盖原 workspace local，不 dump返回 Draft。说明完整配置沿用环境/秘密、需原 Clients 关联后 Compile。

真实 Node/Draft API 可先独立 GET 初始化空 version1，后续 F08失败仍留初始化；页面继续披露，未配置不能当可保存源。Template 命令只 GetTx，不对 GET 的写行为声称无副作用或 rollback。无 source Save、Push/Core运行/SSH部署/订阅刷新或其他规划自动完成。

## Worker 精确单写路径

从原28最大路径收窄为下列25，按实际需要修改，不要求填满；此处以外只读。业务/fallback/历史兼容代码删除无授权，发现必要变更先给具体作用/原因/影响；普通类型分支扩展保原行为不需另问用户。确切 scope 外事实沿 Worker→PM→Supervisor 窄扩，不能给整个目录授权。

```text
internal/controller/templates/types.go
internal/controller/templates/doc.go
internal/controller/templates/service.go
internal/controller/templates/instantiate.go
internal/controller/templates/inbound_template.go
internal/controller/templates/inbound_template_test.go
internal/controller/templates/instantiate_inbound.go
internal/controller/templates/instantiate_inbound_test.go
internal/controller/httpapi/templates/templates.go
internal/controller/httpapi/templates/templates_test.go
internal/controller/app/controller.go
internal/controller/app/controller_test.go
internal/controller/app/outbound_template_integration_test.go
internal/controller/app/inbound_template_integration_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/templates.test.ts
web/src/pages/TemplatesPage.tsx
web/src/pages/TemplatesPage.test.tsx
tools/inbound-templates-proof/prepare.go
tools/inbound-templates-proof/run.mjs
docs/pm/PM15/workers/inbound-templates.md
```

PM 单写 assignment 的16 current/catalog；Worker 仅本文任务维护实现、自己的 Reference、实际运行命令/输入与限制、精确提交和可运行材料入口。原 warehouse/migration/Copy/pure/Draft/Client services、原 Xray/Clients 页面与 App 路由不修改。新包内 helper 拆分可自主，不能旁造第二 PR/DB/模板真相。

## 最小可运行材料、输入与独立验收

Worker 随产品提交 tracked `tools/inbound-templates-proof/prepare.go`、`run.mjs`，只组织本能力正常 Controller/SQLite/embedded SPA 原流程；私有 input/runtime/deps/output 在各 assigned `.local/inbound-templates/`。原 source 文件必须可读、可独立重跑，不交只有日志/截图或依赖 Worker 旧 cwd 的外部脚本。依赖精确命令、runtime version/安装位置在本文 Worker结果节记录，不改项目 lockfile。缺约定材料由原未 accepted Worker补齐，PM 不长期代做 runner/fixture。

`prepare.go` 支持 `-mode prepare|snapshot|fail-on|fail-off -input <json> -db <fresh sqlite> -key <fresh keyfile> -output <json>`；prepare 用原正常迁移/领域 provider 创建明确 fixtures，不预建新 inbound template/实例。snapshot 对**全部实际15表/schema**稳定按 row内容比较，含 node_snapshots，不过滤统计/时间/历史。fail-on 只在本题目标 node_drafts UPDATE 设置可解除的真实 SQLite ABORT trigger，fail-off 精确移除；比较基线在 trigger 装好后，不能用 mock SQL 失败或排除失败之后表。

`run.mjs` 支持 `--input <json> --db <sqlite> --key <keyfile> --controller <normal embedded executable> --run-dir <private dir> --port <http port>`；自己启动/停止原 Controller、同 DB/key 第二进程、全新 browser/profile，退出清本题进程/端口，原 polling 配置/行为不改。每阶段保原 HTTP/status/envelope、完整 safe/source/Draft/compiled/maps/trace、实际 inputValue/UI动作与全表对照；最终 exit0 才报告通过，失败非零且保原原因。不能改 compiled JSON 迁就原 renderer。

private input v1 必须含：`source_id,target_id,client_id,disabled_client_id,template_prefix,existing_port,api_port,listen,interface,certificate_file,key_file,vless_uuid,hy2_auth,stat_identity`；以及 `vless,hysteria2` 各对象 `{source_inbound_id,template_name,tag_v1,port_v1,tag_v2,port_v2,edited_tag,edited_port,unsaved_port}`；目标 refs `{default_id,default_tag,dialer_id,dialer_tag}`；旧 outbound `{template_name,tag,source_outbound_id}`。字符串原样、不生成替代 literal；端口分别明确且不冲突。Worker 提供自己全字段真实输入与逐字段 oracle，PM 使用全部新 literal、新身份输入/端口和 fresh DB/key。脚本应从这些 caller 输入取得值，无固定 Worker Node/模板/身份/key/port；fixture 完整高级值可有明确固定边界值及独立 expected 文件，不从待测输出反推期望。

prepare fixture：两 P0 保存源有真实 source membership；目标已有合法入站 `inbound-1` 与原合法 enabled关联，另 disabled Binding 的 InboundIDs 有 `inbound-2,inbound-4` 悬空 witness，源和目标其他配置/身份保持。两个独立 target outbounds ID 与 tag 不同，default/dialer 不猜同字符串；VLESS source 非空 dialer，HY2 source 空 dialer。真实非零独立 A/B/ledger/history/applied/Task/revision/snapshot witness；旧六类完整 OutboundSnapshot payload及3006 schema/migration在初始基线保留。原 Binding编辑给正常已有 Client 追加目标新IDs，不借修改 disabled悬空 witness来通 Compile。首次/第二新ID literal oracle 为 `inbound-3`/`inbound-5`，后续实例按原 occupied事实给独立明确 oracle。

必须交付并由 PM 本人读 fixed diff/真实链/原 runner输入与 oracle 后亲跑：

1. 正常 Templates 两 P0 Create/List/Get/safe view/instantiate；源保存后变化不追随，显式 Update 当前v2/new instance用v2、旧v1实例完整保持；Delete只definition、旧实例及后来显式 Binding保留。未保存 source/target local不进入快照/Compile。普通返回无敏感配置，完整 stored snapshot/new InboundConfig按实际保存载体对照。
2. 每次 instantiate 只target Inbounds/version/time，旧全部Binding/身份/其他目标对象与source/模板行/15表非零其他状态保持，newID避disabled/悬空；明确 tag/port/default/dialer映射。原六存量payload/schema完全不改；混合List与一条原四字段 outbound完整CRUD/instantiate必要兼容，旧六协议网络矩阵不重验。
3. 原 Xray 每P0代表实际控件编辑/Submit/Save，原 Clients显式给已有Client关联新ID；sameDB-key新Controller/newbrowser原实际控件回读与原Compile消费真实VLESSUUID/HY2Auth/stat、明确default/tag/dialer。全部产物/maps/trace留存；无本题新Core运行/Push/SSH要求，Compile不是运行。
4. 一次真实SQL SaveTx失败，HTTP500/原request_id/无data、service零result/cause、template与target/all15表零partial；恢复后明确重试成功。新增tag/port冲突与缺source/target无初始化、严格missing/null/unknown/mixedarm/type/port和迟到UI失败保输入最小覆盖；全表按模板CRUD、实例、原Save、独立Binding、纯读/Compile、shutdown逐阶段分清。

相关测试：Go templates service/HTTP/root 真实SQLite（含同tx未提交读、只读reader/no source-member read、fulltyped deep-copy/max/presence、zeroresult/cause/rollback）、受影响旧outbound兼容；REST/page typed判别/严格response/错误code-request_id/oldtoken/newtype隔离；TypeScript和normal embedded SPA build。测试必要即止，纯文档改不重跑产品，旧#1988/#1962与静态raw/transport/Base64/native/ZIP证明按固定未变版本复用，accepted不唤醒/paused不调查。

## 通信、返回与整周期收口

消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，唯一入口 `/work/xui/tools/role-mailbox/role-mailbox`，RPC共享 `/work/xui/.local/role-mailbox/venv/bin/python`；Worker只向 `PM15-1990`，PM向`SUPERVISOR`。读 GITHUB 当前本人文档发布/取得/返回动作、WORKFLOW 创建/通信/返回章节；不把PM的Zcode职责交Worker。普通取版回执/status安静；可运行产品+材料能力checkpoint后继续，不等审批。无独立工作自然结束，由现事件链唤醒，不保活轮询。

Worker在此一个任务用detached连续commit，更新本文实际证据并向PM delivered，随即自然final；不是用户验收。PM实际取读/集成精确固定版本并回执，独立亲验后管理唯一产品PR、同PR current/catalog、Issue关闭、Worker自然终态accepted/精确archive与资源回收。必要证据source→稳定role-resources/hash、Git干净树/登记/临时进程资源全部闭合，PM才向Supervisor delivered并立即自然final；PM自身clean assigned/唯一branch和原证据留Supervisor，Supervisor随后核终验归档并同Role继任。中间checkpoint不作终验，不旁开文档PR/第二工作目标。

STATUS协作与保全原字节、1498 OPEN、c002锁/ref/bundle/归档、PM17 refs/old-stack/native/role-probe/shared.local/指定heads保持。两历史accepted未确认 `f08-recover-relay-timeout-1` / `sup-inbound-20260928-pm10-sync` 不reconcile/重发，paused不调查/唤醒。incoming #1988 final202文件66255193bytes与旧181中途区别、#1986 PM134/Worker169稳定映射保持，不从旧PM树回收推定遗失。自动授权持续有效；全节点模板/NodeClone/Relay/完整内部VLESS等下一非紧密目标交Supervisor后继，本任务不扩。

## 当前执行与证据

Worker产品/可运行材料已完成，固定产品commit `8903b2d05b9dd84bf14878a86f24f39cb4deff91`；本文证据随后独立detached提交，最终HEAD以原消息箱delivered为准。PM独立亲验/产品验收、唯一PR合并/Issue关闭/accepted/archive仍归PM；Worker完成不称PM验收。

本人来源、取得与角色：唯一WORKER-PM15-1990/直属PM15-1990，无辅助或下级。原thread `01a1213a-b801-7342-8b5c-ec253ec74be3`，当前turn `01a125b8-3a34-7762-919b-0d237413717a`，本次实核model `gpt-6.1-sol`/high、never/danger-full-access、error=null。原Oct9额度403是旧turn终态；本turn开始上下文cwd曾为/work/xui，最新native thread/read cwd已是assigned，全部产品工具显式workdir=assigned。HOME=/home/capi，CODEX_HOME=/home/capi/.codex，UID1002，auth与原AppServer控制socket均本人0600，sudo -n true通过；不输出auth内容。首核完整persistent list四条/一页、assigned一条/一页原件保在本人 `.local/inbound-templates/preflight/`，本turnthread/read及turn_context亦保留。不新建替代thread或调查paused/历史accepted。

实际只fetch唯一origin/codex/pm15-inbound-templates-1990，先取得/实读42b8e696，再ff取得/实读v1.1 `c65e6d68508b56772f2cad853af77ab19e57de06`，task SHA256 `b42ea12ce2fff2f243139256c301386027968db5ce35c62653d67d57529f51c4`。PM README仅两行新current `2bf964f24450a11fa3feefe83b5918fd68796f59`实fetch/show/read后cherry-pick为`2b71e9d50f173cb8995229ef22c5ab9182bfdbe7`，保在途产品；未旁合main。原instruction handled回执1042/1045/1046/1047，能力checkpoint1048后继续工作。来源理解为独立已保存配置与明确目标引用、原保存/身份消费者闭环，default只存在性、dialer唯一ID/唯一非空tag；PM current/catalog单写与Worker25路径保持。

实读current版本：README SHA256 `5c9a22ce99c62c745fc968cb5ac396056b53ca3678056ad3c7265d3752799ac1`；PLAN `bcd332377bb292bf80ff2c9f06a8f8c1d4e5880766e2d626db880b60df52736d`；REFERENCE_NOTES `ab388b0cc4e7d291a40aed85132a9843a981119e1e26dd66b98580562ad91bf9`。本人按启动链实读PRODUCT适用P0/身份配置分离/保存应用/内部凭据/非目标与ARCHITECTURE总体/单生成/依赖，完整#1988/#1962合同和全部任务直接provider-consumer。17适用catalog ID为C08-F01/02/03/04/10/11、C02-F59..64、C29-F09、C00-F04、C01-F18、C12-F01、C10-F02；CSV用BOM-aware DictReader，与MD相同input/output/responsibility/caller/calls/state/debug/test逐字段比对一致（Calls空CSV和MD破折号均无call），六API完整正文实读。原双镜像/取版hash原件 `preflight/{mirror-sections,acquisition-hashes,own-mailbox-receipts,path-audit}.json`，不沿用PM实读回执。

实现：原五字段Template/3006 SQL/OutboundSnapshot/TemplateSource/六carrier保持；new InboundSnapshot完整typed payload，service按实际type形成safe互斥source/references。CRUD沿原仓储和事务，Update同type/current version+1。新实例沿同tx current template/target/全部target只读Binding→原CreateInbound深副本，仅ID/tag/port/default及明确dialer tag→原copyDraftTx/Patch完整Inbounds追加一个/SaveTx一次。无源成员或GlobalClient读取、Binding writer、新DB/迁移/版本库/cache/fallback。HTTP一个DecodeJSON先raw keyset后选中typed arm，旧未知字段值类型仍INVALID；新字段类型错误APIBAD/范围INVALID。REST判别/互斥结果与原页面generation token接两类型，port空/default未选，明确空默认或ID；default选择用option index运输真实ID，避免任意caller ID与空映射占位值碰撞。成功只实际ID/version与原Xray/Clients链接；原Xray/Clients/App路由/pure/Copy/Draft/Client服务未改。

### 本人Reference实读

共享三个checkout实际HEAD/clean与表中固定SHA相同，本人hash原件 `preflight/{reference-checkouts,reference-files}.json`。remnawave `src/modules/config-profiles/config-profile.service.ts`完整get/list/create/update/updateConfigProfileTransactional（37..74、136..303），repository完整create/findByUUID/update/getConfigProfileByUUID及所用持久查询，converter全文、UniversalConverter直接provider全文、ConfigProfile/Inbound/WithInboundsAndNodes entity全文与prisma/schema.prisma421..475三模型。采用独立配置定义、关系和真实持久查询；拒绝finalJSON/排序修复、清clients/healing/关系全删重建、cache/squad/自动restart/实时引用。

3x-ui `frontend/src/lib/xray/inbound-clone.ts`全文及`frontend/src/models/dbinbound.ts`完整coerceInboundJsonField52..69：采用配置与成员分开/独立副本；拒绝清listen、默认disabled、随机port/计数重置、JS JSON clone和coercion空对象兜底。Xray-core `infra/conf/xray.go`InboundDetourConfig/Build101..210、`transport/internet/dialer.go`显式DialerProxy handler260..286完整：采用真实dialer tag与default ID分离，沿原renderer；不改Core/网络。原pure CreateInbound/advanced clone、CloneXHTTPSettings/cloneXHTTPValue、CloneHysteriaSettings/cloneHysteriaValue直接provider完整读，保存typed规范化边界取原GetTx decoder，未承诺保存前数字词法恢复。

### 可运行材料、自己的输入和oracle

tracked入口为 `tools/inbound-templates-proof/prepare.go` 和 `run.mjs`，不依赖外部Worker脚本。所有命令cwd为assigned；私有deps/cache/runtime/input/output留assigned `.local/inbound-templates/`。prepare四mode完整支持，旧14→正常3006 forward→reopen零迁移；只预建明确原domain fixtures/六legacy outbound payload，new inbound模板及实例全部通过正常API/页面创建。snapshot实际15表加sqlite schema、BLOB原字节、稳定全row内容排序，不过滤node_snapshots/统计/时间。fail-on只目标UPDATE真实ABORT，基线包含trigger；fail-off精确移除。

运行环境：Go1.25.0 linux/amd64 `/usr/local/go/bin/go`，Node26.8.2，Google Chrome154.0.8037.97 `/usr/bin/google-chrome`，Playwright1.56.1。`node tools/inbound-templates-proof/run.mjs deps`用原web package-lock npm ci安装assigned私有`deps/web`，browser npm install playwright@1.56.1到`deps/browser`；web/node_modules仅指向本task私有deps。Prettier3.6.2只用于允许文件格式化，PM运行不需它。正常 `run.mjs build`沿web/build-production.sh，产物`web/xpanel-controller` SHA256 `1c0f29c4859cdae78980a45ffe24280f6dc970ce889407df3f97142942f0d0cb`，嵌入正常SPA，原polling配置行为保持；fixture加密无效private key防实验室正常poll去真实SSH，未替换production入口/禁用polling。

自己的全字段真实input分别`worker-p1/input.json`、`worker-p2/input.json`（均0600），SHA256分别`048d5c2549d732ac4cf1d8cd8ac2b2ef1af018ac26e6ec239c8f2607c8945e50`、`808934ba49ce65d478c758a7a2dcc78afad89675ef4e40809fb2805a2d4f3bf8`。两输入Node/模板/Client/目标ID与tag/端口/路径/UUID/Auth/stat均独立literal；DB/key均fresh。输入逐字段按上方v1合同读，不产生替代caller值。固定边界仅原inbound-1及占用inbound-2/4、disabled witness UUID、core version、正常非零A/B/history计数/原六高级carrier最大数和presence；不是固定Worker目标或主身份。

独立oracle在正常被测命令前持久：逐字段input、literal期望新ID3/5/6/7/8、原已保存source/target的完整typed基线与六legacy payload/schema；期望new config由该基线仅覆明确五值，期望original Save仅明确tag/port，未从实例化或compiled输出反推。`worker-p1/final/oracle.json` SHA256 `8a9122e6d4c69cb62f02b33477ffad816f8bf626aece7310fa52c23d5fe01562`；p2 `a99d3f946f0d04490091db33987bbbbe76bd7d30d9c59ce6d6a1938972c00322`。本task source SHA256：prepare `4d0fcb9dbd911eb53634b6721389a593f5491b1000aba4b1122b65ba85088d7a`，runner `0152b1977db3ed58c82438c8482457e70c68ecb8a148184ec5fc8645c8dec4f0`。

实际成功命令（两次exit0）：

```sh
node tools/inbound-templates-proof/run.mjs --input .local/inbound-templates/worker-p1/input.json --db .local/inbound-templates/worker-p1/final.sqlite3 --key .local/inbound-templates/worker-p1/final.key --controller web/xpanel-controller --run-dir .local/inbound-templates/worker-p1/final --port 33301
node tools/inbound-templates-proof/run.mjs --input .local/inbound-templates/worker-p2/input.json --db .local/inbound-templates/worker-p2/final.sqlite3 --key .local/inbound-templates/worker-p2/final.key --controller web/xpanel-controller --run-dir .local/inbound-templates/worker-p2/final --port 34301
```

PM重跑先deps/build，再按v1自己的全部新literal写private input，以上五路径/HTTP port全部换成自己的fresh目录/DB/key；run-dir必须尚不存在，已存在DB/key明确失败，无覆盖。可单用prepare `-mode snapshot|fail-on|fail-off -input ... -db ... -key ... -output ...`核独立全表或trigger；完整正常脚本自行清进程。

两成功原件`worker-p{1,2}/final.log`，各final目录含input/expected/oracle、每阶段全15表/schema `.db.json`、controller原日志、HTTP/status/body（含request_id）、commands/实际控件inputValue/Submit/Save、完整compiled config/json/client_identities/inbound_bindings/outbound_identities/validation/trace、最终proof.json。p1 proof SHA256 `148f09a646d4ea81a1f6a2c92e7116b5d5adc538df75c50cd44d3375205ba061`；p2 `4e32e49037a8c841478435753d010e5c4c71c7bb80c3be84b780a9200e5054f0`。首跑中间失败run/run-b/run-c是脚本option可见性或LosslessNumber oracle表示比较问题，均非通过原件，保原原因；run-d是首完整checkpoint，最终固定源以两final成功为准。

### 本人验证结果、限制与资源

Go实际命令 `/usr/local/go/bin/go test ./internal/controller/templates ./internal/controller/app ./internal/controller/httpapi/templates ./internal/controller/store/templates ./migrations/controller/templates` exit0（`go-final.log`）。真实SQLite覆盖两P0全typed/max/RawMessage/order/pointer-zero/opaque、安全DTO、v1-v2独立/ID3-5、真实SQL原因/零result/无data/rollback、缺保存source/target无初始化、dialer/source歧义/范围/tag-port冲突；caller tx实际未提交template v7、target default与Binding占用被同tx消费，真实SaveTx后caller失败整tx回滚。只读reader类型无身份/Binding writer，源成员不读；默认重复ID仍按存在性成功，原outbound回归保持。

`node tools/inbound-templates-proof/run.mjs test`、`npm --prefix web run typecheck` exit0（`ui-final.log`/`typecheck-final.log`），覆盖lossless safe判别/互斥result、mixed response拒绝/原code-request_id、迟到success/newtype迟到failure隔离和原cancel。`run.mjs build` exit0（`build-final.log`），原Vite包体积提示非失败，不另扩性能目标。

两正常生产final均实际Create/List/Get/Update/Delete/两版本实例化、saved source变化不追随/未保存source local不入模板、原目标实际basic控件Submit零DB写与Save一Draft版本、未保存target local不入Compile；原Clients已有identity显式追加3/5/6/7，只该Binding变化，disabled悬空2/4保持。Delete定义后instance/后来Binding保持，new process/new browser同DB-key读实际edited值、Compile真实VLESS UUID/HY2Auth/stat、明确default tag及独立dialer tag。旧六payload/schema/migration字节保留，一条旧四字段outbound CRUD/instantiate成功。每阶段全部15表保全原非零A/B/ledger/history/applied/task/revision/snapshot，触及对象仅对应definition/targetDraft/后续独立sourceSave/targetSave/显式Binding；Compile/纯读/shutdown全表相等。真实SQL ABORT HTTP500/INTERNAL_ERROR/request_id/无data、输入保持、全15表/schema无partial，解除trigger后明确重试inbound-8；缺source/target/default/dialer、tag/port冲突、mixed/null/port类型/范围均零写。

限制：只两P0保存配置模板；完整保存typed与原renderer方向过滤不同，保存前词法/Profile缺provider不补；文件/地址适用性由用户处理，没有本题Core/Push/SSH/网络证明。旧#1988/#1962和静态consumer/网络固定未变证明复用，未重验accepted。未改STATUS/1498/c002/PM17 refs/old-stack/native/role-probe/shared.local或指定heads；未reconcile/重发两历史accepted未确认/调查paused。

资源：两final自己启动的Controller/browser均自然cleanup完，33301/34301无监听，未留xpanel-controller或Playwright进程；SQL失败trigger已解除。只本task ignored私有input/DB/key/deps/cache/logs和正常build artifacts保留供PM实取与后续稳定映射，本人不回收PM/旧Role材料。固定产品树clean，最终task-only文档提交后clean；原Git detached连续commit，PM取得fixed source/自己的fresh亲验后管理唯一PR及全部接受尾项。

## PM 独立验收与交付

PM15-1990实际取得Worker固定product `8903b2d05b9dd84bf14878a86f24f39cb4deff91`/task HEAD `b43469d9f711929ed34c65944ddcbdde3b30088e`，读完整19文件diff及实际provider/consumer和tracked prepare.go/run.mjs全部输入、fixture及oracle。精确cherry-pick为 `459879e7d4d558154db59e76eebb6c5fbfd390d1`/`7779c5e14f6db2681a124acf4957ba0ea12bbabd`，产品/任务19文件字节与Worker一致；Worker原134文件delivery manifest逐项bytes/hash已核。后续本节/current/catalog由PM写，产品代码保持此固定版本。

PM亲验cwd为 `/work/xui/.worktrees/pm15-inbound-templates-1990`。自己的input `.local/inbound-templates/acceptance/pm-input.json`（SHA256 `ae960f8acf38edc6fca8438083a81506a1188e39453031d4565785c93f29393f`）按实际prepare字段 `refs`/`outbound` 给全部新literal：新source/target/模板名、tag/ports/环境路径、真实Client UUID/HY2Auth/stat及default/dialer ID；fresh `pm-p2.db`/`pm-p2.key`。两P0保存编辑port分别29813/29913，未保存local为29814/29914；真实Client `pm15-p2-1990-client-oct10`、UUID `0f2b0d18-9d46-4f72-aaf8-30b01990cc61`、统计identity `pm15-1990-p2-stat@identity.invalid`与自己新的HY2Auth均从原Client投影，Compile实际default/dialer tag为 `pm15-p2-target-default-1990`/`pm15-p2-target-dialer-1990`。prepare在正常命令前写完整literal oracle/source/target/六旧carrier，PM另读原始HTTP、完整DB阶段和compiled真实内容核对，不以runner布尔总结代替。

精确命令（日志均在自己的 `.local/inbound-templates/acceptance/`）：

```sh
/usr/local/go/bin/go test -mod=readonly -count=1 ./internal/controller/templates ./internal/controller/app ./internal/controller/httpapi/templates ./internal/controller/store/templates ./migrations/controller/templates
node tools/inbound-templates-proof/run.mjs deps
node tools/inbound-templates-proof/run.mjs test
node tools/inbound-templates-proof/run.mjs build
node tools/inbound-templates-proof/run.mjs --input .local/inbound-templates/acceptance/pm-input.json --db .local/inbound-templates/acceptance/pm-p2.db --key .local/inbound-templates/acceptance/pm-p2.key --controller web/xpanel-controller --run-dir .local/inbound-templates/acceptance/pm-p2-run --port 60491
```

5个相关Go包count=1、REST lossless/strict wire/error与Templates实际控件/迟到隔离、TypeScript/原normal embedded build均exit0；正常Controller/SQLite/嵌入SPA生产亲跑exit0。PM独立构建binary SHA256 `184dba945506b4b94c31f4bde81c65403f6770af99e2909ccf25b872456188ed`；`go-test.log`/`ui-test.log`/`build.log`/`pm-p2.log`、run原始oracle/proof/http/compiled/48阶段DB与 `independent-result.json`留原件。

亲验逐项结果：

- 两P0正常Templates完整CRUD/current v1-v2、明确保存源独立快照、local不入快照，newID依次3/5/6/7避全部原Binding的2/4；所有旧Binding含disabled/悬空始终原字节/Enabled保持，源成员未继承。模板Update/Delete后旧实例与后续独立Binding不回写。原六存量carrier/schema/3006 SQL保持，混合列表及一个原HTTP四字段wire完整CRUD/实例兼容通过。
- 原两P0Xray实际基础控件Submit/Save各自保存tag/port，原Clients显式给已有真实Client关联新实例；新Controller进程、新browser同DB-key回读原保存控件，再原Compile完整JSON/身份maps/Trace/路由核对，真实UUID/HY2Auth/stat及显式default/dialer被消费，未保存local未消费。96 HTTP、80命令、14实际控件动作原记录保留。
- 48阶段全部15表及sqlite schema均比较，模板CRUD仅templates、实例与用户Save仅应有Draft行及完整组/Version+1，原Clients独立关联仅其Binding行；Compile/GET只读/新进程重开无写。其他groups/metadata、Node/B策略/usage/水位、原非零A-B/history/applied/Task/Revision/snapshot全保留。`29-shutdown`/`30-reopened`/`31-compiled-readonly`全部内容一致。
- 一个真实目标UPDATE触发SQLite ABORT，HTTP500 `INTERNAL_ERROR`/无data/request_id `90abdfe01b80bf53fcb6cbf86283325c`及原cause保留；`33-trigger-baseline`与`34-sql-failed`全15表/schema严格相同，无partial。移除明确trigger后用户显式retry得到inbound-8，正常结束trigger已解除、60491端口已回收；tag/port冲突、缺引用/源/目标及strict key/null/typed/range错误均按原wire返回并保持完整表。

原#1988/#1962及静态导出/网络证明按未改固定版本复用。本题只证明新配置持久链及正常Compile；未要求Core运行/Push/SSH部署。原production polling保持首次/30秒行为，fixture无效private key在SSH网络前失败；原日志和非零node_snapshots全表witness保留，无过滤。完整typed保存与原renderer规范化、Profile缺provider和证书/文件环境需用户处理的边界保持。

必要原件按source/bytes/SHA256迁到 `/work/xui/.local/role-resources/pm15-inbound-templates-1990/`，映射 `evidence-manifest.json`、PM完整验收 `acceptance.md` 与 `terminal.json`；原request/result保留，Worker自然终态/accepted/精确归档、唯一产品PR/Issue和Git/资源最终事实取[#1990](https://github.com/wcyws/xui/issues/1990)。PM自身clean assigned/唯一branch与原证据留Supervisor。本节只记录已发生产品亲验，不把checkpoint或PR Ready当整个周期交付。
