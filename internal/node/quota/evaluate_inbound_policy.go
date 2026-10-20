package quota

import "github.com/wcyws/xui/internal/contracts/trafficpolicy"

// EvaluateInboundPolicy applies the Node A parent decision to one compiled
// inbound membership. An empty membership does not disable the inbound itself.
func EvaluateInboundPolicy(binding trafficpolicy.InboundMembership, parent Decision) Decision {
	if !parent.Allowed {
		return Decision{Reason: "parent_disabled"}
	}
	if len(binding.ClientIDs) == 0 && len(binding.ServiceIDs) == 0 {
		return Decision{Reason: "no_members"}
	}
	return Decision{Allowed: true}
}
