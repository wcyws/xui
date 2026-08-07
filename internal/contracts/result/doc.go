// Package result defines the minimal, stable shared Result contract for
// XUI domain operations that want to carry a value-or-error outcome explicitly
// rather than via Go's multiple return values.
//
// A Result[T] is in exactly one of two states:
//
//   - Success: carries a typed value (Ok).
//   - Failure: carries an error (Err), conventionally a *DomainError from the
//     companion package [github.com/wcyws/xui/internal/contracts/errors], but
//     any error is accepted so callers are not forced to wrap plain errors.
//
// Construct with [Ok] / [Success] for a success result and [Err] / [Failure]
// for a failure result. Use [IsOk] / [IsErr] (or the Result.IsOk method) to
// branch, and [MustGet] only for tests/invariants where a failure is a bug.
//
// # Why a Result type
//
// Go already has (value, error) returns, and callers SHOULD keep using those at
// function boundaries. Result[T] is offered for the places that benefit from a
// single composite value: async task outcomes, multi-step pipelines, and the
// shared Controller/Node result envelope that C02-F03 WriteAPIResult will
// eventually render. This package does NOT implement WriteAPIResult; it only
// provides the value carrier.
//
// # Ownership and dependency direction
//
//   - SOLE OWNER: PM00. The exported API is intended to be stable.
//   - CONSUMERS: PM01, PM05, and later PM00 HTTP adapters. These consume the
//     type but do not modify it.
//   - DEPENDENCIES: this package imports only the standard library plus the
//     sibling package github.com/wcyws/xui/internal/contracts/errors. It MUST
//     NOT import any business package (in particular nothing under
//     internal/controller/** or internal/node/**). The dependency direction is
//     strictly errors <- result <- business code, with no cycle back into
//     errors from result beyond reading its exported types.
//
// This package contains NO business logic. It does not know about HTTP status,
// SQLite, Xray, Node, Bundle, task runtime, logging or audit.
package result
