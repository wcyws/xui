# C22-F04 — 成功 traffic 段进入中心账本

[PM09 README](../README.md) · [Function #1427](https://github.com/wcyws/xui/issues/1427) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [主线 #1403](https://github.com/wcyws/xui/issues/1403) · [固定 Reviewer 判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5810769206)（[源码链接补正](https://github.com/wcyws/xui/issues/1424#issuecomment-5810796564)）。

## PM 冻结任务与边界

正式独立 PM `PM09-1427`（thread `01a0d299-3eb9-7d82-8b2d-c887ef598034`），直接上级消息箱 `SUPERVISOR`。唯一产品分支 `codex/pm09-c22-f04-store-traffic-1427`，从已集成 Supervisor 纯 STATUS 的 `dbe4e65447c1ac6128b21ba425301e91ae767134` 冻结。PM 只派一个正式 Worker，在项目 `.worktrees/` 下 detached 工作树返回提交；Worker 的精确 cwd/HEAD/thread/turn 在启动后记入本文件及 #805。Worker 消息箱标识 `WORKER-PM09-1427`，直接上级 `PM09-1427`；所有指令、回执与交付使用 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，见 [Role workflow 通信章节](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。普通技术由 Worker 自主解决，真正产品或授权冲突沿 Worker→PM→Supervisor。

本片是原 C22-F04 的一个不可再拆的调用步骤：同时核 traffic 段成功与真实目标身份，再交既有 PM10 F11 repository；只交这一个子片，不新增 Function ID，不计完整 F04 的 3 点。没有业务删除授权或额外获准技术债。

## 冻结接口与行为

在 `internal/controller/telemetry`（Linux，与现有 `NodeObservation` 一致）新增：

```go
type ClientContributionIngester interface {
    IngestClientContributions(context.Context, trafficcontract.TrafficContributionSnapshot) (controllertraffic.ContributionIngestResult, error)
}

func NewNodeSnapshotStore(ingester ClientContributionIngester) *NodeSnapshotStore
func (*NodeSnapshotStore) StoreNodeSnapshot(ctx context.Context, targetNodeID string, observation NodeObservation) error
```

`ingester` 是现有 `storetraffic.NewContributionRepository(controllerDB)`；caller 拥有同一 Controller DB 的生命周期。输入必须是 C22-F03 `ParseNodeSnapshot` 对一次成功 CommandResponse 返回的**完整** `NodeObservation`，而非三字段 readiness `NodeSnapshot`。外层 C22-F02/C03-F08 先处理 SSH/CLI transport、ExitCode，掌握真实目标 `targetNodeID` 和本次采集关联；F03 已把 `ok=false` 变成 error。回包 `RequestID` 只保留供外层关联，F04 不假称自己比对了未知的发出请求。

`Traffic.Error != nil` 时返回 error、不调用 ingester，即使 wire 错误文本为空也算该段失败。真实目标 ID 非空且须等于 `observation.Traffic.Value.NodeID`；不匹配时返回 error、不调用 ingester。通过这两项后，原 `Traffic.Value` 不复制、不清洗，**恰好一次**调用 `IngestClientContributions(ctx, value)`；返回该 repository 的原 error（保留其 cause），成功返回 nil。其他四段 Error/内部 Unavailable 不阻断独立成功 traffic；不从 F03 成功推导 ready、observed_at、applied 或确认零用量。

沿 F11 已交事务合同，只按同一 nodeID+ClientID 的双方向 lifetime 高水位计正新增；旧/重复报告不重复加账，迟报新增计中心当前 B cycle。解绑、disabled、缺 policy、>90 秒旧持久累计不在本片过滤；不读 policy/资格、不重新计算 delta、不写第二账本。节点 A、Node/local cycle、inbound/outbound 不作为 B 再加一次。F11 的事务、错误 code/cause 和 F05/F07 读侧保持原 owner。

## Worker 精确允许路径与证据

Worker **仅**修改以下三路径：

- 新 `internal/controller/telemetry/store_node_snapshot.go`
- 新 `internal/controller/telemetry/store_node_snapshot_test.go`
- 本任务文件 `docs/pm/PM09/workers/c22-f04-store-traffic-observation.md` 的实际实现、验证和交付证据

PM 独占 `docs/pm/PM09/README.md`、#805/#1427、产品 PR 和跨 owner 文档集成；精确特许仅 FUNCTION_CONTRACTS 的 C22-F04/C23-F11 两节实现状态、active_function_ownership 对应两行 `state_contract`、PM10 README 直接消费与剩余 production poll/F12 措辞。Worker 不编辑这些路径、STATUS、其他 owner/provider/schema/migration/go.mod、根组合或 API/UI。已有 catalog 调用边和 ID/owner/points/calls/callers 均不改。

最小定向证明：真实 Node SQLite migration/Meta `node.id`/CounterRepo → 已交 N05-F07/N10-F04/F07 → N02-F08 版本化 snapshot handler + command registry → C22-F03 → 本步 → 同一 Controller SQLite 的现有 F11 repository → F05 `GetClientLedger` 与 F07 `ListClientNodes` 读回。用真实 repository 的窄计次包裹仅证明一次调用和原值；主链仍使用真实生产 provider。核独立证书等其他段错误、traffic 段错误、目标不匹配、>90 秒旧来源迟报、旧/重复报告、解绑/disabled/缺 policy 的已发生贡献以及真实 F11/SQLite cause 原样返回。F03 已交 `ok=false` 解析合同，只写明输入前提，不重跑其全矩阵。测试限定新 `TestStoreNodeSnapshot...`、gofmt 与 `git diff --check`；报告实际 PASS/SKIP、固定 commit 和可复现命令。测试组装不宣称生产 poll/Agent/SSH、完整采集关联或资格执行已通。

完整 latest/可选 history/仅真实运行配置修正 applied、production polling/Agent、完整 F05/F11/F12、资格与节点执行、HTTP/UI 仍后继。API_COMMANDS 的 eligibility→N08-F04 落差留真正 F12/节点命令；0 额度/缺 policy 资格不由本片裁决。

## 阅读与 Reference

Worker 从实际 assigned cwd 完整读 [唯一入口](../../../README.md)→[USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)→[DELIVERY](../../../core/DELIVERY.md)，以本任务为 Worker route；按动作读 GITHUB 与 CODEX_ROLE_WORKFLOW 对应章节。必读 [PRODUCT](../../../core/PRODUCT.md) 的中心保存与节点应用、两层流量、清零、readiness，[ARCHITECTURE](../../../core/ARCHITECTURE.md) 的依赖方向和领域组织，catalog C22-F03/F04/C23-F11 完整合同与相应调用边；读 F03 parser、PM10 [F11 任务](../../PM10/workers/c23-f11-contribution-ledger.md)、真实 F11/F05/F07 和 Node 来源。Reviewer 结论仅作固定本片选题，不恢复其 Role 或 F19/F07 评审。普通技术先按 [REFERENCES](../../../core/REFERENCES.md) 和 manifest 核 Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `TrafficFetchJob.php`、`UserService.php`、`StatServerJob.php`、`NodeSyncService.php` 等实际调用；记录文件/采用与拒绝。采用中心单账本与节点累计分工，不复制其增量直接加账、Redis 队列、商业倍率或推送即 applied。共享参考 checkout 只读，必要时仅对该精确路径用 `git -c safe.directory=...`。

相关文档发布后按 [GITHUB 同步](../../../core/GITHUB.md#相关文档的及时同步)在继续依赖前 fetch/read/实际集成并回执 commit、HEAD、blob；Worker 仅更新本 task，越权索引缺口给 PM 精确位置。Worker 返回 fixed commit、路径、API/数据流、Reference、测试命令/PASS/SKIP、未完边界和自然终态；PM 在唯一产品分支独立固定 head 验收、合并并负责 Worker 归档/干净树与分支回收。PM 自身会话及工作树由 Supervisor 管理。

## Worker 实现与定向证据

实际 `capi` 自有环境、当前非空 turn `01a0d29e-7c8a-7d91-87c9-ef3b515a0e8a` 实核 `gpt-6-sol/high`、`danger-full-access/never`；指定 worktree 起点为 detached/clean `c05747489761bcac81fdaf0b21feffabbd2201c8`。PM 的 README 纯启动记录发布后，Worker 已读 `dd687f550d05dd037f40c87c7b77db70a70b3dd5`、快进集成至同一 detached HEAD，所读 README blob 为 `799fd5cfae78bc0545e93696ea9631d8b975ac6a`，消息箱指令 `f04-pm09-readme-startup-dd687` 已回执 received/handled。它未改变本任务合同。

新增 `internal/controller/telemetry/store_node_snapshot.go`：`NewNodeSnapshotStore` 绑定 caller 提供的 `ClientContributionIngester`；`StoreNodeSnapshot(ctx, targetNodeID, observation)` 在 traffic 段 `Error != nil`（含空文本）或真实目标为空/不等于 `Traffic.Value.NodeID` 时返回 error 且不调用 repository。匹配时把原 `Traffic.Value` 与原 `ctx` 恰好一次交 `IngestClientContributions`，原 repository error 不包裹地返回；其他四段的错误不干涉成功 traffic。本片不读取或推断 RequestID 关联、readiness、applied、资格、policy 或绑定。

新增同目录定向测试：真实 Node SQLite migration、`MetaRepository(node.id)`、`CounterRepo.AddDelta`，经 N05-F07/N10-F04/N10-F07、N02-F08 版本 handler 与现有 command registry，送 C22-F03 得完整 `NodeObservation`，再经本步进入同一已迁移 Controller SQLite 的真实 F11 repository。F05 `GetClientLedger` 读到 disabled 且无 policy 的 Client、无当前绑定的 Client 的已发生贡献；F07 `ListClientNodes` 保留 disabled 当前绑定并对无绑定 Client 返回空视图，账本仍保留其历史。Node、inbound、outbound 行未作为 B 重加；来源行早于中心接收超过 90 秒仍计当前 B cycle。随后新方向累计只加正差，旧/重复观察不再加账。窄计次包裹核每次成功 traffic 恰好一次、原值和 ctx；独立四段错误、traffic 错误空文本与目标不匹配核不误入账。真实 SQLite trigger 失败核返回即 repository 同一个 error，且保留 `*sqlite.Error` cause。测试组装不是 production Agent/SSH/polling 或发出请求的关联证据。

固定 Reference：`cedar2025/Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256`，实际读 `app/Jobs/TrafficFetchJob.php`、`app/Services/UserService.php`、`app/Jobs/StatServerJob.php`、`app/Services/NodeSyncService.php`。采用中心单份用户账本与节点流量分开、资格分发独立于计量的方向；XUI 实际高水位、原始累计和迟报当前周期由 PRODUCT/F11 决定。拒绝 Xboard 收到增量直接加账、商业 rate 倍率、Redis/队列及 WebSocket 推送拓扑，也不把推送当实际执行确认。未复制参考代码。

定向命令：

```sh
/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=90s -v ./internal/controller/telemetry -run '^TestStoreNodeSnapshot'
/usr/local/go/bin/gofmt -l internal/controller/telemetry/store_node_snapshot.go internal/controller/telemetry/store_node_snapshot_test.go
git diff --cached --check
git diff --check
```

三项 `TestStoreNodeSnapshot...` 已 PASS，0 SKIP，最终 Go 测试包用时 0.284s；`gofmt -l` 无输出，staged 与 unstaged `git diff --check` 均通过。未运行上游 F03/F11 全矩阵、全仓测试/lint/coverage，未做真实 SSH、Agent、Core 或生产 polling 验收。Worker fixed commit 为 `e714aa54fdacb960379684e7c9746ca9a5963008`，PM 独立固定验收见下节。本片无新 schema、migration、第二账本或业务删除；完整 F04、latest/history/applied、F12 资格/执行、HTTP/UI 等后继仍缺。

## PM 固定产品验收

Worker detached/clean fixed `e714aa54fdacb960379684e7c9746ca9a5963008`，父 `dd687f550d05dd037f40c87c7b77db70a70b3dd5`，只改冻结的两新 Go 文件与本 task；非空 turn `01a0d29e-7c8a-7d91-87c9-ef3b515a0e8a` 自然 completed/error=null。PM 在唯一产品分支快进该提交，审读实现与三个定向测试，在自己的 assigned cwd fresh 运行同一 `go test -mod=readonly -count=1 -timeout=90s -v ./internal/controller/telemetry -run '^TestStoreNodeSnapshot'`，三顶层 PASS、0 SKIP、包 0.321s；`gofmt -l` 无输出、`git diff --check dd687f55...HEAD` PASS。GOCACHE/TMPDIR 均置于项目 `.local/pm09-c22-f04-1427/`。真实 Node/Controller 来源、段错误/目标闸门、一次原值调用、F05/F07 读回及 repository SQLite cause 均核过；其他段错误为本步定向注入，不冒称新生产 wire 验收。

[PR #1429 固定验收评论](https://github.com/wcyws/xui/pull/1429#issuecomment-5811082614)保存准确命令、路径、调用链与未完边界；Worker delivered 消息 22 已由 PM 实际验收为 accepted。PM 负责本 PR 的领域 README、两 catalog 节/行与 PM10 必要交接，最终 merge/归档/资源回收证据在 #805/#1429；没有后继 Function 自派。
