package deploy

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/quota"
)

type MatchedBundlePolicyCommitInput struct {
	Enforcement MatchedBundleEnforcementInput
	PolicyStore TrafficPolicyStore
}

type MatchedBundlePolicyCommitResult struct {
	Matched      MatchedBundleInstallResult
	Enforcement  quota.ApplyReport
	Policy       PolicyApplyResult
	FailurePhase string
}

// InstallMatchedBundleWithPolicyCommit saves this Bundle's complete policy only
// after its install and enforcement succeed. The caller owns failure recovery.
func InstallMatchedBundleWithPolicyCommit(ctx context.Context, input MatchedBundlePolicyCommitInput) (MatchedBundlePolicyCommitResult, error) {
	var result MatchedBundlePolicyCommitResult
	if input.PolicyStore == nil {
		result.FailurePhase = "input"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithPolicyCommit phase=input: policy store is required")
	}

	stages, err := InstallMatchedBundleWithEnforcement(ctx, input.Enforcement)
	result.Matched = stages.Matched
	result.Enforcement = stages.Enforcement
	result.FailurePhase = stages.FailurePhase
	if err != nil {
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithPolicyCommit phase=%s: %w", result.FailurePhase, err)
	}

	result.Policy, err = ApplyPolicyDocument(ctx, result.Matched.EffectivePolicyJSON, input.PolicyStore)
	if err != nil {
		result.FailurePhase = "policy"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithPolicyCommit phase=policy: %w", err)
	}
	return result, nil
}
