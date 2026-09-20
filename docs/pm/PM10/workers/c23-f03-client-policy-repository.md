# C23-F03 — Global Client B policy repository prerequisite

## Delivery and scope

[Function #1343](https://github.com/wcyws/xui/issues/1343), [PR #1345](https://github.com/wcyws/xui/pull/1345), [PM tracking #715](https://github.com/wcyws/xui/issues/715), coordination #1342. Base `b8b500aed7ed57ad462738b11921677696e213fa`; unique branch `codex/pm10-c23-f03-client-policy-1343`. Product implementation `464ff1ddd92552f6ce005ce0077e7554b4c56012`; Worker documentation handoff `b2eccc2ba08eb80465c5abb013cdceb85a126540`. PM owns final integration, merge and lifecycle receipt in #715.

PM `01a0be23-9e65-78b0-afe0-995f984fb4f2`, Astra/medium, assigned `/home/capi/.codex/worktrees/9927/xui`; sole Worker `01a0be26-7832-7152-b604-c6d48029b848`, Luna/max, assigned `/home/capi/.codex/worktrees/7d36/xui`. Actual turn_context verified danger-full-access/never and each role uses capi own HOME=/home/capi, CODEX_HOME=/home/capi/.codex/config/gh. Worker handed off clean detached, latest turn naturally completed with error=null, and PM archived it. No second Function or Worker was created.

This is only the independent persistence prerequisite of C23-F03. The full SetClientQuota setter, reset representation/execution and C23-F12 eligibility/synchronization remain unimplemented; no completed Function count is added. C23-F11 contribution ledger and complete C23-F09/PrepareDeployment/Push/Apply are separate dependencies. No fallback/workaround is authorized.

## Frozen interface and state boundary

`traffic.GlobalClientPolicy { ClientID string; QuotaBytes int64; Enabled bool; ExpiresAt *time.Time }` stores one global B policy per Client. Concrete `storetraffic.NewRepository(db).PutClientPolicy(ctx, policy)` / `GetClientPolicy(ctx, clientID)` return `(traffic.GlobalClientPolicy, error)` and use the existing caller-owned Repository. The constructor does not open/migrate/close the DB.

ClientID is nonempty and bytes nonnegative. Enabled is independent from PM04 binding Enabled. Optional expiry stores an explicit instant as UTC RFC3339Nano or SQL NULL; nil means no saved expiry, never automatic eligibility. Zero is saved exactly and has no execution interpretation. No clock evaluation, reset schedule, usage or identity fields.

One scalar `client_quota_policies` row has client_id NOT NULL PRIMARY KEY, quota_bytes NOT NULL CHECK>=0, enabled NOT NULL CHECK IN(0,1), expires_at nullable TEXT. Put uses one INSERT ON CONFLICT UPDATE RETURNING; Get reads the exact ClientID. Missing returns NotFound wrapping sql.ErrNoRows and a zero result, without creation/default. Invalid values do not replace existing state; DB/context failures retain cause and zero result. No foreign key or Client existence lookup is introduced. UTC normalization does not mutate caller expiry.

Migration 2011 `create_client_quota_policies` appends to traffic.Definitions; existing production RunControllerMigrations already composes it. Migration 2010, Node A implementation and production registration remain unchanged. Policy writes never modify Draft/revision, identities, bindings or Node A. There is no runtime/service/HTTP/router/shared wire consumer yet.

## Exact changed paths

- `internal/controller/traffic/client_policy.go`
- `internal/controller/store/traffic/client_policy.go`
- `internal/controller/store/traffic/client_policy_test.go`
- `migrations/controller/traffic/migrations.go`
- `internal/controller/store/traffic/node_quota_test.go` — migration expectations only; A behavior retained.
- `internal/controller/app/migrations_test.go` — migration/table expectations and production verification only.

Worker wrote only this document outside product files. PM owns README and only the C23-F03 state/result section/row in FUNCTION_CONTRACTS.md and active_function_ownership.csv; full setter signature/input/output/Calls/ID/owner/points retained. No other product or global document paths changed. No existing business/compatibility/fallback code deleted.

## Reference and dependency evidence

Reference navigation is [Xboard research](../../../core/REFERENCE_2026-09-12_XBOARD.md); PM and Worker read the pinned source listed below from `/work/xui/reference_projects/xboard-20260912-4f48e61`, with HEAD verified `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`. User model, Admin update → observer → sync and getAvailableUsers show one global policy source and separate save/eligibility stages; plan/group/reset rules and differing expiry comparisons are not adopted. PM also read TrafficResetService scheduling and rejected commercial monthly/yearly reset derivation. XUI client repository time fields already use RFC3339Nano, so no new serialization framework is needed.

Required dependency history is [#1330 review](https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629) and [C23-F01 concrete provider](c23-f01-node-quota-repository.md). The review's old directory-absence statement is superseded by #1341 and this prerequisite; its distinction between identity, policy, usage and eligibility still applies. PM04 view is only identity/binding; four-field collection policy is not complete policy. Downstream complete C23-F09 must use caller same compiled/revision maps and current independent restrictions, never write them back to Draft.

## Current implementation and evidence

- `internal/controller/traffic/client_policy.go` defines `GlobalClientPolicy` and validates only nonempty `ClientID` and nonnegative `QuotaBytes`; zero, `Enabled`, and optional expiry remain explicit caller values.
- `internal/controller/store/traffic/client_policy.go` extends the existing caller-owned `Repository`. `PutClientPolicy` normalizes a nonnil expiry to UTC RFC3339Nano, uses one SQLite `INSERT ... ON CONFLICT ... RETURNING` statement, and returns the stored row. `GetClientPolicy` only reads the row, parses UTC RFC3339Nano or SQL NULL, and maps missing rows to `NotFound` wrapping `sql.ErrNoRows`; both methods retain context/database causes and return zero values on failure.
- `migrations/controller/traffic/migrations.go` preserves migration 2010 and appends migration 2011 `create_client_quota_policies`. Existing production `RunControllerMigrations` already composes `traffic.Definitions`; `internal/controller/app/migrations_test.go` verifies production registration, table creation, metadata, idempotent reopen, and current version 2011.
- Data flow is caller-owned SQLite DB → existing `storetraffic.NewRepository(db)` → typed validation → one scalar `client_quota_policies` row → typed Put/Get result. No Client existence lookup, Draft/Binding mutation, identity edit, usage/reset/eligibility evaluation, sync, HTTP, Node runtime, or deployment path was added.
- The single repository test uses a real temporary SQLite file, applies 2010 then upgrades 2010→2011 with only 2011, writes two nonempty Client policy rows, replaces one while clearing the other Client's expiry, closes/reopens, and verifies one nonnil UTC expiry plus one SQL NULL survives. It also checks explicit zero, Enabled false/true, missing/invalid boundaries, context cancellation, Node A, and nonempty existing Node/Client/binding/Draft rows remain unchanged. Focused Node A and production migration tests pass.
- Reference actually read at Xboard commit `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`: `app/Models/User.php` (`isActive`/`isAvailable`), `app/Http/Controllers/V2/Admin/UserController.php` (`update`), `app/Observers/UserObserver.php`, `app/Services/ServerService.php` (`getAvailableUsers`), and `app/Services/NodeSyncService.php` (`notifyUserChanged`). Adopted independent persisted policy fields and separate save/sync ownership; rejected commercial plan/group rules, HTTP/WS topology, observer reset scheduling, and borrowed expiry-boundary decisions.
- Delivery evidence: unique branch `codex/pm10-c23-f03-client-policy-1343` is pushed at fixed head `9ec5181d1e38b22df46b9360c3d03463a73b643b`; sole open PR #1345 targets `main`, contains `Closes #1343` and tracking #715. PM owns review, merge, archive, and cleanup.

## PM independent acceptance and lifecycle

[PM acceptance](https://github.com/wcyws/xui/pull/1345#issuecomment-5749019487) at fixed product `464ff1ddd92552f6ce005ce0077e7554b4c56012`: all six product paths reviewed, direct production migration composition verified. PM ran in assigned 9927:

- `/usr/local/go/bin/go test ./internal/controller/store/traffic -run '^TestRepository(NodeQuota|ClientPolicy)RoundTripReplaceAndReopen$' -count=1 -v` — 2 cases PASS.
- `/usr/local/go/bin/go test ./internal/controller/app -run '^TestRunControllerMigrations_' -count=1 -v` — 8 cases and 2 subcases PASS.
- `git diff --check` — PASS.

B test proves real SQLite 2010→2011 applies only 2011, reopen applies zero, nonnil nanosecond expiry plus SQL NULL persist, explicit zero/Enabled and replacements work, missing/invalid inputs do not corrupt state, and context/DB errors retain cause. Nonempty Client/Binding/Draft/Node/A state remains equal. PM identified and corrected the original test gap where both reopened rows had nil expiry; fixed product includes the correction. Worker also ran the full two-case traffic package and the same app subset, PASS. No full repository tests, full lint or unrelated matrix.

Later Worker and PM changes are documentation only. Worker final task line at b2eccc2 was not accepted by two ordinary pushes after remote commit_refs errors; PM received the exact one-line delta from remote 9ec5181d and integrated the same unique branch. This is a publishing issue, not a product workaround; all product files remain the accepted fixed version. Final merge/remote branch removal/Worker archive and clean directory recovery evidence is in #715.

PM naturally evaluated Zcode: none (mandatory mainline provider/schema prohibited; #287 no new accepted Reference ID; #288/#289/#292 UI DTO/asset/export conditions unchanged). c002/lock, six refs/pm17-preserve, old branches and /tmp/xui-pm17-f21-preservation remain preserved; no broad prune/old-stack mutation.
