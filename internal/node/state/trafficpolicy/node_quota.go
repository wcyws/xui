package trafficpolicy

import (
	"context"
	"encoding/json"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
)

const nodeQuotaKey = "traffic.node_quota"

func (s *EligibilityStore) SaveNodeQuota(ctx context.Context, r policy.NodeQuotaRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.Validate(); err != nil {
		return err
	}
	node, err := s.meta.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		return err
	}
	if node != r.NodeID {
		return errors.New("quota target does not match Node identity")
	}
	raw, err := json.Marshal(r.ReceivedNodeQuota)
	if err != nil {
		return err
	}
	return s.meta.SetMeta(nodeQuotaKey, string(raw))
}
func (s *EligibilityStore) resolveNodeQuota(ctx context.Context, p policy.TrafficPolicyDocument) (policy.TrafficPolicyDocument, error) {
	if err := ctx.Err(); err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	raw, err := s.meta.GetMeta(nodeQuotaKey)
	if errors.Is(err, derrors.ErrNotFound) {
		return p, nil
	}
	if err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	r, err := policy.DecodeReceivedNodeQuota([]byte(raw))
	if err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	p.NodeQuotaBytes = &r.NodeQuotaBytes
	p.NodeUsageMode = r.NodeUsageMode
	return p, nil
}
