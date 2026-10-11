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

type ClientObservationReader interface {
	GetClientObservation(context.Context, string) (domain.ClientObservation, error)
}
type ClientObservationHandler struct{ reader ClientObservationReader }

func NewClientObservationHandler(reader ClientObservationReader) *ClientObservationHandler {
	return &ClientObservationHandler{reader: reader}
}
func (h *ClientObservationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetClientObservation(w, r)
}
func (h *ClientObservationHandler) HandleGetClientObservation(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	failure := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, ctx, result.Err[domain.ClientObservation](err)))
	}
	id := r.PathValue("id")
	if id == "" {
		return failure(derrors.Invalid("client id is required", "httpapi.traffic.HandleGetClientObservation"))
	}
	if h == nil || h.reader == nil {
		return failure(derrors.Unavailable("client observation reader is unavailable", "httpapi.traffic.HandleGetClientObservation"))
	}
	data, err := h.reader.GetClientObservation(ctx, id)
	slog.DebugContext(ctx, "API_TRAFFIC_CLIENT_OBSERVATION_GET", "client_id", id, "success", err == nil)
	if err != nil {
		return failure(err)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(data))
}
