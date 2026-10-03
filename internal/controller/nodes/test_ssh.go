package nodes

import (
	"context"
	"errors"
	"reflect"
	"strconv"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventNodeSSHTest identifies one persisted Node SSH readiness test. Its
	// diagnostic context contains only the opaque Node ID and stable phase.
	EventNodeSSHTest = "NODE_SSH_TEST"
	// CodeNodeSSHTestFailed identifies a known provider or command failure
	// while testing one Node's SSH readiness.
	CodeNodeSSHTestFailed derrors.Code = "nodes.test_node_ssh_failed"
	operationNodeSSHTest               = "nodes.NodeSSHTester.TestNodeSSH"

	phaseNodeSSHInput        = "input"
	phaseNodeSSHDependencies = "dependencies"
	phaseNodeSSHDNS          = "dns"
	phaseNodeSSHConnect      = "connect"
	phaseNodeSSHAuth         = "auth"
	phaseNodeSSHCommand      = "command"

	sshTestTrueCommand      = "true"
	sshTestUnameCommand     = "uname"
	sshTestOSReleaseCommand = "cat /etc/os-release"

	codeSSHDNS     derrors.Code = "SSH_DNS"
	codeSSHConnect derrors.Code = "SSH_CONNECT"
	codeSSHAuth    derrors.Code = "SSH_AUTH"
	codeSSHRun     derrors.Code = "SSH_RUN"
)

// SSHCommandResult is the non-sensitive portion of one C05-F04 Run result
// consumed by the Node SSH test. Callers adapt their transport result to this
// narrow seam; stderr and other transport state do not cross it.
type SSHCommandResult struct {
	Stdout   []byte
	ExitCode int
}

// SSHCommandRunner is the narrow C05-F04 Run seam consumed by NodeSSHTester.
// Implementations execute one command per call.
type SSHCommandRunner interface {
	Run(context.Context, string, string, []byte) (SSHCommandResult, error)
}

// SSHTestResult is the minimal successful result of testing one persisted
// Node's SSH readiness. The phase booleans describe the fixed DNS, connect,
// authentication, and command stages; outputs are returned without parsing.
type SSHTestResult struct {
	DNS       bool
	Connect   bool
	Auth      bool
	Command   bool
	Uname     []byte
	OSRelease []byte
}

// NodeSSHTester runs the fixed read-only SSH readiness commands through a
// caller-owned C05-F04 runner. It owns no Node, credential, host-key, or
// transport lifecycle; the injected closer invalidates its per-Node cache.
type NodeSSHTester struct {
	runner SSHCommandRunner
	closer NodeConnectionCloser
}

// NewNodeSSHTester binds the caller-owned runner and fresh-test invalidation seam.
func NewNodeSSHTester(runner SSHCommandRunner, closer NodeConnectionCloser) *NodeSSHTester {
	return &NodeSSHTester{runner: runner, closer: closer}
}

// TestNodeSSH verifies one exact persisted Node through the C05-F04 Run seam.
// It first invalidates cached/in-flight connections, then executes true, uname,
// and cat /etc/os-release, passing nil
// stdin to every call and stopping at the first failure.
func (p *NodeSSHTester) TestNodeSSH(ctx context.Context, nodeID string) (SSHTestResult, error) {
	if ctx == nil {
		return SSHTestResult{}, nodeSSHTestError(
			derrors.CodeInvalid,
			"node SSH test input is invalid",
			phaseNodeSSHInput,
			nodeID,
			errors.New("context is required"),
		)
	}
	if err := ctx.Err(); err != nil {
		return SSHTestResult{}, err
	}
	if nodeID == "" {
		return SSHTestResult{}, nodeSSHTestError(
			derrors.CodeInvalid,
			"node SSH test input is invalid",
			phaseNodeSSHInput,
			nodeID,
			errors.New("node ID is invalid"),
		)
	}
	if p == nil || isNilSSHCommandRunner(p.runner) {
		return SSHTestResult{}, nodeSSHTestError(
			derrors.CodeUnavailable,
			"node SSH test is unavailable",
			phaseNodeSSHDependencies,
			nodeID,
			nil,
		)
	}

	if p.closer == nil {
		return SSHTestResult{}, derrors.New(derrors.CodeUnavailable, "SSH test connection closer is unavailable")
	}
	if err := p.closer.CloseConnection(nodeID); err != nil {
		return SSHTestResult{}, err
	}
	if _, err := p.run(ctx, nodeID, sshTestTrueCommand); err != nil {
		return SSHTestResult{}, err
	}

	uname, err := p.run(ctx, nodeID, sshTestUnameCommand)
	if err != nil {
		return SSHTestResult{}, err
	}

	osRelease, err := p.run(ctx, nodeID, sshTestOSReleaseCommand)
	if err != nil {
		return SSHTestResult{}, err
	}

	return SSHTestResult{
		DNS:       true,
		Connect:   true,
		Auth:      true,
		Command:   true,
		Uname:     append([]byte(nil), uname.Stdout...),
		OSRelease: append([]byte(nil), osRelease.Stdout...),
	}, nil
}

func (p *NodeSSHTester) run(ctx context.Context, nodeID, command string) (SSHCommandResult, error) {
	if err := ctx.Err(); err != nil {
		return SSHCommandResult{}, err
	}
	result, err := p.runner.Run(ctx, nodeID, command, nil)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return SSHCommandResult{}, ctxErr
	}
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return SSHCommandResult{}, err
		}
		if phase, ok := nodeSSHProviderPhase(err); ok {
			return SSHCommandResult{}, nodeSSHTestError(
				CodeNodeSSHTestFailed,
				"node SSH test failed",
				phase,
				nodeID,
				err,
			)
		}
		return SSHCommandResult{}, err
	}
	if result.ExitCode != 0 {
		return SSHCommandResult{}, nodeSSHTestError(
			CodeNodeSSHTestFailed,
			"node SSH test failed",
			phaseNodeSSHCommand,
			nodeID,
			commandExitError{code: result.ExitCode},
		)
	}
	return result, nil
}

func nodeSSHProviderPhase(err error) (string, bool) {
	code, ok := derrors.CodeOf(err)
	if !ok {
		return "", false
	}
	switch code {
	case codeSSHDNS:
		return phaseNodeSSHDNS, true
	case codeSSHConnect:
		return phaseNodeSSHConnect, true
	case codeSSHAuth:
		return phaseNodeSSHAuth, true
	case codeSSHRun:
		return phaseNodeSSHCommand, true
	default:
		return "", false
	}
}

func isNilSSHCommandRunner(runner SSHCommandRunner) bool {
	if runner == nil {
		return true
	}
	value := reflect.ValueOf(runner)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func nodeSSHTestError(code derrors.Code, message, phase, nodeID string, cause error) error {
	domainErr := derrors.New(code, message).
		WithOp(operationNodeSSHTest).
		WithContext(
			"event", EventNodeSSHTest,
			"phase", phase,
			"node_id", nodeID,
		)
	if cause == nil {
		return domainErr
	}
	return domainErr.WithWrap(safeNodeSSHTestCause{cause: cause})
}

type safeNodeSSHTestCause struct {
	cause error
}

func (c safeNodeSSHTestCause) Error() string { return "node SSH test operation failed" }

func (c safeNodeSSHTestCause) Unwrap() error { return c.cause }

type commandExitError struct {
	code int
}

func (e commandExitError) Error() string {
	return "remote SSH test command exited unsuccessfully (status " + strconv.Itoa(e.code) + ")"
}
