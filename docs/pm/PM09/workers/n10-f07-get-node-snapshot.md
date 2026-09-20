# N10-F07 GetNodeSnapshot

[PM README](../README.md) · [Function #1381](https://github.com/wcyws/xui/issues/1381) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [coordination #1377](https://github.com/wcyws/xui/issues/1377).

## Route and ownership

Use assigned cwd docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/current → fresh Role/Git/GitHub/catalog/real code. Read DELIVERY/GITHUB. Worker uses only its App assigned cwd, current Linux user's own HOME/CODEX_HOME/config/gh and sudo; danger-full-access/never, Luna/max. Only PM-verified model unavailability permits same-task Terra/max, never a duplicate task. Worker does not read/manage/wait for Zcode.

PM 01a0bf47-b60c-79f1-815d-eea9dd6809fc is permanent owner and unique catalog integrator; assigned /home/capi/.codex/worktrees/50c4/xui, Astra/medium. Source base 40f41f8b930767d8c961f61125aa96c0c6c1886d; sole implementation branch codex/pm09-n10-f07-get-node-snapshot. Worker works detached from the PM frozen setup commit in its own assigned cwd, commits only its three allowed files and reports SHA; PM integrates onto the sole branch and manages PR/acceptance/merge/cleanup. No other implementation branch or PR.

Worker may edit only internal/node/metrics/get_node_snapshot.go, internal/node/metrics/get_node_snapshot_test.go, and this task. PM additionally owns docs/pm/PM09/README.md and only N10-F07 signature/Input/Output/State/Result-debug in docs/catalog/FUNCTION_CONTRACTS.md and active_function_ownership.csv. Keep 534 rows, points, owner, existing calls/callers and other Functions unchanged.

## Frozen API and behavior

```go
func NewNodeSnapshotService(collectors NodeSnapshotCollectors) *NodeSnapshotService
func (s *NodeSnapshotService) GetNodeSnapshot(ctx context.Context) NodeSnapshot
```

Use a private collectors NodeSnapshotCollectors field; constructor only binds the supplied struct, performs no observation, and owns no provider lifecycle. Caller supplies all five nonnil real function values using F06's existing collector struct. No additional interface/type/defaults/validation/fallback. The method directly returns BuildNodeSnapshot(ctx, s.collectors) once per invocation. Context is caller-owned and passed unchanged, not stored; F06 forwards it to F02. Repeated calls observe again. No per-call business payload. Match the existing Linux build constraint and package conventions.

Same metrics.NodeSnapshot, five SnapshotSection Value/Duration/Err, exact F03-F05 value plus error, pointers/slices/maps and F01/F02 internal Unavailable. Normal empty and real errors remain distinct; no top-level error or copied aggregate logic. Nil outer Err is not ready. Retain old/previously unbound contribution rows and original UpdatedAt; 90-second persisted readiness cannot discard unaccounted cumulative traffic. PM10 owns contribution DTO/B accounting; PM12 owns certificate DTO/error/InstallationResult. No new identity, shared sample time, atomic observation, cache/retry/background, writes or stdout/JSON/error codec. Wire/IPC/SSH/CLI/polling/Agent lifecycle and production assembly remain separate.

## Actual providers and minimum verification

Read F06 product and complete [task](n10-f06-build-node-snapshot.md), [final](https://github.com/wcyws/xui/issues/805#issuecomment-5750497059), [independent acceptance](https://github.com/wcyws/xui/pull/1380#issuecomment-5750483090). F06 #1379/#1380 and F01-F05 are delivered; never restore their Roles or change their files. Read only needed F01-F05 task interfaces and real providers: metrics collectors, Node core migration/Meta, running repository/service, CounterRepo/traffic snapshot, PM12 installation/reader. Existing Controller telemetry.NodeSnapshot is only three-field readiness.

Reuse newNodeSnapshotFixture, installNodeSnapshotCertificate and relevant helpers from node_snapshot_test.go without modifying it. Prove real GetNodeSnapshot→BuildNodeSnapshot→five bound collectors using same service across empty→populated→file or DB failure. One production migrated SQLite DB/Meta node.id readback feeds running repository/service/collector, CounterRepo/snapshotter/collector and actual generated local PEM/key→InstallCertificateFiles→same Meta reader→certificate collector. No certificate JSON producer, mock-only proof or substituted provider. Preserve successful data, normal empty, exact current certificate facts and persisted result/time, old contribution values/row time, concrete file or SQLite cause and independent successes. Require actual OS/Core observation or nonempty Unavailable. A compact controlled test proves no constructor sampling, once/order on repeated calls, exact changing caller contexts, and original DTO/value+error identity. F06 already owns per-source duration algorithm; do not repeat its upstream matrix.

Run /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/node/metrics -run '^TestGetNodeSnapshot', gofmt and git diff --check. PM independently reads and runs fixed head. Current container is non-systemd; historical IPv6 success was fixture-only. No production CA/full ACME/Core-loaded/systemd/transport/full Agent claim. No full repository tests/lint or invented coverage gate.

## Reference decision

PM actually fetched and read MHSanaei/3x-ui commit 2730e4d071ae7d05225d44930463fccfa89b630e, internal/web/service/server.go:67-215,258-275,462-676 (Status, ServerService, LastStatus, RefreshStatus/GetStatus). Worker reads pinned source through GitHub API/raw if absent. Adopt bound service/structured return and named independent observations; XUI delegates aggregation to existing F06 instead of copying Reference's assembly. Reject LastStatus/cache/history-dependent rates, background CPU/public-IP, log-only failure-to-zero, extra panel fields and inferred ready. Existing XUI NewTrafficSnapshotCollector/NewCertificateSnapshotCollector supply the minimal constructor style. No new manifest ID or additional Reference research needed.

## Documentation and closeout

Worker maintains this task's current status, actual environment, implementation, Reference, paths and minimal evidence; remove stale execution prose and retain useful contract/evidence. PM maintains README/current/index and tracking/catalog, independently accepts, merges, verifies natural completed/error=null, archives/readbacks Worker and reclaims only clean exact resources. Cross-owner document gaps go to PM with exact path/fact/impact, then Supervisor; do not silently ignore or edit outside allowlist. Ordinary technical choices autonomous; actual ownership/product conflict or business deletion reports scope/cause/impact before action. No new history file is required; predecessor tasks retain fixed evidence without edits.

Forbidden: F06/F01-F05 products or tasks, other PM packages/shared/migrations/go.mod/go.sum, Controller readiness, IPC/SSH/CLI/polling/Agent composition or another Function. Preserve c002/lock, six refs/pm17-preserve, old branches and /tmp/xui-pm17-f21-preservation/old-stack.bundle. No broad prune, alternate worktree, /work/xui edit or old-stack operation. No authorized incomplete debt. No next Function. PM lifecycle/shared main sync belong to Supervisor.
