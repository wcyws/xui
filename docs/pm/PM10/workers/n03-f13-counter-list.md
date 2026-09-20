# N03-F13 — CounterRepo.List

PM10 / N03-F13 (2 points), tracking #715, coordination #1346.

Provide the real read-only SQLite CounterRepo.List prerequisite for N05-F06/F07. Existing collection #1349 remains delivered; F07 is not delivered here.

Frozen interface: `List(filter CounterFilter) ([]TrafficCounter, error)`; package-local exported `CounterFilter{ScopeType string; ScopeID string}`. Empty fields mean unrestricted, nonempty fields are exact parameterized equality combined with AND (no trimming, case conversion, or scope enum validation). Order `scope_type ASC, scope_id ASC`. Return all persisted fields, non-nil empty collection on no match, nil collection on query/scan/iteration/time parse failure with original cause. Use existing CounterRepo DB ownership and diagnostics style; no new context argument. Never remeasure node inbound/outbound lanes as user upload/download.

Worker allowlist: internal/node/state/counters/list.go, list_test.go; docs/pm/PM10/workers/n03-f13-counter-list.md. PM only: docs/pm/PM10/README.md and N03-F13 input/output/state entries in docs/catalog/FUNCTION_CONTRACTS.md and active_function_ownership.csv. Calls/Caller/ID/points/owner unchanged. No other Function/shared DTO/schema/migration/Get/AddDelta/collection changes or business deletion.

Evidence: production MigrateStateDB real SQLite; seed a few existing scopes with Get/AddDelta, list all/filter/AND in explicit order with every field preserved, empty collection, close/reopen unchanged counters and migration state; genuine SQLite read and timestamp parse errors preserve cause and return no partial list. Focused counter package only, no full-repo test/lint or official Core rerun.

Reference: XUI actual internal/controller/store/tasks/list.go at 300480efa9dff25eb0da1524fcd1d7b32bfc1cd7 for optional exact filters/AND and nil-on-error; internal/controller/store/nodes/list.go at baseline ef1f43d22d010c4a3882ceeabc124b885b195353 for stable identity order. Existing counters/repository.go, migration traffic_counters and PM10 Get/independent cycle docs fix fields/error/ownership semantics. Do not copy Task status validation, context, paging or unrelated lifecycle machinery.

PM 01a0be64-a34a-71c1-91a2-07694492392e: assigned 7a5d, verified Astra/medium, danger-full-access/never, capi own HOME/CODEX_HOME/gh/sudo; baseline ef1f43d2. One formal Luna/max Worker will be created and verified. PM independently accepts/merges and closes Worker resources. No workaround/debt. No N05-F06/F07, PM09/IPC, ledger, eligibility, reset/quota, timer, Push/Apply.

Zcode: none (next required provider; #287 no new accepted Reference ID, #288/#289/#292 UI/asset/export triggers unchanged). Existing preservation resources untouched.

## Worker route/current

Follow docs/README.md unique startup chain: requirements → dialogue index → archive index → this Worker task route/current → fresh Role/Git/GitHub/code. Issue #1350; unique branch codex/pm10-n03-f13-counter-list-1350. Read only relevant Get and independent cycle technical evidence; older unimplemented N05-F01 wording is superseded by #1349. PM owns correcting those two files. Maintain this task with actual implementation, command/results, commit and handoff; report needed README/index changes to PM. Worker does not read/manage/wait for Zcode. Conflicts go Worker → PM → Supervisor, not guessed product behavior.

State: frozen; Worker startup pending verification.
