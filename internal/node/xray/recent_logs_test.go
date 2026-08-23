package xray

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestRuntimeStatusProviderReadRecentLogsUsesExactJournalctlCommand(t *testing.T) {
	runner := &runtimeStatusCommandFake{output: []byte("Aug 23 12:34:56 node xray[4242]: ready\n")}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner

	got, err := provider.ReadRecentLogs(context.Background(), 25)
	if err != nil {
		t.Fatalf("ReadRecentLogs() error = %v, want nil", err)
	}
	if got != (LogChunk{Content: "Aug 23 12:34:56 node xray[4242]: ready\n"}) {
		t.Fatalf("ReadRecentLogs() = %#v, want preserved LogChunk output", got)
	}

	if runner.name != "journalctl" {
		t.Fatalf("command = %q, want journalctl", runner.name)
	}
	wantArgs := []string{"-u", "xray.service", "-n", "25", "--no-pager"}
	if !reflect.DeepEqual(runner.args, wantArgs) {
		t.Fatalf("command args = %#v, want %#v", runner.args, wantArgs)
	}
}

func TestRuntimeStatusProviderReadRecentLogsRejectsNonPositiveLines(t *testing.T) {
	for _, test := range []struct {
		name  string
		lines int
	}{
		{name: "zero", lines: 0},
		{name: "negative", lines: -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			runner := &runtimeStatusCommandFake{}
			provider := NewRuntimeStatusProvider()
			provider.runner = runner

			got, err := provider.ReadRecentLogs(context.Background(), test.lines)
			if err == nil {
				t.Fatal("ReadRecentLogs() error = nil, want validation error")
			}
			if got != (LogChunk{}) {
				t.Fatalf("ReadRecentLogs() result = %#v, want zero result", got)
			}
			if runner.name != "" {
				t.Fatalf("command = %q, want no command for invalid lines", runner.name)
			}
			for _, want := range []string{"module=xray", "function=ReadRecentLogs", "unit=\"xray.service\"", "phase=validate"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}

func TestRuntimeStatusProviderReadRecentLogsPreservesCommandFailureCauseAndContext(t *testing.T) {
	cause := errors.New("journal unavailable")
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{err: cause}

	got, err := provider.ReadRecentLogs(context.Background(), 10)
	if !errors.Is(err, cause) {
		t.Fatalf("ReadRecentLogs() error = %v, want preserved cause %v", err, cause)
	}
	if got != (LogChunk{}) {
		t.Fatalf("ReadRecentLogs() result = %#v, want zero result", got)
	}
	for _, want := range []string{"module=xray", "function=ReadRecentLogs", "unit=\"xray.service\"", "phase=journalctl"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}
