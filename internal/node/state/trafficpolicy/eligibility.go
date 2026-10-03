package trafficpolicy

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
)

type EligibilityStore struct {
	meta   *core.MetaRepository
	policy *Repository
}

func NewEligibilityStore(meta *core.MetaRepository, current *Repository) *EligibilityStore {
	return &EligibilityStore{meta: meta, policy: current}
}
func eligibilityKey(clientID string) string {
	return "traffic.eligibility." + hex.EncodeToString([]byte(clientID))
}
func (s *EligibilityStore) SaveEligibility(ctx context.Context, r policy.EligibilityRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.ReceivedEligibility.Validate(); err != nil {
		return err
	}
	node, err := s.meta.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		return err
	}
	if node != r.NodeID {
		return errors.New("eligibility target does not match Node identity")
	}
	raw, err := json.Marshal(r.ReceivedEligibility)
	if err != nil {
		return err
	}
	return s.meta.SetMeta(eligibilityKey(r.ClientID), string(raw))
}
func (s *EligibilityStore) ResolveEligibility(ctx context.Context, p policy.TrafficPolicyDocument) (policy.TrafficPolicyDocument, error) {
	if err := p.ValidateFull(); err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	var err error
	p, err = s.resolveNodeQuota(ctx, p)
	if err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	p.ClientEligibilities = append([]policy.ClientEligibility{}, p.ClientEligibilities...)
	for i, e := range p.ClientEligibilities {
		if err := ctx.Err(); err != nil {
			return policy.TrafficPolicyDocument{}, err
		}
		raw, err := s.meta.GetMeta(eligibilityKey(e.ClientID))
		if errors.Is(err, derrors.ErrNotFound) {
			continue
		}
		if err != nil {
			return policy.TrafficPolicyDocument{}, err
		}
		received, err := policy.DecodeReceivedEligibility([]byte(raw))
		if err != nil {
			return policy.TrafficPolicyDocument{}, fmt.Errorf("stored eligibility: %w", err)
		}
		if received.ClientID != e.ClientID {
			return policy.TrafficPolicyDocument{}, errors.New("stored eligibility identity mismatch")
		}
		p.ClientEligibilities[i] = received.Eligibility()
	}
	return p, nil
}
func (s *EligibilityStore) CurrentTrafficPolicy(ctx context.Context) (policy.TrafficPolicyDocument, error) {
	p, err := s.policy.CurrentTrafficPolicy(ctx)
	if err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	return s.ResolveEligibility(ctx, p)
}
