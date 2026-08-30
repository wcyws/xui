# PM01 Worker current — N03-F02 production v5 consumer assertions correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task and boundary

- Task: correct the existing N03-F02 production migration consumer assertions; no new Function ID or points.
- Tracking: PM01 #21; reused Function correction Issue #817; unique branch
  `pm01/n03-f02-v5-consumer-assertions`; one product PR only.
- Goal: update only `internal/node/state/core/migrate_test.go` so existing fresh database, idempotent second run,
  reopen, historical v1+v4 upgrade/replay, and rollback/retry scenarios consume the production v5 contract.
- Production order is core v1 → traffic counters v2 → current traffic policy v3 → slots v4 → traffic full-policy
  upgrade v5 after the existing runner normalizes/sorts definitions. Prefer existing migration version/name constants;
  do not create a second version contract.
- Preserve the existing business, transaction, metadata, rollback, retry, reopen, data-retention, and error semantics.
  Do not modify the production runner or migration providers.

## Allowed paths

- Product/test: `internal/node/state/core/migrate_test.go` only.
- Worker current/evidence: this file only.
- Read-only: `internal/node/state/core/migrate.go`, `migrations/node/{core,traffic,slots}/**`, PM10 v5 provider
  implementation/tests, `docs/catalog/active_function_ownership.csv`, and `docs/catalog/active_call_edges.csv`.

Do not modify PM01 README/tracking, archive/index, PM10 paths, PM09 metrics, PM08 deploy, N08-F04, N05-F01,
C23-F09, IPC permission probe, identity/compiler, scheduler/telemetry/quota, other Function, `go.mod`/`go.sum`, or
global canonical files. Do not expand scope because `go test ./...` exposes unrelated PM09/IPC failures. If any
required change lies outside the allowlist, stop and report the exact path, reason, and impact to PM01.

## Unique startup chain and environment

This is a formal Worker Session, fixed to `gpt-5.6-luna / max`, created from the current root saved project with a
system-assigned independent worktree and full access. Work only in the cwd/worktree allocated by Codex creation.
Never `cd` or switch to `/work/xui`, Supervisor/PM/other Role worktrees, or any old Role worktree. Never read or clean
old Role worktrees. Use the current root Linux user's own `HOME`, Codex HOME, configuration, GitHub authentication,
and token; no cross-user fallback. Worker does not read, restore, inspect, manage, or wait for Zcode; report candidates
only to PM.

Start only from assigned-cwd `docs/README.md`, then fully read `docs/user/USER_REQUIREMENTS.md`, the
`docs/user/USER_DIALOGUE.md` index, the `docs/archive/README.md` index, `docs/routes/PM_INDEX.md`, and this file.
Then read `docs/core/DELIVERY.md`, `docs/core/GITHUB.md`, PM01 README, the N03-F02 catalog/call-edge rows, the
production runner, provider definitions/constants, and the affected test. Treat source/archive/old prompts/STATUS as
clues only; verify dynamic Session/Git/GitHub/code facts fresh.

Before editing, report to PM01 the exact Worker Session ID, model/reasoning, real user/HOME/Codex HOME,
filesystem/sandbox and approval, assigned cwd/worktree, branch/HEAD/baseline, dirty state, Issue/PR state, and the
fresh failing focused command. A non-materialized, detached/conflicting, stopped, or system-error Session must stop
and preserve its state; do not create another Worker, branch, or PR.

## Completion evidence and handoff

- Status: lifecycle closed after PM01 fixed-head acceptance and merge.
- Worker Session: `01a0493e-6045-78a2-99e3-094f22ac023c`; model/reasoning `gpt-5.6-luna / max`; user `root`; HOME
  `/root`; CODEX_HOME `/root/.codex`; assigned cwd/worktree `/root/.codex/worktrees/081d/xui`; full access with no
  sandbox restriction and approval `never`.
- Implementation commit: `b657f405d51e92b46689f94266e6e359c1d36b82` (`test(node): align migration assertions with v5`).
  Product path changed: `internal/node/state/core/migrate_test.go`. This task file is the only documentation path
  changed.
- Correction: fresh and retry assertions now require the exact normalized v1/core, v2/traffic counters,
  v3/current traffic policy, v4/core slots, and v5/full traffic policy sequence; second-run, reopen, historical
  replay, and historical reopen assert no-op/current v5; historical v1+v4 upgrade applies and records v2/v3/v5.
  Existing migration constants are used for all named assertions, including the v5 provider constant.
- Validation passed:
  - `go test ./internal/node/state/core -run '^TestMigrateStateDB_' -count=1`
  - `go test ./internal/node/state/core -count=1`
  - `go test ./internal/node/state/core -race -count=1`
  - `go build ./internal/node/state/core`
  - `go vet ./internal/node/state/core`
  - `go test ./internal/node/state/trafficpolicy -count=1`
  - `gofmt -w internal/node/state/core/migrate_test.go`
  - `git diff --check`
  - strict allowlist audit from worker baseline `1703a637bce8de1a4a0e8370ac8cfd3333b3ed22`, which reports only
    `internal/node/state/core/migrate_test.go` and this task file.
- Data-flow proof: `MigrateStateDB` remains the only composition owner; it combines core v1, traffic v2/v3/v5, and
  slots v4, then normalizes/sorts before applying one transaction per migration. The corrected consumer assertions
  verify the resulting order, metadata records, current version, idempotent replay, rollback/retry, slot seed and
  preserved node metadata without changing production behavior or transaction/error/data-retention semantics.
- GitHub closeout: #817 CLOSED; PR #826 merged final reviewed head
  `8a25a93d6d44019694a6f2621564d70ed0aa62a0` as
  `280a5a474b7180bf03c985be0ac233aa176624df`. Tracking #21 remains OPEN. The Worker Session is archived; its clean
  assigned worktree and merged local branch are removed, and the remote product branch was deleted on merge.
- Blocker/technical debt: none. No business, fallback, degradation, or compatibility logic was deleted. No
  cross-owner code handoff is required; PM10 v5 remains the existing provider contract, and PM09/IPC failures remain
  outside this correction.
- Exact final product implementation head: `b657f405d51e92b46689f94266e6e359c1d36b82`; Worker evidence head:
  `f066c004a48a4692a7121938e1978efdbb806639`.

## Document responsibility

Keep this task current deduplicated rather than appending a raw log. Preserve material evidence here before Ready
handoff. If history should move or an index/current file is stale, identify the exact owned path and recommended
change for PM01; document responsibility does not broaden the allowlist. Any ambiguous product contract or document
conflict is reported Worker → PM01 → Supervisor, not guessed.
