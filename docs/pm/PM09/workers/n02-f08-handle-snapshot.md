# N02-F08 HandleSnapshot command JSON

[PM README](../README.md) · [Function #1385](https://github.com/wcyws/xui/issues/1385) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [coordination #1383](https://github.com/wcyws/xui/issues/1383).

## Route, ownership and current

Start from actual App assigned cwd docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/current → fresh Role/Git/GitHub/catalog/needed code. Read DELIVERY/GITHUB. Use only assigned cwd, never /work/xui or a replacement worktree. Current Linux user's own HOME/CODEX_HOME/config/gh/token/sudo; danger-full-access/never. Worker default Luna/max; PM may change the same task to Terra/max only on actual model unavailability. Worker never reads/manages/waits for Zcode.

PM 01a0bf7b-b1fb-7212-9a20-2e676d375262, actual Astra/medium, assigned ef80, capi own environment and sudo. Fresh source base 0bba274cc27d67143c2483ca75aaee1814b181a9. One product branch codex/pm09-n02-f08-handle-snapshot, #1385 and one PR; PM owns branch/PR/catalog integration. Worker works detached on PM setup commit in its assigned cwd and commits only own paths; no extra branch/PR. PM cherry-picks completed Worker commit.

Worker writes only internal/node/ipc/telemetry/snapshot_handler.go, snapshot_handler_test.go, and this task. Wire types stay in snapshot_handler.go, no third product file. PM additionally owns docs/pm/PM09/README.md and only N02-F08 name/signature, input, output, state and result/debug in docs/catalog/FUNCTION_CONTRACTS.md and active_function_ownership.csv. Keep 534 entries, points, owner, calls/callers and all other Functions unchanged.

## Frozen API and wire contract

Linux package telemetry. `const CommandSnapshot = "snapshot"`, diagnostic `EventCommandSnapshot = "CMD_SNAPSHOT"`, request decode code `CodeSnapshotRequestInvalid = "node.ipc_snapshot_request_invalid"` with operation `ipc.HandleSnapshot` using existing DomainError convention.

`type NodeSnapshotProvider interface { GetNodeSnapshot(context.Context) metrics.NodeSnapshot }`

`func NewSnapshotHandler(provider NodeSnapshotProvider) command.Handler`

Caller binds a nonnil real *metrics.NodeSnapshotService. Constructor only binds. Returned handler accepts the full command.CommandRequest bytes, decodes exactly like existing NewAgentHealthHandler/NewRuntimeStatusHandler, and invokes GetNodeSnapshot(ctx) once with exact caller context. No business arguments; standard example `{"schema_version":"command.xui/v1","request_id":"snapshot-1","command":"snapshot","payload":{}}`. Envelope/version/name validation and framing stay in common; no extra payload schema or options. The handler does not register itself or acquire dependencies/lifecycle.

Output top-level keys `system`, `xray`, `running_config`, `traffic`, `certificates`. Each section has always-present `value`, `duration_ns`, `error`. A private generic wire section preserves original typed Value unchanged, converts Duration to int64 nanoseconds without rounding, and encodes Err as nullable *string: nil→null, nonnil→the exact Error() string (including empty string). Use a small conversion helper and explicit five typed fields; no duplicate source DTOs, generic codec framework or error tree. Values retain upstream JSON tags/units/time formats. System/Xray Unavailable maps remain inside value even with error:null; empty nil running, node:null/three[] traffic and [] certificates remain their source values. Errors never become {}.

Marshal once. Section Err must not be returned as handler error: existing registry.HandleCommand would discard data. Valid snapshot response returns bytes,nil even with failed sections; command ok=true only indicates request/JSON output success, not readiness. Malformed request and JSON marshal failure return handler error via existing conventions. No joined top-level source error, ready flag, aggregate timestamp/node identity, caching/retry/background, source writes or logs. Value plus error and independent successes remain together.

Preserve PM10 TrafficContributionSnapshot and PM12 CertificateSnapshot/InstallationResult ownership. Old/unbound client rows and original per-row UpdatedAt remain; do not apply 90-second readiness filtering or infer confirmed zero. Current PEM and persisted LastResult, including Time, are separate non-atomic observations. Controller node_id/state/observed_at readiness stays separate.

## Necessary evidence and actual Reference

Read predecessor task contracts/evidence only: [F06](n10-f06-build-node-snapshot.md), [F07](n10-f07-get-node-snapshot.md); necessary sections in docs/archive/2026-09-20_USER_NODE_SNAPSHOT_TAKEOVER.md: F06/F07 final capabilities, natural closeout and quota recovery. [#1377 final](https://github.com/wcyws/xui/issues/1377#issuecomment-5750795601). They are delivered, never restore their Roles or inherit their stop-new-work instruction. Do not edit predecessor tasks.

PM fetched actual MHSanaei/3x-ui commit 2730e4d071ae7d05225d44930463fccfa89b630e, internal/web/controller/server.go:43-109 (status→LastStatus→jsonObj), internal/web/service/server.go:67-142,258-272,462-535. Worker reads these actual pinned files via raw/API if no local cache. Adopt thin named status adapter and independent typed observations. Reject LastStatus cache/background refresh, history/public-IP and log-only zero errors; XUI calls real F07 each request, retains causes, and uses existing command envelope. No new Reference manifest ID. Existing common/agent_health_handler.go, deployment/slot_list_handler.go, common/handle_command.go and command contract provide XUI conventions.

## Minimum proof

A compact real integration test exercises production N10-F07→new handler→existing CommandRegistry.HandleCommand through net.Pipe and decodes the full response. Use a single real OpenStateDB/MigrateStateDB, Meta node.id actual readback, running repository/service→collector, CounterRepo→TrafficSnapshotter→collector, local generated PEM/key→production InstallCertificateFiles→same Meta certificate reader→collector, real OS/Core observation or truthful Unavailable. Read existing metrics/node_snapshot_test.go and get_node_snapshot_test.go as examples but do not edit them; test-local minimal helpers in this new test file are allowed.

Observe normal empty then populated state, verify original running data, four-scope old/unbound contributions and distinct row times, current PEM facts and full persisted LastResult including Time. Query-only/readback proves read-only. Remove actual installed PEM and induce real SQLite cause on the same DB; require JSON-readable cause and remaining independent successes. No mock-only production proof or certificate metadata fixture replacing installer. Only smallest states needed for this wire layer; do not re-run upstream matrices.

A compact controlled provider test proves no constructor call, exact ctx/once, value+error, duration_ns exact values and Error() text/null, F01/F02 internal Unavailable intact. Include malformed request no-provider-call; no theoretical validation matrix. Run `/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/node/ipc/telemetry`, gofmt and diff-check. PM independently reads/runs fixed head. No full repo tests/lint, actual systemd, production Agent/remote SSH, CA/full ACME or Core-loaded claim.

## Documentation and closeout

Worker proactively maintains this task current/implementation/Reference/verification and provides fixed final commit plus actual environment/paths. Remove stale execution prose, retain useful contract and fixed evidence. PM maintains README current/index/history handoff, catalog and tracking, accepts/repairs/merges original PR, checks natural Worker terminal state then archives/readbacks and reclaims clean exact resources. PM final task archival belongs to Supervisor. Cross-owner current/route/index/history issues go to PM with exact path/fact/impact, then Supervisor; no unauthorized file editing. Ordinary technical choices autonomous; real ownership/product conflict or business deletion must be escalated before action.

Forbidden edits: metrics collectors/service/tests, PM10/PM12/shared command/common, production registration/composition/Agent/CLI/SSH/polling/parser/central persistence/schema/migrations/go.mod/go.sum or any other Function. No business deletion, fallback, new abstraction/lifecycle or authorized incomplete debt. No next Function. Preserve c002 and lock, six refs/pm17-preserve, old PM17 branches and /tmp/xui-pm17-f21-preservation/old-stack.bundle; no broad prune or old-stack merge/rebase/delete.
