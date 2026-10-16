package dashboard

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

type NodeTrafficHistoryQuery struct {
	From, To time.Time
	Limit    int
	Cursor   string
}
type NodeTrafficHistory struct {
	NodeID     string                        `json:"node_id"`
	From       time.Time                     `json:"from"`
	To         time.Time                     `json:"to"`
	ReadAt     time.Time                     `json:"read_at"`
	Items      []telemetry.TrafficSampleView `json:"items"`
	NextCursor *string                       `json:"next_cursor"`
}
type historyCursor struct {
	Version int       `json:"version"`
	Node    string    `json:"node"`
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Upper   int64     `json:"upper"`
	At      time.Time `json:"at"`
	ID      int64     `json:"id"`
}
type NodeTrafficHistoryReader struct {
	nodes   nodes.DetailNodeReader
	history telemetry.TrafficHistoryReader
	project func(telemetry.TrafficSample) (telemetry.TrafficSampleView, error)
}

func NewNodeTrafficHistoryReader(n nodes.DetailNodeReader, h telemetry.TrafficHistoryReader, project func(telemetry.TrafficSample) (telemetry.TrafficSampleView, error)) *NodeTrafficHistoryReader {
	return &NodeTrafficHistoryReader{nodes: n, history: h, project: project}
}
func invalidHistoryQuery() error {
	return derrors.New(derrors.CodeInvalid, "invalid traffic history range or cursor")
}
func (r *NodeTrafficHistoryReader) GetNodeTrafficHistory(ctx context.Context, id string, q NodeTrafficHistoryQuery) (NodeTrafficHistory, error) {
	if q.From.IsZero() || q.To.IsZero() || !q.From.Before(q.To) || q.Limit < 1 || q.Limit > 500 {
		return NodeTrafficHistory{}, invalidHistoryQuery()
	}
	query := telemetry.TrafficRange{From: q.From.UTC(), To: q.To.UTC(), Limit: q.Limit}
	if q.Cursor != "" {
		var c historyCursor
		raw, err := base64.RawURLEncoding.DecodeString(q.Cursor)
		if err != nil || json.Unmarshal(raw, &c) != nil || c.Version != 1 || c.Node != id || !c.From.Equal(q.From) || !c.To.Equal(q.To) || c.Upper < 1 || c.ID < 1 || c.ID > c.Upper || c.At.Before(q.From) || !c.At.Before(q.To) {
			return NodeTrafficHistory{}, invalidHistoryQuery()
		}
		query.UpperID = &c.Upper
		query.After = &telemetry.TrafficPosition{ReceivedAt: c.At, SampleID: c.ID}
	}
	if r == nil || r.nodes == nil || r.history == nil || r.project == nil {
		return NodeTrafficHistory{}, derrors.Unavailable("node traffic history unavailable", "dashboard.GetNodeTrafficHistory")
	}
	if _, err := r.nodes.Get(ctx, id); err != nil {
		return NodeTrafficHistory{}, err
	}
	page, err := r.history.QueryTraffic(ctx, id, query)
	if err != nil {
		return NodeTrafficHistory{}, err
	}
	out := NodeTrafficHistory{NodeID: id, From: query.From, To: query.To, Items: []telemetry.TrafficSampleView{}}
	for _, s := range page.Samples {
		v, err := r.project(s)
		if err != nil {
			return NodeTrafficHistory{}, err
		}
		out.Items = append(out.Items, v)
	}
	if page.Next != nil {
		raw, err := json.Marshal(historyCursor{Version: 1, Node: id, From: query.From, To: query.To, Upper: page.UpperID, At: page.Next.ReceivedAt, ID: page.Next.SampleID})
		if err != nil {
			return NodeTrafficHistory{}, err
		}
		cursor := base64.RawURLEncoding.EncodeToString(raw)
		out.NextCursor = &cursor
	}
	out.ReadAt = time.Now().UTC()
	return out, nil
}
