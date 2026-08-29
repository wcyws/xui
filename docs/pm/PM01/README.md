# PM01 — Node Platform Foundation

PM01 owns `cmd/xnode`, `cmd/xnode-agent`, `internal/contracts/command`, `internal/node/install`,
`internal/node/agent`, `internal/node/ipc/common`, `internal/node/state/core`, and
`migrations/node/core`. The stable scope remains 24 Function IDs / 68 points; corrections do not add a
Function ID or points. Detailed completed lifecycle history is indexed in
[`../../archive/2026-08-29_PM01_CURRENT_PRE_V5_ASSERTION_CORRECTION.md`](../../archive/2026-08-29_PM01_CURRENT_PRE_V5_ASSERTION_CORRECTION.md)
and the task files under [`workers/`](workers/).

## Active current — N03-F02 production v5 consumer assertions correction

- Status: PM accepted at product head `b657f405d51e92b46689f94266e6e359c1d36b82`; Draft PR
  [#826](https://github.com/wcyws/xui/pull/826) is ready to convert for merge. Active Worker is none while PM01
  completes the ordinary product lifecycle.
- Fresh baseline: `origin/main@d0b156bc239c98e934c7d5fe4e70767ae89d289e`; PM branch
  `pm01/n03-f02-v5-consumer-assertions`; tracking Issue [#21](https://github.com/wcyws/xui/issues/21);
  reused Function correction Issue [#817](https://github.com/wcyws/xui/issues/817) is OPEN.
- Replacement recovery: original PM Session `01a04938-f6c5-72a3-adea-4ef3b758ae36` ended its only turn with a
  root-account usage-limit failure. Replacement PM01 Session `01a04ad7-821f-7160-9520-138fd1beec66` preserved and
  resumed the same Issue/branch/PR and the same unique Worker Session; no replacement Worker or duplicate GitHub
  object was created.
- Worker lifecycle: unique formal Worker Session `01a0493e-6045-78a2-99e3-094f22ac023c`
  (`gpt-5.6-luna / max`, root-owned full access, approval `never`, assigned worktree
  `/root/.codex/worktrees/081d/xui`) recovered from the same usage-limit interruption and pushed final evidence head
  `f066c004a48a4692a7121938e1978efdbb806639`. PM fixed-head review is Standards 0 hard/0 smells and Spec 0 findings.
- Purpose: correct PM01-owned production migration consumer assertions in
  `internal/node/state/core/migrate_test.go`. This is maintenance of existing N03-F02 tests, not a new N03-F02
  capability and not a reimplementation of the production runner.
- Production contract already present on `origin/main`: `MigrateStateDB` combines existing core v1, PM10 traffic
  v2/v3/v5, and PM08 slots v4 definitions, then normalizes and sorts them into v1→v5. PM10 owns
  `CurrentTrafficPolicyCollectionMigrationVersion = 5` and its migration behavior; PM01 only consumes it.
- Fresh RED evidence: `go test ./internal/node/state/core -count=1` fails exactly five migration-test scenarios
  because they still expect four applied migrations/current v4 or historical v2/v3 only: fresh DB, idempotent
  second run, reopen, historical v1+v4 upgrade/replay, and rollback/retry.
- Required correction: make those existing scenarios assert the real v1→v5 sequence and current v5, preferring
  existing migration constants. Preserve current production behavior, transaction/metadata/error semantics, data
  retention, and test intent.
- Allowed product path: only `internal/node/state/core/migrate_test.go`. Worker document:
  [`workers/n03-f02-v5-consumer-assertions.md`](workers/n03-f02-v5-consumer-assertions.md).
- Read-only dependencies: `internal/node/state/core/migrate.go`, `migrations/node/{core,traffic,slots}/**`, PM10
  v5 provider implementation/tests, and active N03-F02 catalog/call edges.
- Explicitly out of scope: production migration implementation; PM10 contract/migrations; PM09
  `internal/node/metrics` v5 assertion; PM08 deploy/N08-F04; N05-F01; C23-F09; IPC permission probe;
  identity/compiler; scheduler/telemetry/quota; other Function or global canonical work. Failures from those areas
  do not expand this correction.
- Validation target: focused migration tests, affected package test/race, `go build`/`go vet` for the affected
  package, gofmt/diff/path checks, and migration-order/data-flow review. No business/fallback/compatibility code is
  expected to be deleted.
- PM fresh acceptance passed at Worker final head: focused migration tests, affected package tests and race,
  affected build/vet, traffic-policy consumer package test, gofmt, diff-check, and exact two-path Worker allowlist.
  No production behavior, Function accounting, fallback, compatibility path, blocker, or technical debt changed.
- Lifecycle owner: this PM creates and manages exactly one `gpt-5.6-luna / max` formal Worker, performs fixed-head
  review and same-Worker repair if needed, merges the ordinary product PR, closes #817, updates #21/current,
  archives the Worker, and recovers the clean Worker worktree plus merged local/remote product branch.

## Current dependencies and handoff

- Provider: PM10 `migrations/node/traffic.Definitions()` and
  `CurrentTrafficPolicyCollectionMigrationVersion`; consumer: PM01 `MigrateStateDB` tests only.
- Active call edges remain `N00-F01 -> N03-F02` and `N01-F01 -> N03-F02`; this correction changes neither edge,
  production code, nor Function accounting.
- Cross-ownership stale assertions remain with their owners. PM09 metrics and any PM08/IPC failures must be handed
  off precisely rather than changed here.
- No product-decision blocker or planned technical debt exists for this bounded correction.

## Current/history routing

- The PM route remains [`../../routes/PM_INDEX.md`](../../routes/PM_INDEX.md); its PM01 ownership and one-Active-
  Worker rules are current and need no semantic change.
- The pre-correction PM01 snapshot and prior lifecycle evidence are preserved in the archive entry linked above;
  archive discovery is synchronized in [`../../archive/README.md`](../../archive/README.md).
- Historical N03-F02 v4/traffic composition evidence remains available in
  [`workers/n03-f02-slot-migration-composition.md`](workers/n03-f02-slot-migration-composition.md) and
  [`workers/n03-f02-traffic-migration-composition.md`](workers/n03-f02-traffic-migration-composition.md), but neither
  is a second active task or contract.
