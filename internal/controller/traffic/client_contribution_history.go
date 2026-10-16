package traffic

import (
	"context"
	"time"
)

// ClientContributionHistoryTimeLayout keeps SQLite text ordering identical to
// UTC time ordering, including whole seconds and fractional seconds.
const ClientContributionHistoryTimeLayout = "2006-01-02T15:04:05.000000000Z"

type ClientContributionEvent struct {
	EventID                     int64
	NodeID, ClientID, Source    string
	UplinkDelta, DownlinkDelta  int64
	SourceUpdatedAt, ReceivedAt time.Time
}

type ClientContributionHistoryPosition struct {
	ReceivedAt time.Time
	EventID    int64
}

type ClientContributionHistoryRange struct {
	From, To time.Time
	Limit    int
	UpperID  *int64
	After    *ClientContributionHistoryPosition
}

type ClientContributionHistoryPage struct {
	Events             []ClientContributionEvent
	UpperID            int64
	Next               *ClientContributionHistoryPosition
	HistoryMigrationAt time.Time
}

type ClientContributionHistoryProvider interface {
	QueryClientContributionHistory(context.Context, ClientContributionHistoryRange) (ClientContributionHistoryPage, error)
}
