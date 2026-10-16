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

type NodeResourceHistoryQuery struct {
	From, To time.Time
	Limit    int
	Cursor   string
}
type NodeResourceHistory struct {
	Resource   string                         `json:"resource"`
	NodeID     string                         `json:"node_id"`
	From       time.Time                      `json:"from"`
	To         time.Time                      `json:"to"`
	ReadAt     time.Time                      `json:"read_at"`
	Items      []telemetry.ResourceSampleView `json:"items"`
	NextCursor *string                        `json:"next_cursor"`
}
type resourceHistoryCursor struct {
	Resource string    `json:"resource"`
	Version  int       `json:"version"`
	Node     string    `json:"node"`
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
	Upper    int64     `json:"upper"`
	At       time.Time `json:"at"`
	ID       int64     `json:"id"`
}
type NodeResourceHistoryReader struct {
	nodes   nodes.DetailNodeReader
	history telemetry.TrafficHistoryReader
	project func(telemetry.TrafficSample, string) (telemetry.ResourceSampleView, error)
}

func NewNodeResourceHistoryReader(n nodes.DetailNodeReader, h telemetry.TrafficHistoryReader, project func(telemetry.TrafficSample, string) (telemetry.ResourceSampleView, error)) *NodeResourceHistoryReader {
	return &NodeResourceHistoryReader{nodes: n, history: h, project: project}
}
func invalidResourceHistoryQuery() error {
	return derrors.New(derrors.CodeInvalid, "invalid resource history range or cursor")
}
func (r *NodeResourceHistoryReader) GetSystemHistory(ctx context.Context, id string, q NodeResourceHistoryQuery) (NodeResourceHistory, error) {
	return r.get(ctx, id, "system", q)
}
func (r *NodeResourceHistoryReader) GetXrayHistory(ctx context.Context, id string, q NodeResourceHistoryQuery) (NodeResourceHistory, error) {
	return r.get(ctx, id, "xray", q)
}
func (r *NodeResourceHistoryReader) GetXrayOnlineHistory(ctx context.Context, id string, q NodeResourceHistoryQuery) (NodeResourceHistory, error) {
	return r.get(ctx, id, "xray_online", q)
}
func (r *NodeResourceHistoryReader) get(ctx context.Context, id, resource string, q NodeResourceHistoryQuery) (NodeResourceHistory, error) {
	if !q.From.Before(q.To) || q.Limit < 1 || q.Limit > 500 {
		return NodeResourceHistory{}, invalidResourceHistoryQuery()
	}
	query := telemetry.TrafficRange{From: q.From.UTC(), To: q.To.UTC(), Limit: q.Limit}
	if q.Cursor != "" {
		var c resourceHistoryCursor
		raw, err := base64.RawURLEncoding.DecodeString(q.Cursor)
		if err != nil || json.Unmarshal(raw, &c) != nil || c.Version != 2 || c.Resource != resource || c.Node != id || !c.From.Equal(q.From) || !c.To.Equal(q.To) || c.Upper < 1 || c.ID < 1 || c.ID > c.Upper || c.At.Before(q.From) || !c.At.Before(q.To) {
			return NodeResourceHistory{}, invalidResourceHistoryQuery()
		}
		query.UpperID = &c.Upper
		query.After = &telemetry.TrafficPosition{ReceivedAt: c.At, SampleID: c.ID}
	}
	if r == nil || r.nodes == nil || r.history == nil || r.project == nil {
		return NodeResourceHistory{}, derrors.Unavailable("node resource history unavailable", "dashboard.GetNodeResourceHistory")
	}
	if _, err := r.nodes.Get(ctx, id); err != nil {
		return NodeResourceHistory{}, err
	}
	page, err := r.history.QueryTraffic(ctx, id, query)
	if err != nil {
		return NodeResourceHistory{}, err
	}
	out := NodeResourceHistory{NodeID: id, Resource: resource, From: query.From, To: query.To, Items: []telemetry.ResourceSampleView{}}
	for _, s := range page.Samples {
		v, err := r.project(s, resource)
		if err != nil {
			return NodeResourceHistory{}, err
		}
		out.Items = append(out.Items, v)
	}
	if page.Next != nil {
		raw, err := json.Marshal(resourceHistoryCursor{Version: 2, Resource: resource, Node: id, From: query.From, To: query.To, Upper: page.UpperID, At: page.Next.ReceivedAt, ID: page.Next.SampleID})
		if err != nil {
			return NodeResourceHistory{}, err
		}
		cursor := base64.RawURLEncoding.EncodeToString(raw)
		out.NextCursor = &cursor
	}
	out.ReadAt = time.Now().UTC()
	return out, nil
}
