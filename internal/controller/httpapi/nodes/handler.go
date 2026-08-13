// Package nodes contains the PM02 Node HTTP adapters.
package nodes

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

const (
	eventNodeCreate = "API_NODE_CREATE"
	operationCreate = "httpapi.nodes.HandleCreateNode"
)

// NodeCreator is the narrow C03-F01 seam consumed by this handler. The HTTP
// adapter does not know about repositories, databases, transactions, or Node
// persistence details.
type NodeCreator interface {
	CreateNode(context.Context, domainnodes.CreateNodeInput) (domainnodes.Node, error)
}

// CreateNodeRequest is the complete HTTP body contract for C02-F09. The
// service owns identity and timestamps; neither is accepted as request data.
type CreateNodeRequest struct {
	Alias      string `json:"alias"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Credential string `json:"credential"`
}

// Handler serves the Node create endpoint owned by this package. Its
// dependency is caller-owned and remains at the existing C03-F01 seam.
type Handler struct {
	creator NodeCreator
}

// NewCreateHandler binds the existing C03-F01 Node creator. It does not open a
// database, create a repository, or register a route.
func NewCreateHandler(creator NodeCreator) *Handler {
	return &Handler{creator: creator}
}

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe creator or response-writer failures should invoke
// HandleCreateNode directly; ServeHTTP has no error return in the net/http
// contract.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleCreateNode(w, r)
}

// HandleCreateNode implements C02-F09. It decodes the four request fields
// through the shared C02 decoder, translates them into the existing C03-F01
// logical input, and passes the exact request context to CreateNode once. The
// service owns validation, persistence, and the returned Node; this adapter
// does not inspect path/query values or duplicate service logic. Decode,
// creator, and writer failures remain observable, with errors.Join preserving
// both causes when a response write also fails.
func (h *Handler) HandleCreateNode(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("node HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("node HTTP request is unavailable")
	}

	ctx := r.Context()
	if h == nil || isNilLike(h.creator) {
		dependencyErr := nodeCreateHandlerError()
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	var request CreateNodeRequest
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	created, createErr := h.creator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias:      request.Alias,
		Host:       request.Host,
		Port:       request.Port,
		Credential: request.Credential,
	})
	if createErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.Node](createErr))
		return joinErrors(createErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(created))
}

func nodeCreateHandlerError() error {
	return derrors.New(derrors.CodeUnavailable, "node create HTTP handler is unavailable").
		WithOp(operationCreate).
		WithContext(
			"event", eventNodeCreate,
			"phase", "dependencies",
		)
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

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
