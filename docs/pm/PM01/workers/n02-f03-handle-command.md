# N02-F03 — HandleCommand(conn)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Current

- Function Issue: [#707](https://github.com/wcyws/xui/issues/707); tracking Issue: [#21](https://github.com/wcyws/xui/issues/21).
- Product branch: `pm01/n02-f03-handle-command`, baseline `0bccb4b3502bf0a32bd320b715ae74114b7b3141`.
- Formal Worker: `CODEX_THREAD_ID=01a03124-3b17-7252-bc7c-096af850e38a`; fixed model `gpt-5.6-luna / max`, root account environment only.

## Goal and frozen contract

Implement the minimum real unary Node UDS command path. `HandleCommand` owns one already-accepted `net.Conn`: read exactly one newline-terminated JSON request, decode and validate it, dispatch through the existing registry/version/panic leaves, write exactly one newline-terminated final response, then close the connection.

Request wire fields:

- `schema_version`: exactly `command.xui/v1`;
- `request_id`: caller-generated non-empty opaque string, echoed byte-for-byte as a Go string; no UUID rule;
- `command`: exact case-sensitive registry key;
- `payload`: arbitrary JSON value; `{}` for commands without arguments.

The handler receives the complete raw request JSON bytes without the trailing newline, not only `payload`, so the existing N02-F07 Agent-health handler remains valid.

Current command literals are `agent.health`, `snapshot`, `deploy.apply`, `slot.list`, `slot.activate`, `traffic.reset`, `cert.issue`, `cert.renew`, `system.kernel-list`, `system.kernel-install`, `system.upgrade`, `system.reboot`, `system.command`, `state.export`, `state.import`, `events.list`, and `events.ack`.

Unary response is one NDJSON frame with `type:"response"`:

- success: `{type,request_id,ok:true,data:<handler JSON value>}`;
- failure: `{type,request_id,ok:false,error:{code,message,context}}`.

Handler success bytes must contain one valid JSON value; nil success becomes JSON `null`. When a handler returns an error, ignore any returned bytes. A `*errors.DomainError` exposes only `code`, `message`, and `context`; never expose cause, stack, panic value, or internal op. An ordinary error maps to stable code `internal` and a generic message without its original text. Request decode or required-field failures use `node.ipc_command_request_invalid`; unregistered commands use `node.ipc_command_not_found`; version and panic errors preserve N02-F04/N02-F06 identities. Malformed JSON with no recoverable ID returns `request_id:""`; later decodable errors echo the request ID. No `error.data`.

## Calls, paths, and boundaries

Data flow: accepted `net.Conn` → one NDJSON request → decode/required fields → `ValidateCommandVersion` → `CommandRegistry.LookupCommand` → `RecoverCommandPanic` → registered `command.Handler` → validate success JSON → one final NDJSON response → close.

Allowed code paths:

- `internal/contracts/command/**`
- `internal/node/ipc/common/**`

Allowed document path:

- `docs/pm/PM01/workers/n02-f03-handle-command.md`

Worker must not edit `docs/pm/PM01/README.md`; PM owns its current integration. Do not modify PM00 errors/result, other PM payload contracts, `PRODUCT`/`STATUS`, global catalog/docs, or Zcode.

Out of scope: accept/serve loop, persistent connections, multiple requests per connection, multiplexing, retry/fallback, TCP/HTTP, CLI/startup composition, handler signature changes, and N02-F05 log frames/payload/sequence/backpressure/disconnect. The response `type` field is the only future-log discriminator; do not create a fake streaming seam or no-op writer.

## Verification and handoff

Use test-first changes at the wire seam. Minimum evidence must cover success dispatch, full-request handler input, nil success as `null`, DomainError redaction, ordinary-error redaction, invalid/missing request fields, unsupported version, command not found, recovered panic, invalid handler JSON, exactly one response frame, newline termination, and connection close. Run focused tests regularly; before handoff run focused race, affected `go vet`, gofmt/diff checks, and `go test ./... -count=1` once.

Worker handoff must include exact commit/head, changed paths, commands/results, request/response examples, error identities, and remaining limitations. Stop and report if implementation needs a new product choice, call edge, shared schema outside the frozen DTOs, API/DB owner, or path outside this allowlist.

## Context and documentation responsibility

Follow the unique startup chain in `docs/README.md`, then the Worker route supplied by this file. Expand only this task, the PM01 current summary, Issue #707/#21, the listed code paths, and directly relevant frozen contract evidence; do not read unrelated PMs or history. Preserve current evidence here, remove superseded task-current text during closeout, and report any required archive/index change to PM01 rather than editing outside the allowed path. Conflicts flow Worker → PM01 → Supervisor; do not invent product semantics.

## Worker startup acceptance — 2026-08-24

- Identity/environment: `whoami=root`; `HOME=/root`; `CODEX_HOME=/root/.codex`; cwd/worktree `/root/.codex/worktrees/24de/xui`; `CONTEXT.md` absent. Filesystem is unrestricted/danger-full-access with no filesystem sandbox; approval policy is `never` and the app permission profile is disabled.
- Git: branch `pm01/n02-f03-handle-command`, initial clean checkout at `10a849a5cd537ba6b03470daeb6469160e541e5d`; existing remote-tracking branch `origin/pm01/n02-f03-handle-command`; baseline `main`/`origin/main` `0bccb4b3502bf0a32bd320b715ae74114b7b3141`. `git merge-base --is-ancestor 10a849a HEAD` and the equivalent baseline check both passed; PM kickoff `10a849a` is in history.
- GitHub at startup: Issue [#707](https://github.com/wcyws/xui/issues/707) OPEN (`[PM01][N02-F03] Implement unary UDS command dispatch`), tracking [#21](https://github.com/wcyws/xui/issues/21) OPEN, and PR [#708](https://github.com/wcyws/xui/pull/708) OPEN/DRAFT/MERGEABLE from `pm01/n02-f03-handle-command` at `10a849a5cd537ba6b03470daeb6469160e541e5d` into `main`.

## Ready handoff — 2026-08-24

- Implementation commit: `6a683de8e7d6c80bc35226ff70d8e463803150e5` (`feat(pm01): implement N02-F03 command dispatch`), pushed to the existing product branch and PR #708. The Worker changed only `internal/contracts/command/command.go`, `internal/node/ipc/common/handle_command.go`, and `internal/node/ipc/common/handle_command_test.go`; this task file is the only changed document. `docs/pm/PM01/README.md` was not edited.
- Public seam: `(*CommandRegistry).HandleCommand(net.Conn) error`. It reads one LF-delimited frame, strips only that LF before dispatch, validates `schema_version`, non-empty `request_id`, exact non-empty `command`, and present arbitrary-JSON `payload`, then calls `ValidateCommandVersion`, exact `LookupCommand`, `RecoverCommandPanic`, and the existing `command.Handler`. It writes one `type:"response"` frame and closes the accepted connection; it does not accept, loop, multiplex, retry, stream logs, or compose startup.
- Wire examples:
  - Request `{"schema_version":"command.xui/v1","request_id":"req-1","command":"agent.health","payload":{}}\n` reaches the handler as the same bytes without the final LF and returns `{"type":"response","request_id":"req-1","ok":true,"data":{"healthy":true}}\n`.
  - A nil handler success returns `{"type":"response","request_id":"req-null","ok":true,"data":null}\n`.
  - A safe domain failure returns `ok:false,error:{code,message,context}`; an ordinary handler error and invalid handler JSON return code `internal`, message `internal error`, and never include the original error/output text.
- Error identities/redaction: invalid decode/required fields use `node.ipc_command_request_invalid`; exact lookup misses use `node.ipc_command_not_found`; existing `node.ipc_command_version_unsupported` and `node.ipc_command_panic` identities are preserved. Domain errors expose only `code`, `message`, and `context`; operation, cause, stack, panic value, and handler bytes are excluded. Decodable request IDs are echoed on later validation/dispatch failures; malformed JSON with no recoverable ID uses `request_id:""`; no `error.data` is emitted.
- Test-first and focused evidence:
  - RED before implementation: `go test ./internal/node/ipc/common -run '^TestCommandRegistryHandleCommandDispatchesOneRequestAndCloses$' -count=1` failed because `HandleCommand` was undefined.
  - GREEN: `go test ./internal/contracts/command ./internal/node/ipc/common -run '^TestCommandRegistryHandleCommand' -count=1` — PASS.
  - Race: `go test -race ./internal/node/ipc/common -run '^TestCommandRegistryHandleCommand' -count=10` — PASS.
  - Affected vet: `go vet ./internal/contracts/command ./internal/node/ipc/common` — PASS.
  - Formatting/diff: `gofmt -l internal/contracts/command internal/node/ipc/common` produced no output; `git diff --check` — PASS.
  - Final required full run: `go test ./... -count=1` — FAIL only at unchanged `internal/node/ipc/common/listen_unix_socket_test.go:589` (`TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe`: root can probe a mode-0000 socket). All other listed packages passed, including `internal/contracts/command`; no N02-F03 test failed. This root-only pre-existing N02-F01 test limitation was not changed or bypassed by this Worker.
- Review handoff: read-only Standards/Spec review found no current finding after the pre-fix stale test-comparison note was corrected; the one minor duplicated response construction was also removed. Remaining intentional limitations are the frozen one-request/one-connection scope and the separate repository root-only listener-test failure above. PR #708 is now READY for review; PM01 must perform final acceptance, Issue closure, merge, and lifecycle closeout.

## PM01 fixed-head repair — 2026-08-24

- PM01 fixed-head review at `2f080972f249dd53bfb6af6f00906f99aa9d991a` requested one bounded Standards/Spec repair. `docs/pm/PM01/README.md` remains unchanged.
- Functional repair commit: `a6c8f88c3f3346cb3c0e59c95330c8d7ed1266b7` (`test(pm01): cover agent health command boundary`), pushed to `pm01/n02-f03-handle-command`. It adds a direct boundary test that registers the real `NewAgentHealthHandler` with a deterministic `AgentHealthProvider`, dispatches `agent.health` through `CommandRegistry.HandleCommand`, and asserts the unary response data and one provider call. It also refactors the first success/raw-request test to use `executeCommand`, retaining exact raw-request, response, and exactly-one-newline assertions; the helper's `io.ReadAll` proves server close/EOF.
- Repair verification: `go test ./internal/contracts/command ./internal/node/ipc/common -run '^TestCommandRegistryHandleCommand' -count=1` — PASS; `go test -race ./internal/node/ipc/common -run '^TestCommandRegistryHandleCommand' -count=10` — PASS; `go vet ./internal/contracts/command ./internal/node/ipc/common` — PASS; `gofmt -l internal/contracts/command internal/node/ipc/common` — no output; `git diff --check` — PASS.
- The full `go test ./... -count=1` matrix was not rerun for this bounded repair, per PM01 instruction. The prior required run and its sole unchanged root-sensitive `internal/node/ipc/common/listen_unix_socket_test.go:589` permission-probe failure remain recorded above.
- Repair changed only `internal/node/ipc/common/handle_command_test.go`; this evidence update is the only document change. No production code, PM README, or out-of-scope path was modified. PR #708 remains the existing Ready-for-review PR; PM01 owns final acceptance, merge, and lifecycle closeout.

## PM01 final acceptance and closeout — 2026-08-24

- Final accepted product head: `8d2c812e3d5725e74f4ecf35f98fdd334f964c1e`; two-axis review finished at Standards 0 hard violations / 0 judgement-call smells and Spec 0 findings.
- PM fresh verification: focused HandleCommand tests PASS; focused race `-count=10` PASS; affected `go vet` PASS; gofmt and `git diff --check` PASS. `go test ./... -count=1` failed only at unchanged N02-F01 `listen_unix_socket_test.go:589` permission probe; the exact test reproduces identically at baseline `0bccb4b3502bf0a32bd320b715ae74114b7b3141`, so it is not an N02-F03 regression.
- PR [#708](https://github.com/wcyws/xui/pull/708) merged as `067bbf8dc79059a9870de8dbf2f314bde80ed6a8`; Function Issue [#707](https://github.com/wcyws/xui/issues/707) closed automatically; tracking [#21](https://github.com/wcyws/xui/issues/21) remains open.
- Formal Worker Session `01a03124-3b17-7252-bc7c-096af850e38a` is archived. Clean Worker worktree `/root/.codex/worktrees/24de/xui`, local product branch, and remote product branch were removed after merge. Active Worker is none.
- Remaining boundary is intentional: this Function provides one accepted-connection unary dispatch entry only. Accept/serve loop, command registration/startup composition, `cmd/xnode-agent`, CLI client wiring, N02-F05 logs, and user-reachable IPC remain future work.
