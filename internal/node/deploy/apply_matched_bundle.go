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
	manifest := outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Manifest
	status := bundle.StatusFailed
	if err == nil {
		status = bundle.StatusSucceeded
	}
	check := outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check
	var stages []bundle.StageResult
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
		stages = []bundle.StageResult{stage}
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
