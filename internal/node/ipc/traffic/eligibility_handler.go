package traffic

import (
	"context"
	"encoding/json"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/quota"
)

type EligibilityProvider interface {
	ApplyEligibility(context.Context, trafficpolicy.EligibilityRequest) (deploy.EligibilityApplyResult, error)
}

func NewEligibilityHandler(provider EligibilityProvider) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var envelope command.CommandRequest
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return nil, eligibilityError(err)
		}
		request, err := trafficpolicy.DecodeEligibilityRequest(envelope.Payload)
		if err != nil {
			return nil, eligibilityError(err)
		}
		result, applyErr := provider.ApplyEligibility(ctx, request)
		data := trafficpolicy.EligibilityResponse{NodeID: request.NodeID, ClientID: request.ClientID, PolicyID: request.PolicyID, Saved: result.Saved, Applicability: result.Applicability, Execution: result.Execution, FailurePhase: result.FailurePhase, Enforcement: safeEnforcement(result.Enforcement, result.CoreType)}
		if r := result.Recovery; r != nil {
			data.Recovery = &trafficpolicy.EligibilityRecovery{Restored: r.Restored, Enforcement: safeEnforcement(&r.Enforcement, r.CoreType), FailurePhase: r.FailurePhase}
		}
		encoded, err := json.Marshal(data)
		if err != nil {
			return nil, eligibilityError(err)
		}
		if applyErr != nil {
			return encoded, eligibilityError(applyErr)
		}
		return encoded, nil
	}
}
func safeEnforcement(r *quota.ApplyReport, coreType string) *trafficpolicy.EligibilityEnforcement {
	if r == nil || r.RevisionID == "" {
		return nil
	}
	out := &trafficpolicy.EligibilityEnforcement{NodeID: r.NodeID, RevisionID: r.RevisionID, CoreType: coreType, CoreBootID: r.CoreBootID, Complete: r.Complete, CoreRebuilt: r.CoreRebuilt, ConfigReplaced: r.ConfigReplaced, Actions: []trafficpolicy.EligibilityAction{}, Recorded: []trafficpolicy.EligibilityRecord{}}
	for _, a := range r.Actions {
		out.Actions = append(out.Actions, trafficpolicy.EligibilityAction{Kind: a.Kind, InboundID: a.InboundID, ClientID: a.ClientID})
	}
	for _, s := range r.Recorded {
		out.Recorded = append(out.Recorded, trafficpolicy.EligibilityRecord{Scope: trafficpolicy.EligibilityScope{Type: s.Scope.Type, ID: s.Scope.ID}, Allowed: s.Allowed, Reason: s.Reason})
	}
	return out
}
func eligibilityError(cause error) error {
	return derrors.New("node.eligibility_apply_failed", "Eligibility apply failed").WithOp("ipc.HandleEligibilityApply").WithContext("event", "CMD_ELIGIBILITY_APPLY").WithWrap(cause)
}
