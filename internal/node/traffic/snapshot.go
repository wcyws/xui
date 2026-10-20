package traffic

import (
	"errors"
	"fmt"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/state/counters"
)

const snapshotTrafficOperation = "node.traffic.SnapshotTraffic"

// CounterLister reads the already-persisted Node traffic counters.
type CounterLister interface {
	List(counters.CounterFilter) ([]counters.TrafficCounter, error)
}

// TrafficSnapshotter exports one read-only snapshot of the Node-local
// persisted traffic counters.
type TrafficSnapshotter struct {
	nodeID   string
	lister   CounterLister
	recovery interface {
		ReadRecoveryBasis() (*trafficcontract.NodeRecoveryBasis, error)
	}
}

func (s *TrafficSnapshotter) WithRecovery(r interface {
	ReadRecoveryBasis() (*trafficcontract.NodeRecoveryBasis, error)
}) *TrafficSnapshotter {
	s.recovery = r
	return s
}

// NewTrafficSnapshotter binds the caller-owned Node identity and counter
// lister. nodeID is the stable identity read from the same Node state DB.
func NewTrafficSnapshotter(nodeID string, lister CounterLister) *TrafficSnapshotter {
	return &TrafficSnapshotter{nodeID: nodeID, lister: lister}
}

// SnapshotTraffic lists persisted counters once and maps them to the shared
// contribution DTO without remeasuring or changing Node state.
func (s *TrafficSnapshotter) SnapshotTraffic() (trafficcontract.TrafficContributionSnapshot, error) {
	var snapshot trafficcontract.TrafficContributionSnapshot
	if s == nil {
		return snapshot, snapshotTrafficError("dependencies", errors.New("snapshotter must not be nil"))
	}
	if s.nodeID == "" {
		return snapshot, snapshotTrafficError("dependencies", errors.New("node id must not be empty"))
	}
	if s.lister == nil {
		return snapshot, snapshotTrafficError("dependencies", errors.New("counter lister must not be nil"))
	}

	items, err := s.lister.List(counters.CounterFilter{})
	if err != nil {
		return snapshot, snapshotTrafficError("list", err)
	}

	snapshot = trafficcontract.TrafficContributionSnapshot{
		NodeID:    s.nodeID,
		Source:    "persisted_node_counters",
		Clients:   make([]trafficcontract.DirectionalTrafficObservation, 0),
		Inbounds:  make([]trafficcontract.DirectionalTrafficObservation, 0),
		Outbounds: make([]trafficcontract.DirectionalTrafficObservation, 0),
	}
	for _, counter := range items {
		switch counter.Scope.Type {
		case "node":
			if counter.Scope.ID != s.nodeID {
				return trafficcontract.TrafficContributionSnapshot{}, snapshotTrafficError(
					"identity",
					fmt.Errorf("node counter scope id %q does not match node id %q", counter.Scope.ID, s.nodeID),
				)
			}
			snapshot.Node = &trafficcontract.NodeTrafficObservation{
				InboundTotal:  counter.UplinkTotal,
				OutboundTotal: counter.DownlinkTotal,
				CycleUsage:    counter.CycleUsage,
				UpdatedAt:     counter.UpdatedAt,
			}
		case "client":
			snapshot.Clients = append(snapshot.Clients, trafficcontract.DirectionalTrafficObservation{
				ScopeID:       counter.Scope.ID,
				UplinkTotal:   counter.UplinkTotal,
				DownlinkTotal: counter.DownlinkTotal,
				CycleUsage:    counter.CycleUsage,
				UpdatedAt:     counter.UpdatedAt,
			})
		case "inbound":
			snapshot.Inbounds = append(snapshot.Inbounds, trafficcontract.DirectionalTrafficObservation{
				ScopeID:       counter.Scope.ID,
				UplinkTotal:   counter.UplinkTotal,
				DownlinkTotal: counter.DownlinkTotal,
				CycleUsage:    counter.CycleUsage,
				UpdatedAt:     counter.UpdatedAt,
			})
		case "outbound":
			snapshot.Outbounds = append(snapshot.Outbounds, trafficcontract.DirectionalTrafficObservation{
				ScopeID:       counter.Scope.ID,
				UplinkTotal:   counter.UplinkTotal,
				DownlinkTotal: counter.DownlinkTotal,
				CycleUsage:    counter.CycleUsage,
				UpdatedAt:     counter.UpdatedAt,
			})
		default:
			return trafficcontract.TrafficContributionSnapshot{}, snapshotTrafficError(
				"scope",
				fmt.Errorf("unsupported counter scope type %q for scope id %q", counter.Scope.Type, counter.Scope.ID),
			)
		}
	}

	if s.recovery != nil {
		var err error
		snapshot.Recovery, err = s.recovery.ReadRecoveryBasis()
		if err != nil {
			return trafficcontract.TrafficContributionSnapshot{}, snapshotTrafficError("recovery", err)
		}
	}
	return snapshot, nil
}

func snapshotTrafficError(phase string, cause error) error {
	return fmt.Errorf("%s phase=%s: %w", snapshotTrafficOperation, phase, cause)
}
