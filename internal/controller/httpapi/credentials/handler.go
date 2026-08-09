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
	eventCredentialGet  = "API_CREDENTIAL_GET"
	eventCredentialList = "API_CREDENTIAL_LIST"
	operationGet        = "httpapi.credentials.HandleGetCredential"
	operationList       = "httpapi.credentials.HandleListCredentials"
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

// Handler serves the credential HTTP endpoints owned by this package. The
// current slices expose C02-F71 and C02-F73 through their respective
// constructors and methods. Dependencies are caller-owned and checked at
// request time so nil and typed-nil values cannot panic the transport
// boundary.
type Handler struct {
	reader     CredentialReader
	listReader CredentialListReader
	serveList  bool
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

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe reader or response-writer failures should invoke the
// matching Handle method directly; ServeHTTP has no error return in the
// net/http contract.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
