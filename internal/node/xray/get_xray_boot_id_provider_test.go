package xray

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestRuntimeStatusProviderGetXrayBootIDReadsProcessIdentity(t *testing.T) {
	runner := &runtimeStatusCommandFake{output: []byte("MainPID=4242\n")}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner
	var readPath string
	provider.readFile = func(path string) ([]byte, error) {
		readPath = path
		return []byte("4242 (xray) S 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 987654321 20 21\n"), nil
	}

	got, err := provider.GetXrayBootID(context.Background())
	if err != nil {
		t.Fatalf("GetXrayBootID() error = %v, want nil", err)
	}
	if got != "4242:987654321" {
		t.Fatalf("GetXrayBootID() = %q, want %q", got, "4242:987654321")
	}
	if runner.name != "systemctl" {
		t.Fatalf("command = %q, want systemctl", runner.name)
	}
	if want := []string{"show", "xray.service", "--property=MainPID"}; !reflect.DeepEqual(runner.args, want) {
		t.Fatalf("command args = %#v, want %#v", runner.args, want)
	}
	if readPath != "/proc/4242/stat" {
		t.Fatalf("read path = %q, want /proc/4242/stat", readPath)
	}
}

func TestRuntimeStatusProviderGetXrayBootIDPreservesCommandFailure(t *testing.T) {
	cause := errors.New("systemctl unavailable")
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{err: cause}

	got, err := provider.GetXrayBootID(context.Background())
	if got != "" {
		t.Fatalf("GetXrayBootID() = %q, want empty result", got)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("GetXrayBootID() error = %v, want preserved cause %v", err, cause)
	}
	for _, want := range []string{"module=xray", "function=GetXrayBootID", "unit=xray.service", "phase=systemd"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestRuntimeStatusProviderGetXrayBootIDRejectsNonPositiveMainPID(t *testing.T) {
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{output: []byte("MainPID=0\n")}
	provider.readFile = func(path string) ([]byte, error) {
		t.Fatalf("readFile(%q) called for a non-positive MainPID", path)
		return nil, nil
	}

	got, err := provider.GetXrayBootID(context.Background())
	if got != "" {
		t.Fatalf("GetXrayBootID() = %q, want empty result", got)
	}
	if err == nil {
		t.Fatal("GetXrayBootID() error = nil, want systemd parse error")
	}
	if !strings.Contains(err.Error(), "phase=systemd-parse") {
		t.Errorf("error = %q, want systemd-parse context", err)
	}
}

func TestRuntimeStatusProviderGetXrayBootIDReturnsMainPIDParseContext(t *testing.T) {
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{output: []byte("MainPID=not-a-pid\n")}
	provider.readFile = func(path string) ([]byte, error) {
		t.Fatalf("readFile(%q) called for a non-numeric MainPID", path)
		return nil, nil
	}

	got, err := provider.GetXrayBootID(context.Background())
	if got != "" {
		t.Fatalf("GetXrayBootID() = %q, want empty result", got)
	}
	if err == nil {
		t.Fatal("GetXrayBootID() error = nil, want systemd parse error")
	}
	for _, want := range []string{"module=xray", "function=GetXrayBootID", "unit=xray.service", "phase=systemd-parse"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestRuntimeStatusProviderGetXrayBootIDPreservesProcessReadFailure(t *testing.T) {
	cause := errors.New("process disappeared")
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{output: []byte("MainPID=4242\n")}
	provider.readFile = func(string) ([]byte, error) {
		return nil, cause
	}

	got, err := provider.GetXrayBootID(context.Background())
	if got != "" {
		t.Fatalf("GetXrayBootID() = %q, want empty result", got)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("GetXrayBootID() error = %v, want preserved cause %v", err, cause)
	}
	for _, want := range []string{"module=xray", "function=GetXrayBootID", "unit=xray.service", "phase=process"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestRuntimeStatusProviderGetXrayBootIDReturnsProcessParseContext(t *testing.T) {
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{output: []byte("MainPID=4242\n")}
	provider.readFile = func(string) ([]byte, error) {
		return []byte("4242 (xray) S 1 2 3\n"), nil
	}

	got, err := provider.GetXrayBootID(context.Background())
	if got != "" {
		t.Fatalf("GetXrayBootID() = %q, want empty result", got)
	}
	if err == nil {
		t.Fatal("GetXrayBootID() error = nil, want process parse error")
	}
	for _, want := range []string{"module=xray", "function=GetXrayBootID", "unit=xray.service", "phase=process-parse"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestRuntimeStatusProviderGetXrayBootIDPreservesProcessStarttimeParseCause(t *testing.T) {
	provider := NewRuntimeStatusProvider()
	provider.runner = &runtimeStatusCommandFake{output: []byte("MainPID=4242\n")}
	provider.readFile = func(string) ([]byte, error) {
		return []byte("4242 (xray) S 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 not-a-number 20 21\n"), nil
	}

	got, err := provider.GetXrayBootID(context.Background())
	if got != "" {
		t.Fatalf("GetXrayBootID() = %q, want empty result", got)
	}
	var numericErr *strconv.NumError
	if !errors.As(err, &numericErr) {
		t.Fatalf("GetXrayBootID() error = %v, want wrapped *strconv.NumError", err)
	}
	if !strings.Contains(err.Error(), "phase=process-parse") {
		t.Errorf("error = %q, want process-parse context", err)
	}
}
