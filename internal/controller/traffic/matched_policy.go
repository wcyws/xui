package traffic

import (
	"context"
	"fmt"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

type ClientEligibilityReader interface {
	GetClientEligibility(context.Context, string, time.Time) (ClientEligibility, error)
}

// BuildTrafficPolicy matches the caller's frozen compilation with current A
// and B policy values. It reads each distinct compiled client exactly once.
func BuildTrafficPolicy(ctx context.Context, quota NodeQuotaPolicy, compiled compiler.CompiledNode, eligibility ClientEligibilityReader, now time.Time) (trafficpolicy.TrafficPolicyDocument, error) {
	policy, err := BuildCollectionPolicy(quota, compiled)
	if err != nil {
		return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("build collection policy: %w", err)
	}
	if err := quota.Validate(); err != nil {
		return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("node quota: %w", err)
	}
	if eligibility == nil {
		return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("client eligibility reader is required")
	}
	quotaBytes := quota.QuotaBytes
	policy.NodeQuotaBytes = &quotaBytes
	policy.ClientEligibilities = make([]trafficpolicy.ClientEligibility, 0, len(compiled.ClientIdentities))
	policy.InboundMemberships = make([]trafficpolicy.InboundMembership, 0, len(compiled.InboundBindings))
	for _, identity := range compiled.ClientIdentities {
		decision, err := eligibility.GetClientEligibility(ctx, identity.ClientID, now)
		if err != nil {
			return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("client eligibility %q: %w", identity.ClientID, err)
		}
		if decision.ClientID != identity.ClientID {
			return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("client eligibility ID %q does not match %q", decision.ClientID, identity.ClientID)
		}
		var expiresAt *time.Time
		if decision.ExpiresAt != nil {
			value := *decision.ExpiresAt
			expiresAt = &value
		}
		policy.ClientEligibilities = append(policy.ClientEligibilities, trafficpolicy.ClientEligibility{
			ClientID: decision.ClientID, Eligible: decision.Eligible,
			Reason: string(decision.Reason), ExpiresAt: expiresAt,
		})
	}
	for _, binding := range compiled.InboundBindings {
		policy.InboundMemberships = append(policy.InboundMemberships, trafficpolicy.InboundMembership{
			InboundID: binding.InboundID, Protocol: binding.Protocol,
			ClientIDs: append([]string{}, binding.ClientIDs...),
		})
	}
	if err := policy.ValidateFull(); err != nil {
		return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("matched traffic policy: %w", err)
	}
	return policy, nil
}
