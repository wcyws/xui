package slots

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/xray"
)

// InitialCoreRuntime is the existing configuration binding/start provider.
type InitialCoreRuntime interface {
	StartConfiguredCore(context.Context, xray.ConfiguredCore) (xray.RuntimeStatus, error)
}
type InitialCoreInput struct {
	CoreType string
	Core     xray.ConfiguredCore
	Config   []byte
}
type InitialCoreResult struct {
	Check           xray.TestResult
	ConfigPublished bool
	Started         xray.RuntimeStatus
	FailurePhase    string
}

// InstallInitialCore tests, publishes and starts the one management config.
// Caller owns the installation window and has rejected existing installations.
// This path never writes a business revision, policy or confirmed Bundle.
func InstallInitialCore(ctx context.Context, runtime InitialCoreRuntime, input InitialCoreInput) (out InitialCoreResult, err error) {
	out.FailurePhase = "core-input"
	if (input.CoreType != "xray" && input.CoreType != singbox.Type) || runtime == nil || len(input.Config) == 0 || !filepath.IsAbs(input.Core.ConfigPath) {
		return out, errors.New("invalid initial Core input")
	}
	dir := filepath.Dir(input.Core.ConfigPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return out, err
	}
	out.FailurePhase = "core-check"
	candidate, err := os.CreateTemp(dir, ".initial-core-*.json")
	if err != nil {
		return out, err
	}
	defer os.Remove(candidate.Name())
	if _, err := candidate.Write(input.Config); err != nil {
		candidate.Close()
		return out, err
	}
	if err := candidate.Close(); err != nil {
		return out, err
	}
	if input.CoreType == singbox.Type {
		err = singbox.CheckConfig(ctx, input.Core.Binary, candidate.Name())
		var exit *exec.ExitError
		switch {
		case err == nil:
			out.Check.Started = true
		case errors.As(err, &exit):
			out.Check.Started, out.Check.ExitCode = true, exit.ExitCode()
		}
	} else {
		out.Check, err = xray.TestConfig(input.Core.Binary, candidate.Name())
	}
	if err != nil {
		return out, err
	}
	out.FailurePhase = "core-config"
	existing, err := os.ReadFile(input.Core.ConfigPath)
	if err == nil {
		if !bytes.Equal(existing, input.Config) {
			return out, errors.New("existing Core configuration differs")
		}
	} else if os.IsNotExist(err) {
		if err := os.Link(candidate.Name(), input.Core.ConfigPath); err != nil {
			return out, err
		}
		out.ConfigPublished = true
	} else {
		return out, err
	}
	out.FailurePhase = "core-start"
	out.Started, err = runtime.StartConfiguredCore(ctx, input.Core)
	if err != nil {
		return out, err
	}
	out.FailurePhase = ""
	return out, nil
}
