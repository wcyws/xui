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

type NodeScopeHistoryQuery struct {
	Scope    string
	From, To time.Time
	Limit    int
	Cursor   string
}
type NodeScopeHistory struct {
	Scope      string                      `json:"scope"`
	NodeID     string                      `json:"node_id"`
	From       time.Time                   `json:"from"`
	To         time.Time                   `json:"to"`
	ReadAt     time.Time                   `json:"read_at"`
	Items      []telemetry.ScopeSampleView `json:"items"`
	NextCursor *string                     `json:"next_cursor"`
}
type scopeHistoryCursor struct {
	Scope   string    `json:"scope"`
	Version int       `json:"version"`
	Node    string    `json:"node"`
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Upper   int64     `json:"upper"`
	At      time.Time `json:"at"`
	ID      int64     `json:"id"`
}
type NodeScopeHistoryReader struct {
	nodes   nodes.DetailNodeReader
	history telemetry.TrafficHistoryReader
	project func(telemetry.TrafficSample, string) (telemetry.ScopeSampleView, error)
}

func NewNodeScopeHistoryReader(n nodes.DetailNodeReader, h telemetry.TrafficHistoryReader, project func(telemetry.TrafficSample, string) (telemetry.ScopeSampleView, error)) *NodeScopeHistoryReader {
	return &NodeScopeHistoryReader{nodes: n, history: h, project: project}
}
func invalidScopeHistoryQuery() error {
	return derrors.New(derrors.CodeInvalid, "invalid scope history range or cursor")
}
func (r *NodeScopeHistoryReader) GetNodeScopeHistory(ctx context.Context, id string, q NodeScopeHistoryQuery) (NodeScopeHistory, error) {
	scope := q.Scope
	if (scope != "client" && scope != "inbound" && scope != "outbound") || !q.From.Before(q.To) || q.Limit < 1 || q.Limit > 500 {
		return NodeScopeHistory{}, invalidScopeHistoryQuery()
	}
	query := telemetry.TrafficRange{From: q.From.UTC(), To: q.To.UTC(), Limit: q.Limit}
	if q.Cursor != "" {
		var c scopeHistoryCursor
		raw, err := base64.RawURLEncoding.DecodeString(q.Cursor)
		if err != nil || json.Unmarshal(raw, &c) != nil || c.Version != 3 || c.Scope != scope || c.Node != id || !c.From.Equal(q.From) || !c.To.Equal(q.To) || c.Upper < 1 || c.ID < 1 || c.ID > c.Upper || c.At.Before(q.From) || !c.At.Before(q.To) {
			return NodeScopeHistory{}, invalidScopeHistoryQuery()
		}
		query.UpperID = &c.Upper
		query.After = &telemetry.TrafficPosition{ReceivedAt: c.At, SampleID: c.ID}
	}
	if r == nil || r.nodes == nil || r.history == nil || r.project == nil {
		return NodeScopeHistory{}, derrors.Unavailable("node scope history unavailable", "dashboard.GetNodeScopeHistory")
	}
	if _, err := r.nodes.Get(ctx, id); err != nil {
		return NodeScopeHistory{}, err
	}
	page, err := r.history.QueryTraffic(ctx, id, query)
	if err != nil {
		return NodeScopeHistory{}, err
	}
	out := NodeScopeHistory{NodeID: id, Scope: scope, From: query.From, To: query.To, Items: []telemetry.ScopeSampleView{}}
	for _, s := range page.Samples {
		v, err := r.project(s, scope)
		if err != nil {
			return NodeScopeHistory{}, err
		}
		out.Items = append(out.Items, v)
	}
	if page.Next != nil {
		raw, err := json.Marshal(scopeHistoryCursor{Version: 3, Scope: scope, Node: id, From: query.From, To: query.To, Upper: page.UpperID, At: page.Next.ReceivedAt, ID: page.Next.SampleID})
		if err != nil {
			return NodeScopeHistory{}, err
		}
		cursor := base64.RawURLEncoding.EncodeToString(raw)
		out.NextCursor = &cursor
	}
	out.ReadAt = time.Now().UTC()
	return out, nil
}
