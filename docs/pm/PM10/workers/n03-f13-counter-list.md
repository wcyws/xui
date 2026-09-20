# N03-F13 — CounterRepo.List

PM10 / N03-F13 (2 points), tracking #715, coordination #1346, Issue #1350.

## Current contract

`List(filter CounterFilter) ([]TrafficCounter, error)` is a read-only prerequisite for N05-F06/F07. `CounterFilter` is package-local and exported with `ScopeType string` and `ScopeID string`. Empty fields are unrestricted; nonempty fields use exact parameterized equality combined with `AND` (no trimming, case conversion, or scope enum validation). Results are ordered by `scope_type ASC, scope_id ASC` and contain every persisted `traffic_counters` field. A no-match result is a non-nil empty collection. Query, scan, iteration, or RFC3339Nano timestamp parse failures return a nil collection and a DomainError that preserves the original cause. The method uses the caller-owned, already-open and migrated DB, has no context argument, and never remeasures node inbound/outbound lanes as user upload/download.

The Worker allowlist was `internal/node/state/counters/list.go`, `internal/node/state/counters/list_test.go`, and this task file. No Get/AddDelta, schema/migration, collection, shared DTO, or other Function code was changed. PM owns `docs/pm/PM10/README.md` and the N03-F13 input/output/state entries in `docs/catalog/FUNCTION_CONTRACTS.md` and `docs/catalog/active_function_ownership.csv`; Calls/Caller/ID/points/owner remain unchanged.

## Implementation and evidence

Implementation commits: `924e24f36722674433c272db81d8645da6361258` (implementation and first evidence) and final product head `25f7e109e7a638f67cbd149657237de930b362ed` (reopen/cause evidence and rows-close cleanup), on the detached `codex/pm10-n03-f13-counter-list-1350` delivery checkout based on frozen task commit `d4d94859b586080971978eccf2d0d105d512a236`.

`list.go` builds only the two optional exact predicates, scans all nine stored columns, parses `updated_at` with `time.Parse(time.RFC3339Nano, ...)`, returns a non-nil empty slice on success, and discards partial rows on every read/parse failure while wrapping the cause in the package diagnostic event/code. `list_test.go` uses production `OpenStateDB` and `MigrateStateDB` with real SQLite and proves shuffled scopes, all/filter/AND/exact matching, stable order, all fields including independent cycle/raw/boot/time values, empty results, pre-close and post-reopen List/Get equality, unchanged migration metadata, a genuine unmigrated SQLite `*sqlite.Error` with `SQLITE_ERROR`, and malformed timestamp cause/no-partial-result behavior.

Verification results:

- `/usr/local/go/bin/go test -count=1 ./internal/node/state/counters` — PASS.
- `/usr/local/go/bin/go vet ./internal/node/state/counters` — PASS.
- `/usr/local/go/bin/gofmt -w internal/node/state/counters/list.go internal/node/state/counters/list_test.go` and `git diff --check` — PASS.

The shell did not expose `go` on `PATH`; `/usr/local/go/bin/go` was present and used for the reproducible focused commands. No full-repository test/lint, official Core rerun, PR, or Issue mutation was performed by the Worker.

## Reference and handoff

The implementation follows XUI `internal/controller/store/tasks/list.go` at `300480efa9dff25eb0da1524fcd1d7b32bfc1cd7` for optional exact filters/AND and nil-on-error, and `internal/controller/store/nodes/list.go` at baseline `ef1f43d22d010c4a3882ceeabc124b885b195353` for deterministic ordering. `internal/node/state/counters/repository.go`, the production `traffic_counters` migration, [N03-F10 Get](n03-f10-counter-get.md), and [N03-F12/N05-F04 independent cycle/raw writeback](n03-f12-n05-f04-independent-cycle-delta.md) define the fields, errors, DB ownership, and persisted lane semantics. Existing collection #1349 remains delivered; N05-F06/F07, PM09/IPC, ledger, eligibility, reset/quota, timer, Push, and Apply are outside this task.

PM must independently review this commit, update the PM README/catalog/Issue state, create and manage any product PR, and perform final acceptance. The Worker did not create a branch, PR, Issue, migration, workaround, or Zcode task.
