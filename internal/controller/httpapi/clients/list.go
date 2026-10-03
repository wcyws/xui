package clients

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/wcyws/xui/internal/contracts/result"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

// ClientListReader is the bodyless global-list service seam.
type ClientListReader interface {
	ListClients(context.Context, domainclients.ClientFilter) ([]domainclients.GlobalClient, error)
}

type ListHandler struct{ reader ClientListReader }

func NewListHandler(reader ClientListReader) *ListHandler {
	return &ListHandler{reader: reader}
}

func (h *ListHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleListClients(w, r)
}

func (h *ListHandler) HandleListClients(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	items, readErr := h.reader.ListClients(ctx, domainclients.ClientFilter{})
	if readErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]clientResponse](readErr))
		return joinErrors(readErr, writeErr)
	}
	data := make([]clientResponse, 0, len(items))
	for _, item := range items {
		data = append(data, clientResponseFromDomain(item))
	}
	slog.DebugContext(ctx, "API_CLIENT_LIST")
	return common.WriteAPIResultContext(w, ctx, result.Ok(data))
}
