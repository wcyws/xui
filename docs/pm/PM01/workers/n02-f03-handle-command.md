# N02-F03 — HandleCommand(conn)

## Current

- Function Issue: [#707](https://github.com/wcyws/xui/issues/707); tracking Issue: [#21](https://github.com/wcyws/xui/issues/21).
- Product branch: `pm01/n02-f03-handle-command`, baseline `0bccb4b3502bf0a32bd320b715ae74114b7b3141`.
- Formal Worker: pending creation; fixed model `gpt-5.6-luna / max`, root account environment only.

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
