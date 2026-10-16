//go:build linux

package telemetry

import (
	"context"
	"fmt"
	"time"

	"github.com/wcyws/xui/internal/controller/nodes"
)

// TrafficHistoryTimeLayout keeps SQLite ordering identical to UTC time ordering.
const TrafficHistoryTimeLayout = "2006-01-02T15:04:05.000000000Z"

type TrafficHistoryWriter interface {
	InsertTrafficSample(context.Context, SavedNodeObservation) error
}

type TrafficSample struct {
	SampleID int64
	SavedNodeObservation
}
type TrafficPosition struct {
	ReceivedAt time.Time
	SampleID   int64
}
type TrafficRange struct {
	From, To time.Time
	Limit    int
	UpperID  *int64
	After    *TrafficPosition
}
type TrafficPage struct {
	Samples []TrafficSample
	UpperID int64
	Next    *TrafficPosition
}
type TrafficHistoryReader interface {
	QueryTraffic(context.Context, string, TrafficRange) (TrafficPage, error)
}
type TrafficSampleView struct {
	SampleID   string                     `json:"sample_id"`
	ReceivedAt time.Time                  `json:"received_at"`
	Source     *string                    `json:"source"`
	State      string                     `json:"state"`
	Node       *nodes.ObservedNodeTraffic `json:"node"`
}

// ProjectTrafficSample reuses the complete parser and target checks before
// projecting only the node counter lane. No raw or arbitrary error escapes.
func ProjectTrafficSample(sample TrafficSample) (TrafficSampleView, error) {
	o, err := ParseNodeSnapshot(sample.Raw)
	if err != nil {
		return TrafficSampleView{}, fmt.Errorf("parse traffic history observation: %w", err)
	}
	if err := observationTargetMatches(sample.NodeID, o); err != nil {
		return TrafficSampleView{}, err
	}
	v := TrafficSampleView{SampleID: signed(sample.SampleID), ReceivedAt: sample.ReceivedAt.UTC()}
	t := o.Traffic.Value
	if o.Traffic.Error != nil {
		v.State = "traffic_error"
		return v, nil
	}
	if t.NodeID != sample.NodeID || t.Source != "persisted_node_counters" {
		v.State = "source_mismatch"
		return v, nil
	}
	v.Source = &t.Source
	if t.Node == nil {
		v.State = "node_missing"
		return v, nil
	}
	n := t.Node
	v.State = "available"
	v.Node = &nodes.ObservedNodeTraffic{InboundTotal: signed(n.InboundTotal), OutboundTotal: signed(n.OutboundTotal), CycleUsage: signed(n.CycleUsage), UpdatedAt: n.UpdatedAt.UTC()}
	return v, nil
}

// WithTrafficHistory adds an independent append stage to the shared poller.
func (p *NodeSnapshotPoller) WithTrafficHistory(writer TrafficHistoryWriter) *NodeSnapshotPoller {
	p.history = writer
	return p
}
