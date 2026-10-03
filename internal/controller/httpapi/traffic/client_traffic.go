package traffic

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/traffic"
)

// ClientTrafficReader supplies identity-checked, committed center-side usage.
type ClientTrafficReader interface {
	GetClientTrafficAcrossNodes(context.Context, string) (domain.ClientLedger, error)
}

type ClientTrafficHandler struct{ reader ClientTrafficReader }

func NewClientTrafficHandler(reader ClientTrafficReader) *ClientTrafficHandler {
	return &ClientTrafficHandler{reader: reader}
}

func (h *ClientTrafficHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetClientTraffic(w, r)
}

func (h *ClientTrafficHandler) HandleGetClientTraffic(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	clientID := r.PathValue("id")
	ledger, err := h.reader.GetClientTrafficAcrossNodes(ctx, clientID)
	slog.DebugContext(ctx, "API_TRAFFIC_CLIENT_GET", "client_id", clientID, "success", err == nil)
	if err != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[clientTrafficResponse](err))
		if writeErr != nil {
			return errors.Join(err, writeErr)
		}
		return err
	}
	data := clientTrafficResponse{ClientID: ledger.ClientID, Watermarks: make([]clientTrafficWatermark, 0, len(ledger.Watermarks))}
	if u := ledger.Usage; u != nil {
		data.Usage = &clientTrafficUsage{u.LifetimeUplink, u.LifetimeDownlink, u.CycleUplink, u.CycleDownlink, u.ReceivedAt.UTC()}
	}
	for _, w := range ledger.Watermarks {
		data.Watermarks = append(data.Watermarks, clientTrafficWatermark{w.NodeID, w.UplinkHighWatermark, w.DownlinkHighWatermark, w.Source, w.SourceUpdatedAt.UTC(), w.ReceivedAt.UTC()})
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(data))
}

type clientTrafficResponse struct {
	ClientID   string                   `json:"client_id"`
	Usage      *clientTrafficUsage      `json:"usage"`
	Watermarks []clientTrafficWatermark `json:"watermarks"`
}
type clientTrafficUsage struct {
	LifetimeUplink   int64     `json:"lifetime_uplink"`
	LifetimeDownlink int64     `json:"lifetime_downlink"`
	CycleUplink      int64     `json:"cycle_uplink"`
	CycleDownlink    int64     `json:"cycle_downlink"`
	ReceivedAt       time.Time `json:"received_at"`
}
type clientTrafficWatermark struct {
	NodeID                string    `json:"node_id"`
	UplinkHighWatermark   int64     `json:"uplink_high_watermark"`
	DownlinkHighWatermark int64     `json:"downlink_high_watermark"`
	Source                string    `json:"source"`
	SourceUpdatedAt       time.Time `json:"source_updated_at"`
	ReceivedAt            time.Time `json:"received_at"`
}
