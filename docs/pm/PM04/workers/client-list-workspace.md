# 全局 Client 列表接入既有管理工作区

[PM04 current](../README.md) · [Issue #1825](https://github.com/wcyws/xui/issues/1825) · [Tracking #830](https://github.com/wcyws/xui/issues/830)

## 行为合同 v1（2026-10-04）

可验收结果：用户打开 `/clients`，从同库真实全局 Client 列表识别并明确选择已保存身份，沿原精确 Get 进入既有身份、独立 Binding 和全局 B 工作区。一个产品 PR 完成 repository → service → bodyless HTTP GET → production SPA consumer，结束于真实创建、列表/刷新、同库进程重开与不同 ID 选择的完整闭环；不拆内部 getter 前提 PR，不计完整身份 CRUD 或整个 C29-F08 已交。

integrating PM 为 `PM04-1825` / thread `01a10271-49b3-7633-8e75-e7e2cb8b4b2c`，直属 `SUPERVISOR` / thread `01a10222-9de2-7ef3-b75a-c04199a769cc`。PM assigned cwd `/work/xui/.worktrees/pm04-client-list-1825`，唯一产品 branch `codex/pm04-client-list-1825`，fresh base/main `55c0ea3d81f16fe7d9c8f1ec6bfda9e72f906529`。本人实际 `gpt-6.1-sol/max`、never/full、自有 root HOME/CODEX_HOME/认证已核；证据保存在本树 `.local/pm04-client-list-1825/identity.json`，不输出认证秘密。

唯一正式 Worker 标识 `WORKER-PM04-1825`，直属 `PM04-1825`；由 PM 在首个冻结提交分配 detached cwd `/work/xui/.worktrees/worker-pm04-client-list-1825`。初始配置沿 DELIVERY 默认 `gpt-6.1-sol/high`、never/full：这是已明确合同上的常规列表与页面 consumer 集成，不预升档。Worker 返回连续小步提交，由 PM 集成到唯一产品 branch/PR；Worker 不新建产品 branch/Issue/PR，不 push/merge，不创建辅助 agent。真实 thread/turn、启动 HEAD、列表可见与配置回执由 PM 保存在 README/tracking 和本树 `.local/`。

唯一启动：`docs/README.md` → 完整 USER_REQUIREMENTS/DELIVERY → 本任务作为 Worker route。PRODUCT 取产品定义/P0、全局身份、中心保存与节点应用、两层限制；ARCHITECTURE 取总体框架、client 生产 composition、依赖方向。完整适用 catalog 为 C01-F15/C09-F12/C02-F25/C29-F08，直接生产 roots C00-F04/C02-F01，原 Get/Create 合同 C01-F11/F12、C09-F01/F11、C02-F26/F27。保留的身份/Binding 合同见 [#1801](client-binding-workspace.md#本次执行合同-v12026-10-03)，B 合同见 [#1811](../../PM10/workers/explicit-policy-entry.md)。按问题取原消费者，不重载其他 Role 历史。

所有通信使用 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；本人/父标识如上，操作只见 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。Worker 首次核实际身份/配置/权限/cwd/detached/HEAD/允许路径及自有认证后 report status；首次真实集成证据向 PM report checkpoint；完整实现结果 delivered 后自然 final。PM 独占联系、指导、验收、合并、Worker accepted/archive 与干净资源回收。Worker 不读、管理或等待 Zcode。

### 输入、输出与生产调用链

```text
BuildController：现同一 DB/transactor/clientRepository → ClientListReader → Services.ClientListReader
BuildRouter：GET /api/v1/clients → C02-F25 → C09-F12 → C01-F15 → clients 表
/clients 首次/显式刷新/创建成功重读：REST listClients() → 上述纯读链
用户选中实际 ID：原 getClient(ID) → C02-F27 → C09-F11 → C01-F12
  → 原 Persisted identity / ClientPolicyEditor(clientId) / BindingEditor(clientId,nodeId)
```

1. **C01-F15**：`Repository.List(ctx context.Context, filter clients.ClientFilter) ([]clients.GlobalClient,error)`。保留旧 PR 207 的 `ClientFilter struct{}` 空 seam，无业务字段。直接读 caller-owned 已迁移 DB 的 `clients` 表，取 ID/Name/Email/VLESSUUID/HY2Auth/XrayUserStatIdentity/CreatedAt/UpdatedAt 八字段，SQL `ORDER BY id ASC`；时间沿现 Get 的 RFC3339Nano parse/UTC 行为，字符串原样。全局完整集合，不筛资格/Enabled/绑定/节点，不加搜索、分页、排序参数或默认状态。空库返回非 nil 空 slice。纯读不走 TxRunner，不打开/迁移/关闭 DB，不写 Client/Binding/Draft/B/Task/revision，不作跨其他读取的快照承诺。
2. **C09-F12**：窄 repository seam 的 `List(ctx, ClientFilter)` → `ClientListReader.ListClients(ctx, ClientFilter)`，生产 constructor `NewClientListReader(clientRepository)`。转交原 context/空 filter，保持 provider 完整集合、顺序、字段/时间；provider 错误原样返回，失败 nil 集合，不产生 partial 数据。名字和普通文件组织可依据现 ClientReader 调整；行为/数据合同不变。
3. **C02-F25**：`GET /api/v1/clients`，无 body、业务 query/filter/pagination 输入，也不 DecodeJSON。传 `ClientFilter{}` 与原 request context 给服务；复用现 `clientResponseFromDomain`，经 common writer 返回 HTTP200 `ok/request_id/data`，data 为完整八个现 snake_case 字段的数组，空 `[]`。不加新 DTO 别名/包装分页对象，不 omission 协议字段或编造时间；原按 ID Get/Create decoder 与响应保持。服务 unavailable 沿 common 503，其他持久失败沿 common 500；原 cause、code、request_id、writer error（含 join）保持。HTTP adapter 不造 DB/repository 或领域逻辑。
4. **production roots**：在现同一 clientRepository 上构造列表服务，注入 Services；router 只新增 GET 集合注册（当前 28 → 29 routes）。原 POST、按 ID GET、assign、策略 GET/PATCH 与其他装配/生命周期保持，HTTP/SPA 不依赖 optional polling 可用。无新 DB/迁移、后台 consumer 或旁路。
5. **REST**：`ApiClient.listClients(): Promise<Result<GlobalClient[]>>`，production 一次 bodyless same-origin `GET /api/v1/clients`，复用原 common-envelope/error 与八字段验证，保 provider 顺序/字符串/时间。unavailable 和显式 mock 对这条真实能力返回结构化 unavailable，不引入生产 fake/mock 列表。已有 GlobalClient 足够时不新增 types。
6. **页面**：原 `/clients` 新增明确的列表区和手动刷新，识别行只显示 ID/name/email 及选择动作，不展开 VLESS/HY2/stat 凭据。初次读取列表，显式刷新和创建成功重读；不自动选择第一行或静默换目标。点击行的实际 ID 后调用原 `getClient` 取得完整对象，原手输精确 ID 入口、六字段创建、Binding/B 的行为完整保持。列表刷新成功/失败不清当前目标、六字段输入、Binding/B 未提交编辑或旧操作错误。
7. **真实状态与迟到请求**：列表加载、空和错误分别显示真实事实，错误保 code/request_id 与重试入口（用户手动刷新）；失败不假装空库/成功。列表请求与原身份目标请求分开；迟到列表不得换管理目标，旧 ID 的迟到 Get/创建、Binding/B 回包不得覆盖当前目标。沿原 request token 与 keyed editor 方式处理，API 切换/卸载后的迟到结果不提交。创建成功仅重读列表和现真实创建 readback，不自动建立 Binding/B 或执行 Push；没有轮询、自动重试/Push 或运行成功 cache。

必要错误/日志沿现 domain/common 组织；`CLIENT_REPO_LIST`、`CLIENT_LIST`、`API_CLIENT_LIST` 只含操作/阶段和安全诊断，不打印列表完整身份、协议凭据或认证秘密。ctx/DB/query/scan/时间/rows 失败沿同包既有错误方式返回原 cause，失败不返回已扫描 partial；不额外建立错误穷举矩阵或新的校验层。

### 旧成果承接与 Reference

已完整读取 [#206](https://github.com/wcyws/xui/issues/206) 与 [PR207](https://github.com/wcyws/xui/pull/207) committed patch，base `d968a22385415a670bd1c1423b1f55e754042c40`，head `c1926c0fca3fa40c1485a30eed4af55d0f339cda`（三文件 +265/0）。原 patch 与 metadata 保存在 PM assigned `.local/pm04-client-list-1825/pr207.patch` / `pr207.json`，patch SHA256 `ea0df123997b688c29ff6a5187ed0ecb96f6b631340fef5ffb527a124eb9d9ed`。

原 base/head 的实体为五字段 Client、`global_clients(id,vless_id,name,created_at,updated_at)`；current 为八字段 GlobalClient、`clients` 表，并有真实 HY2Auth 与独立 XrayUserStatIdentity。current 无全局 List、列表 service/handler/注册/SPA consumer；旧同名 repository 文件含 Update/Delete 等完整旧 stack，不可整体 cherry-pick。承接空 filter、QueryContext/稳定 ID 升序、non-nil 空集、纯读、原 cause、时间读取和 empty/multiple/reopen 的有效实现/证明意图；SQL/scan/type 按现 Get/current schema 适配，落新 `global_list.go`，避免旧栈混入。Worker 必须实际读旧 patch、base 类型与 current Get，记录具体采用/适配内容。

PM 在新产品 PR 已完整承接有效成果后才关闭 206/207 并记继承；不合旧 Update/Delete，不重派 Zcode。旧 head 仍是 Open PR217 的 base，关闭后保全该 ref 及其后继/其他旧栈/VM/资源，不擅删。其他旧成果不由本能力处置。

PM 本轮实际读固定官方源码 MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/clients/ClientsPage.tsx` 628–680/730–744/1010–1048/1238–1268/1662–1688，完整 `RowCells.tsx`、完整 `useClientOptions.ts`，`frontend/src/hooks/useClients.ts` 1–235/305–355。源码/hash 在本树 `.local/pm04-client-list-1825/references/3x-ui/source.json`；Worker 可只读这些固定官方源，也可在自有 `.local/` 复制缓存。共享 Reference checkout 只读，无 safe.directory 全局配置修改。

采用列表识别与明确行动作、选择后另读完整对象、独立加载/空/失败与手动刷新、创建成功重读。拒绝 reference 的 email 主键、完整凭据行/表单 fallback、自动 UUID/默认启用/配额、商业组/分享/reset/CRUD、paged/filter、5秒轮询/WS/React Query 配套机制；XUI 稳定 ID 与现轻量 React/API 架构决定本次做法。未复制第三方 UI 代码。普通布局按当前 panel/table/按钮组件自主实现，不让用户设计 UI。

## 逐文件授权与单写责任

以下路径来自 Issue1825，已逐文件核现存或可创建父目录；无整目录授权。Worker 只写前 19 个产品/测试路径及本任务的执行证据，PM 单写其余 current/catalog/任务合同。PM 冻结后把任务文件写入交给 Worker；Worker 返回前 PM 不与其并发写同一文件，合同变化通过原线程同步精确提交。

| 路径 | 必要用途 / 永久 owner |
|---|---|
| `internal/controller/clients/types.go` | 空 ClientFilter / PM04 |
| `internal/controller/clients/list_clients.go`（新） | 窄列表 service / PM04 |
| `internal/controller/clients/list_clients_test.go`（新） | provider 行为/错误的最小证明 / PM04 |
| `internal/controller/store/clients/global_list.go`（新） | current 八字段真实列表 / PM04 |
| `internal/controller/store/clients/global_list_test.go`（新） | 真 SQLite empty/multiple/order/reopen / PM04 |
| `internal/controller/httpapi/clients/list.go`（新） | bodyless GET adapter / PM04 |
| `internal/controller/httpapi/clients/list_test.go`（新） | common wire 与必要错误 / PM04 |
| `internal/controller/httpapi/router.go` | Services/route 注册 / PM00 |
| `internal/controller/httpapi/router_test.go` | 新 route 及原注册受影响断言 / PM00 |
| `internal/controller/app/controller.go` | 同库 composition / PM00 |
| `internal/controller/app/controller_test.go` | 正常 BuildController 同库 HTTP 行为 / PM00 |
| `web/src/api/ApiClient.ts` | listClients seam / PM16 |
| `web/src/api/types.ts` | 仅确有必要的既有 GlobalClient 类型接入 / PM16 |
| `web/src/api/restApiClient.ts` | 真实 GET 列表消费 / PM16 |
| `web/src/api/unavailableApiClient.ts` | honest unavailable / PM16 |
| `web/src/api/mockApiClient.ts` | 这条能力 honest unavailable / PM16 |
| `web/src/pages/ClientsPage.tsx` | 列表/刷新/真实 ID 选择，保原工作区 / PM16 |
| `web/tests/ClientsPage.component.test.mjs` | public list/selection/errors/late responses / PM16 |
| `web/tests/restApiClient.contract.test.mjs` | bodyless method/path/envelope/eight fields / PM16 |
| `docs/pm/PM04/workers/client-list-workspace.md`（新） | PM 合同，Worker 执行证据交接单写 / PM04 |
| `docs/pm/PM04/README.md` | 能力 current 与 tracking/Worker 入口 / PM04，PM 写 |
| `docs/pm/PM16/README.md` | 新列表 consumer/current / PM16，由 PM 写 |
| `docs/pm/PM16/WEB.md` | 新 method 与用户行为 / PM16，由 PM 写 |
| `docs/pm/PM00/README.md` | 同 DB 服务/route composition current / PM00，由 PM 写 |
| `docs/core/STATUS.md` | 仅替换全局 Client 列表缺口 / Supervisor，由 PM 写；mailbox/其他能力不动 |
| `docs/catalog/active_function_ownership.csv` | 下列精确字段 / PM 单写 |
| `docs/catalog/FUNCTION_CONTRACTS.md` | 同值合同镜像 / PM 单写 |
| `docs/catalog/active_call_edges.csv` | 下列精确边 / PM 单写 |
| `docs/catalog/API_COMMANDS.md` | 仅补 GET 全局列表合同 / PM 单写 |

catalog 四行 C01-F15/C09-F12/C02-F25/C29-F08 仅授权 `name/input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract`；C00-F04/C02-F01 仅 `input/calls/state_contract/test` 及真实注册引用。必要 callee 的 caller 字段仅新调用两端，ID/owner/points/module map/active_owned_paths 不变。新增实际 C29-F08→C02-F25、C00-F04→C09-F12（constructor wiring）；原 F01→F25、F25→F12、F12→F15 和 common writer 关系保留。

**补授 `sup1825-catalog-edge-01` 已明确 handled（2026-10-03）**：替换 Issue 的“既有边不删”在此一处限制。仅删除 active_call_edges 的 C02-F25→C02-F02 单行；C02-F02 的 CSV `called_by_or_actor` / MD Caller 同值仅移除 C02-F25，F25 自身 calls 同步。该边是过时 DecodeJSON 规划，与 bodyless GET 冲突；decoder 和全部真实业务/consumer/fallback 保留。其他旧边/字段不删除，不另设审批或等待。

名单外必要真实依赖先由 Worker 给 PM 精确路径/原因/影响，再由 PM 向 Supervisor 补授，获得前不写。禁止改 schema/migrations/shared contracts/Go或Web依赖/Node/Agent/SSH/Compiler/Draft/traffic-policy 产品文件、原 getter/create/Binding/B editors、其他页面/Role worktree/保全资源、mailbox 工具开发或部署。`.local/` 只在 assigned 树作运行/cache/fixture/证据且不提交；不强删未跟踪资料。无业务/fallback 删除授权，必要删除须经 PM→Supervisor 说明作用/原因/影响后裁决。

conflict keys：`ClientFilter.empty`、`GlobalClient.eight_fields`、`clients.list.id_order`、`httpapi.Services.ClientListReader`、`HTTP.GET.clients`、`app.same_db_client_repo`、`ApiClient.listClients`、`ClientsPage.target/request`、所授权 current/catalog 字段。共享文件只有本能力一个写入 owner；永久 owner 不转移。

## 最小完成证据与生命周期

1. **先证真实共享链**：真实 Controller migrations/SQLite 的 empty 非 nil `[]`、不同 ID/八字段排序、关闭重开；正常 BuildController/BuildRouter HTTP 创建两个 Client → GET 完整列表，与原 Get 的八字段/时间相同。列表无 Client/Binding/Draft/B/Task/revision 默认写入；直接 DB 读取无需 TxRunner。必要 provider 失败保 cause/无 partial，HTTP 错误保 common 语义即可，不错误穷举/coverage/private call-count 矩阵。
2. **新增 consumer 最小证明**：REST method/path 无 body/query，真实数组/八字段和错误；public ClientsPage 交互检查首次/手动/创建成功刷新、只显示识别字段、选择实际 ID 沿原 Get、保持按 ID 与创建、列表错误/刷新保当前输入、必要迟到回包隔离。HTTP fixtures 仅证明 UI/REST，不冒 SQLite/生产 browser。
3. **PM 独立现场**：fixed head 独立读完整 diff/允许路径及真实调用数据链；受影响 Go/REST/ClientsPage/typecheck/production build 通过。PM 用既有 `web/build-production.sh` 与正常 executable 的嵌入 SPA、canonical config/secret-codec/migrations/同 SQLite，浏览器从真实创建入口新增两 Client → 列表/显式刷新 → 同库进程重开/页面重开 → 选不同 ID → 原身份/Binding/B 目标正确；必要真实错误保持输入。可只预备最少 Node/Draft/已保存 Binding/B 事实以识别目标，准备范围显式披露；不预种 Client 冒本次创建。不重跑未改 SSH/Compiler/全系统/A-B/Push，引用 [1801](client-binding-workspace.md#pm独立验收与交付) / [1811](../../PM10/workers/explicit-policy-entry.md#执行与交付证据) 既有证据。
4. **足够即收口**：Worker 每个已验证内聚步骤及时 commit，首个真实 repo→service→HTTP 集成 checkpoint 后继续页面与执行证据；最后 delivered + 自然 final。PM 集成、独立验收唯一产品 PR exact head、同步授权 current/catalog/API、形成能力 checkpoint 后继续 merge、关闭 1825 与承接完成的 206/207、记录继承、accept/自然终态/archive 读回/干净 Worker 树回收、任务新 branch 远端/本地清理。保全 `.local` evidence 后回收干净树，不改旧 ref/VM/其他 Role。仅文档改动不重跑已验产品。
5. **PM 完成边界**：整个能力与上述 Git/Worker 生命周期完成才向 Supervisor report delivered + 自然 final，PM 自身 accepted/archive 及 PM assigned `.local` 证据包保全/树回收由 Supervisor 完成。只等 Worker 时自然结束 turn，重要事件接续，不挂 wait/轮询；普通 status 仅阶段变化，能力冻结与 PM 现场集成用 checkpoint。原生 queued/completed/delivered/accepted/archive 是不同事实。

Zcode：本轮公开队列已由 Supervisor fresh 核空（Issue1825 启动评论）；本能力是真实主线 consumer，且有旧207可复用，无独立划算的新投递包。不重复投递或造旁路；主线不等待外包。无获准债或新的 workaround。

## 执行与交付证据

Worker 在此追加实现 commits、实际旧 patch/Reference 采用与适配、关键调用链、最小命令/结果及证据入口；不改上面的合同和 PM/current/catalog。PM 在 Worker 自然返回后接回本文件，落 fixed-head 独立生产验收与唯一 PR 入口。精确 Role/Git/资源最终回执保存于 Issue1825/tracking830/消息箱，不把未验/未 merge 事实预写为完成。

### Worker 首次真实集成（2026-10-04）

- 实际启动：`WORKER-PM04-1825` thread `01a10287-a1c2-7ce1-a4ac-3b27611c2b62` / turn `01a10287-a2bd-7a10-8236-1c7d013ecdd3`；assigned clean detached `e1c9c8a704171aef633d83b962b66a7c29af4744`。本人 rollout turn_context 核 `gpt-6.1-sol/high`、`approval_policy=never`、`danger-full-access`；root 自有 HOME/CODEX_HOME 与 GitHub 用户认证已核，仅保存无秘密的 `.local/pm04-client-list-1825/identity.json`。已回执实际取得 v1 与 `sup1825-catalog-edge-01`，catalog 留给 PM 单写。
- 已实读本人缓存 PR207 metadata/完整 patch，以及 `d968a223` 的五字段 Client 类型和 current `get.go`。承接空 filter、纯 QueryContext、不使用 TxRunner、ID 升序、非 nil 空集、无 partial/cause 和时间读取；新 `global_list.go` 改读 `clients` 八字段并沿 Get 的 RFC3339Nano/UTC。旧 Update/Delete 栈和保全 ref 未改。
- 固定 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的指定 ClientsPage 行段、完整 RowCells/useClientOptions、useClients 指定行段均已实读，来源/hash 见本人 `.local/pm04-client-list-1825/references/3x-ui/source.json`。采用识别行/显式动作、选择后独立 hydrate、真实加载/失败/空与手动 refresh、create success invalidate 意图；拒绝 email 主键、hydrate 失败表单 fallback、默认/生成凭据、CRUD/reset/商业分组、分页/filter、5 秒 polling/WS 和 React Query 新依赖，不复制参考 UI 代码。
- 已实现同库 `BuildController → NewClientListReader(clientRepository) → Services.ClientListReader → BuildRouter GET /api/v1/clients → HandleListClients → ListClients → Repository.List → clients`，复用 common writer 与既有八字段映射，route_count 29；原 Create/Get/assign/B 不改。
- `TMPDIR="$PWD/.local/pm04-client-list-1825/tmp" go test ./internal/controller/clients ./internal/controller/store/clients ./internal/controller/httpapi/clients ./internal/controller/httpapi ./internal/controller/app` 全部通过；日志 `.local/pm04-client-list-1825/go-backend.log`。真实迁移 SQLite empty、多身份八字段/ID 顺序/UTC 与 Get 一致、关闭重开；正常 BuildController/Router HTTP empty → 创建 zulu/alpha → 完整列表与原 Get/Create 一致 → 重开同 DB/重建 Controller 保持。空 independent Binding/Draft/revision/B/usage/Task 在列表前后保持空。provider cancellation/坏时间不返回 partial；HTTP common unavailable503/500 和 joined writer causes 最小证明通过。HTTP 创建与持久列表没有 mock。
- 此检查点仅完成 backend 真实共享链；继续 REST 与页面 consumer，生产嵌入 SPA 浏览器与最终产品生命周期由 PM 独立验收。

### Worker 完整 consumer 交付（2026-10-04）

实现连续提交（本 assigned detached 树，无新 branch/Issue/PR、push 或 merge）：

1. `fb40f44c` — 真实全局 repository/service/HTTP 与正常同库 Controller composition、最小 Go 证明及首次集成证据。
2. `834361bd` — `ApiClient.listClients()` 与 production bodyless REST/common 八字段验证；unavailable/显式 mock 对该能力诚实不可用；最小 REST 合同证明。
3. `ea97ae88` — `/clients` 首次列表、手动刷新、创建成功重读与实际 ID 显式选择，保原按 ID/六字段创建/完整 Binding/B。列表和身份 request token 分离；API/unmount lifetime 隔离成功创建回包，目标已切换的真实创建成功仍刷新列表但不覆盖目标。列表刷新/失败不清原输入、操作错误及 Binding/B 编辑；行只显示 ID/name/email 与 Select，不展示协议凭据。
4. 本段执行证据提交为上述结果的交接；最终 exact HEAD、完整 changed paths 与 clean detached 读回在消息箱 delivered 和本人 `.local/pm04-client-list-1825/delivery.json`。

生产消费链：`ClientsPage.reloadList → restApiClient.listClients → GET /api/v1/clients → BuildRouter/NewListHandler → ClientListReader.ListClients → 同 DB Repository.List`；选择行使用真实 `client.id → 原 getClient → 原 ClientReader/Repository.Get`，所得 identity.id 原样传给 keyed `ClientPolicyEditor` 和 `(identity.id,nodeId)` keyed BindingEditor。原 getter/create、Binding/B editors、Node/SSH/Compiler/A-B/Push 产品文件均未改；没有新类型别名、filter、pagination、默认身份/策略、自动选择、轮询、重试或 Push。

最小验证全部通过：

- 后端五个受影响 Go 包结果见前段 `go-backend.log`，backend 提交后未再修改产品 Go；真实 migrations/SQLite/HTTP 证明与 Web fixtures 分开。
- `node web/tests/restApiClient.contract.test.mjs`：一次 same-origin GET、无 body/query、空数组/完整八字段字符串与纳秒时间/provider 顺序、非法列表不可冒成功、common backend code/request_id、network/JSON 错误及 unavailable/mock；日志 `rest-contract.log`。
- `node web/tests/ClientsPage.component.test.mjs`：公开 HTTP boundary fixtures 证明首次真实空/loading、创建后重读、ID/name/email 行与显式选择经原 Get，原按 ID、创建、完整双 Node Binding 交互保持；刷新成功/503不丢六字段输入、当前 target、Binding/B 编辑或原操作错误，失败不冒空库；迟到列表/Get/create/Binding/B 不覆盖目标，旧空列表不覆盖 newer create 列表，API 切换隔离 late 回包；日志 `clients-component.log`。这些 fixtures 不宣称 production browser/SQLite。
- `node web/tests/PolicyEntryPage.component.test.mjs`：原公开策略交互通过，日志 `policy-component.log`；未修改该文件。其原 fixture 无集合 endpoint，新增初次 list 在该 fixture 中诚实显示不可达，原 B 显式操作仍正常，不以这个旧 fixture 证明列表生产可用。
- `npm --prefix web run typecheck` 与 `web/node_modules/.bin/vite build web --outDir "$PWD/.local/pm04-client-list-1825/production-dist"` 通过；日志 `typecheck.log` / `production-build.log`。锁文件未改；依赖/cache/build/t.TempDir 资源实际在本人 `.local/pm04-client-list-1825`，`web/node_modules` 仅指向其中的已锁版本 toolchain。未在非授权 embed staging 写构建产物。
- `git diff --check`、相对 `e1c9c8a7` 的精确前19 Worker路径+本task证据段核对、冻结合同前文不变核对通过；旧 PR207 patch 与四固定 Reference cache 的 SHA256 全匹配。`web/src/api/types.ts` 既有 GlobalClient 足够，未修改。

catalog/full MD 的本题四行与生产 roots 镜像已核；原 C01-F12 的 CSV/MD 存措辞差异（输入的 Tx/GetTx 名称、八字段描述、diagnostic/minimal verification/detail），Get/GetTx/错误/纯读含义一致，现生产 `get.go` 已实读并用于新列表适配。无业务冲突，不为文字差异改 Worker 范围；PM 依原授权维护 current/catalog/API。

剩余交付边界：无实现阻塞、无新增 workaround/获准债；PM 仍需独立 fixed-head diff 和正常 executable 嵌入 SPA 浏览器真实创建两 Client→列表/刷新→同库进程/页面重开→不同实际 ID 的原身份/Binding/B 目标验收，及唯一 PR、文档、1825/206/207继承关闭、merge、accept/archive/资源回收。Worker Web 构建未冒充 PM 生产现场验收。未改 SSH/Compiler/完整 A-B/Push 沿 [1801 的既有 PM 验收](client-binding-workspace.md#pm独立验收与交付) 与 [1811 既有证据](../../PM10/workers/explicit-policy-entry.md#执行与交付证据)，不重跑。最终自然返回后本任务文件单写交还 PM；保全本人 `.local` 证据再由 PM 回收干净树。

### PM独立验收与交付

验收日期：2026-10-04。

PM 独立逐份读取 Worker 固定 `adcae81bc55ae0b751f9773f5e18c22e3199b664` 相对冻结提交的完整 19 文件差异、真实调用链和证据；逐文件授权、冻结合同前文、旧207承接与固定 Reference hashes 均成立，无返修/新增 workaround/业务删除。Worker 已自然 completed/error=null，单写任务交还 PM。实现连续承接到唯一 PM 分支：`aecb7380` → `d113e635` → `1f790647` → `e9bce3ee487800150ed8023e0b7095c2d181392b`；PM 启动记录保留。独立差异结论在本树 `.local/pm04-client-list-1825/fixed-review.md`。

PM 对该产品固定树亲验新增链，受影响五 Go 包、REST 合同、ClientsPage 公开交互、typecheck 与 `bash web/build-production.sh` 全通过；分别记录 `pm-go-backend.log` / `pm-rest-contract.log` / `pm-clients-component.log` / `pm-typecheck.log` / `pm-production-build.log`。仅文档追加不重新验证已验代码；原 Policy/SSH/Compiler/A-B 部分使用 Worker 与前序1801/1811有效证据。

真实现场使用该构建的正常 `web/xpanel-controller -config ...`、编译时嵌入 SPA、canonical config/持久 SecretCodec、正常 migrations 和本 PM assigned `.local` 的同一 SQLite；浏览器为 Google Chrome 154.0.8037.97，通过本树 Playwright driver，未注入 mock/替换 fetch/合成 HTTP 响应。安全证据入口为 `.local/pm04-client-list-1825/acceptance/production-proof.json`、`production-browser.log`、`production-browser.mjs`、`db-proof.py` 与六张仅列表/策略/Binding区域截图，未公开协议凭据、secret/key或schema。构建 executable SHA256 `20f61416097d1207fc7529bea2f26fd4cd16b9659980d1a14361b5e8d016e5c0`。首次 Chrome 因深层临时目录超出 Unix socket path 限制未启动，改用本树 `.local/c` 后实际现场通过；未改变产品代码，失败记录保留。

1. 从真实 `/clients` 空库开始，HTTP `data:[]`、页面真实 empty 且不自动选择；浏览器显式填六字段创建 zulu，再创建 alpha，创建成功自动重读列表。列表显示 alpha/zulu 的 ID/name/email，顺序为 ID 升序；内部核完整八字段与原 Get及本次创建原值/时间一致，协议材料不在识别行展示。
2. 显式 Refresh 后同库列表保持。Client两行之外，Binding/Draft/revision/B/usage/Task等仍为零；纯列表读取不建立默认业务状态。
3. 在两Client真实创建之后，仅预备一未使用加密credential和loopback:1 Node，经原GET初始化未配置Draft，原assign API预备 alpha enabled=true、zulu=false 的空inbound完整Binding；直接在隔离SQLite预备独立B事实 alpha quota111/true、zulu quota222/false。该准备只用于识别目标，不预种Client、不重新证明B保存/同步或Compiler/SSH/Core/Push。页面重开后选择两个实际ID，经原Get的完整身份分别传给原B与Binding编辑器，quota/enabled/client_id/node_id读回均属所选目标。
4. 当前 zulu 下编辑创建name、Binding enabled及B quota/enabled/纳秒expiry，列表成功刷新保留全部未提交值与当前ID。停止真实Controller后显式刷新得到真实network/unreachable，仍保全部输入，不假装空库/成功；正常重开同DB后再刷新恢复，原编辑仍保持。
5. 同库进程重开保持原八字段列表；页面重开重新展示列表且不自动选择，再选择zulu/alpha读取原保存Binding/B。未提交值没有被自动保存，读前后九个业务表的行数/内容hash完全不变，revisions/Task/usage/水位保持空。

后续仅产品文档/唯一PR与Git/Role收口；必要能力证明已经满足，不增加错误矩阵、覆盖率或全系统重跑。唯一产品 PR、exact final head 与原206/207继承关闭、Worker accepted/自然终态/精确archive读回、证据保全及新branch/干净树回收在 [1825](https://github.com/wcyws/xui/issues/1825) 和 [tracking830](https://github.com/wcyws/xui/issues/830) 终包登记；本段不预写未来收口。旧 PR217 所依赖的207 head 与其他旧栈/VM/资源保全。PM自身验收归档与本树证据终包保全回收由Supervisor完成。
