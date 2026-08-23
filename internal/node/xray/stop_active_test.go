package xray

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRuntimeStatusProviderStopActiveStopsServiceThenReturnsStatus(t *testing.T) {
	runner := &stopActiveCommandFake{
		responses: []stopActiveCommandResponse{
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

	got, err := provider.StopActive(context.Background())
	if err != nil {
		t.Fatalf("StopActive() error = %v, want nil", err)
	}

	want := RuntimeStatus{
		PID:        4242,
		RSSBytes:   120000 * 1024,
		StartedAt:  time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC),
		ExitStatus: 0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StopActive() = %#v, want %#v", got, want)
	}

	wantCalls := []stopActiveCommandCall{
		{name: "systemctl", args: []string{"stop", "xray.service"}},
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

func TestRuntimeStatusProviderStopActivePreservesStopFailureCauseAndContext(t *testing.T) {
	cause := errors.New("systemctl stop failed")
	runner := &stopActiveCommandFake{
		responses: []stopActiveCommandResponse{{err: cause}},
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner

	got, err := provider.StopActive(context.Background())
	if !errors.Is(err, cause) {
		t.Fatalf("StopActive() error = %v, want preserved cause %v", err, cause)
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("StopActive() result = %#v, want zero result", got)
	}
	for _, want := range []string{"module=xray", "function=StopActive", "unit=\"xray.service\"", "phase=stop"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if len(runner.calls) != 1 {
		t.Fatalf("system commands = %#v, want stop only", runner.calls)
	}
}

func TestRuntimeStatusProviderStopActivePreservesStatusFailureContext(t *testing.T) {
	cause := errors.New("systemctl status failed")
	runner := &stopActiveCommandFake{
		responses: []stopActiveCommandResponse{{}, {err: cause}},
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner

	got, err := provider.StopActive(context.Background())
	if !errors.Is(err, cause) {
		t.Fatalf("StopActive() error = %v, want preserved cause %v", err, cause)
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("StopActive() result = %#v, want zero result", got)
	}
	for _, want := range []string{"module=xray", "function=GetRuntimeStatus", "unit=\"xray.service\"", "phase=systemd"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if len(runner.calls) != 2 {
		t.Fatalf("system commands = %#v, want stop followed by status", runner.calls)
	}
}

func TestRuntimeStatusProviderStopActiveTreatsInactiveServiceAsSuccessfulStop(t *testing.T) {
	runner := &stopActiveCommandFake{
		responses: []stopActiveCommandResponse{
			{},
			{output: []byte("MainPID=0\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=0\n")},
		},
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner
	provider.readFile = func(path string) ([]byte, error) {
		t.Fatalf("readFile(%q) called for an inactive service", path)
		return nil, nil
	}

	got, err := provider.StopActive(context.Background())
	if err != nil {
		t.Fatalf("StopActive() error = %v, want nil", err)
	}
	want := RuntimeStatus{
		StartedAt: time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StopActive() = %#v, want %#v", got, want)
	}
	if len(runner.calls) != 2 || !reflect.DeepEqual(runner.calls[0], stopActiveCommandCall{
		name: "systemctl",
		args: []string{"stop", "xray.service"},
	}) {
		t.Fatalf("system commands = %#v, want stop then status", runner.calls)
	}
}

type stopActiveCommandResponse struct {
	output []byte
	err    error
}

type stopActiveCommandCall struct {
	name string
	args []string
}

type stopActiveCommandFake struct {
	responses []stopActiveCommandResponse
	calls     []stopActiveCommandCall
}

func (f *stopActiveCommandFake) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, stopActiveCommandCall{
		name: name,
		args: append([]string(nil), args...),
	})
	return f.responses[len(f.calls)-1].output, f.responses[len(f.calls)-1].err
}
