# PM00 Worker — C02-F01 + C00-F04 Node create composition (#320)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Assignment

- PM: PM00 — Controller Platform, Store Core & Task Runtime
- Function IDs: `C02-F01 + C00-F04`
- Formal Worker Session: `019ffb53-96d0-79f3-b9fb-b01e1157016e`
- Model/reasoning: `gpt-5.6-luna` / `max`
- Accepted baseline: `9994d5b60f21a6f79e407ec190e9051eff32cf80`
- Branch: `pm00/c02-f01-c00-f04-node-create-composition`
- cwd/worktree: `/home/wcyws/.codex/worktrees/0cd1/xui`
- Issue: [#320](https://github.com/wcyws/xui/issues/320)
- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)

## Frozen scope and provider chain

This is one inseparable composition correction. `httpapi.Services` now carries
the existing PM02-exported C03-F01 Node creator seam. `BuildController` creates
one `core.Transactor` for the caller-owned, already-migrated DB, passes that
same transactor to the existing credential repository and the real C01-F06
Node repository, constructs the real C03-F01 `NodeCreator`, and stores it in
`httpapi.Services`. `BuildRouter` registers the exact `POST /api/v1/nodes`
route through the existing C02-F09 handler and updates the construction log
from the credential-only six routes to `route_count=7`.

The chain is:

`BuildController -> real C01-F06 Node repository / C03-F01 NodeCreator -> httpapi.Services -> BuildRouter -> C02-F09 HandleCreateNode`

The composition does not open, migrate, close, or own the DB; start HTTP or
polling; or implement C00-F05, other Node CRUD, SSH, deploy, probe, snapshot,
telemetry, or a shared abstraction. It does not claim a user-reachable REST
process.

## Direct interfaces and error/logging boundaries

- `BuildController(Dependencies) -> (*Controller, error)` keeps the caller's
  DB/resource ownership and returns the real Node creator in `Controller.Services`.
- `BuildRouter(Services) -> http.Handler` consumes the existing exported
  `httpapi/nodes.NodeCreator` seam and registers only exact `POST /api/v1/nodes`
  for this addition.
- Construction emits the existing `HTTP_ROUTER_BUILT` event with exact
  `route_count=7`; the C02-F09 handler retains its existing request decode,
  context, service-error mapping, response-writer cause, and once-only call
  semantics.
- Build dependency failures retain the existing `APP_BUILD_FAILED` /
  `APP_BUILD_COMPONENT` error context. The real Node path retains C03-F01
  `NODE_CREATED` and C01-F06 `NODE_REPO_CREATE` diagnostics, including
  dependency, foreign-key, credential-not-found, and persistence causes.

## Changed paths

- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/controller_test.go`
- `docs/pm/PM00/README.md`
- this Worker note

## Focused evidence so far

- `gofmt` applied to all four product/test files.
- `go test ./internal/controller/httpapi -run '^TestBuildRouter$' -count=1` — PASS.
- `go test ./internal/controller/app -run '^TestBuildController$' -count=1` — PASS.

The first controller focused run correctly exposed that its pre-existing test
fixture used bare `sql.Open` without the production SQLite foreign-key policy;
the fixture now reuses `OpenControllerDB` before migration, matching the real
C01-F06 prerequisite. No PM02 product or documentation path was changed.

## Ready handoff

- Implementation/evidence commit: `711484610b42b13b421907bf107e87d2bfa5d43d`.
- Ready PR: [#328](https://github.com/wcyws/xui/pull/328), open,
  non-Draft, clean/mergeable, base `main`, head
  `pm00/c02-f01-c00-f04-node-create-composition`; it contains `Closes #320`
  and `Refs #17`.
- Final focused checks: `go test ./internal/controller/httpapi -run
  '^TestBuildRouter$' -count=1` PASS; `go test ./internal/controller/app
  -run '^TestBuildController$' -count=1` PASS; `gofmt` clean;
  `git diff --check` clean; exact allowed-path audit clean.
- Final self-review: Standards `0` hard findings; Spec `0` findings. One
  low-confidence Shotgun Surgery smell was recorded as a non-actionable
  judgement call because the requested provider-to-consumer chain necessarily
  spans router, app, tests, and handoff docs.
- Blockers/debt: existing C00-F05/C22-F01, C05-F02, C14-F02, and C15-F01/F05
  blockers remain unchanged; no new technical debt. No merge, issue close, or
  next Function was started. PM00/Supervisor owns PR merge and lifecycle.

## PM fixed-head acceptance and archive readiness

- PM00 accepted fixed head `67168df3bd9aa75e21073972395d18ff83c6cd4a` as GREEN
  after a fresh fetch. Local HEAD, the remote task branch, and PR #328 head
  matched exactly.
- PM fresh evidence: PR #328 is OPEN, Ready (`draft=false`), CLEAN/mergeable,
  and unmerged; Issue #320 remains OPEN. `TestBuildRouter` and
  `TestBuildController` focused commands both PASS; gofmt, `git diff --check`,
  and exact allowed-path audit PASS. Standards has 0 actionable findings and
  Spec has 0 findings.
- This final handoff adds documentation only in the PM00 README and this
  existing Worker note. Product code and tests are unchanged; the provider
  chain, blockers, and no-new-debt statement remain as recorded above.
- Worker lifecycle status: `ready-for-archive`. PM00 owns archiving formal
  Session `019ffb53-96d0-79f3-b9fb-b01e1157016e`; no merge, Issue close, or
  next Function was started.

## Post-merge closeout

- Supervisor accepted final PR head
  `80037b60605a1e99e3b39fb4225ba1b90afa0348` with independent Standards `0`
  and Spec `0`, then merged [PR #328](https://github.com/wcyws/xui/pull/328)
  as `5f24fc2cec4c09cb6507ebf47ffe017f06c5a439`. Issue
  [#320](https://github.com/wcyws/xui/issues/320) is `CLOSED/completed`; PM
  tracking [#17](https://github.com/wcyws/xui/issues/17) remains `OPEN`.
- Fresh closeout verification confirmed
  `main == origin/main == 5f24fc2cec4c09cb6507ebf47ffe017f06c5a439`.
  Supervisor exact-head and merged-main `TestBuildRouter` and
  `TestBuildController` focused commands PASS; merged main also PASSes
  `go test -count=1 ./internal/controller/httpapi/nodes
  ./internal/controller/nodes ./internal/controller/store/nodes
  ./internal/controller/app`. This docs-only closeout does not rerun product
  tests.
- Formal Worker Session `019ffb53-96d0-79f3-b9fb-b01e1157016e` remains
  archived. After clean-worktree and accepted-head ancestor checks, PM00
  safely removed `/home/wcyws/.codex/worktrees/0cd1/xui`, deleted the merged
  local product branch with non-force `git branch -d`, and confirmed GitHub
  had deleted the remote product branch. No replacement Worker or next
  Function was started.
- The merged capability remains internal composition only:
  `BuildController -> real Node repository/NodeCreator -> Services ->
  BuildRouter -> C02-F09`. C00-F05/cmd/process and HTTP lifecycle are still
  incomplete, so this delivery does not claim user-reachable REST. Existing
  blockers remain unchanged and there is no new technical debt.
