# C23-F01 — Node A quota/mode repository prerequisite

## Current and scope

Issue [#1340](https://github.com/wcyws/xui/issues/1340), PM tracking [#715](https://github.com/wcyws/xui/issues/715), coordination [#1338](https://github.com/wcyws/xui/issues/1338). Baseline `d1aad9a8c28c8d2c14f477bcd9c0b6a86a478505`; unique branch `codex/pm10-c23-f01-node-quota-1340`; PR [#1341](https://github.com/wcyws/xui/pull/1341) is open. PM `01a0be08-d8de-7851-9cb5-431b18a52dc6`, Astra/medium; Worker `01a0be0c-d0cc-7192-92d3-fc5222a84057`, Luna/max, capi own environment, assigned `/home/capi/.codex/worktrees/f016/xui`, danger-full-access/never. Product implementation head before this evidence update is `3f134a35`; Worker is completing evidence handoff and clean-detached lifecycle.

This is a **partial prerequisite of C23-F01**, not complete SetNodeQuota or complete TrafficPolicy. Complete setter still owns quota/resetPolicy/mode persistence and C23-F09/SSH dispatch. Reset representation/execution, downstream policy/eligibility and dispatch are explicit remaining dependencies; no completed Function count is added.

## Frozen contract

- Domain `traffic.NodeQuotaPolicy { NodeID string; QuotaBytes int64; Mode trafficpolicy.NodeUsageMode }` means only saved Node A quota and measurement mode. Reuse existing mode type and Valid, no shared wire edits.
- Concrete `storetraffic.NewRepository(db *sql.DB) *Repository`; `PutNodeQuota(ctx context.Context, policy traffic.NodeQuotaPolicy) (traffic.NodeQuotaPolicy, error)` and `GetNodeQuota(ctx context.Context, nodeID string) (traffic.NodeQuotaPolicy, error)`.
- One dedicated `node_quota_policies` row per explicit NodeID; SQL scalar columns node_id/quota_bytes/mode. Atomic single-statement INSERT ON CONFLICT UPDATE RETURNING; Get reads that row. No timestamps, JSON, version ledger, transaction abstraction, cache or default policy.
- NodeID nonempty, quota nonnegative, mode one of max_in_out/sum_in_out/outbound_only; invalid input cannot replace existing state. Zero is stored exactly and has no execution interpretation here. No Node existence call or foreign-key lifecycle behavior is added.
- Missing policy returns existing domain NotFound wrapping sql.ErrNoRows, zero result, no insert/default. Database/context failures preserve cause and zero result; use existing DomainError style without elaborate diagnostic/helper layers. Constructor binds caller-owned DB, does not open/migrate/close.
- `migrations/controller/traffic.Definitions()` exports migration 2010 `create_node_quota_policies`; use existing storecore.Migrator and plain CREATE TABLE with required columns/nonnegative quota/three-mode constraints. Migration numbers fresh checked before commit.
- Production `RunControllerMigrations` adds traffic Definitions, keeping existing ordering/resource ownership; no repository runtime injection.

## Exact allowlist

Product:
- `internal/controller/traffic/node_quota.go`
- `internal/controller/store/traffic/node_quota.go`
- `internal/controller/store/traffic/node_quota_test.go`
- `migrations/controller/traffic/migrations.go`
- `internal/controller/app/migrations.go`
- `internal/controller/app/migrations_test.go`

The two app paths are explicitly authorized only for traffic import/append and version/count/new-table verification: [Supervisor scope approval](https://github.com/wcyws/xui/issues/1338#issuecomment-5748815676).

Worker may edit only this task document outside product files. PM alone updates README and C23-F01 catalog section/CSV row. Other controller files, Node, shared trafficpolicy wire, HTTP/router, Draft, Client, SSH/Apply, usage/eligibility/enforcement and business-code deletion are forbidden. Stop and report real scope or product conflicts to PM; ordinary implementation choices follow Reference and this frozen contract.

## Reference actually read by PM

- Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`, `app/Models/Server.php:42-52,115-137`: explicit persisted byte quota alongside separately represented counters. Adopt explicit quota value, but XUI owns separate policy table and independent A/B lifecycle; do not copy Xboard zero/null unlimited semantics, ORM/HTTP topology or counters.
- Same commit `app/Services/TrafficResetService.php:110-205`: monthly/yearly schedule derives from expiry and commercial plan. Reject importing these product rules. This prerequisite leaves reset representation/execution absent, rather than storing opaque JSON or inventing choices.
- XUI baseline `internal/controller/app/migrations.go`, `migrations/controller/nodes/migrations.go`, `migrations/controller/drafts/migrations.go`, `internal/controller/store/core/migrate.go`, `internal/contracts/trafficpolicy/trafficpolicy.go`: reuse explicit domain Definitions composition, caller-owned DB, existing three-mode type; no Node/service coupling. Existing nodes repository has large diagnostics/transaction helpers; not needed for a one-statement policy write.

## Minimum verification and lifecycle

Real temporary SQLite file through production RunControllerMigrations -> concrete Put/Get -> replace target while second node remains equal -> close/reopen. Cover the three mode values and explicit zero round-trip; NotFound does not create, bad mode/negative bytes leave policy unchanged, cancelled context/closed database keep original cause. Existing app migration tests prove upgrade/idempotence; update expectations and prove new table exists. Do not run go test ./..., full lint or unrelated suites; no redundant matrix.

PM independently reads fixed diff and runs focused repository + app migration tests, records exact tested head/tree and PR review, then merges. Worker commits/pushes the one branch, opens the one PR linked to #1340/#715, returns exact head/paths/tests/debt, detaches clean and naturally completes. PM then archives/reclaims only this Worker and branch. No broad prune; preserve c002/lock, six pm17-preserve refs/old branch and `/tmp/xui-pm17-f21-preservation`.

## Worker startup and document responsibility

Only startup chain: actual assigned cwd `docs/README.md` -> `docs/user/USER_REQUIREMENTS.md` -> USER_DIALOGUE index -> archive index -> this Worker route/current -> fresh session/Git/GitHub/catalog/code. Read relevant DELIVERY/GITHUB/PRODUCT/CONFIG_FIELDS; historical scope only [Reviewer input boundary](https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629) and this task Reference. No full-history reading, no old role restoration. Worker does not read/manage/wait for Zcode.

At each meaningful phase maintain this task's current interface, evidence and remaining scope; remove stale startup/execution claims while preserving useful fixed evidence. If an index/current outside this file needs change, report precise lines to PM; do not edit them. Use own capi HOME/CODEX_HOME/auth and assigned cwd, full access/never, no shared /work/xui or other Role checkout writes. PM owns final README/tracking/catalog/index closure.

## Current implementation and evidence (2026-09-20)

- `internal/controller/traffic/node_quota.go` defines the three-field `NodeQuotaPolicy` and validates nonempty NodeID, nonnegative bytes, and the existing three-mode `NodeUsageMode.Valid()` values.
- `internal/controller/store/traffic/node_quota.go` binds caller-owned `*sql.DB` and implements `PutNodeQuota` with one SQLite `INSERT ... ON CONFLICT ... RETURNING` statement plus read-only `GetNodeQuota`; missing rows return NotFound wrapping `sql.ErrNoRows`, and invalid/DB/context paths return zero values while retaining causes where present.
- `migrations/controller/traffic/migrations.go` defines migration 2010 `create_node_quota_policies` with one scalar row per Node, explicit `NOT NULL` NodeID, nonnegative quota and the three mode checks. `internal/controller/app/migrations.go` composes the traffic definitions after the existing domains.
- `internal/controller/store/traffic/node_quota_test.go` uses one real temporary SQLite file to build the six existing domain Definitions through 2009, proves production `RunControllerMigrations` applies only 2010, then proves all three modes, zero round-trip, per-Node replacement isolation, missing-row non-creation, invalid replacement preservation, context cancellation cause, and close/reopen persistence.
- `internal/controller/app/migrations_test.go` preserves the existing Draft/Revision table and metadata assertions while checking migration 2010, ten applied migrations, idempotent reopen, and the new quota table.
- Focused verification currently passes: `/usr/local/go/bin/go test ./internal/controller/store/traffic -run '^TestRepositoryNodeQuotaRoundTripReplaceAndReopen$' -count=1 -v` and `/usr/local/go/bin/go test ./internal/controller/app -run '^TestRunControllerMigrations_' -count=1 -v`; `git diff --check` passes. Worker direct `sudo -n -v` requires a password; no system change is needed for this task, and this is not recorded as a direct sudo capability proof.
- PR [#1341](https://github.com/wcyws/xui/pull/1341) contains the three product commits through `3f134a35` and links #1340/#715; it is intentionally not merged. PM independently reported the product head accepted with the repository and all `TestRunControllerMigrations_` cases passing.

## Remaining delivery boundary

This task-evidence update is the final Worker document change; after it is pushed, Worker returns the resulting exact branch head to PM and switches to detached clean state. PM independently reviews, accepts/repairs/merges and closes this bounded prerequisite. Complete setter/reset representation/execution, policy dispatch, eligibility, usage ledger, Node integration and all other C23-F01/TrafficPolicy work remain outside this slice.
