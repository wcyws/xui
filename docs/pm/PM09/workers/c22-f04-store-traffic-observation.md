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
