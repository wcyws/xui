# C23-F11 — 累计贡献事务入账 repository

[PM README](../README.md) · [Function #1395](https://github.com/wcyws/xui/issues/1395) · [PR #1396](https://github.com/wcyws/xui/pull/1396) · [tracking #715](https://github.com/wcyws/xui/issues/715) · [Review](https://github.com/wcyws/xui/issues/1393#issuecomment-5754501795) · 全局 #1393/#1394。

## 当前任务与启动

PM `01a0c1bb-fbe9-7df3-851f-55fac9f6a332`，assigned `/home/capi/.codex/worktrees/9f17/xui`，实核 Astra/medium、danger-full-access/never；capi 自有 HOME/CODEX_HOME/gh/sudo。唯一产品分支 `codex/pm10-c23-f11-contribution-ledger-1395`。main baseline `6df3be6282c72cc14f4f4be564ed636dde63d12b`；精确继承 Supervisor 三个纯文档提交 63378c60、78a29dab、db02008fa9c4132318cd76839d8684e73419ea28，已核无遗漏 main/无产品混入。

唯一Worker `01a0c1be-c922-7f23-a495-f76b3851e96d` 在assigned dd41实际Luna/max、danger-full-access/never，以capi自有HOME/CODEX_HOME/gh/sudo完成；固定提交 `eaa5cb528755cdbea4737f1de1712799d2f5b046` 已由PM集成为 `7f1e9cff712e9a3e9eccc910d855eb52540856f9`，七产品/测试文件一致。Worker最新turn `01a0c1be-cb8d-7962-bb74-7f42de18fcb2` 自然completed/error=null，PM原生归档并回核；无Active Worker、无替代任务。clean工作区于产品merge后定向回收，最终合并/资源事实见#715。双方已取得be23f140目录规则（PM ff403498、Worker bb5b8bb6），七全局文件一致，无正文越权。

唯一启动链：实际 cwd/docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE索引 → archive索引 → 本 Worker task route/current → fresh Role/Git/GitHub/catalog/代码。完整读 DELIVERY/GITHUB，Worker 不读/管理/等待 Zcode。模型与reasoning按[DELIVERY当前矩阵](../../../core/DELIVERY.md#role-模型与-session-生命周期)、完全访问/never，自有Linux用户HOME/CODEX_HOME/gh/token/sudo；PM核实际rollout。继续原任务时按当前矩阵核实际配置，不重复创建。工具/下载/cache放本项目内，不在/work父目录散放。

必须完整读正式 Review；相关历史按需读 [N05-F07](n05-f07-snapshot-traffic.md)、[C23-F03](c23-f03-client-policy-repository.md)、[PM09 C22-F03](../../PM09/workers/c22-f03-parse-node-snapshot.md)。旧任务禁止范围只约束旧片，不复活旧Role。current产品读两层A/B、迟报/reset与readiness，保留共享DTO/source/来源时间/身份分类。阶段性整理本任务 current/接口/证据；索引与领域README/catalog由PM维护。相关全局文档更新须fetch/read/精确取得并回执自己的HEAD；不自行编辑。冲突沿Worker→PM→Supervisor，普通技术先Reference自主择优；无业务删除授权。

保全 c002/锁/HEAD9dbd7b90、六 refs/pm17-preserve、旧PM17分支及 old-stack.bundle SHA256 c278e7ac33dd89e35eee698cc56ca3438dff6cbd2994ccc71e8a50521ffa3746；禁止广泛prune/旧stack merge、rebase、delete。共享/work/xui只由Supervisor写。

## 功能合同

复用同一 `TrafficContributionSnapshot`，只以 `NodeID + Clients.ScopeID` 为水位身份；逐方向 `max(lifetime - high_watermark, 0)` 入账，高水位不倒退。首次累计全额计入，两个node同Client汇总，重复/旧报不加，不按boot/revision/重绑分账。不用raw-reset ComputeDelta；node/inbound/outbound不再计B。

一个真实Controller SQLite事务共同提交本次所有水位与受影响Client的全局历史累计/独立B当前cycle；错误零结果、全不提交并保原cause。使用core.Transactor、既有repo风格和最少表。保存推进对应Source/逐行UpdatedAt，与中心received时间分开；`source_updated_at` 是该 node/client 水位最后一次推进所对应的原始行时间，重复/旧报不刷新；mixed-direction 仍逐方向独立取 max，不赋予统一采样含义。时间不作丢弃窗口，旧/解绑Client与缺node观察仍入账，不读取quota/enabled/expiry/当前绑定过滤。不创建Client/policy。Relay按producer已有分类，不猜前缀或扩业务。

Node CycleUsage不是B，迟报正新增计当前中心cycle，不按UpdatedAt回填。空Clients无用量写入。caller负责外层成功traffic段及真实目标/request匹配，其他段失败不否定独立成功traffic。只交repository，不实现reset、F12、同步器/限制发送、SSH/polling/HTTP/Agent/F04/history/applied；不能称完整F11/GlobalUsageUpdate，不计父Function3点。

## 精确允许路径

Worker 产品七路径：
- 新 `internal/controller/traffic/contributions.go`
- 新 `internal/controller/store/traffic/contributions.go`
- 新 `internal/controller/store/traffic/contributions_test.go`
- `migrations/controller/traffic/migrations.go` 只追加2012（fresh未占用），旧migration不改
- `internal/controller/app/migrations_test.go` 唯一跨owner测试特许，仅必要的2011末版/计数/完整表集/metadata断言同步；PM00永久owner不变，PM向#17持久交付，不开PM00任务。production app/migrations.go动态组合不改。
- `internal/controller/store/traffic/node_quota_test.go`：Supervisor 本轮新增的精确机械断言特许，仅同步2012导致的末版/升级列表/metadata期待，并运行既有 `TestRepositoryNodeQuotaRoundTripReplaceAndReopen` 一次；不改Node A业务语义，不扩测试矩阵。
- `internal/controller/store/traffic/client_policy_test.go`：同一精确机械断言特许，仅同步2012导致的末版/升级列表/metadata期待，并运行既有 `TestRepositoryClientPolicyRoundTripReplaceAndReopen` 一次；不改Client policy业务语义，不扩测试矩阵。

Worker 文档仅本文件。PM独占 README及其任务索引；FUNCTION_CONTRACTS.md、active_function_ownership.csv只C23-F11实现字段，保534 IDs/owner/points/原calls。除继承指定Supervisor纯文档提交外，禁止其他改动：go.mod/sum、shared DTO、Node/counters/PM09/parser/PM12/PM17/Agent/SSH/生产root等。

## Reference 与技术选择

PM已实际读取 cedar2025/Xboard @4f48e61a2cbc6db5338872b6bdb45ef954ec1256 的 app/Jobs/TrafficFetchJob.php、app/Services/UserService.php、app/Services/TrafficResetService.php；采用用户账本与资格同步分离、周期独立；拒绝其直接重复增量、三队列、商业倍率、cache/hooks/reset调度。高水位去重来自XUI现有产品裁决。Worker同样读固定源码，不只转述摘要。实际读XUI core.Transactor.WithTx、现A/B repo、traffic migrations、production app.RunControllerMigrations及其测试。API/字段/SQL普通选择自主择优，避免额外框架/防御/缓存/重试。

## 本轮 Worker 实现记录

本轮实际 assigned cwd 为 `/home/capi/.codex/worktrees/dd41/xui`，在 detached `bb5b8bb6540f9b37fbd6be33b0a4ccc3e3bd1c88`（精确取得 Supervisor `be23f140` 后的 `bb5b8bb6`）上完成；实际用户为 `capi`，使用自有 `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、已认证 `gh` 与可用 `sudo`。未创建分支、Issue、PR 或替代工作区。

实际接口：`storetraffic.NewContributionRepository(db)` 绑定 caller-owned Controller SQLite；`(*ContributionRepository).IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot) (controllertraffic.ContributionIngestResult, error)` 只消费 `Clients`，结果更新项携带正向 uplink/downlink delta 与提交后的 global lifetime/current-cycle totals。新产品 DTO 位于 `internal/controller/traffic/contributions.go`，明确这是 persistence slice，不冒充完整 `GlobalUsageUpdate` 或 eligibility。

2012 `create_client_contribution_ledger` 在同一 migration transaction 创建：`client_contribution_watermarks(node_id, client_id, uplink_high_watermark, downlink_high_watermark, source, source_updated_at, received_at, PRIMARY KEY(node_id, client_id))`，以及 `client_traffic_usage(client_id, lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at)`；repository 通过真实 `core.Transactor` 在一个事务内共同写两表。水位读取只取参与计算的两个方向，来源与两类时间仅在推进时写回。

生产链证明使用真实 Node SQLite 的 `MetaRepository(node.id)`、`CounterRepo`、N05-F07 `TrafficSnapshotter`，再由生产 `node/ipc/telemetry.NewSnapshotHandler` 生成完整 snapshot data，经既有 command envelope/registry 与 C22-F03 `ParseNodeSnapshot` 取得 `Traffic.Value` 后入账。2011 已存在的 Controller 库由既有 migration definitions 构建，production caller 只应用2012；重复、旧报、低于既有水位的另一方向、不同节点同 Client、缺 node/解绑 Client、rollback/reopen 均在本 Worker 主例中覆盖。

## 最小证明

在新repo测试内：生产Node SQLite迁移/Meta node.id/真实CounterRepo→N05-F07同DTO→Controller生产migration/repo；两node同Client、旧/解绑/缺node、四scope不重扣。补一条真实F08版本响应经生产parser将同一Traffic.Value送入repo，不重跑上游矩阵、不安装Core。

重复/旧/单方向增长/Controller重开重报精确不重加，Source/逐行UpdatedAt保真且>90秒仍计未入账量。预置不同cycle/lifetime证明新增只加当前cycle（不是reset API）。真实SQLite事务后一写失败，所有水位/用量旧值不变、原sqlite cause可检查；解除故障后同报只计一次。2011现库升级到2012、reopen幂等。

仅运行新repository定向测试和app两项迁移测试：`TestRunControllerMigrations_RegistersPersistedNodeDraftAndQuotaMigrations`、`TestRunControllerMigrations_RealCallerBoundaryIsIdempotentAcrossReopen`；若同文件其他旧版本断言必须机械同步，记录而不扩矩阵。gofmt/diff最小检查；不全仓test/lint/coverage。

实际 PASS：`/usr/local/go/bin/go test -count=1 -v ./internal/controller/store/traffic -run 'TestContributionRepository(IngestsRealNodeSnapshotsAndReopens|RollsBackWatermarkAndUsageOnWriteFailure)|TestRepository(NodeQuota|ClientPolicy)RoundTripReplaceAndReopen'`；`/usr/local/go/bin/go test -count=1 -v ./internal/controller/app -run '^TestRunControllerMigrations_(RegistersPersistedNodeDraftAndQuotaMigrations|RealCallerBoundaryIsIdempotentAcrossReopen)$'`；`/usr/local/go/bin/gofmt -w` 七个允许的 Go 路径与 `git diff --check`。运行测试0 SKIP；未运行：全仓 `go test ./...`、全仓 lint、coverage、Core 安装/上游全矩阵、SSH/polling/HTTP/Agent 链路，均超出本 repository slice。

Worker返回固定commit、精确路径、API/schema、Reference、命令/PASS/SKIP、未闭合目标；PM独立核固定版本后完成本文件/README/catalog/原PR证据与PM09 #805/PM00 #17交接。无workaround，无额外获准技术债。Zcode由PM自然核协议/四标签/Reserve，本片主线provider/schema/事务/traffic不可投。


## PM 独立验收与交接

[固定验收](https://github.com/wcyws/xui/pull/1396#issuecomment-5754634404)：PM在assigned9f17、Go1.25.0/linux-amd64运行以下命令，4个repository主例PASS（0.273s）、2个app主例PASS（0.092s），0 SKIP。GOCACHE/TMPDIR均在本项目`.local/pm10-c23-f11/`，无共享目录写入；新代码/SQL/schema/调用数据流逐项审阅，旧三测试只机械改迁移期待，gofmt及diff检查通过。

```sh
GOCACHE="$PWD/.local/pm10-c23-f11/gocache" TMPDIR="$PWD/.local/pm10-c23-f11/tmp" /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/store/traffic ./internal/controller/app -run '^(TestContributionRepository(IngestsRealNodeSnapshotsAndReopens|RollsBackWatermarkAndUsageOnWriteFailure)|TestRepository(NodeQuota|ClientPolicy)RoundTripReplaceAndReopen|TestRunControllerMigrations_(RegistersPersistedNodeDraftAndQuotaMigrations|RealCallerBoundaryIsIdempotentAcrossReopen))$'
```

shared全局150/120与node-a水位120/50、预置history1000/2000与cycle7/8后只加25/64、2020来源行入账、完整水位/时间reopen不变已验证。故障放在已有client成功SQL之后，后续client写入触发SQLite ABORT；全部旧值回滚，errors.As保*sqlite.Error，恢复重报只一次。2011现库生产升级仅2012、reopen零新增。F08的traffic来自真实Node持久来源，其他段为测试provider空值；不声称完整五源采集、Core或生产传输已闭合。

PM09在下次自然消费时接同一DTO/API并维护自己的README/F04/#805；latest/history/applied依赖不由本片实现。PM00 #17保留本次app测试特许的持久回执，永久ownership不变，production app/migrations.go原样动态组合。PM完成README/任务索引及两catalog的C23-F11实现字段，原calls C23-F12/actor C22-F04和534 IDs/owner/points保持，完整F11/3点不计。产品merge/final与资源终态只在#715/原PR记录，不伪造先验merge SHA。

持久owner回执：[PM09 #805](https://github.com/wcyws/xui/issues/805#issuecomment-5754647996)、[PM00 #17](https://github.com/wcyws/xui/issues/17#issuecomment-5754648141)。两处均准确标注固定验收/待本PR合并，未启动新owner任务。
