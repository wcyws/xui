package deploy

import (
	"context"
	"encoding/json"
	"fmt"

	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

// TrafficPolicyStore is the narrow PM10 N03-F23 seam used by policy apply.
type TrafficPolicyStore interface {
	ReplaceCurrentTrafficPolicy(context.Context, contractpolicy.TrafficPolicyDocument) error
}

// PolicyApplyResult reports that the current traffic policy was replaced.
type PolicyApplyResult struct {
	Applied bool `json:"applied"`
}

// ApplyPolicyDocument strictly decodes and validates an opaque Bundle policy,
// then replaces the Node-local current policy exactly once through the PM10
// policy store. The caller obtains policy from bundle.Bundle.TrafficPolicy().
func ApplyPolicyDocument(ctx context.Context, policy json.RawMessage, store TrafficPolicyStore) (PolicyApplyResult, error) {
	var document contractpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(policy, &document); err != nil {
		return PolicyApplyResult{}, fmt.Errorf("deploy.ApplyPolicyDocument: decode policy: %w", err)
	}
	if err := document.Validate(); err != nil {
		return PolicyApplyResult{}, fmt.Errorf("deploy.ApplyPolicyDocument: validate policy: %w", err)
	}
	if err := store.ReplaceCurrentTrafficPolicy(ctx, document); err != nil {
		return PolicyApplyResult{}, fmt.Errorf("deploy.ApplyPolicyDocument: replace current policy: %w", err)
	}
	return PolicyApplyResult{Applied: true}, nil
}
