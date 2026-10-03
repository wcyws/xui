package traffic

import (
	"context"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contract "github.com/wcyws/xui/internal/contracts/traffic"
)

type NodeTrafficView struct {
	contract.TrafficContributionSnapshot
	ReadAt time.Time `json:"read_at"`
}
type NodeTrafficReader struct {
	nodes  PolicyNodeReader
	runner EligibilityRunner
	parse  func([]byte) (contract.TrafficContributionSnapshot, error)
}

func NewNodeTrafficReader(nodes PolicyNodeReader, runner EligibilityRunner, parse func([]byte) (contract.TrafficContributionSnapshot, error)) *NodeTrafficReader {
	return &NodeTrafficReader{nodes, runner, parse}
}
func (s *NodeTrafficReader) GetNodeTraffic(ctx context.Context, id string) (NodeTrafficView, error) {
	if s == nil || s.nodes == nil || s.runner == nil || s.parse == nil {
		return NodeTrafficView{}, nodeTrafficUnavailable(errors.New("missing reader dependency"))
	}
	if _, err := s.nodes.Get(ctx, id); err != nil {
		return NodeTrafficView{}, err
	}
	output, err := s.runner.Run(ctx, id, "xnode snapshot --json", nil)
	if err != nil {
		return NodeTrafficView{}, nodeTrafficUnavailable(err)
	}
	if output.ExitCode != 0 {
		return NodeTrafficView{}, nodeTrafficUnavailable(errors.New("Node snapshot command failed"))
	}
	value, err := s.parse(output.Stdout)
	if err != nil {
		return NodeTrafficView{}, nodeTrafficUnavailable(err)
	}
	if value.NodeID != id || value.Source != "persisted_node_counters" {
		return NodeTrafficView{}, nodeTrafficUnavailable(errors.New("Node traffic target or source mismatch"))
	}
	return NodeTrafficView{TrafficContributionSnapshot: value, ReadAt: time.Now().UTC()}, nil
}
func nodeTrafficUnavailable(cause error) error {
	return derrors.New(derrors.CodeUnavailable, "Node traffic observation is unavailable").WithWrap(cause)
}
