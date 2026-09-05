// Package clients contains the PM04 client HTTP adapter.
package clients

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/wcyws/xui/internal/contracts/result"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

// ClientReader is the narrow C09-F11 service seam consumed by this handler.
// The HTTP adapter does not know about repositories, databases, or persistence.
type ClientReader interface {
	GetClient(context.Context, string) (domainclients.GlobalClient, error)
}

// Handler serves the client HTTP endpoint. Its dependency is caller-owned and
// the handler does not construct a repository or database.
type Handler struct {
	reader ClientReader
}

// NewHandler binds the existing C09-F11 client reader without registering a
// route or constructing any process dependency.
func NewHandler(reader ClientReader) *Handler {
	return &Handler{reader: reader}
}

// ServeHTTP makes Handler usable by net/http. Callers that need to observe
// service or response-writer failures should invoke HandleGetClient directly.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetClient(w, r)
}

// HandleGetClient implements C02-F27 for the bodyless GET
// /api/v1/clients/{id} route. It reads the exact Go path value, passes the
// request context and ID to C09-F11 exactly once, and writes every GlobalClient
// field through the common response envelope. Provider and writer failures
// remain observable, including when both occur.
func (h *Handler) HandleGetClient(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	clientID := r.PathValue("id")
	client, readErr := h.reader.GetClient(ctx, clientID)
	if readErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[clientResponse](readErr))
		return joinErrors(readErr, writeErr)
	}

	return common.WriteAPIResultContext(w, ctx, result.Ok(clientResponseFromDomain(client)))
}

type clientResponse struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Email                string    `json:"email"`
	VLESSUUID            string    `json:"vless_uuid"`
	HY2Auth              string    `json:"hy2_auth"`
	XrayUserStatIdentity string    `json:"xray_user_stat_identity"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func clientResponseFromDomain(input domainclients.GlobalClient) clientResponse {
	return clientResponse{
		ID:                   input.ID,
		Name:                 input.Name,
		Email:                input.Email,
		VLESSUUID:            input.VLESSUUID,
		HY2Auth:              input.HY2Auth,
		XrayUserStatIdentity: input.XrayUserStatIdentity,
		CreatedAt:            input.CreatedAt,
		UpdatedAt:            input.UpdatedAt,
	}
}

func joinErrors(primary, secondary error) error {
	switch {
	case primary == nil:
		return secondary
	case secondary == nil:
		return primary
	default:
		return errors.Join(primary, secondary)
	}
}
