package common

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/wcyws/xui/internal/contracts/result"
)

// envelope is the unified JSON response shape rendered by [WriteAPIResult] for
// BOTH success and failure. Keeping one shape means clients parse exactly one
// contract regardless of outcome:
//
//	{
//	  "ok": bool,
//	  "request_id": string,            // always present
//	  "data": T | null,                // present on success (omitempty on failure)
//	  "error": {"code","message","details"} | null  // present on failure (omitempty on success)
//	}
//
// ok is the canonical discriminator (true ⇒ data, false ⇒ error). request_id is
// always rendered so a client can correlate any response with logs.
type envelope struct {
	OK        bool      `json:"ok"`
	RequestID string    `json:"request_id"`
	Data      any       `json:"data,omitempty"`
	Error     *APIError `json:"error,omitempty"`
}

// WriteOption configures a [WriteAPIResult] call. The functional-option pattern
// keeps the common case (just write the result) a one-liner while leaving room
// for the few real knobs (an explicit request id, a non-default id fallback).
type WriteOption func(*writeConfig)

// writeConfig holds the resolved options for one WriteAPIResult call.
type writeConfig struct {
	requestID    string
	idFallback   string
	hasRequestID bool
}

// WithRequestIDOption forces a specific request id into the response envelope
// and the echoed header, bypassing the context lookup. It is useful in tests
// and in handlers that already hold an id. (Named …Option to avoid clashing
// with the context helper [WithRequestID].)
func WithRequestIDOption(id string) WriteOption {
	return func(c *writeConfig) {
		c.requestID = id
		c.hasRequestID = true
	}
}

// WithIDFallback sets the fallback id used when the context carries no request
// id. Defaults to a freshly generated id (see [NewRequestID]).
func WithIDFallback(id string) WriteOption {
	return func(c *writeConfig) {
		c.idFallback = id
	}
}

// resolveRequestID computes the request id to stamp on the response, combining
// the option overrides and the context. Option override wins; otherwise the
// context is consulted; otherwise the fallback (or a fresh id) is used.
func resolveRequestID(ctx context.Context, c *writeConfig) string {
	if c.hasRequestID {
		return c.requestID
	}
	fallback := c.idFallback
	if fallback == "" {
		fallback = NewRequestID()
	}
	return RequestIDFrom(ctx, fallback)
}

// apiErrorOf extracts the [APIError] to render for a given failure error. It
// recognizes the [DecodeJSON] bad-JSON error (→ API_BAD_JSON) and otherwise
// delegates to [MapDomainError] (which yields INTERNAL_ERROR for unknown
// errors). It is the single point that reconciles C02-F02's transport error
// with C02-F04's domain mapping.
func apiErrorOf(err error) (APIError, int) {
	if err == nil {
		return newAPIError(APIInternalError, ""), http.StatusInternalServerError
	}
	var bj *badJSONError_
	if errors.As(err, &bj) {
		return bj.api, statusFor(bj.api.Code)
	}
	m := MapDomainError(err)
	return m.Error, m.Status
}

// WriteAPIResult implements C02-F03. It renders a [result.Result] as the unified
// JSON envelope (see [envelope]) on w: success writes HTTP 200 with the value
// under "data"; failure maps the error via C02-F04 (or C02-F02's API_BAD_JSON)
// and writes the matching status with the [APIError] under "error". In both
// cases it sets Content-Type: application/json; charset=utf-8 and echoes the
// request id on the [RequestIDHeader] and in the envelope.
//
// ctx is the request context; the request id is read from it (see
// [WithRequestID]) unless overridden by an option. The generic T is the result's
// success value type; on failure the value is ignored.
//
// Encoding failures stay observable: if marshalling the success value fails,
// WriteAPIResult falls back to writing a 500 INTERNAL_ERROR envelope (rather
// than leaving the client with a truncated/empty body) and returns the
// marshal error to the caller. A failure to write to the underlying ResponseWriter
// (e.g. client disconnected) is also returned, so a handler can log it.
//
// WriteAPIResult sets headers and writes the status line itself; callers must
// not have written the response body before calling it.
func WriteAPIResult[T any](w http.ResponseWriter, ctx context.Context, r result.Result[T], opts ...WriteOption) error {
	cfg := &writeConfig{}
	for _, o := range opts {
		o(cfg)
	}
	requestID := resolveRequestID(ctx, cfg)

	// Echo the id on the header first, before any body write, so it is present
	// even if a later write fails.
	w.Header().Set(RequestIDHeader, requestID)

	var env envelope
	env.RequestID = requestID

	if r.IsOk() {
		env.OK = true
		env.Data = r.Value()
		return writeJSON(w, http.StatusOK, env)
	}

	// Failure: classify the error once and render the matching status + payload.
	apiErr, status := apiErrorOf(r.Err())
	env.OK = false
	env.Error = &apiErr
	return writeJSON(w, status, env)
}

// ptrAPIError returns a pointer to a fresh copy of e. Used so the envelope's
// optional Error field (a *APIError) can be populated from a stack value.
func ptrAPIError(e APIError) *APIError { return &e }

// writeJSON marshals env, sets the content type and status, and writes the body.
// If marshalling fails it attempts a best-effort 500 fallback so the response is
// never left head-only; if that fallback also fails, the original marshal error
// is returned. A write error (e.g. client disconnect) is returned to the caller.
func writeJSON(w http.ResponseWriter, status int, env envelope) error {
	body, err := json.Marshal(env)
	if err != nil {
		// Fallback envelope: no Data field that could carry the unmarshallable
		// value, just a stable internal error. We must still produce a valid
		// response body.
		fallback := envelope{
			OK:        false,
			RequestID: env.RequestID,
			Error:     ptrAPIError(newAPIError(APIInternalError, "response could not be encoded")),
		}
		body, _ = json.Marshal(fallback) // static payload; cannot fail
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, werr := w.Write(body); werr != nil {
		// Marshal success but writer failure (e.g. broken pipe): surface it.
		return werr
	}
	return err // nil on clean success, the marshal error if we used the fallback
}
