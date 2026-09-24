//go:build linux

package telemetry

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/controller/sshtransport"
)

// NodeSnapshotRunner executes the snapshot command against the persisted Node target.
type NodeSnapshotRunner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}

// NodeSnapshotPoller pulls one Node observation and books its traffic section.
type NodeSnapshotPoller struct {
	runner NodeSnapshotRunner
	store  *NodeSnapshotStore
}

func NewNodeSnapshotPoller(runner NodeSnapshotRunner, store *NodeSnapshotStore) *NodeSnapshotPoller {
	return &NodeSnapshotPoller{runner: runner, store: store}
}

func (p *NodeSnapshotPoller) PollNode(ctx context.Context, nodeID string) (NodeObservation, error) {
	result, err := p.runner.Run(ctx, nodeID, "xnode snapshot --json", nil)
	if err != nil {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: %w", nodeID, err)
	}
	if result.ExitCode != 0 {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: remote command exited with code %d", nodeID, result.ExitCode)
	}

	observation, err := ParseNodeSnapshot(result.Stdout)
	if err != nil {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: %w", nodeID, err)
	}
	if err := p.store.StoreNodeSnapshot(ctx, nodeID, observation); err != nil {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: %w", nodeID, err)
	}
	return observation, nil
}
