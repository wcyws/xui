package deploy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/xray"
)

type stoppedWithPID struct{ stops, starts int }

func (r *stoppedWithPID) StopActive(context.Context) (xray.RuntimeStatus, error) {
	r.stops++
	return xray.RuntimeStatus{PID: 42}, nil
}

func (r *stoppedWithPID) StartConfiguredCore(context.Context, xray.ConfiguredCore) (xray.RuntimeStatus, error) {
	r.starts++
	return xray.RuntimeStatus{PID: 43}, nil
}

func TestInstallEffectiveConfigPrepareFailureDoesNotTouchRuntime(t *testing.T) {
	core := xray.ConfiguredCore{Binary: "unused", ConfigPath: filepath.Join(t.TempDir(), "active.json")}
	runtime := &stoppedWithPID{}
	result, err := InstallEffectiveConfig(context.Background(), runtime, EffectiveInstallInput{
		RevisionID: "rev", Core: core, CompleteConfig: []byte("invalid"),
	})
	if err == nil || !strings.Contains(err.Error(), "phase=prepare") || result.RevisionID != "rev" || result.Core != core ||
		result.ConfigReplaced || runtime.stops != 0 || runtime.starts != 0 {
		t.Fatalf("prepare failure = %#v, %v, runtime = %#v", result, err, runtime)
	}
	if _, statErr := os.Stat(core.ConfigPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("active file on prepare failure: %v", statErr)
	}
}
