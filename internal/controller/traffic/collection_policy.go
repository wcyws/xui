package traffic

import (
	"fmt"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// BuildCollectionPolicy projects one explicit Node quota and the final maps
// from the caller's same frozen compilation into the collection policy.
func BuildCollectionPolicy(quota NodeQuotaPolicy, compiled compiler.CompiledNode) (trafficpolicy.TrafficPolicyDocument, error) {
	if quota.NodeID == "" || compiled.NodeID == "" || quota.NodeID != compiled.NodeID {
		return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("collection policy node IDs must be nonempty and equal: quota %q, compiled %q", quota.NodeID, compiled.NodeID)
	}

	policy := trafficpolicy.TrafficPolicyDocument{
		NodeUsageMode:      quota.Mode,
		ClientIdentities:   make([]trafficpolicy.ClientTrafficIdentity, 0, len(compiled.ClientIdentities)),
		InboundIdentities:  make([]trafficpolicy.TaggedTrafficIdentity, 0, len(compiled.InboundBindings)),
		OutboundIdentities: make([]trafficpolicy.TaggedTrafficIdentity, 0, len(compiled.OutboundIdentities)),
	}
	for _, identity := range compiled.ClientIdentities {
		policy.ClientIdentities = append(policy.ClientIdentities, trafficpolicy.ClientTrafficIdentity{
			ClientID: identity.ClientID, XrayUserStatIdentity: identity.CoreEmail,
		})
	}
	for _, binding := range compiled.InboundBindings {
		policy.InboundIdentities = append(policy.InboundIdentities, trafficpolicy.TaggedTrafficIdentity{
			ObjectID: binding.InboundID, XrayTag: binding.Tag,
		})
	}
	for _, identity := range compiled.OutboundIdentities {
		policy.OutboundIdentities = append(policy.OutboundIdentities, trafficpolicy.TaggedTrafficIdentity{
			ObjectID: identity.OutboundID, XrayTag: identity.Tag,
		})
	}
	if err := policy.Validate(); err != nil {
		return trafficpolicy.TrafficPolicyDocument{}, fmt.Errorf("collection policy: %w", err)
	}
	return policy, nil
}
