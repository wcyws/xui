// Package traffic owns Controller-side traffic contribution results.
package traffic

import "time"

// ContributionIngestResult reports one committed contribution-ledger write.
// It is the repository result for C23-F11's persistence slice, not the
// complete GlobalUsageUpdate or eligibility synchronization result.
type ContributionIngestResult struct {
	NodeID     string
	ReceivedAt time.Time
	Updates    []ClientContributionUpdate
}

// ClientContributionUpdate reports the positive lifetime contribution and
// the resulting global lifetime/current-cycle totals for one Client.
type ClientContributionUpdate struct {
	ClientID         string
	UplinkDelta      int64
	DownlinkDelta    int64
	LifetimeUplink   int64
	LifetimeDownlink int64
	CycleUplink      int64
	CycleDownlink    int64
}
