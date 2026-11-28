package deploy

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

type NodeQuotaApplyResult struct {
	Request       trafficpolicy.NodeQuotaRequest
	Saved         bool
	Applicability string
	Execution     string
	CoreType      string
	Enforcement   *quota.ApplyReport
	Recovery      *ConfirmedConfigRecoveryResult
	FailurePhase  string
}
type NodeQuotaSaver interface {
	SaveNodeQuota(context.Context, trafficpolicy.NodeQuotaRequest) error
}

func ApplyNodeQuota(ctx context.Context, r trafficpolicy.NodeQuotaRequest, s NodeQuotaSaver) (bool, error) {
	if err := s.SaveNodeQuota(ctx, r); err != nil {
		return false, err
	}
	return true, nil
}

type SingBoxApplyService struct {
	*ApplyService
	policyStore singBoxPolicyStore
}

type singBoxPolicyStore interface {
	NodeQuotaSaver
	EligibilitySaver
}

func (s *SingBoxApplyService) ApplyNodeQuota(ctx context.Context, request trafficpolicy.NodeQuotaRequest) (NodeQuotaApplyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	saved, err := ApplyNodeQuota(ctx, request, s.policyStore)
	result := NodeQuotaApplyResult{Request: request, Saved: saved, Applicability: "unknown"}
	if err != nil {
		result.Execution = "error"
		result.FailurePhase = "save"
		return result, err
	}
	if s.singBoxRuntime != nil && s.singBoxRuntime.current != nil {
		result.Applicability, result.CoreType = "applicable", "sing-box"
		receipt, err := s.singBoxRuntime.reconcile(ctx)
		result.Execution, result.FailurePhase = "error", "reconcile"
		if err == nil {
			result.Execution, result.FailurePhase = "complete", ""
			result.Enforcement = &receipt
		}
		return result, err
	}
	result.Execution = "unavailable"
	result.FailurePhase = "accounting"
	return result, derrors.Unavailable("sing-box persistent traffic provider is unavailable", "deploy.SingBoxApplyService.ApplyNodeQuota")
}
