package compiler

import (
	"encoding/json"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/bundle"
)

// BuildDeploymentBundle assembles the final compiled JSON and an optional
// opaque traffic policy into the existing Bundle v2 container.
func BuildDeploymentBundle(revisionID string, compiled CompiledNode, policy json.RawMessage) (*bundle.Bundle, error) {
	result := bundle.NewBundle(bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        compiled.NodeID,
		RevisionID:    revisionID,
		CoreType:      compiled.CoreType,
		CoreVersion:   compiled.TargetVersion,
	})

	if err := result.AddComponent(bundle.ComponentDescriptor{
		Name:      "core-config",
		Kind:      bundle.KindCoreConfig,
		MediaType: bundle.MediaTypeCoreConfig,
		JSON:      compiled.JSON,
	}); err != nil {
		return nil, fmt.Errorf("add core-config component: %w", err)
	}

	if policy != nil {
		if err := result.AddComponent(bundle.ComponentDescriptor{
			Name:      "traffic-policy",
			Kind:      bundle.KindTrafficPolicy,
			MediaType: bundle.MediaTypeTrafficPolicy,
			JSON:      policy,
		}); err != nil {
			return nil, fmt.Errorf("add traffic-policy component: %w", err)
		}
	}

	return result, nil
}
