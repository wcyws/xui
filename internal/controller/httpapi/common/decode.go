package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// MaxJSONBody limits how much a single [DecodeJSON] call is willing to read.
// It is a robustness guard against an unbounded request body, not a product
// policy: handlers that genuinely need more can wrap the request with their own
// [io.LimitReader] before calling DecodeJSON. The default is generous for JSON
// API payloads (1 MiB).
const MaxJSONBody int64 = 1 << 20

// badJSONError builds the stable [APIError] returned by [DecodeJSON] for every
// decode failure. message is the short human reason; the underlying decode
// detail is wrapped into the returned error so callers (and tests) can observe
// the original cause without it being surfaced to API clients.
func badJSONError(message string, cause error) error {
	// The APIError is the transport payload; we wrap the cause so a test or
	// log can still reach the underlying json/IO error via errors.Is/As, while
	// WriteAPIResult renders only the APIError envelope.
	return &badJSONError_{
		api:   newAPIError(APIBadJSON, message),
		cause: cause,
	}
}

// badJSONError_ is the concrete error type [DecodeJSON] returns. It carries the
// transport [APIError] (read by [WriteAPIResult] via [apiErrorOf]) and an
// optional underlying cause (read by errors.Is/As). It is unexported: callers
// interact with it only through the APIError it yields.
type badJSONError_ struct {
	api   APIError
	cause error
}

// Error renders the error for logs/tests. It always names the stable code so
// the cause is identifiable without leaking the underlying detail to a client.
func (e *badJSONError_) Error() string {
	if e == nil {
		return string(APIBadJSON)
	}
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.api.Code, e.api.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.api.Code, e.api.Message)
}

// Unwrap returns the underlying cause so errors.Is/errors.As traverse it. This
// keeps "失败保留足够定位信息" honest without introducing a validation framework.
func (e *badJSONError_) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// DecodeJSON implements C02-F02. It decodes exactly one JSON value from r's
// body into dst (a pointer), and returns nil on success or an error that maps
// to the stable API_BAD_JSON code on any failure.
//
// Behavior:
//
//   - Empty body (no bytes, or only whitespace) is treated as a bad request and
//     mapped to API_BAD_JSON. There is intentionally no "empty == zero value"
//     shortcut: an API request that sends no body is a client error.
//   - Exactly one JSON value is decoded. After the value, only whitespace is
//     allowed; any trailing non-whitespace byte (e.g. a second object) is
//     rejected as API_BAD_JSON. This prevents silently accepting
//     `{...}{...}` or `{...}garbage`.
//   - Syntax errors and type mismatches (encoding/json's UnmarshalTypeError,
//     SyntaxError, io.ErrUnexpectedEOF, etc.) are all mapped to API_BAD_JSON.
//   - The body is capped at [MaxJSONBody] bytes; overflow is reported as
//     API_BAD_JSON rather than reading until the peer closes the connection.
//
// dst must be a non-nil pointer, as required by encoding/json. r may be any
// io.ReadCloser; DecodeJSON does not close it (the http server does).
//
// The returned error, when non-nil, is renderable by [WriteAPIResult]: it
// carries the [APIError] payload that WriteAPIResult reads via [apiErrorOf].
// Callers that want to inspect the underlying cause can use errors.Is/As.
func DecodeJSON(r *http.Request, dst any) error {
	if r == nil {
		return badJSONError("request is nil", nil)
	}
	if dst == nil {
		return badJSONError("decode target is nil", nil)
	}

	body := http.MaxBytesReader(nil, r.Body, MaxJSONBody)
	dec := json.NewDecoder(body)

	// Read exactly one value.
	if err := dec.Decode(dst); err != nil {
		return badJSONError(decodeMessage(err), err)
	}

	// After the first value, the decoder MUST be at EOF (only whitespace
	// remaining). Probe by decoding into a throwaway target: the only accepted
	// result is io.EOF. A nil error means a SECOND value was decoded (trailing
	// content); any other non-EOF error means trailing garbage. Both are
	// rejected so the body contains exactly one JSON value.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return badJSONError("request body must contain a single JSON value", err)
	}

	return nil
}

// decodeMessage maps an encoding/json / io error to a short, stable, non-leaky
// human reason for the API_BAD_JSON payload. The original error is preserved on
// the wrapping badJSONError_ for diagnostics; only the short reason is rendered
// to clients.
func decodeMessage(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, io.EOF):
		// Truly empty body: json.Decoder.Decode returns io.EOF before any
		// value. Treat as empty body.
		return "request body is empty"
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "request body is not valid JSON"
	}

	var sterr *json.SyntaxError
	if errors.As(err, &sterr) {
		return "request body is not valid JSON"
	}

	var uterr *json.UnmarshalTypeError
	if errors.As(err, &uterr) {
		// Keep it generic; the type/target detail is preserved on the wrapped
		// cause for diagnostics but not surfaced verbatim.
		return "request body has the wrong type"
	}

	// MaxBytesError (added in Go 1.19) is a distinct type; surface a clear
	// message without echoing the byte count verbatim.
	var mberr *http.MaxBytesError
	if errors.As(err, &mberr) {
		return "request body is too large"
	}

	return "request body could not be decoded"
}
