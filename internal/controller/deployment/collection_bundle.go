package deployment

import (
	"encoding/json"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// BuildCollectionBundle assembles the persisted revision's final Core JSON and
// its collection policy from the same compiled artifact.
func BuildCollectionBundle(revision drafts.NodeRevision, quota traffic.NodeQuotaPolicy) (*bundle.Bundle, error) {
	policy, err := traffic.BuildCollectionPolicy(quota, revision.Frozen.Compiled)
	if err != nil {
		return nil, fmt.Errorf("build collection policy: %w", err)
	}
	policyJSON, err := policy.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("encode collection policy: %w", err)
	}
	built, err := compiler.BuildDeploymentBundle(revision.RevisionID, revision.Frozen.Compiled, json.RawMessage(policyJSON))
	if err != nil {
		return nil, fmt.Errorf("build deployment bundle: %w", err)
	}
	return built, nil
}
