# Client 真实 B 账本与节点贡献网页读取

## 目标与唯一入口

合同 v2，2026-10-04；仅追加 Supervisor 批准的 C02-F02 反向 caller 文档权限，产品行为/Worker 代码路径不变。integrating PM `PM10-1827`，直属 `SUPERVISOR`；唯一正式 Worker `WORKER-PM10-1827`，直属 PM。任务 [#1827](https://github.com/wcyws/xui/issues/1827)，tracking [#715](https://github.com/wcyws/xui/issues/715)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm10-client-traffic-read-1827`，产品基线 `9d6d8a6fec2358a3ed9e4b8f7943475626378507`，唯一 [PR #1828](https://github.com/wcyws/xui/pull/1828)。

在现有 `/clients` 明确选择真实 Client 后，读取中心持久全局 B 本周期/历史累计及全部节点已入账 lifetime 贡献，支持显式刷新。交付服务、HTTP、同库 production composition、嵌入 SPA consumer 和必要合同/证明；完成到产品合并及 Worker 收口。完整 F05 的持久同步/执行展示仍缺真实 provider，本片不宣称完整交通管理。

首次按 [docs/README](../../../README.md) 完整读取 USER_REQUIREMENTS/DELIVERY，再以本文件为 Worker route。适用产品是 [PRODUCT](../../../core/PRODUCT.md)“产品定义”“Controller 运行与交付裁决”“中心保存与节点应用”“两层流量与限制”“流量计数清零语义”“不可违反的产品边界”；适用框架是 [ARCHITECTURE](../../../core/ARCHITECTURE.md)“总体框架”“Controller 使用垂直领域包”“适配器使用注册方式降低争用”“依赖方向”。按 [catalog 导航](../../../catalog/README.md) 读 C23-F05/C02-F40/C29-F08/C02-F01/C01-F12/C02-F03 的完整合同。历史只取既有 [ledger provider](c23-f05-client-ledger-read.md#最小接口)、原 [Binding 工作区](../../PM04/workers/client-binding-workspace.md) 和 [列表合同](../../PM04/workers/client-list-workspace.md) 的有效接口；不恢复旧指派/Role。

## 已分配路径、配置与通信

PM cwd `/work/xui/.worktrees/pm10-client-traffic-read-1827`。Worker cwd `/work/xui/.worktrees/pm10-client-traffic-worker-1827`，**获准 detached**，从本合同已提交 head 创建；启动提示给精确 SHA。不得新建实现分支/PR或自行换树。普通稳定 repository 读链，初始 Worker `gpt-6.1-sol/high`，PM `gpt-6.1-sol/max`；权限均 never/full。升档仅按 DELIVERY 原 thread 新 turn，当前目标和权限不变。

消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`。通信/首次核真实 thread、非空 turn、model/effort、权限、自有 Linux HOME/CODEX_HOME/config/认证（不输出 secret）、cwd/HEAD、独立列表可见性与启动 status，按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。仅操作本人/直属链，不修改工具/DB，不读其他 Role 未提交 diff、个人认证/记忆，不动 #1821 或共享/保全资源。首次真实 integration 用 checkpoint 给 PM；普通状态保存摘要，交付用 delivered 并自然 final。Worker 不读/管理/等待 Zcode。

## 真实公共 seam 与输入输出

同一个 caller-owned、已 migration Controller SQLite，已有 `storeclients.NewRepository(db, transactor).Get(ctx, clientID)` 与 `storetraffic.NewContributionRepository(db).GetClientLedger(ctx, clientID)`。

冻结新增公开服务：

```go
traffic.NewClientTrafficReader(clients PolicyClientReader, ledger ClientLedgerReader)
reader.GetClientTrafficAcrossNodes(ctx context.Context, clientID string) (ClientLedger, error)
```

复用现有两个小接口和 `ClientLedger`，不复制账本来源。先以原样精确 ID 调用 Client Get，真实不存在返回原 NotFound；成功后仅调用原 GetClientLedger。身份检查不把身份凭据传出。不按 Binding、policy、snapshot、90 秒或当前时间过滤，不重新求和或计算资格；读错误零整体并保 cause。repository 原单 SQL 已提交 usage/watermarks 视图保持；两次读取不另造事务/锁或跨读一致性机制。composition 复用现有同 DB 的 clientRepository/ledger；`Services.ClientTrafficReader` 注入该真实服务。

冻结 HTTP：`GET /api/v1/clients/{id}/traffic`，bodyless、无查询输入。REST 用 `encodeURIComponent(id)`、一次 GET、无 body/Content-Type；不 DecodeJSON。adapter `NewClientTrafficHandler` / `HandleGetClientTraffic` 只取 PathValue/context、调用上述 service、映射下面 response 并使用原 `common.WriteAPIResultContext`。success 200；common envelope 的非空 request_id/header 保持，错误沿原映射，不包成成功/零账本。空 ID 沿现 provider 的 INVALID_ARGUMENT；缺 Client 404 NOT_FOUND，未知 DB/解析失败 500 INTERNAL_ERROR，真实 unavailable 503 UNAVAILABLE，保原内部 cause。日志事件 `API_TRAFFIC_CLIENT_GET`，只记目标 ID/安全事实，不输出协议凭据、key、DB 内容。

```json
{
  "ok": true,
  "request_id": "existing-common-id",
  "data": {
    "client_id": "exact-id",
    "usage": {
      "lifetime_uplink": 9007199254740993,
      "lifetime_downlink": 2048,
      "cycle_uplink": 9007199254740993,
      "cycle_downlink": 2048,
      "received_at": "2026-10-04T00:00:00.123456789Z"
    },
    "watermarks": [{
      "node_id": "node-one",
      "uplink_high_watermark": 9007199254740993,
      "downlink_high_watermark": 2048,
      "source": "persisted_node_counters",
      "source_updated_at": "2026-10-03T23:59:00.123456789Z",
      "received_at": "2026-10-04T00:00:00.123456789Z"
    }]
  }
}
```

数字是非负 int64 原样 JSON integer，沿现 `lossless-json` / `DraftNumber`（number 或 LosslessNumber）解析 response.text；不得经 response.json/JS Number 损失字节精度，不新增 string wire alias。时间原样 UTC RFC3339Nano，不用网页请求时间替代。usage **始终有字段**，无 usage 行为 `null`；真实零行保持四个 0 与真实 received_at。watermarks **始终数组**，空为 `[]`，按原 NodeID 排序；零水位保留，usage=null 也展示它。每项全部六字段原样映射，不按当前 Binding 排除历史解绑节点。无 synced/enforced/applied/资格或虚构同步 DTO。

Web API `getClientTraffic(clientId): Promise<Result<ClientTraffic>>`；类型包含上述三层字段，byte 使用 DraftNumber，time 使用 string。REST 校验实收结构/真实 int64/time，复用现 envelope/errors；网络失败 `network/unreachable`、非法响应 `fetch/invalid_response`，后端保 code/request_id/details。unavailable 和显式 mock 实现仅兼容新 method 并诚实返回 unavailable，不造产品账本数据。

## 网页行为

新增 `ClientTrafficPanel` 放在同一 Clients 工作区，沿当前已读 identity.id，首次挂载读取、显式“刷新账本”一次读取；不增加 polling/自动重试/Push。独立 loading/error/账本 state，刷新不调用身份/Binding/B setter 或重挂现有编辑器，失败不清身份及其输入，也不显示旧值为本次成功。可保留旧账本时必须标明“上次成功读取”，不能改变任何已存时间。切换 Client 后旧响应和卸载后响应不能覆盖新目标。

分别显示全局 B 本周期和历史累计的上传/下载；每字节值同时给精确十进制 bytes 与易读 1024-based IEC 展示。易读计算用精确字符串/BigInt，最多两位小数；精确 bytes 是权威。显示 usage.received_at 为中心最后入账时间；无 usage 提示“尚无全局 B 用量记录”，真实零显示 0 bytes，不能统称暂无数据。

全部 watermarks 列出 Node ID、双方向已入账 lifetime、source、源记录更新时间和中心接收时间；无水位提示“尚无节点贡献记录”，零水位正常行。明确这是已入账历史贡献，不是每节点 B 周期或实时流量。显示“本次账本读取无法确认节点当前同步与执行状态”；不沿 B setter 旧收据推断当前状态。

保现创建/精确 Get/列表选择/完整 Binding/B 策略及编译导航。无 Node A 读取、reset/周期、CRUD/Profile、图表/时间序列/分页筛选、采集/F12/SSH 或业务/fallback 删除授权。

## Worker 精确允许路径

只允许下列本题必要改动；新文件使用以下名字，普通内部实现自主。其他文件、历史测试、store/schema/migration/shared contracts/node/deploy/Task/release/工具均只读。必要超路径先给 PM 逐文件理由，独立部分继续。

- `internal/controller/traffic/client_traffic.go`
- `internal/controller/traffic/client_traffic_test.go`
- `internal/controller/httpapi/traffic/client_traffic.go`
- `internal/controller/httpapi/traffic/client_traffic_test.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/client_traffic_integration_test.go`
- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `web/src/pages/ClientsPage.tsx`
- `web/src/features/traffic/ClientTrafficPanel.tsx`
- `web/src/api/ApiClient.ts`
- `web/src/api/types.ts`
- `web/src/api/index.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/tests/ClientsPage.component.test.mjs`
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/ClientTrafficPanel.component.test.mjs`
- 本 task 仅“执行与交付证据”段；不得改冻结正文。Worker 自己树 `.local/client-traffic-read-1827/` 可保存完整证据/临时工具，不提交。

PM 独占 README/PLAN、PM16 current、STATUS、必要 ARCHITECTURE、assignment 精确 catalog 源/镜像/边/API 行和 GitHub tracking/PR/合并；永久 ownership/ID/points 不变。Supervisor 指令 `pm1827-catalog-f02-supplement-v2` 已批准仅删除 C02-F02 的 CSV `called_by_or_actor` / MD `Caller / actor` 精确 C02-F40 token，其他字段不变；F40/edge按原授权修正。Worker不改 catalog。PM实际读回原位assignment v2，SHA256 `918c72035a462f789732ca9b54a63f71a395516a76f6510089bea2e619826ee1`。

## 最小证明与收口

Worker先验证最不确定的同库 BuildController→router→新 GET，然后页面接通。仅本题必要公共行为测试：真实 migrations/SQLite→合法 F11 双 Node 入账→service/HTTP，缺身份区别于已有空/零 usage/零水位，原来源/纳秒时间/大字节与历史解绑贡献完整，读取/重开不写账本或创建 policy/Binding。真实 closed DB/读取错误保 cause 和失败 envelope。零 usage 可由合法 schema 的明确 SQLite fixture 准备，不声称 reset 功能已交。

REST/component 隔离测试允许 fixtures，只证明 wire、int64、空/零、loading/error、迟到目标响应和刷新失败保编辑；不作为正式生产证明。router 只运行本 route/原注册与计数相关检查，新增 route count 29→30；web typecheck/build 和直接受影响测试即可。不重跑未改 Node/SSH/Core/enforcement、旧历史 fixture、全仓 test/lint/coverage。

PM独立核 fixed head 的 diff/allowed paths/真实链，親验真实 Controller/migrations/SQLite 与 production build 的嵌入 SPA：选 Client/显式刷新，F11 双 Node 原值，大字节，usage null 与实际零及空/零水位，缺 Client/真实读取或网络失败，迟到目标不覆盖、失败保持现 identity/Binding/B 输入，同库进程重开保持。输入来源是原真实 F11，不宣称重新证明采集/Core。必要值/截图/日志保存在 `.local`，证据不含 key 或 DB 内容输出。

Worker每个已验证内聚部分小步提交，给 commit、变更路径、命令/结果及反证，最终 delivered/natural final。PM独占原 Worker 返修、独立验收、原产品 PR 合并与 Issue/715、accept、natural final核对、精确archive读回、**完整 ignored 资源保全后**正常 clean worktree 回收及local/remote唯一head删除；不 force/clean 指定保全树。PM终包给Supervisor后 report delivered/natural final，PM自身验收/归档由Supervisor，不等待accept。

## Reference 与自主选择

PM已实际读 `/work/xui/reference_projects/xboard-20260912-4f48e61`，HEAD `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`：`app/Http/Routes/V1/UserRoute.php` 的 GET getSubscribe；`app/Http/Controllers/V1/User/UserController.php:131` 从中心 User 取 u/d；`app/Jobs/TrafficFetchJob.php:32` 独立 incrementEach 入账后才排资格检查。Xboard u/d→本片 Usage 双方向；XUI额外保独立 cycle/lifetime 与完整每Node来源水位。采用中心持久账本与读写分离；不采用商业 plan/倍率、Redis/job拓扑、reset side effect或将读取当节点执行。Worker也实际读这三个起点；不改共享 checkout，Git可用精确 `-c safe.directory=<该路径>` 只读核版本。

Zcode由PM按 [PM范围](../../../core/ZCODE_COLLABORATION.md#owningintegrating-pm)处理：本结果需新服务/DTO/HTTP/composition/UI共验，为当前主线必需，拆分冻结/验收成本高，无独立可丢弃产品包，不填队列、不等待；本轮 fresh 四公开标签 Issue/PR均无OPEN。以后有真实变化再核，不恢复accepted历史。

## 执行与交付证据

PM启动证据入口：assigned `.local/client-traffic-read-1827/startup-evidence.json`。真实 PM thread `01a102ca-2f46-7a62-b3a6-970e4649af57`、首 turn `01a102ca-3037-7bf2-a3f3-bb759e0ccda1`；Sol/max never/full，root 自有 HOME/CODEX_HOME/认证，CLI/App Server 0.160.0，独立可见，fresh main与基线同值。精确启动、产品与生命周期终态沿本Issue/PR和消息箱保存。

唯一Worker从合同 `31a5fbf8` 的干净detached已启动：thread `01a102d4-ea33-7a51-a862-d24d5ae00404`、首非空turn `01a102d4-eb28-7ab3-8f2c-f6163c87a671`，实际Sol/high never/full、rollout已存在、按assigned cwd的独立列表可见。create/status/list原结果保存PM `.local/client-traffic-read-1827/worker-created.json` 与 `worker-list.json`；本人启动回执和后续交付按Issue/消息箱记事实。

Worker 已实际取得合同 v2：owner `f593a2a3c3142f98cd07f93869666c2cc4c0d75f` → 本树 `80876f451bb481aeef77747641f649c0d21493b5`；README/task 原始 blob 分别 `3fec62b14f655dc81dda95a14c020c022b8f802c` / `5fc25136169947cfb06f4dd712c4aff800e0dae6`，消息箱 `pm1827-worker-contract-v2` 已 handled。首次自核的 thread/turn 与 PM 启动一致，实际 Sol/high never/full、root 自有 HOME `/root` / CODEX_HOME `/root/.codex`、config/auth 仅核存在与归属不输出秘密；独立列表可见。全局入口及指定产品/框架/六 Function 合同读取版本为原冻结 `31a5fbf8`；v2 仅取得指定两文档，不重载其他材料。

Worker 实际只读核 pinned Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 UserRoute / UserController.getSubscribe / TrafficFetchJob。采用中心持久累计与读写分离，不复制源码或商业 plan/倍率/Redis/reset/资格 side effect。

首个公共集成证明：新增真实身份检查服务 → 原 GetClientLedger → bodyless HTTP / common envelope，同一 BuildController DB/clientRepository/ledger 注入，router 30 routes。`TestBuildControllerClientTrafficRead` 从 production migrations/SQLite、真实身份创建和双 Node F11 入账开始，证明大字节 int64/来源/纳秒时间、独立 cycle/lifetime、无 Binding 的全部节点贡献、null/实际零 usage、空/零水位、缺 Client 404、closed DB/解析失败 500，query_only 读且账本不变、不建 policy/Binding、同库重开一致；真实 parse cause 保留。测试使用合法零 usage/独立 cycle fixture，仅证明读侧，不声称 reset。身份 ID `client / ledger` 由原 provider 原样存取；首尾空白沿现 Client provider INVALID_ARGUMENT，不更改其校验。

定向命令及结果（本树 `.local/client-traffic-read-1827/backend-*.log`）：

```sh
/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/app -run '^TestBuildControllerClientTrafficRead$'
/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/httpapi/traffic ./internal/controller/httpapi -run '^(TestClientTrafficHandlerProviderErrors|TestBuildRouter|TestBuildRouterClientGet)$'
```

均 PASS，无 SKIP。新 adapter 用真实 unavailable repository 证明 empty ID 400 / unavailable 503、原 request_id/header 和 writer cause；未跑旧 Node/SSH/Core/enforcement 或全仓矩阵。Web 接入与其验证继续原任务。

Web 已沿当前 Clients identity.id 接入独立 `ClientTrafficPanel`；生产 `getClientTraffic` 一次 encoded-ID bodyless GET，以 response.text/lossless-json 读取非负 int64 与 UTC 纳秒时间，沿原 backend error 保 code/request_id/details。DraftNumber 类型及 honest unavailable/mock 新方法齐备。展示全局周期/历史双方向、精确 bytes 与 BigInt IEC（最多两位小数）、全部水位/六字段来源时间、null 与真实零的独立提示；不使用请求时间，不按 Binding 过滤，不增加 polling/自动重试或任何写调用。面板开始刷新即清旧账本，失败只显示本次错误；request token 隔离目标/API 切换和卸载后的迟到响应。

Web 定向验证及结果（本树 `.local/client-traffic-read-1827/web-*.log`）：

```sh
node web/tests/restApiClient.contract.test.mjs
node web/tests/ClientsPage.component.test.mjs
node web/tests/ClientTrafficPanel.component.test.mjs
npm run --prefix web typecheck
npm run --prefix web build
```

全部 PASS，无 SKIP。REST 明确拒用 response.json、保 9007199254740993 和 int64 最大值、无 body/Content-Type/query、null/零/空集合、非法字节/结构/时间与错目标、backend 和 network 错误、mock/unavailable 诚实失败。面板公共交互证明大字节 IEC、全部历史/零水位、时间原样、刷新 loading/error、null/实际零、Client/API 切换与卸载迟到响应。ClientsPage 公共交互额外证明刷新账本只读该端点，失败不重读身份/B、不重挂编辑器，不清六字段/当前 Client/Binding Enabled/B quota-enabled-expiry。Web fixtures 仅证明 consumer；真实账本/HTTP 来源认前述 Go 集成，嵌入 SPA 的独立现场终验仍由 PM 完成。

依赖安装仅在 assigned `web/node_modules`，npm cache/logs 在 assigned `.local/client-traffic-read-1827`；`web/dist` production build 产物保留供 PM 使用/保全，不提交。JS `index-CFq8AU8c.js` SHA256 `95a4256cf4152c94d1d6b5c3c79c3794a90a6749295bcf860e9ce14321961fd1`；CSS `index-DIvLWquG.css` SHA256 `7b1fa4f5d78303127673fafb4d9f971cf46a0665ab4c5428ba25e92ddaf000e1`。

Worker 固定产品提交：HTTP/同库服务与最小证明 `f8f0fb504adf0ecf6be8c8d60ca8321f9fab41be`；REST/Clients consumer 与最小证明 `96617960b6e527ce52d0f9cc388db33ed32a53fd`，均在原 detached 树连续提交。以已授权 v2 文档集成 `80876f45` 为基线，实际变更 19/20 allowlist 路径（未需新增 service test），零超路径；task v2 在“执行与交付证据”之前正文与 owner `f593a2a3` 完全一致，README 仅原样集成 PM 文档提交。完整清单见 assigned `.local/client-traffic-read-1827/path-audit.json` / `delivery.json`；gofmt 检查与 `git diff --check` 通过。

本 Worker 实施结果已闭环到生产 composition/router/REST/Clients consumer 与 production Web build，无实现 blocker。剩余明确边界为完整持久同步/执行状态 provider、reset/自动周期/Node A 读取等原未授权产品；本面板明确无法确认节点当前同步执行，未冒充其已交。PM 独占 fixed-head 独立终验（含真实嵌入 SPA）、原唯一 PR #1828 集成/合并与 Issue、accept/archive 及 ignored 资源保全/clean 回收。Worker 按原合同 delivered 后自然 final，不等待上级或自行回收。

### PM 独立生产验收

Worker固定 `97a4a77a` 的18个产品blob与PM产品 `817546be`逐一相同，公共seam/diff/路径与冻结合同相符，无业务/fallback删除。PM实际运行本题三项Go顶层检查（同库生产HTTP、adapter错误/header/writer、原router计数30），新Panel公共交互、web build（含tsc）及官方Controller binary build，均PASS、无FAIL/SKIP。已验代码不变，仅整理文档后不重复产品测试。

PM自己的 `RunControllerMigrations→BuildController→LoadEmbeddedSPA→NewNetHTTPServer→StartController` 与同一SQLite/原F11/真实Chrome完成八项场景：双Node贡献与历史无Binding节点、大于2^53字节及IEC、cycle/history独立、原source和纳秒时间、null/真实零及空/零水位、后续真实F11增量显式刷新、真实404/非法DB时间500/common request_id、实际停服网络失败、刷新/失败保身份/Binding/B输入、迟到响应和同库进程重开。Chrome仅在Response阶段暂停/继续真实未修改200响应，不造HTTP成功或fixture provider。全部表logical hash在纯读及重开前后相同；源码不改存储/采集/同步/节点链。

正式证明输入由原Client/Node/Binding/Draft service与原F11合法snapshot准备；cycle/history差异和zero Usage是明确合法SQLite读fixture，不冒称reset已交。optional polling在独立harness未提供，原HTTP允许真实unavailable；未重新验SSH/Core/采集/enforcement。完整PM证据在assigned `.local/client-traffic-read-1827/acceptance.md`，截图/八项摘要/命令日志/产品blob/原Worker自然final见同目录。最低能力已证，最终merge/Issue/Worker accept/archive读回及完整ignored保全/normal clean回收事实见[#1827](https://github.com/wcyws/xui/issues/1827)和[唯一PR](https://github.com/wcyws/xui/pull/1828)，永久ownership不变。
