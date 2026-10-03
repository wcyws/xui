package deploy

import (
	"context"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

// EligibilityApplyResult retains the real Node-only receipts and their binding.
// The IPC adapter exposes only the explicitly safe shared DTO.
type EligibilityApplyResult struct {
	Request       trafficpolicy.EligibilityRequest
	Saved         bool
	Applicability string
	Execution     string
	CoreType      string
	Enforcement   *quota.ApplyReport
	Recovery      *ConfirmedConfigRecoveryResult
	FailurePhase  string
}

type EligibilitySaver interface {
	SaveEligibility(context.Context, trafficpolicy.EligibilityRequest) error
}
type EligibilitySaveResult struct{ Saved bool }

// ApplyClientEligibility is the persistence boundary. The owner continues with
// source pairing and enforcement without releasing its exclusive window.
func ApplyClientEligibility(ctx context.Context, request trafficpolicy.EligibilityRequest, store EligibilitySaver) (EligibilitySaveResult, error) {
	if err := store.SaveEligibility(ctx, request); err != nil {
		return EligibilitySaveResult{}, err
	}
	return EligibilitySaveResult{Saved: true}, nil
}
