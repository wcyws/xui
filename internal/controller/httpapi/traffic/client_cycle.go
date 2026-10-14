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

type ClientCycleReader interface {
	GetClientCycle(context.Context, string) (domain.ClientCycleView, error)
}
type ClientCycleHandler struct{ reader ClientCycleReader }

func NewClientCycleHandler(reader ClientCycleReader) *ClientCycleHandler {
	return &ClientCycleHandler{reader: reader}
}
func (h *ClientCycleHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetClientCycle(w, r)
}
func (h *ClientCycleHandler) HandleGetClientCycle(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	failure := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, ctx, result.Err[domain.ClientCycleView](err)))
	}
	id := r.PathValue("id")
	if id == "" {
		return failure(derrors.Invalid("client id is required", "httpapi.traffic.HandleGetClientCycle"))
	}
	if h == nil || h.reader == nil {
		return failure(derrors.Unavailable("client cycle reader is unavailable", "httpapi.traffic.HandleGetClientCycle"))
	}
	data, err := h.reader.GetClientCycle(ctx, id)
	slog.DebugContext(ctx, "API_TRAFFIC_CLIENT_CYCLE_GET", "client_id", id, "success", err == nil)
	if err != nil {
		return failure(err)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(data))
}
