# #2237：正常 Xray 下载已保存完整 Draft JSON

状态：**首冻结与原 GetTx 接缝完成，产品未交付，Worker 未创建/指派，产品 PR 未创建。** 本文件为 SUP 审核下一有限段的完整建议，不是自动实施授权。

## 本任工作区间与身份

唯一 integrating PM 为新独立持久、非 fork PM14-2237，直属 SUPERVISOR；[能力 #2237](https://github.com/wcyws/xui/issues/2237)、[领域 #1081](https://github.com/wcyws/xui/issues/1081)、[父目标 #1403](https://github.com/wcyws/xui/issues/1403)。本任不是旧 accepted PM 的继任。唯一 assigned cwd 为 `/home/capi/.codex/worktrees/pm14-draft-json-export-2237/xui`，唯一分支 `codex/pm14-draft-json-export-2237`，冻结基线 `8b9eeb65df5a626f7d281a61e3d593fd7a84f110`。

原 create request/result 取 `/work/xui/.local/supervisor-independent-capability-20261106/sup3925-pm-{request,result}.json`；本人证据取 assigned `.local/draft-json-export/preflight/identity.json`。原启动 input 非空（6246 字符）；thread `01a1b397-98b9-7311-8558-3a482d2ea47a`、实际启动 turn `01a1b397-9926-7871-bf88-6ec186e6251f`，持久 rollout 存在，原 thread/list 核 `forkedFromId=null/parentThreadId=null/ephemeral=false`。capi 自有 uid/HOME/CODEX_HOME/认证，实际 `gpt-6.1-sol/max/never/dangerFullAccess`；没有 helper、复制 root 认证或重复 create。

| 区间字段 | 本任已核原授权 |
|---|---|
| scope | 完整核适用合同/provider-consumer/固定与 fresh Reference，冻结本能力及最小产品证明，执行新 SQLite 上原 GetTx→encoding/json→typed 读回最不确定接缝 |
| end_condition | 交可审冻结、接缝原始输入/输出/命令/exit/只读依据、下一有限段具体建议与续任依据/失效点；SUP 核后明确有限接续或唯一交接 |
| review_triggers | 停令/owner 冲突、#2232/mask 实质重复、关键业务裁决/删除、资源单写不清、unknown/反证、材料返修增长或上下文可靠性下降 |
| 当前可写 | assigned `.local/draft-json-export/` 与本文件、PM14 README 本题段、PM14 REFERENCE_NOTES 本题段；可在唯一分支提交这三个文档 |
| 当前边界 | 不派 W、不写产品/跨域 doc、不建产品 PR/合并、不授 VM、不跨第二能力；冻结不是 delivered/accepted |

已按原消息箱发送首 `status/contract-reading`，含完整区间、身份/配置/cwd/branch/HEAD/thread/turn/下一动作。SUP 的 `sup3925-existing-go-path` 与 `sup3925-event-driven-continuation` 已显式 `ack handled`（3926/3927）：Go 用现有绝对路径、保原失败；完整首冻结后原 `report --kind checkpoint` 重要事件原生唤醒 SUP，不等待普通回执、不新增轮询。统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一 DB `/work/xui/.local/role-mailbox/state.sqlite3`。

## 适用依据与实际链

从 assigned `docs/README.md` 启动，已完整读取 USER_REQUIREMENTS、DELIVERY 本任职责/配置/生命周期/防漂移与恢复自查/PM-W/完成及通信责任、PM_INDEX、PM14 README、本 Issue/指派。PRODUCT 取产品与 Controller 运行、P0/高级配置、中心保存与节点应用、非目标与不可违反边界；ARCHITECTURE 取运行组成/共享内核、单一配置链和 local→typed→renderer 三边界、adapter 装配/依赖方向。CONFIG_FIELDS 与实际 Document 所引用的协议/transport/security/outbound/Sockopt/FinalMask/Core/raw patch 类型一起读。PM00/PM16/PM17 README 只取直接接口与边界，WEB 取本题 Draft/API/生产嵌入入口，catalog 取以下精确 active 行/直接边及 FUNCTION_CONTRACTS 镜像。

没有递归旧 handoff、accepted input/expected/key/oracle/setup/DB。STATUS 只按 route 取 current 与已交保全限制，最新能力授权以 Issue/指派为准。初次核及首冻结前 live #2237/#1081/#1403 均 OPEN；最新 current #1403 与本任绑定/首段相同。来源文件哈希在 `preflight/source-basis.json`，Issue 原响应/current 截取/argv/exit 在 `preflight/issue-*.{raw.json,current.md,command.json}`；不以旧历史覆盖现授权。

| 实际 provider/consumer | 已核行为与本题决定 |
|---|---|
| `drafts/types.go`、`document.go` 和其 typed 配置 | Draft 六字段，Document 为完整可编辑配置源；原 raw JSON carriers 保数值 token，不是 Compiler 的 final JSON |
| `store/drafts/get.go`、`repository.go` | GetTx 只在 caller tx SELECT 六列，原 decoder/schema/time；不读 NodeClients，不开/关/写 DB，不拥有事务。not_found/sql.ErrNoRows 或 repo_get_failed/cause 返回零 Draft |
| `store/drafts/save.go`、`drafts/patch.go` | 原 PATCH 仅替换 supplied typed group、版本 +1、原 Save 仅写 document/version/updated_at 再读回；本题不改此保存链 |
| `drafts/get.go` 的 C10-F01 | GetOrCreate 后独立 ListNodeClients；缺行可建初始行，身份读取失败不回滚初始化。与纯导出不符，拒绝作为 export provider |
| `store/core/transactor.go`、`drafts/preview.go` | 复用已存在 WithTx 和 TxRunner/DraftReader；同 caller DB，一次 callback，成功 commit，错误/取消 rollback 保 cause，无新事务框架或 retry |
| `app/controller.go`、`httpapi/router.go` | BuildController 已持有同 deps.DB 的 transactor/draftRepository；Services 注入、BuildRouter 注册；构造不执行导出 |
| `restApiClient.ts` 与 recovery panels | 复用真实 fetch/error→response.blob→附件 filename、原 Blob/ObjectURL/anchor；不把 JSON 成功响应转成 JS number |
| XrayPage DraftWorkspace/ApiDraftEditor/DraftEditor | 当前保存 Node list→完整 DraftView→texts→原 Save；client/node 变化沿已有递增 key 重建 editor。export 独立于 edit/save/preview/diff |
| `hooks/useApiData.ts` | useNodes 省略 client dep，旧来源 list 可残留；已有 useSystemNodes 将 listNodes 结果标记 source 并在来源变化时立即隔离，直接复用，不改共享 hook 文件或新建框架 |

## 冻结输出与状态合同

输入是当前正常页面明确选择的**已保存 Node 的精确 ID**。导出内容是一次事务中读取的**已持久 typed Draft**，不采用本地 texts、未保存新对象或任何 Compiler 投影，不要求已应用或配置可运行。

| JSON 字段 | 唯一来源/类型 |
|---|---|
| node_id | 原持久 Draft.NodeID string |
| draft_version | 原持久 Draft.Version int64，JSON number，不转浮点或十进制字符串 |
| document | 原完整 typed Document：schema_version、inbounds、outbounds、core、raw_patch；全部 typed 配置和已有 opaque raw carriers |
| created_at / updated_at | 原持久时间经现有 parser，以原 time.Time JSON RFC3339 纳秒语义输出；不是导出时间 |
| last_applied_revision | 原行 string，包括空值；不读取/生成 Revision，不从 Save/Compile 推定应用 |

Document 保全部配置、数组顺序、已有重复条目、raw_patch.present 以及其显式 null/对象/数值、ProtocolConfig 与 mask.Settings raw 数值；不清理未选 typed arms、不补 Profile/Core/API/认证/默认路由、不脱敏改变已保存配置语义。文件只包含这六字段，不附 node_clients、全局身份/Binding/A-B、Task、包 manifest 或恢复计划。已在 Draft 内的敏感配置由用户主动保存附件，按现有 REST 入口，日志不打印 Document/secret。实际 router 无本题新增认证层，不能声称已实现认证/RBAC。

保真基准是**现有 typed 持久状态**。原 json.Unmarshal/Marshal 在 Save 前已有 zero/null inactive arms 输出、omitempty(false/空字符串)省略、map key/空白/转义规范化和 UTC time 转换；未知非 typed 字段不构成可恢复源。Sockopt.TCPFastOpen 是 `any`，原 decoder 的数字为 float64，不能许诺任意 authored JSON 的该字段大整数/词法恢复。本题不改 store/types/schema 来修复既有转换；typed int64/uint64 与 RawMessage 的已保存精度在接缝实核。若需求改为恢复未保存词法或未知字段，属于首冻结失效点，交 SUP 决定。

## 冻结服务、HTTP 与错误

服务为 `backup.NewDraftExportService(tx drafts.TxRunner, reader drafts.DraftReader)`，方法 `ExportNodeDraft(ctx context.Context,nodeID string)([]byte,error)`。复用 BuildController 的原 transactor 与原 draftRepository：一次 WithTx callback→一次原 GetTx→`encoding/json.Marshal(fullDraft)`；仅 WithTx 成功后返回该 JSON 字节。错误返回 nil 字节与原 error/cause；无输出文件目录、Artifact lifecycle、GetOrCreate、Node/身份读取、Save/Compile/Push/Task/缓存/后台/第二 DB。Marshal/事务失败不形成附件。

唯一 HTTP：**GET `/api/v1/nodes/{id}/draft/export`**。path 是唯一输入，前端 encodeURIComponent 精确 Node ID；无 body、无 query，沿已有 recovery 的 empty-body/query rejection，非法输入不读 provider。不增 YAML/format/source/version query 或 POST Task。`recovery.NewDraftExportHandler` 为 C02-F01 下本题薄附属 adapter，通过 `Services.DraftExporter *backup.DraftExportService` 注入；C02-F54 保持 HandleStartDD。

成功为 HTTP 200、完整 JSON 字节本身，无 `{ok,data}` 成功 envelope：`Content-Type: application/json; charset=utf-8`、`Content-Disposition: attachment; filename=xui-node-draft.json`、`Cache-Control: no-store`、正确 Content-Length、既有 helper 的非空 X-Request-Id。固定 filename 不插入不受限 Node ID；实际 Node/version 在内容中。直接写预先完成的 bytes；写失败返回原 writer error，不追加另一响应或自动重试。

| 失败 | HTTP / 原 common Result 错误合同 |
|---|---|
| 非法 path/body/query | 400 INVALID_ARGUMENT，安全 message/request_id |
| 原 GetTx 缺行 | 404 NOT_FOUND，原 not_found/sql.ErrNoRows cause 留在服务/Handle；无初始化或空附件 |
| 查询/Document/schema/time 读取失败 | 500 INTERNAL_ERROR，原 repo_get_failed/cause 留在服务/Handle；common generic message 不暴露配置/SQL 内文 |
| 原事务/编码/其他存储错误 | 500 INTERNAL_ERROR；context/writer cause 保留，不伪造成功 |
| 未装配 provider | 503 UNAVAILABLE；正常装配不以 fake/no-op 代替 |

错误用既有 `common.WriteAPIResultContext`/MapDomainError，no-store、非空 request_id 和原错误 chain；附件头只在成功后设置。前端非 200 仅用原 parseBackendError 解错误 envelope；网络/Abort/无效 MIME 或附件名/空或中断 Blob 按原 ApiError 模式失败，不产生下载或 mock 成功。成功只读 `response.blob()`，返回 `DraftExportAttachment{blob:Blob,filename:string}`；禁止在成功链调用 response.json/text、parse/stringify 或重造 JSON Blob。mock/unavailable 新方法明确 unavailable。

## 正常页面与来源隔离

按钮置于原 Xray Draft workspace 的 Save 附近，标签 `Download saved Draft JSON`，简短说明下载中心已保存源、未保存编辑不包含。入口仍为 `/xray` 的 Saved Node 选择与 `/nodes/:nodeId/xray`，由**当前 ApiClient 所供保存 Node list**选定，不复用 legacy snapshot/local demo 草稿作为保存来源。

DraftWorkspace 直接复用现有 `useSystemNodes` source-tagged listNodes；API 改变后的第一个 render 即不接受旧 list，待当前来源 list 成功后才挂载 editor。ApiDraftEditor 原 client/node 单调 key 与本题页面专属 DraftExport 组件 mounted/current source/node/request token/AbortController 一起隔离旧请求，不新通用框架。

| 状态/变化 | 用户结果 |
|---|---|
| 无 Node、未选、当前 list loading/error/不含目标、Draft loading/error | 不提供可成功执行的下载按钮，不以本地新草稿当已保存源 |
| 成功加载已持久 Draft，尚未 Save 新编辑 | 可下载本次事务的保存行；原 GET 若已初始化 version1 未配置行，文件如实为该已存空态，export 本身从不建行 |
| 已有未保存文本/新增对象/无效 JSON | 下载仍可用；文件排除全部未保存编辑，四组 texts 与表单 edits、preview/diff、saved 状态不被下载覆盖或清空 |
| 原 Save 等 editor 操作已 pending | 沿现有可用性禁用 export；export 自身 pending 只禁重复点击，不占原编辑/Node 选择锁，允许继续本地编辑与换 Node |
| download 期间后来显式 Save | 文件是 GetTx 所在事务的真实保存版本，不许诺与较早 UI view 跨请求原子绑定；完整 Document/version/times 同一次快照 |
| Node/API 切换、A→B→A、组件卸载、旧请求忽略 Abort 迟返 | 旧结果不得触发附件 click，不向新来源显示旧错误；回到同 ID 也不接受旧 generation。来源改变按原 editor 行为重载，下载不另改该行为 |
| 当次读/下载错误 | 保留编辑内容，显示该来源的原安全 code/request_id；不补 Save/Reload/重试/空文件 |

组件复用现有 recovery 的 ObjectURL→a.download→append/click/remove/revoke 原 Blob 保存片段，丢弃恢复/Task/upload/确认等支线。不调用 DraftEditor.begin/acceptView/editGroup 或人为保存响应 JSON；不加导出 preview/dialog/脱敏确认/第二编辑状态。

## Reference 的实际采用

完整固定/fresh 三单元、上游原字节与GPL来源见 [REFERENCE_NOTES](../REFERENCE_NOTES.md#2237-已保存-draft-json)。固定 `2730e4d071ae7d05225d44930463fccfa89b630e`，本任 live fresh `e535df03745c5ad003ae48e812024eb5fdc2124d`；共享 checkout 不动。只借附件/ObjectURL机制，复用现成 XUI 下载片段与 store provider；3x-ui 本地未保存列表 stringify 语义不适用，fresh FileManager 的 MIME 改动不改变本题显式 JSON 合同。新代码保留实际复用片段既有固定 SHA/单元/GPL来源。

## 首接缝原始材料与结论

全部在本人新建 assigned `.local/draft-json-export/`，未接触 accepted DB/key/input/expected。`seam/fixture.json` 是 public synthetic 三份 typed Draft：丰富配置、raw_patch absent、raw_patch 显式 null；协议/五种 transport/三种 security/七种 outbound、完整 Core 与 Sockopt/FinalMask/XHTTP download、ordered/duplicate lists、raw protocol/mask/patch、大整数和 Unicode。另有明确 missing ID、unsupported stored schema 的独立错误行。输入不是运行 Core 的有效性宣称。

命令从唯一 assigned cwd 执行：

```bash
/usr/local/go/bin/gofmt -w .local/draft-json-export/seam/main.go
python3 .local/draft-json-export/seam/run.py --go /usr/local/go/bin/go --run-name seam-run-02
```

runner 的精确 argv/环境为 `seam-run-02/command.json`：现有 `/usr/local/go/bin/go` **go1.25.0 linux/amd64**、`go run ./.local/draft-json-export/seam --fixture <本人fixture> --out <本人新evidence>`，GOMAXPROCS=2，GOCACHE 仅本题路径；未安装工具、未改 HOME/CODEX_HOME 或 fixture/product。fixture SHA256 `9143bf59a7d37c0fb43d83b598b432973ceacbd2eef09f7a6820c24f5fd9f345`，实际 seam main.go SHA256 `fa25a1af7482363efdde18666bb27b0582e138bf09d9bf703b91a9e1e3fa5864`。

setup 使用实际 app.OpenControllerDB/全部原 migrations、新库上的原 Repository.GetOrCreate/Save，并仅 setup 声明 synthetic last_applied_revision/错误行；setup DB 关闭后同一个文件以 `mode=ro` 重开、query_only=1。原 WithTx 一次内三次成功 GetTx、逐份 json.Marshal/完整 typed 读回比较，以及 missing/坏 Document 原错误；提交后原 closed tx 查询错误保 ErrTxDone。预期错误仅被 public harness 记录以继续取证，不是产品错误吞掉逻辑。

| 实核项目 | 原结果 |
|---|---|
| 运行 exit | 0，stdout 为 PASS；stderr 保原 setup/事务日志 |
| 丰富/absent/null 附件 | 35384 / 345 / 343 bytes，均精确六字段；完整 raw 输出在 `evidence/seam-{rich,absent,null}-2237.export.json` |
| 大整数 | version 9007199254740993；typed int64 9223372036854775807、uint64 18446744073709551615；raw 9007199254740993123、-9223372036854775808，逐 path token 记录完整 |
| raw patch | present=false/value=null 与 present=true/value=null 区分；对象中 decimal `2.370`、exponent `1e+7` 原 token 保留 |
| 顺序/完整性 | 五 inbound 与七 outbound 原顺序；nested lists 不重排；GetTx Draft→JSON→typed 逐字段相等，Document json bytes 与真实 Save 持久字节相等 |
| 原错误 | missing=not_found/sql.ErrNoRows；unsupported schema=repo_get_failed/document/cause；closed tx=repo_get_failed/query/sql.ErrTxDone；均零 Draft，没有错误 ID 附件 |
| 只读 | schema/全部 28 表逐列、行、BLOB type/bytes 前后相同；total_changes 0→0；missing 未建；Document/version/times/applied 全保持 |
| 同 DB SHA256 | 前后均 `802f4b8f46fe913f565b2d99aa3fcfbd7730ace115e17cfb6cc0df5bbc4da0b7` |

原证据包含 `seam-run-02/{command.json,stdout.txt,stderr.txt,exit.json}`、`evidence/{input.json,migrations.json,controller.sqlite3,database-before.json,database-after.json,report.json,typed-normalization.json}`、逐 node 的 typed-before-save/save-result/stored-document/export 原件。`typed-normalization.json` 定向比较原输入→typed Save 前：丰富输入 265 个既有 zero/null 输出、6 个 false/空串 omitempty 省略；两空态各补3个 Core 零值。没有观察到该输入的数值或列表长度损失，随后 Save/GetTx/JSON 未再重构差异。不能把这些结果写成 arbitrary local JSON 词法恢复。

初始 shell PATH 缺 Go/gofmt，工具启动 exit1，**SQLite 接缝未开始**。原命令、完整 command event/stderr/exit 在 `seam-run-01/`，未覆盖或删除。按 SUP 已核现有绝对路径纠正环境后才执行上述首次真实接缝；不以启动失败重造输入或凑成功。参考比较、catalog 初次解析错误及纠正结果均保原材料；最终字段判断用已正确解析的镜像结果。

本接缝只核 provider/typed 编码/原错误/只读可行性，不替代正常 SPA、源隔离或 PM 产品验收。

## 后段真实调用与文档变更冻结

永久 ID/owner/kind/points 保持。C27-F05 属 PM14；C01-F21/C10-F01 属 PM17；C29-F04 属 PM16；C00-F04/C02-F01/C02-F03/C01-F02 属 PM00。业务链为：

```text
当前来源保存 Node list → Xray C29-F04 → ApiClient.exportNodeDraft
→ GET /api/v1/nodes/{id}/draft/export → C02-F01 附属 handler → C27-F05
→ C01-F02.WithTx〔同 deps.DB〕→ C01-F21.GetTx〔原 caller tx〕
→ encoding/json 完整 Draft → HTTP 附件 bytes → 原响应 Blob → 人工 JSON 文件
C00-F04 只构造/注入原 DB、transactor、repository、exporter；启动不执行导出。
```

| 精确对象 | 仅本题必要变化 |
|---|---|
| C27-F05 | name=上述 ExportNodeDraft 签名；input=ctx/exact Node/same DB tx-reader；output=六字段 JSON bytes/error；calls=C01-F02;C01-F21；caller=C02-F01；debug=复用原 transaction/DRAFT_REPO_GET 及安全原错误；test/paths/task/responsibility/state 写本文件对应完整只读、Blob、来源及最小证明，JSON 已交后仍明确 YAML 未交 |
| C01-F21 / C10-F01 | 前者 caller 增 C27-F05、指明 supplied-tx GetTx 纯读；后者仅移除 C27-F05 caller 与相应错误规划语义，不改既有 GetOrCreateDraft 业务 |
| C01-F02 | **原精确字段 grant 未列此行。后段需 SUP 最小追加 `called_by_or_actor` 及对应 `state_contract`/FUNCTION_CONTRACTS 镜像**：加 C27-F05 caller；将原“新GET不调用此mutationrunner”限定为前述 B 状态 GET，并明确本题同库短只读 tx。不改 WithTx 算法、其他 B 合同或 owner |
| direct edges | 移除 C27-F05→C10-F01；增 C27-F05→C01-F21、C27-F05→C01-F02、C29-F04→C02-F01、C02-F01→C27-F05；同步双方 caller/calls 和 MD 镜像。原 C02-F01→C02-F03 复用错误支线，不重复建边 |
| C00-F04 / C02-F01 / C02-F03 / C29-F04 | 仅本能力注入/HTTP成功附件与错误common/正常已保存Node与Blob消费、相关路径与最小证明；构造不是业务执行边，不编造 C00-F04→C27-F05 startup call |
| catalog/API/current | API_COMMANDS 添上述 GET/六字段/附件/errors；ownership/CONTRACTS/edges 同一真实对象同步；STATUS 与 ARCH 仅本题已验事实/纯读分支和剩余边界，不在首冻结写“已交” |
| owner README | PM14 本题任务/Reference；PM00 仅同库 composition/附属HTTP/事务；PM17 仅 GetTx 纯读 caller 与 GetOrCreate 区分；PM16 仅正常 Xray/原 Blob/来源隔离。不改其他题、计数或旧 accepted 证据 |

这是唯一必要字段授权补充；当前仅在本任务提出，未写 C01-F02 或任何跨域 doc。C02-F54 保持 DD HandleStartDD、不充当 export handler；C27-F06 import 未实现或验证。

## 后段允许源路径

以下为 SUP 核首冻结后才生效的原能力范围，当前未修改：

| 层 | 精确产品允许路径 |
|---|---|
| service | `internal/controller/backup/draft_export.go`、`draft_export_test.go` |
| thin HTTP | `internal/controller/httpapi/recovery/draft.go`、`draft_test.go` |
| composition | `internal/controller/app/controller.go`、`draft_export_integration_test.go` |
| registration | `internal/controller/httpapi/router.go`、`router_test.go`，增加本题一路并同步既有 route count 定向断言 |
| ApiClient | `web/src/api/ApiClient.ts`、`types.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`、`draft-export.test.ts` |
| normal UI | `web/src/pages/XrayPage.tsx`、必要 `web/src/features/xray/DraftExport*` 页面专属组件 |
| UI tests | `web/tests/XrayPage.component.test.mjs`、本题 `web/tests/DraftExport.component.test.mjs` |

运行材料只在 assigned `.local/draft-json-export/`。后段文档仅 PM14 三文件、PM00/16/17 README 本题段、core STATUS/ARCH、catalog API_COMMANDS/active_function_ownership/FUNCTION_CONTRACTS/active_call_edges 的上述精确字段，加 SUP 明确批准的 C01-F02 最小补充。不改 provider/types/shared hooks/schema/go.mod/依赖/后台/通用框架、#2232/mask 或第二能力；业务删除先说明作用/原因/影响并取得用户确认。

## 一名 Worker 随交的最小正常证明

SUP 授下一有限段后，由本 PM 一次创建一名正式非 fork持久 Worker，确切 cwd/detached HEAD/权限/原非空 input/单写由原 create/result fresh 核定；本题仍唯一 PM branch/产品 PR，不建辅助分支、helper或验证专项。Worker 一项完整任务承担 service/HTTP/真实装配/API/正常页面/必要测试/源码复用及可复用正常材料，不能仅交内部 provider/helper。未分配任何 Worker ID/cwd，当前不 create。

材料须可由 literal input 与新 out 目录运行，保原 input/source/commands/stdout/stderr/exit/HTTP body/实际附件/SQL行/DOM/Controller PID/browser profile。复用原 npm production build→SPA stage→实际 `cmd/xpanel-controller` 嵌入二进制；正常同源 REST、原 BuildController/services/router/GetTx/PATCH；不以 Vite/helper/API stub 或 direct curl 成功替代产品入口，不覆写旧产物。

证明使用本人/Worker 各自新本地完整-schema DB/key 与明确已存 Node。**正常保存 Node 的 schema 有 SSH credential FK，不能用“缺凭据 Node”假设凑 fixture。** 下一段材料只在本地 setup 预置该 FK 所需 synthetic encrypted unusable private-key credential/Node（不是 root/真实 Node 认证，不调用身份/Binding/A-B 编辑业务），其余身份/Binding/A-B 表为空且主链不写。原 manager ResolveAuth/SSH config parse 在 dial 前，正常命令既有 polling 可如实失败/unavailable；用本地非 SSH TCP 接受计数核全过程零连接，不能按短时间绕过立即 polling，也不改 product poller/启动 provider。该本地 fixture 准备及零 SSH 的实际执行证据须纳入 SUP 下一段授权与 Worker材料；若原 provider/环境反证该准备，不修改产品来迎合 fixture，交回具体反证。

1. 正常 `/xray` 选择真实已存 Node进入原 editor，四组输入完整 literal typed配置，原 Save→真实 PATCH/版本与时间/完整行读取；不 Compile/Push，不新身份/Binding/A-B。
2. 保存后继续写明显不同的未保存编辑（包括无效 JSON 的可用性由定向 component check覆盖），点击真实 Download saved Draft JSON。保该 GET 原完整 response bytes 与浏览器实际下载文件，SHA256逐字节相同；后续 typed/lossless 断言只用于验证，不能进入产品保存 Blob 链。
3. 对照原保存输入的 typed 合同及完整 SQL Draft 六字段，核文件排除未保存 marker、所有配置/大整数/raw patch/顺序；下载前后四组 texts/独立编辑状态一致，Draft document/version/times/applied 不变。错误不能生成附件。
4. 停本人 Controller/browser，保同 DB/key，另新 Controller PID/浏览器 profile，正常页面再选相同保存 Node、再下载同一完整 JSON；无另一次 Save 来制造结果。记录旧/新 PID、同库路径/hash/行和两个实际文件；原正常 polling 造成的其它 observation 与本题写入分开如实披露。
5. 保本次原件，停止仅本人进程/端口；不清旧树/refs/DB/key/输入/失败/成功/队列，不 gc/prune。没有 YAML/import/恢复/Node应用/网络连通结论。

最小定向 checks：Go 新 service 的真实 SQLite/fullDraft/原 missing 与读失败/只读，thin handler 的 bytes/headers/错误/writer cause，app/router 的实际 same-DB 注入与正常 route；REST 成功直接返回同 Blob、错误 envelope 与 unavailable；页面当前保存来源可用性、保编辑、Node/API/ABA/unmount 迟返不 click 与 list 失败；实际 production build。仅对新链检查，不重跑旧 accepted 核心/网络/安全矩阵，不把 component/API checks 当正常产品证明。

PM 在 Worker交回后亲自复用可运行材料，以**独立、不同、事先封存输入**与自己新 DB/key/profile 运行同一 Save→正常实际附件→保未保存编辑→同库新 PID/profile 再下载关键路径，同时核 spec/源码复用/真实call/完整 Document/错误与文档。未来 PM 验收 private input/expected/key/oracle 不给 Worker或SUP；public首接缝不是这些私料。PM 收到 Worker delivered 不等于 accepted；只有独立验收、同唯一产品 PR 的必要文档与真实集成/merge/Worker acceptance及资源/Role尾项完成才交本能力 delivered 给 SUP。

## 本次反思与下一有限段建议

本次触发：恢复上下文、已知 PATH/解析工具错误修正、完成首接缝并准备到首冻结边界。核原区间/owner/限制未变；普通两条 SUP 调度指令已回执，均明确不扩段；业务输入和 product 文件未改。单条已阻断工具错误不等于语义漂移，原输入/失败/成功均留原址。当前继续只把已运行接缝与已读链落成完整可审冻结/首 checkpoint，未自动承担产品责任。

建议 SUP 授**下一有限区间仅 #2237**：明确上述产品/跨域doc精确 grant、C01-F02最小 caller/状态镜像补充、本地最小 fixture准备；一名正式 Worker完整实施并随交正常可复用材料，本 PM 独立不同输入亲验、spec/复用/调用/文档同一产品 PR review/集成/merge及准确收口，交本能力给SUP；到 #2237交清或下述提前失效点，再由SUP在其原区间作有限接续/唯一交接，不跨第二能力。SUP也可安排唯一同任务继任；此建议本身不授权执行。

续任具体收益：GetTx纯读与原 GetOrCreate初始化的区分、全 typed 保存规范化与 raw token边界、同库 WithTx真实边、源 list 到 editor key到 Blob click 的耦合已由本任逐段实读/接缝取得；下一段 Worker合同/PM证明必须共同使用这些细节，立即换任会重建同一链和 fixture规范化判断。上下文可靠证据为原 create/input/持久非fork配置、当前单 branch/基线、最新Issue/两指令、保留的全部原接缝与source pin，以及清楚的已验provider/未验SPA与未授权产品边界；不是以目标未完或未出错为理由。

本建议只续到本能力交清。提前失效点：新停令/owner冲突或mask实质重复；必须删除业务/改变保存来源或 typed语义；需要额外 provider/schema/身份业务写/VM/SSH/路径或未知生命周期；当前真实只读/精度/正常原Blob证明反证；fixture/验证/返修明显增长；源码/授权变化不能定向恢复或上下文不能可靠承担剩余review。发生时保原件，沿直属链 blocked/decision/具体同任务交接，不换名/加helper/造新证明来绕过。

首冻结完整落盘/文档提交后只发送原 `report --kind checkpoint --phase scope-frozen`，引用本文件、Reference和raw seam/exit/只读证据及确切文档commit；由重要事件唤醒SUP核完整建议、明确下一有限段或唯一交接。当前首段结束动作不采用 delivered、不等待普通回执、不提前派 W 或写产品。
