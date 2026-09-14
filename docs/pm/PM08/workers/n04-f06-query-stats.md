# N04-F06 — QueryStats(pattern, reset)

## 交付来源

- Function: `N04-F06`
- PM owner: PM08
- Function Issue: [#734](https://github.com/wcyws/xui/issues/734)
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41)
- Unique product branch: `pm08/n04-f06-query-stats-734`
- Baseline: `origin/main@e669bb9b86590141dfee851af5af90658237579d` (includes PR #733)
- Fresh main sync: `origin/main@bcc149b359032511a5341935194a81d07ef3b1fa` (PR #738) was merged into this
  branch with no rebase before this governance update.
- Product PR: [#739](https://github.com/wcyws/xui/pull/739), base `main`, accepted product head
  `6386ce2a7619efbff6fad37d87e583d50207a20c`; merged as
  `1083beb9786406b8e63a55d0717af282b7a62faf`

## Goal and contract

The implemented PM08 Xray stats provider exposes:

```go
func NewStatsProvider(endpoint string) *StatsProvider
func (p *StatsProvider) QueryStats(ctx context.Context, pattern string, reset bool) ([]RawStat, error)
```

- Input: Xray stats name `pattern` and the Xray Stats API `reset` flag.
- Output: raw statistic name/value records; the minimum owned DTO is `RawStat{Name string, Value int64}`.
- Planned direct caller: PM10/N05-F01 `CollectTrafficOnce`; collector orchestration and production Agent wiring are not implemented.
- Runtime boundary: call the explicit loopback Xray gRPC API endpoint supplied to the PM08 service/client; do not read Agent config or add Agent wiring in this slice.
- Data flow: caller pattern/reset -> Xray Stats API query -> returned Xray stat name/value records -> `[]RawStat`.
- Error semantics: preserve the real query failure with `module=xray`, `function=QueryStats`, endpoint/phase context. A failed query returns an error and no success-shaped stats; it must not mutate or clear XUI local metering state. This package does not own local metering state.
- Reset semantics: forward `reset` exactly to Xray. Do not add XUI cycle-reset, raw-baseline, persistence, retry, fallback, or compensation behavior.

Current Function ownership and planned calls follow the active catalog; the concrete Go signature above includes context and error. The implemented transport queries the local Xray gRPC Stats API. The original delivery used Xray reference `XTLS/Xray-core` at tag `v26.7.28`, commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c`; the actual source files read for that delivery are listed below.

## 原交付范围

实现位于 `internal/node/xray/stats.go`、对应测试和私有 `stats/command` wire 包。
原 #734 的共享依赖例外仅用于 gRPC `v1.82.1` / protobuf `v1.36.11` pins；不是当前修改权限。
未导入 Xray module、手写传输、增加 retry/fallback 或 Agent/PM10 接线。
以下验证均属于原交付固定版本，本轮只修文档、未重跑产品测试。

## Not in this task

- PM10 stat-name parsing, delta computation, counter persistence, node-usage calculation, quota, or scheduler behavior.
- N05-F04/N03-F12 and N05-F01 orchestration/caller integration.
- Agent startup/config composition or sing-box/future Core adapters.
- Claiming a complete traffic collector or user-reachable traffic workflow.

## 文档与恢复

启动按 [docs/README 唯一链](../../../README.md#唯一启动链)及 [PM/Worker 路由](../../../routes/PM_INDEX.md)执行；按相关性读取本任务与直接依赖。模型、权限、实际 assigned cwd、自有配置认证和 Git/GitHub 生命周期统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)及 [GITHUB](../../../core/GITHUB.md)核验，不沿用旧账号、目录或 Session 指令。

维护本任务的接口和独有验证；失效内容直接删除，跨 ownership 问题报 PM08。

## Dependency decision

- Reference files read: `app/stats/command/command.proto`, `app/stats/command/command.pb.go`,
  `app/stats/command/command_grpc.pb.go`, `app/stats/command/command.go`,
  `main/commands/all/api/stats_query.go`, and `main/commands/all/api/shared.go`.
- Wire conclusion: Xray exposes `StatsService.QueryStats` at
  `/xray.app.stats.command.StatsService/QueryStats`; `QueryStatsRequest.Pattern` and `Reset_` are
  forwarded exactly, and the response contains repeated `Stat{Name, Value}` records.
- The fixed solution is to direct pin gRPC `v1.82.1` and protobuf `v1.36.11` in `go.mod`/`go.sum`, and copy
  the exact registered Reference proto/generated client files into a PM08-private subpackage under
  `internal/node/xray`. Do not import the Xray module, hand-write HTTP/2/gRPC/protobuf transport, add retry,
  or use fake/no-op behavior.
- The governance-only blocker is resolved. Issue #734 is CLOSED and tracking #41 remains OPEN; product PR #739 is
  merged into `main`.

## Implementation evidence (accepted)

- Fixed point: governance head `f90f5b88127b8e47d58ef0a4e55601f3f4fc779d`; accepted product head:
  `6386ce2a7619efbff6fad37d87e583d50207a20c`; implementation commit `00d4db1` (`feat(pm08): query Xray stats
  over gRPC`), current evidence commit `8ad7019`, PR/current link `a5e1f20`, reset-proof commit `8ea4f2d`, and
  accepted current evidence `6386ce2`.
- Product paths changed: `go.mod`, `go.sum`, `internal/node/xray/stats.go`,
  `internal/node/xray/stats_test.go`, and the private wire package files
  `internal/node/xray/stats/command/command.proto`, `command.pb.go`, and `command_grpc.pb.go`.
- Data flow: `NewStatsProvider(endpoint)` uses the caller-supplied endpoint and a real blocking loopback gRPC
  connection, invokes the Reference-generated `StatsService.QueryStats` client with exact `pattern/reset`, then
  maps repeated Xray `Stat{Name, Value}` records to `[]RawStat`. No Agent or PM10 wiring, local metering mutation,
  retry, fallback, or compensation was added.
- Query failures return nil stats and preserve the gRPC cause through an error containing
  `module=xray`, `function=QueryStats`, the quoted endpoint, and `phase=dial|query`.
- Reference: exact commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` (`v26.7.28`); the three copied files are
  byte-identical (`sha256`: proto `aadeb6b30e2bd13782896fa7addba101f522ea99438f9511aa4d8f1d62dcf58a`,
  protobuf Go `267c720f6f0a7a2c11481c86acf54805180f584e00db0ab2c0ed8fba20acc514`, gRPC Go
  `e32774d184b712365d149f5bd2a5c739bef27e543ae84b86066993da9dfc2c0e`). The official wire/client code was
  adopted; the Xray module and unrelated server/CLI/collector code were rejected.
- Dependencies: direct pins are only `google.golang.org/grpc v1.82.1` and
  `google.golang.org/protobuf v1.36.11`; `go mod tidy` added their required transitive module sums and did not
  add an Xray module.
- Verification passed: focused package test, `go test -count=100 ./internal/node/xray`, race, package and nested
  package vet, nested package test, `go vet ./...`, `go mod verify`, gofmt, `git diff --check`, Reference byte
  comparison, and exact allowed-path review; the real success proof asserts both `reset=true` and `reset=false`.
- PM08 fixed-head acceptance is GREEN: independent Standards review `0 hard / 0 smell`; independent Spec review
  `PASS / 0 blockers`. PM validation accepted product head `6386ce2a7619efbff6fad37d87e583d50207a20c` and found no
  implementation or scope blocker.
- Original full-suite boundary: `go test ./...` had only the pre-existing N02-F01 root permission-probe failure; PM reproduced
  the same failure unchanged on clean `origin/main@bcc149b359032511a5341935194a81d07ef3b1fa`. This is not an
  N04-F06 regression.
- Product PR #739 is the only product PR and was merged as
  `1083beb9786406b8e63a55d0717af282b7a62faf`; Function Issue #734 closed and tracking #41 remains OPEN.
- Remaining boundary: PM10/N05-F01 still owns stat-name parsing, delta/counter/collector orchestration and caller
  wiring; this leaf only provides raw Xray stats.

## Lifecycle closeout

- Final PR head after acceptance current sync: `3aff2ffa3c226296740060371dbf38d4ddb1139b`.
- Product merge: PR #739 -> `main` at `1083beb9786406b8e63a55d0717af282b7a62faf`.
- Function Issue #734: CLOSED; PM08 tracking #41: OPEN.
- Product branch `pm08/n04-f06-query-stats-734`: remote and local refs deleted after merge ancestry verification.
- Downstream handoff: PM10/N05-F01 may consume `NewStatsProvider(endpoint)` and
  `QueryStats(ctx, pattern, reset)` for raw Xray name/value records. N05-F04 → N03-F12 已由
  [PR #814](https://github.com/wcyws/xui/pull/814) 闭合：directional totals、独立 cycle delta、raw baseline 与 boot ID
  在同一 SQLite statement 提交，service 原样单次转发；见 [PM10 接口与证据](../../PM10/workers/n03-f12-n05-f04-independent-cycle-delta.md)。
  该 provider 依赖不再等待；N05-F01 采集编排与 Agent 接线仍缺，不能宣称完整采集链。
- No next Function was started.
