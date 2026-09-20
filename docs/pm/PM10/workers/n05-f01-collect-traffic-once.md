# N05-F01 — 单次真实流量采集

Issue [#1347](https://github.com/wcyws/xui/issues/1347) / tracking [#715](https://github.com/wcyws/xui/issues/715) / coordination #1346；唯一 PR [#1349](https://github.com/wcyws/xui/pull/1349)，PM `01a0be41-f2bf-7730-8bbe-36dfaa393836`。本片已完成 PM 独立验收，合并及分支/目录终态见 tracking 收口记录。Worker `01a0be44-791c-7623-be4d-df6f6668c236` 实际 Luna/max、danger-full-access/never、assigned `/home/capi/.codex/worktrees/bacd/xui`，从 `9f53553197608005c59aad162b370f7fb36be8c2` 开发；产品提交 `53258846`、仅文档提交 `6df0e5f7` 已集成到 PM 唯一分支。Worker 最新 turn 自然 completed/error=null，干净 detached，由 PM 原生归档。无待恢复 Worker。

本片只改产品 allowlist：`internal/node/traffic/collect_once.go`、`collect_once_test.go`、`collect_once_integration_test.go`；文档仅本文件。未改 schema/migration/shared trafficpolicy、PM08/09、Controller、Agent composition、其他 Function、README/catalog 或既有业务/兼容代码。c002/锁/六 refs/旧 stack 与 `/tmp/xui-pm17-f21-preservation` 未 prune、删除、rebase 或管理；不读取、等待或管理 Zcode。#1341/#1345 与 migrations 2010/2011 已合并，本片未重做。

## Worker route / owned current

启动链实际按 `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md` 索引 → `docs/archive/README.md` 索引 → 本任务 → fresh Git/Role/GitHub/catalog/代码读取；随后读取 DELIVERY/GITHUB、PRODUCT/ARCHITECTURE 及 PM10 直达的 CounterRepo.Get、独立 cycleDelta、CurrentTrafficCollectionPolicy、ComputeNodeUsage、ParseXrayStatName、ComputeDelta 与相关 provider。

环境证据：`pwd` 为上述 assigned cwd，`git rev-parse HEAD` 为冻结 SHA，`git branch --show-current` 为空（detached）；`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`，`gh auth status` 为 wcyws，scope `repo`。本地早期 `sudo -n -v` 曾返回 `sudo: a password is required`；发布前重新执行 `sudo -n -l && sudo -n id`，实际显示 devbox `(ALL) NOPASSWD: ALL` 且 `uid=0(root) gid=0(root)`，初始结果不是长期环境限制。本片无需系统改权。

唯一来源评论完整读取：[Issue #1342 comment](https://github.com/wcyws/xui/issues/1342#issuecomment-5749020624)；其中 B 未合并修正为已合并 `427a893d2a173b1a0d7b85c602446a920381e6eb`。PM 独占 PM10 README/catalog；跨 ownership 的历史迁移/route/index 只以证据交接，不在本片越权。

## Frozen contract and exact interface

一次 `CollectTrafficOnce` 是 caller 串行执行的同步入口：先读完整 `CurrentTrafficCollectionPolicy` 并校验；Core boot 前读；对实际 Stats provider 恰调用一次 `QueryStats(ctx, "", false)`；boot 后再次读，相同才继续，变化返回可识别 error 且零写。所有 mapped client/inbound/outbound baseline 在任何写入前读取；仅真实 `NotFound` 表示首轮零，其余 read/provider 错误零写。统计按显式 identity/tag map 解析，未映射如实 `ignored`；canonical 顺序为 client、inbound、outbound，node 最后。写失败立即停止，返回已成功提交的 report 与原始 cause，不回滚、不在本片重试。

实现的 public seam：

```go
type TrafficCollectReport struct {
    RawStats                int
    IgnoredStats            int
    CountersUpdated         int
    CommittedNodeUsageDelta int64
    BootChanged             bool
}

func NewTrafficCollector(
    nodeID string,
    policyProvider TrafficCollectionPolicyProvider,
    bootProvider XrayBootProvider,
    statsProvider TrafficStatsProvider,
    counterReader CounterReader,
    deltaApplier CounterDeltaApplier,
) *TrafficCollector

func (c *TrafficCollector) CollectTrafficOnce(ctx context.Context) (TrafficCollectReport, error)
```

Provider methods are the existing seams: `CurrentTrafficCollectionPolicy(context.Context)`, `GetXrayBootID(context.Context)`, `QueryStats(context.Context, string, bool)`, `Get(counters.TrafficScope)`, and `ApplyCounterDelta(counters.TrafficScope, counters.TrafficDelta, cycleDelta, rawUplink, rawDownlink, bootID)`. Caller must obtain `nodeID` from `MetaRepository.GetMeta(core.NodeIDMetaKey)`; the collector does not infer identity.

Client/inbound/outbound counters use directional `ComputeDelta`, directional lifetime totals, and cycle equal to uplink+downlink. The node’s existing two directional fields have a deliberate node-only meaning:

- `TrafficDelta.Uplink`, its raw lane, and its lifetime lane are `inbound-total`: the sum of `uplink+downlink` for every mapped inbound scope.
- `TrafficDelta.Downlink`, its raw lane, and its lifetime lane are `outbound-total`: the sum of `uplink+downlink` for every mapped outbound scope.

The node delta for each lane is the sum of each source scope’s own `ComputeDelta` plus `(mapped source lifetime baseline - node lifetime baseline)` for that lane. This keeps a per-tag raw decline visible even when another tag grows, while the lifetime difference resumes after source rows committed and node write failed. The node’s cycle is then `ComputeNodeUsage` over those two lanes (`sum`, `max`, or `outbound_only`). Node baseline boot is included in `BootChanged`; node raw/lifetime fields are not treated as a second truth source. Same-user multi-inbound compiler bindings share one global Xray user counter and are counted once; email is never used as canonical ClientID.

## Reference decisions

The Xboard reference at commit `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` was read at `ServerService.php:90-141`, `UserService.php:117-131`, and `TrafficFetchJob.php:20-49`. Adopted only the stable identity versus observation separation and directional observation shape. Rejected direct duplicate increments, plan/expiry/quota/qualification semantics, topology assumptions, and any center ledger behavior.

Pinned official Xray source commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` was read at `app/dispatcher/default.go:155-183` and `app/stats/command/command.go:163-180`. It confirms `user.Email` → one global `user>>>...>>>traffic>>>uplink/downlink` counter via `GetOrRegisterCounter`, and `reset=false` reads `Value()` while reset=true calls `Set(0)`. Adopted non-destructive one-user aggregation; rejected reset reads and per-binding summing.

### PM disposition of read-only review findings

The read-only Spec review raised two general-contract concerns. PM disposition keeps the product tree at `53258846`: (1) no duplicate-raw rejection or new test is added because the same pinned official Xray source uses `map[string]*Counter` (`app/stats/stats.go:15`), registers/gets counters by unique name (`:38-62`), and `VisitCounters` iterates that map under its read lock (`:89-97`); together with `command.go` this makes the concrete provider’s returned names unique, so defensive duplicate handling is outside this frozen slice. (2) an existing baseline for a mapped scope with no raw entry in this call does not upgrade `BootChanged`; this slice reports boot changes for scopes actually observed and written, plus the node baseline used by the node write, while an unobserved scope does not participate in this round’s metering. The historical review wording was not promoted into a new product requirement. PM independently accepted the unchanged product commit and focused real-Core evidence at [PR #1349 acceptance comment](https://github.com/wcyws/xui/pull/1349#issuecomment-5749223957).

## Verification evidence

Focused commands (Go `1.25.0` at `/usr/local/go/bin/go`):

- `/usr/local/go/bin/go test ./internal/node/traffic -count=1` — passed (integration test skips only when `XRAY_BINARY` is absent).
- `XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /usr/local/go/bin/go test ./internal/node/traffic -count=1` — passed, including the real Core integration.
- `/usr/local/go/bin/go test ./internal/node/traffic -run 'TestTrafficCollector(NodeUsageModesUseAsymmetricLanes|NodeLanesHandleRawDropAndNodeWriteRetry|ProviderAndBaselineFailuresWriteNothing|CollectTrafficOnceMapsAndCommitsCanonicalScopes)$' -count=1 -v` — passed.
- `gofmt` was run on all three product files; `git diff --check` passed. No full-repository test/lint was run.

The asymmetric mode table uses node lanes `(inbound-total=10, outbound-total=5)` and proves `sum=15`, `max=10`, `outbound_only=5`. The real SQLite partial-write test first forms baselines through a successful collection, then executes a same-boot asymmetric raw-drop/growth round: node raw changes from `(200,40)` to `(260,50)`, and the persisted node delta is `170` (`160` inbound-total plus `10` outbound-total), not a single aggregate raw difference that would hide the tag drop. It then uses `BEFORE INSERT/UPDATE ... RAISE(ABORT)` only for the node row after a new Core boot: client plus three source writes commit, node write stops with report `CountersUpdated=4`; the client is already `(160,100)`, raw `(10,10)`, cycle `260`. After dropping the trigger and reopening the same DB, retry succeeds with node usage `310`, does not duplicate that client, and final node lanes are `(620,100)`, raw `(260,50)`, cycle `720`, boot `boot-b`. The test uses production `MigrateStateDB`, real `CounterRepo`/`CounterService`, asserts the concrete SQLite cause with `errors.As`, and proves migration reopen is a no-op. Missing/invalid policy, provider/read failure, and boot change before writes all produce zero writes.

The real integration uses pinned binary `/tmp/xui-pm06-c17-f02/core/xray`, version `26.7.28`, Core commit `5ca6f4b`, SHA-256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`. `CompileNode` produced the actual JSON and maps: one `collect-client` → `collect-once@example.test`, two inbound bindings both containing only `collect-client`, and one `collect-direct` outbound. Two real VLESS round trips used that same UUID through both inbounds and the production `xray.StatsProvider` gRPC path. One observed raw user identity had exactly one uplink and one downlink, both `54`; the persisted client row was exactly `(uplink=54, downlink=54, raw=54/54, cycle=108)`, proving no binding double count. In the latest run the real Core process was PID `1402474`, `/proc/1402474/stat` starttime `78089139`, boot ID `1402474:78089139`; mapped rows were inbound A `(53,0)`, inbound B `(53,0)`, outbound `(54,54)`, and node `(106,108)`, with node raw/boot matching those lanes and the process. Reopen and repeated collection made five zero-delta writes, node usage zero, and kept client/node cumulative, raw, and boot fields unchanged. The test also asserts both collection calls are concrete `QueryStats("", false)` and that the raw response contains only one user identity row per direction.

This proves only the single collection entrance and its existing persistence seams. It does not claim production timer/polling, Agent assembly, contribution export/ledger, qualification, reset, quota, Push, Apply, or cross-node behavior. PM已在assigned af97独立验收固定集成提交 `30e6e4df46d54c03aff5d1c6d148b37ef233b9d5`；五项定向主用例/三mode子例全PASS、无SKIP，产品树 `6e91498aed0be8e3b81165f4408b78d3e2d5d864`。后续只有文档变化，未重复产品测试。PM运行实际Core PID1403553/starttime78102124；[完整命令与证据](https://github.com/wcyws/xui/pull/1349#issuecomment-5749223957)。PM负责merge、归档及唯一分支/干净目录回收。
