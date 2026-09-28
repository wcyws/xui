package deploy

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/bundle"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

type MatchedBundleSourceRetentionInput struct {
	PolicyCommit MatchedBundlePolicyCommitInput
	StateDBPath  string
}

type MatchedBundleSourceRetentionResult struct {
	PolicyCommit   MatchedBundlePolicyCommitResult
	SourceRetained bool
	FailurePhase   string
}

// InstallMatchedBundleWithSourceRetention keeps the received wire only after
// the same Bundle's install, enforcement and policy commit have succeeded.
// The caller owns the application window, final running record and recovery.
func InstallMatchedBundleWithSourceRetention(ctx context.Context, input MatchedBundleSourceRetentionInput) (MatchedBundleSourceRetentionResult, error) {
	var result MatchedBundleSourceRetentionResult
	if input.StateDBPath == "" {
		result.FailurePhase = "input"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithSourceRetention phase=input: state DB path is required")
	}

	var err error
	result.PolicyCommit, err = InstallMatchedBundleWithPolicyCommit(ctx, input.PolicyCommit)
	if err != nil {
		result.FailurePhase = result.PolicyCommit.FailurePhase
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithSourceRetention phase=%s: %w", result.FailurePhase, err)
	}

	matched := result.PolicyCommit.Matched
	manifest := matched.Manifest
	core := matched.Install.Core
	observed := stateslots.RunningConfigState{
		RequestedRevisionID: manifest.RevisionID,
		RunningRevisionID:   manifest.RevisionID,
		CoreType:            manifest.CoreType,
		CoreVersion:         manifest.CoreVersion,
		BinaryPath:          core.Binary,
		ConfigPath:          core.ConfigPath,
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
	if err := RetainAppliedBundle(matched.ReceivedPath, input.StateDBPath, observed, core); err != nil {
		result.FailurePhase = "source"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithSourceRetention phase=source: %w", err)
	}
	result.SourceRetained = true
	return result, nil
}
