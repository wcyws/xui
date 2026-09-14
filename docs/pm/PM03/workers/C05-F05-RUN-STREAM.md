# C05-F05 — Stream remote command output

## Task

- Function: `C05-F05`.
- Exact source base: `6ce3011d2766b0f87b1eb9a6b5607e95b934e8c5` (`origin/main` at freeze).
- Issue: [#986](https://github.com/wcyws/xui/issues/986); tracking: [#269](https://github.com/wcyws/xui/issues/269).
- Merged PR: [#987](https://github.com/wcyws/xui/pull/987).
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

This typed callback is the smallest form consistent with current code. The catalog says only “log sink”; it does not define chunk shape or a shared task-event abstraction. `C07-F04 InstallNodeLayout` and `C07-F06 InitializeNodeState` now call RunStream through their injected runner. C07-F05/F07 and other catalog consumers remain target call edges unless implemented; neither these leaves nor a typed sink prove full Bootstrap or Task-page streaming is connected.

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

## Original implementation evidence

- `RunStream` now uses one `GetConnection` result and one per-call SSH session; stdout/stderr are captured separately and delivered through a serialized typed sink. Session cancellation and sink failure close only that session; provider errors and context causes remain unchanged.
- Tests cover persisted Node/auth/host-key providers with the in-process SSH server, pool reuse with independent sessions, complete separated output, non-zero exit and safe diagnostics, sink failure, cancellation, provider failure, and concurrent sink serialization.
- Fresh 2026-08-31 checks passed: `go test -count=1 ./internal/controller/sshtransport`; `go test -race -count=1 ./internal/controller/sshtransport -run 'RunStream'`; `gofmt -l` on both implementation/test files; `git diff --check`.
- Provider/consumer boundary remains `RunStream -> GetConnection -> persisted Node/Auth/HostKey providers -> authenticated pooled SSHConnection -> one new session`; the original leaf delivery changed no upper consumer; later layout/state consumers are described above.

Explicit allowed unfinished technical debt: none.

验证仅对应所列原交付版本；本轮为文档修复，未重跑产品测试。当前状态与入口见 [PM README](../README.md)。
