package deploy

import (
	"context"

	"github.com/wcyws/xui/internal/contracts/bundle"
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
	return MatchedBundleApplyResult{
		Apply: bundle.ApplyResult{
			NodeID:            manifest.NodeID,
			RevisionID:        manifest.RevisionID,
			CoreType:          manifest.CoreType,
			RunningRevisionID: outcome.RunningRevisionID,
			RuntimeState:      outcome.RuntimeState,
			Status:            status,
		},
		Outcome: outcome,
	}, err
}
