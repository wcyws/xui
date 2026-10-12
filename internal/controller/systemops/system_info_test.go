package systemops

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

func TestSystemInfoReaderGetSystemInfoUsesFixedRunOrderAndParsesResults(t *testing.T) {
	runner := &recordingRunner{responses: successfulResponses()}
	reader := NewSystemInfoReader(runner)

	got, err := reader.GetSystemInfo(context.Background(), "node-1")
	if err != nil {
		t.Fatalf("GetSystemInfo() error = %v", err)
	}

	want := SystemInfo{
		OS:        "debian",
		OSVersion: "12",
		Kernel:    "6.1.0-xui",
		Arch:      "x86_64",
		Packages: []PackageInfo{
			{Name: "curl", Version: "7.88.1-10+deb12u8"},
			{Name: "openssh-server", Version: "1:9.2p1-2+deb12u3"},
		},
		Services: []ServiceInfo{
			{Unit: "ssh.service", Load: "loaded", Active: "active", Sub: "running"},
			{Unit: "xray.service", Load: "loaded", Active: "inactive", Sub: "dead"},
			{Unit: "failed.service", Load: "loaded", Active: "failed", Sub: "failed"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SystemInfo = %#v, want %#v", got, want)
	}

	wantCommands := []string{
		osReleaseCommand,
		kernelCommand,
		architectureCommand,
		packagesCommand,
		servicesCommand,
	}
	if got := runner.commands(); !reflect.DeepEqual(got, wantCommands) {
		t.Fatalf("commands = %#v, want %#v", got, wantCommands)
	}
	for index, call := range runner.calls {
		if call.nodeID != "node-1" {
			t.Fatalf("call %d node ID = %q, want node-1", index, call.nodeID)
		}
		if call.stdin != nil {
			t.Fatalf("call %d stdin = %#v, want nil", index, call.stdin)
		}
	}
}

func TestSystemInfoReaderPreservesCompleteServicesWithExactDebianFooter(t *testing.T) {
	const footer = "To show all installed unit files use 'systemctl list-unit-files'."
	for _, version := range []string{"12", "13"} {
		responses := successfulResponses()
		responses[0].stdout = "ID=debian\nVERSION_ID=" + version + "\n"
		responses[4].stdout += footer + "\n"
		runner := &recordingRunner{responses: responses}
		got, err := NewSystemInfoReader(runner).GetSystemInfo(context.Background(), "node-1")
		if err != nil || got.OSVersion != version || len(got.Packages) != 2 || len(got.Services) != 3 || got.Services[1].Active != "inactive" || got.Services[2].Active != "failed" {
			t.Fatal(got, err)
		}
		if len(runner.calls) != 5 || runner.calls[4].command != servicesCommand {
			t.Fatal("original fixed provider commands changed")
		}
	}
	for _, malformed := range []string{
		"To show all installed unit files use 'systemctl list-unit-files'",
		"To show all installed unit files use 'systemctl other'.",
		footer + " unexpected",
		"unknown footer",
		"bad.service loaded active",
	} {
		responses := successfulResponses()
		responses[4].stdout += malformed + "\n"
		got, err := NewSystemInfoReader(&recordingRunner{responses: responses}).GetSystemInfo(context.Background(), "node-1")
		if err == nil || !reflect.DeepEqual(got, SystemInfo{}) {
			t.Fatal("nearby malformed output was accepted", malformed, got, err)
		}
	}
}

func TestSystemInfoReaderGetSystemInfoStopsWithZeroOutputOnCommandOrParseFailure(t *testing.T) {
	cause := stderrors.New("provider failure")
	cases := []struct {
		name      string
		responses []runResponse
		wantPhase string
		wantCause error
		wantCalls int
	}{
		{
			name: "command",
			responses: append(successfulResponses()[:2], runResponse{
				err: cause,
			}),
			wantPhase: phaseArchitecture,
			wantCause: cause,
			wantCalls: 3,
		},
		{
			name: "non-zero-exit",
			responses: append(successfulResponses()[:3], runResponse{
				result: sshtransport.CommandResult{ExitCode: 7},
			}),
			wantPhase: phasePackages,
			wantCalls: 4,
		},
		{
			name:      "os-release-parse",
			responses: []runResponse{{stdout: "ID=debian\n"}},
			wantPhase: phaseOSRelease,
			wantCalls: 1,
		},
		{
			name: "kernel-parse",
			responses: []runResponse{
				{stdout: "ID=debian\nVERSION_ID=12\n"},
				{stdout: "6.1.0 extra\n"},
			},
			wantPhase: phaseKernel,
			wantCalls: 2,
		},
		{
			name: "architecture-parse",
			responses: []runResponse{
				{stdout: "ID=debian\nVERSION_ID=12\n"},
				{stdout: "6.1.0\n"},
				{stdout: "x86_64 extra\n"},
			},
			wantPhase: phaseArchitecture,
			wantCalls: 3,
		},
		{
			name: "packages-parse",
			responses: append(successfulResponses()[:3], runResponse{
				stdout: "curl\t7.88.1\textra\n",
			}),
			wantPhase: phasePackages,
			wantCalls: 4,
		},
		{
			name: "services-parse",
			responses: append(successfulResponses()[:4], runResponse{
				stdout: "not-a-service-row\n",
			}),
			wantPhase: phaseServices,
			wantCalls: 5,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &recordingRunner{responses: tc.responses}
			got, err := NewSystemInfoReader(runner).GetSystemInfo(context.Background(), tc.name)
			if !reflect.DeepEqual(got, SystemInfo{}) {
				t.Fatalf("SystemInfo = %#v, want zero value", got)
			}
			assertSystemInfoError(t, err, tc.wantPhase, tc.wantCause)
			if len(runner.calls) != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", len(runner.calls), tc.wantCalls)
			}
		})
	}
}

func TestSystemInfoReaderGetSystemInfoCancellationReturnsTypedErrorAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runner := &recordingRunner{
		responses: successfulResponses(),
		afterRun: func(index int) {
			if index == 0 {
				cancel()
			}
		},
	}

	got, err := NewSystemInfoReader(runner).GetSystemInfo(ctx, "node-canceled")
	if !reflect.DeepEqual(got, SystemInfo{}) {
		t.Fatalf("SystemInfo = %#v, want zero value", got)
	}
	assertSystemInfoError(t, err, phaseOSRelease, context.Canceled)
	if len(runner.calls) != 1 {
		t.Fatalf("calls after cancellation = %d, want 1", len(runner.calls))
	}
}

func TestSystemInfoReaderGetSystemInfoRejectsEmptyNodeID(t *testing.T) {
	got, err := NewSystemInfoReader(&recordingRunner{}).GetSystemInfo(context.Background(), "")
	if !reflect.DeepEqual(got, SystemInfo{}) {
		t.Fatalf("SystemInfo = %#v, want zero value", got)
	}
	var domainErr *derrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != derrors.CodeInvalid {
		t.Fatalf("code = %s, want %s", domainErr.Code, derrors.CodeInvalid)
	}
	if gotPhase := contextValue(domainErr, "phase"); gotPhase != phaseNodeID {
		t.Fatalf("phase = %q, want %q", gotPhase, phaseNodeID)
	}
}

func assertSystemInfoError(t *testing.T, err error, wantPhase string, wantCause error) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	var domainErr *derrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != CodeSystemInfoFailed {
		t.Fatalf("code = %s, want %s", domainErr.Code, CodeSystemInfoFailed)
	}
	if got := contextValue(domainErr, "event"); got != EventSystemInfo {
		t.Fatalf("event = %q, want %q", got, EventSystemInfo)
	}
	if got := contextValue(domainErr, "phase"); got != wantPhase {
		t.Fatalf("phase = %q, want %q", got, wantPhase)
	}
	if domainErr.Unwrap() == nil {
		t.Fatal("error has no preserved cause")
	}
	if wantCause != nil && !stderrors.Is(err, wantCause) {
		t.Fatalf("error = %v, does not preserve cause %v", err, wantCause)
	}
}

func contextValue(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}

type runResponse struct {
	stdout string
	result sshtransport.CommandResult
	err    error
}

type runCall struct {
	nodeID  string
	command string
	stdin   []byte
}

type recordingRunner struct {
	responses []runResponse
	calls     []runCall
	afterRun  func(int)
}

func (r *recordingRunner) Run(_ context.Context, nodeID, command string, stdin []byte) (sshtransport.CommandResult, error) {
	index := len(r.calls)
	r.calls = append(r.calls, runCall{nodeID: nodeID, command: command, stdin: stdin})
	if r.afterRun != nil {
		r.afterRun(index)
	}
	response := r.responses[index]
	response.result.Stdout = []byte(response.stdout)
	return response.result, response.err
}

func (r *recordingRunner) commands() []string {
	commands := make([]string, 0, len(r.calls))
	for _, call := range r.calls {
		commands = append(commands, call.command)
	}
	return commands
}

func successfulResponses() []runResponse {
	return []runResponse{
		{stdout: "NAME=Debian\nID=debian\nVERSION_ID=\"12\"\n"},
		{stdout: "6.1.0-xui\n"},
		{stdout: "x86_64\n"},
		{stdout: "curl\t7.88.1-10+deb12u8\nopenssh-server\t1:9.2p1-2+deb12u3\n"},
		{stdout: " UNIT LOAD ACTIVE SUB DESCRIPTION\n ssh.service loaded active running OpenSSH server\n xray.service loaded inactive dead Xray\n ● failed.service loaded failed failed Failed service\n Legend:\n LOAD → Reflects whether the unit definition was properly loaded.\n ACTIVE → The high-level unit activation state.\n SUB → The low-level unit activation state.\n 3 loaded units listed.\n"},
	}
}
