package export

import (
	"context"
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domain "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type AllClientsExporter interface {
	ExportAllClients(context.Context, domain.ExportAllClientsRequest) (domain.ExportAllClientsResult, error)
}
type AllClientsHandler struct{ service AllClientsExporter }

func NewAllClientsHandler(service AllClientsExporter) *AllClientsHandler {
	return &AllClientsHandler{service}
}
func (h *AllClientsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleExportAllClients(w, r)
}
func (h *AllClientsHandler) HandleExportAllClients(w http.ResponseWriter, r *http.Request) error {
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.ExportAllClientsResult](err)))
	}
	var request domain.ExportAllClientsRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return fail(err)
	}
	if h.service == nil {
		return fail(derrors.Unavailable("All Clients export unavailable", "HandleExportAllClients"))
	}
	value, err := h.service.ExportAllClients(r.Context(), request)
	if err != nil {
		return fail(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(value))
}
