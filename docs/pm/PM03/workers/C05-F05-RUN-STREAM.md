# C05-F05 — Stream remote command output

## Task

- Role: PM03 Worker; Function: `C05-F05`.
- Exact source base: `6ce3011d2766b0f87b1eb9a6b5607e95b934e8c5` (`origin/main` at freeze).
- Issue: [#986](https://github.com/wcyws/xui/issues/986); tracking: [#269](https://github.com/wcyws/xui/issues/269).
- Branch: `pm03/c05-f05-run-stream`; unique PR target: `main`.
- Goal: add real-time stdout/stderr delivery to the authenticated pooled SSH path while returning the same complete separated result as `Run`.

## Frozen interface and behavior

```go
type Stream string

const (
	StreamStdout Stream = "stdout"
	StreamStderr Stream = "stderr"
)

type StreamSink func(stream Stream, data []byte) error

func (m *ConnectionManager) RunStream(
	ctx context.Context,
	nodeID string,
	command string,
	sink StreamSink,
) (CommandResult, error)
```

The exact provider chain is `RunStream -> GetConnection -> persisted Node/Auth/HostKey providers -> authenticated pooled SSHConnection -> one new ssh.Client session`.

- Call `GetConnection` exactly once. Create and close one new session per call. Never close, replace, or evict the pooled connection.
- Pass `command` exactly to the session. Do not trim or wrap it, request a PTY, add stdin, or set environment variables.
- `Stream` has only `StreamStdout` and `StreamStderr`. The callback receives bytes while the command is running, before `RunStream` returns.
- Preserve byte order independently within stdout and stderr and deliver each byte exactly once. Sink calls must be serialized even when SSH writes both streams concurrently.
- Do not promise cross-stream total order or callback chunk boundaries. Do not add throttling, buffering policy, limits, or truncation.
- Return the complete separated stdout/stderr and exit status through the existing `CommandResult`. Exit zero returns result and nil.
- Propagate C05-F02 provider errors unchanged. A non-zero remote exit returns the partial/complete result, correct exit code, and a safe `SSH_RUN`-style `DomainError` preserving the `*ssh.ExitError` cause.
- Session creation/start/wait failures preserve C05-F04 phases and safe diagnostics. Cancellation/deadline closes only the current session, waits for execution to finish, returns the captured result, and returns the unchanged context cause.
- A sink error preserves the original cause, stops every later callback, closes only the current session, and returns the output captured through the failure boundary.
- Diagnostics may contain only event, phase, node ID, first command token as command name, stream when relevant, and exit code when present. Never record full command/arguments, output bytes, credentials, or host-key bytes.
- A nil sink is not part of this Function contract; tests and consumers pass a callback. Do not invent fallback behavior or a second execution path.

This typed callback is the smallest form consistent with current code. The catalog says only “log sink”; it does not define chunk shape or a shared task-event abstraction. `C07-F04/F05/F06/F07` are direct catalog consumers, but this Function does not connect any upper production caller.

## Paths and exclusions

Allowed only:

- `internal/controller/sshtransport/run_stream.go`
- `internal/controller/sshtransport/run_stream_test.go`
- `docs/pm/PM03/workers/C05-F05-RUN-STREAM.md`

Forbidden:

- existing `run.go`, `run_test.go`, pool/dial/manager implementation or tests;
- `internal/controller/bootstrap/**`, `internal/controller/httpapi/bootstrap/**`, `internal/controller/app/**`, `cmd/**`;
- `internal/contracts/**`, PM02 nodes/credentials/store, migrations, catalog/core, other PM paths;
- `go.mod`, `go.sum`, C05-F06 through C05-F10, every C07 consumer, C06 task runtime, C07-F09, C13-F06, C15-F03, C16-F04 catalog repair, #17, and #298.

Do not add keepalive, retry/backoff, health, dead-connection eviction, concurrent-miss coalescing, output limits/truncation, fallback, configuration, or a reusable abstraction. Do not delete business, fallback, degradation, or compatibility code.

Conflict keys: `function:C05-F05`, `module:C05`, `path:internal/controller/sshtransport`, `contract:sshtransport.CommandResult`, `provider:C05-F02`, `consumer:C07-F04-F07`, `docs:PM03`.

## Proof and handoff

Use the smallest real proof set:

1. A real in-process SSH server traverses persisted Node/auth/host-key providers through C05-F02 and `RunStream`.
2. Both stdout and stderr are observed before return; per-stream bytes are ordered/exactly once; the final result is complete and separated.
3. Repeated calls reuse one pooled authenticated connection and create independent sessions.
4. Non-zero exit returns output, correct code, preserved exit cause, and safe diagnostics.
5. Sink failure stops callbacks, closes the session, preserves cause and partial result, and leaves the pool reusable.
6. Cancellation returns the context cause promptly, closes the session, and leaves the pool reusable.
7. Provider failure propagates unchanged and never calls the sink.
8. Concurrent stdout/stderr activity proves sink callbacks are serialized under `-race`.

Fresh commands:

- `go test -count=1 ./internal/controller/sshtransport`
- focused concurrency/sink `go test -race -count=1 ./internal/controller/sshtransport -run 'RunStream'`
- `gofmt -l internal/controller/sshtransport/run_stream.go internal/controller/sshtransport/run_stream_test.go`
- `git diff --check`

## Current implementation evidence

- `RunStream` now uses one `GetConnection` result and one per-call SSH session; stdout/stderr are captured separately and delivered through a serialized typed sink. Session cancellation and sink failure close only that session; provider errors and context causes remain unchanged.
- Tests cover persisted Node/auth/host-key providers with the in-process SSH server, pool reuse with independent sessions, complete separated output, non-zero exit and safe diagnostics, sink failure, cancellation, provider failure, and concurrent sink serialization.
- Fresh 2026-08-31 checks passed: `go test -count=1 ./internal/controller/sshtransport`; `go test -race -count=1 ./internal/controller/sshtransport -run 'RunStream'`; `gofmt -l` on both implementation/test files; `git diff --check`.
- Provider/consumer boundary remains `RunStream -> GetConnection -> persisted Node/Auth/HostKey providers -> authenticated pooled SSHConnection -> one new session`; no upper production consumer or out-of-scope Function was changed.

Commit implementation and concise evidence to the existing unique branch, push the same PR, and report exact head, changed paths, results, provider/consumer boundary, and any conflict or current-document drift. Explicit allowed unfinished technical debt: none.

## Documentation and escalation

Keep this file concise and current; replace obsolete lifecycle text rather than appending a diary. Do not edit PM03 README or tracking metadata; PM owns those. Follow `docs/README.md` as the only entry and read this task file as Worker current. Historical documents are not required.

Worker does not read, manage, or wait for Zcode. If current docs or code conflict with this frozen contract, stop the affected implementation and report the exact path, impact, and needed decision to PM03. Worker -> PM03 is the only ordinary escalation chain; do not ask the user or Supervisor for approvals.
