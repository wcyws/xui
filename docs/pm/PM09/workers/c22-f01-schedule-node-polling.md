# PM09 C22-F01：已持久节点贡献默认 30 秒定时拉取子片

## 冻结任务与 Role

- 唯一 Function Issue [#1447](https://github.com/wcyws/xui/issues/1447)，PM09 tracking [#805](https://github.com/wcyws/xui/issues/805)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。直接上级 `PM09-1447` / thread `01a0d345-b650-7d63-b85e-423c3072129b`；其上级 `SUPERVISOR` / thread `01a0d311-ebc5-7f92-a38c-b342a8a4e693`。唯一产品分支 `codex/pm09-c22-f01-schedule-1447`，冻结源基线 `9853227734376c546e25528f4344108956d3c7f0`，已实际集成 Supervisor 仅 STATUS 提交 `6884661defcbe1eca893367ec9b84064c4221c00`。Worker 使用 PM 分配的 `/work/xui/.worktrees/worker-pm09-c22-f01-1447`，从本 task 的已发布冻结提交 detached 启动；不建第二产品分支或 PR。
- 这是 C22-F01 的**已持久贡献定时拉取**子片，不计完整 C22-F01 的 3 点。冻结输入输出及未完成边界以 #1447 完整 body 为准；本 task 供唯一 Worker 执行。先按 [docs/README](../../../README.md) 唯一链读取 USER_REQUIREMENTS、DELIVERY，再以本文件为 Worker route。适用产品语义见 [PRODUCT](../../../core/PRODUCT.md) 的 Controller 运行、中心保存与节点应用、两层流量、清零、Dashboard readiness 和 Agent 配置；依赖方向见 [ARCHITECTURE](../../../core/ARCHITECTURE.md)。直接合同为 catalog C22-F01/F02/F03/F04、C01-F10、C00-F05、C23-F11。
- 正式 Worker 为独立持久 App Server Session，[DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、`danger-full-access/never`，使用 capi 自有 `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、gh=wcyws 和 sudo。本人消息箱 `WORKER-PM09-1447`，直接上级 `PM09-1447`；统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享 `/work/xui/.local/role-mailbox/state.sqlite3`，按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 首次 report status、指令回执与最终 delivered。创建后 PM 在本节记录实际 thread/turn、配置、cwd/HEAD 和列表回执。Worker 不读、不管理、不等待 Zcode。

## 输入、输出与主链

唯一新增生产 API 位于 Linux `internal/controller/telemetry`：

```go
func NewNodePollingScheduler(source nodes.NodeLister, poller *NodeSnapshotPoller) *NodePollingScheduler
func (s *NodePollingScheduler) ScheduleNodePolling(ctx context.Context) error
```

- `source` 是现成 `nodes.NodeLister`，实际 `storenodes.Repository.List(ctx, nodes.NodeFilter{})` 从同一已迁移 Controller DB 按 ID 读取**全部**持久 Node；`NodeFilter` 当前为空结构。`poller` 是现成 `NewNodeSnapshotPoller(*sshtransport.ConnectionManager, NewNodeSnapshotStore(storetraffic.NewContributionRepository(db)))`。调用方拥有非 nil context、DB、SSH manager、F11 和所有资源生命周期。Scheduler 不新建 DB/provider/配置或 stop handle。
- 启动时检查必需依赖与 context；已取消 context 返回可追溯原 `ctx.Err()` 的 error 且不启动。同步真实调用一次 `source.List(ctx, nodes.NodeFilter{})` 取得首轮全集；失败返回保留原 cause 的 error，不启动后台任务。成功注册后台任务并返回 nil，首轮**立即异步**依次 poll 此列表；空全集可启动但不推导 ready。nil 只表示后台开始，不表示首轮完成、节点在线、fresh、ready 或 applied。
- 首轮之后固定每 30 秒重新 List 全部持久 Node，以原 ctx 和每个原 `Node.ID` 依次各调用一次现 `PollNode`。轮次不重叠；不得按 enabled、绑定、policy、资格或 90 秒 readiness 过滤已经发生的累计。List 失败时本轮无可用全集，不 poll，也不伪作空成功；下个正常周期重新 List。单节点失败继续余下节点。原 ctx 取消后停 ticker 与后续 List/poll；在途 provider 沿原 ctx 取消，正常取消不伪报节点离线。
- 运行 List/poll 失败用现有 `slog.ErrorContext` 路径：稳定 event `NODE_POLL_SCHEDULE`，`phase=list` 或 `phase=poll`，poll 另带 `node_id`，`cause` 保留原 error 对象。不可记录凭据、raw 响应或完整 Node。同步启动错误由 PM00 现有 `APP_COMPONENT_UNAVAILABLE` 保 cause 记录；scheduler 不改变 PM00 的启动/HTTP 行为。
- 真实调用边仍为 `C00-F05/C27-F02 → C22-F01 → C01-F10/C22-F02 → F03/F04 → C23-F11`。现 F02 对每目标一次真实 `Run(ctx,nodeID,"xnode snapshot --json",nil)`，成功 stdout 经 F03 与 F04；F04 只将目标匹配的成功 traffic 原值交 F11，同一 Controller DB 保存 client B 水位、历史与当前周期，重复/旧报不重计。完整 `NodeObservation` 与三字段 readiness `NodeSnapshot` 分开；不从命令成功推导 ready/applied/已同步。

实际源码核对点：`internal/controller/nodes/list.go` 的 `NodeLister`、`internal/controller/store/nodes/list.go` 的全量 SQL；`internal/controller/telemetry/poll_node_snapshot.go` 与 `store_node_snapshot.go`；`internal/controller/app/controller.go` 的可选 `NodePollingScheduler`、`start_controller.go` 的启动诊断；`cmd/xpanel-controller/main.go` 当前仍注入 nil。只读这些 provider/consumer，不修改。

## 允许路径与最小证据

Worker 只可修改以下路径：

1. `internal/controller/telemetry/schedule_node_polling.go`
2. `internal/controller/telemetry/schedule_node_polling_test.go`
3. `internal/controller/telemetry/schedule_node_polling_integration_test.go`（确需时）
4. `docs/pm/PM09/workers/c22-f01-schedule-node-polling.md`（自己的实际证据）

PM 独占 `docs/pm/PM09/README.md`、#805、唯一产品 PR/合并及 catalog：CSV 仅 C22-F01 的 `name/input/output/debug_event/test/paths/responsibility/state_contract`、C22-F02 的 `responsibility/state_contract`，MD 仅两节对应字段。Worker 不改既有 F02/provider/helper、PM00 app/cmd、Agent、`go.mod`、migration、API_COMMANDS、active_call_edges 或其他 owner 路径。534 IDs/owner/points/calls/callers 原样保留。无业务删除授权、无新增未完成债；跨路径缺口给 PM 精确位置与影响。

Worker 提交实现和必要的定向测试，向 PM 提供 fixed commit、精确路径、命令、实际 PASS/SKIP、环境及边界。PM 在 fixed head 独立验收：

- 启动缺依赖/预取消/首次真实 List 失败均不开始，错误保原 cause；成功后首轮异步立即开始，空全集不推 ready。运行期 List 失败诊断保 cause、本轮不 poll、下一周期重读；单节点失败诊断带原 `node_id`/cause 且继续；动态增加的持久 Node 在新周期出现；取消后不再轮询。测试可用小型记录型 seam 只核调度分支，但不能用它代替真实入账证明。
- 在**同一已迁移 Controller DB** 放至少两个持久 Node，复用已有 `poll_node_snapshot_integration_test.go` 的隔离真实 Agent/CLI/SSH 进程 helper（不修改 helper）：真实 Node/加密凭据/host key → `ConnectionManager.Run` → F02/F03/F04/F11。至少经过一个实际默认 30 秒周期；一节点发生真实失败并在日志保留原 cause，另一节点照常把正贡献写入同库，F05 `GetClientLedger` 与 C09-F07 `ListClientNodes` 读回正 B 和水位；下一轮同累计不重计，取消后无继续轮询。SSH 测试 server 必须执行实际 CLI，不能构造 JSON 回包；账本必须用现有真实 F11。宿主 `/etc/xui/agent/config.json` 不动；临时隔离 root/DB/权限及清理按既有 helper。
- 只跑本调度边的定向命令与 `gofmt`、`git diff --check`；给 PM 可复现命令和实际结果，不重跑 #1441 全矩阵或上游全仓。PM 自己再运行定向证明，不把测试组装写成生产已注入。

Worker 只负责自身四路径和任务证据；PM 在同一产品 PR 完成 README/catalog/#805 与 #17/#715/#38 短交接。领域文档新版本发布时，PM 以精确 commit 通知，Worker 在继续依赖工作前 fetch、实读、集成并回执所读版本与实际集成 commit。普通技术细节 Worker 按 Reference 自主择优；真产品/授权冲突报 PM09，由 PM 报 SUPERVISOR。最终报 delivered 并自然返回；PM 验收、合并、归档和精确回收 Worker。

## Reference 与完成边界

- 已实读固定 Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Jobs/TrafficFetchJob.php`、`app/Services/ServerService.php`：中心接收与入账责任分开；其节点 HTTP push、Redis/queue、直接增量、商业倍率及 enabled/online 筛选不移入 XUI。
- 已实读 Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/scheduler/enqueue/record-nodes-usage/record-nodes-usage.task.ts`：参照独立定时入口与 `waitForCompletion` 不重叠；不用其队列、online-only 节点来源或倍率。已读本机 Go `/usr/local/go/src/time/tick.go` 与 `context/context.go`：ticker 可丢迟到 tick、需显式 Stop，原 context 的 Done/Err 负责取消。Worker 实现前按 [Reference 顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)自行读这些实际源码并记录采用/拒绝。
- 本片不含 PM00 生产 app/cmd 注入、Agent 周期采集/maps 装配、events.list/ack/offline 观察、完整 F04 latest/history/applied/readiness、资格 F12、节点限制、Bootstrap/发布、HTTP/UI。生产 `main` 仍为 nil scheduler，Agent 仍只有 snapshot 命令入口；只宣称调用方真实组装后的**已持久贡献定时拉取**能力，不计完整 C22-F01 三点或 ready/applied。无配置、队列、重试、缓存、第二账本、业务删除或未批准债。

## 执行记录

- 2026-09-24 PM09 在 assigned clean 产品树核 #1447/#805/#1403、Reviewer 接受判断、适用 current/真实 provider/consumer 与上述固定 Reference；起点 `98532277` 已 fast-forward 集成仅 STATUS `6884661d`，未改全局文档。当前阶段为 task 冻结；Worker 的实际启动与后续证据由 PM/Worker 在本节追加。
- 2026-09-24 Worker `WORKER-PM09-1447` / thread `01a0d34a-2934-7b71-a681-181ad936ce67` 从干净 detached `923a4a93` 启动，实际 turn `01a0d34a-7407-7002-8311-0df6ebbc03fc` 为 `gpt-6-sol/high`、完全访问/never；capi 自有 HOME/CODEX_HOME、gh=wcyws、sudo 已核。收到 PM 的 README 精确版本 `78e3be65304d48eaf3348d393909b85922061c85` 后 fetch、实读并在干净 detached 树 fast-forward 实际集成至同 commit；消息箱 `pm09-readme-start-78e3be65` 已 `handled` 回执。
- Worker 代码提交 `9caa2265` 只新增 `internal/controller/telemetry/schedule_node_polling.go`、`schedule_node_polling_test.go`、`schedule_node_polling_integration_test.go`。`NewNodePollingScheduler(nodes.NodeLister,*NodeSnapshotPoller)` 在同步首次全量 `List` 成功后启动单 goroutine：首轮立即异步依次 PollNode，固定 ticker 每 30 秒重读全量且串行；启动错误保 cause 且不启动；运行 List/poll 错误用 `NODE_POLL_SCHEDULE` 的 phase、原 node_id/cause 记录，单节点失败继续；原 ctx 取消停止 ticker 与后续工作。未新增配置、重试、缓存或账本。
- 固定 Reference 实读：Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Jobs/TrafficFetchJob.php`、`app/Services/ServerService.php`；Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/scheduler/enqueue/record-nodes-usage/record-nodes-usage.task.ts`；本机 Go `/usr/local/go/src/time/tick.go`、`context/context.go`。采用独立定时入口、串行不重叠、原 context、ticker Stop 和现有 F02/F11 责任分离；不采用 HTTP push、队列/Redis、online/资格筛选、直接增量或倍率。未复制外部代码。
- 初次交付定向命令：`/usr/local/go/bin/gofmt -w internal/controller/telemetry/schedule_node_polling{,_test,_integration_test}.go`（实际逐文件执行）；`/usr/local/go/bin/go test ./internal/controller/telemetry -run '^Test(ScheduleNodePolling|NodePollingScheduler)' -count=1 -timeout=3m -v`：3 个顶层测试 PASS，0 SKIP，包 `65.125s`；`git diff --cached --check` PASS。分支测试覆盖缺依赖/预取消/首次 List cause、首轮异步、运行 List 失败原 error 对象与本轮不 poll、单节点 poll cause/继续、下一轮动态全集与取消。初次交付的首次 List 失败使用记录型 seam；它仅验证调度，不充当真实仓库或账本证明。
- 真实链同一测试中：`app.OpenControllerDB` 与 `RunControllerMigrations` 建临时同一 Controller SQLite DB（日志 `applied_count=12 current_version=2012`），真实 Node repository 起始列出两个持久 Node。复用未改的 #1441 helper，在两个 `t.TempDir()` 隔离 root 中构建并运行 `xnode-agent` 与 `xnode` CLI，经 `sudo -n chroot --userspec=1002:0`、私有 `/etc/xui/agent/config.json` mode `0600`、两条本地 SSH server、加密持久凭据与 host key，通过真实 `ConnectionManager.Run`→F02/F03/F04→同库 F11。失败 Node 的隔离 CLI 配置在 Agent 启动后移走，真实 SSH 进程返回 exit 1；`NODE_POLL_SCHEDULE phase=poll node_id=node-poll-bad cause` 保留 `sshtransport.Run: SSH_RUN ... Process exited with status 1`。另一 Node 仍完成正向入账：F05 `GetClientLedger` 与 C09-F07 `ListClientNodes` 读回 disabled 绑定的正 B `9007199254740993/23` 和原 Node 水位；首轮后新增第三个持久 Node，下一默认 30 秒周期有其真实 SSH 失败诊断。第二轮同累计 F05 B 与 `ReceivedAt` 均不变；实际 SSH exec 成功端 2 次、失败端 3 次。取消原 ctx 后等满下一 30 秒窗，exec 数和 B 未变。两个隔离 Agent、CLI、SSH、临时 DB/目录由测试清理；宿主 `/etc/xui/agent/config.json` 未动。
- PM09 在初次 fixed `f882fdb0` 独立定向验收 3 顶层 PASS、0 SKIP、`65.431s` 后指出两处证据不足。Worker 同任务补强代码提交 `f4b7fabe21dceec3d94f30df7d7e07ca1e070fd2` 仅修改新 `schedule_node_polling_integration_test.go`：测试 ingester 只转发真实 `ContributionRepository.IngestClientContributions` 并在其事务返回后发通知；首轮通知有 2 条正 `Updates`，第二默认周期通知有 0 条新 `Updates`，**之后**才读 F05 确认 B、水位及 `ReceivedAt` 不变，替代初次固定睡眠。新增已迁移 Controller DB 的真实 `storenodes.Repository.List` 失败测试，持久 Node 的错误 `created_at` 经 `time.ParseError` 原 cause 同步返回，且不开始 poll；记录型运行期失败/恢复测试保留。最终同一命令 `/usr/local/go/bin/go test ./internal/controller/telemetry -run '^Test(ScheduleNodePolling|NodePollingScheduler)' -count=1 -timeout=3m -v`：4 顶层 PASS、0 SKIP、`64.405s`；`gofmt` 与 `git diff --cached --check` PASS。没有改生产代码、既有 helper/provider、Agent 或 canonical 宿主配置。
- 交付边界：本片仅为调用方真实组装后的已持久贡献定时拉取。`cmd/xpanel-controller/main.go` 仍注入 nil scheduler，Agent 周期采集/maps、完整 events/latest/history/applied/readiness、资格与 Node 限制仍缺；不计完整 C22-F01 三点，不宣称 ready/applied。PM 独占 README/catalog/#805/唯一产品 PR 和合并，需在 exact head 独立验收及向 #17/#715/#38 交接实际消费边界。
