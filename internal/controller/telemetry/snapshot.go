// Package telemetry provides Controller telemetry domain values.
package telemetry

import "time"

// NodeSnapshotState identifies the readiness state reported by one Node.
type NodeSnapshotState string

const (
	// NodeSnapshotStateReady means the Node reported ready.
	NodeSnapshotStateReady NodeSnapshotState = "ready"
	// NodeSnapshotStateNotReady means the Node reported not ready.
	NodeSnapshotStateNotReady NodeSnapshotState = "not_ready"
	// NodeSnapshotStateOffline means the Node reported offline.
	NodeSnapshotStateOffline NodeSnapshotState = "offline"
)

// NodeSnapshot is the minimal persisted observation used by the Controller's
// Dashboard readiness chain.
type NodeSnapshot struct {
	NodeID     string            `json:"node_id"`
	State      NodeSnapshotState `json:"state"`
	ObservedAt time.Time         `json:"observed_at"`
}
