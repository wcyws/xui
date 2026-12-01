//go:build linux

package telemetry

import (
	"context"
	"fmt"
	"time"
)

// SavedNodeObservation retains the original command bytes and the center's
// receive time. It is independent of readiness and contribution accounting.
type SavedNodeObservation struct {
	NodeID     string
	ReceivedAt time.Time
	Raw        []byte
}

type ObservationWriter interface {
	UpsertObservation(context.Context, SavedNodeObservation) error
}

type SavedObservationReader interface {
	GetObservation(context.Context, string) (*SavedNodeObservation, error)
}

func observationTargetMatches(target string, o NodeObservation) error {
	if o.Traffic.Error == nil && o.Traffic.Value.NodeID != "" && o.Traffic.Value.NodeID != target {
		return fmt.Errorf("complete observation traffic target mismatch")
	}
	if c := o.RuntimeConfirmation; c != nil && c.Error == nil && c.Value.NodeID != "" && c.Value.NodeID != target {
		return fmt.Errorf("complete observation runtime confirmation target mismatch")
	}
	if c := o.NodeACycle; c != nil && c.Error == nil && c.Value.NodeID != target {
		return fmt.Errorf("complete observation Node A cycle target mismatch")
	}
	if c := o.XrayOnline; c != nil && c.Error == nil && c.Value.NodeID != target {
		return fmt.Errorf("complete observation Xray online target mismatch")
	}
	if s := o.SingBoxInstanceTraffic; s != nil && s.Error == nil && s.Value.NodeID != target {
		return fmt.Errorf("complete observation sing-box instance traffic target mismatch")
	}
	return nil
}
