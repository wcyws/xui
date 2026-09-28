package deploy

import (
	"context"
	"fmt"
	"strings"

	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/enforcement"
)

type MatchedBundleEnforcementInput struct {
	Install            MatchedBundleInstallInput
	EnforcementRuntime quota.EnforcementRuntime
	Reports            *enforcement.EnforcementRepo
	APIAddress         string
}

type MatchedBundleEnforcementResult struct {
	Matched      MatchedBundleInstallResult
	Enforcement  quota.ApplyReport
	FailurePhase string
}

// InstallMatchedBundleWithEnforcement passes this Bundle's successful install
// to F05. The caller owns the application window and any failure recovery.
func InstallMatchedBundleWithEnforcement(ctx context.Context, input MatchedBundleEnforcementInput) (MatchedBundleEnforcementResult, error) {
	var result MatchedBundleEnforcementResult
	if input.EnforcementRuntime == nil || input.Reports == nil || strings.TrimSpace(input.APIAddress) == "" {
		result.FailurePhase = "input"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithEnforcement phase=input: enforcement runtime, reports, and API address are required")
	}

	var err error
	result.Matched, err = InstallMatchedBundleConfig(ctx, input.Install)
	if err != nil {
		result.FailurePhase = "install"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithEnforcement phase=install: %w", err)
	}

	result.Enforcement, err = quota.ApplyEnforcementPlan(ctx, input.EnforcementRuntime, input.Reports, quota.ApplyEnforcementRequest{
		Plan:            result.Matched.Plan,
		RevisionID:      result.Matched.Manifest.RevisionID,
		CoreType:        result.Matched.Manifest.CoreType,
		Core:            result.Matched.Install.Core,
		CompleteConfig:  result.Matched.CompleteConfig,
		EffectiveConfig: result.Matched.Install.EffectiveConfig,
		APIAddress:      input.APIAddress,
		RebuiltStatus:   &result.Matched.Install.RebuiltStatus,
	})
	if err != nil {
		result.FailurePhase = "enforcement"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithEnforcement phase=enforcement: %w", err)
	}
	return result, nil
}
