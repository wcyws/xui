package deploy

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/bundle"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

type MatchedBundleRunningRecordInput struct {
	SourceRetention MatchedBundleSourceRetentionInput
	Running         *stateslots.RunningConfigRepo
}

type MatchedBundleRunningRecordResult struct {
	SourceRetention MatchedBundleSourceRetentionResult
	Recorded        *stateslots.RunningConfigState
	FailurePhase    string
}

// InstallMatchedBundleWithRunningRecord persists the running revision only
// after the same Bundle's install, enforcement, policy and source succeed.
// The caller owns the application window and any failure recovery.
func InstallMatchedBundleWithRunningRecord(ctx context.Context, input MatchedBundleRunningRecordInput) (MatchedBundleRunningRecordResult, error) {
	var result MatchedBundleRunningRecordResult
	if input.Running == nil {
		result.FailurePhase = "input"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithRunningRecord phase=input: running configuration repository is required")
	}

	var err error
	result.SourceRetention, err = InstallMatchedBundleWithSourceRetention(ctx, input.SourceRetention)
	if err != nil {
		result.FailurePhase = result.SourceRetention.FailurePhase
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithRunningRecord phase=%s: %w", result.FailurePhase, err)
	}

	matched := result.SourceRetention.PolicyCommit.Matched
	state := stateslots.RunningConfigState{
		RequestedRevisionID: matched.Manifest.RevisionID,
		RunningRevisionID:   matched.Manifest.RevisionID,
		CoreType:            matched.Manifest.CoreType,
		CoreVersion:         matched.Manifest.CoreVersion,
		BinaryPath:          matched.Install.Core.Binary,
		ConfigPath:          matched.Install.Core.ConfigPath,
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
	if err := input.Running.Upsert(state); err != nil {
		result.FailurePhase = "record"
		return result, fmt.Errorf("deploy.InstallMatchedBundleWithRunningRecord phase=record: %w", err)
	}
	result.Recorded = &state
	return result, nil
}
