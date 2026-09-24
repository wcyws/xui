# N01-F01 production snapshot Agent entry slice

[PM01 current](../README.md) · [Function #1433](https://github.com/wcyws/xui/issues/1433) · [tracking #21](https://github.com/wcyws/xui/issues/21) · [PM09 consumer #805](https://github.com/wcyws/xui/issues/805).

## Frozen task and Role boundary

This is the smallest inseparable process composition slice of N01-F01: a real `xnode-agent` must serve the already delivered `snapshot` command from persistent Node sources. It does not complete N01-F01 or earn its five points. PM01 owns the sole branch `codex/pm01-n01-f01-production-snapshot-agent` and product PR; the Worker returns a detached commit to PM01. Initial source base was `ad2b0ddfaf22be225d884831b9a1dbe8b3b6b91d`; before dispatch PM01 integrated global document merge `d1a5fbf86b4d1e4df5d96af949a2cc9b2b5edf21` (#1434). Assigned Worker cwd: `/work/xui/.worktrees/worker-pm01-1433-snapshot-agent`, detached from the PM task setup commit; exact setup/head/thread and actual environment are recorded after creation.

Worker mailbox ID `WORKER-PM01-1433`, parent `PM01-1433`, shared DB `/work/xui/.local/role-mailbox/state.sqlite3`. Use [the unique startup chain](../../../README.md#唯一启动链), this task as Worker route, and [Role communication](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑). Confirm actual cwd, detached HEAD, model `gpt-6-sol`/effort `high`, full access/never, own capi environment and nonempty visible turn; then `report --kind status`. Worker sends blocked/decision/delivered to PM01 only, returns a committed exact head and naturally ends. PM01 alone contacts, accepts, merges, archives and reclaims Worker resources. Worker does not read, manage or wait for Zcode.

Worker may add or edit only these product files:

- `cmd/xnode-agent/main.go`
- `cmd/xnode-agent/main_test.go` if needed for the real process/signal proof
- `internal/node/agent/run.go`
- `internal/node/agent/run_test.go` if needed for the real RunAgent/startup proof

Worker may update this task file with actual implementation and evidence. PM01 alone edits PM01 README, catalog and the specifically authorized PM09 README fields. Do not change existing provider/common/CLI, shared DTO, schema/migration, Controller, `go.mod` or other paths. Business code deletion needs PM01 escalation before action. Preserve shared root/`.local`, c002 and lock, six `refs/pm17-preserve` refs, old stack/bundle and role-probe resources. No other historical task or Role is active for this slice.

## Exact entry and data path

```go
// internal/node/agent/run.go, package agent (Linux Node entry)
func RunAgent(ctx context.Context, cfg AgentConfig) error
```

`cmd/xnode-agent/main.go` has the process `main()`: create a context canceled by SIGINT/SIGTERM, call the existing strict `agent.LoadAgentConfig()` once from `/etc/xui/agent/config.json`, then `agent.RunAgent(ctx, cfg)`. Report startup/serve error to stderr and exit nonzero. No config argument, environment or fallback source; no second config reader or new wire. `RunAgent` accepts the already loaded, validated `AgentConfig`; it does not implement reload or a scheduler.

`RunAgent` opens `cfg.StateDBPath` with `core.OpenStateDB`, migrates that same DB with `core.MigrateStateDB`, then reads `core.NodeIDMetaKey` through `core.NewMetaRepository(db).GetMeta`. Missing or blank persisted `node.id` fails startup; do not generate an identity. Bind all five existing real collectors, without sampling at construction:

1. `metrics.CollectSystemMetrics` and `metrics.NewXrayMetricsCollector().CollectXrayMetrics` observe the local Linux/systemd/Xray sources and retain truthful `Unavailable` fields.
2. `stateslots.NewRunningConfigRepo(db)` → `nodeslots.NewRunningConfigService` → `metrics.NewRunningConfigSnapshotCollector` reads persisted running state only.
3. `counters.NewCounterRepo(db)` plus the exact persisted node ID → `nodetraffic.NewTrafficSnapshotter` → `metrics.NewTrafficSnapshotCollector` exports already committed four-scope cumulative traffic, including old or unbound client rows and original per-row times.
4. `cert.NewCertificateSnapshotReader(meta)` → `metrics.NewCertificateSnapshotCollector` reads same-DB certificate associations and actual installed PEM facts, retaining the latest persisted result/time and source error.

Bind those functions into `metrics.NewNodeSnapshotService(metrics.NodeSnapshotCollectors{...})` (N10-F07), pass that service to `telemetry.NewSnapshotHandler` (N02-F08), register only `telemetry.CommandSnapshot` on a new `common.CommandRegistry`, and bind `common.ListenUnixSocket(cfg.IPCSocketPath)`. The existing `common.ServeCommands(ctx, listener, registry)` owns the accept loop, per-connection handler context/close and cancellation close semantics. The Agent closes its DB on every return and closes an owned listener on an unexpected serve return. No drain, generic lifecycle framework, extra command or periodic sampling.

Request and output stay `command.xui/v1` NDJSON and `data.schema_version=snapshot.xui/v1` with the original five typed `value/duration_ns/error` sections. The existing CLI transports the complete response bytes and request correlation. A source error remains in its own section while other sections succeed; `ok=true` means the command JSON was produced, not ready, applied, freshly collected or confirmed zero. Constructor binding in this entry is distinct from each request's actual N02-F08 → N10-F07 → N10-F06 → five-collector call chain. The only newly authorized catalog edges are N01-F01 → N03-F04, N01-F01 → N02-F08 and N01-F01 → N10-F07; retain all existing target calls, including the unfinished scheduler target.

## Errors, lifecycle and minimum proof

Wrap config, open, migration, identity lookup, registration, listen and unexpected serve failures with operation context and `%w` (or equivalent cause-preserving wrapping). Retain existing `DomainError`/`errors.Is` causes for missing metadata, DB/migration and occupied socket. An explicitly present blank ID has its own startup error. Early failure closes the opened DB; a successful context cancellation stops `ServeCommands`, removes the owned socket and releases DB. Do not add retry, fallback, new error taxonomy, policy/eligibility decision, Core counter reset or a second ledger.

Worker verifies the minimum real chain with a migrated Node SQLite/Meta `node.id`, running state, CounterRepo, actual local PEM installation/reader and real collectors through RunAgent/UDS. Prove five sections, original request ID and cumulative values, a certificate read failure retaining traffic, missing identity and occupied socket startup failures, and cancellation cleanup. The process signal must reach the RunAgent context in a real binary test or a PM-reproducible isolated process check. PM01 independently verifies the fixed head with real `xnode-agent` plus real `xnode snapshot --json` under an isolated canonical config, including strict config failure and process stop. Record prepared DB/PEM/socket UID/path permissions; no host production config is written. Use focused Go tests/build, gofmt and `git diff --check`; no upstream F03/F11/F05/F07 matrix.

The currently missing Bootstrap writer and same-compilation Core/API input, `User=xui` DB permissions, published download/deploy chain, remaining Agent schedulers/commands, Controller SSH/events polling, full latest/history/applied and B qualification remain separate. No incomplete debt is approved inside this slice.

## Sources and handoff

Read [PRODUCT Agent config, two-layer traffic, running confirmation and Core boundary](../../../core/PRODUCT.md), [ARCHITECTURE Node direction](../../../core/ARCHITECTURE.md), the complete selected [catalog contracts](../../../catalog/FUNCTION_CONTRACTS.md) and [snapshot/wire API](../../../catalog/API_COMMANDS.md), [ServeCommands contract](n01-f01-serve-agent-ipc.md), the strict loader and direct provider code/tasks (Node core/Meta, IPC common, PM09 N10-F01..F07/N02-F08, PM10 N05-F07, PM12 N09-F07), and existing `cmd/xnode/snapshot_test.go` fixture. Existing implementation and task evidence are inputs, not permission to edit those paths or revive old Roles.

Reference source actually read by PM01 and required for Worker: XTLS/Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d`, `install-release.sh:526-620` (explicit service `User`, `ExecStart`, `RuntimeDirectory`; do not copy its Xray unit or claim deployment); XTLS/Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`, `app/stats/command/command.go:164-184` (`QueryStats(reset=true)` clears counters; this slice only reads XUI's persistent totals). The accepted [Reviewer judgment](https://github.com/wcyws/xui/issues/1403#issuecomment-5811383173) and [Xboard URL correction](https://github.com/wcyws/xui/issues/1430#issuecomment-5811404141) set the cross-domain boundary. Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` `app/Jobs/TrafficFetchJob.php:32-49` shows a direct increment/Redis queue that XUI does not adopt.

Worker returns exact commit, changed paths, focused commands/results (including skipped count), actual process/cause evidence, Reference decisions and remaining boundary to PM01. PM01 then updates the permitted canonical/ownership fields and three edges, PM09 snapshot-only status and #805 handoff, README/task/#21, accepts the Worker, merges the sole PR and handles Role/branch/worktree closeout.
