# PM00 C00-F04 正式Controller生产轮询组装

## 指派入口

Function Issue [#1456](https://github.com/wcyws/xui/issues/1456)，tracking [#17](https://github.com/wcyws/xui/issues/17)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。

PM `PM00-1456` 直接上级 `SUPERVISOR` / `01a0d368-8f6a-7f31-a34e-11b9db078c8b`；assigned cwd `/work/xui/.worktrees/pm00-production-polling`，唯一分支 `codex/pm00-c00-f04-production-polling`，源基线 `e9bdb6ddf6d9ef9195feb4f9528ab69d2d0765dc`。首次按 [docs/README](../../../README.md) 完整入口和 [PM route](../../../routes/PM_INDEX.md) 进入自己README；通信只用 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)。统一消息箱 `.local/role-mailbox/state.sqlite3` 位于共享 `/work/xui`，工具入口 `/work/xui/tools/role-mailbox/role-mailbox`。

## 冻结范围

Owner PM00；主 Function C00-F04，直接消费 C00-F05/C00-F06 与已合并 C22-F01/F02；本项为不可再拆的生产组装/调用与取消闭环，不增加 Function IDs/points。Tracking #17；用户主线 #1403。Supervisor已读PM09 #805最终包及#17评论5814085755、现行PRODUCT/catalog/PM00及PM09合同、真实app/main/SSH资源归属；无架构未决，不设Reviewer审批。

目标：用户启动正式cmd/xpanel-controller后，自动沿已交付30秒调度拉取持久Node贡献并进入同一ControllerDB现F11。保持原HTTP/API/SPA、独立persisted SummaryReader与取消/资源归属。

输入/依赖：caller-owned同一已迁移ControllerDB（含真实2012）、现SecretCodec与持久Node/加密凭据/hostkey；复用BuildController已拥有的同一SSH ConnectionManager及Node repository。实际provider为telemetry.NewNodePollingScheduler(nodes.NodeLister,*NodeSnapshotPoller)、NewNodeSnapshotPoller(manager,NewNodeSnapshotStore(storetraffic.NewContributionRepository(db)))。生产入口显式取得真实scheduler，经现StartController以同一child context启动。BuildController不得开始poll或打开/迁移/关闭DB；现有显式scheduler注入和缺失/typed-nil/失败时HTTP照常启动的合同保留，不新建配置或另一个SSH pool。具体最小生产constructor/接法由PM读Reference与源码后自主冻结，先落Worker任务再实现；普通接口细节无需升级用户。

输出/错误：生产调度首次同步全集List保cause；成功仅后台开始，非首轮完成/ready/applied。固定30秒、重读全集、串行、单节点失败继续、runtime原cause诊断仍由现C22-F01负责，不重写。同步poll初始化失败APP_COMPONENT_UNAVAILABLE/component=node_polling保原cause且listener继续；HTTP退出/硬失败/原ctx取消驱动同一childCtx取消及既有SSH关闭，DB仍由command在返回后关闭。不得扩大为stop handle/通用lifecycle框架；不删既有业务fallback。

基线：本次启动文档PR #1455 merge后的main；创建PM前记录精确SHA。唯一产品分支codex/pm00-c00-f04-production-polling，PM树/work/xui/.worktrees/pm00-production-polling；Worker由PM分配detached树，不另建实现分支/PR。

唯一Worker精确产品允许路径：`cmd/xpanel-controller/main.go`、`cmd/xpanel-controller/production_polling_integration_test.go`、`internal/controller/app/controller.go`、`internal/controller/app/production_polling.go`、`internal/controller/app/start_controller.go`。另只可改本任务文件记录自己的实现与验证。现有 `main_test.go`、`controller_test.go`、`start_controller_test.go` 只读并定向运行；无须改上游provider/helper。仅生产组装及取消先于owned SSH关闭的必要变化；不修改telemetry、sshtransport、nodes/traffic provider、Agent、router、go.mod、migrations或其他业务。若证据表明确需扩大精确路径，先报PM收窄裁定，不能自行扩张。

PM独占文档：docs/pm/PM00/README.md、新workers/c00-f04-production-node-polling.md及原controller-runnable-config-startup-contract-640.md的当前生产注入/资源语义；旧证据保留、旧暂停清理。授权同步docs/pm/PM09/README.md中生产nil/PM00接入状态的准确消费说明，保留全部provider语义与独立未完成边界；不改其历史任务证据。授权catalog CSV仅C00-F04 input/output/responsibility/state_contract/test、C00-F05/F06 state_contract/test、C22-F01/F02 responsibility/state_contract中的生产消费事实；MD仅对应五节同义字段。全部534 IDs/owner/points/calls/callers、edges/API保持；无跨层新直边。Worker仅本任务文件，README/tracking/catalog由PM。

最小完成证据：PM exact head独立验证正式command runController（真实生产build入口，而非测试手工另装scheduler）→同库迁移Node/加密凭据/hostkey→同一SSH manager→实际隔离Agent/CLI→F01/F02/F03/F04/F11→F05/F07正B与水位；至少真实默认周期再执行且重复不重计。证明HTTP/SPA可服务，缺/失败poll不阻断HTTP、SummaryReader不伪造ready；退出取消及owned SSH关闭、caller DB边界以现有定向测试与必要集成证据覆盖。真实SSH server执行CLI，不手造snapshot JSON；可以复用现存测试准备方式但不改上游provider/helper。宿主canonical config不动，不将显式准备环境称为VPS自动部署或实时Core采集。定向检查足够，不重跑上游全矩阵或全仓。

Reference起点：`/work/xui/reference_projects/remnawave__backend@b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/scheduler/scheduler.module.ts`、`src/scheduler/enqueue/record-nodes-usage/record-nodes-usage.task.ts`，本机 `/usr/local/go/src/context/context.go`，及现有 `internal/controller/sshtransport/{manager,run}.go` 生命周期源码；采用明确模块装配、原context和周期职责分离，不采用queue/Redis/online过滤/倍率。PM已逐文件实读，Worker实现前须自行实读并记录采用/拒绝。

不做：Agent周期/maps、完整F01/F02/F04/events/offline/latest/history/applied/readiness、资格F12/限制执行、Bootstrap/发布、HTTP新增API/UI。无新增未完成债；既有未完成子链照实保留。PM独占Worker验收/产品合并/生命周期；向#805/#715/#38公开短交接，Supervisor只核PM最终包。Zcode none：composition/polling/lifecycle不可投；自然点fresh核四队列与相关Reserve触发条件。

## Worker冻结与证据

PM在派遣前已核真实 `BuildController`、`runController`、`StartController`、`ConnectionManager.Run/Close`、C01-F10与C22-F01/F02/F04/F11源码及上述Reference。冻结最小接法如下；这是C00-F04与现C00-F05/F06不可拆的生产组装，不能把测试自行装配scheduler当作正式command已接通：

```go
func NewProductionNodePollingScheduler(controller *Controller, db *sql.DB) NodePollingScheduler
```

- `BuildController`仅把其**现有**`nodeRepository`和`connectionManager`保留在返回的Controller；不开始poll、不开/迁/关DB，不新建SSH pool。该constructor在BuildController成功后用这两个对象及同一已迁移caller-owned `db` 构造`storetraffic.NewContributionRepository(db)`→`telemetry.NewNodeSnapshotStore`→`NewNodeSnapshotPoller`→`NewNodePollingScheduler`，只返回真实scheduler，不启动它、不持有另一个资源生命周期。`runController`保留已有secret/SPA/DB/migration/server/独立persisted SummaryReader顺序，在BuildController后**显式赋值**`controller.NodePollingScheduler`为此constructor的结果，然后只经现`StartController(ctx, controller)`启动。既有`Dependencies.NodePollingScheduler`显式注入及nil/typed-nil行为保留。
- `StartController`沿现有唯一childCtx启动scheduler与HTTP，保同步List错误的`APP_COMPONENT_UNAVAILABLE/component=node_polling`诊断并继续listener；关闭顺序须先取消childCtx，再关其创建的SSH manager。命令仍在StartController返回后关自己的DB；不加stop handle、等待框架或新配置。生产constructor无外部可变输入，不加低概率nil兜底。
- 新命令级集成测试必须实际调用`runController`，在同一临时ControllerDB完成真实2012迁移、持久Node、加密Credential与自动记录/验证hostkey，使用真实生产constructor及BuildController的同一SSH manager，以隔离`xnode-agent`与`xnode snapshot --json`经认证SSH执行，观测现F11后由F05/F07读回正B及节点水位。至少两个按ID排序的持久Node：先轮询有正贡献的Node，再轮询后继Node。现C22-F01串行执行`PollNode`，因此**第二次默认30秒轮次中后继Node的真实SSH exec开始**，是前一个Node的F04/F11调用已返回的完成屏障；再等后继CLI完成并核前一Node无poll失败诊断，才读F05/F07确认重复累计未增加B、水位/ReceivedAt不刷新。仅前一Node的SSH exec完成或固定sleep不足以证明其F11已完成。取消原runController context后等完整下一周期无新exec。SSH test server执行实际CLI，不手造snapshot JSON；可参考现`poll_node_snapshot_integration_test.go`与`schedule_node_polling_integration_test.go`准备方式，但这些上游文件只读。
- 同一证据核真实production SPA/HTTP可服务、F11成功仍不伪造三字段Dashboard ready；真实C01-F10同步List失败时`APP_COMPONENT_UNAVAILABLE`保cause且HTTP/SPA继续；现有定向app/command测试核显式nil/typed-nil注入、listener硬失败、cancel/owned SSH与caller DB边界。用真实`web/build-production.sh`生成ignored SPA staging并确认本次定向集成0 SKIP，随后清理生成产物；不把没跑的skip或手动另装scheduler称作命令证据。只跑改动边定向验证、gofmt/diff-check，不重跑上游全矩阵。

Worker由PM分配项目内干净detached树 `/work/xui/.worktrees/worker-pm00-c00-f04-1456`，从包含本冻结与最新main `9f43b1217ff22a04e7d8d781236d01a828782e7b`的提交启动；实际HEAD、thread/非空turn/config/list和后续文档版本在启动后补记。Worker只向`PM00-1456`报告fixed commit、精确路径、定向PASS/SKIP、Reference与剩余边界；PM独立exact-head验收、合并、#17与跨owner交接、生命周期收口。此处不以预建task代表Worker已启动。

## Worker 实作与验证记录

- 正式 `WORKER-PM00-1456-R2` / thread `01a0d373-95e6-7331-9de7-368c2750ca03` 的非空 turn `01a0d373-9753-7990-804c-afde8c7f04b8` 实核 `gpt-6-sol/high`、`danger-full-access/never`、`capi` 自有 HOME/CODEX_HOME、gh `wcyws`、App Server 原生 `thread/list` 可见；启动工作树干净 detached `2abb96aa6cdddb99c3a82a16b604c78b593c7120`。按 PM 消息箱先后 fetch、完整实读并在保全未提交产品改动下实际 fast-forward 集成仅 PM00 README 的 `f795196b5bc6d7d979eb474990dd56c8125321eb` 和 `8b8917673bcdf73e932cb955d905d7ace32b87a0`；两次均 handled 回执，task 冻结未变。
- 实作仅五个允许产品文件：`BuildController` 在返回的 `Controller` 留住已有 Node repository 和 SSH manager；`NewProductionNodePollingScheduler(controller, db)` 用同一已迁移 caller DB 的现 F11 repository 组装 telemetry store、poller、scheduler，只返回真实 scheduler；正式 `runController` 在 `BuildController` 后显式赋值，现 `StartController` 以同一 child context 启动。退出 defer 顺序改为先 cancel child context、后关闭 owned SSH；命令返回后仍由原 defer 关闭自己的 DB。显式 scheduler 注入与 nil/typed nil、同步启动失败不阻断 HTTP 均保留；未改 provider/helper/router/Agent/migration。
- 新命令级集成直接执行 `runController`：真实 Controller migration `applied_count=12/current_version=2012`、持久加密 Credential、真实 Node repository `List` 核按 ID 排序的两个 Node、两套隔离实际 `xnode-agent` 和 `xnode` CLI，经认证 SSH `xnode snapshot --json` 与自动持久 host key，进入现 F02/F03/F04/F11；同库 F05/F07 读回 disabled 绑定的正 B：lifetime/current uplink `18014398509481986`、downlink `46`，每 Node 水位 `9007199254740993/23`。首轮立即发生；默认第二个 30 秒轮次中后继 Node 的真实 SSH exec 开始作为前一 Node F04/F11 已返回的串行屏障，再等后继 CLI 完成，核无 `NODE_POLL_SCHEDULE` poll 失败，前一 Node F05/F07 水位及 B 双方向/`ReceivedAt` 不变。取消原 ctx 后等 `31s`，两 Node exec 各停在 `2`。真实生产 SPA root/HTTP 可服务；贡献入账后缺三字段 Snapshot 的 Dashboard 仍 `UNAVAILABLE`；另以持久 Node 时间字段错误证明首次 C01-F10 List cause 留在 `APP_COMPONENT_UNAVAILABLE/component=node_polling` 且 HTTP/SPA 继续。
- 定向验证：`PATH=/usr/local/go/bin:$PATH web/build-production.sh` PASS，真实 ignored SPA staging 已按生成文件逐项清理；`/usr/local/go/bin/go test ./cmd/xpanel-controller ./internal/controller/app -run '^Test(RunControllerProductionPolling|StartController)' -count=1 -timeout=3m -v` 为命令 2、app 6 个顶层 PASS、0 SKIP（命令包 `64.212s`）；随后只补 Node List 顺序断言，同脚本重建真实 SPA 后定向 `go test ./cmd/xpanel-controller -run '^TestRunControllerProductionPollingRealAgentCLI$' -count=1 -timeout=3m -v` 再 PASS、0 SKIP（`64.661s`）。`/usr/local/go/bin/go test ./cmd/xpanel-controller ./internal/controller/app -run '^Test(RunControllerServesPersistedDashboardSummaryFromProductionComposition|BuildController$)' -count=1 -timeout=2m -v` 为 2 个顶层 PASS、0 SKIP，证实已有可信 persisted Snapshot 仍独立返回 ready、显式 nil/typed nil 注入保持。现有 app 定向用例证明 listener 硬失败保 cause 与 child ctx 取消、owned SSH 关闭；源码 `runController` 的 DB defer 保 caller/command 归属。`gofmt` 与 `git diff --check` PASS；PM 在 exact head 独立终验。
- Reference 实读 `/work/xui/reference_projects/remnawave__backend` 固定 `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/scheduler/scheduler.module.ts`、`src/scheduler/enqueue/record-nodes-usage/record-nodes-usage.task.ts`，本机 `/usr/local/go/src/context/context.go`，以及 `internal/controller/sshtransport/manager.go`、`run.go`。采用显式 composition、原 context/取消与已有周期职责分离；不采用外部 queue/Redis、online 过滤、倍率。仅交付正式 Controller 的已持久贡献轮询入口；Agent 周期/maps、VPS 自动部署、完整 F01/F02/F04/latest/history/applied/readiness、资格/限制及发布仍是各自后继，无新增未完成债。

## PM 固定产品验收

PM 实读 Worker fixed `969403033656584886579bbde246f473313b6baa` 的五个授权产品文件和本任务差异，并在该精确产品 head 独立完成 `web/build-production.sh`、定向 `Test(RunControllerProductionPolling|StartController)`（命令 2 项、app 6 项 PASS，0 SKIP，命令包 64.481s）、`Test(RunControllerServesPersistedDashboardSummaryFromProductionComposition|BuildController)`（各包 1 项 PASS，0 SKIP）；五个产品文件 `gofmt -l` 空且 `git diff --check` PASS。真实命令用例的第二周期后继 Node SSH exec 已开始，结合 C22-F01 串行 `PollNode` 和无 `NODE_POLL_SCHEDULE` 失败，证明前一 Node F04/F11 已返回；随后 F05 双向 B、前一 Node 水位含 `ReceivedAt` 及 F07 booked 水位均与首轮相等。仅前一 Node CLI 完成或固定 sleep 未用作 F11 完成证据。原 ctx 取消后的完整 31 秒无新 exec；首次持久 Node List 失败保 cause 且 HTTP/SPA 继续，Dashboard 持久可信性独立。验收记录及测试日志保存在 `/work/xui/.local/pm00-c00-f04-1456/`，正式公开证据随唯一产品 PR #1459；Worker 消息箱交付 66 已由 PM accepted。
