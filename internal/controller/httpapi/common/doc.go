// Package common holds the minimal HTTP adapter helpers shared by every C02
// API handler: request JSON decoding, the unified JSON response envelope, and
// the domain-error → HTTP mapping.
//
// It implements exactly three Function IDs of the PM00 HTTP API & Event Stream
// module (C02):
//
//   - C02-F02 [DecodeJSON]: decode a single JSON request body value into dst,
//     rejecting trailing non-whitespace, mapping all decode failures to a
//     stable API_BAD_JSON error.
//   - C02-F03 [WriteAPIResult]: render a [result.Result] as the unified JSON
//     envelope, stamping a non-empty request id and the right HTTP status /
//     content type for both success and failure. [WriteAPIResultContext] is the
//     context-aware, error-returning helper for callers that need observability.
//   - C02-F04 [MapDomainError]: map a domain error (the
//     [github.com/wcyws/xui/internal/contracts/errors.DomainError] family, or
//     any error) onto a stable HTTP status + [APIError], defaulting unknown
//     errors to INTERNAL_ERROR.
//
// It deliberately does NOT implement: the router (C02-F01), SSE
// (C02-F05), artifact download (C02-F06), SPA serving (C02-F07), task handlers
// or any business/domain handler. APIError and the envelope DTO serve only
// these three functions.
//
// # Request id boundary
//
// The request id is carried by a [context.Context] value produced by the
// minimal helpers in this package ([WithRequestID], [RequestIDFrom],
// [RequestIDHeader]). There is no middleware framework and no global state: a
// handler accepts a context that already carries the id (a future C02-F01
// router or any test can inject it), and WriteAPIResultContext reads it back.
// The stable two-argument WriteAPIResult entry generates an id automatically.
// This keeps the three functions self-contained and testable with httptest.
//
// # Ownership and dependency direction
//
//   - SOLE OWNER: PM00. The exported API of this package is intended to be
//     stable for the C02 handlers that build on it.
//   - DEPENDENCIES: only the Go standard library (net/http, encoding/json,
//     context, errors, fmt) plus the PM00 shared contracts
//     [github.com/wcyws/xui/internal/contracts/result] and
//     [github.com/wcyws/xui/internal/contracts/errors]. It MUST NOT import any
//     business package (no node, xray, store, tasks, app). The dependency
//     direction is strictly contracts <- common <- handlers, with no cycle.
//
// This package contains no business logic and no security filtering, audit, or
// schema-validation framework.
package common
