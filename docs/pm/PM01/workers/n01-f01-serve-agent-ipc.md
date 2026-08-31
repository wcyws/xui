# N01-F01 prerequisite: Serve Node IPC accept loop

## Contract

Issue [#1035](https://github.com/wcyws/xui/issues/1035) freezes the public seam:

```go
func ServeCommands(ctx context.Context, listener *UnixListener, registry *CommandRegistry) error
```

`ServeCommands` continuously accepts Unix connections and dispatches each one
independently through `(*CommandRegistry).HandleCommand`. Cancellation closes
the listener owned by this leaf, waits for close/socket cleanup to finish, and
does not report the resulting Accept failure. A non-cancellation Accept failure
is returned with its underlying cause preserved. Per-connection malformed
requests, response write failures, and handler failures do not stop later
accepts.

Cancellation classification uses an explicit watcher marker closed immediately
before this leaf calls `listener.Close`; it never infers cause from a later
`ctx.Err()` observation. An Accept failure observed without that marker is
returned with `%w`. An Accept failure observed after the marker waits for the
cancel-close cleanup to finish and returns nil. The real-socket public-seam
tests prove both marked cancellation cleanup and unmarked external-close cause
preservation. A public seam cannot deterministically pause the Serve goroutine
between `Accept` returning and its branch, so the marker-before-close ordering
is also a PM code-review invariant; no private hook or call-count test is used.

Direct providers are N02-F01 `ListenUnixSocket`, N02-F02 `CommandRegistry`, and
N02-F03 `(*CommandRegistry).HandleCommand`. The direct future consumer is
N01-F01 `RunAgent`; future `cmd/xnode-agent` and the systemd actor are not part
of this task.

## Evidence

- RED commit: `0a05723`; the frozen focused command failed to compile at all
  three public-seam call sites with `undefined: ServeCommands`.
- Verified implementation head: `4c91c6e462635bab367d40512b8e9ea8ee536db5`.
- PM fixed-head review correction replaces `ctx.Err()` classification with the
  explicit cancellation-close marker; the corrected exact head is recorded in
  the final handoff and PR evidence.
- GREEN: `go test -count=1 ./internal/node/ipc/common -run '^TestServeCommands'`.
- Race GREEN: `go test -race -count=1 ./internal/node/ipc/common -run '^TestServeCommands'`.
- Existing `^TestCommandRegistryHandleCommand` focused tests pass. The exact
  listener-focused run has only the frozen root-only baseline failure at
  `TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe`; all
  other listener tests and the sibling `symlink_path` subtest pass unchanged.
- `gofmt`, `git diff --check`, and the strict three-path allowlist pass.
- PR: [#1036](https://github.com/wcyws/xui/pull/1036), branch
  `pm01/n01-f01-serve-agent-ipc`, base `main` at
  `aef7051808f7d54c04aca7d24b07bee850b9f2d2`.
- Changed paths are limited to `internal/node/ipc/common/serve_commands.go`,
  `internal/node/ipc/common/serve_commands_test.go`, and this document.

## Non-goals and debt

This task does not implement or close N01-F01 and does not add retries,
backoff, graceful drain, connection limits, keepalive, streaming, signal or
logging frameworks, fallback behavior, catalog/shared-contract changes, or
future agent composition. Approved debt: none.
