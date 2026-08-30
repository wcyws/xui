# Worker Task — N02-F04 ValidateCommandVersion

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- Function ID: `N02-F04`
- PM: PM01 — Node Platform Foundation
- Function Issue: #665
- PM tracking: #21
- Branch: `pm01/n02-f04-validate-command-version`
- Baseline: `a53e6a66936d2bd730377495855a11f89a54f282`

## Fresh startup facts — 2026-08-23

- `CODEX_THREAD_ID=01a02df6-9b5b-70b3-bf66-94434421e1a8`; cwd is the independent worktree `/home/capi/.codex/worktrees/3eb4/xui`.
- Current Linux user is `capi`; `HOME=/home/capi`, `CODEX_HOME=/home/capi/.codex`; the worktree is readable and writable under the fully-accessible environment. Non-interactive `sudo` validation is unavailable (`sudo_noninteractive=no`); no sudo operation is required for this leaf.
- The worktree was initially detached at `b57fef0ee89ab24e77c3c218f7cba387897fabc9`; it is now on the only product branch `pm01/n02-f04-validate-command-version`, tracking `origin/pm01/n02-f04-validate-command-version`. `HEAD` remains `b57fef0ee89ab24e77c3c218f7cba387897fabc9`, and its merge-base with the required baseline is `a53e6a66936d2bd730377495855a11f89a54f282`.
- GitHub facts: Issue #665 (`[PM01][N02-F04] Validate command schema version`) is OPEN; PM tracking Issue #21 is OPEN; no existing PR was found for this branch or the N02-F04/`ValidateCommandVersion` search.
- Actual provider facts: `internal/contracts/command/command.go` currently contains only the opaque `command.Handler`; `internal/node/ipc/common/command_registry.go` contains the process-local registry and `internal/node/ipc/common/listen_unix_socket.go` contains the Unix listener. No command request/version contract or version validator exists. Structured errors use `internal/contracts/errors.DomainError` with stable `Code`, `Op`, and ordered `Context` fields.

## Test-first evidence

- Intentional focused RED captured before implementation: `go test ./internal/node/ipc/common -run '^TestValidateCommandVersion$' -count=1` exited `1` because `CommandRequest`, `SchemaVersionV1`, `ValidateCommandVersion`, and the version error constants were not yet defined.
- The RED test is an external `common_test` caller of the future exported seam and covers the supported version, zero value, older version, and future version.
- Minimal GREEN: after adding the provider contract and validator, the same focused command exited `0`.

## Implementation boundary

- `internal/contracts/command` now provides `CommandRequest{SchemaVersion string}` with JSON field `schema_version` and the single supported literal `SchemaVersionV1 = "command.xui/v1"`.
- `internal/node/ipc/common` now provides the exported pure `ValidateCommandVersion(req command.CommandRequest) error`. The supported literal returns `nil`; all other values, including zero, return `*errors.DomainError` with code `node.ipc_command_version_unsupported`, event `COMMAND_VERSION_UNSUPPORTED`, operation `ipc.ValidateCommandVersion`, and the rejected `schema_version` context.
- The direct consumer seam is ready for future N02-F03 `HandleCommand`; no consumer wiring, framing, serialization, accept/serve loop, lifecycle, CLI, or user-reachable IPC was added.

## Verification and delivery evidence

- Focused: `go test ./internal/node/ipc/common -run '^TestValidateCommandVersion$' -count=1` — PASS.
- Affected: `go test ./internal/contracts/command ./internal/node/ipc/common -count=1` — PASS.
- Race: `go test -race ./internal/node/ipc/common -run '^TestValidateCommandVersion$' -count=1` — PASS.
- Vet: `go vet ./internal/contracts/command ./internal/node/ipc/common` — PASS.
- Formatting and hygiene: `gofmt -l internal/contracts/command/ internal/node/ipc/common/` empty; `git diff --check a53e6a66936d2bd730377495855a11f89a54f282..HEAD` — PASS.
- Strict allowed-path audit from baseline — PASS; changed product paths are `internal/contracts/command/command.go`, `internal/node/ipc/common/command_version.go`, and `internal/node/ipc/common/command_version_test.go`, plus this Worker current and the PM01 README.
- Full regression: `go test ./... -count=1` — PASS.
- Delivery commits through the PR handoff: `771fefd` startup facts, `a30a3a8` intentional RED seam, `30a68bf` minimal GREEN implementation, `8bcc349` Ready handoff, and `9d96f33` PR handoff metadata. Product PR #666 is OPEN; no merge or Issue closure is performed by this Worker.

## Ready handoff

- Function `N02-F04` is ready for PM01 acceptance. Provider is `internal/contracts/command` plus `internal/node/ipc/common`; only future direct consumer is N02-F03 `HandleCommand`.
- No blocker or workaround. Remaining limitations are intentional: one supported version only, no negotiation/range/fallback/registry/configuration/retry/compatibility layer, and no N02-F03 or user-reachable IPC implementation.

## PM01 acceptance and closeout — 2026-08-23

- PM01 accepted fixed PR head `43f824d9462e161ffc9ce7fd7f64af1632b0e544`; two-axis review returned Standards 0 findings and Spec 0 findings.
- PM fresh affected tests, focused race with `-count=10`, affected `go vet`, `gofmt`, `git diff --check`, strict allowed-path audit, and full `go test ./... -count=1` all passed.
- Product PR #666 merged as `75b7d739be7b258fd7f0d83f667666514cac0de6`; Function Issue #665 closed completed. The Worker Session was archived, and its clean worktree plus merged local/remote product branch were reclaimed.
- Final boundary remains the N02-F04 validation leaf. N02-F03 and all framing, serving, logging, panic recovery, lifecycle, domain-handler, CLI, and user-reachable IPC work remain unimplemented.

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
