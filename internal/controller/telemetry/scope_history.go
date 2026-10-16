//go:build linux

package telemetry

import (
	"fmt"
	"time"

	"github.com/wcyws/xui/internal/controller/nodes"
)

// ScopeSampleView exposes only original directional rows, never raw errors or
// unrelated sections. Nil rows and successful empty rows remain distinct.
type ScopeSampleView struct {
	SampleID   string                             `json:"sample_id"`
	ReceivedAt time.Time                          `json:"received_at"`
	Source     *string                            `json:"source"`
	State      string                             `json:"state"`
	Rows       []nodes.ObservedDirectionalTraffic `json:"rows"`
}

func ProjectScopeSample(sample TrafficSample, scope string) (ScopeSampleView, error) {
	o, err := ParseNodeSnapshot(sample.Raw)
	if err != nil {
		return ScopeSampleView{}, fmt.Errorf("parse scope history observation: %w", err)
	}
	if err := observationTargetMatches(sample.NodeID, o); err != nil {
		return ScopeSampleView{}, err
	}
	v := ScopeSampleView{SampleID: signed(sample.SampleID), ReceivedAt: sample.ReceivedAt.UTC()}
	t := o.Traffic.Value
	if o.Traffic.Error != nil {
		v.State = "traffic_error"
		return v, nil
	}
	if t.NodeID == "" || t.Source != "persisted_node_counters" {
		v.State = "source_mismatch"
		return v, nil
	}
	switch scope {
	case "client":
		v.Rows = projectDirections(t.Clients)
	case "inbound":
		v.Rows = projectDirections(t.Inbounds)
	case "outbound":
		v.Rows = projectDirections(t.Outbounds)
	default:
		return ScopeSampleView{}, fmt.Errorf("unknown scope history type")
	}
	v.Source = &t.Source
	v.State = "available"
	if v.Rows == nil {
		v.State = "scope_unavailable"
	}
	// The existing mapper preserves integers and order; this endpoint emits UTC.
	for i := range v.Rows {
		v.Rows[i].UpdatedAt = v.Rows[i].UpdatedAt.UTC()
	}
	return v, nil
}
