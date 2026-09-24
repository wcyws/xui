//go:build linux

package telemetry

import (
	"context"
	"fmt"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

// ClientContributionIngester is the existing Controller contribution ledger.
type ClientContributionIngester interface {
	IngestClientContributions(context.Context, trafficcontract.TrafficContributionSnapshot) (controllertraffic.ContributionIngestResult, error)
}

// NodeSnapshotStore passes a successful traffic section to the caller-owned
// Controller ledger. The caller owns the database and command association.
type NodeSnapshotStore struct {
	ingester ClientContributionIngester
}

func NewNodeSnapshotStore(ingester ClientContributionIngester) *NodeSnapshotStore {
	return &NodeSnapshotStore{ingester: ingester}
}

// StoreNodeSnapshot books only traffic from the caller's actual target Node.
// Other observation sections do not determine whether traffic succeeded.
func (s *NodeSnapshotStore) StoreNodeSnapshot(ctx context.Context, targetNodeID string, observation NodeObservation) error {
	if observation.Traffic.Error != nil {
		return fmt.Errorf("store node snapshot: traffic section failed: %s", *observation.Traffic.Error)
	}
	if targetNodeID == "" || observation.Traffic.Value.NodeID != targetNodeID {
		return fmt.Errorf("store node snapshot: traffic node id %q does not match target %q", observation.Traffic.Value.NodeID, targetNodeID)
	}
	_, err := s.ingester.IngestClientContributions(ctx, observation.Traffic.Value)
	return err
}
