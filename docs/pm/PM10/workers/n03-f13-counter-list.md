# N03-F13 — CounterRepo.List

PM10 / N03-F13 (2 points), tracking #715, coordination #1346, Issue #1350.

## Current contract

`List(filter CounterFilter) ([]TrafficCounter, error)` is a read-only prerequisite for N05-F06/F07. `CounterFilter` is exported from the counters package with `ScopeType string` and `ScopeID string`. Empty fields are unrestricted; nonempty fields use exact parameterized equality combined with `AND` (no trimming, case conversion, or scope enum validation). Results are ordered by `scope_type ASC, scope_id ASC` and contain every persisted `traffic_counters` field. A no-match result is a non-nil empty collection. Query, scan, iteration, or RFC3339Nano timestamp parse failures return a nil collection and a DomainError that preserves the original cause. The method uses the caller-owned, already-open and migrated DB, has no context argument, and never remeasures node inbound/outbound lanes as user upload/download.

The Worker allowlist was `internal/node/state/counters/list.go`, `internal/node/state/counters/list_test.go`, and this task file. No Get/AddDelta, schema/migration, collection, shared DTO, or other Function code was changed. PM owns `docs/pm/PM10/README.md` and the N03-F13 input/output/state entries in `docs/catalog/FUNCTION_CONTRACTS.md` and `docs/catalog/active_function_ownership.csv`; Calls/Caller/ID/points/owner remain unchanged.

## Implementation and evidence

Implementation commits: `924e24f36722674433c272db81d8645da6361258` (implementation and first evidence) and final product head `25f7e109e7a638f67cbd149657237de930b362ed` (reopen/cause evidence and rows-close cleanup), on the detached Worker checkout for `codex/pm10-n03-f13-counter-list-1350` based on frozen task commit `d4d94859b586080971978eccf2d0d105d512a236`.

`list.go` builds only the two optional exact predicates, scans all nine stored columns, parses `updated_at` with `time.Parse(time.RFC3339Nano, ...)`, returns a non-nil empty slice on success, and discards partial rows on every read/parse failure while wrapping the cause in the package diagnostic event/code. `list_test.go` uses production `OpenStateDB` and `MigrateStateDB` with real SQLite and proves shuffled scopes, all/filter/AND/exact matching, stable order, all fields including independent cycle/raw/boot/time values, empty results, pre-close and post-reopen List/Get equality, unchanged migration metadata, a genuine unmigrated SQLite `*sqlite.Error` with `SQLITE_ERROR`, and malformed timestamp cause/no-partial-result behavior.

Verification results:

- `/usr/local/go/bin/go test -count=1 ./internal/node/state/counters` — PASS.
- `/usr/local/go/bin/go vet ./internal/node/state/counters` — PASS.
- `/usr/local/go/bin/gofmt -w internal/node/state/counters/list.go internal/node/state/counters/list_test.go` and `git diff --check` — PASS.

The shell did not expose `go` on `PATH`; `/usr/local/go/bin/go` was present and used for the reproducible focused commands. No full-repository test/lint, official Core rerun, PR, or Issue mutation was performed by the Worker.

## Reference and handoff

The implementation follows XUI `internal/controller/store/tasks/list.go` at `300480efa9dff25eb0da1524fcd1d7b32bfc1cd7` for optional exact filters/AND and nil-on-error, and `internal/controller/store/nodes/list.go` at baseline `ef1f43d22d010c4a3882ceeabc124b885b195353` for deterministic ordering. `internal/node/state/counters/repository.go`, the production `traffic_counters` migration, [N03-F10 Get](n03-f10-counter-get.md), and [N03-F12/N05-F04 independent cycle/raw writeback](n03-f12-n05-f04-independent-cycle-delta.md) define the fields, errors, DB ownership, and persisted lane semantics. Existing collection #1349 remains delivered; N05-F06/F07, PM09/IPC, ledger, eligibility, reset/quota, timer, Push, and Apply are outside this task.

## PM acceptance and lifecycle

[PR #1351](https://github.com/wcyws/xui/pull/1351), [Issue #1350](https://github.com/wcyws/xui/issues/1350), [tracking #715](https://github.com/wcyws/xui/issues/715). PM independently accepted fixed head `da79f1b116fb20eba5345b6290dfca1804928390`: `/usr/local/go/bin/go test ./internal/node/state/counters -run '^TestCounterRepoList' -count=1 -v` passed 3 main cases and 4 filter subcases (0.023s), no SKIP. [Acceptance evidence](https://github.com/wcyws/xui/pull/1351#issuecomment-5749332273). Accepted and Worker product counters tree is `f5400de6ceb50fee959a5c6454c9eddcbd64c57c`; subsequent PM changes are documentation only.

Worker `01a0be67-275b-7462-8841-7a3daea6b0a3`, actual Luna/max/full-access/never/capi, assigned 6137, naturally completed with error=null and final head `df0e4336d61d846ec2a7ed9cc9149e3c0865db67`; PM archived natively and verified the archived listing. PM owns final merge and clean resource reclamation, recorded on #715. PM archive belongs to Supervisor. No workaround/debt.

PM aligned README/index and only N03-F13 input/output/state in both catalogs. Supervisor additionally authorized PM-only changes to Get task line 5 and independent-cycle task lines 7/9: acknowledge #1349 real caller delivery, retaining interfaces and original fixed historical evidence. No other document ownership was expanded. Existing [#1349 final evidence](https://github.com/wcyws/xui/issues/715#issuecomment-5749263393) remains preserved; this List provider does not deliver N05-F07 consumption.
