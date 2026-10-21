package deploy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/quota"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/xray"
)

type MatchedBundleFailureOutcomeInput struct {
	RecoveryCore  *xray.ConfiguredCore
	RecoveryNow   func() time.Time
	RunningRecord MatchedBundleRunningRecordInput
	CurrentPolicy quota.FullTrafficPolicyReader
	// Previous is the original successful running-record result, held in the
	// same exclusive window with no intervening configuration or Core mutation.
	Previous *MatchedBundleRunningRecordResult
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
	if (check.Started && check.ExitCode != 0 || matched.Install.Check.RevisionID != "" && !check.Started || matched.FailurePhase == "read" || matched.FailurePhase == "target" || matched.FailurePhase == "policy" || matched.FailurePhase == "evaluate" || matched.FailurePhase == "input") && input.Previous != nil {
		previous := input.Previous
		recorded := previous.Recorded
		prior := previous.SourceRetention.PolicyCommit
		installed := prior.Matched.Install
		manifest := prior.Matched.Manifest
		receipt := prior.Enforcement
		currentInput := input.RunningRecord.SourceRetention.PolicyCommit.Enforcement
		if recorded == nil || previous.FailurePhase != "" || !previous.SourceRetention.SourceRetained || !prior.Policy.Applied ||
			recorded.SourceRevisionID != "" || recorded.RuntimeState != bundle.RuntimeStateApplied || recorded.Status != bundle.StatusSucceeded ||
			recorded.RunningRevisionID == "" || recorded.RequestedRevisionID != recorded.RunningRevisionID ||
			manifest.RevisionID != recorded.RunningRevisionID || installed.RevisionID != recorded.RunningRevisionID ||
			manifest.CoreType != recorded.CoreType || manifest.CoreVersion != recorded.CoreVersion ||
			installed.Core.Binary != recorded.BinaryPath || installed.Core.ConfigPath != recorded.ConfigPath ||
			!installed.ConfigReplaced || installed.RebuiltStatus.PID <= 0 ||
			!receipt.Complete || receipt.CoreBootID == "" || receipt.RevisionID != recorded.RunningRevisionID ||
			receipt.NodeID != manifest.NodeID || receipt.Core != installed.Core ||
			matched.FailurePhase != "read" && matched.FailurePhase != "target" && matched.FailurePhase != "policy" && matched.FailurePhase != "evaluate" && matched.FailurePhase != "input" && (manifest.NodeID != matched.Manifest.NodeID || manifest.CoreType != matched.Manifest.CoreType) ||
			installed.Core != currentInput.Install.Core || receipt.APIAddress != currentInput.APIAddress {
			return result, err
		}
		current, observeErr := input.RunningRecord.Running.Get()
		if observeErr != nil {
			return result, errors.Join(err, fmt.Errorf("deploy.InstallMatchedBundleWithFailureOutcome phase=unchanged-observe: %w", observeErr))
		}
		if current == nil || current.SourceRevisionID != "" || current.RunningRevisionID != recorded.RunningRevisionID ||
			current.CoreType != recorded.CoreType || current.CoreVersion != recorded.CoreVersion ||
			current.BinaryPath != recorded.BinaryPath || current.ConfigPath != recorded.ConfigPath {
			return result, err
		}
		boot, observeErr := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
		if observeErr != nil {
			return result, errors.Join(err, fmt.Errorf("deploy.InstallMatchedBundleWithFailureOutcome phase=unchanged-observe: %w", observeErr))
		}
		if boot != receipt.CoreBootID {
			return result, err
		}
		result.RuntimeState = bundle.RuntimeStateUnchanged
		result.RunningRevisionID = recorded.RunningRevisionID
		state := stateslots.RunningConfigState{
			RequestedRevisionID: matched.Manifest.RevisionID,
			RunningRevisionID:   recorded.RunningRevisionID,
			CoreType:            recorded.CoreType,
			CoreVersion:         recorded.CoreVersion,
			BinaryPath:          recorded.BinaryPath,
			ConfigPath:          recorded.ConfigPath,
			RuntimeState:        bundle.RuntimeStateUnchanged,
			Status:              bundle.StatusFailed,
		}
		if recordErr := input.RunningRecord.Running.Upsert(state); recordErr != nil {
			return result, errors.Join(err, fmt.Errorf("deploy.InstallMatchedBundleWithFailureOutcome phase=unchanged-record: %w", recordErr))
		}
		result.FailureRecorded = &state
		return result, err
	}
	if !check.Started || check.ExitCode != 0 {
		return result, err
	}

	source := input.RunningRecord.SourceRetention
	policy := source.PolicyCommit
	enforcement := policy.Enforcement
	install := enforcement.Install
	recoveryCore, recoveryNow := install.Core, install.Now
	if input.RecoveryCore != nil {
		recoveryCore = *input.RecoveryCore
	}
	if input.RecoveryNow != nil {
		recoveryNow = input.RecoveryNow()
	}
	recovery, recoveryErr := RestoreConfirmedConfig(ctx, ConfirmedConfigRecoveryInput{
		StateDBPath:        source.StateDBPath,
		Running:            input.RunningRecord.Running,
		Core:               recoveryCore,
		NodeID:             matched.Manifest.NodeID,
		PolicyReader:       input.CurrentPolicy,
		Counter:            install.Counter,
		Now:                recoveryNow,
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
