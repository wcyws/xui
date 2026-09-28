package deploy

import (
	"context"
	"errors"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/quota"
)

type MatchedBundleFailureOutcomeInput struct {
	RunningRecord MatchedBundleRunningRecordInput
	CurrentPolicy quota.FullTrafficPolicyReader
}

type MatchedBundleFailureOutcomeResult struct {
	RunningRecord     MatchedBundleRunningRecordResult
	Recovery          *ConfirmedConfigRecoveryResult
	RuntimeState      bundle.RuntimeState
	RunningRevisionID string
}

// InstallMatchedBundleWithFailureOutcome returns the actual internal outcome
// after the same application attempt and, when needed, one recovery attempt.
// The caller owns the exclusive application window and final Apply record.
func InstallMatchedBundleWithFailureOutcome(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error) {
	result := MatchedBundleFailureOutcomeResult{RuntimeState: bundle.RuntimeStateUnknown}
	var err error
	result.RunningRecord, err = InstallMatchedBundleWithRunningRecord(ctx, input.RunningRecord)
	if err == nil {
		result.RuntimeState = bundle.RuntimeStateApplied
		result.RunningRevisionID = result.RunningRecord.Recorded.RunningRevisionID
		return result, nil
	}

	matched := result.RunningRecord.SourceRetention.PolicyCommit.Matched
	check := matched.Install.Check.TestResult
	if !check.Started || check.ExitCode != 0 {
		return result, err
	}

	source := input.RunningRecord.SourceRetention
	policy := source.PolicyCommit
	enforcement := policy.Enforcement
	install := enforcement.Install
	recovery, recoveryErr := RestoreConfirmedConfig(ctx, ConfirmedConfigRecoveryInput{
		StateDBPath:        source.StateDBPath,
		Running:            input.RunningRecord.Running,
		Core:               install.Core,
		NodeID:             matched.Manifest.NodeID,
		PolicyReader:       input.CurrentPolicy,
		Counter:            install.Counter,
		Now:                install.Now,
		Runtime:            install.Runtime,
		EnforcementRuntime: enforcement.EnforcementRuntime,
		Reports:            enforcement.Reports,
		APIAddress:         enforcement.APIAddress,
	})
	result.Recovery = &recovery
	if recoveryErr != nil {
		return result, errors.Join(err, recoveryErr)
	}
	result.RuntimeState = bundle.RuntimeStateRestored
	result.RunningRevisionID = recovery.RevisionID
	return result, err
}
