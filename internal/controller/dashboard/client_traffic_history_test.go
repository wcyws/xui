package dashboard_test

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	d "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/traffic"
)

type historyProvider func(context.Context, traffic.ClientContributionHistoryRange) (traffic.ClientContributionHistoryPage, error)

func (f historyProvider) QueryClientContributionHistory(c context.Context, q traffic.ClientContributionHistoryRange) (traffic.ClientContributionHistoryPage, error) {
	return f(c, q)
}
func TestClientHistoryCursorKindRangeAndExactProjection(t *testing.T) {
	at := time.Date(2026, 10, 16, 0, 0, 0, 123456789, time.UTC)
	ctx := context.Background()
	query := d.ClientTrafficHistoryQuery{From: at, To: at.Add(time.Hour), Limit: 1}
	provider := historyProvider(func(_ context.Context, q traffic.ClientContributionHistoryRange) (traffic.ClientContributionHistoryPage, error) {
		if q.UpperID != nil && (*q.UpperID != 9007199254741009 || q.After.EventID != 9007199254741001 || !q.After.ReceivedAt.Equal(at)) {
			t.Fatal(q)
		}
		return traffic.ClientContributionHistoryPage{UpperID: 9007199254741009, HistoryMigrationAt: at, Next: &traffic.ClientContributionHistoryPosition{ReceivedAt: at, EventID: 9007199254741001}, Events: []traffic.ClientContributionEvent{{EventID: 9007199254741001, ClientID: "historical", NodeID: "absent", UplinkDelta: 9007199254741003, DownlinkDelta: 0, Source: "original", SourceUpdatedAt: at.Add(-time.Hour), ReceivedAt: at}}}, nil
	})
	reader := d.NewClientTrafficHistoryReader(provider)
	page, e := reader.GetClientTrafficHistory(ctx, query)
	if e != nil || page.Items[0].EventID != "9007199254741001" || page.Items[0].UplinkDelta != "9007199254741003" || page.Items[0].DownlinkDelta != "0" || page.NextCursor == nil {
		t.Fatal(page, e)
	}
	query.Cursor = *page.NextCursor
	query.From = at.In(time.FixedZone("offset", 8*3600))
	if _, e = reader.GetClientTrafficHistory(ctx, query); e != nil {
		t.Fatal(e)
	}
	foreign := base64.RawURLEncoding.EncodeToString([]byte(`{"version":1,"node":"node","from":"2026-10-16T00:00:00.123456789Z","to":"2026-10-16T01:00:00.123456789Z","upper":10,"at":"2026-10-16T00:00:00.123456789Z","id":1}`))
	for _, cursor := range []string{foreign, "broken"} {
		query.Cursor = cursor
		if _, e = reader.GetClientTrafficHistory(ctx, query); !errors.Is(e, derrors.ErrInvalid) {
			t.Fatal(e)
		}
	}
	query.Cursor = *page.NextCursor
	query.To = query.To.Add(time.Second)
	if _, e = reader.GetClientTrafficHistory(ctx, query); !errors.Is(e, derrors.ErrInvalid) {
		t.Fatal(e)
	}
	cause := errors.New("original query cause")
	query.Cursor = ""
	reader = d.NewClientTrafficHistoryReader(historyProvider(func(context.Context, traffic.ClientContributionHistoryRange) (traffic.ClientContributionHistoryPage, error) {
		return traffic.ClientContributionHistoryPage{}, cause
	}))
	if v, e := reader.GetClientTrafficHistory(ctx, query); !errors.Is(e, cause) || v.Items != nil {
		t.Fatal(v, e)
	}
}
