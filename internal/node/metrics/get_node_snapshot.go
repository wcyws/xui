//go:build linux

package metrics

import "context"

// NodeSnapshotService exposes the bound Node-local snapshot collectors.
type NodeSnapshotService struct {
	collectors NodeSnapshotCollectors
}

// NewNodeSnapshotService binds the caller-owned snapshot collectors without
// observing them.
func NewNodeSnapshotService(collectors NodeSnapshotCollectors) *NodeSnapshotService {
	return &NodeSnapshotService{collectors: collectors}
}

// GetNodeSnapshot observes all bound collectors through the existing local
// snapshot composition for this invocation.
func (s *NodeSnapshotService) GetNodeSnapshot(ctx context.Context) NodeSnapshot {
	return BuildNodeSnapshot(ctx, s.collectors)
}
