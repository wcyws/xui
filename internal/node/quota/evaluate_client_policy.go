package quota

import (
	"fmt"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

// EvaluateClientPolicy applies one received B decision to a compiled member
// after the node and inbound parent decisions have succeeded.
func EvaluateClientPolicy(binding trafficpolicy.InboundMembership, received trafficpolicy.ClientEligibility, parent Decision, now time.Time) (Decision, error) {
	member := false
	for _, clientID := range binding.ClientIDs {
		if clientID == received.ClientID {
			member = true
			break
		}
	}
	if !member {
		return Decision{}, fmt.Errorf("quota: EvaluateClientPolicy: client %q is not a member of inbound %q", received.ClientID, binding.InboundID)
	}
	if !parent.Allowed {
		return Decision{Reason: "parent_disabled"}, nil
	}
	if !received.Eligible {
		return Decision{Reason: received.Reason}, nil
	}
	if received.ExpiresAt != nil && !now.Before(*received.ExpiresAt) {
		return Decision{Reason: "expired"}, nil
	}
	return Decision{Allowed: true}, nil
}
