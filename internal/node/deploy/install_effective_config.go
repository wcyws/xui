package deploy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wcyws/xui/internal/node/deploy/xrayconfig"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/xray"
)

// EffectiveInstallRuntime is the existing Core stop/start provider. The caller
// holds the exclusive application window and the old configuration for recovery.
type EffectiveInstallRuntime interface {
	StopActive(context.Context) (xray.RuntimeStatus, error)
	StartConfiguredCore(context.Context, xray.ConfiguredCore) (xray.RuntimeStatus, error)
}

var _ EffectiveInstallRuntime = (*xray.RuntimeStatusProvider)(nil)

type EffectiveInstallInput struct {
	RevisionID     string
	Core           xray.ConfiguredCore
	CompleteConfig []byte
	Plan           quota.EnforcementPlan
}

type EffectiveInstallResult struct {
	RevisionID      string
	Core            xray.ConfiguredCore
	EffectiveConfig []byte
	Check           ConfigCheckResult
	StopStatus      xray.RuntimeStatus
	ConfigReplaced  bool
	RebuiltStatus   xray.RuntimeStatus
}

// InstallEffectiveConfig checks the current filtered candidate before stopping
// Core, then installs one active file and starts that exact configured Core.
// A successful result supplies the candidate and verified process snapshot to
// the caller's subsequent restriction application; it does not mark Apply ready.
func InstallEffectiveConfig(ctx context.Context, runtime EffectiveInstallRuntime, input EffectiveInstallInput) (EffectiveInstallResult, error) {
	result := EffectiveInstallResult{RevisionID: input.RevisionID, Core: input.Core}
	var err error
	result.EffectiveConfig, err = xrayconfig.PrepareEffectiveConfig(input.CompleteConfig, input.Plan)
	if err != nil {
		return result, effectiveInstallError("prepare", err)
	}

	mode := os.FileMode(0o600)
	if active, statErr := os.Stat(input.Core.ConfigPath); statErr == nil {
		mode = active.Mode().Perm()
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return result, effectiveInstallError("write", statErr)
	}
	candidate, err := os.CreateTemp(filepath.Dir(input.Core.ConfigPath), ".xui-effective-*.json")
	if err != nil {
		return result, effectiveInstallError("write", err)
	}
	defer os.Remove(candidate.Name())
	if _, err := candidate.Write(result.EffectiveConfig); err != nil {
		_ = candidate.Close()
		return result, effectiveInstallError("write", err)
	}
	if err := candidate.Chmod(mode); err != nil {
		_ = candidate.Close()
		return result, effectiveInstallError("write", err)
	}
	if err := candidate.Close(); err != nil {
		return result, effectiveInstallError("write", err)
	}

	result.Check, err = CheckCandidateConfig(input.RevisionID, input.Core.Binary, candidate.Name())
	if err != nil {
		return result, effectiveInstallError("check", err)
	}
	result.StopStatus, err = runtime.StopActive(ctx)
	if err != nil {
		return result, effectiveInstallError("stop", err)
	}
	if result.StopStatus.PID != 0 {
		return result, effectiveInstallError("stop", fmt.Errorf("Core still reports PID %d", result.StopStatus.PID))
	}
	if err := os.Rename(candidate.Name(), input.Core.ConfigPath); err != nil {
		return result, effectiveInstallError("install", err)
	}
	result.ConfigReplaced = true
	result.RebuiltStatus, err = runtime.StartConfiguredCore(ctx, input.Core)
	if err != nil {
		return result, effectiveInstallError("start", err)
	}
	if result.RebuiltStatus.PID <= 0 {
		return result, effectiveInstallError("start", fmt.Errorf("Core reported non-positive PID %d", result.RebuiltStatus.PID))
	}
	return result, nil
}

func effectiveInstallError(phase string, cause error) error {
	return fmt.Errorf("node deploy: InstallEffectiveConfig phase=%s: %w", phase, cause)
}
