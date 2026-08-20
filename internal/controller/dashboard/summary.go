// Package dashboard contains the PM09 dashboard read-side contracts.
package dashboard

import (
	"context"
	"time"
)

// State is the trusted aggregate state exposed by the dashboard summary.
type State string

const (
	// StateReady means the trusted persisted snapshot aggregate is ready.
	StateReady State = "ready"
	// StateNotReady means the trusted aggregate contains a real not-ready node
	// state, such as an offline node.
	StateNotReady State = "not_ready"
)

// SourceKind identifies the trusted source used to build a dashboard summary.
type SourceKind string

const (
	// SourceKindPersistedNodeSnapshots is the only source kind in this
	// contract. It identifies a persisted node-snapshot read model.
	SourceKindPersistedNodeSnapshots SourceKind = "persisted_node_snapshots"
)

// Source carries the provenance and conservative freshness timestamp for a
// summary aggregate.
type Source struct {
	Kind       SourceKind `json:"kind"`
	ObservedAt time.Time  `json:"observed_at"`
}

// Summary is the minimal dashboard read-side DTO. It deliberately contains no
// node, task, traffic, certificate, slot, client, or quota statistics.
type Summary struct {
	State       State     `json:"state"`
	GeneratedAt time.Time `json:"generated_at"`
	Source      Source    `json:"source"`
}

// SummaryReader is the PM09 read-model seam consumed by the HTTP adapter. A
// concrete provider/read model is supplied by a later composition change.
type SummaryReader interface {
	GetDashboardSummary(context.Context) (Summary, error)
}
