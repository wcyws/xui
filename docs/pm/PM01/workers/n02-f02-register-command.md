# Worker Task — N02-F02 RegisterCommand

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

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

## Ready handoff — 2026-08-23

- Status: Ready for PM01 acceptance; implementation commit: `e1a65bc` (`feat(pm01): add N02-F02 command registry`); delivery docs commit: `af65b32`; unique product PR: #663 (draft), targeting `main`, with published head `af65b32` at creation.
- Session/environment: `CODEX_THREAD_ID=01a02de0-d8e2-72f1-94f1-b4a73052a019`; cwd `/home/capi/.codex/worktrees/ef72/xui`; independent worktree; user `capi`; `HOME=/home/capi`; `CODEX_HOME=/home/capi/.codex`; read/write/execute and `sudo -n` available. Branch `pm01/n02-f02-register-command` tracks `origin/pm01/n02-f02-register-command`; kickoff HEAD was `c96de0a42e1736a6f3ceedc0940b99e97f76dd2a`.
- Changed paths: `internal/contracts/command/command.go`, `internal/node/ipc/common/command_registry.go`, `internal/node/ipc/common/command_registry_test.go`.
- Public seam: `command.Handler` is `func(context.Context, []byte) ([]byte, error)` over opaque payload/response bytes. `common.NewCommandRegistry()` creates an explicit process-local registry; `RegisterCommand` stores an exact name once, and `LookupCommand` returns the typed handler for later invocation. Duplicate registration returns `node.ipc_command_already_registered` with `NODE_IPC_COMMAND_REGISTER`, exact `name` context, and the original handler remains installed.
- Provider/consumer boundary: provider is `internal/node/ipc/common`; shared handler type is `internal/contracts/command`. No N02-F03/N02-F04, Agent lifecycle, domain handler registration, wire/framing/schema, accepted-connection loop, CLI, user-reachable IPC, global singleton, fallback, retry, configuration, or plugin framework was added or wired. Future consumers are N02-F03 and domain registration only.
- Verification so far: intentional RED `go test ./internal/node/ipc/common -run 'TestCommandRegistry' -count=1` (missing command package); GREEN `go test ./internal/node/ipc/common -run 'TestCommandRegistry' -count=1`; `gofmt`; affected `go test ./internal/contracts/command ./internal/node/ipc/common -count=1`; focused/full common `go test -race ./internal/node/ipc/common -run 'TestCommandRegistry' -count=1` and `go test -race ./internal/node/ipc/common -count=1`; `go vet ./internal/contracts/command ./internal/node/ipc/common`; full `go test ./... -count=1` — all passed after implementation.
- Limitations: this leaf intentionally exposes only registration and lookup/invocation; it does not define command framing, schema, version policy, connection handling, or consumers. Names are used exactly as supplied; no normalization or extra validation is introduced.

## PM01 acceptance — 2026-08-23

- PM01 fixed-head review accepted PR head `081856efbb5a0a6899a7729f3456b78aa516d94f`; product code remains fixed at `e1a65bc39acec71e22cdec921faa4f132fa8dafb`.
- PM fresh verification passed: affected package tests, registry race tests with `-count=10`, affected `go vet`, full `go test ./... -count=1`, gofmt, `git diff --check`, and strict allowed-path audit.
- No Standards or Spec blocker remains. The only review note was non-blocking duplication inside a small test helper; PM01 retained the clear local test code rather than adding an unneeded abstraction.
- The sole Worker Session `01a02de0-d8e2-72f1-94f1-b4a73052a019` completed its handoff and was archived by PM01. Final merge SHA, Issue closure, branch deletion, and worktree reclamation are recorded in live PR #663, Function Issue #661, and tracking Issue #21.
