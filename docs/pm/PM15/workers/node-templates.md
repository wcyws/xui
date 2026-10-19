# #1993 整份保存配置的独立 node 模板

## 目标、版本与责任

唯一产品任务 [#1993](https://github.com/wcyws/xui/issues/1993)，tracking [#1403](https://github.com/wcyws/xui/issues/1403)。integrating PM `PM15-1993`，直属稳定 `SUPERVISOR`；PM assigned `/work/xui/.worktrees/pm15-node-templates`，唯一产品 branch `codex/pm15-node-templates`，初始 `62bb6c29cf9aa80ca0a5119c1c4fff9e40a350c6`。本文件与必要 current 的冻结提交是唯一 Worker 起点；创建后实际 request/result、thread、冻结 HEAD 与取读回执落本任务的交付记录和原 Issue，不填假值。

正常 `/templates` 增加第三种 `node` 模板：明确 source Node 的整份已保存 typed `drafts.Document` 独立快照、CRUD/当前版本，明确实例化到已有未配置、无 applied、全部 Binding 为空的 target。保完整四组和内部 ID/tag/顺序/引用，仅覆写用户明确输入的目标 Core APIAddress。随后由用户原 Xray 控件独立编辑/Save、原 Clients 显式关联已有 GlobalClient、同 DB/key 新 Controller 与新 browser 原 Compile 实际消费两 P0 身份及完整配置。

源的 active inbound 仅 VLESS/Hysteria2，active outbound 仅 Freedom/Blackhole/SOCKS/HTTP/Hysteria2/WireGuard；inactive VLESS arm 必须保值。已有目标覆盖/合并、NodeClone、完整内部 VLESS/Relay、自动 Push 及默认 Freedom 集合仍不在本能力。原两种单值模板、Copy、静态导出已交合同与证明继续有效，不宣称全模板完成。

PM 单写下面 13 份 current/catalog，先冻结本文件并提交必要 current，再创建唯一正式 detached `WORKER-PM15-1993`。Worker 初始 `gpt-6.1-sol/xhigh`、never/full、自有 capi 环境：已有 provider 足够，完整载体与三个互斥 wire arm、同 tx 保存及生产证明需要较细核对，选择允许升档而不增加协作者。Worker 不另建 branch/PR、不使用辅助 agent、不承担 PM 的 Zcode 管理；只向 PM15-1993 报告，PM 产品独立验收和合并。

## 首读与实际依赖

按 assigned `docs/README.md` 唯一链 → USER_REQUIREMENTS → DELIVERY → 本任务（Worker route），取 PM15 current/REFERENCE_NOTES、PRODUCT 的定义/P0/身份/高级配置/保存应用/非目标、ARCHITECTURE 的总体/依赖/单生成、下列完整适用 catalog/API 与实际 provider/consumer。创建和通信按 CODEX_ROLE_WORKFLOW 的本人动作；无须读 PM 的 Zcode 管理章节。

本人应完整读同任务授权 `/work/xui/.local/supervisor-node-templates-20261010/{assignment.md,cycle-publication.md,path-audit.json,catalog-read.json,dedup-decision.json}` 与同文 Issue1993。不要把旧活动 PM/Worker 指令当当前派单。原 [inbound-templates](inbound-templates.md) 的完整两 P0 typed/配置身份/保存消费与原 [outbound-templates](outbound-templates.md) carrier/wire 是直接前提；原 [入站 Copy](cross-node-inbound-copy.md) 只复用已有 Tx adapter/provider，模板不复用成员复制。

| 实际链 | 必须本人核的 provider/consumer |
|---|---|
| C08-F01/F11 → C01-F21/F40/F41/F02 | templates types/service/inbound_template；store/templates 原五字段 CreateTx/UpdateTx/GetTx/scan；draft GetTx 与 decodeDocument |
| C08-F04 → C01-F42/F21/F18/C10-F02 | instantiate/instantiate_inbound/copy_inbound 的 copyDraftTx；ListBindingsByNodeTx 全集合；Document/EmptyDocument/types/PatchService/SaveTx；app/controller.go 原同库 reader 注入 |
| C02-F59..F64 → templates service | HTTP templates 的严格请求解码、common DecodeJSON/error/result；六 route 的既有 router 只读 |
| C29-F09 → REST → 原保存消费 | 完整 TemplatesPage 与 templates API types/decoder/tests；原 XrayPage Save/Compile 与 ClientsPage BindingEditor/assignClient；CompileFrozen/BuildNodeIR 的 UUID/HY2Auth/stat/default/dialer 真实投影 |
| 正常证明 | 原 tools/inbound-templates-proof/prepare.go/run.mjs 的私有输入、正常 Controller/SQLite/嵌入 SPA、独立 oracle/全表阶段比较/进程清理；只复用组织，不重跑旧 accepted 网络矩阵 |

PM15-1993 已在 assigned 初始 HEAD 实读以上入口，证据 `.local/node-templates/preflight/provider-consumer-read.json`。Worker 必须自己实读所用完整函数和直接 provider/consumer；不足定向补查，不冒用 PM 或前任回执。

固定 Reference 只读：remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 config-profile.service get/list/create/update/updateTransactional，repository 对应持久方法、converter/entity、ConfigProfiles/ConfigProfileInbounds/ToNodes 模型；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整 inbound-clone.ts 与 coerceInboundJsonField。采用配置定义/节点关联/用户身份分离、独立配置与真实持久读取；拒绝 finalJSON 输入、clean clients/healing、关联全删重建/cache/squad/自动 startAllNodes、清 listen/默认 disabled/随机端口/计数重置、JS JSON clone 和空配置 fallback。普通 Go/JSON/React 选择沿当前代码择优，不要求 Supervisor 逐字段批准。

## 完整快照与版本合同

新增 payload schema `xui-node-template/v1`，精确对象：`{schema_version,type,version,source,document}`，`type:"node"`，`source:{node_id,draft_version,saved_at}`；`document` 为原 `xui-draft/v1` 整份 typed Document。保原五字段 Template entity/SQL/3006 迁移，不加列、历史表、cache/CAS/自动同步或第二真相。

Create 在原 WithTx 中对明确 source NodeID 调 GetTx，序列化完整 Document，再原 CreateTx/readback；新 template ID/current version1。Update 读已有 current template，要求同一 actual type，再读取本次明确保存 source，替换完整当前 snapshot、version+1、原 UpdateTx/readback；可明确换源，不能换模板 type。Get/List 按持久 actual type 解码安全 view；List 非 nil 空集合，混合三类型保持原排序。Delete 只删除模板定义，实例及后来的身份关联保持。源后续保存/成员变化、模板更新/删除都不追随或回写旧实例；模板 version 与 source/target Draft version 分开。

source 只读配置，不读取 source Binding/GlobalClient。完整保留 Inbounds/Outbounds/Core/RawPatch、内部 ID/tag/顺序/default_outbound_id/dependency_outbound_id/dialer tag、typed 与 opaque/RawMessage、大数/presence、RawPatch absent/null/value、所有未选协议 arm、ProfileRefs/UI 字段和配置中的秘密。仅按 active protocol 判断授权，不把 inactive VLESS 值当 active VLESS。当前 [#2121 ordinary 整份合同](vless-node-reuse.md#资格完整配置与版本)使原六加普通 VLESS RAW/XHTTP/WS/gRPC matching；typed service_uuid 空、matching 非nil对象（{}有效）、none或matching TLS/Reality，不以 id/level 完整性或 Compile 认证作快照 gate。内部/双源/非string service_uuid/坏matching及其他未授权 active protocol 仍拒绝。#1993 原亲验仅当时两P0/六出站，未改写为本次通过。不得从 Compiled 逆建、拣子字段重造、清秘密、修复 Profile/bad config 或恢复保存前数字词法。source 的 NodeID、Draft version/created/applied/revision、SSH/Node 资源、Client/Binding/A-B/账本/Task 不进入 Document 副本。

## HTTP 与安全 view：第三个互斥 arm

原六路由和 common envelope/status/code/request_id 不变；原两 arm 的精确 required/unknown/null/wire/response 取原任务，原字段不能新增或省略。新 node wire 如下，全部字段 required、non-null、string；name/source/target/APIAddress 非空、原值不 trim。未知或混合字段即使为 null 也拒绝；body 仍原 1MiB/单 JSON 值。这里只要求明确非空 APIAddress，不增地址语法/推断规则，原 Compile 负责实际适用性。

| 原路由 | node arm |
|---|---|
| POST /api/v1/templates | `{"type":"node","name":"saved-node","source_node_id":"source"}` |
| PATCH /api/v1/templates/{id} | 与 Create 同三字段，要求持久 template actual type=node |
| GET /api/v1/templates / GET /api/v1/templates/{id} | 只返回下面安全三类型 union，node source 不带单值 selector |
| DELETE /api/v1/templates/{id} | 保原 `{"template_id":"id"}`，只定义 |
| POST /api/v1/templates/{id}/instantiate | `{"type":"node","target_node_id":"target","api_address":"127.0.0.1:16102"}` |

node 安全 TemplateView 精确 10 个 top-level key：`id,name,type,schema_version,version,source,created_at,updated_at,counts,environment`；`source` 精确 3 个 key `node_id,draft_version,saved_at`；`counts:{inbounds:number,outbounds:number}` 为实际集合长度（含零），`environment:[]EnvironmentValue{name,value}` 非 nil。没有 protocol/references、单 inbound/outbound ID、document/payload/raw patch/身份/秘密。环境由原命名白名单聚合，包含 Core type/target version/APIAddress 及各入出站的 Listen/port/interface/证书文件或上游地址等必要适用信息；当前 active ordinary VLESS 以 Outbound N 命名 parent/一层 download address-port/interface、present TLS/Reality serverName/cert-key file，原六 inactive VLESS 不新增提示，具体 present-arm 边界取 #2121；必须命名所属入出站，拒绝枚举任意 opaque 字段或把 auth/私钥/Sockopt dialer 字符串当环境。沿原含 `://` 或 `@?#` 的认证环境隐藏规则；UI 说明文件/监听/上游需用户在原编辑器核查。

node InstantiateResult 精确 `{"type":"node","template_id":"id","template_version":1,"draft":<真实 target Draft>}`，不伪造 inbound_id/outbound_id；原 inbound/outbound 结果完全保持。REST decoder 逐 arm 校验 exact keys/schema/source/counts/真实 target NodeID，继续 lossless-json；必要类型扩展不改变旧 payload 或浏览器数值。Go struct/helper 的具体组织由 Worker 沿原风格选择，不能为第三 arm 引入通用注册框架。

原错误映射保留：输入/actual type 不匹配/未授权 active protocol INVALID/400，缺模板/source/target NOT_FOUND/404，已配置/applied/Binding target CONFLICT/409，坏持久 snapshot 沿原 templates.snapshot_invalid/500，真实 tx/provider/Save 失败 INTERNAL_ERROR/500 且直接调用保原 cause。失败零 result、HTTP 无 partial data，不回显配置/SQL 内部文本，不重试或假成功。

## Instantiate：一个 tx、一个完整 target 保存

1. 原 WithTx 内读 current template/GetTx target/现 ListBindingsByNodeTx 的全部 target Binding；所有 reader 与 Save 使用同一个 caller-owned `*sql.Tx`，不读 source、不开第二事务/DB。root reader 已注入，不增装配/调用边。
2. target 必须有原保存行，其 Document schema 沿原 decoder 为 xui-draft/v1；`len(Inbounds)==0 && len(Outbounds)==0`（nil/空都空）、`Core==CoreMetadata{}`、`RawPatch.Present==false` 且 Value 为 omitted/nil/空白或 JSON null，才是未配置。Present=true 即使 value=null 也不是空态；Present=false 但有非 null value 也不视为空态。target.LastAppliedRevision 必须为空；全部 Binding slice 长度必须零，disabled/空 InboundIDs/悬空记录也不能忽略。不给 version=1 条件，不要求 Node 元数据、A/B/history/Task/snapshot 为零，不清除/合并既有状态；missing target GetTx 原404且不初始化。
3. 解码取得独立完整 Document，仅赋 `Document.Core.APIAddress=input.APIAddress`。CoreType/TargetVersion、监听/端口/证书文件/其他地址、所有 ID/tag/顺序/引用保值；不改名/生成 ID/身份、不补 Freedom/默认路由、不搬文件或修复坏配置。
4. 复用现 `copyDraftTx` + `drafts.NewPatchService`，四个完整组 Inbounds/Outbounds/Core/RawPatch 全部非 nil；一次原 SaveTx/readback、target Version+1。原 Patch 可能再 GetTx 同一 target，允许原行为；禁止绕过 Patch 或复制 source Draft envelope。保 target NodeID/CreatedAt/LastAppliedRevision 和全部独立状态；UpdatedAt 为原数据库返回。只有 commit 成功才返回 current template version 和真实保存 Draft；任一失败零 result/cause/rollback。

原 standalone Patch 的两个 repo 调用/独立事务责任不变；原两单值模板仍仅完整追加一个对应组并原 SaveTx。无 source Binding/identity read 或 Binding writer、自动 Compile/Push/SSH/Task。正常 Draft GET 可先独立初始化空行再 F08 身份读取失败；这与模板命令各自事务分开披露。

## 正常 Templates 与原消费者

第三 type=node 的源选择只 Saved Node 和读回 Draft 当前版本，不要单 inbound/outbound selector；保存使用 backend source GetTx，不送浏览器 Document/local。预览显示来源/current version/两个实际 count 和命名环境/未配置目标要求，不伪造 singular protocol。显式 target 与 APIAddress 输入；node 不显示 tag/单值 port/default/dependency/dialer 映射控件，内部集合引用保值。新旧类型同 List/Get/CRUD/current version，Update 同 actual type 重新取明确保存 source，确认 Delete 只定义。

成功显示真实 template version/target Draft version 和原 Xray/Clients 链接，不导航、不覆盖别的 local workspace、不自动关联/Compile/Push。沿原 token 在 type/source/target/template/API/Reload/Cancel/新编辑变化时使旧选择/结果失效并拒绝迟到响应；pending/error/notice 的原行为保持，失败保用户输入/code/request_id。适用性由用户原 Xray 控件独立检查/编辑/Save；原 Clients 给已有 GlobalClient 明确选择两 P0 target inbound 与 enabled 后保存，原 CompileFrozen 才投影真实 UUID/HY2Auth/stat/default/dialer。Compile 对原 Profile/raw patch/Core/API/引用错误照常返回，中心保存/Compile 都不代表运行。

## 精确单写 allowlist

Worker 最多以下 23 个产品/任务路径，按实际需要使用，不要求填满；新的文件可创建，其他 provider/consumer 全只读。唯一 Worker assigned `/work/xui/.worktrees/worker-pm15-node-templates-1993`，detached 于本合同冻结提交；不得触碰 PM current、其他树/共享资源或自行建第二产品 branch。

```text
internal/controller/templates/types.go
internal/controller/templates/doc.go
internal/controller/templates/service.go
internal/controller/templates/instantiate.go
internal/controller/templates/inbound_template.go
internal/controller/templates/node_template.go
internal/controller/templates/node_template_test.go
internal/controller/templates/instantiate_node.go
internal/controller/templates/instantiate_node_test.go
internal/controller/httpapi/templates/templates.go
internal/controller/httpapi/templates/templates_test.go
internal/controller/app/node_template_integration_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/templates.test.ts
web/src/pages/TemplatesPage.tsx
web/src/pages/TemplatesPage.test.tsx
tools/node-templates-proof/prepare.go
tools/node-templates-proof/run.mjs
docs/pm/PM15/workers/node-templates.md
```

PM 单写 13 current/catalog：PM15 README/PLAN/REFERENCE_NOTES；PM16 README/WEB；PM17 README；PM04 README；core STATUS/ARCHITECTURE/DELIVERY_STAGES；catalog API_COMMANDS/active_function_ownership.csv/FUNCTION_CONTRACTS.md。本文件首次冻结归 PM，Worker 以后只追加真实交付材料/代码链/取版/命令/结果，不擅改冻结业务边界。

catalog 只 15 行：C08-F01/F02/F03/F04/F10/F11、C02-F59..F64、C29-F09 仅 name/input/output/responsibility/state_contract/debug_event/test/paths/active_worker_task；C01-F18 仅 state_contract 的 F04 全部空 Binding caller 事实；C10-F02 仅 state_contract/test/active_worker_task 的 F04 四组分支。源/MD 所有适用字段同文，含 Paths/Worker task（缺原字段只镜像补回源表值）。534 永久 owner/ID/points、原 calls/callers/active_call_edges 不变。scope 外若实际必需，先给确切 provider/consumer、路径与原因交 PM→Supervisor 窄扩；本题无业务代码/fallback/历史兼容删除授权。

## Worker 必交可运行材料与完整 caller input

产品同时交 tracked `tools/node-templates-proof/prepare.go` 与 `run.mjs`，不交结论替代 runner。私有 deps/input/DB/key/Controller/config/browser/日志在各自 assigned `.local/node-templates/`，不改依赖锁、产品配置或旧证明脚本。沿原脚本组织提供 `deps/test/build/proof` 模式；正常 `web/build-production.sh` 编译真实 embedded SPA/Controller，不能用开发 server/mock 替代；deps 安装在本任务私有目录，必要 node_modules 指向同树私有依赖，清理仅本题拥有内容。

`prepare.go -mode prepare|snapshot|fail-on|fail-off -input <caller JSON> -db <fresh SQLite> -key <fresh key> -output <JSON>`：仅建立原 domain fixture/原 migration 和两类旧 template baseline；第三类型模板与实例必须经正常 browser/API 创建，不能 SQL 或新 service 预置假成功。prepare 拒绝复用现存 DB/key，真实随机新 key 自有0600，原14 migrations→仅原3006 forward→reopen0 验证。snapshot 保存所有15业务表的全部行/列与完整 schema，blob 为 hex、稳定排序，大数 lossless；fail-on/off 只针对 retry_target 的 node_drafts 原 Save UPDATE 安装/移除一个真实 SQLite RAISE(ABORT) trigger。

完整 caller 输入形状如下；Worker 用自己 w1 literal，PM 读 fixed diff 与完整 input/oracle 后另写全部新 p2 literal/fresh DB-key，不能只换 run-dir。支持可明确选择 Chrome 路径/私有依赖路径，不造通用实验室。

```json
{
  "fixture_id":"node-1993-w1",
  "source_id":"node-1993-w1-source",
  "target_v1_id":"node-1993-w1-v1",
  "target_v2_id":"node-1993-w1-v2",
  "retry_target_id":"node-1993-w1-retry",
  "legacy_target_id":"node-1993-w1-legacy",
  "configured_target_id":"node-1993-w1-configured",
  "binding_target_id":"node-1993-w1-bound-empty",
  "applied_target_id":"node-1993-w1-applied-empty",
  "missing_target_id":"node-1993-w1-missing",
  "client_id":"node-1993-w1-client",
  "guard_client_id":"node-1993-w1-guard-client",
  "template_name":"node 1993 w1 version one",
  "template_name_v2":"node 1993 w1 version two",
  "listen":"127.0.0.11",
  "interface":"node-1993-w1-iface",
  "certificate_file":"/fixture/node-1993-w1-cert.pem",
  "key_file":"/fixture/node-1993-w1-key.pem",
  "source_api_address":"127.0.0.1:16101",
  "target_v1_api_address":"127.0.0.1:16102",
  "target_v2_api_address":"127.0.0.1:16103",
  "retry_api_address":"127.0.0.1:16104",
  "vless_uuid":"13dd7709-687f-4b08-8dd8-7e964c3be240",
  "hy2_auth":"node-1993-w1/+?#@ auth",
  "stat_identity":"node-1993-w1-stable-stat",
  "vless":{"id":"node-1993-w1-in-vless","tag":"node-1993-w1-vless","port":39711,"edited_tag":"node-1993-w1-vless-edited","edited_port":39713,"unsaved_port":39714},
  "hysteria2":{"id":"node-1993-w1-in-hy2","tag":"node-1993-w1-hy2","port":39712},
  "outbounds":{
    "freedom":{"id":"node-1993-w1-out-free","tag":"node-1993-w1-free"},
    "blackhole":{"id":"node-1993-w1-out-block","tag":"node-1993-w1-block"},
    "socks":{"id":"node-1993-w1-out-socks","tag":"node-1993-w1-socks"},
    "http":{"id":"node-1993-w1-out-http","tag":"node-1993-w1-http"},
    "hysteria2":{"id":"node-1993-w1-out-hy2","tag":"node-1993-w1-hy2-out"},
    "wireguard":{"id":"node-1993-w1-out-wg","tag":"node-1993-w1-wg"}
  },
  "outbound_template_name":"node 1993 w1 legacy outbound",
  "outbound_instance_tag":"node-1993-w1-legacy-out",
  "inbound_template_name":"node 1993 w1 legacy inbound",
  "inbound_instance_tag":"node-1993-w1-legacy-in",
  "inbound_instance_port":39715
}
```

prepare 独立构造并输出 expected typed source：两 P0 inbound 与按上表顺序的六 outbound；原完整 inactive carrier、opaque max uint64/typed max int64/false pointer/null/零值/有序数组/UI 保值 witness；原 Core xray/26.7.28 与明确 source API；RawPatch 为可编译对象（log warning 与 opaque 大数 witness）。实际两入站 default_outbound_id 均明确 freedom ID、VLESS inbound Sockopt dialer=freedom tag、HTTP dependency=freedom ID、SOCKS Sockopt dialer=freedom tag，Compile 不补路由；原 auth/TLS/文件配置用本次 caller literal。ProfileRefs 的非空保值与真实缺 provider 错误放相关 Go 测试，不修复成能编译 fixture。

target_v1/v2/retry 为已保存 EmptyDocument，其中至少一目标通过原 Patch 明确保存空四组而 version>1，证明不靠version1；legacy target 有旧单值模板所需明确 freedom 候选，configured target 有配置；binding target 是空 Document 但 disabled/空或悬空 InboundIDs Binding；applied target 是空 Document 且有真实本节点历史 applied。另在独立 source/configured/guard 状态中建立非零 Client/Binding、Node A/B policy、watermark/usage、revision/applied、Task 与 node_snapshots；这些不是新实例的额外拒绝条件。用原加密的无效 SSH private-key fixture 阻止真实连接，保原 Controller polling 运行并记录其实际结果，不关闭 polling 或排除 snapshot 表。

## 独立 oracle、动作与命令

runner 必须保存 caller input 原字节、prepare expected、15表/schema prepared snapshot、独立 oracle、每阶段 HTTP 请求/原 envelope/code/request_id/SQL cause、页面控件/实际行为、原 Compile 完整 JSON/config/maps/trace、同 DB/key 新进程/新 browser 记录和实际 commands/exit。先核 saved source 与 prepare 的独立 typed expected 相等；之后预期 Document 从这个已核 source 单独 lossless 深副本，只改明确 target API，不调用新产品 helper/从结果反造 oracle。v2 expected 仅原 Xray 明确保存的源变化；旧实例和后来 Binding/identity 的 expected 始终独立保留。

必须沿正常 embedded SPA/SQLite 完成整条能力：Create/List/Get/安全 node preview/v1实例；未保存 source local 不入 snapshot；原 source Save 不追随 v1；显式 Update 同type→current v2、新空 target 得 v2，旧实例保持；target 原代表 VLESS tag/port 控件独立 Save，未保存 local 不入原 Compile；原 Clients 显式关联已存在 client 到两 P0 target ID，启用后重开同 DB/key 新 Controller、新 browser 原 Compile，assert 真实 UUID/HY2Auth/stat/两入站明确 default 与 dialer、六 outbound 配置及 Core/raw patch；再 Update/Delete 只定义，旧实例与后来 Binding 不变。各阶段只允许实际动作的精确行变化，不把整个 node_drafts 或 bindings 表放开。

已配置 target、空 Document 但 disabled/空或悬空 Binding、已有 applied、missing target 分别真实409/404零写；一个真实 retry target Save SQL500/no data/原 cause，trigger baseline 与失败后所有15表/schema逐项完全相等；移除 trigger 后用户显式 retry 成功。必要 Go 证据证明 current template/target/all Binding/readback/save 同一 caller tx、一次 Save/commit、失败零 result，无 source Binding read/writer。只触及两条旧 arm 的实际 CRUD/实例及 mixed list、baseline payload bytes/原3006 SQL hash；不重跑旧 accepted 网络/字段矩阵。

Worker 在自己的 assigned 运行并记录，PM 在自己的 assigned 亲跑以下实际命令；脚本应接受这些参数并写出默认可复查 artifact，不依赖旧 accepted 树或外部临时状态：

```sh
go test ./internal/controller/templates ./internal/controller/httpapi/templates ./internal/controller/app -count=1
node tools/node-templates-proof/run.mjs --mode deps
node tools/node-templates-proof/run.mjs --mode test
node tools/node-templates-proof/run.mjs --mode build
node tools/node-templates-proof/run.mjs --mode proof --input .local/node-templates/pm-p2/input.json --db .local/node-templates/pm-p2/controller.sqlite3 --key .local/node-templates/pm-p2/controller.key --run-dir .local/node-templates/pm-p2/run --controller web/xpanel-controller --port 16190 --chrome /usr/bin/google-chrome
```

test 模式跑相关 templates REST/page 测试与 TypeScript；build 必须调用正常 web/build-production.sh。deps 可复用同 assigned 已核安装，但自己 fresh DB/key 和 literal 不复用。未完成材料/失败由原未 accepted Worker 返修；PM 不在 accept 后长期代做产品/证明实现。相关验证与生产链足够即止，不新增全量测试、安全专项/Core/Push/部署要求。Worker delivered 后立即自然 final，普通 status/ack 安静；无独立工作自然结束等现有事件。

## 文档、验收与资源闭合

PM 冻结后向 Supervisor 报 capability checkpoint，Worker 首次实际新链集成向 PM 报 checkpoint，PM 完整产品亲验后向 Supervisor 报 checkpoint；这不暂停已有授权，也不等逐项批准。必要 current 和本任务实际取版应有 fetch/read/integrate 回执，branch 不自动同步。实现/材料缺项交回原 Worker；发生业务裁决/越权/未授权删除沿原链，不自行扩大。

同唯一产品 PR 包含完整适用 current/双 catalog/API 和真实任务材料；PM 读 fixed diff/provider-consumer/runner full input-oracle，以自己新 literal/fresh DB-key 亲跑，核业务链/真实引用/全部15表含非零 snapshot/旧两 arm 与原SQL字节/文档/allowlist。合并、Issue 收口、Worker 自然 completed/error=null、accepted/精确 archive、必要 source→stable role-resources 文件/bytes/hash、干净 detached树/Git登记/本题临时进程与依赖清理闭合后，PM 才 delivered 并立即自然 final。PM 自身 clean assigned/唯一 branch/原 DB-key 与证据留 Supervisor，不备份完整 checkout/Git admin/cache。

STATUS 协作与保全原字节、1498 OPEN、c002/PM17 refs/old-stack/native/role-probe/shared.local/十指定 heads 原样。两历史 accepted 未确认不 reconcile/重发，paused 不调查/唤醒。#1990 原271文件+16修复附录+184源映射（复用145/新增39）、#1988 final202文件66255193bytes（非181中途）、#1986 PM134/Worker169稳定映射分别保全，不从旧树回收推定遗失。

## 实际交付记录

冻结/Worker取版与完整产品/材料交回已发生，下节保留原Worker实际记录；PM独立完整亲验也已通过，见本文PM验收节。精确唯一PR/Issue、自然终态/accepted/archive与资源终态取原Issue1993和稳定terminal.json，不预写未来终态。


### WORKER-PM15-1993 实际产品交回（2026-10-10）

本人唯一正式 Worker 为 `WORKER-PM15-1993`，直属 `PM15-1993`（thread `01a125f9-2d9c-74f0-8f3f-875062145cd3`）。本人 thread `01a12612-9a3e-7851-9bc9-df603121f1a6`、首次真实 turn `01a12612-9aff-7661-8414-4468ae406501`；assigned `/work/xui/.worktrees/worker-pm15-node-templates-1993`。本人实际 model/effort 为 `gpt-6.1-sol/xhigh`，never/danger-full-access，非空 active/inProgress、error=null；capi uid1002、自有 `/home/capi`/`/home/capi/.codex`，auth capi/0600，原 native socket capi，sudo -n 成功。全持久列表和 assigned 列表完整分页各一页，本人可见；没有 auxiliary agent、第二 branch/PR 或 PM Zcode 管理动作。

本人完整授权五材料和 live OPEN Issue1993、assigned 唯一链、当前任务/current、适用完整15 catalog/API、指定 provider/consumer 和固定 Reference 均实际取读。执行 `git fetch origin codex/pm15-node-templates`、`git merge --ff-only 70ae5a7f8a2d7aecc80209dd87e8dfea62a95656`，结果 Already up to date；实际集成、初始 detached HEAD 与完整 current/task 冻结均为 `70ae5a7f8a2d7aecc80209dd87e8dfea62a95656`。本人回执已由 mailbox status 发直属 PM。本人读摘要/版本摘要在 `.local/node-templates/preflight/provider-consumer-read.json`，原身份/分页/Issue/23 allowlist/current核对在同目录；这是本人读取证据，不冒用 PM 回执。

产品使用23路径中的20个（19产品/材料、1任务记录）。PM current/catalog 13路径不写；原 Copy、provider、pure、store、root BindingReader 注入、router、原 XrayPage/ClientsPage、原3006迁移保持原字节。当前调用链：原 C08 Create/Update WithTx → source GetTx → nodeSnapshotFrom 序列化完整 typed Document → 原五字段 template repo CreateTx/UpdateTx/readback；Get/List 按 actual type 走 node safe view，旧两 arm wire 保持；Instantiate 原 WithTx → current template/target GetTx、全部 target ListBindingsByNodeTx → node 空态/applied/Binding 判定 → 仅 Core.APIAddress 覆写 → 原 copyDraftTx/PatchService 四组非nil → 一次 SaveTx/readback → commit 后真实 Draft/result。没有 source Binding/Client read 或 identity writer。

HTTP 仍六原路由，node Create/Update 三字段、Instantiate 三字段互斥 arm；node view 10字段、source3字段、实际counts与有所属顺序的白名单环境，省略单值 protocol/references/selector。REST lossless decoder、Templates 第三类型与原 token 接通；node 源只选择 saved Node，不送 local Document，目标API明确输入。原两类型 selector/tag/reference 控件继续工作；node 成功显示真实两个版本及原 Xray/Clients 链接。没有自动关联、Compile、Push、导航或覆盖其他 local workspace。

Reference 固定 remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的配置 CRUD/repository/entity/converter/models，以及3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整 clone/coerce。采用配置定义、节点关联、用户身份分离及独立保存；不采用 clean clients/healing/cache/squad/全删重建/自动启动/清listen/随机端口/计数重置/JS JSON clone/空配置fallback。普通 Go JSON、React/DTO/错误处理按已有结构实现，不增注册框架或通用实验室。

#### 证明输入纠正和实际夹具

PM mailbox 指令 `pm15-1993-checkpoint1056-input-fix` 决定将上方 caller 示例原位改为 `"hy2_auth":"node-1993-w1/+?#@ auth"`，本人已 handled 回执。最初示例首尾空白被原 PM04 `store/clients/repository.go` validClientText 拒绝，原 CreateClient 直传；本人未 TrimSpace、未改 provider，也不宣称 GlobalClient 支持首尾空白。实际 w1 input 与上方修正后的完整 literal 一致；保内部空白、`/+?#@`、实际秘密原值。主链可编译 active inbound protocol_config 用原支持字段；opaque uint64/null/零/有序数组放完整 outbound carrier/RawPatch，typed max int64/false presence放 inactive VLESS transport arm。HY2 outbound version=2 是原编译要求。ProfileRefs非空保值和真实缺provider错误由Go真实root测试证明，未修复配置。

独立 `prepare.go` 只经原domain建立8个Node/saved drafts、2已有GlobalClient/原Binding、非零policy/ledger/revision/applied/Task/snapshot和旧两template baseline。原14 migrations到2014 → 仅3006 forward → reopen0；每次拒绝已有DB/key、随机新key0600；node模板全部由正常SPA/HTTP创建。target_v1原四组空Save后version2、其他空目标version1；空但disabled/空ID Binding和真实applied空目标拒绝。target_v1非零NodeQuota/snapshot保持，未要求独立状态清零。原polling保持开启，原加密无效private-key fixture产生 `SSH_AUTH: ssh: no key found`，完整记录在两个Controller日志；全部15表比较含非零node_snapshots，没有排除polling表。

#### 实际命令、结果与保留材料

本人运行（assigned cwd，Go实际二进制 `/usr/local/go/bin/go`；runner默认该路径且支持 `--go`）：

```sh
/usr/local/go/bin/go test ./internal/controller/templates ./internal/controller/httpapi/templates ./internal/controller/app -count=1
node tools/node-templates-proof/run.mjs --mode deps
node tools/node-templates-proof/run.mjs --mode test
node tools/node-templates-proof/run.mjs --mode build
node tools/node-templates-proof/run.mjs --mode proof --input .local/node-templates/w1/input.json --db .local/node-templates/w1/controller-delivery.sqlite3 --key .local/node-templates/w1/controller-delivery.key --run-dir .local/node-templates/w1/run-delivery --controller web/xpanel-controller --port 16190 --chrome /usr/bin/google-chrome
```

Go三相关包、templates REST/page与TypeScript、原 `web/build-production.sh`正常 embedded SPA/Controller均exit0。依赖仅本题私有 `.local/node-templates/deps/{web,browser}`，web/node_modules指向本题私有web依赖；原package-lock和build脚本未改。build npm audit/React Router未来flag/Vite chunk size仅原工具输出，不追加本题机制或全量矩阵。

主证据为 `.local/node-templates/w1/run-delivery/`：`input.json`完整原字节、`expected.json`独立typed source/原迁移/SQL hash、`oracle.json`已核source独立lossless副本、`00-prepared.db.json`及全部38阶段15表/schema、`http.json`实际请求input/envelope/code/request_id/页面控制、`compiled.json`完整原Compile JSON/maps/trace、`commands.json`原Go/Controller实际argv/exit/新process pid/同DB-key/Chrome记录、`sql-cause.log`真实root Save失败cause/零result和`proof.json`结论/hash、两个Controller日志与最后页面。实际完整input sha256为 `78da18c041e806b12168dfc297d7248e57e5b549e5f3ca837401653aa0e288c1`；正常binary sha256为 `97c45b6e26ae311adc086f8dd49e9712b8020b9e41afaae168fe483ad84a787b`。原3006 SQL sha256为 `b4cb7f0f4c62ea19b3b9d57b1277b0d1247c5f0c73c1e8880b94e3a30b96d85b`。

完整链assert：Create/List/Get/10key安全preview/v1整份实例仅API覆写；source未保存local零写；原source VLESS tag/port Save不追随v1；明确Update current2、v2空target得新快照；target原控件独立Save、未保存local不进入Compile；原Clients明确关联已有client的两P0原ID/enabled；同DB/key新的正常Controller和browser读回原Saved Draft、原Compile实际UUID/HY2Auth/stat/default/dialer及六outbound配置/Core/raw大数/maps/trace；再Update3/Delete仅定义、实例和后来Binding不变。旧inbound/outbound均实际CRUD/实例和mixed list，旧baseline payload bytes始终相等；未重跑旧accepted网络矩阵。

configured/disabled-empty-Binding/applied-empty真实409、missing目标404零初始化；retry_target实际SQLite原Save UPDATE trigger导致HTTP500/INTERNAL_ERROR/no data/原request_id/保输入。trigger baseline与失败后15表+完整schema逐项相等，移除后用户显式retry成功；测试独立真实root保原SQLite cause `node_template_sql_cause (1811)`/零result。caller-owned Tx测试在相同tx内先写current version7/target19，所有current/target/allBinding/Patch/readback/一次Save读到该版，再caller主动失败，模板与target和前写全部回滚。没有第二tx/DB、retry或partial result。

首实际新链checkpoint已通过mailbox message1056发PM，PM明确仅checkpoint不accept。最终产品/material提交和任务记录交回后Worker报告delivered并立即自然final；PM仍须读取fixed diff/完整runner input-oracle，以自己全部新p2 literal/freshDB-key亲跑原冻结命令后产品accept/合并/Issue及资源闭合。原DB/key、必要证据及本题deps供PM核验保留；所有证明Controller/browser已停止，清理闭合由PM沿原流程处理。保护资源/历史accepted/paused对象未reconcile、重发、调查、唤醒或回收。

产品和 tracked prepare/run 材料提交为 `654e6b215bce680ce62ffaa566925e9cdd8c5a58`（19路径）；本文单独任务交回提交随后跟进，PM按这两个连续提交集成。最终完整能力证明 `.local/node-templates/w1/run-delivery/proof.json` 为38阶段PASS，原SQLite/key仍保留。完整文件bytes/hash清单见 `.local/node-templates/evidence-manifest.json`；范围/只读provider字节核对和证明进程退出见 `.local/node-templates/preflight/final-scope.json`。

原 renderer 对HTTP dependency与SOCKS Sockopt dialer的运行字段投影保持其当前行为；本题证明这两项完整typed值经模板/实例/原Save保值，P0 inbound明确default路由与VLESS dialer实际出现在Compile。六outbound实际settings、身份映射/trace、Core/API与raw大数均断言；没有将配置保值或Compile结果宣称为节点运行。

## PM 独立验收与交付

PM15-1993从冻结 `70ae5a7f8a2d7aecc80209dd87e8dfea62a95656` 完整审固定20路径 diff、真实provider/consumer与tracked prepare.go/run.mjs全部input/expected/oracle；原63文件delivery manifest逐项bytes/hash一致。原连续 product `654e6b215bce680ce62ffaa566925e9cdd8c5a58`/task `143b9456e4be430a506620b7e08063bf7f35ded6` 直接ff到唯一产品branch，产品代码/材料字节未另改；本节及13 current/catalog归PM收口。

本人亲验cwd `/work/xui/.worktrees/pm15-node-templates`，input `.local/node-templates/pm-p2/input.json` 的51个literal全部与w1不同，SHA256 `3bbe877af2b311de483836198fcdf394bb370290132e2f57de79308dd46ac61e`；fresh原 `pm-p2/controller.sqlite3`/capi-owned0600 `pm-p2/controller.key`。实际Client `node-1993-p2-member`、UUID `269ac8f6-8f5c-4c71-b192-3b49b47bf271`、HY2Auth `PM15-p2/+?#@ identity auth`/stat `node-1993-p2-stat-identity`、原两P0保存端口39823/39822和未保存39824；target APIs16202/16203/16204由本人明确输入。完整expected源与保存source核对后独立lossless深副本只改APIAddress，v2只取原Xray实际Save变化，不从结果反建oracle。

实际命令与日志均本人执行exit0，私有Go/npm cache仅本task，不改HOME/CODEX_HOME；完整args/exit见各mode commands及 `pm-p2/run/commands.json`：

```sh
env PATH=/usr/local/go/bin:$PATH GOTMPDIR=$PWD/.local/node-templates/go-tmp GOCACHE=$PWD/.local/node-templates/go-cache GOMODCACHE=$PWD/.local/node-templates/go-mod go test ./internal/controller/templates ./internal/controller/httpapi/templates ./internal/controller/app -count=1
node tools/node-templates-proof/run.mjs --mode deps
node tools/node-templates-proof/run.mjs --mode test
node tools/node-templates-proof/run.mjs --mode build
node tools/node-templates-proof/run.mjs --mode proof --input .local/node-templates/pm-p2/input.json --db .local/node-templates/pm-p2/controller.sqlite3 --key .local/node-templates/pm-p2/controller.key --run-dir .local/node-templates/pm-p2/run --controller web/xpanel-controller --port 16290 --chrome /usr/bin/google-chrome
```

三Go包/REST-page/TypeScript/正常 `web/build-production.sh` 全部exit0，生产binary SHA256 `149bc16f39b652dd04bbcc56a3c917f445751a46c1d00053fd58c43073a85371`。38阶段正常SQLite/Controller/embeddedSPA完成node Create/List/Get/十字段safe preview、v1/v2/v3 current与新空target版本独立、原source未保存local不入snapshot、source Save不追随v1、旧实例不回写；整份四组/内部ID-tag/顺序/default-dependency-dialer/typed-opaque/presence/inactive VLESS仅target API不同。原两arm真实CRUD/实例/mixed及两个legacy baseline payload原字节保持；14旧migrations→仅原3006→reopen零新增，原3006 SQL SHA256 `b4cb7f0f4c62ea19b3b9d57b1277b0d1247c5f0c73c1e8880b94e3a30b96d85b`。

原target Xray VLESS实际控件独立Submit/Save，仅本Draft document/version/time且+1，未保存39824不入Compile；原Clients给已有GlobalClient显式关联两P0 ID/enabled，仅新增对应Binding。同DB/key两个新Controller PID2345439/2346247、两个fresh browser实际控件回读edited tag/39823，原Compile真实消费UUID/HY2Auth/stat、两P0 default/dialer、六outbound配置/Core/raw最大uint64/maps/trace；Update v3/Delete仅定义，旧实例和后来Binding保持。两个Controller均exit0，端口16290及本题进程已结束。

configured、空配置但disabled/空IDs Binding、真实applied与missing target各409/404零写；真实Save SQL ABORT返回500 `INTERNAL_ERROR`/无data/request_id `1884bce82f90407425ade6f5e254b851`，原页面保API输入/错误ID，真实root原SQL cause `node_template_sql_cause`与零直接result记录在 `sql-cause.log`。`33-trigger-baseline.db.json`和`34-sql-failed.db.json`全部15表/schema逐项完全相等，移除trigger后用户显式retry成功，结束无trigger。相关Go还实证同caller tx消费未提交current template/target/全部Binding、一次SaveTx及save后caller失败整体rollback。

全部38阶段本人另读原件逐行核准许变化，不放开整张Draft/Binding表；独立非零A/B、watermark/usage/revision/applied/Task及node_snapshots一行保持，schema仅明确trigger创建/移除。原production polling保持、fixture无效private key在网络前真实 `SSH_AUTH: ssh: no key found`，不关闭poll或排除snapshot表。原件/独立核对在本人 `.local/node-templates/{acceptance.md,pm-p2/run/,pm-p2/pm-verification.json}`。

只证明未配置目标整份保存配置与原Save/身份Compile。完整typed保存不等于所有renderer方向输出；SOCKS dialer/HTTP dependency完整保存保持，原renderer不因此获得新输出；ProfileRefs非空保值及缺真实provider错误由Go证明，不修复。HY2Auth原repository拒首尾空白，w1样例由PM原位纠正且如实记录，产品/provider未trim或修改；文件/地址适用性仍用户沿原控件处理。旧accepted网络矩阵按未变版本复用，无新Core/Push/部署要求；已有目标覆盖/合并、NodeClone、完整内部VLESS/Relay、默认Freedom集合仍未交。

产品与全部适用current/双catalog/API同唯一PR；精确合并、Issue、Worker自然completed/error=null/accepted/精确archive及source→stable bytes/hash/Git/临时资源终态取 [#1993](https://github.com/wcyws/xui/issues/1993)、原消息箱和 `/work/xui/.local/role-resources/pm15-node-templates-1993/{evidence-manifest.json,acceptance.md,terminal.json}`。PM自身clean assigned/唯一branch及原DB-key与证据留Supervisor，不复制完整checkout/Gitadmin/cache。全部尾项闭合才delivered并立即自然final；本节产品亲验不提前声明生命周期已完成。
