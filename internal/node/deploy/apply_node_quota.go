package deploy

import (
	"context"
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
