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
	eventCredentialGet = "API_CREDENTIAL_GET"
	operationGet       = "httpapi.credentials.HandleGetCredential"
)

// CredentialReader is the narrow C04-F08 seam consumed by this handler. The
// HTTP adapter does not know about repositories, databases, transactions, or
// credential persistence.
type CredentialReader interface {
	GetCredential(context.Context, string) (domaincredentials.CredentialView, error)
}

// Handler serves the credential HTTP endpoints owned by this package. The
// current slice exposes only C02-F73 through [Handler.HandleGetCredential].
// Dependencies are caller-owned and checked at request time so nil and
// typed-nil values cannot panic the transport boundary.
type Handler struct {
	reader CredentialReader
}

// NewHandler binds the existing C04-F08 credential reader. It does not open a
// database, create a repository, or register a route.
func NewHandler(reader CredentialReader) *Handler {
	return &Handler{reader: reader}
}

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe reader or response-writer failures should invoke
// [Handler.HandleGetCredential] directly; ServeHTTP has no error return in the
// net/http contract.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	if isNilResponseWriter(w) {
		return errors.New("credential HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("credential HTTP request is unavailable")
	}

	ctx := r.Context()
	credentialID := r.PathValue("id")
	if h == nil || isNilCredentialReader(h.reader) {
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
		writeErr := h.writeResult(w, ctx, result.Err[domaincredentials.CredentialView](readErr))
		return joinErrors(readErr, writeErr)
	}
	return h.writeResult(w, ctx, result.Ok(view))
}

func (h *Handler) writeResult(w http.ResponseWriter, ctx context.Context, value result.Result[domaincredentials.CredentialView]) error {
	return common.WriteAPIResultContext(w, ctx, value)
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

func isNilCredentialReader(reader CredentialReader) bool {
	if reader == nil {
		return true
	}
	value := reflect.ValueOf(reader)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func isNilResponseWriter(writer http.ResponseWriter) bool {
	if writer == nil {
		return true
	}
	value := reflect.ValueOf(writer)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
