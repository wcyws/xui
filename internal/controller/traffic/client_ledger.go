// Package traffic owns Controller-side traffic ledger read results.
package traffic

import "time"

// ClientLedger is the committed center-side B ledger for one Client. It only
// reports persisted usage and per-Node contribution watermarks; it does not
// include policy, eligibility, synchronization, or execution state.
type ClientLedger struct {
	ClientID   string
	Usage      *ClientLedgerUsage
	Watermarks []ClientLedgerWatermark
}

// ClientLedgerUsage is the persisted global lifetime and current B-cycle
// usage row. A nil pointer means that no usage row exists.
type ClientLedgerUsage struct {
	LifetimeUplink   int64
	LifetimeDownlink int64
	CycleUplink      int64
	CycleDownlink    int64
	ReceivedAt       time.Time
}

// ClientLedgerWatermark is one persisted per-Node lifetime high-water mark
// and its source provenance. The values are already committed to the center
// ledger; they are not a Node B-cycle allocation.
type ClientLedgerWatermark struct {
	NodeID                string
	UplinkHighWatermark   int64
	DownlinkHighWatermark int64
	Source                string
	SourceUpdatedAt       time.Time
	ReceivedAt            time.Time
}
