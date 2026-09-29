package deploy

import (
	"context"
	"errors"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/quota"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/xray"
)

type MatchedBundleFailureOutcomeInput struct {
	RunningRecord MatchedBundleRunningRecordInput
	CurrentPolicy quota.FullTrafficPolicyReader
}

type MatchedBundleFailureOutcomeResult struct {
	RunningRecord     MatchedBundleRunningRecordResult
	Recovery          *ConfirmedConfigRecoveryResult
	FailureRecorded   *stateslots.RunningConfigState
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
		status, observeErr := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)
		if observeErr != nil {
			return result, errors.Join(err, recoveryErr, fmt.Errorf("deploy.InstallMatchedBundleWithFailureOutcome phase=observe: %w", observeErr))
		}
		if status.PID == 0 {
			result.RuntimeState = bundle.RuntimeStateUnavailable
		}
		return result, errors.Join(err, recoveryErr)
	}
	result.RuntimeState = bundle.RuntimeStateRestored
	result.RunningRevisionID = recovery.RevisionID
	state := stateslots.RunningConfigState{
		RequestedRevisionID: matched.Manifest.RevisionID,
		RunningRevisionID:   recovery.RevisionID,
		CoreType:            recovery.CoreType,
		CoreVersion:         recovery.CoreVersion,
		BinaryPath:          recovery.Core.Binary,
		ConfigPath:          recovery.Core.ConfigPath,
		RuntimeState:        bundle.RuntimeStateRestored,
		Status:              bundle.StatusFailed,
	}
	if recordErr := input.RunningRecord.Running.Upsert(state); recordErr != nil {
		return result, errors.Join(err, fmt.Errorf("deploy.InstallMatchedBundleWithFailureOutcome phase=restored-record: %w", recordErr))
	}
	result.FailureRecorded = &state
	return result, err
}
