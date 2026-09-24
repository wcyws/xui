# N10-F06 BuildNodeSnapshot

[PM README](../README.md) · [Function #1379](https://github.com/wcyws/xui/issues/1379) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [Supervisor #1377](https://github.com/wcyws/xui/issues/1377).

## Route, ownership and current

Follow assigned cwd docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/current → fresh Role/Git/GitHub/catalog/production code. Read DELIVERY/GITHUB fully. Use only App assigned cwd, never /work/xui or a replacement worktree. Use current Linux user's own HOME/CODEX_HOME/config/gh/sudo; danger-full-access/never. Worker model and reasoning follow the current [DELIVERY matrix](../../../core/DELIVERY.md#role-模型与-session-生命周期). Worker does not read/manage/wait for Zcode.

PM `01a0bf36-d195-78f2-801b-ef1389b4c5d0`, actual Astra/medium, assigned4116, capi own environment with sudo uid0. Source base `f028dc41be8022facac865d92558aed59ea588a5`. One branch `codex/pm09-n10-f06-build-node-snapshot`, one Function Issue and [product PR #1380](https://github.com/wcyws/xui/pull/1380). PM permanently owns this Function and exclusively integrates both catalog entries. Worker `01a0bf3a-0aa5-7f40-ad12-a5bd3c7a649d` naturally completed/error=null (latest turn `01a0bf3a-0d1c-70c0-8cc7-4ebcc70283a1`) and was archived with App readback; its assigned cwd was `/home/capi/.codex/worktrees/9b10/xui`, actual Luna/max and danger-full-access/never; implementation and evidence are recorded below.

Worker edits only `internal/node/metrics/node_snapshot.go`, `internal/node/metrics/node_snapshot_test.go`, and this task file. All DTOs stay in node_snapshot.go; no extra DTO file required. PM additionally edits `docs/pm/PM09/README.md` and only N10-F06 signature/Input/Output/State/Result fields in `docs/catalog/FUNCTION_CONTRACTS.md` and `active_function_ownership.csv`. Keep 534 entries, points, owner, calls/callers and every other Function unchanged.

## Frozen Go contract

```go
func BuildNodeSnapshot(ctx context.Context, collectors NodeSnapshotCollectors) NodeSnapshot

type NodeSnapshotCollectors struct {
    System func() SystemMetrics
    Xray func(context.Context) XrayMetrics
    RunningConfig func() (*stateslots.RunningConfigState, error)
    Traffic func() (trafficcontract.TrafficContributionSnapshot, error)
    Certificates func() ([]cert.CertificateSnapshot, error)
}
type SnapshotSection[T any] struct {
    Value T
    Duration time.Duration
    Err error
}
type NodeSnapshot struct {
    System SnapshotSection[SystemMetrics]
    Xray SnapshotSection[XrayMetrics]
    RunningConfig SnapshotSection[*stateslots.RunningConfigState]
    Traffic SnapshotSection[trafficcontract.TrafficContributionSnapshot]
    Certificates SnapshotSection[[]cert.CertificateSnapshot]
}
```

One synchronous call invokes each supplied existing collector exactly once, in F01→F02→F03→F04→F05 order. Caller supplies all five nonnil function values; no nil/reflection/panic recovery machinery. Pass the exact context to F02, without cancellation short-circuiting independent collectors. Measure each call separately with time.Now/time.Since; Duration is elapsed call time, not source freshness, write time or unified observation time. Use five explicit calls, no executor/registry/generic invocation framework.

Preserve Value and exact Err together for F03/F04/F05, including value plus failure. F01/F02 return no error object: their outer Err stays nil and internal Unavailable maps/pointers are retained unchanged. Nil outer Err does not mean all internal fields succeeded or imply ready. No top-level all-or-nothing error, joined error, error string conversion or swallowed cause. Normal nil running state, traffic node:null/three nonnil empty slices, and nonnil empty certificate list stay distinguishable from failure. PM10 owns TrafficContributionSnapshot; PM12 owns CertificateSnapshot/CertificateSnapshotError/InstallationResult. Do not copy their types or mutate their values/slices/pointers.

This is a local typed Go contract; wire encoding belongs to a later Function. Do not add custom JSON/error codecs or claim transport compatibility. No outer node identity/readiness/time inferred from one segment. Controller telemetry.NodeSnapshot remains node_id/state/observed_at readiness. No ready determination, cache/retry/background, extra timestamps, atomic observation claim, logging system or state writes.

## Actual providers and minimum proof

Bind System to CollectSystemMetrics and Xray to NewXrayMetricsCollector().CollectXrayMetrics. Use one production OpenStateDB/MigrateStateDB database, caller-owned lifecycle and same-DB Meta node.id. RunningConfigRepo→slots.NewRunningConfigService→NewRunningConfigSnapshotCollector; CounterRepo→traffic.NewTrafficSnapshotter(nodeID, repo)→NewTrafficSnapshotCollector; cert.NewCertificateSnapshotReader(meta)→NewCertificateSnapshotCollector. F06 calls these collectors, never their lower dependencies directly.

A compact real integration test calls all five real sources together. Start with absent running state/counters/cert metadata. Populate running observation via existing repository, old four-scope counters via existing CounterRepo, and certificate via real local candidate PEM/key→production InstallCertificateFiles; never seed certificate JSON as producer. Check exact source fields, old/previously unbound client contribution and distinct row UpdatedAt, actual PEM DNSNames/NotAfter and persisted LastResult. Query-only/read-before-after evidence proves F06 is read-only. Real missing PEM and SQLite failures retain typed causes and independent successful sections. Local OS/Core may honestly return Unavailable; no successful systemd fixture is required here. Reuse existing test helpers where practical without editing upstream tests.

A separate minimal controlled invocation proves order/one call, exact context, original pointers/slice backing/maps and exact errors, value plus error, and per-call durations. Tests should detect short-circuiting or measuring whole-build duration for each segment; avoid timing microprecision or upstream matrices. Run `/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/node/metrics -run '^TestBuildNodeSnapshot'`, gofmt and diff-check. PM independently reads and runs fixed head.

Multi-source observations are nearby, not atomic. Traffic row UpdatedAt is persisted write time; old cumulative and unbound rows remain, 90-second readiness does not discard unaccounted contributions. Center B watermark/eligibility remain PM10. Current PEM and last persisted install result are not cross-media atomic. No CA/DNS, full ACME, Core-loaded, actual systemd deployment, IPC/SSH/polling or Agent assembly claims. Historical F02 IPv6 evidence was fixture-only. No authorized incomplete debt or business deletion.

## Reference and predecessor evidence

PM actually fetched/read `MHSanaei/3x-ui` commit `2730e4d071ae7d05225d44930463fccfa89b630e`, `internal/web/service/server.go:67–142,462–676`, under assigned ignored reference_projects. Status/GetStatus composes named system/Core observations and continues independent reads. Adopt named composition and independent continuation; reject log-only failure becoming zero, cache/history-dependent rates, background CPU timeout, public-IP probing, extra panel fields and inferred ready. This source plus existing XUI collectors suffices; no new Reference ID or manifest change. Worker reads the same pinned source (fetch raw if absent), records adoption/rejection, and follows current XUI semantics over Reference.

Read current interfaces/evidence in [F01](n10-f01-collect-system-metrics.md), [F02](n10-f02-collect-xray-metrics.md), [F03](n10-f03-collect-slot-snapshot.md), [F04](n10-f04-collect-traffic-snapshot.md), [F05](n10-f05-collect-certificate-snapshot.md), and [PM12 F07](../../PM12/workers/N09-F07.md); #1374/#1376 are merged provider/collector evidence, not work to repeat. Read [high-level inheritance](https://github.com/wcyws/xui/issues/1371#issuecomment-5750390343) and [dependency decision](https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665), whose install→reader→collector recommendations are already delivered. Necessary production source: metrics collectors, slots/service.go, state/slots/repository.go, traffic/snapshot.go, state/counters repository/list, core Meta/migrate, cert installation/reader and shared traffic DTO. Do not expand historical startup instructions or rerun all predecessor tests.

## Documentation and lifecycle

Worker maintains this task's implementation, actual paths/Reference/test evidence and original Issue/PR; PM maintains README/current/index/necessary history and tracking/catalog. Remove stale task state, retain useful contracts/evidence and user wording. Cross-owner gaps require exact path/fact/impact to PM, then Supervisor; ordinary technical details are autonomous, genuine ownership/product conflict or unauthorized business deletion is escalated. F01-F05 product/docs, PM12/PM10/PM08/shared, migration/dependencies, Controller readiness, F07/IPC/SSH/polling/Agent are forbidden edits.

Worker final `59bab16965052bf9649887f93d1592c3b3778a3d` was clean/detached; PM cherry-picked it to the sole implementation branch. Worker lifecycle was verified naturally completed/error=null before archiving, with archived-list readback. PM owns original PR merge and targeted clean Worker worktree/branch reclamation; final Git facts are recorded in tracking #805. No next Function; PM task lifecycle belongs to Supervisor. Preserve c002/lock, six refs/pm17-preserve, old PM17 branches and /tmp/xui-pm17-f21-preservation/old-stack.bundle; no broad prune or old-stack merge/rebase/delete.

## Fixed implementation and verification (2026-09-20)

- Fresh environment: Linux user `capi` (`uid=1002`), `HOME=/home/capi`, `CODEX_HOME=/home/capi/.codex`; `sudo -n id` returned `uid=0(root) gid=0(root) groups=0(root)`. The assigned cwd was `/home/capi/.codex/worktrees/9b10/xui`; after `git fetch origin`, Worker switched clean detached HEAD to frozen setup `76151dfb78358adc6017c722ebcdec30ebdaeb02`. `gh` is authenticated as `wcyws` with repo scope. No shared `/work/xui`, alternate worktree, or preservation resource was touched.
- Implementation is limited to `internal/node/metrics/node_snapshot.go` and `internal/node/metrics/node_snapshot_test.go`. `BuildNodeSnapshot` has five explicit synchronous calls in F01→F05 order, passes the exact context to F02, measures each call with its own `time.Now`/`time.Since`, and stores original values/errors in the typed `SnapshotSection` fields. No readiness, identity, shared timestamp, wire codec, cache, retry, background work, executor, reflection, or state write was added.
- Real proof uses one production `OpenStateDB`/`MigrateStateDB` database, writes `node.id` through `MetaRepository`, then actually reads it back with `GetMeta` before constructing `TrafficSnapshotter`; it covers `RunningConfigRepo→RunningConfigService→F03`, `CounterRepo→TrafficSnapshotter→F04`, and local generated PEM/key→production `InstallCertificateFiles`→same-DB F07 reader→F05 collector. It covers empty state, persisted running configuration, old client plus inbound/outbound/node counters with distinct row `UpdatedAt`, actual PEM DNSNames/NotAfter and a direct comparison to F05's persisted `InstallationResult` including `Time`, `PRAGMA query_only` read-before-after, missing PEM, and an open-DB dropped-`node_meta` SQLite failure whose cause is `*modernc.org/sqlite.Error`/`SQLITE_ERROR`; independent sections remain.
- The real-source assertions require the F01 kernel section to be nonnil or carry a nonempty `Unavailable["kernel"]` cause, and the F02 runtime section to be nonnil or carry a nonempty `Unavailable["runtime"]` cause. The current container's non-systemd limitation remains explicit; no successful systemd/Core-loaded claim is made.
- The controlled proof covers one call each, order, exact F02 context, original running-state pointer/traffic node and slice backing/certificate slice and DNS-name backing, exact errors, retained F01/F02 maps, and per-call durations. Existing metrics test helpers were reused; no upstream test was changed.
- Reference read: `MHSanaei/3x-ui` commit `2730e4d071ae7d05225d44930463fccfa89b630e`, `internal/web/service/server.go:67-142,462-676` (fixed content read through GitHub API; PM rechecked the canonical commit SHA). Adopted named independent status sections and continuation after ordinary section failures. Rejected its historical/cache-dependent rates, background CPU timeout, public-IP probing, log-only failure-to-zero behavior, extra panel fields, and inferred readiness; current XUI collectors and this frozen contract remain authoritative.
- Verification from this cwd: `/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/node/metrics -run '^TestBuildNodeSnapshot'` — 3 PASS, 0 SKIP, 0.632s; `/usr/local/go/bin/gofmt -w internal/node/metrics/node_snapshot.go internal/node/metrics/node_snapshot_test.go`; `git diff --check` — PASS. No full-repository tests/lint or systemd/IPC/SSH/polling/Agent composition claim was made. PM owns the original Issue/PR and independent exact-head acceptance/merge.

## PM independent acceptance and handoff

[Public acceptance](https://github.com/wcyws/xui/pull/1380#issuecomment-5750483090): fixed integrated head `60074e2b84b4aaf981600848a5b0df6b5362d619`, Worker fixed/final `59bab16965052bf9649887f93d1592c3b3778a3d`; both metrics trees `6dd3cad44f14fcf0805b6caa639d4ebdbcf1ca74`. PM read both new files and relevant real sources and independently ran the exact targeted command above in assigned4116: 3 PASS, 0 SKIP, 0.598s. gofmt/diff checks PASS. Before the fixed head, PM requested test-only source/cause assertions within the existing three cases; production body needed no repair. All five collectors are invoked for every build, original DTO/cause and independent success remain, and per-call durations do not imply atomicity or readiness.

Final authorized surface: two new metrics files, PM09 README/task and two catalogs changing only N10-F06 signature/input/output/state/error. All 534 rows, points, ownership, other fields/Functions and calls/callers unchanged; MD/CSV match. README replaces old F05 execution state with delivered evidence and F06 current, updates outer-composition statements, and preserves earlier collector limits. The predecessor task files remain fixed delivery evidence; no edits outside the six-file allowlist or new history file. No business deletion or authorized incomplete debt.

Zcode: none (#287 no new accepted Reference manifest ID; #288 this local Go aggregate adds no accepted stable Dashboard/Nodes/Task wire DTO or independent corpus consumer; #289 no PM16 brief; #292 no formatter/version change; required mainline composition is ineligible). Fresh Reserve/public-return checks occur at natural closeout; no manufactured task or external wait. Remaining wire/N10-F07/IPC/SSH/polling/Agent, full ACME/Core-loaded and B watermark/eligibility work stays independent. Final merge/branch/worktree receipt lives in [tracking #805](https://github.com/wcyws/xui/issues/805).
