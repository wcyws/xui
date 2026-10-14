//go:build linux

package telemetry

import (
	"context"
	"fmt"
	"github.com/wcyws/xui/internal/controller/nodes"
	"time"
)

type ObservationNodeReader interface {
	Get(context.Context, string) (nodes.Node, error)
}
type ReadObservation struct {
	Observation NodeObservation
	ReadAt      time.Time
}
type NodeObservationReader struct {
	nodes  ObservationNodeReader
	runner NodeSnapshotRunner
}

func NewNodeObservationReader(nodes ObservationNodeReader, runner NodeSnapshotRunner) *NodeObservationReader {
	return &NodeObservationReader{nodes, runner}
}
func (r *NodeObservationReader) ReadNodeObservation(ctx context.Context, nodeID string) (ReadObservation, error) {
	if _, err := r.nodes.Get(ctx, nodeID); err != nil {
		return ReadObservation{}, err
	}
	result, err := r.runner.Run(ctx, nodeID, "xnode snapshot --json", nil)
	if err != nil {
		return ReadObservation{}, err
	}
	if result.ExitCode != 0 {
		return ReadObservation{}, fmt.Errorf("node observation exited with code %d", result.ExitCode)
	}
	o, err := ParseNodeSnapshot(result.Stdout)
	if err != nil {
		return ReadObservation{}, err
	}
	if o.Traffic.Error == nil && o.Traffic.Value.NodeID != nodeID || o.RuntimeConfirmation != nil && o.RuntimeConfirmation.Error == nil && o.RuntimeConfirmation.Value.NodeID != nodeID {
		return ReadObservation{}, fmt.Errorf("node observation target mismatch")
	}
	if c := o.NodeACycle; c != nil && c.Error == nil && c.Value.NodeID != nodeID {
		return ReadObservation{}, fmt.Errorf("node observation Node A cycle target mismatch")
	}
	return ReadObservation{Observation: o, ReadAt: time.Now().UTC()}, nil
}
