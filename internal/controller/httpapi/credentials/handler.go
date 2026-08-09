// Package credentials contains the PM02 credential HTTP adapters.
package credentials

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

const (
	eventCredentialGet    = "API_CREDENTIAL_GET"
	eventCredentialList   = "API_CREDENTIAL_LIST"
	eventCredentialCreate = "API_CREDENTIAL_CREATE"
	operationGet          = "httpapi.credentials.HandleGetCredential"
	operationList         = "httpapi.credentials.HandleListCredentials"
	operationCreate       = "httpapi.credentials.HandleCreateCredential"
)

// CredentialReader is the narrow C04-F08 seam consumed by this handler. The
// HTTP adapter does not know about repositories, databases, transactions, or
// credential persistence.
type CredentialReader interface {
	GetCredential(context.Context, string) (domaincredentials.CredentialView, error)
}

// CredentialListReader is the narrow C04-F09 seam consumed by the list
// handler. The HTTP adapter receives only the masked view contract and does
// not know about repositories, databases, transactions, or persistence data.
type CredentialListReader interface {
	ListCredentials(context.Context) ([]domaincredentials.CredentialView, error)
}

// CredentialCreator is the narrow C04-F01 seam consumed by the create handler.
// The HTTP adapter translates only its request DTO into the existing logical
// service input and never receives persistence entities or secret projections.
type CredentialCreator interface {
	CreateCredential(context.Context, domaincredentials.CreateCredentialInput) (domaincredentials.CredentialView, error)
}

// CreateCredentialRequest is the complete HTTP body contract for C02-F72. The
// service owns identity and timestamps; neither is accepted as request data.
type CreateCredentialRequest struct {
	Name     string                           `json:"name"`
	Type     domaincredentials.CredentialKind `json:"type"`
	Username string                           `json:"username"`
	Secret   string                           `json:"secret"`
}

// Handler serves the credential HTTP endpoints owned by this package. The
// current slices expose C02-F71, C02-F72, and C02-F73 through their respective
// constructors and methods. Dependencies are caller-owned and checked at
// request time so nil and typed-nil values cannot panic the transport
// boundary.
type Handler struct {
	reader      CredentialReader
	listReader  CredentialListReader
	creator     CredentialCreator
	serveList   bool
	serveCreate bool
}

// NewHandler binds the existing C04-F08 credential reader. It does not open a
// database, create a repository, or register a route.
func NewHandler(reader CredentialReader) *Handler {
	return &Handler{reader: reader}
}

// NewListHandler binds the existing C04-F09 credential list reader. It does
// not open a database, create a repository, or register a route.
func NewListHandler(reader CredentialListReader) *Handler {
	return &Handler{listReader: reader, serveList: true}
}

// NewCreateHandler binds the existing C04-F01 credential creator. It does not
// open a database, create a repository, or register a route.
func NewCreateHandler(creator CredentialCreator) *Handler {
	return &Handler{creator: creator, serveCreate: true}
}

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe reader or response-writer failures should invoke the
// matching Handle method directly; ServeHTTP has no error return in the
// net/http contract.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h != nil && h.serveCreate {
		_ = h.HandleCreateCredential(w, r)
		return
	}
	if h != nil && h.serveList {
		_ = h.HandleListCredentials(w, r)
		return
	}
	_ = h.HandleGetCredential(w, r)
}

// HandleGetCredential implements C02-F73 for the bodyless canonical route
// GET /api/v1/credentials/{id}. The only logical input is the Go 1.25 native
// path value r.PathValue("id"); query parameters and request bodies are never
// inspected. A successful response is written through the shared PM00
// context-aware serializer, and a reader error is returned unchanged after
// its safe envelope is written. If both reader and writer fail, errors.Join
// preserves observability of both causes.
func (h *Handler) HandleGetCredential(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("credential HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("credential HTTP request is unavailable")
	}

	ctx := r.Context()
	credentialID := r.PathValue("id")
	if h == nil || isNilLike(h.reader) {
		dependencyErr := credentialHandlerError(
			derrors.CodeUnavailable,
			"credential HTTP handler is unavailable",
			"dependencies",
			credentialID,
		)
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaincredentials.CredentialView](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	view, readErr := h.reader.GetCredential(ctx, credentialID)
	if readErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaincredentials.CredentialView](readErr))
		return joinErrors(readErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(view))
}

// HandleListCredentials implements C02-F71 for the bodyless credential list
// request. The only logical input is the exact request context; request body,
// path, and query values are never inspected. A successful response is
// written through the shared PM00 context-aware serializer, and a list-reader
// error is returned unchanged after its safe envelope is written. If both the
// reader and writer fail, errors.Join preserves observability of both causes.
func (h *Handler) HandleListCredentials(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("credential HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("credential HTTP request is unavailable")
	}

	ctx := r.Context()
	if h == nil || isNilLike(h.listReader) {
		dependencyErr := credentialListHandlerError()
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]domaincredentials.CredentialView](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	views, readErr := h.listReader.ListCredentials(ctx)
	if readErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]domaincredentials.CredentialView](readErr))
		return joinErrors(readErr, writeErr)
	}
	if views == nil {
		views = make([]domaincredentials.CredentialView, 0)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(views))
}

// HandleCreateCredential implements C02-F72. It decodes exactly the four
// request fields through the shared PM00 decoder, translates that DTO into the
// existing C04-F01 logical input, and passes the exact request context to the
// creator once. The creator already owns validation and the non-secret view;
// this adapter does not inspect entities, call MaskCredential, or duplicate
// projection. Decode, creator, and writer failures remain observable, with
// errors.Join preserving both causes when a response write also fails.
func (h *Handler) HandleCreateCredential(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) {
		return errors.New("credential HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("credential HTTP request is unavailable")
	}

	ctx := r.Context()
	if h == nil || isNilLike(h.creator) {
		dependencyErr := credentialCreateHandlerError()
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaincredentials.CredentialView](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	var request CreateCredentialRequest
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaincredentials.CredentialView](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	view, createErr := h.creator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{
		Name:     request.Name,
		Type:     request.Type,
		Username: request.Username,
		Secret:   []byte(request.Secret),
	})
	if createErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaincredentials.CredentialView](createErr))
		return joinErrors(createErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(view))
}

func credentialHandlerError(code derrors.Code, message, phase, credentialID string) error {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", eventCredentialGet,
			"phase", phase,
			"credential_id", credentialID,
		)
}

func credentialListHandlerError() error {
	return derrors.New(derrors.CodeUnavailable, "credential list HTTP handler is unavailable").
		WithOp(operationList).
		WithContext(
			"event", eventCredentialList,
			"phase", "dependencies",
		)
}

func credentialCreateHandlerError() error {
	return derrors.New(derrors.CodeUnavailable, "credential create HTTP handler is unavailable").
		WithOp(operationCreate).
		WithContext(
			"event", eventCredentialCreate,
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
