package deploy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/xray"
)

type ConfirmedConfigRecoveryInput struct {
	StateDBPath        string
	Running            *stateslots.RunningConfigRepo
	Core               xray.ConfiguredCore
	NodeID             string
	PolicyReader       quota.FullTrafficPolicyReader
	Counter            quota.NodeCounterReader
	Now                time.Time
	Runtime            EffectiveInstallRuntime
	EnforcementRuntime quota.EnforcementRuntime
	Reports            *enforcement.EnforcementRepo
	APIAddress         string
}

type ConfirmedConfigRecoveryResult struct {
	RevisionID   string
	CoreType     string
	CoreVersion  string
	Core         xray.ConfiguredCore
	Plan         quota.EnforcementPlan
	Install      EffectiveInstallResult
	Enforcement  quota.ApplyReport
	FailurePhase string
	Restored     bool
}

// RestoreConfirmedConfig rebuilds the confirmed original configuration with
// the node's current restrictions. The caller owns the exclusive application
// window and records the enclosing Apply failure or recovery outcome.
func RestoreConfirmedConfig(ctx context.Context, input ConfirmedConfigRecoveryInput) (ConfirmedConfigRecoveryResult, error) {
	var result ConfirmedConfigRecoveryResult
	if input.StateDBPath == "" || input.Running == nil || input.Core.Binary == "" || input.Core.ConfigPath == "" ||
		input.PolicyReader == nil || input.Counter == nil ||
		input.Runtime == nil || input.EnforcementRuntime == nil || input.Reports == nil ||
		strings.TrimSpace(input.NodeID) == "" || strings.TrimSpace(input.APIAddress) == "" || input.Now.IsZero() {
		result.FailurePhase = "input"
		return result, fmt.Errorf("deploy.RestoreConfirmedConfig phase=input: recovery dependencies, node ID, API address, and evaluation time are required")
	}

	source, err := ReadCurrentBundle(input.StateDBPath, input.Running, input.Core)
	if err != nil {
		result.FailurePhase = "source"
		return result, fmt.Errorf("deploy.RestoreConfirmedConfig phase=source: %w", err)
	}
	result.RevisionID, result.CoreType, result.CoreVersion, result.Core = source.RevisionID, source.CoreType, source.CoreVersion, source.Core

	result.Plan, err = quota.EvaluateAllPolicies(ctx, input.NodeID, input.PolicyReader, input.Counter, input.Now)
	if err != nil {
		result.FailurePhase = "evaluate"
		return result, fmt.Errorf("deploy.RestoreConfirmedConfig phase=evaluate: %w", err)
	}

	result.Install, err = InstallEffectiveConfig(ctx, input.Runtime, EffectiveInstallInput{
		RevisionID: source.RevisionID, Core: source.Core, CompleteConfig: source.CompleteConfig, Plan: result.Plan,
	})
	if err != nil {
		result.FailurePhase = "install"
		return result, fmt.Errorf("deploy.RestoreConfirmedConfig phase=install: %w", err)
	}

	result.Enforcement, err = quota.ApplyEnforcementPlan(ctx, input.EnforcementRuntime, input.Reports, quota.ApplyEnforcementRequest{
		Plan: result.Plan, RevisionID: source.RevisionID, CoreType: source.CoreType,
		Core: source.Core, CompleteConfig: source.CompleteConfig, EffectiveConfig: result.Install.EffectiveConfig,
		APIAddress: input.APIAddress, RebuiltStatus: &result.Install.RebuiltStatus,
	})
	if err != nil {
		result.FailurePhase = "enforcement"
		return result, fmt.Errorf("deploy.RestoreConfirmedConfig phase=enforcement: %w", err)
	}
	result.Restored = true
	return result, nil
}
