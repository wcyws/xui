# PM00 Worker evidence — C28-F01 production composition

## Identity and scope

- Function: `C28-F01`; Issue [#1155](https://github.com/wcyws/xui/issues/1155); PM tracking [#17](https://github.com/wcyws/xui/issues/17).
- Source base: `4b1029aa02230e5e4b78cebc208c184a3145ddbe`.
- Branch: `pm00/c28-f01-snapshot-production-composition`.
- Original changed paths are recorded in Issue #1155 and PR #1156: four implementation/test files plus this evidence and the PM00 README.
- No existing C01-F35/C01-F36 definition, C28-F01 reader, C02-F58/C29-F01 wire, Task/C06-F09/C28-F04 path, configuration, polling, schema, fallback, mock, or no-op was changed.

## Delivered status

PM00 accepted implementation head `b011851` in PR [#1156](https://github.com/wcyws/xui/pull/1156). PM00's staged-SPA verification executed the real `runController`/HTTP path and passed migration current `2007`, 16-route HTTP startup, persisted ready response, and clean cancellation. Unfinished product debt: none.

## Delivered composition

1. `internal/controller/app/migrations.go` registers the existing `migrations/controller/snapshots.Definitions()` after the existing Controller migrations. The real `RunControllerMigrations` path now applies and records `2007/create_node_snapshots` and creates `node_snapshots`.
2. `cmd/xpanel-controller/main.go` keeps the caller-owned migrated DB, creates one `storecore.Transactor`, binds the real Node repository and persisted Snapshot repository, constructs the existing `dashboard.NewPersistedSummaryReader(..., time.Now)`, and injects it as `app.Dependencies.DashboardSummaryReader`.

Shortest production chain:

`C29-F01 → GET /api/v1/dashboard/summary → C02-F58 → C28-F01 → C01-F36 → Controller SQLite node_snapshots`；C28-F01 还直接调用 C01-F10 NodeRepo.List 读取配置节点。

Failure semantics remain the existing reader contract: no configured Nodes, missing/incomplete/untrusted/stale/future Snapshot, provenance/freshness failure, or provider/read failure returns `unavailable`; a complete fresh set containing `offline` or `not_ready` returns `not_ready`; only a complete fresh all-`ready` set returns `ready`, preserving the earliest trusted `source.observed_at` and 90-second freshness.

## RED → GREEN evidence

- Migration RED: focused `RunControllerMigrations` test observed current/last migration `2006/create_tasks` and no `node_snapshots`.
- Migration GREEN: `RunControllerMigrations` now records/applies `2007/create_node_snapshots`; idempotent reopen, metadata, schema, and safe lifecycle assertions pass.
- Composition verification uses the public `app.BuildController` and `Controller.Services.DashboardSummaryReader` seams with real SQLite Node/Snapshot repositories and covers no Nodes, missing Snapshot, `offline`, `not_ready`, and all-`ready` cases.

## Commits and verification

- `ee90116` — `[PM00][C28-F01] register snapshot migration`.
- `b495e22` — `[PM00][C28-F01] compose persisted dashboard reader`.
- Focused pass: `go test ./internal/controller/app ./cmd/xpanel-controller ./internal/controller/dashboard ./internal/controller/store/nodes ./internal/controller/store/snapshots -count=1`.
- PM00 staged the production SPA and executed the real `runController`/HTTP composition test; it passed migration current `2007`, 16-route HTTP startup, persisted ready response, and clean cancellation.
- `git diff --check` passed before both commits.
- Full `go test ./...` passed for all changed and Controller packages; the only failure was the unrelated out-of-scope `internal/node/ipc/common` root-sensitive permission-probe test, which expected an error but returned nil under uid 0. No forbidden path was changed.
