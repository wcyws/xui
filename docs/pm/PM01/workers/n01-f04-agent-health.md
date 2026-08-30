# N01-F04 — AgentHealth()

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task

- Function ID: `N01-F04`
- PM: PM01 — Node Platform Foundation
- Function Issue: #673
- PM tracking Issue: #21
- Product branch: `pm01/n01-f04-agent-health`
- Baseline: `51a4c94f0a80fa9d599bb4fe5cd8a5b660a9dca1`

## Goal and frozen contract

Implement the real read-only Agent health service required by the current
product contract.

- Add the minimum stable `AgentHealth` output DTO under
  `internal/contracts/command`, with JSON-ready values for uptime seconds,
  current goroutine count, DB health, and Xray health. This shared DTO is the
  future injection boundary for N02-F07; do not implement that handler.
- Add `HealthService.AgentHealth(ctx)` under `internal/node/agent`. The service
  receives an already-open caller-owned Node state `*sql.DB`, an Agent start
  time, and a narrow Xray health probe.
- DB health must use that exact handle and only a read-only liveness/query
  probe. It must not call `OpenStateDB`, open a second DB, migrate, write,
  replace, or close the caller-owned handle.
- Xray health must use the injected narrow probe. Provide a concrete production
  systemd Xray probe in `internal/node/agent`; tests may inject deterministic
  probes, but production must not be fake or no-op.
- On success, uptime is non-negative whole seconds derived from the supplied
  start time, goroutines come from the Go runtime, and both health flags are
  true.
- A DB or Xray probe failure returns the observed partial result and one stable
  structured error with code `node.agent_health_unhealthy`, operation
  `agent.HealthService.AgentHealth`, component context (`db` or `xray`), and
  the original cause preserved. Keep the probe order DB then Xray; do not add
  retry, fallback, aggregation framework, monitoring, or configuration.

The PM has adjudicated the DTO placement, Go seam, dependency injection and
error identity within the delegated contract. Stop and report only if the
implementation requires a new shared schema beyond this DTO, a new API/route,
different DB ownership, a cross-PM path, or changed product behavior.

## Provider and consumer

- Provider: `internal/node/agent`.
- Shared output: `internal/contracts/command.AgentHealth`.
- Direct dependency: completed N03-F01 `OpenStateDB(path)` supplies the
  caller-owned `*sql.DB`; this Function consumes but does not reopen it.
- Future direct consumer: N02-F07 `HandleAgentHealth(req)`, injected during N01
  startup so N02 does not import N01. N02-F07 remains unimplemented.

## Allowed paths

Product code and tests:

- `cmd/xnode/**`
- `cmd/xnode-agent/**`
- `internal/contracts/command/**`
- `internal/node/install/**`
- `internal/node/agent/**`
- `internal/node/ipc/common/**`
- `internal/node/state/core/**`
- `migrations/node/core/**`

Worker documentation and delivery evidence:

- `docs/pm/PM01/workers/n01-f04-agent-health.md`
- Function Issue #673 and the single product PR

PM01 alone maintains `docs/pm/PM01/README.md`, tracking Issue #21, Worker
lifecycle, acceptance, merge and closeout. Any path or ownership conflict goes
to PM01; the Worker does not contact Supervisor or the user.

## Minimum proof

- Unit tests prove stable uptime/goroutine/DB/Xray output and exact structured
  DB/Xray error identity with preserved cause.
- Tests prove the health call does not write schema/business state and does not
  close the caller-owned DB.
- At least one boundary integration test opens a real temporary Node state DB
  through `state/core.OpenStateDB`, calls the exported Agent health seam, and
  consumes the shared output DTO. A fake/no-op production provider is not
  acceptable.
- Exercise the concrete systemd Xray probe at its command boundary without
  requiring a host Xray service.
- Run focused tests, focused race, affected-package vet, gofmt, diff check,
  strict allowlist, and final `go test ./... -count=1` before Ready handoff.
- Update this task file with exact commits, changed paths, commands/results,
  provider/consumer boundary, and real remainder. Create one PR linked to #673
  and tracking #21; do not merge or close the Issue.

## Explicit exclusions

Do not implement N02-F07, N02-F03, RunAgent/N01-F01, LoadAgentConfig,
StartSchedulers, Reload, Shutdown, scheduler, command dispatch/framing/serve
loop, CLI, user-reachable IPC, Xray lifecycle management, new DB schema/policy,
retry, fallback, cache, background monitoring, configuration, new dependency,
or unrelated abstraction. Do not read, restore, or manage Zcode.

## Startup and documentation rules

Follow this unique Worker startup chain in order:

1. `docs/README.md`
2. `docs/user/USER_REQUIREMENTS.md`
3. `docs/user/USER_DIALOGUE.md` index
4. `docs/archive/README.md` index
5. `docs/pm/PM01/workers/n01-f04-agent-health.md`
6. fresh Session/Git/GitHub/worktree/code facts

Expand only these task-relevant objects when needed:

- active N01-F04 and N03-F01 entries in
  `docs/catalog/active_function_ownership.csv`
- active N01-F04 → N03-F01 edge in
  `docs/catalog/active_call_edges.csv`
- N01-F04 and N02-F07 entries in
  `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`
- current N03-F01 implementation under `internal/node/state/core`

Keep this task current concise and preserve its final evidence. Move material
to history only when the archive relevance rules require it and report any
needed index change to PM01 rather than editing outside the allowlist. If docs,
catalog, code, or GitHub conflict in a way that changes product behavior,
ownership, or scope, stop and report the exact conflict to PM01.

## Delivery evidence

- Status: Accepted, merged, and lifecycle closed by PM01.
- Product commits: `f49aaefe31394ff68397477b1efb15cdcaa99bf2` (implementation),
  `948fa076b9abbd0be066d44fc2b9180e046e7045` (review repair; product head).
- Documentation evidence commits: `fbab1b580ac434430bca382f30d59924fb1a802e`
  (initial Ready handoff) and `f8acaa4bfd047a3b3aeddc6f67148989cd25303a`
  (review-repair evidence); the final branch/PR head is freshly verified in
  the Worker handoff.
- PR: [#674](https://github.com/wcyws/xui/pull/674), accepted at
  `287014114f45be052b20474dfc07a0e7e2ec7272` and merged as
  `3fd6f3dcf9e37ab7ffc59223032f9470bcb5e875`; Function Issue #673 is closed
  completed and tracking #21 remains open.
- PM review repair: the Standards finding identified the contract-unrequired
  theoretical `s.db == nil` and `s.xray == nil` guards in
  `internal/node/agent/health.go`. Removed both guards and the now-unused
  `errors` import only; no fallback, replacement validation, abstraction, or
  success/failure contract behavior changed.
- Changed paths:
  - `internal/contracts/command/health.go`
  - `internal/node/agent/health.go`
  - `internal/node/agent/health_test.go`
  - `internal/node/agent/health_boundary_test.go`
- Provider/consumer boundary: `internal/node/agent` provides the exported
  `HealthService.AgentHealth(ctx)` seam and concrete systemd Xray probe;
  `internal/contracts/command.AgentHealth` is the shared output for future
  injected N02-F07 consumption. N03-F01 `OpenStateDB(path)` remains the
  caller-owned DB provider; this Function only pings that exact handle.
- Verification (all PASS):
  - `go test ./internal/contracts/command ./internal/node/agent`
  - `go test -race ./internal/contracts/command ./internal/node/agent`
  - `go vet ./internal/contracts/command ./internal/node/agent ./internal/node/state/core`
  - `gofmt -d` on all changed Go files; no output
  - `git diff --check`
  - strict changed-path allowlist check
  - `go test ./... -count=1`
  - PM final fixed-head review: Standards 0 hard findings / 0 judgement-call
    smells; Spec 0 findings. The first-round Standards product-code finding was
    fixed in `948fa076...` and reverified at the accepted head.
  - merged-main focused, race, and `go test ./... -count=1` all PASS at
    `3fd6f3dcf9e37ab7ffc59223032f9470bcb5e875`.
- Real remainder: N02-F07 transport/handler, N01 startup wiring and all
  explicitly excluded lifecycle, scheduler, CLI, IPC, schema/policy and Xray
  lifecycle work remain for their owning Functions. Tracking #21 remains open.
- Lifecycle: formal Worker Session
  `01a02e20-b4aa-7ef2-afa1-027439255ceb` is archived; its clean worktree and
  local/remote product branch were removed. Active Worker is none.
- Blocker: none.
