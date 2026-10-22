package deploy

import (
	"context"
	"errors"
	"strconv"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/xray"
)

type MatchedBundleApplyResult struct {
	Apply   bundle.ApplyResult
	Outcome MatchedBundleFailureOutcomeResult
}

// ApplyMatchedBundle summarizes one application attempt while preserving its
// actual stage facts and error. The caller owns the exclusive application window.
func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error) {
	outcome, err := InstallMatchedBundleWithFailureOutcome(ctx, input)
	matched := outcome.RunningRecord.SourceRetention.PolicyCommit.Matched
	manifest := matched.Manifest
	status := bundle.StatusFailed
	if err == nil {
		status = bundle.StatusSucceeded
	}
	install := matched.Install
	check := install.Check
	var stages []bundle.StageResult
	if matched.FailurePhase == "target" || matched.FailurePhase == "input" || matched.FailurePhase == "policy" ||
		matched.FailurePhase == "evaluate" || matched.FailurePhase == "install" || manifest.RevisionID != "" {
		stage := bundle.StageResult{
			Name:   bundle.StageValidate,
			Status: bundle.StatusSucceeded,
			Detail: map[string]string{"revision_id": manifest.RevisionID},
		}
		if matched.FailurePhase == "target" {
			stage.Status = bundle.StatusFailed
			failedError := err
			// Preserve the original target application cause; observation or
			// record errors remain in the enclosing outcome and error.
			if joined, ok := err.(interface{ Unwrap() []error }); ok {
				failedError = joined.Unwrap()[0]
			}
			stage.Error = failedError.Error()
		}
		stages = append(stages, stage)
	}
	if check.RevisionID != "" {
		stage := bundle.StageResult{
			Name:   bundle.StageCheckConfig,
			Status: bundle.StatusFailed,
			Detail: map[string]string{
				"revision_id": check.RevisionID,
				"started":     strconv.FormatBool(check.TestResult.Started),
			},
		}
		if check.TestResult.Started {
			stage.Detail["exit_code"] = strconv.Itoa(check.TestResult.ExitCode)
		}
		if check.TestResult.Started && check.TestResult.ExitCode == 0 {
			stage.Status = bundle.StatusSucceeded
		} else {
			var checkErr *xray.TestConfigError
			if errors.As(err, &checkErr) {
				stage.Error = checkErr.Error()
			}
		}
		if matched.CoreSHA256 != "" {
			stage.Detail["core_version"] = manifest.CoreVersion
			stage.Detail["binary_path"] = install.Core.Binary
			stage.Detail["binary_sha256"] = matched.CoreSHA256
		}
		stages = append(stages, stage)
		if check.TestResult.Started && check.TestResult.ExitCode == 0 {
			applyStage := bundle.StageResult{
				Name:   bundle.StageApplyConfig,
				Status: bundle.StatusSucceeded,
				Detail: map[string]string{
					"revision_id":     install.RevisionID,
					"config_replaced": strconv.FormatBool(install.ConfigReplaced),
				},
			}
			if install.RebuiltStatus.PID > 0 {
				applyStage.Detail["rebuilt_pid"] = strconv.Itoa(install.RebuiltStatus.PID)
			}
			if matched.FailurePhase == "install" {
				applyStage.Status = bundle.StatusFailed
				failedError := err
				// FailureOutcome joins the original application error first,
				// followed by recovery, observation or record errors.
				if joined, ok := err.(interface{ Unwrap() []error }); ok {
					failedError = joined.Unwrap()[0]
				}
				applyStage.Error = failedError.Error()
			}
			if matched.CoreSHA256 != "" {
				applyStage.Detail["core_version"] = manifest.CoreVersion
				applyStage.Detail["binary_path"] = install.Core.Binary
				applyStage.Detail["binary_sha256"] = matched.CoreSHA256
			}
			stages = append(stages, applyStage)
		}
	}
	report := outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement
	if report.RevisionID != "" {
		stage := bundle.StageResult{
			Name:   bundle.StageReconcileLimits,
			Status: bundle.StatusSucceeded,
			Detail: map[string]string{
				"revision_id":    report.RevisionID,
				"complete":       strconv.FormatBool(report.Complete),
				"action_count":   strconv.Itoa(len(report.Actions)),
				"recorded_count": strconv.Itoa(len(report.Recorded)),
			},
		}
		if report.CoreBootID != "" {
			stage.Detail["core_boot_id"] = report.CoreBootID
		}
		if !report.Complete {
			stage.Status = bundle.StatusFailed
			failedError := err
			// Keep the candidate application error, including F05's causes;
			// recovery and later errors belong to the enclosing outcome.
			if joined, ok := err.(interface{ Unwrap() []error }); ok {
				failedError = joined.Unwrap()[0]
			}
			stage.Error = failedError.Error()
		}
		stages = append(stages, stage)
	}
	policyCommit := outcome.RunningRecord.SourceRetention.PolicyCommit
	if policyCommit.Policy.Applied || policyCommit.FailurePhase == "policy" {
		stage := bundle.StageResult{
			Name:   bundle.StageApplyPolicy,
			Status: bundle.StatusSucceeded,
			Detail: map[string]string{
				"revision_id": policyCommit.Matched.Manifest.RevisionID,
				"applied":     strconv.FormatBool(policyCommit.Policy.Applied),
			},
		}
		if !policyCommit.Policy.Applied {
			stage.Status = bundle.StatusFailed
			failedError := err
			// Preserve the candidate application cause; recovery and later
			// errors remain in the original enclosing outcome and error.
			if joined, ok := err.(interface{ Unwrap() []error }); ok {
				failedError = joined.Unwrap()[0]
			}
			stage.Error = failedError.Error()
		}
		stages = append(stages, stage)
	}
	if recorded := outcome.RunningRecord.Recorded; recorded != nil || outcome.RunningRecord.FailurePhase == "record" {
		stage := bundle.StageResult{
			Name:   bundle.StageRecord,
			Status: bundle.StatusSucceeded,
			Detail: map[string]string{
				"revision_id":         manifest.RevisionID,
				"running_revision_id": manifest.RevisionID,
				"runtime_state":       string(bundle.RuntimeStateApplied),
				"recorded":            strconv.FormatBool(recorded != nil),
			},
		}
		if recorded == nil {
			stage.Status = bundle.StatusFailed
			failedError := err
			// Keep the complete original application cause of this write.
			if joined, ok := err.(interface{ Unwrap() []error }); ok {
				failedError = joined.Unwrap()[0]
			}
			stage.Error = failedError.Error()
		}
		stages = append(stages, stage)
	}
	if recovery := outcome.Recovery; recovery != nil {
		stage := bundle.StageResult{
			Name:   bundle.StageRestore,
			Status: bundle.StatusSucceeded,
			Detail: map[string]string{
				"revision_id": recovery.RevisionID,
				"restored":    strconv.FormatBool(recovery.Restored),
			},
		}
		if recovery.FailurePhase != "" {
			stage.Detail["failure_phase"] = recovery.FailurePhase
		}
		if !recovery.Restored {
			stage.Status = bundle.StatusFailed
			// FailureOutcome joins the recovery error second, after the
			// application error and before any observation error.
			stage.Error = err.(interface{ Unwrap() []error }).Unwrap()[1].Error()
		}
		stages = append(stages, stage)
	}
	if outcome.RuntimeState == bundle.RuntimeStateUnchanged || outcome.RuntimeState == bundle.RuntimeStateRestored {
		stage := bundle.StageResult{
			Name:   bundle.StageRecord,
			Status: bundle.StatusSucceeded,
			Detail: map[string]string{
				"revision_id":         manifest.RevisionID,
				"running_revision_id": outcome.RunningRevisionID,
				"runtime_state":       string(outcome.RuntimeState),
				"recorded":            strconv.FormatBool(outcome.FailureRecorded != nil),
			},
		}
		if outcome.FailureRecorded == nil {
			stage.Status = bundle.StatusFailed
			// FailureOutcome joins this writer's full cause second, after
			// the application error; the observed runtime fact remains.
			stage.Error = err.(interface{ Unwrap() []error }).Unwrap()[1].Error()
		}
		stages = append(stages, stage)
	}
	return MatchedBundleApplyResult{
		Apply: bundle.ApplyResult{
			NodeID:            manifest.NodeID,
			RevisionID:        manifest.RevisionID,
			CoreType:          manifest.CoreType,
			RunningRevisionID: outcome.RunningRevisionID,
			RuntimeState:      outcome.RuntimeState,
			Status:            status,
			Stages:            stages,
		},
		Outcome: outcome,
	}, err
}
