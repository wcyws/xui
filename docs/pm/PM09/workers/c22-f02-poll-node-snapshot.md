# PM09 C22-F02：单节点 SSH snapshot 拉取与既有 traffic 入账

## 冻结任务

- Function Issue [#1439](https://github.com/wcyws/xui/issues/1439)，PM09 tracking [#805](https://github.com/wcyws/xui/issues/805)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。直接上级 PM09-1439 / thread 01a0d2f2-1fe7-73e1-9114-447cb01dcfbe；其上级 SUPERVISOR。唯一产品分支 codex/pm09-c22-f02-ssh-snapshot-1439。源基线 f749884b；本任务已集成的启动文档 main 0a7c20ae，STATUS blob ff8f31c9。Worker 使用 PM 分配的项目 .worktrees detached 工作树，从本冻结提交开始，不另建分支或 PR。
- 这是 C22-F02 的单节点 SSH snapshot→成功 traffic 入账子片，不计完整 C22-F02 的 3 点。冻结依据是 #1439 完整 issue body、[PRODUCT](../../../core/PRODUCT.md) 的中心保存/单配置、两层流量、清零、readiness、Agent 配置，以及 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 的依赖方向/状态 owner；直接函数合同见 catalog C22-F02/F03/F04、C05-F04、C23-F11。
- 唯一启动入口为 docs/README.md → USER_REQUIREMENTS → DELIVERY → Worker 本 task。Role/模型/effort/权限以 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期) 为准，正式 Worker 为独立持久会话、danger-full-access/never，使用 capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex。本人消息箱标识 WORKER-PM09-1439，直接上级 PM09-1439，统一入口 /work/xui/tools/role-mailbox/role-mailbox，共享数据库 /work/xui/.local/role-mailbox/state.sqlite3；登记/通信/回执/交付按 CODEX_ROLE_WORKFLOW 对应章节。首次核实际 cwd、detached HEAD、非空 turn、配置/权限和列表后报 status。

## 输入、输出与调用

唯一新增生产 API 位于 Linux telemetry 包：

~~~go
type NodeSnapshotRunner interface {
    Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}
func NewNodeSnapshotPoller(runner NodeSnapshotRunner, store *NodeSnapshotStore) *NodeSnapshotPoller
func (p *NodeSnapshotPoller) PollNode(ctx context.Context, nodeID string) (NodeObservation, error)
~~~

- runner 实际注入 PM03 *sshtransport.ConnectionManager；其 Run 先从持久 Node、凭据和 host-key provider 得到目标连接，caller 负责 DB/连接资源生命周期。store 实际注入 NewNodeSnapshotStore(storetraffic.NewContributionRepository(controllerDB))，使用同一已迁移 Controller DB。poller 不新建 provider、数据库、账本、配置或 request ID。
- 每次 PollNode 恰好一次 Run(ctx, nodeID, "xnode snapshot --json", nil)。先处理 Run error，再核 CommandResult.ExitCode；任一失败均不解析 stdout、不调用 F04，返回零 NodeObservation 和 error。非零 ExitCode 即使 Run error 为 nil 也报失败。Run error 的原 cause 可用 errors.Is/As 追溯；不能从失败 stdout 补成功。
- 成功 Run 的原 Stdout 恰好一次送 ParseNodeSnapshot；解析失败返回零 NodeObservation 与保留原解析 cause 的 error，不调用 F04。解析成功后，以原 ctx、目标 nodeID 和原观察恰好一次调用 store.StoreNodeSnapshot；F04/PM10 F11 失败返回零 NodeObservation 与原 cause，成功返回原完整 NodeObservation。无重试、缓存或第二次采样。
- CLI 已校验其本次生成的 request_id 与 Agent 回包一致并原字节输出；本片通过持久 SSH 目标和 F04 的 Traffic.Value.NodeID 检查补齐节点关联。不由 Controller 伪造未发送的 request_id。五段 system/xray/running_config/traffic/certificates 的原 DTO、Raw、RequestID、int64 大整数、DurationNS、nullable Error 和逐行 UpdatedAt 不改写。其他源段 Error/Unavailable 保留且不阻断成功 traffic；traffic 段失败或目标不符由 F04 拒绝，不入账。
- 唯一持久副作用是现有 F11 的 node/client directional lifetime 水位、历史和当前 B cycle 同事务入账。旧、解绑、disabled、无 policy 的已发生累计不因 90 秒 readiness 或资格过滤。F11 事务错误不提交任何部分结果；重复/旧快照不重复计量。节点 A、inbound、outbound 原观察不转为用户 B 贡献。

## 允许路径与完成证据

Worker 只可修改以下四个路径：

1. internal/controller/telemetry/poll_node_snapshot.go
2. internal/controller/telemetry/poll_node_snapshot_test.go
3. internal/controller/telemetry/poll_node_snapshot_integration_test.go
4. docs/pm/PM09/workers/c22-f02-poll-node-snapshot.md

PM 独占 docs/pm/PM09/README.md、docs/catalog/FUNCTION_CONTRACTS.md、docs/catalog/active_function_ownership.csv 和 #805；不要修改其他 owner 文件、既有 parser/store/SSH/Agent/F11/F05/F07 provider、active_call_edges、API/命令、go.mod、migration 或生产装配。无业务删除授权、无获准未完成债。文档按自身任务证据和新版本取得回执更新；跨路径缺口给 PM 精确位置与影响。PM 再向 #17/#715/#269 交接实际消费。

Worker 提交实现和必要定向测试，给 PM fixed commit、精确路径、命令及 PASS/SKIP、环境准备/隔离事实和失败范围。至少证明：

- 单次固定命令/nil stdin、顺序及各失败时零观察/不入账；成功保留原 observation/context/Raw/RequestID，transport、解析、F04/F11 cause 可追溯。
- 独立的真实链：显式准备的 Agent、CLI、唯一 canonical 配置与权限，经 SSH 远端执行实际 xnode 进程；持久 Node/凭据/host key → 真实 ConnectionManager.Run → 五段 → F03 → F04 → F11 → 同 Controller DB 的 F05 GetClientLedger 和 C09-F07 ListClientNodes 读回。只返回 JSON 的 SSH 测试 stub 不算此证据。可用隔离 root/chroot 与临时资源，不修改宿主 /etc/xui/agent/config.json。
- 原 int64 大整数、>90 秒旧 UpdatedAt、解绑和 disabled 累计、逐行时间、重复/旧快照不重计；实际远端失败不入账，其他源失败保成功 traffic，错误 cause；必要时用 SQLite 写入失败确认 F11 事务零提交。

PM 在 fixed head 独立审查 diff/调用/数据流并运行上述定向证明，不重跑上游全矩阵或全仓测试。记录可复现命令、环境准备、真实进程、DB/权限事实及实际 PASS/SKIP；不能以测试组装冒称 production scheduler/HTTP。normal completion 给 PM delivered 摘要并留 final，之后由 PM 验收、合并和归档/精确回收 Worker。

## Reference 与排除

已核 [manifest](../../../catalog/reference_manifest.yaml) 的本地只读 xboard-20260912-4f48e61，HEAD 4f48e61a2cbc6db5338872b6bdb45ef954ec1256。实读 app/Http/Controllers/V1/Server/UniProxyController.php push、app/Services/UserService.php trafficFetch、app/Jobs/TrafficFetchJob.php 与 app/Services/ServerService.php processTraffic/getAvailableUsers：借鉴中心入账与随后资格分发责任分离；拒绝节点 HTTP push、Redis/queue、商业倍率、增量直接加账与推送即已执行。XUI 仍走 Controller 主动 SSH、节点累计与中心 F11 水位事务。

不含 events.list/ack 前置、30 秒 scheduler/PM00 注入、完整 F04 latest/history/applied/readiness、Agent 周期/其他命令、Bootstrap writer/User=xui权限/自下载发布、完整 F05/F11/F12/资格/节点执行、HTTP/UI。成功观察不代表 ready/applied 或确认零用量。普通技术问题 Worker 自主解决；真实产品或授权冲突报 PM09-1439，再由 PM 报 SUPERVISOR。Worker 不读、不管理、不等待 Zcode。

## 执行记录

- 2026-09-24 PM09 已核本任务 issue、current 合同、真实 Run/CLI/Agent/F03/F04/F11/F05/F07、Reference 与源基线；Supervisor #1440 合并后，PM 分支 fast-forward 至 0a7c20ae，STATUS blob ff8f31c9。
- Worker 在指定 detached 工作树从 `3c285663099d255c81399511d1f78228f370e655` 启动，初始 clean；`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`。App Server 原 thread `01a0d2f6-5ed7-7aa2-a535-2314bba9755e`、非空 turn `01a0d2f6-a9dc-76d0-b24a-621cda5ef239` inProgress、`gpt-6-sol/high`、`danger-full-access/never`，`thread/list` 对同 cwd 可见；首次 status 已经由消息箱报 PM。PM 的 README-only `00ec217177f81591a681447b3c985365a430fc07` 已 fetch/实读并保全代码后 cherry-pick 到 Worker `b933d465231791c31405056e2b439330f4196843`；README blob `5d932accbafa4bda30bc0f060358ada5bc30a41b`，STATUS blob仍为 `ff8f31c9ed58c636d33c095c434f73c36ddee92e`，已按指令回执；本任务合同未变。
- 实现只增加 `NodeSnapshotPoller`：一次固定 `Run(ctx,nodeID,"xnode snapshot --json",nil)`，先处理 Run error、再核 ExitCode；成功 stdout 原字节交 F03、原 ctx/目标/观察交一次 F04，所有失败返回零观察且包装保留原 cause。没有 Controller request ID、重试、第二状态源或生产装配。
- 可复现定向命令：在本工作树执行 `/usr/local/go/bin/go test ./internal/controller/telemetry -run '^TestPollNode' -count=1 -v`。**PASS：**3 个顶层测试、6 个失败子场景；**SKIP：0**；返修后最近一次包耗时 2.212s。`git diff --check` PASS。没有重跑上游矩阵或全仓测试。
- 真实链测试自行以 `CGO_ENABLED=0` 编译本仓 `cmd/xnode` 与 `cmd/xnode-agent`，在 `t.TempDir` 建唯一隔离 root、`/etc/xui/agent/config.json`（0600）、`/var/lib/xui/state.db`、`/run/xui/agent.sock`；通过 `sudo -n chroot --userspec=<当前uid>:<当前gid>` 启动实际 Agent 进程。测试 SSH server 只负责认证/session/exit-status，收到固定命令后通过相同隔离 root 启动**实际 xnode CLI 进程**，没有构造 JSON 回包；共 6 次远端 exec。宿主 `/etc/xui/agent/config.json` 未动，Agent 正常停止，临时 root 自动清理。该测试需要可用的 `/usr/local/go/bin/go`、`sudo -n chroot`、loopback TCP；未使用 mount/unshare。
- 持久 Node/加密密码凭据/首次持久 host key → 真 `ConnectionManager.Run` → CLI 自生成 request ID 与原 response → Agent 五段 → F03/F04/F11；同一已迁移 Controller SQLite 由 F05 `GetClientLedger` 和 C09-F07 `ListClientNodes` 读回。节点/inbound/outbound 仍为观察，只有两条 client B 水位；`9007199254740993` 原 int64、2020 年逐行 `UpdatedAt`（超过 90 秒）、曾绑定后解绑、disabled、无 policy 均入账。首次成功后，在**隔离 Node DB** 删除 `running_config` 表，直接取得真实 `RunningConfigRepo.Get` 错误；下一次真实 SSH/Agent/CLI `PollNode` 返回的 `RunningConfig.Error` 与该来源 `Error()` 完全一致且含 `no such table: running_config`，`Traffic.Error` 仍为 nil；同次新增 client 贡献由 F05 读到 `7→8`。系统/Xray 的真实 `Unavailable` 也保留。重复和较旧快照不重计。真实远端 CLI 因隔离 canonical 配置被移走而非零退出，零观察且不入账；另以 SQLite trigger 令第二条水位写失败，PollNode 返回零观察并保留 `sqlite.Error`，第一条更新同事务回滚。单测还证明 Run error 优先于失败 stdout/ExitCode、非零 ExitCode/解析/F04 拒绝不入账、解析和 F11 cause 可追溯、成功原 Raw/RequestID/DurationNS/Error/ctx 保留。
- PM 对原 fixed `cca07faba4eb3066aca29c7311870375f8bd3a53` 的真实链证据提出非 traffic 段 Error 缺口；本轮只在既有集成测试与本任务证据中补足上述真实来源故障。原 fixed 未被 PM 验收；新 fixed 由本轮交付回执提供。
- Reference：manifest `reference_projects/xboard-20260912-4f48e61` 的只读 HEAD `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`，已实读 task 所列四文件的 `push`、`trafficFetch`、`TrafficFetchJob`、`processTraffic/getAvailableUsers`；只借鉴中心入账与资格分发分工，保持 XUI 主动 SSH 和 F11 累计水位事务，不引入参考项目的 HTTP push、队列/Redis、倍率或直接增量账。
- PM 应接收的跨 owner 接续：本片无新接口/授权冲突；PM00 的 scheduler/production composition、PM07 的 applied 核对与 PM10 的 F11→F12 资格同步仍按既有 owner 后继，不能把本片的成功观察写成 ready/applied/synced。PM 独立验收、产品 PR/合并、catalog/README/Issue 与归档仍由 PM 执行。
