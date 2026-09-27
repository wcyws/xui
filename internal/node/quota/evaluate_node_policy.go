package quota

import (
	"errors"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

// Decision is a local policy decision; Node A supplies the parent decision
// consumed by later inbound and client policy evaluation.
type Decision struct {
	Allowed bool
	Reason  string
}

// EvaluateNodePolicy compares the persisted node cycle usage with the explicit
// Node A quota in a complete matched traffic policy.
func EvaluateNodePolicy(policy trafficpolicy.TrafficPolicyDocument, nodeCycleUsage int64) (Decision, error) {
	if err := policy.ValidateFull(); err != nil {
		return Decision{}, fmt.Errorf("quota: EvaluateNodePolicy: %w", err)
	}
	if nodeCycleUsage < 0 {
		return Decision{}, errors.New("quota: EvaluateNodePolicy: node cycle usage must not be negative")
	}
	if nodeCycleUsage >= *policy.NodeQuotaBytes {
		return Decision{Allowed: false, Reason: "node_quota"}, nil
	}
	return Decision{Allowed: true}, nil
}
