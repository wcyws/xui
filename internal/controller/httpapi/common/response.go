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

// WriteAPIResult implements the stable C02-F03 catalog entry:
// WriteAPIResult(w, result). It renders the unified JSON envelope while
// generating a non-empty request id. Callers that need to observe marshal or
// write errors should use [WriteAPIResultContext], which accepts the request
// context and returns the underlying error.
func WriteAPIResult[T any](w http.ResponseWriter, r result.Result[T]) {
	_ = WriteAPIResultContext(w, context.Background(), r)
}

// WriteAPIResultContext is the observability-aware compatibility helper for
// C02-F03. It accepts the request context so a router/handler can propagate a
// request id with [WithRequestID], and returns marshal/write errors to callers.
// A nil context or an empty context request id gets a fresh non-empty id.
func WriteAPIResultContext[T any](w http.ResponseWriter, ctx context.Context, r result.Result[T]) error {
	return writeAPIResult(w, ctx, r, nil)
}

// WriteAPIErrorWithDetails adds caller-projected public details to the usual error response.
func WriteAPIErrorWithDetails(w http.ResponseWriter, ctx context.Context, err error, details any) error {
	return writeAPIResult(w, ctx, result.Err[any](err), details)
}

func writeAPIResult[T any](w http.ResponseWriter, ctx context.Context, r result.Result[T], details any) error {
	requestID := RequestIDFrom(ctx, "")
	if requestID == "" {
		requestID = NewRequestID()
	}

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
	apiErr.Details = details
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
			Error:     ptrAPIError(newAPIError(APIInternalError, "")),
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
