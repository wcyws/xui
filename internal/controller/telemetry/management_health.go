//go:build linux

package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/wcyws/xui/internal/node/singbox"
)

type ManagementHealthWriter interface {
	UpsertLatest(context.Context, NodeSnapshot) error
	InvalidateManagementHealth(context.Context, string) error
}

// WithManagementHealth binds the independent readiness writer.
func (p *NodeSnapshotPoller) WithManagementHealth(writer ManagementHealthWriter) *NodeSnapshotPoller {
	p.management = writer
	return p
}

func validateManagementWire(raw json.RawMessage) error {
	var wire struct {
		Value struct {
			Health struct {
				DBHealthy   *bool  `json:"db_healthy"`
				CoreHealthy *bool  `json:"core_healthy"`
				CoreType    string `json:"core_type"`
			} `json:"health"`
		} `json:"value"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return err
	}
	if wire.Value.Health.DBHealthy == nil || wire.Value.Health.CoreHealthy == nil || !supportedManagementCore(wire.Value.Health.CoreType) {
		return errors.New("incomplete management health")
	}
	return nil
}

func supportedManagementCore(coreType string) bool {
	return coreType == "xray" || coreType == singbox.Type
}

func (p *NodeSnapshotPoller) saveManagement(ctx context.Context, nodeID string, observation NodeObservation) error {
	if p.management == nil {
		return nil
	}
	section := observation.ManagementHealth
	if section == nil || section.Error != nil || section.Value.NodeID != nodeID || section.Value.ObservedAt.IsZero() || section.Value.ObservedAt.After(time.Now()) || !section.Value.Health.DBHealthy || !supportedManagementCore(section.Value.Health.CoreType) {
		return p.management.InvalidateManagementHealth(ctx, nodeID)
	}
	state := NodeSnapshotStateNotReady
	if section.Value.Health.CoreHealthy {
		state = NodeSnapshotStateReady
	}
	return p.management.UpsertLatest(ctx, NodeSnapshot{NodeID: nodeID, State: state, ObservedAt: section.Value.ObservedAt})
}
