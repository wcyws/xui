# Worker Task — N02-F04 ValidateCommandVersion

- Function ID: `N02-F04`
- PM: PM01 — Node Platform Foundation
- Function Issue: #665
- PM tracking: #21
- Branch: `pm01/n02-f04-validate-command-version`
- Baseline: `a53e6a66936d2bd730377495855a11f89a54f282`

## Goal and contract

Implement the minimal version-validation leaf `ValidateCommandVersion(req)`.

- Add only the minimum shared `CommandRequest`/version type needed for this leaf; the request contains at least `schema_version`.
- Define one explicit currently supported schema version. That version returns `nil`; every other value, including zero, returns a stable structured `COMMAND_VERSION_UNSUPPORTED` failure.
- Provider: `internal/contracts/command` for the minimum request/version contract and `internal/node/ipc/common` for validation.
- Direct consumer: future N02-F03 `HandleCommand`. Prove the exported validation seam directly without implementing that caller.
- Side effect: none.

The exact Go type shape, operation name, namespaced error code, event name, and diagnostic context are ordinary PM01/Worker technical choices. Keep them minimal and consistent with the existing `DomainError` conventions.

## Allowed paths

Product code:

- `cmd/xnode/**`
- `cmd/xnode-agent/**`
- `internal/contracts/command/**`
- `internal/node/install/**`
- `internal/node/agent/**`
- `internal/node/ipc/common/**`
- `internal/node/state/core/**`
- `migrations/node/core/**`

Documentation and delivery evidence:

- `docs/pm/PM01/README.md`
- `docs/pm/PM01/workers/**`
- Function Issue #665, PM tracking Issue #21, and the single N02-F04 product PR

Do not modify global `USER_REQUIREMENTS`, `SUPERVISOR_REMINDER`, `STATUS`, other PM documents, active catalog/source planning, or any Zcode material. Report an exact cross-ownership location and required change to PM01 instead.

## Required evidence

- Work test-first at the version-validation seam: capture an intentional focused RED before the implementation, then GREEN.
- Table-driven tests for the unique supported version and representative unsupported versions, including zero.
- Stable structured incompatible-version error code/event/version context.
- Direct exported-API caller proof suitable for future N02-F03 consumption.
- Affected package tests, focused `go test -race`, affected `go vet`, `gofmt`, `git diff --check`, strict allowed-path audit, and final `go test ./... -count=1`.
- Update this task file with final commits, changed paths, commands/results, provider/consumer boundary, and remaining limitations; update PM01 README with a concise Ready handoff state.
- Create the single product PR linked to #665 and tracking #21; do not merge or close the Issue yourself.

## Out of scope

No N02-F03 `HandleCommand`, framing/serialization, connection accept/serve loop, N02-F05 logs, N02-F06 panic recovery, domain handlers, N01 Agent lifecycle, CLI, or user-reachable IPC. Do not add version negotiation, ranges, fallback, multi-version registry, configuration, retry, or a compatibility framework.

## Startup and conflict rules

Strictly follow the unique startup chain: `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md` index → `docs/archive/README.md` index → this Worker task → fresh Session/Git/GitHub/code facts. Expand only `docs/pm/PM01/workers/n02-f02-register-command.md` and the source-catalog N02-F04 entry when needed; do not read or manage Zcode.

Maintain current evidence and history only inside the allowed documentation paths. You own cleanup and deduplication of this task current; archive only when relevance rules require it, and report any needed archive-index change to PM01. If a conflict would change product behavior, ownership, or scope, stop and report it Worker → PM01 → Supervisor; ordinary implementation, type, error, and test choices stay with the Worker and PM01.
