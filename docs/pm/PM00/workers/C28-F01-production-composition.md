# PM00 Worker current — C28-F01 production composition

## Identity and scope

- Function: `C28-F01`; Issue [#1155](https://github.com/wcyws/xui/issues/1155); PM tracking [#17](https://github.com/wcyws/xui/issues/17).
- Worker Session/task: `01a090d4-2d6e-7d13-9164-f26bfbf5d392`; runtime requested by PM00: `gpt-5.6-luna/max`.
- Source base: `4b1029aa02230e5e4b78cebc208c184a3145ddbe`.
- Branch: `pm00/c28-f01-snapshot-production-composition`.
- Allowed implementation/docs paths are exactly those in Issue #1155; this Worker changed only the four implementation/test files and this current plus the PM00 current entry.
- No existing C01-F35/C01-F36 definition, C28-F01 reader, C02-F58/C29-F01 wire, Task/C06-F09/C28-F04 path, configuration, polling, schema, fallback, mock, or no-op was changed.

## Current status

Implementation is Ready for PM00 fixed-head acceptance. Implementation head is `b495e22` after two focused commits; this current file is carried by the current branch tip, and no PR has been created yet. Remaining lifecycle is push this branch, create the one ordinary product PR, and let PM00 perform fixed-head review/merge/cleanup. Unfinished product debt: none.

## Delivered composition

1. `internal/controller/app/migrations.go` registers the existing `migrations/controller/snapshots.Definitions()` after the existing Controller migrations. The real `RunControllerMigrations` path now applies and records `2007/create_node_snapshots` and creates `node_snapshots`.
2. `cmd/xpanel-controller/main.go` keeps the caller-owned migrated DB, creates one `storecore.Transactor`, binds the real Node repository and persisted Snapshot repository, constructs the existing `dashboard.NewPersistedSummaryReader(..., time.Now)`, and injects it as `app.Dependencies.DashboardSummaryReader`.

Shortest production chain:

`GET /api/v1/dashboard/summary → C29-F01 → C02-F58 → C28-F01 → C01-F36 → Controller SQLite node_snapshots`, with configured Nodes read by the real Node repository.

Failure semantics remain the existing reader contract: no configured Nodes, missing/incomplete/untrusted/stale/future Snapshot, provenance/freshness failure, or provider/read failure returns `unavailable`; a complete fresh set containing `offline` or `not_ready` returns `not_ready`; only a complete fresh all-`ready` set returns `ready`, preserving the earliest trusted `source.observed_at` and 90-second freshness.

## RED → GREEN evidence

- Migration RED: focused `RunControllerMigrations` test observed current/last migration `2006/create_tasks` and no `node_snapshots`.
- Migration GREEN: `RunControllerMigrations` now records/applies `2007/create_node_snapshots`; idempotent reopen, metadata, schema, and safe lifecycle assertions pass.
- Composition verification uses the public `app.BuildController` and `Controller.Services.DashboardSummaryReader` seams with real SQLite Node/Snapshot repositories and covers no Nodes, missing Snapshot, `offline`, `not_ready`, and all-`ready` cases.

## Commits and verification

- `ee90116` — `[PM00][C28-F01] register snapshot migration`.
- `b495e22` — `[PM00][C28-F01] compose persisted dashboard reader`.
- Focused pass: `go test ./internal/controller/app ./cmd/xpanel-controller ./internal/controller/dashboard ./internal/controller/store/nodes ./internal/controller/store/snapshots -count=1`.
- The real `runController`/HTTP composition test is present; it is skipped in this fresh checkout because the existing embedded SPA staging contains no `index.html`. The public real-repository composition matrix remains executable and green.
- `git diff --check` passed before both commits.
- Full `go test ./...` passed for all changed and Controller packages; the only failure was the unrelated out-of-scope `internal/node/ipc/common` root-sensitive permission-probe test, which expected an error but returned nil under uid 0. No forbidden path was changed.

## Fresh startup evidence

- Assigned cwd: `/root/.codex/worktrees/3086/xui`; independent linked worktree; branch is exact and clean at the last implementation checkpoint.
- Fresh baseline at repair: `HEAD == origin/main == 4b1029aa02230e5e4b78cebc208c184a3145ddbe`; GitHub auth was live as `wcyws` with repository scope; Issue #1155 was OPEN.
- Linux user/uid: `root/0`; `HOME=/root`; `CODEX_HOME=/root/.codex`; app filesystem unrestricted and approval policy `never`; root-level effective/bounding capabilities were present.
