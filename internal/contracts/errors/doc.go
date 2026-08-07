// Package errors defines the minimal, stable structured Domain Error contract
// shared across the XUI Controller and Node domains.
//
// A DomainError carries four pieces of information:
//
//   - Code: a stable machine-readable string code (e.g. "not_found"). Codes are
//     the identity used for [errors.Is] matching and for downstream error
//     mapping (e.g. C02-F04 MapDomainError).
//   - Message: a short human-readable description.
//   - Op: an optional operation name (e.g. "node.Bootstrap") recording where
//     the error originated.
//   - Context: an optional set of structured key/value strings for diagnostics.
//     It is NOT intended to carry secrets.
//
// A DomainError may wrap an underlying error. Wrapping preserves the cause so
// the standard library [errors.Is] and [errors.As] traverse the chain:
//
//   - [DomainError.Unwrap] returns the wrapped error.
//   - [DomainError.Is] matches by Code, so errors.Is(wrappedErr, ErrNotFound)
//     is true even after wrapping, as long as the codes agree.
//   - Type extraction uses errors.As (or a type assertion) to reach the
//     *DomainError and read its Code/Message/Op/Context fields directly.
//
// # Minimal code set
//
// This package intentionally defines only a small set of generic, domain-
// agnostic codes ([CodeInternal], [CodeNotFound], [CodeInvalid], [CodeConflict],
// [CodeUnavailable]) and matching sentinel errors. Domain PMs (PM01, PM05, ...)
// add their own stable codes simply by declaring additional [Code] constants;
// no change to this package is required. This keeps the shared kernel small
// while leaving each domain free to grow its own error vocabulary.
//
// # Ownership and dependency direction
//
//   - SOLE OWNER: PM00. The exported field set and the well-known code set are
//     intended to be stable; new optional fields/codes may be added, existing
//     ones will not be removed or renamed without coordination.
//   - CONSUMERS: PM01, PM05, and later PM00 HTTP error mapping
//     (C02-F03 WriteAPIResult, C02-F04 MapDomainError). These consume the types
//     but do not modify them.
//   - DEPENDENCIES: this package imports only the standard library (errors,
//     fmt, strings). It MUST NOT import any business package, in particular
//     nothing under internal/controller/** or internal/node/**. The dependency
//     direction is strictly errors <- business code, and errors <- result.
//
// This package contains NO business logic. It does not know about HTTP status,
// SQLite, Xray, Node, Bundle, task runtime, logging or audit.
package errors
