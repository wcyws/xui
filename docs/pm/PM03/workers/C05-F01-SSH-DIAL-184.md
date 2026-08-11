# PM03 Worker — C05-F01 SSH Dial

## Identity and gate evidence

- Function: `C05-F01` — `Dial(ctx, endpoint, auth) -> *SSHConnection`
- Function Issue: [#184](https://github.com/wcyws/xui/issues/184)
- Frozen review / Reviewer: [#181](https://github.com/wcyws/xui/issues/181)
- PM03 Session: `019ff04e-4edf-73e1-96ad-65233ab3b915`
- Worker Session: `019ff052-f358-7da1-ac9c-2662f4cf430a`
- Worker model/reasoning: `gpt-5.6-luna / max`
- Host/access: `remote-ssh-codex-managed:wcyws`, unrestricted filesystem,
  approval policy `never`
- Runtime identity: `uid=1001(wcyws) gid=0(root)`; `sudo -n id` returned
  `uid=0(root) gid=0(root)`
- Independent Codex state: `HOME=/home/wcyws`,
  `CODEX_HOME=/home/wcyws/.codex`; the Worker did not move to or borrow the
  root user's Codex configuration, authentication, or quota
- Cwd/worktree: `/home/wcyws/.codex/worktrees/f0f7/xui`
- Baseline: `HEAD == origin/main ==
  66e709fab6cb96c0bfcc66a2bceb8793947bd087`
- Branch: `pm03/c05-f01-ssh-dial-184`
- Implementation commit: `0cc4eab155ea133d3256ce5f60e8198803510aa7`
- Remediation commit: `be442d3dbf5e7d98ae9672130f056410f0587ef4`; same branch and PR only
- PR: [#185](https://github.com/wcyws/xui/pull/185), Ready/non-draft, with
  `Closes #184` and Reviewer contract `#181`; this branch has exactly this one
  PR and must not be merged by the Worker

The startup audit found no competing C05-F01 Worker, branch, PR, or issue;
there was no existing `internal/controller/sshtransport` package and no
`golang.org/x/crypto` dependency before this slice. Active catalog ownership is
`C03-F06 → C05-F01 → C05-F02`, with PM03 owning the Worker package.

## Contract and data flow

The public seam remains the frozen `Endpoint`, mandatory injected
`HostKeyVerifier`, `NewDialer`, `Dialer.Dial`, and caller-owned
concurrent-safe/idempotent `SSHConnection.Close`. `Dial` validates exact host,
port, timeout, username, and exclusive auth material; parses password or
unencrypted private-key auth; uses `net.Dialer.DialContext`; watches caller
context through `ssh.NewClientConn`; then constructs `ssh.NewClient` and
transfers ownership exactly once.

Runtime failures use stable `SSH_DNS`, `SSH_CONNECT`, or `SSH_AUTH`
`DomainError` codes, preserve the cause for `errors.Is`/`errors.As`, and expose
only `event=SSH_DIAL`, `phase`, exact `host`, and decimal `port` context. No
username, password, private key, signer, server key bytes, or complete
`AuthMaterial` is logged or placed in diagnostics.

## Allowed paths and proof

- `internal/controller/sshtransport/dial.go`
- `internal/controller/sshtransport/dial_test.go`
- `internal/controller/sshtransport/dial_external_test.go`
- `go.mod` / `go.sum` with direct `golang.org/x/crypto/ssh v0.53.0`
- this note and the PM03 README status/handoff

Focused tests are deterministic and in-process only: password and unencrypted
private-key SSH servers, exact endpoint/username and fixed host-key checks,
invalid/auth/verifier/key zero-network failures, injected DNS/connect/refused/
timeout-like errors, stalled-handshake `context.DeadlineExceeded` and
`context.Canceled`, host-key/server-auth rejection, real-success concurrent/
repeated Close, and same-package fake-client at-most-once/stable-error Close.

The deterministic key fixtures are intentionally duplicated between the
package-external caller tests and same-package injected-failure tests. The
external package proves the public seam, while the same-package tests require
unexported injected dial and fake-client seams; PM03 rejects a shared test-only
package or production export because the extra abstraction would violate this
minimal slice.

## Handoff

The Worker owns no keepalive, pool, C05-F02/C05-F04, Run, SFTP, bootstrap,
real-host infrastructure, C22/NodeSnapshot, cmd/config/static SPA, adjacent
CRUD, broad security/testing/governance, Dependabot, or Reference work. The
Worker implementation/remediation and PM fixed-head re-review/focused verification
are complete. Worker Session `019ff052-f358-7da1-ac9c-2662f4cf430a` is archived
and absent from the PM03 Active list. [PR #185](https://github.com/wcyws/xui/pull/185)
is Ready for the Supervisor final gate and remains open/non-draft/clean/unmerged;
Issue #184 remains open. No Worker archive or Ready handoff is pending. Do not
start another Worker or claim Supervisor acceptance/merge. Supervisor owns final
merge, Issue #184, branch/worktree, and PM lifecycle. C05-F02 remains blocked on
the production Node endpoint, CredentialRef, host-key trust source, and pool
ownership contract.

## Final evidence

- `go test -count=1 ./internal/controller/sshtransport`: pass
- `gofmt -l` on `dial.go`, `dial_test.go`, and `dial_external_test.go`: no output
- `git diff --check` and staged diff check: pass
- fixed-head proof additions: injected `ECONNREFUSED` and timeout-like
  `net.Error` both classify as `SSH_CONNECT` with preserved causes; stalled
  handshake proves both `context.DeadlineExceeded` and `context.Canceled` as
  `SSH_AUTH`; malformed private-key bytes are absent from diagnostics; a real
  in-process successful dial closes concurrently/repeatedly with stable results
  while the fake-client test retains exact underlying-close-at-most-once and
  stable-error proof
- exact-path audit: only the allowed SSH transport/tests, `go.mod`/`go.sum`,
  PM03 README, and this Worker note changed
- secret-free diagnostic audit: no logging/printing calls and no username,
  password, private key, signer, server key bytes, or complete AuthMaterial in
  diagnostics
- PR template inspected at `.github/pull_request_template.md`; exactly one
  Ready non-draft PR opened at [#185](https://github.com/wcyws/xui/pull/185)
