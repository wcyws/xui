package xray

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRuntimeStatusProviderGetRuntimeStatusReturnsActiveFacts(t *testing.T) {
	runner := &runtimeStatusCommandFake{
		output: []byte("MainPID=4242\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=0\n"),
	}
	files := map[string][]byte{
		"/proc/4242/status": []byte("Name:\txray\nVmRSS:\t120000 kB\n"),
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner
	provider.readFile = func(path string) ([]byte, error) {
		return files[path], nil
	}

	got, err := provider.GetRuntimeStatus(context.Background())
	if err != nil {
		t.Fatalf("GetRuntimeStatus() error = %v, want nil", err)
	}

	want := RuntimeStatus{
		PID:        4242,
		RSSBytes:   120000 * 1024,
		StartedAt:  time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC),
		ExitStatus: 0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetRuntimeStatus() = %#v, want %#v", got, want)
	}

	if runner.name != "systemctl" {
		t.Fatalf("command = %q, want systemctl", runner.name)
	}
	wantArgs := []string{
		"show",
		"xray.service",
		"--property=MainPID",
		"--property=ExecMainStartTimestamp",
		"--property=ExecMainStatus",
	}
	if !reflect.DeepEqual(runner.args, wantArgs) {
		t.Fatalf("command args = %#v, want %#v", runner.args, wantArgs)
	}
}

func TestRuntimeStatusProviderGetRuntimeStatusReturnsExitedFactsWithoutReadingProcess(t *testing.T) {
	runner := &runtimeStatusCommandFake{
		output: []byte("MainPID=0\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=23\n"),
	}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner
	provider.readFile = func(path string) ([]byte, error) {
		t.Fatalf("readFile(%q) called for an exited service", path)
		return nil, nil
	}

	got, err := provider.GetRuntimeStatus(context.Background())
	if err != nil {
		t.Fatalf("GetRuntimeStatus() error = %v, want nil", err)
	}

	want := RuntimeStatus{
		PID:        0,
		StartedAt:  time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC),
		ExitStatus: 23,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetRuntimeStatus() = %#v, want %#v", got, want)
	}
}

func TestRuntimeStatusProviderGetRuntimeStatusPreservesSystemdFailure(t *testing.T) {
	cause := errors.New("systemctl unavailable")
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{err: cause}

	got, err := provider.GetRuntimeStatus(context.Background())
	if !errors.Is(err, cause) {
		t.Fatalf("GetRuntimeStatus() error = %v, want preserved cause %v", err, cause)
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("GetRuntimeStatus() result = %#v, want zero result", got)
	}
	for _, want := range []string{"module=xray", "function=GetRuntimeStatus", "unit=\"xray.service\"", "phase=systemd"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestRuntimeStatusProviderGetRuntimeStatusReturnsSystemdParseError(t *testing.T) {
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{
		output: []byte("MainPID=not-a-pid\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=0\n"),
	}

	got, err := provider.GetRuntimeStatus(context.Background())
	if err == nil {
		t.Fatal("GetRuntimeStatus() error = nil, want parse error")
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("GetRuntimeStatus() result = %#v, want zero result", got)
	}
	if !strings.Contains(err.Error(), "phase=systemd-parse") {
		t.Errorf("error = %q, want systemd-parse context", err)
	}
}

func TestRuntimeStatusProviderGetRuntimeStatusPreservesProcessReadFailure(t *testing.T) {
	cause := errors.New("process disappeared")
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{
		output: []byte("MainPID=4242\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=0\n"),
	}
	provider.readFile = func(string) ([]byte, error) {
		return nil, cause
	}

	got, err := provider.GetRuntimeStatus(context.Background())
	if !errors.Is(err, cause) {
		t.Fatalf("GetRuntimeStatus() error = %v, want preserved cause %v", err, cause)
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("GetRuntimeStatus() result = %#v, want zero result", got)
	}
	if !strings.Contains(err.Error(), "phase=process") {
		t.Errorf("error = %q, want process context", err)
	}
}

type runtimeStatusCommandFake struct {
	name   string
	args   []string
	output []byte
	err    error
}

func (f *runtimeStatusCommandFake) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	f.name = name
	f.args = append([]string(nil), args...)
	return f.output, f.err
}
