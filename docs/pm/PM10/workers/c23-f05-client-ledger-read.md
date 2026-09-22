# C23-F05 持久 Client B 账本读取 repository

## 交付范围

PM10 [#715](https://github.com/wcyws/xui/issues/715)，唯一 Function [#1399](https://github.com/wcyws/xui/issues/1399) / [PR #1400](https://github.com/wcyws/xui/pull/1400)，协调 [#1397](https://github.com/wcyws/xui/issues/1397)。产品基线 `8ad24b7722b20922ca9a69a31f05db73a9d0a955`；唯一分支 `codex/pm10-c23-f05-client-ledger-read-1399`。本片只交付可调用 repository；完整 C23-F05/3点尚未完成。

准确范围：[本次Review](https://github.com/wcyws/xui/issues/1397#issuecomment-5754754587)。必要历史仅[入账边界](https://github.com/wcyws/xui/issues/1393#issuecomment-5754501795)、[#1396](https://github.com/wcyws/xui/pull/1396)、[前次最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5754676412)，旧Role已结束，不恢复。

## 最小接口

复用 `storetraffic.NewContributionRepository(db).GetClientLedger(ctx, clientID)`，返回 `(controllertraffic.ClientLedger,error)`。caller拥有DB打开/迁移/关闭。

- `ClientLedger`：ClientID、可空 `Usage *ClientLedgerUsage`、正常非nil的 `Watermarks []ClientLedgerWatermark`。
- Usage：LifetimeUplink/LifetimeDownlink、CycleUplink/CycleDownlink、ReceivedAt，原值映射2012 usage。
- Watermark：NodeID、UplinkHighWatermark/DownlinkHighWatermark、Source、SourceUpdatedAt、ReceivedAt，按NodeID排序。
- 两表一次SQL查询取得同一已提交SQLite视图。只读取指定client；无绑定/policy/资格/90秒过滤，不读latest、不重计、不写任何状态或时间。
- Usage=nil表示无usage记录，仍保留首次零累计产生的水位；真实零usage与缺行不同。完全空返回ClientID、nil usage和空集合，不判断Client存在，不建Client/policy/usage，不伪造ReceivedAt。
- 真实ctx/DB/时间解析错误零整体结果，保留cause。水位是已入账lifetime，不是节点B周期分摊，不含synced/enforced/applied字段。

## Allowlist与文档责任

Worker只新增三个产品/测试文件及维护本task：

- `internal/controller/traffic/client_ledger.go`
- `internal/controller/store/traffic/client_ledger.go`
- `internal/controller/store/traffic/client_ledger_test.go`
- `docs/pm/PM10/workers/c23-f05-client-ledger-read.md`

PM独占 `docs/pm/PM10/README.md`、`docs/catalog/FUNCTION_CONTRACTS.md`、`docs/catalog/active_function_ownership.csv`。Catalog仅C23-F05的子片/API/路径/限制，534 IDs/owner/points/calls/caller不变。

Supervisor六全局文件只精确取得：`docs/archive/2026-09-21_USER_LEDGER_CONTINUATION.md`、`docs/archive/README.md`、`docs/core/STATUS.md`、`docs/user/SUPERVISOR_REMINDER.md`、`docs/user/USER_DIALOGUE.md`、`docs/user/USER_REQUIREMENTS.md`。owner版本 `a8d0adc6dcf67a4d45419bc5c0e1ceb148a5a6cd` → PM集成 `e1a5cb02c330926688b93c0759329f530ca046ce`，六blob一致；Worker dde299d5已取得并由PM核回执。相关更新即时发布/fetch/read/集成/回执；冲突保全并Worker→PM→Supervisor，不能改owner正文。

禁止现contributions.go/旧测试、migration/app/go.mod/shared DTO、Node/SSH和其他PM路径；无业务代码删除授权。HTTP/UI/Agent/scheduler/config writer/SSH/polling/store、PM07 applied、PM04绑定provider、F12资格/持久执行回报仍后继，不用nil/noop/default policy补链。PM10唯一traffic DTO/B ownership、PM12证书DTO和PEM/最近结果、五源非原子与ok非ready保持。

Worker阶段性整理本task的current/实际链路/验证/遗留，完成后保留真实API和证据，移除失效派遣状态；领域索引由PM同步，必要历史仅链接，不堆旧指令。按 docs/README.md 唯一启动链，Worker route就是本task；不展开全部docs/catalog。Worker不读/管理/等待Zcode。

## Reference

实际固定源码 `/work/xui/reference_projects/xboard-20260912-4f48e61` @ `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`：`app/Jobs/TrafficFetchJob.php`、`app/Services/UserService.php` getUserTrafficInfo/availability、`app/Models/User.php` isActive/getTotalUsedTraffic/getRemainingTraffic、`app/Http/Controllers/V1/User/UserController.php` getSubscribe。PM和Worker均已实际读同一源码。采用唯一持久来源与用量/资格分工；拒绝读取触发checkAndReset、缺行补0、plan/商业条件、Redis队列。不得重开Reference工程；普通SQL/Go实现自主择优。

## 最小验证与完成证据

`/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/store/traffic -run '^TestContributionRepositoryGetClientLedger'`

- production Controller migrations→真实Ingest→Get：双node同Client/其他Client隔离，各方向水位/Source/纳秒时间、history/current cycle不同；重复/旧报和reopen读回一致。
- 一条真实Node SQLite/Meta/CounterRepo→N05-F07来源即可；不重跑Core/F08/parser上游。测试SQL预置不同cycle/history仅证明读侧，不宣称reset API。
- 完全空、首次零累计水位且无usage、真实零usage三种；未绑定/无policy/旧时间仍保留。
- query_only下可读，前后两表完整值/纳秒时间不变；真实DB或ctx错误零整体并保cause，解析失败若涉及须保原cause。
- 只跑新方法必要测试，不全仓test/lint/coverage或新并发矩阵。项目资料/cache只在assigned树或/work/xui内。

Worker提交固定head和实际结果供PM独立验收，PM原PR合并、关闭Issue并自然归档Worker/回收干净树。PM自身生命周期由Supervisor负责。

## 固定实现证据

本轮 Worker 已在 assigned `/home/capi/.codex/worktrees/8044/xui` 以 capi 自有 `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、GH `wcyws` 认证和可用 `sudo -n` 工作；实际模型 Luna/max、danger-full-access/never。代码从 `8ad24b77` fresh fetch 后切到冻结 detached `dde299d5`。Supervisor 六个全局 blob 已从 owner `a8d0adc6dcf67a4d45419bc5c0e1ceb148a5a6cd` 经 PM 集成 `e1a5cb02c330926688b93c0759329f530ca046ce` 精确取得且逐路径一致；PM owner README `f88d60d67865732d2b903332aee705f0c8d06cc2` 已按授权 cherry-pick 为 Worker 文档提交 `cf6e935e`，未改正文，后续产品提交不重复携带。

已实际读取 pinned Xboard `/work/xui/reference_projects/xboard-20260912-4f48e61`，HEAD `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`：`TrafficFetchJob.php` 的持久用量与资格队列分离，`UserService.php` 的 `getUserTrafficInfo` 会触发 reset，`User.php` 的用量/资格方法分离，`UserController.php` 的订阅读取持久 u/d。采用唯一持久来源与资格分工；拒绝读取触发 reset、缺行补 0、商业 plan/倍率、队列或 Redis 机制。

实现链路已闭合为：生产 `RunControllerMigrations`（既有 2012 两表）→既有 `NewContributionRepository(db).IngestClientContributions` 写入→新增 `GetClientLedger(ctx, clientID)` 单条 CTE/LEFT JOIN 查询→`controllertraffic.ClientLedger`。新方法只读取目标 Client 的 usage 与全部 watermark，同一 SQL 视图保留 `Usage=nil` 与实际零 usage 的区别，并按 `NodeID` 返回稳定顺序；不访问 policy、binding、Client 表、latest/readiness，不写状态、不刷新时间、不触发 ingest/reset/资格。

本轮仅新增 allowlist 内三项产品/测试文件和本 task；没有修改现有 `contributions.go`/旧测试、migration/app、shared DTO、Node、其他 PM 路径或业务代码。新增 API 不含同步、enforcement、applied、资格或节点 B 周期分摊字段；完整 C23-F05/3 点、F12 计算与绑定/provider、节点持久执行回报及生产调度/HTTP/UI/Agent 仍后继。

定向验证命令：

```sh
/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/store/traffic -run '^TestContributionRepositoryGetClientLedger'
```

结果：`TestContributionRepositoryGetClientLedger` 与 `TestContributionRepositoryGetClientLedgerErrors` PASS，包 PASS，约 `0.056s`，无 SKIP。主例实际证明双 Node 同 Client 与其他 Client 隔离、预置 lifetime/current cycle、旧/重复入账后读回、水位 Source/SourceUpdatedAt/ReceivedAt 和纳秒时间、首次零累计 watermark 无 usage、真实零 usage、完全空、query-only 前后两表不变及 Controller DB reopen；错误例证明 canceled context、真实 closed DB 和时间解析失败均返回零整体并保留 cause。PM负责在原 PR 固定 head 上独立复核、验收、合并和生命周期收口。

## 一次返修与独立验收（2026-09-22）

独立审阅发现 Client ID 合同只要求非空；2012 schema 与既有 Ingest 均原样保留首尾空格，因此 Get 读侧不再做 `TrimSpace` 归一化/拒绝，只保留空字符串无效约束。同步移除 2012 `NOT NULL` 已保证字段对应的两处分支防御；usage 存在由 `Usage == nil` 判断，watermark 存在由 LEFT JOIN 的 `node_id` 判断。

主例的其他 Client 已改为 `" client-other "`，由真实 Node SQLite/Meta/CounterRepo→N05-F07 snapshot→既有 Ingest→`GetClientLedger` 验证原样 ID、历史时间和隔离读取。PM已将原产品12901b3a与返修381e1654集成为验收固定93491722；本返修不改变完整 F05、F12 或任何下游合同。

本返修按上方定向命令验证通过：`TestContributionRepositoryGetClientLedger` 与 `TestContributionRepositoryGetClientLedgerErrors` 均 PASS，包 PASS，约 `0.069s`，无 SKIP。


PM固定 `93491722e1979a24570b6525aeeed46816505ff7` 已通过[独立验收](https://github.com/wcyws/xui/pull/1400#issuecomment-5770360685)：相同定向命令，项目内 `GOCACHE=$PWD/.local/pm10-c23-f05/gocache` 与 `TMPDIR=$PWD/.local/pm10-c23-f05/tmp`，Go1.25.0，2 PASS/0 SKIP/0.161s。三个产品/测试blob与Worker381e1654一致（DTO e56e8a8f、repository2f975632、test a5b278d3）。未运行全仓test/lint或重做Core/F08；没有额外产品缺口或临时变通。完整F05及下游链仍未交，不能据repository验收宣称端到端完成。

最新全局owner `c9bea2774161260d67d60a0f2663ddfa5bb940dd` → PM `7349c81087f1c0216a4efe97b1e2620ca23f7d84` → Worker `5c287a6e` 六blob一致；领域README/catalog `8e2beb94` → Worker `a88728b7`三blob一致，PM均现场核实。用户本轮结束后手动交接；原任务继续收口，无新派遣或替代Role。最终merge/Worker自然归档及分支/干净树回收由[#715最终回执](https://github.com/wcyws/xui/issues/715)记录，PM自身由Supervisor管理。
