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

// ClientCreator is the narrow C09-F01 service seam consumed by this handler.
// The HTTP adapter passes the decoded GlobalClient through without owning
// validation, timestamps, repositories, or persistence.
type ClientCreator interface {
	CreateClient(context.Context, domainclients.GlobalClient) (domainclients.GlobalClient, error)
}

// CreateClientRequest is the complete HTTP body contract for C02-F26. The
// service/provider owns timestamps; they are not accepted as request data.
type CreateClientRequest struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Email                string `json:"email"`
	VLESSUUID            string `json:"vless_uuid"`
	HY2Auth              string `json:"hy2_auth"`
	XrayUserStatIdentity string `json:"xray_user_stat_identity"`
}

// Handler serves the client HTTP endpoint. Its dependency is caller-owned and
// the handler does not construct a repository or database.
type Handler struct {
	reader      ClientReader
	creator     ClientCreator
	serveCreate bool
}

// NewHandler binds the existing C09-F11 client reader without registering a
// route or constructing any process dependency.
func NewHandler(reader ClientReader) *Handler {
	return &Handler{reader: reader}
}

// NewCreateHandler binds the existing C09-F01 client creator without
// registering a route or constructing any process dependency.
func NewCreateHandler(creator ClientCreator) *Handler {
	return &Handler{creator: creator, serveCreate: true}
}

// ServeHTTP makes Handler usable by net/http. Callers that need to observe
// service or response-writer failures should invoke the matching Handle method
// directly.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h != nil && h.serveCreate {
		_ = h.HandleCreateClient(w, r)
		return
	}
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

// HandleCreateClient implements C02-F26 for POST /api/v1/clients. It decodes
// exactly the six request fields through the shared PM00 decoder, passes the
// exact request context and complete input to C09-F01 once, and writes all
// eight persisted GlobalClient fields through the common response envelope.
// Decode, creator, and writer failures remain observable, with errors.Join
// preserving both causes when a response write also fails.
func (h *Handler) HandleCreateClient(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var request CreateClientRequest
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[clientResponse](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	created, createErr := h.creator.CreateClient(ctx, domainclients.GlobalClient{
		ID:                   request.ID,
		Name:                 request.Name,
		Email:                request.Email,
		VLESSUUID:            request.VLESSUUID,
		HY2Auth:              request.HY2Auth,
		XrayUserStatIdentity: request.XrayUserStatIdentity,
	})
	if createErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[clientResponse](createErr))
		return joinErrors(createErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(clientResponseFromDomain(created)))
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
