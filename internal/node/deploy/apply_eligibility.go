package deploy

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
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

func (s *SingBoxApplyService) ApplyEligibility(ctx context.Context, request trafficpolicy.EligibilityRequest) (EligibilityApplyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	saved, err := ApplyClientEligibility(ctx, request, s.policyStore)
	result := EligibilityApplyResult{Request: request, Saved: saved.Saved, Applicability: "unknown"}
	if err != nil {
		result.Execution = "error"
		result.FailurePhase = "save"
		return result, err
	}
	if s.singBoxRuntime != nil {
		d := s.singBoxRuntime
		if d.current != nil {
			for _, entry := range d.current.policy.ClientEligibilities {
				if entry.ClientID == request.ClientID {
					result.Applicability, result.CoreType = "applicable", "sing-box"
					var receipt quota.ApplyReport
					receipt, err = d.reconcile(ctx)
					result.Execution, result.FailurePhase = "error", "reconcile"
					if err == nil {
						result.Execution, result.FailurePhase = "complete", ""
						result.Enforcement = &receipt
					}
					return result, err
				}
			}
			result.Applicability, result.Execution, result.CoreType = "not_applicable", "not_applicable", "sing-box"
			return result, nil
		}
	}
	result.Execution = "unavailable"
	result.FailurePhase = "accounting"
	return result, derrors.Unavailable("sing-box persistent traffic provider is unavailable", "deploy.SingBoxApplyService.ApplyEligibility")
}
