package xray

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRuntimeStatusProviderRestartActiveRestartsServiceThenReturnsStatus(t *testing.T) {
	runner := &restartActiveCommandFake{
		responses: []restartActiveCommandResponse{
			{},
			{output: []byte("MainPID=4242\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=0\n")},
		},
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner
	provider.readFile = func(path string) ([]byte, error) {
		if path != "/proc/4242/status" {
			t.Fatalf("readFile(%q), want /proc/4242/status", path)
		}
		return []byte("VmRSS:\t120000 kB\n"), nil
	}

	got, err := provider.RestartActive(context.Background())
	if err != nil {
		t.Fatalf("RestartActive() error = %v, want nil", err)
	}

	want := RuntimeStatus{
		PID:        4242,
		RSSBytes:   120000 * 1024,
		StartedAt:  time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC),
		ExitStatus: 0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RestartActive() = %#v, want %#v", got, want)
	}

	wantCalls := []restartActiveCommandCall{
		{name: "systemctl", args: []string{"restart", "xray.service"}},
		{name: "systemctl", args: []string{
			"show",
			"xray.service",
			"--property=MainPID",
			"--property=ExecMainStartTimestamp",
			"--property=ExecMainStatus",
		}},
	}
	if !reflect.DeepEqual(runner.calls, wantCalls) {
		t.Fatalf("system commands = %#v, want %#v", runner.calls, wantCalls)
	}
}

func TestRuntimeStatusProviderRestartActivePreservesRestartFailureCauseAndContext(t *testing.T) {
	cause := errors.New("systemctl restart failed")
	runner := &restartActiveCommandFake{
		responses: []restartActiveCommandResponse{{err: cause}},
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner

	got, err := provider.RestartActive(context.Background())
	if !errors.Is(err, cause) {
		t.Fatalf("RestartActive() error = %v, want preserved cause %v", err, cause)
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("RestartActive() result = %#v, want zero result", got)
	}
	for _, want := range []string{"module=xray", "function=RestartActive", "unit=\"xray.service\"", "phase=restart"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if len(runner.calls) != 1 {
		t.Fatalf("system commands = %#v, want restart only", runner.calls)
	}
}

func TestRuntimeStatusProviderRestartActivePreservesStatusFailureContext(t *testing.T) {
	cause := errors.New("systemctl status failed")
	runner := &restartActiveCommandFake{
		responses: []restartActiveCommandResponse{{}, {err: cause}},
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner

	got, err := provider.RestartActive(context.Background())
	if !errors.Is(err, cause) {
		t.Fatalf("RestartActive() error = %v, want preserved cause %v", err, cause)
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("RestartActive() result = %#v, want zero result", got)
	}
	for _, want := range []string{"module=xray", "function=GetRuntimeStatus", "unit=\"xray.service\"", "phase=systemd"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if len(runner.calls) != 2 {
		t.Fatalf("system commands = %#v, want restart followed by status", runner.calls)
	}
}

type restartActiveCommandResponse struct {
	output []byte
	err    error
}

type restartActiveCommandCall struct {
	name string
	args []string
}

type restartActiveCommandFake struct {
	responses []restartActiveCommandResponse
	calls     []restartActiveCommandCall
}

func (f *restartActiveCommandFake) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, restartActiveCommandCall{
		name: name,
		args: append([]string(nil), args...),
	})
	response := f.responses[len(f.calls)-1]
	return response.output, response.err
}
