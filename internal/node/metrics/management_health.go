//go:build linux

package metrics

import (
	"context"
	"github.com/wcyws/xui/internal/contracts/command"
	"time"
)

// ManagementHealth preserves the independent canonical management observation.
type ManagementHealth struct {
	NodeID     string              `json:"node_id"`
	ObservedAt time.Time           `json:"observed_at"`
	Health     command.AgentHealth `json:"health"`
}

func ManagementHealthCollector(nodeID string, probe func(context.Context) (command.AgentHealth, error)) func(context.Context) (ManagementHealth, error) {
	return func(ctx context.Context) (ManagementHealth, error) {
		health, err := probe(ctx)
		return ManagementHealth{NodeID: nodeID, ObservedAt: time.Now().UTC(), Health: health}, err
	}
}
