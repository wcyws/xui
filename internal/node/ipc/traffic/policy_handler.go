package traffic

import (
	"context"
	"encoding/json"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/deploy"
)

type NodeQuotaProvider interface {
	ApplyNodeQuota(context.Context, trafficpolicy.NodeQuotaRequest) (deploy.NodeQuotaApplyResult, error)
}

func NewNodeQuotaHandler(provider NodeQuotaProvider) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var envelope command.CommandRequest
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return nil, policyError(err)
		}
		request, err := trafficpolicy.DecodeNodeQuotaRequest(envelope.Payload)
		if err != nil {
			return nil, policyError(err)
		}
		result, applyErr := provider.ApplyNodeQuota(ctx, request)
		data := trafficpolicy.NodeQuotaResponse{NodeID: request.NodeID, PolicyID: request.PolicyID, Saved: result.Saved, Applicability: result.Applicability, Execution: result.Execution, FailurePhase: result.FailurePhase, Enforcement: safeEnforcement(result.Enforcement, result.CoreType)}
		if r := result.Recovery; r != nil {
			data.Recovery = &trafficpolicy.EligibilityRecovery{Restored: r.Restored, Enforcement: safeEnforcement(&r.Enforcement, r.CoreType), FailurePhase: r.FailurePhase}
		}
		encoded, err := json.Marshal(data)
		if err != nil {
			return nil, policyError(err)
		}
		if applyErr != nil {
			return encoded, policyError(applyErr)
		}
		return encoded, nil
	}
}
func policyError(cause error) error {
	return derrors.New("node.policy_apply_failed", "Policy apply failed").WithOp("ipc.HandlePolicyApply").WithContext("event", "CMD_TRAFFIC_POLICY_APPLY").WithWrap(cause)
}
