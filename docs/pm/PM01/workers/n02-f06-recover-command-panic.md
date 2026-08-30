# N02-F06 — RecoverCommandPanic(handler)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task

- Function ID: `N02-F06`
- PM: PM01 — Node Platform Foundation
- Function Issue: #669
- PM tracking Issue: #21
- Product branch: `pm01/n02-f06-recover-command-panic`
- Baseline: `b1544f7a705f46a116caa243c0a5d191c94bb9fb`

## Goal and contract

Add the minimum wrapper `RecoverCommandPanic(handler)` around the existing
`command.Handler` seam (`func(context.Context, []byte) ([]byte, error)`).

- Normal completion returns the wrapped handler's response bytes and error
  unchanged, including error identity.
- A panic is recovered once, returns a nil response and a stable structured
  PM01 error, and records the current goroutine stack at debug level.
- Use the PM01 namespace and current package conventions. The frozen stable
  identities are `node.ipc_command_panic`, `COMMAND_PANIC`, and
  `ipc.RecoverCommandPanic`.
- Do not place the panic value or opaque command payload in the returned error
  or debug log. The stack is diagnostic-only and must not enter the stable
  structured error.
- Direct caller/consumer remains future N02-F03 `HandleCommand`; there are no
  direct callees or state mutation in this leaf.

## Allowed paths

Product and tests:

- `internal/contracts/command/**`
- `internal/node/ipc/common/**`

Worker documentation:

- `docs/pm/PM01/workers/n02-f06-recover-command-panic.md`
- Function Issue #669 and the single product PR

PM01 alone maintains `docs/pm/PM01/README.md` and tracking Issue #21.

## Minimum proof

- Successful response bytes and nil error pass through unchanged.
- Ordinary error identity and response bytes pass through unchanged.
- Panic becomes nil response plus the exact structured code/event/op.
- A debug record contains a usable stack, while neither panic value nor opaque
  payload is leaked into the error or log.
- The returned wrapper is directly usable as the existing `command.Handler`
  seam; N02-F03 is intentionally not implemented for integration proof.
- Run focused tests, focused race, affected-package vet, formatting and diff
  checks. The PM will run the final repository test suite.

## Explicit exclusions

Do not implement N02-F03 `HandleCommand`, framing/serialization, connection
accept/serve loops, N02-F05 streaming logs, domain handlers, N01 Agent
lifecycle, CLI, or user-reachable IPC. Do not add retry, fallback, nested
recovery, global middleware/framework, configuration, new dependencies, or
defensive machinery for theoretical cases.

## Documentation and conflict rules

Keep this task document current and concise; record final commit, actual paths,
verification, provider/consumer boundary, and any real remainder. Move content
to history only when the archive relevance rules require it, and identify any
needed index update precisely rather than editing outside the allowlist.

If current docs, code, catalog, or GitHub facts conflict in a way that changes
product behavior, ownership, or scope, stop and report the exact conflict to
PM01. PM01 escalates only a real ownership/product conflict to Supervisor.
Ordinary type placement, error code details within the frozen identities, and
the minimum tests are Worker/PM implementation decisions.

## Startup context

Follow the Worker startup chain exactly:

1. `docs/README.md`
2. `docs/user/USER_REQUIREMENTS.md`
3. `docs/user/USER_DIALOGUE.md` index
4. `docs/archive/README.md` index
5. this task file
6. fresh Session/Git/GitHub/code facts

Expand only the task-relevant historical contract entries:

- `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`, N02-F06
- `docs/source/planning_v2.0/10_API_AND_COMMAND_ADAPTER_CATALOG.md`, common
  node command sequence
- active N02-F03 → N02-F06 edge in
  `docs/catalog/active_call_edges.csv`

Do not read, restore, or manage Zcode.

## Delivery evidence

- Implementation commit: `5b2a97b83345016e0f44044bb044d06978971dbd`
- Actual paths:
  - `internal/node/ipc/common/recover_command_panic.go`
  - `internal/node/ipc/common/recover_command_panic_test.go`
- Provider: `common.RecoverCommandPanic` wraps the existing
  `command.Handler` directly; it has no direct callees or state mutation.
- Consumer boundary: future N02-F03 `HandleCommand`; this delivery does not
  implement or integrate that consumer.
- Verification passed:
  - `go test ./internal/node/ipc/common`
  - `go test -race ./internal/node/ipc/common`
  - `go vet ./internal/contracts/command ./internal/node/ipc/common`
  - `go test ./internal/contracts/command`
  - `gofmt` check and staged diff check
- Fixed-point review: Spec pass; Standards had no hard findings. A minor
  test-assertion duplication observation was retained as-is because the tests
  prove separate passthrough contracts without adding production abstraction.
- PM acceptance: fixed-head Standards had no production finding and Spec had
  zero findings; PM fresh focused, race x10, affected vet, formatting, diff,
  strict allowlist, and full repository tests passed.
- Product PR #670 merged as
  `5aed6467e047d83dbad4c808d7ab975049098f15`; Function Issue #669 closed
  completed. The Worker Session was archived and its worktree and product
  branches were removed.
- Remainder: N02-F03 and all user-reachable IPC remain future work; no new
  technical debt or blocker was introduced.
