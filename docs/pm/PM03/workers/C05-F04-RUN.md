# C05-F04 — Run remote command through the authenticated pool

## Task

- Role: PM03 Worker; Function: `C05-F04`.
- Baseline: `5ba9aa286cfe5236b0c6351bdf79848afa14e6f5` (`origin/main` at freeze).
- Issue: [#980](https://github.com/wcyws/xui/issues/980); branch: `pm03/c05-f04-run`; PR target: `main`.
- Goal: make `ConnectionManager.Run` the first production-capable consumer of the C05-F02 authenticated connection pool. No real upper production caller is connected by this task.

## Frozen interface and behavior

```go
type CommandResult struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

func (m *ConnectionManager) Run(ctx context.Context, nodeID string, command string, stdin []byte) (CommandResult, error)
```

The exact chain is `Run -> GetConnection -> NodeRepo.Get / ResolveAuth / HostKeyProvider.VerifyHostKey / Dial -> authenticated pooled SSHConnection -> ssh.Client.NewSession -> remote non-interactive command`.

- Pass `command` exactly to the SSH session: do not trim it, wrap it in local `sh -c`, request a PTY, or add environment variables.
- Write `stdin` exactly. Nil and empty input must produce immediate EOF.
- Create and close one new session per call. Never close, replace, or evict the pooled connection.
- Capture complete stdout and stderr separately. Exit 0 returns the result and nil.
- A non-zero remote exit returns the complete result and valid exit code, with an `SSH_RUN` `DomainError` that preserves the `*ssh.ExitError` cause.
- Session creation/start/wait failures return `SSH_RUN` with phase `session`, `start`, or `wait`. Propagate C05-F02 provider errors unchanged.
- `ctx` covers connection acquisition and the complete session. Cancellation closes only this session, waits for the execution goroutine to finish, preserves captured output, and returns an error matching `context.Canceled` or `context.DeadlineExceeded`. The pooled connection must remain reusable.
- Diagnostics contain only `event=SSH_RUN`, `node_id`, the first command token as `command_name`, `phase`, and exit code when present. Never record the full command/arguments, stdin, stdout, stderr, credentials, or host-key bytes.
- Side effects are limited to possible pool connection creation/publication, one session, and the caller-specified remote command. The command itself may modify the Node.

Do not add keepalive, retry/backoff, health checks, dead-connection eviction, concurrent-miss coalescing, output limits, fallback, a shared abstraction, or a dependency.

## Paths

Allowed only:

- `internal/controller/sshtransport/run.go`
- `internal/controller/sshtransport/run_test.go`
- `docs/pm/PM03/workers/C05-F04-RUN.md`

Forbidden:

- `dial.go`, `manager.go`, and C05-F01/F02/F03 tests;
- `bootstrap/**`, `httpapi/bootstrap/**`, `app/**`, `cmd/**`;
- `internal/contracts/**`, PM02 nodes/credentials/store, migrations;
- `go.mod`, `go.sum`, `docs/catalog/**`, `docs/core/**`, other PM docs;
- C05-F05 through C05-F10 and every upper consumer/composition path.

Do not delete or replace existing business or fallback behavior. Drift in #17 belongs to PM00 and drift in #298 belongs to PM06; neither belongs in this PR.

Conflict keys: `function:C05-F04`, `module:C05`, `path:internal/controller/sshtransport`, `contract:sshtransport.CommandResult`, `provider:C05-F02`, `docs:PM03`.

## Proof and handoff

Use the smallest proof set:

1. A real in-process SSH server traverses persisted Node/auth/host-key providers through C05-F02 and a real Run session.
2. Exact stdin round-trip, separated stdout/stderr, and exit 0.
3. Non-zero exit returns complete output, correct code, and preserved `*ssh.ExitError` cause.
4. Cancellation returns the context cause promptly without goroutine/session leak, and the same pooled connection executes again.
5. Diagnostics contain only the safe command name and do not contain arguments, input, output, or secrets.
6. `go test -count=1 ./internal/controller/sshtransport`, `gofmt -l` on changed Go files, and `git diff --check` pass.

## Implementation evidence

- Implemented `CommandResult` and `ConnectionManager.Run` in `internal/controller/sshtransport/run.go`.
- `Run` obtains the authenticated pooled connection through `GetConnection`, creates one `ssh.Client.NewSession`, assigns exact stdin and separate stdout/stderr buffers, starts the exact command without a PTY or environment changes, waits for completion, and closes only that session.
- Session/start/wait failures use `CodeSSHRun` with `event`, `phase`, `node_id`, and the first command token; non-zero exits add `exit_code` and preserve the `*ssh.ExitError` cause. Start and other non-exit causes remain unwrap-able while their diagnostic text is sanitized.
- `ctx` cancellation closes the current session, waits for the execution goroutine, returns the context cause with captured output, and leaves the pooled connection available for another session.
- `internal/controller/sshtransport/run_test.go` uses a real in-process SSH server and persisted Node, credential, and host-key repositories to prove exact command/stdin, separated output, exit 0/non-zero behavior, safe diagnostics, cancellation cleanup, and pooled-connection reuse.
- Fresh checks: `go test -count=1 ./internal/controller/sshtransport` and `go test -race -count=1 ./internal/controller/sshtransport` pass; `gofmt -l internal/controller/sshtransport/run.go internal/controller/sshtransport/run_test.go` is empty; `git diff --check` passes.
- No upper production caller is connected by this Function. No approved unfinished technical debt.

Commit the implementation and task evidence, push the unique branch, and open one PR linked to #980 and tracking #269. Report exact head, changed paths, fresh results, limitations, and any conflict/current-document drift to PM03. Worker does not read, manage, or wait for Zcode; report any candidate only as a short marker.

## Documentation responsibility

Keep this file as the task's concise implementation evidence. Remove obsolete task state instead of appending a diary. Do not edit PM03 README; the PM owns tracking/current and the Issue/PR lifecycle. Historical documents are not required for this task.
