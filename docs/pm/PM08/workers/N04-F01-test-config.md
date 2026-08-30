# PM08 Worker handoff: N04-F01 `TestConfig`

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task identity

- Role: unique formal PM08 Worker; Function ID: `N04-F01`.
- PM tracking issue: [#41](https://github.com/wcyws/xui/issues/41).
- Worker issue: [#42](https://github.com/wcyws/xui/issues/42).
- Baseline: `45d98e9518f2b77c2773947f97ca00f81c921dd1` (`main`).
- Branch: `pm08/n04-f01-test-config-42`.
- Worker commit: `0c9d47c974005689833c6223e84eb029b106d87c`.

## Exact contract

```go
func TestConfig(binary, configPath string) (TestResult, error)
```

The function executes the official argument array:

```text
<binary> run -test -c <configPath>
```

`TestResult` preserves `Started`, `ExitCode`, `Stdout`, and `Stderr`. A zero
error means the process exited successfully. A started process with any
nonzero exit returns the result plus `*TestConfigError`; exit `23` additionally
matches `ErrConfigInvalid`, while all nonzero exits match
`ErrConfigTestFailed`. A missing executable matches `ErrBinaryNotFound` and
retains the underlying `os/exec` path error for `errors.As`/`errors.Is`.

`TestConfig` intentionally has no context parameter because the frozen
catalog contract is exactly `(binary, configPath)`. The implementation still
uses `exec.CommandContext(context.Background(), ...)`; context cancellation is
therefore not part of this API’s contract.

## Implementation and tests

Changed implementation paths:

- `internal/node/xray/test_config.go`
- `internal/node/xray/test_config_test.go`

The test creates a real temporary fake executable and verifies exact argv,
including a config path containing spaces and shell metacharacters. It also
verifies stdout/stderr preservation for success, exit `23`, and another
nonzero exit; missing-binary classification; `errors.Is` sentinels; and
`errors.As` access to both `*TestConfigError` and the underlying
`*exec.ExitError`/path error.

No shell interpolation, generic command runner, Slot/Bundle Apply behavior,
systemd/restart/reload/process lifecycle, state/migrations, IPC, shared
contract, or caller implementation was added.

## Fixed Reference evidence

- Checkout: `/work/xui/reference_projects/Xray-core`.
- Reference commit: `5ca6f4b7d4dc20a881d4330e498892697627ec0c`.
- Binary: `/work/xui/reference_projects/Xray-core/.tools/xray`.
- Binary version: `Xray 26.7.28 ... 5ca6f4b (go1.26.0 linux/amd64)`.
- Source read: `main/run.go:43-44,59,81-91`; the `-test` flag is documented
  there, config startup failure exits `23`, and successful test mode prints
  `Configuration OK.`.

Adopted from the Reference: the exact `run -test -c <config>` command shape,
the success marker, and exit `23` for configuration startup failure.

Rejected/not applicable from the Reference: Xray’s process startup and server
lifecycle, config discovery defaults, `-format` handling, logging setup, and
all runtime behavior outside the read-only config-test boundary.

Independent smoke commands and observed results:

```text
$ printf '%s' '{}' | /work/xui/reference_projects/Xray-core/.tools/xray run -test -format json -c /dev/stdin
Xray 26.7.28 (Xray, Penetrates Everything.) 5ca6f4b (go1.26.0 linux/amd64)
A unified platform for anti-censorship.
2026/08/08 13:48:38.592521 [Info] infra/conf/serial: Reading config: &{Name:/dev/stdin Format:json}
Configuration OK.
exit 0

$ printf '%s' '{' | /work/xui/reference_projects/Xray-core/.tools/xray run -test -format json -c /dev/stdin
Xray 26.7.28 (Xray, Penetrates Everything.) 5ca6f4b (go1.26.0 linux/amd64)
A unified platform for anti-censorship.
Failed to start: main: failed to load config files: [/dev/stdin] > infra/conf/serial: failed to decode config: &{Name:/dev/stdin Format:json} > infra/conf/serial: failed to read config file > unexpected EOF
exit 23
```

## Verification evidence

The required red test was observed before implementation:

```text
$ go test -count=1 ./internal/node/xray/...
FAIL ... [build failed]
undefined: TestConfig
undefined: TestResult
undefined: ErrConfigTestFailed
```

Fresh post-implementation commands:

```text
$ test -z "$(gofmt -l internal/node/xray/*.go)"
pass (no output)

$ git diff --check
pass (no output)

$ go vet ./internal/node/xray/...
pass (no output)

$ go test -count=1 ./internal/node/xray/...
ok  github.com/wcyws/xui/internal/node/xray  0.023s

$ go test -count=1 ./...
ok  github.com/wcyws/xui/cmd/xnode
ok  github.com/wcyws/xui/internal/contracts/bundle
ok  github.com/wcyws/xui/internal/contracts/errors
ok  github.com/wcyws/xui/internal/contracts/result
ok  github.com/wcyws/xui/internal/controller/credentials
ok  github.com/wcyws/xui/internal/controller/httpapi/common
ok  github.com/wcyws/xui/internal/node/install
ok  github.com/wcyws/xui/internal/node/xray
ok  github.com/wcyws/xui/internal/xraymodel/ir
```

## Residual risks and boundaries

- The frozen two-argument API has no caller-supplied cancellation; adding one
  requires a PM-owned contract decision.
- A missing executable has no process exit status; its result is marked
  `Started=false` and the exit-code field remains zero.
- The baseline contains no N04-F09 or N07-F03 implementation, so this handoff
  proves the provider boundary independently rather than claiming caller
  integration.
- The fixed-Xray smoke is a direct binary smoke; the fake-executable tests
  prove the Go boundary’s argv/output/error behavior without depending on the
  full Xray runtime.

## Final workspace state

The Worker commit contains only the two implementation/test files above and
this handoff file. The Worker did not push.

## PM acceptance

- PM independently reviewed the complete diff from baseline `45d98e9` and
  confirmed that the Worker commit changes only the two Xray files and this
  handoff file.
- PM fresh verification passed the gofmt check, commit diff check,
  `go vet ./internal/node/xray/...`, all four verbose focused tests, and
  `go test -count=1 ./...` across all nine packages present at the baseline.
- PM independently repeated the fixed-Xray smoke: legal JSON exited `0` and
  printed `Configuration OK.`; invalid JSON exited `23`.
- No implementation blocker or extra technical-debt issue was found. Caller
  integration remains future `N04-F09` / `N07-F03` work, not a hidden claim of
  this tracer.
