# 真实 Client 身份与节点入站 Binding 网页工作区

[PM04 current](../README.md) · [Issue #1801](https://github.com/wcyws/xui/issues/1801) · [Tracking #830](https://github.com/wcyws/xui/issues/830) · [主线 #1403](https://github.com/wcyws/xui/issues/1403)

## 本次执行合同 v1（2026-10-03）

可验收结果：`/clients`真实创建六字段全局身份或按精确ID读取；选择持久Node与保存Draft中的入站，明确启用/禁用并完整保存Binding/重读；同一身份双Node独立关联，再进入原Xray工作区显式编译真实JSON。结果结束于中心持久化、重开保持和Compiler消费。不是薄service交付，也不是整个C29-F08、Bootstrap或节点应用完成。

integrating PM：PM04-1801 / thread `01a0fecf-4b53-7381-8155-8e2c45faaff4`；直接上级唯一SUPERVISOR / thread `01a0fea2-95c2-7e90-a09c-4aeedff941b1`。正式授权为Issue正文及`/work/xui/.local/supervisor-runtime-next-20261003/pm-issue.md`，本轮已逐字核一致。Reviewer569已accepted/final/archive，只取固定来源，不恢复或联系。

涉及C09-F04/C02-F30/C29-F08本次子集及必要C00-F04/C02-F01装配；永久owner保持PM04 Client/Binding、PM16 Web、PM00装配、PM17 Draft冻结、PM05/06 IR/Compiler、PM10 Traffic。

唯一产品branch：`codex/pm04-client-binding-workspace-1801`，基线`4920d24f9c9ccc98a1905cce7cdc4211eeb0b4e1`，assigned PM cwd=`/work/xui/.worktrees/pm04-client-binding-workspace-1801`。唯一Worker由PM04分配项目内detached工作树，冻结本合同提交后启动，不创建第二实现branch/Issue/PR。Worker返回连续小步提交；PM04集成到唯一branch/PR并独立验收、合并、收口。

Worker标识`WORKER-PM04-1801`，直接上级`PM04-1801`；assigned cwd=`/work/xui/.worktrees/worker-pm04-client-binding-workspace-1801`，detached于本合同冻结提交。初始及最近生效配置`gpt-6.1-sol/xhigh`、never/full：本结果包含strict transport、同库装配与异步页面状态，选择高于默认high一档；无需ultra或辅助agent。真实thread/turn、启动HEAD/取版回执与配置证据由PM在本任务追加一次。

唯一启动链`docs/README.md`→USER_REQUIREMENTS/DELIVERY→本任务。Role规则只认DELIVERY；通信、报告、等待、验收及归档只用`tools/role-mailbox/role-mailbox`及`docs/core/CODEX_ROLE_WORKFLOW.md`相应章节，共享状态`/work/xui/.local/role-mailbox/state.sqlite3`。核本人配置/cwd/HEAD后用本人消息箱status回执；Worker不读、不管理、不等待Zcode。

必取PRODUCT“产品定义/P0、身份、中心保存与节点应用、两层流量”；ARCHITECTURE“总体框架、配置单一路径、依赖方向”。完整适用Function见catalog CSV/MD/API；同文正文核一次，差异不能猜测。直接provider完整合同见PM04 `c01-f11-client-create.md`、`C01-F12.md`、`c01-f16-client-binding-upsert.md`、`c01-f18-list-bindings-by-node.md`、`c01-f12-f18-tx-read.md`、`C02-F26.md`、`C02-F27.md`与PM17 `c10-f06-frozen-compilation.md`。不加载其他历史Role。

**最短 root chain 与真实依赖闭合**

```text
用户 /clients（C29-F08 本次子集）
  ├─ 创建 → C02-F26 → C09-F01 → C01-F11 → 同库 GlobalClient
  ├─ 按ID读取 → C02-F27 → C09-F11 → C01-F12
  ├─ Node选择 → C02-F08（真实七字段列表）
  ├─ 入站/当前绑定重读 → C02-F17 → C10-F01
  │                            └─ C09-F08 → C01-F18 + C01-F12
  └─ 显式保存完整Binding → C02-F30[新增] → C09-F04[新增] → C01-F16[已交]
         ↓ 重读同一Node DraftView；选择另一个Node可独立复用同一Client
已有 /nodes/:nodeId/xray（C29-F04）显式编译
  → C02-F20 → C10-F06短事务读取Draft/GetTx、Binding/ListTx、GlobalClient/GetTx
  → C11-F04 → C17-F01 → 真实最终JSON + client/stat/inbound maps
```

PM00 `BuildController`已用同一DB/transactor构造 Client repository和Draft读/预览，BuildRouter已有Create/Get/Draft/compile；本次只新增 ClientAssigner注入与一条route。所有未具备的 service/transport/UI均在本包内；包外实际 provider 都在 main，不等待旧 PR、Zcode或其他 Role。

`NodeClientView`只有 ClientID、完整Binding、独立XrayUserStatIdentity，缺 display/协议凭据；页面必须用已有按ID GET取得完整身份，不能从 view补造 UUID/HY2 auth。Draft GET可能初始化未配置version1，且Draft与身份视图两次读取非原子；编译的短事务才是真实冻结。GET不成为编译快照。

**关键合同：已有不改，新增明确冻结**

1. **已有 Client HTTP保持原合同。** POST body精确六字段 `id/name/email/vless_uuid/hy2_auth/xray_user_stat_identity`；全部由用户明确填写，provider要求非空，原字符串保留。ID、display Email、VLESS UUID、HY2 auth与stat identity互不替代；不自动生成、trim或从 Email推导身份，不发明字段别名。成功200 common envelope保留上述六字段及数据库 `created_at/updated_at`；重复ID/统计身份沿真实409 CONFLICT。按ID GET不带body，缺Client404。已有Create未知字段/decoder规则保持，不因本包全局改成strict。
2. **冻结 C09-F04：** `AssignClientToNode(ctx context.Context, input clients.NodeClientBinding) (clients.NodeClientBinding,error)`，只消费 caller-owned repository的`UpsertBinding(ctx,input)`，不再依赖C10-F02。写入者是F16：原子核Node/Client存在，按`(node_id,client_id)`唯一upsert；完整替换InboundIDs和Enabled，保CreatedAt，更新数据库UpdatedAt，并返回同事务readback。列表顺序/重复由现provider原样保留；无历史合并、CAS、部分patch或跨节点联动。服务不得编造创建/更新时间或返回输入冒充持久结果。
3. **冻结 F30 wire：** `POST /api/v1/clients/{id}/assign`。path `{id}`唯一决定ClientID；JSON对象只含三个必填字段：`node_id:string`、`inbound_ids:string[]`、`enabled:boolean`。完整数组可显式`[]`，`false`是真实禁用；三字段省略/null拒绝，字符串/IDs沿F16要求，不静默trim。拒绝其他字段，包括任何quota/expiry/reset/traffic policy字段，即使值为null；body无client_id、timestamps或凭据carrier。该strict仅限新F30。错误格式JSON/类型沿API_BAD_JSON400；完整性/额外字段用现CodeInvalid→INVALID_ARGUMENT400；真实Node/Client缺失404，provider unavailable503，其他持久故障500，cause/common request_id保持。成功200的data精确为`node_id/client_id/inbound_ids/enabled/created_at/updated_at`六个snake_case字段，来自F16真实返回值。
4. **不隐式决定启用业务。** 新绑定表单要求用户明确选启用或禁用；编辑已有绑定从真实readback载入Enabled。保存采用完整upsert，不以缺省true/false猜策略，也不把重复assign当自动重新启用。C09-F05未来partial更新目标仍保留，本包不宣称其实现。
5. **保存与编译各守既有职责。** 页面选择的InboundID来自所选Node已保存Document；空Draft显示没有可选入站。F16不校验Draft入站存在，服务也不新增跨库检查/事务；正常UI只提交所见ID，竞态/旧引用沿现Compiler暴露真实错误。enabled绑定指向不存在Inbound时，现preview返回`drafts.preview_invalid`；disabled绑定保持在读取视图且不进入编译成员。保存允许中心状态与配置暂未匹配，不能把保存成功叫校验通过。
6. **网页完整操作闭环。** 创建成功显示真实ID；按精确ID手动读取/重开恢复；选择Node后GET当前Draft入站及该Client的Binding，显式提交完整值，成功显示持久readback并可手动重读；失败保留编辑输入并显示backend code/request_id，失败后不展示假保存成功。按Node/Client切换时清除旧选择/结果，避免向另一Node提交前一Node数据；迟到响应不得覆盖当前目标。链接到已有`/nodes/:nodeId/xray`由用户显式重新编译，旧页面的编译缓存不被当成新绑定预览。
7. **状态边界。** 本次保存后显示中心已保存、本次变更尚未Push；重开时只能报告中心状态及运行应用未核对，不能持久假pending/成功cache，也不能用旧last_applied_revision推断本次Binding已生效。本页不自动Push/重试/轮询，不把queued Task或HTTP200计作Node生效。已交部署页仍独立显式消费保存值。
8. **范围到此结束。** 不加全局Client列表/filter/pagination、身份更新/删除、Binding partial PATCH/删除、B/A policy编辑/reset/资格同步、Profile CRUD/自动凭据、Diff/Revision/Rollback、Bootstrap、新Node CLI或运行确认。按ID入口是复用已交精确read contract的完整本次能力；未来全局列表与C29-F08流量全目标明确仍未交。全局身份创建不隐式建立B policy，compiler不查/计算第二账本。

上述F04签名/F30 carrier在本任务v1冻结，创建Worker前已同步catalog/API；不是基线源码已有能力。PRODUCT“Binding独立状态”和ARCHITECTURE“绑定不写回Document”已确定职责；Enabled本来就是NodeClientBinding的一部分。显式完整输入避免替用户决定默认启用，属于普通载体/装配收敛。SUPERVISOR已授权PM04一次内聚交付；合同变更沿原Worker→PM04→SUPERVISOR链处理。


## 路径与文档责任

下面29路径是PM04本包精确授权。Worker只写其中20个产品/测试文件及本任务文件；四catalog文件和四领域current由PM04单写，Worker报告精确实现/验证及文档缺口，不改这些索引。路径表外tracked产品/文档禁止；`.local/`只作本树运行/证据且不提交。

**逐文件必要允许路径（已实核存在；“新”仅核父目录与当前不存在）**

| 路径 | 必要修改与永久 owner |
|---|---|
| `internal/controller/clients/assign_client.go`（新） | F04窄service与provider seam；PM04 |
| `internal/controller/httpapi/clients/assign.go`（新） | F30独立handler/精确request、response和领域接口；PM04 |
| `internal/controller/httpapi/clients/assign_test.go`（新） | public HTTP contract的成功、false/[]、真实失败边界；PM04 |
| `internal/controller/httpapi/router.go` | Services.ClientAssigner、一条POST route及实际route_count；PM00 |
| `internal/controller/httpapi/router_test.go` | 新真实route与原21routes受影响检查；PM00 |
| `internal/controller/app/controller.go` | 用现clientRepository构造assigner service，同库注入；PM00 |
| `internal/controller/app/controller_test.go` | 现装配完整性检查包含新seam；PM00 |
| `internal/controller/app/client_binding_integration_test.go`（新） | production BuildController/Router→真实migration/SQLite→既有Compiler的公开行为证明；PM00 |
| `web/src/pages/ClientsPage.tsx`（新） | 本次创建/ID读取/Node入站选择/完整绑定保存重读与状态；PM16 |
| `web/src/App.tsx` | 用真实ClientsPage接现`/clients`路由；PM16 |
| `web/src/pages/index.ts` | 导出新页面；PM16 |
| `web/src/api/ApiClient.ts` | createClient/getClient/assignClient精确方法；PM16 |
| `web/src/api/types.ts` | 六入八出GlobalClient DTO与F30六字段Binding DTO；沿既有DraftView casing；PM16 |
| `web/src/api/restApiClient.ts` | 三个同源真实endpoint/common errors；PM16 |
| `web/src/api/unavailableApiClient.ts` | 新方法的诚实unavailable实现；PM16 |
| `web/src/api/mockApiClient.ts` | 显式mock类型适配，复用unavailable新方法，不造持久成功；PM16 |
| `web/src/api/index.ts` | 新DTO导出；PM16 |
| `web/src/styles.css` | 新表单的必要现有风格样式；PM16 |
| `web/tests/restApiClient.contract.test.mjs` | 精确method/path/body/envelope/error消费；PM16 |
| `web/tests/ClientsPage.component.test.mjs`（新） | public用户交互与目标切换/失败保输入；PM16 |
| `docs/pm/PM04/workers/client-binding-workspace.md`（新） | 唯一本包合同/paths/Reference/生产证明及生命周期证据入口；PM04 |
| `docs/pm/PM04/README.md` | 当前identity/binding生产入口与未交目标，修与本结果直接有关的失效交接；PM04 |
| `docs/pm/PM16/README.md` | `/clients`本次子集、正常配置/Push路由及全局B目标仍未交；PM16，经PM04单写 |
| `docs/pm/PM16/WEB.md` | 三method边界、新页面行为/实际生产证明；PM16，经PM04单写 |
| `docs/pm/PM00/README.md` | 一条新route与同库装配的短current交接；PM00，经PM04单写 |
| `docs/catalog/active_function_ownership.csv` | 下面限定Function/字段，永久ownership不改；PM04获授单写 |
| `docs/catalog/FUNCTION_CONTRACTS.md` | 同一批Function的MD镜像；同上 |
| `docs/catalog/active_call_edges.csv` | 下面五条新边/四条错边及双方字段一致；同上 |
| `docs/catalog/API_COMMANDS.md` | Create/Get消费说明和F30完整HTTP镜像；同上 |


**forbidden / conflict keys**

- forbidden：上述表外的产品源码/文档；现Client `types.go/create_client.go/get_client.go`与现HTTP`handler.go`；`internal/controller/store/**`、`migrations/**`、`internal/contracts/**`、`go.mod/go.sum`；PM17 Draft/PM05 IR/PM06 Compiler产品文件；Node/Agent/Quota/SSH/Bootstrap、PM07 Push/Task、PM09 unknown确认；`web/src/pages/XrayPage.tsx`、DeploymentsPage/TasksPage、旧rich Task/mock业务、package依赖/生成产物提交、Reference共享checkout/manifest、Zcode栈/ref/worktree。无业务/兼容代码删除；旧业务保全。
- conflict keys：`ClientAssignment.complete_binding`、`HTTP.POST.clients.id.assign`、`Binding.enabled.explicit`、`Binding.no_Draft_write`、`httpapi.Services.ClientAssigner`、`app.same_db_client_repo`、`web.ApiClient.Client`、`web.restApiClient`、`web./clients`、上述catalog行字段/九条边与API镜像。PM04单写共享文件；若有新的同范围正式任务，先给SUPERVISOR裁剪，不能重复实现/等待另Role。
- 本包不修改STATUS；由Supervisor按最终事实更新全局状态。不把README/catalog提交或PR Ready当能力交付。


**最小证明：由PM在固定实现head亲验**

1. 首个有价值的RED是正常生产router请求F30无法持久写入（当前不存在route）；GREEN用真实BuildController/BuildRouter、生产migrations、同一SQLite，将网页/API创建的同一Client完整绑定到两个Node。经正常GET重读/reopen证明六/八字段、独立Enabled/入站集合，更新一Node不改另一Node、身份/stat identity不变；持久时间与CreatedAt保持源于provider。避免用private helper/call-count代替业务证据。
2. 公共HTTP最小负例：缺Node/Client无新Binding；false与[]真实保存；缺失/null/Traffic字段（含null）拒绝；持久错误不产生假200保存结果。现Create冲突与Get404显示真实common code/request_id；既有Create宽decoder合同保持。无需造无限输入矩阵。
3. 同库已有真实typed Draft输入必须公开列出。通过F30新写Binding，再调用既有compile：节点1/2最终JSON按各自成员包含同一Client真实UUID/HY2 auth、独立stat identity与真实maps；disabled/空关联时不投影；enabled未知Inbound沿真实preview错误。断言Draft Document/version/last_applied_revision、Traffic policy/ledger、Task/revision无新旁路写入。只用DBfixture准备Node与显式Draft/Core/API，不直接预种Client/Binding来替代本次入口。
4. Web用当前既定方法运行受影响REST/ClientsPage public交互检查，`npm --prefix web run typecheck`和build；Go定向测试新HTTP/装配集成与受影响router/app行为。其余检查按实际失败/变更扩展，无固定覆盖率/测试数量gate。两种明确的identity protocol投影可复用真实compiler输入，不要求重验全Core恢复矩阵。
5. PM独立使用现`web/build-production.sh`产出的嵌入SPA与正常Controller，在assigned隔离运行目录启动真实进程/DB，浏览器 `/clients`创建→ID读取→选择两个Node→显式保存/false/[]→重读→新进程同DB重开→进入原Xray页重新compile看最终JSON。保留真实失败/恢复和HTTP/SQLite证据。若演示既有Push，必须披露另备显式A/B/Node service前提，不计作本包新policy或Bootstrap证明；本包最低无需再次执行1790整个远端矩阵。
6. 全结果通过后PM04继续领域/catalog/API双向同步、merge、关闭唯一目标任务、Worker自然结束/accept归档与干净资源回收，向SUPERVISOR返回能力delivered。期间分段小步提交可以，用status报告中间阶段，不能在薄adapter或PR Ready时结束PM。



## 实读Reference与选择

PM04本轮已实读固定官方源码：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的ClientFormModal.tsx 650–799、useClients.ts 310–354/425–451、完整AttachExistingClientsModal.tsx、model.go 875–1009、inbound.go 565–610/1995–2056；Remnawave frontend `cb4453bcfa4254ef91301f9a68d727da861487fb`完整create-user.modal.tsx；backend `b22970cc88481a7e278b5767721672a18f8b2ada` users.service.ts 1–138与schema.prisma 46–106/381–419。固定源及本轮hash核验见本树`.local/pm04-1801/reference-read.json`，源文件只读位于`/work/xui/.local/supervisor-runtime-next-20261003/reviewer/references/`；Worker实际按页面/关联问题取相应源码。

采用中心identity/成员关系分开、明确提交、失败保输入、成功后真实重读、关系到运行配置投影。拒绝Email代替身份/统计key、自动UUID/password、默认启用、商业配额/expiry/squad、创建即下发节点及healing。完整来源与未纳本包精确owner债见[Reviewer永久评论](https://github.com/wcyws/xui/issues/1403#issuecomment-5962653223)。

已知边界：新Client没有自动B policy，后续Push缺显式A/B仍真实失败；全局列表/身份Update/Delete/Binding partial/delete/reset、Profile/Bootstrap/Agent周期/unknown确认与全C29-F08流量目标均未交。允许债仅这些明确排除目标，退出条件为永久owner完成真实生产链。无新migration/业务删除授权，无新增fallback/cache/default。发现授权/业务冲突向PM04报告，PM独立工作继续。

PM规划fresh Zcode四label的Open Issue/PR共八队列为空；本包shared contract/装配/必要consumer留Codex，拆出DTO或mock侧车无独立用户价值，不投递、不等待。收口自然复核即可。

## 执行与证据入口

冻结、实现中间commit/PR均status；Worker一个结果完成后delivered并自然final，PM核fixed-head真实diff/production数据流和生产嵌入SPA浏览器关键链后继续验收、merge、关闭1801、Workeraccept/archive及干净资源回收。PM整个能力完成才向SUPERVISOR delivered后自然final，不等待accept；自身accept/archive由SUPERVISOR处理。

### Worker 首片实现证据（2026-10-03）

WORKER-PM04-1801真实thread `01a0fed7-5873-7543-87ad-4e67f9cb8ee4`、turn `01a0fed7-596a-7433-9df3-2bf14213a53c`；自有root HOME/CODEX_HOME及认证，实际gpt-6.1-sol/xhigh、never/full、assigned detached启动HEAD `75078c18f0ec94f5c0e2a654dfa6ef4481eb24f7`。本人消息箱已回执取得v1合同/catalog/API；精确环境证据在本树`.local/pm04-1801/startup.json`。

首次production router RED：同库migrations→真实HTTP创建Client后，POST assign返回404；`.local/pm04-1801/router-red.log`。新增窄ClientAssigner、独立strict F30和同库装配后，真实false/[]保存与Draft GET完整Binding重读GREEN；`.local/pm04-1801/router-green.log`，受影响app/router/HTTP clients/domain clients包通过。时间直接来自F16 time.Now写入后readback，不称SQL时钟。该提交只证明入口；双Node/Compiler与完整网页结果见下节。

Worker实际读取上文固定Reference的ClientForm提交段、useClients创建/读取/attach段、完整AttachExistingClientsModal、model identity/relation与inbound实际成员投影段；完整Remnawave create modal、backend创建段与Users/Traffic/squad relation schema。采用身份/关系独立、明确提交、失败保输入、成功真实readback及目标切换取消迟到响应；不采用Email作为ID/统计key、自动凭据/默认启用/创建即应用/流量资格副作用。固定源路径与sha256记录在本树`.local/pm04-1801/reference-read.json`。

### Worker 双Node与真实Compiler证明

首片commit `2a96a8e0`；后续公共集成测试只通过既有POST创建Client与新F30创建/替换Binding。Node与保存Draft准备输入：Node1为VLESS/RAW/None、decryption=none、inbound `draft-compile-inbound`；Node2为HY2/Hysteria v2/UDPIdleTimeout=77/TLS ServerName=binding.example.test、inbound `hy2-inbound`；二者显式Freedom/UseIPv4 outbound、Xray 26.7.28、API 127.0.0.1:19085及log warning raw patch。没有Profile或默认Core/API。

`.local/pm04-1801/binding-compiler.log`证明：真实UUID/HY2 auth与独立stat identity进入各Node最终JSON及成员maps；单Node完整更新不改另一Node；false/[]及enabled空关联不投影；enabled未知入站返回原preview_invalid；CreatedAt保持/UpdatedAt为provider readback；HTTP缺Node/Client404、Create冲突409/Get404及宽unknown decoder保持；关闭DB后保存返回500无假成功，同DB重开身份/绑定/Draft保持。Draft Document/version/last_applied_revision/time、A/B policy/ledger、Task/revision无旁路写入。新HTTP公共测试另证三字段缺失/null/extra（含quota=null）拒绝、bad JSON/type、真实unavailable/cause/request_id与writer错误。

### Worker REST consumer

新增createClient/getClient/assignClient与六入八出身份、三入六出Binding DTO，Create显式发送六字段、GET exact encoded ID无body、assign显式只发送node_id/inbound_ids/enabled；false/[]与backend code/request_id/details原样消费。显式mock复用unavailable新方法，无持久成功fixture。`.local/pm04-1801/rest-red.log`记录原ApiClient无createClient，`.local/pm04-1801/rest-green.log`及`rest-typecheck.log`证明受影响REST公共wire检查与typecheck通过。完整网页结果见下节。


### Worker 网页实现与最小验证

`/clients`现在使用真实ClientsPage。六字段创建全部显式输入且原值保留；成功显示八字段持久身份。精确ID可手动读取/重开，Node选择只用真实列表，入站选择只用该Node已保存Draft，既有Binding从readback载入Enabled，新Binding必须明确选Enabled/Disabled。完整保存/手动重读展示F16六字段持久结果；失败保编辑并显示backend code/request_id/details，不出现假保存成功。切换Node/Client清旧结果/选择；读取、创建及保存用目标请求序号隔离迟到回包。既有旧引用保持可见，用户须明确取消不可选引用后才能提交正常已保存入站，不静默移除；可直接去Xray观察既有compiler错误。

本次保存仅显示中心保存/尚未Push；重开或手动重读只报告中心状态和运行应用未核对，不用last_applied_revision或持久cache/pending推断生效。通过导航进入原Xray页后由用户显式重新compile，无自动Push/轮询/重试。未选择Enabled的提交函数也明确不保存，`.local/pm04-1801/enabled-red.log`与page-green证明。

受影响REST公共检查、ClientsPage公共创建/精确ID读取/双Node保存false与[]/失败保输入/切换后的迟到保存与读取隔离/重挂载重读通过。前端检查在fetch HTTP边界使用API fixtures，Client/Binding只由测试内新页面创建/保存入口形成；这不是SQLite或生产浏览器证明，持久化/Compiler由真实Go app/router集成独立证明。证据：本树`.local/pm04-1801/rest-green.log`、`page-green.log`、`web-typecheck.log`、`go-final.log`、`production-build.log`。生产嵌入SPA已按现有`web/build-production.sh`构建；最终binary保留本树`.local/pm04-1801/xpanel-controller`，无生成产物提交。

Worker的实现结果负责中心身份/完整Binding网页及既有Compiler消费。PM04已独立fixed-head真实diff/嵌入SPA浏览器验收，承担四catalog/API与四领域current单写同步及唯一产品PR/Git/Role收口；实际证据见下节和Issue1801最终回执。Worker不执行这些验收或产品merge。全局列表/身份更新删除/Binding partial删除、B/A policy/reset/资格同步、Bootstrap与运行应用确认仍按v1明确排除，未计整个C29-F08完成。


## PM独立验收与交付

[唯一PR #1802](https://github.com/wcyws/xui/pull/1802)集成同一产品结果。Worker final `9a9a5cef19c626258fa4eef5d767df51c29baea9`，PM固定产品 `dce6b0c0ebb945d2cae61544618ddc8c2bbe389b`；连续四片cherry-pick后20个获准产品/测试文件blob完全一致。PM已独立阅读固定diff及F16→F04→F30→Controller同库装配→REST→ClientsPage→原Xray/Compiler真实consumer；仅29条允许路径，无业务删除或forbidden变更。后续只有本包获准文档收口，产品内容保持固定，不为仅文档变化重跑产品测试。

独立定向Go公共HTTP/router/app检查、REST/public ClientsPage交互检查、显式typecheck及`bash web/build-production.sh`全部exit 0，证据分别为PM本树`.local/pm04-1801/pm-go.log`、`pm-web-tests.log`、`pm-typecheck.log`、`pm-production-build.log`。组件检查的HTTP fixture不是持久/浏览器证据；其既有Vite WebSocket端口warning未影响exit 0。生产证明使用PM本轮构建的正常`web/xpanel-controller`、编译时嵌入SPA、标准config/secret codec/迁移和同一SQLite。

最小生产fixture仅两Node及必需未使用的加密SSH credential引用、两份显式保存version 7 Draft；Core xray 26.7.28，API 127.0.0.1:19085/19086；每Node明确VLESS RAW/none与HY2 Hysteria/TLS入站、Freedom/UseIPv4 outbound、raw_patch absent/null，无Profile/defaults。Node host=127.0.0.1:1，无Node service/Core进程/远端Apply。初始Client/Binding/A/B/Task/revision/贡献与applied均为空。secret-codec key在本树.local保护且未输出上传；浏览器协议凭据均为明确人工fixture值。完整准备范围与初次Save-before-initialize返回NotFound的fixture修正只见`fixture-scope.md`，不计作产品RED/Bootstrap证明。

浏览器真实`/clients`创建`browser-client-1801`六字段身份→按精确ID读取→实际Node/Draft入站选择。新Binding必须明确Enabled/Disabled；Node A先保存false/[]并真实重读，Node B独立启用两入站，再将A完整更新为启用两入站：CreatedAt保留、UpdatedAt来自F16真实返回，B完整行不变。同一正常executable通过SIGTERM退出并以同config/DB重开，没有重种数据；浏览器重新按ID读取身份、选择节点及重读完整Binding，只显示中心状态/运行未核对。实际HTTP/wire/readback/SQLite/进程证据在`browser-proof.json`、`state-*.json`、`reopen-proof.json`与`sqlite-final.json`。

从Clients导航到原`/nodes/:id/xray`，两个Node均由用户明确compile：实际最终JSON含同一真实UUID/HY2 auth与独立stat identity，十二字段结果、client/inbound maps/trace与HTTP回包一致。已保留`compiled-fixture-node-a.json`、`compiled-fixture-node-b.json`、生产trace/network/resources与截图。Create冲突409/Get404显示真实common code/request_id并保输入；经新F30真实HTTP显式写未知入站引用后，既有compile返回500/INTERNAL_ERROR，页面清旧预览、不假成功。此为既有HTTP错误分类，未改PM17 transport；页面重读保未知引用，用户明确取消并重新选择真实两入站保存后，compile恢复200。SQLite全表baseline/final核对无Draft Document/version/time/applied、A/B policy/ledger、Task/revision及其他fixture表写入。浏览器和正常Controller已停止，DB/HTTP/trace/screenshots留本树.local，未重验1790远端Apply。

Worker原turn `01a0fed7-596a-7433-9df3-2bf14213a53c`已自然completed/error=null并以消息571交付；PM对其固定实现和真实生产链已验收并登记accept。原Worker证据已保全到PM本树`.local/pm04-1801/worker-evidence/`。唯一PR exact head/merge产品一致性、Worker精确archive及archived-list/干净树回收、远端/本地分支收口的最终事实只在[Issue1801](https://github.com/wcyws/xui/issues/1801)、[tracking #830](https://github.com/wcyws/xui/issues/830)与本树`.local/pm04-1801/closeout.json`登记，不为将merge SHA写入自身commit循环追加PR。PM自身自然final/accept/archive由直接SUPERVISOR处理。

文档范围仅本任务、PM04/PM16/PM00四份current和四catalog/API：F04/F30完整合同、五条真实Web边和四条错误Draft边两向镜像、同DB装配/22route与C29-F08明确子集；永久owner/模块映射不变。按Supervisor指令纠正STATUS责任口吻；本包不修改STATUS。规划及收口fresh四公开Zcode队列均空，关键合同/装配/consumer留Codex，无有价值独立侧包，不填队列、不等待。剩余边界仍按v1，下一次Push缺显式B policy仍真实失败。


## 后续独立解绑消费 #1852

本任务原完整assign与DraftView/List读链保持。[#1852](client-unassign-workspace.md#pm独立验收与交付)新增实际Client/Node确认后的精确单Binding持久删除，保全局身份、其他Node与全部历史；原Compiler重读后排除该Node身份，用户原显式Push才远端移除。正常嵌入SPA/同DB重开及双真实Core已亲验，原assign保留供后续明确重新关联。独立GetBinding与partial仍未交，#1801历史证明不据此扩大。
