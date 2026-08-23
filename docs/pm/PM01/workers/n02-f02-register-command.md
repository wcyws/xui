# Worker Task — N02-F02 RegisterCommand

- Function ID: `N02-F02`
- PM: PM01 — Node Platform Foundation
- Function Issue: #661
- PM tracking: #21
- Branch: `pm01/n02-f02-register-command`
- Baseline: `7221781cb5ba0837e7c74fbda087f7c46e7fa96f`

## Goal and contract

Implement the minimal Node IPC command-registry leaf `RegisterCommand(name, handler)`.

- Input: exact command name and the minimum stable handler type needed for later lookup/invocation.
- Output: registration result; first registration succeeds, duplicate name returns a stable structured error and leaves the first handler installed so Agent startup can fail.
- Provider: `internal/node/ipc/common`, with only the necessary shared handler contract in `internal/contracts/command`.
- Consumers: future N02-F03 dispatch and domain handler registration. This task proves the public seam with one direct-caller integration-style test; it does not wire a running Agent.
- Side effect: process-local registry mutation only.

The exact Go handler signature and registry construction/lookup shape are a PM01-owned technical freeze: choose the smallest typed seam that can register, find, and invoke a handler without defining wire/schema/version behavior.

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
- Function Issue #661, PM tracking Issue #21, and the single N02-F02 product PR

Do not modify global `USER_REQUIREMENTS`, `SUPERVISOR_REMINDER`, `STATUS`, other PM documents, active catalog/source planning, or any Zcode material. Report an exact cross-ownership location and required change to PM01 instead.

## Required evidence

- Focused tests for first registration, lookup/invocation, duplicate rejection, and preservation of the original handler.
- At least one direct-caller integration-style test through the exported registry API.
- Stable structured duplicate error code/event/context.
- `go test` for affected packages and focused `go test -race` for the registry package.
- `gofmt`, `git diff --check`, and an allowed-path audit.
- Update this task file with final commit, changed paths, commands/results, provider/consumer boundary, and remaining limitations; update PM01 README with concise Ready handoff state.

## Out of scope

No N02-F03 `HandleCommand`, N02-F04 version validation, wire/framing/schema, accepted-connection loop, N01 Agent lifecycle, domain handlers, CLI, or user-reachable IPC. Do not add fallback, retry, configuration, a global singleton, plugin framework, or low-probability defensive machinery.

## Startup and conflict rules

Strictly follow `docs/README.md` unique startup chain: `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/user/USER_DIALOGUE.md` index → `docs/archive/README.md` index → this Worker task → fresh Session/Git/GitHub/code facts. Expand only the N02-F01 boundary/history when needed to preserve the listener/registry separation; do not read or manage Zcode.

Maintain current evidence and history only inside the allowed documentation paths. Archive only when relevance rules require it and report any needed archive-index change to PM01. If a conflict would change product behavior, ownership, or scope, stop and report it Worker → PM01 → Supervisor; ordinary implementation choices stay with the Worker and PM01.
