package export

import (
	"context"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domain "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"net/http"
)

type StaticExporter interface {
	ExportStaticSubscription(context.Context, domain.ExportRequest) (domain.ExportResult, error)
}
type Handler struct{ service StaticExporter }

func NewHandler(service StaticExporter) *Handler { return &Handler{service} }
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleExportSubscription(w, r)
}
func (h *Handler) HandleExportSubscription(w http.ResponseWriter, r *http.Request) error {
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.ExportResult](err)))
	}
	var request domain.ExportRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return fail(err)
	}
	if h.service == nil {
		return fail(derrors.Unavailable("Static export unavailable", "HandleExportSubscription"))
	}
	value, err := h.service.ExportStaticSubscription(r.Context(), request)
	if err != nil {
		return fail(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(value))
}
