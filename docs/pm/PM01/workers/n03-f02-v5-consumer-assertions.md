# PM01 Worker current — N03-F02 production v5 consumer assertions correction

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
and token; no cross-user fallback. Zcode is not enabled: do not read, restore, inspect, or manage historical/open
Zcode Issues or PRs.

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

- Prove the existing fresh DB, second-run, reopen, historical v1+v4 upgrade/replay, and rollback/retry scenarios now
  assert v1→v5 and current v5, while historical upgrade expects missing v2/v3/v5.
- Run the smallest focused migration tests, affected package test/race, affected `go build`/`go vet`, gofmt,
  `git diff --check`, and strict path audit. Report unrelated full-suite failures without changing their owners.
- Review the complete diff for the migration sequence and data-flow closure; no production behavior or error
  semantics may change.
- Commit and push to the unique branch, update this file with exact implementation/final head, changed paths,
  commands/results, data-flow proof, blockers/technical debt, and any precise cross-owner handoff. Do not merge,
  close #817, update #21/PM README/archive/index, create another PR, or start another Function.
- Delete no business, fallback, degradation, or compatibility logic. If deletion unexpectedly appears necessary,
  explain its current role, reason, and impact to PM01, which must escalate to Supervisor and wait for user approval.

## Document responsibility

Keep this task current deduplicated rather than appending a raw log. Preserve material evidence here before Ready
handoff. If history should move or an index/current file is stale, identify the exact owned path and recommended
change for PM01; document responsibility does not broaden the allowlist. Any ambiguous product contract or document
conflict is reported Worker → PM01 → Supervisor, not guessed.
