package nodes_test

import (
	"context"
	stderrors "errors"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
)

func TestNodeSSHTesterUsesFixedCommandsNilStdinReturnsStdoutAndPreservesNodeID(t *testing.T) {
	runner := &recordingSSHCommandRunner{responses: []sshCommandResponse{
		{result: nodes.SSHCommandResult{}},
		{result: nodes.SSHCommandResult{Stdout: []byte("Linux xui-test\n")}},
		{result: nodes.SSHCommandResult{Stdout: []byte("ID=debian\nVERSION_ID=12\n")}},
	}}

	const nodeID = " node-test-exact "
	got, err := nodes.NewNodeSSHTester(runner, sshTestCloser{}).TestNodeSSH(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("TestNodeSSH() error = %v", err)
	}
	want := nodes.SSHTestResult{
		DNS:       true,
		Connect:   true,
		Auth:      true,
		Command:   true,
		Uname:     []byte("Linux xui-test\n"),
		OSRelease: []byte("ID=debian\nVERSION_ID=12\n"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TestNodeSSH() = %#v, want %#v", got, want)
	}

	wantCommands := []string{"true", "uname", "cat /etc/os-release"}
	if got := runner.commands(); !reflect.DeepEqual(got, wantCommands) {
		t.Fatalf("commands = %#v, want %#v", got, wantCommands)
	}
	for index, call := range runner.calls {
		if call.nodeID != nodeID {
			t.Fatalf("call %d node ID = %q, want exact node ID", index, call.nodeID)
		}
		if call.stdin != nil {
			t.Fatalf("call %d stdin = %#v, want nil", index, call.stdin)
		}
	}
}

func TestNodeSSHTesterValidatesInputAndDependenciesBeforeRun(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	deadline, deadlineCancel := context.WithTimeout(context.Background(), -time.Second)
	defer deadlineCancel()
	var typedNil *recordingSSHCommandRunner
	runner := &recordingSSHCommandRunner{}

	tests := []struct {
		name      string
		ctx       context.Context
		nodeID    string
		tester    *nodes.NodeSSHTester
		wantCode  derrors.Code
		wantPhase string
		wantErr   error
		wantCalls int
	}{
		{
			name:      "nil context",
			ctx:       nil,
			nodeID:    "node-test-input",
			tester:    nodes.NewNodeSSHTester(runner, sshTestCloser{}),
			wantCode:  derrors.CodeInvalid,
			wantPhase: "input",
			wantCalls: 0,
		},
		{
			name:      "empty node ID",
			ctx:       context.Background(),
			nodeID:    "",
			tester:    nodes.NewNodeSSHTester(runner, sshTestCloser{}),
			wantCode:  derrors.CodeInvalid,
			wantPhase: "input",
			wantCalls: 0,
		},
		{
			name:      "canceled context",
			ctx:       canceled,
			nodeID:    "node-test-canceled",
			tester:    nodes.NewNodeSSHTester(runner, sshTestCloser{}),
			wantErr:   context.Canceled,
			wantCalls: 0,
		},
		{
			name:      "deadline context",
			ctx:       deadline,
			nodeID:    "node-test-deadline",
			tester:    nodes.NewNodeSSHTester(runner, sshTestCloser{}),
			wantErr:   context.DeadlineExceeded,
			wantCalls: 0,
		},
		{
			name:      "nil runner",
			ctx:       context.Background(),
			nodeID:    "node-test-dependencies",
			tester:    nodes.NewNodeSSHTester(nil, sshTestCloser{}),
			wantCode:  derrors.CodeUnavailable,
			wantPhase: "dependencies",
			wantCalls: 0,
		},
		{
			name:      "typed nil runner",
			ctx:       context.Background(),
			nodeID:    "node-test-typed-nil",
			tester:    nodes.NewNodeSSHTester(typedNil, sshTestCloser{}),
			wantCode:  derrors.CodeUnavailable,
			wantPhase: "dependencies",
			wantCalls: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := len(runner.calls)
			got, err := tc.tester.TestNodeSSH(tc.ctx, tc.nodeID)
			if !reflect.DeepEqual(got, nodes.SSHTestResult{}) {
				t.Fatalf("result = %#v, want zero result", got)
			}
			if tc.wantErr != nil {
				if !stderrors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v, want %v", err, tc.wantErr)
				}
			} else {
				assertNodeSSHTestError(t, err, tc.wantCode, tc.wantPhase, tc.nodeID)
			}
			if gotCalls := len(runner.calls) - before; gotCalls != tc.wantCalls {
				t.Fatalf("run calls = %d, want %d", gotCalls, tc.wantCalls)
			}
		})
	}
}

func TestNodeSSHTesterMapsKnownProviderCodesAndStopsAtFirstFailure(t *testing.T) {
	tests := []struct {
		name      string
		code      derrors.Code
		wantPhase string
	}{
		{name: "dns", code: "SSH_DNS", wantPhase: "dns"},
		{name: "connect", code: "SSH_CONNECT", wantPhase: "connect"},
		{name: "auth", code: "SSH_AUTH", wantPhase: "auth"},
		{name: "run", code: "SSH_RUN", wantPhase: "command"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cause := stderrors.New("provider secret output and command secret")
			runner := &recordingSSHCommandRunner{responses: []sshCommandResponse{{
				result: nodes.SSHCommandResult{Stdout: []byte("stdout-secret")},
				err:    derrors.New(tc.code, "provider secret command").WithWrap(cause),
			}}}

			got, err := nodes.NewNodeSSHTester(runner, sshTestCloser{}).TestNodeSSH(context.Background(), "node-test-provider")
			if !reflect.DeepEqual(got, nodes.SSHTestResult{}) {
				t.Fatalf("result = %#v, want zero result", got)
			}
			assertNodeSSHTestError(t, err, nodes.CodeNodeSSHTestFailed, tc.wantPhase, "node-test-provider")
			if !stderrors.Is(err, cause) {
				t.Fatalf("error = %v, want preserved provider cause", err)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatalf("error leaked provider material: %v", err)
			}
			if got := len(runner.calls); got != 1 {
				t.Fatalf("run calls = %d, want first-failure stop at 1", got)
			}
		})
	}
}

func TestNodeSSHTesterMapsLaterCommandFailureAndPreservesOutputSafety(t *testing.T) {
	cause := stderrors.New("SSH provider stderr-secret command-secret")
	runner := &recordingSSHCommandRunner{responses: []sshCommandResponse{
		{result: nodes.SSHCommandResult{}},
		{result: nodes.SSHCommandResult{Stdout: []byte("uname-secret\n")}},
		{result: nodes.SSHCommandResult{Stdout: []byte("os-release-secret\n")}, err: derrors.New("SSH_RUN", "provider stderr-secret").WithWrap(cause)},
	}}

	got, err := nodes.NewNodeSSHTester(runner, sshTestCloser{}).TestNodeSSH(context.Background(), "node-test-command")
	if !reflect.DeepEqual(got, nodes.SSHTestResult{}) {
		t.Fatalf("result = %#v, want zero result", got)
	}
	assertNodeSSHTestError(t, err, nodes.CodeNodeSSHTestFailed, "command", "node-test-command")
	if !stderrors.Is(err, cause) {
		t.Fatalf("error = %v, want preserved command cause", err)
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "cat /etc/os-release") {
		t.Fatalf("error leaked command/output material: %v", err)
	}
	if got := runner.commands(); !reflect.DeepEqual(got, []string{"true", "uname", "cat /etc/os-release"}) {
		t.Fatalf("commands = %#v, want no command after failure", got)
	}
}

func TestNodeSSHTesterRejectsNonZeroCommandWithoutLeakingOutput(t *testing.T) {
	runner := &recordingSSHCommandRunner{responses: []sshCommandResponse{
		{result: nodes.SSHCommandResult{ExitCode: 17, Stdout: []byte("exit-secret")}},
	}}

	got, err := nodes.NewNodeSSHTester(runner, sshTestCloser{}).TestNodeSSH(context.Background(), "node-test-exit")
	if !reflect.DeepEqual(got, nodes.SSHTestResult{}) {
		t.Fatalf("result = %#v, want zero result", got)
	}
	assertNodeSSHTestError(t, err, nodes.CodeNodeSSHTestFailed, "command", "node-test-exit")
	if strings.Contains(err.Error(), "exit-secret") || strings.Contains(err.Error(), "true") {
		t.Fatalf("error leaked output or command: %v", err)
	}
}

func TestNodeSSHTesterPropagatesUnknownProviderErrorUnchanged(t *testing.T) {
	cause := stderrors.New("unknown provider sentinel")
	runner := &recordingSSHCommandRunner{responses: []sshCommandResponse{{err: cause}}}

	got, err := nodes.NewNodeSSHTester(runner, sshTestCloser{}).TestNodeSSH(context.Background(), "node-test-unknown")
	if !reflect.DeepEqual(got, nodes.SSHTestResult{}) {
		t.Fatalf("result = %#v, want zero result", got)
	}
	if err != cause {
		t.Fatalf("error = %v, want unchanged provider error %v", err, cause)
	}
}

func TestNodeSSHTesterStopsWhenContextCancelsAfterRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runner := &recordingSSHCommandRunner{
		responses: []sshCommandResponse{{result: nodes.SSHCommandResult{}}},
		afterRun:  func(int) { cancel() },
	}

	got, err := nodes.NewNodeSSHTester(runner, sshTestCloser{}).TestNodeSSH(ctx, "node-test-cancel")
	if !stderrors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if !reflect.DeepEqual(got, nodes.SSHTestResult{}) || len(runner.calls) != 1 {
		t.Fatalf("result/calls = %#v/%d, want zero/1", got, len(runner.calls))
	}
}

func assertNodeSSHTestError(t *testing.T, err error, wantCode derrors.Code, wantPhase, nodeID string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want %s", wantCode)
	}
	var domainErr *derrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != wantCode || domainErr.Op != "nodes.NodeSSHTester.TestNodeSSH" {
		t.Fatalf("domain error = code %q/op %q, want %q/%q", domainErr.Code, domainErr.Op, wantCode, "nodes.NodeSSHTester.TestNodeSSH")
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: nodes.EventNodeSSHTest},
		{Key: "phase", Value: wantPhase},
		{Key: "node_id", Value: nodeID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	return domainErr
}

type sshCommandResponse struct {
	result nodes.SSHCommandResult
	err    error
}

type sshCommandCall struct {
	nodeID  string
	command string
	stdin   []byte
}

type recordingSSHCommandRunner struct {
	responses []sshCommandResponse
	calls     []sshCommandCall
	afterRun  func(int)
}

func (r *recordingSSHCommandRunner) Run(_ context.Context, nodeID, command string, stdin []byte) (nodes.SSHCommandResult, error) {
	index := len(r.calls)
	r.calls = append(r.calls, sshCommandCall{nodeID: nodeID, command: command, stdin: stdin})
	if r.afterRun != nil {
		r.afterRun(index)
	}
	if index >= len(r.responses) {
		return nodes.SSHCommandResult{}, stderrors.New("test runner response missing")
	}
	response := r.responses[index]
	response.result.Stdout = append([]byte(nil), response.result.Stdout...)
	return response.result, response.err
}

func (r *recordingSSHCommandRunner) commands() []string {
	commands := make([]string, len(r.calls))
	for index := range r.calls {
		commands[index] = r.calls[index].command
	}
	return commands
}

type sshTestCloser struct{}

func (sshTestCloser) CloseConnection(string) error { return nil }
