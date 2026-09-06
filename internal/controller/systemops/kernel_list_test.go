package systemops

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

func TestKernelListReaderListsDeterministicUniquePackagesForDebian12(t *testing.T) {
	runner := &kernelListRecordingRunner{responses: []kernelListRunResponse{
		{stdout: "ID=debian\nVERSION_ID=\"12\"\n"},
		{stdout: "Package: linux-image-6.1.0-31-amd64\nVersion: 6.1.0-31\nArchitecture: amd64\n\nPackage: linux-image-6.1.0-30-amd64\nVersion: 6.1.0-30\nArchitecture: amd64\n\nPackage: linux-image-6.1.0-30-amd64\nVersion: 6.1.0-30\nArchitecture: amd64\n"},
	}}

	got, err := NewKernelListReader(runner).ListAvailableKernels(context.Background(), "node-1")
	if err != nil {
		t.Fatalf("ListAvailableKernels() error = %v", err)
	}

	want := []KernelPackage{
		{Name: "linux-image-6.1.0-30-amd64", Version: "6.1.0-30", Architecture: "amd64"},
		{Name: "linux-image-6.1.0-31-amd64", Version: "6.1.0-31", Architecture: "amd64"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("KernelPackage list = %#v, want %#v", got, want)
	}

	wantCalls := []kernelListRunCall{
		{nodeID: "node-1", command: osReleaseCommand},
		{nodeID: "node-1", command: aptAvailablePackagesCommand},
	}
	if !reflect.DeepEqual(runner.calls, wantCalls) {
		t.Fatalf("Run calls = %#v, want %#v", runner.calls, wantCalls)
	}
}

func TestKernelListReaderAcceptsDebian13AndFiltersUnavailablePackages(t *testing.T) {
	runner := &kernelListRecordingRunner{responses: []kernelListRunResponse{
		{stdout: "ID=debian\nVERSION_ID='13'\n"},
		{stdout: "Package: linux-image-6.12.1-1-arm64\nVersion: 6.12.1-1\nArchitecture: arm64\nDescription: Debian kernel\n continuation\n\nPackage: linux-headers-6.12.1-1-arm64\nVersion: 6.12.1-1\nArchitecture: arm64\n\nPackage: linux-image-6.12.1-1-amd64\nVersion:\nArchitecture: amd64\n"},
	}}

	got, err := NewKernelListReader(runner).ListAvailableKernels(context.Background(), "node-13")
	if err != nil {
		t.Fatalf("ListAvailableKernels() error = %v", err)
	}

	want := []KernelPackage{{
		Name:         "linux-image-6.12.1-1-arm64",
		Version:      "6.12.1-1",
		Architecture: "arm64",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("KernelPackage list = %#v, want %#v", got, want)
	}
}

func TestKernelListReaderReturnsNonNilEmptyForValidEmptyQuery(t *testing.T) {
	runner := &kernelListRecordingRunner{responses: []kernelListRunResponse{
		{stdout: "ID=debian\nVERSION_ID=12\n"},
		{stdout: ""},
	}}

	got, err := NewKernelListReader(runner).ListAvailableKernels(context.Background(), "node-empty")
	if err != nil {
		t.Fatalf("ListAvailableKernels() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListAvailableKernels() returned nil result for a valid empty query")
	}
	if len(got) != 0 {
		t.Fatalf("KernelPackage list = %#v, want empty", got)
	}
}

func TestKernelListReaderReturnsZeroResultAndTypedErrorForFailures(t *testing.T) {
	providerErr := stderrors.New("provider failure")
	successfulOS := kernelListRunResponse{stdout: "ID=debian\nVERSION_ID=12\n"}
	cases := []struct {
		name        string
		responses   []kernelListRunResponse
		wantCode    derrors.Code
		wantPhase   string
		wantCause   error
		wantWrapped bool
		wantCalls   int
	}{
		{
			name:        "empty node ID",
			wantCode:    derrors.CodeInvalid,
			wantPhase:   phaseNodeID,
			wantCalls:   0,
			wantWrapped: true,
		},
		{
			name: "provider failure",
			responses: []kernelListRunResponse{{
				err: providerErr,
			}},
			wantCode:    CodeKernelListFailed,
			wantPhase:   phaseOSRelease,
			wantCause:   providerErr,
			wantWrapped: true,
			wantCalls:   1,
		},
		{
			name: "non-zero OS command",
			responses: []kernelListRunResponse{{
				result: sshtransport.CommandResult{ExitCode: 7},
			}},
			wantCode:    CodeKernelListFailed,
			wantPhase:   phaseOSRelease,
			wantWrapped: true,
			wantCalls:   1,
		},
		{
			name:        "unsupported OS",
			responses:   []kernelListRunResponse{{stdout: "ID=ubuntu\nVERSION_ID=22.04\n"}},
			wantCode:    CodeKernelListFailed,
			wantPhase:   phaseOSRelease,
			wantCalls:   1,
			wantWrapped: true,
		},
		{
			name:        "malformed OS",
			responses:   []kernelListRunResponse{{stdout: "ID=debian\n"}},
			wantCode:    CodeKernelListFailed,
			wantPhase:   phaseOSRelease,
			wantCalls:   1,
			wantWrapped: true,
		},
		{
			name: "apt provider failure",
			responses: []kernelListRunResponse{
				successfulOS,
				{err: providerErr},
			},
			wantCode:    CodeKernelListFailed,
			wantPhase:   phaseAptPackages,
			wantCause:   providerErr,
			wantWrapped: true,
			wantCalls:   2,
		},
		{
			name: "apt non-zero exit",
			responses: []kernelListRunResponse{
				successfulOS,
				{result: sshtransport.CommandResult{ExitCode: 9}},
			},
			wantCode:    CodeKernelListFailed,
			wantPhase:   phaseAptPackages,
			wantWrapped: true,
			wantCalls:   2,
		},
		{
			name: "apt parse failure",
			responses: []kernelListRunResponse{
				successfulOS,
				{stdout: "Package: linux-image-6.1.0-30-amd64\nVersion: 6.1.0-30\nArchitecture: amd64\nPackage: linux-image-6.1.0-30-arm64\nVersion: 6.1.0-30\nArchitecture: arm64\n"},
			},
			wantCode:    CodeKernelListFailed,
			wantPhase:   phaseAptPackages,
			wantWrapped: true,
			wantCalls:   2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nodeID := "node-" + tc.name
			if tc.name == "empty node ID" {
				nodeID = ""
			}
			runner := &kernelListRecordingRunner{responses: tc.responses}
			got, err := NewKernelListReader(runner).ListAvailableKernels(context.Background(), nodeID)
			if got != nil {
				t.Fatalf("KernelPackage list = %#v, want nil zero result", got)
			}
			assertKernelListError(t, err, tc.wantCode, tc.wantPhase, tc.wantCause, tc.wantWrapped)
			if len(runner.calls) != tc.wantCalls {
				t.Fatalf("Run calls = %d, want %d", len(runner.calls), tc.wantCalls)
			}
		})
	}
}

func TestKernelListReaderCancellationReturnsZeroResultAndStops(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancelCause := stderrors.New("kernel list canceled")
	defer cancel(nil)
	runner := &kernelListRecordingRunner{
		responses: []kernelListRunResponse{
			{stdout: "ID=debian\nVERSION_ID=12\n"},
			{stdout: "Package: linux-image-6.1.0-30-amd64\nVersion: 6.1.0-30\nArchitecture: amd64\n"},
		},
		afterRun: func(index int) {
			if index == 0 {
				cancel(cancelCause)
			}
		},
	}

	got, err := NewKernelListReader(runner).ListAvailableKernels(ctx, "node-canceled")
	if got != nil {
		t.Fatalf("KernelPackage list = %#v, want nil zero result", got)
	}
	assertKernelListError(t, err, CodeKernelListFailed, phaseOSRelease, cancelCause, true)
	if len(runner.calls) != 1 {
		t.Fatalf("Run calls after cancellation = %d, want 1", len(runner.calls))
	}
}

func assertKernelListError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, wantCause error, wantWrapped bool) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	var domainErr *derrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("code = %s, want %s", domainErr.Code, wantCode)
	}
	if got := kernelListErrorContext(domainErr, "event"); got != EventKernelList {
		t.Fatalf("event = %q, want %q", got, EventKernelList)
	}
	if got := kernelListErrorContext(domainErr, "phase"); got != wantPhase {
		t.Fatalf("phase = %q, want %q", got, wantPhase)
	}
	if wantWrapped && domainErr.Unwrap() == nil {
		t.Fatal("error has no preserved cause")
	}
	if !wantWrapped && domainErr.Unwrap() != nil {
		t.Fatalf("error cause = %v, want nil", domainErr.Unwrap())
	}
	if wantCause != nil && !stderrors.Is(err, wantCause) {
		t.Fatalf("error = %v, does not preserve cause %v", err, wantCause)
	}
}

func kernelListErrorContext(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}

type kernelListRunResponse struct {
	stdout string
	result sshtransport.CommandResult
	err    error
}

type kernelListRunCall struct {
	nodeID  string
	command string
}

type kernelListRecordingRunner struct {
	responses []kernelListRunResponse
	calls     []kernelListRunCall
	afterRun  func(int)
}

func (r *kernelListRecordingRunner) Run(_ context.Context, nodeID, command string, stdin []byte) (sshtransport.CommandResult, error) {
	if stdin != nil {
		panic("kernel list runner received non-nil stdin")
	}
	index := len(r.calls)
	r.calls = append(r.calls, kernelListRunCall{nodeID: nodeID, command: command})
	if r.afterRun != nil {
		r.afterRun(index)
	}
	response := r.responses[index]
	response.result.Stdout = []byte(response.stdout)
	return response.result, response.err
}
