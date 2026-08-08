package common

import (
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// statusByAPICode maps each transport [APICode] this package produces to its
// canonical HTTP status. It is the single place the transport code → HTTP
// status translation table lives, so MapDomainError and any future caller share
// one source of truth. Codes absent from the map default to 500 (kept defensive
// even though newAPIError/codeOf never emit an unmapped code).
var statusByAPICode = map[APICode]int{
	APIInternalError:   http.StatusInternalServerError,
	APIInvalidArgument: http.StatusBadRequest,
	APINotFound:        http.StatusNotFound,
	APIConflict:        http.StatusConflict,
	APIUnavailable:     http.StatusServiceUnavailable,
	APIBadJSON:         http.StatusBadRequest,
}

// MappedError is the result of [MapDomainError]: the HTTP status to write and
// the transport [APIError] to render in the envelope. It is a value type so the
// caller (typically [WriteAPIResult]) can use it without owning the mapping
// rules.
type MappedError struct {
	// Status is the HTTP status code to write with the response.
	Status int
	// Error is the transport error payload for the JSON envelope.
	Error APIError
}

// MapDomainError implements C02-F04. It maps a domain error — conventionally a
// [*derrors.DomainError] from the shared contracts, but any error — onto a
// stable HTTP status and an [APIError] for the response envelope.
//
// Matching uses the standard library error machinery against the shared
// contract sentinels so it works through wrapping:
//
//   - errors.Is(err, derrors.ErrInvalid)      → 400 INVALID_ARGUMENT
//   - errors.Is(err, derrors.ErrNotFound)     → 404 NOT_FOUND
//   - errors.Is(err, derrors.ErrConflict)     → 409 CONFLICT
//   - errors.Is(err, derrors.ErrUnavailable)  → 503 UNAVAILABLE
//   - errors.Is(err, derrors.ErrInternal)     → 500 INTERNAL_ERROR
//
// A nil error is a programming error at this boundary (the caller should only
// invoke MapDomainError on an actual failure); it maps to 500 INTERNAL_ERROR.
// Any error that carries no recognizable domain code — including wrapped causes
// and plain errors — also maps to 500 INTERNAL_ERROR, per the catalog's
// "未知错误为 INTERNAL_ERROR" rule. The original error's message is surfaced
// only for known client-facing domain codes (invalid, not_found, conflict, and
// unavailable); CodeInternal, private domain codes, and non-domain errors use
// a generic message so internal cause text is not leaked to API clients.
//
// This function never inspects secrets or performs redaction beyond the above;
// callers are responsible for not putting secrets in DomainError.Message.
func MapDomainError(err error) MappedError {
	if err == nil {
		return MappedError{Status: http.StatusInternalServerError, Error: newAPIError(APIInternalError, "")}
	}

	// Pull out the typed domain error (traverses the wrap chain) to read its
	// code and message. errors.As is the right tool here because we need the
	// *DomainError value, not just a yes/no match.
	var de *derrors.DomainError
	hasDomain := false
	if AsDomain(err, &de) {
		hasDomain = true
	}

	// Order matters only for readability; the domain code set is disjoint so
	// any branch matches at most one. errors.Is walks the wrapped chain, so a
	// DomainError that wraps another DomainError still matches by code.
	switch {
	case hasDomain:
		// We have the typed error: translate its stable code to the wire code.
		// Only known client-facing domain codes may reuse their message. Internal
		// and private codes deliberately get the generic fallback message.
		code := codeOf(de.Code)
		message := ""
		switch code {
		case APIInvalidArgument, APINotFound, APIConflict, APIUnavailable:
			message = de.Message
		}
		return MappedError{
			Status: statusFor(code),
			Error:  newAPIError(code, message),
		}
	default:
		// Unknown / plain / wrapped-non-domain error: stable fallback. Do not
		// leak err.Error() verbatim; the generic message is safer for clients.
		return MappedError{
			Status: statusFor(APIInternalError),
			Error:  newAPIError(APIInternalError, ""),
		}
	}
}

// statusFor returns the HTTP status for an APICode, defaulting to 500. Kept
// separate from the map lookup so a missing entry is observable rather than a
// zero-status (which would be an invalid HTTP response).
func statusFor(code APICode) int {
	if s, ok := statusByAPICode[code]; ok {
		return s
	}
	return http.StatusInternalServerError
}

// AsDomain is a thin wrapper around the standard library [errors.As] that
// extracts a [*derrors.DomainError] from err, traversing the wrap chain. It is
// exported so tests (and a future handler that wants the typed error) share one
// canonical extraction with MapDomainError, and so the import of the contracts
// errors package is localized here rather than scattered.
func AsDomain(err error, target **derrors.DomainError) bool {
	return errors.As(err, target)
}
