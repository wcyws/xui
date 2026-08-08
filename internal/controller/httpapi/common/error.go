package common

import (
	"github.com/wcyws/xui/internal/contracts/errors"
)

// APICode is the stable, machine-readable error code surfaced in the JSON
// response envelope (the "error.code" field). It is the wire counterpart of the
// domain-level [errors.Code]: domain errors keep their own codes for internal
// logic, and C02-F04 MapDomainError translates them into these wire codes so
// API clients depend on a fixed, transport-level vocabulary regardless of which
// domain produced the error.
//
// APICode values are plain strings so additional transport codes can be declared
// without modifying this package; the constants below are the small set this
// package promises to produce.
type APICode string

// Stable transport-level error codes produced by the C02 HTTP common adapters.
//
// They intentionally mirror the generic [errors.Code] vocabulary (so a
// not_found domain error maps to APINotFound, etc.), plus the two
// transport-only codes that have no domain meaning:
//
//   - APIBadJSON: a request body could not be decoded (C02-F02 DecodeJSON).
//   - APIInternalError: the fallback for any error this package cannot classify
//     (C02-F04 MapDomainError). The catalog specifies this fallback explicitly.
const (
	// APIInternalError is the fallback for unexpected / unclassified errors.
	// Required by C02-F04: "未知错误为 INTERNAL_ERROR".
	APIInternalError APICode = "INTERNAL_ERROR"
	// APIInvalidArgument is the wire form of [errors.CodeInvalid].
	APIInvalidArgument APICode = "INVALID_ARGUMENT"
	// APINotFound is the wire form of [errors.CodeNotFound].
	APINotFound APICode = "NOT_FOUND"
	// APIConflict is the wire form of [errors.CodeConflict].
	APIConflict APICode = "CONFLICT"
	// APIUnavailable is the wire form of [errors.CodeUnavailable].
	APIUnavailable APICode = "UNAVAILABLE"
	// APIBadJSON is produced by C02-F02 DecodeJSON for empty body, malformed
	// JSON, type mismatch, or trailing non-whitespace content. The catalog
	// specifies this code by name (debug event API_BAD_JSON).
	APIBadJSON APICode = "API_BAD_JSON"
)

// APIError is the error payload rendered inside the "error" field of the JSON
// response envelope by C02-F03 WriteAPIResult. It is a transport DTO: it serves
// only the three C02 common functions and carries no business semantics.
//
// Code is the stable machine code (an [APICode]); Message is a short
// human-readable description suitable for display; Details is an optional free-
// form payload (e.g. per-field validation hints) kept as any so callers are not
// forced through a shared schema. Secrets must never be placed here.
type APIError struct {
	// Code is the stable transport error code (an [APICode] string).
	Code APICode `json:"code"`
	// Message is a short human-readable description.
	Message string `json:"message"`
	// Details optionally carries structured, non-secret diagnostic payload.
	Details any `json:"details,omitempty"`
}

// newAPIError builds an APIError from a stable code and message, deriving the
// message from code when message is empty. It is a small internal constructor
// used by DecodeJSON and MapDomainError so the two never produce an APIError
// with empty fields.
func newAPIError(code APICode, message string) APIError {
	if message == "" {
		message = defaultMessage(code)
	}
	return APIError{Code: code, Message: message}
}

// defaultMessage returns a non-empty, generic message for an [APICode]. It is
// only used when a caller does not supply its own message, so an APIError is
// never rendered with an empty message on the wire.
func defaultMessage(code APICode) string {
	switch code {
	case APIInternalError:
		return "internal error"
	case APIInvalidArgument:
		return "invalid argument"
	case APINotFound:
		return "not found"
	case APIConflict:
		return "conflict"
	case APIUnavailable:
		return "unavailable"
	case APIBadJSON:
		return "request body is not valid JSON"
	default:
		return string(code)
	}
}

// codeOf converts a domain [errors.Code] into its wire [APICode]. Unknown /
// empty codes fall through to [APIInternalError] so any domain package that
// declares its own code (and does not yet have a transport mapping) is still
// surfaced as a safe, stable INTERNAL_ERROR rather than leaked as a raw string.
// This is the single place the domain→wire code translation table lives.
func codeOf(c errors.Code) APICode {
	switch c {
	case errors.CodeInvalid:
		return APIInvalidArgument
	case errors.CodeNotFound:
		return APINotFound
	case errors.CodeConflict:
		return APIConflict
	case errors.CodeUnavailable:
		return APIUnavailable
	case errors.CodeInternal:
		return APIInternalError
	default:
		// Unknown / domain-private code: do not leak it; surface the stable
		// fallback required by the catalog (INTERNAL_ERROR).
		return APIInternalError
	}
}
