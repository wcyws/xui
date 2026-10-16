package dashboard

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/traffic"
)

type ClientTrafficHistoryQuery struct {
	From, To time.Time
	Limit    int
	Cursor   string
}
type ClientTrafficHistoryItem struct {
	EventID         string    `json:"event_id"`
	ClientID        string    `json:"client_id"`
	NodeID          string    `json:"node_id"`
	UplinkDelta     string    `json:"uplink_delta"`
	DownlinkDelta   string    `json:"downlink_delta"`
	Source          string    `json:"source"`
	SourceUpdatedAt time.Time `json:"source_updated_at"`
	ReceivedAt      time.Time `json:"received_at"`
}
type ClientTrafficHistory struct {
	From               time.Time                  `json:"from"`
	To                 time.Time                  `json:"to"`
	HistoryMigrationAt time.Time                  `json:"history_migration_at"`
	ReadAt             time.Time                  `json:"read_at"`
	Items              []ClientTrafficHistoryItem `json:"items"`
	NextCursor         *string                    `json:"next_cursor"`
}
type clientHistoryCursor struct {
	Kind    string    `json:"kind"`
	Version int       `json:"version"`
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Upper   int64     `json:"upper"`
	At      time.Time `json:"at"`
	ID      int64     `json:"id"`
}

const clientHistoryKind = "client-contribution-history"

type ClientTrafficHistoryReader struct {
	history traffic.ClientContributionHistoryProvider
}

func NewClientTrafficHistoryReader(h traffic.ClientContributionHistoryProvider) *ClientTrafficHistoryReader {
	return &ClientTrafficHistoryReader{history: h}
}
func invalidClientHistoryQuery() error {
	return derrors.New(derrors.CodeInvalid, "invalid client traffic history range or cursor")
}
func (r *ClientTrafficHistoryReader) GetClientTrafficHistory(ctx context.Context, q ClientTrafficHistoryQuery) (ClientTrafficHistory, error) {
	if !q.From.Before(q.To) || q.Limit < 1 || q.Limit > 500 {
		return ClientTrafficHistory{}, invalidClientHistoryQuery()
	}
	query := traffic.ClientContributionHistoryRange{From: q.From.UTC(), To: q.To.UTC(), Limit: q.Limit}
	if q.Cursor != "" {
		var c clientHistoryCursor
		raw, err := base64.RawURLEncoding.DecodeString(q.Cursor)
		if err != nil || json.Unmarshal(raw, &c) != nil || c.Kind != clientHistoryKind || c.Version != 1 || !c.From.Equal(q.From) || !c.To.Equal(q.To) || c.Upper < 1 || c.ID < 1 || c.ID > c.Upper || c.At.Before(q.From) || !c.At.Before(q.To) {
			return ClientTrafficHistory{}, invalidClientHistoryQuery()
		}
		query.UpperID = &c.Upper
		query.After = &traffic.ClientContributionHistoryPosition{ReceivedAt: c.At, EventID: c.ID}
	}
	if r == nil || r.history == nil {
		return ClientTrafficHistory{}, derrors.Unavailable("client traffic history unavailable", "dashboard.GetClientTrafficHistory")
	}
	page, err := r.history.QueryClientContributionHistory(ctx, query)
	if err != nil {
		return ClientTrafficHistory{}, err
	}
	out := ClientTrafficHistory{From: query.From, To: query.To, HistoryMigrationAt: page.HistoryMigrationAt, Items: []ClientTrafficHistoryItem{}}
	for _, e := range page.Events {
		out.Items = append(out.Items, ClientTrafficHistoryItem{
			EventID: strconv.FormatInt(e.EventID, 10), ClientID: e.ClientID, NodeID: e.NodeID,
			UplinkDelta: strconv.FormatInt(e.UplinkDelta, 10), DownlinkDelta: strconv.FormatInt(e.DownlinkDelta, 10),
			Source: e.Source, SourceUpdatedAt: e.SourceUpdatedAt, ReceivedAt: e.ReceivedAt,
		})
	}
	if page.Next != nil {
		raw, err := json.Marshal(clientHistoryCursor{Kind: clientHistoryKind, Version: 1, From: query.From, To: query.To, Upper: page.UpperID, At: page.Next.ReceivedAt, ID: page.Next.EventID})
		if err != nil {
			return ClientTrafficHistory{}, err
		}
		cursor := base64.RawURLEncoding.EncodeToString(raw)
		out.NextCursor = &cursor
	}
	out.ReadAt = time.Now().UTC()
	return out, nil
}
