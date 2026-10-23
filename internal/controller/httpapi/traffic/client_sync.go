package traffic

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/traffic"
)

type ClientSyncReader interface {
	GetClientSync(context.Context, string) (domain.ClientSyncView, error)
}
type ClientSyncHandler struct{ reader ClientSyncReader }

func NewClientSyncHandler(reader ClientSyncReader) *ClientSyncHandler {
	return &ClientSyncHandler{reader: reader}
}
func (h *ClientSyncHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetClientSync(w, r)
}
func (h *ClientSyncHandler) HandleGetClientSync(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	failure := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, ctx, result.Err[domain.ClientSyncView](err)))
	}
	id := r.PathValue("id")
	if id == "" {
		return failure(derrors.Invalid("client id is required", "httpapi.traffic.HandleGetClientSync"))
	}
	if h == nil || h.reader == nil {
		return failure(derrors.Unavailable("client synchronization reader is unavailable", "httpapi.traffic.HandleGetClientSync"))
	}
	data, err := h.reader.GetClientSync(ctx, id)
	slog.DebugContext(ctx, "API_TRAFFIC_CLIENT_SYNC_GET", "client_id", id, "success", err == nil)
	if err != nil {
		return failure(err)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(data))
}
