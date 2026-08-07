package result

import (
	"fmt"

	"github.com/wcyws/xui/internal/contracts/errors"
)

// Result is the success/failure outcome of an operation. Exactly one of value
// or err is meaningful at a time; use [Ok]/[Success] to build a success and
// [Err]/[Failure] to build a failure, and [Result.IsOk]/[IsErr] to branch.
//
// T is the success value type. Failure results still carry T's zero value, so
// callers MUST check IsOk before reading Value; reading Value on a failure
// result yields the zero value of T (never a panic).
//
// The zero value Result[T]{} is a failure carrying a nil error. It is treated
// as a programming error to surface to a user, so [Result.Err] returns a
// synthesized "uninitialized result" error rather than nil in that case. This
// keeps the "a Result always has a usable error when it is a failure"
// invariant honest.
type Result[T any] struct {
	value T
	err   error
	ok    bool
}

// Ok builds a success Result carrying value.
func Ok[T any](value T) Result[T] {
	return Result[T]{value: value, ok: true}
}

// Success is an alias for [Ok] for callers that prefer the long name.
func Success[T any](value T) Result[T] { return Ok(value) }

// Err builds a failure Result carrying err. If err is nil the result is still
// treated as a failure but Err() returns a synthesized error, so constructing
// Result[T] via Err(nil) is observable rather than silently success-like.
func Err[T any](err error) Result[T] {
	return Result[T]{err: err, ok: false}
}

// Failure is an alias for [Err] for callers that prefer the long name.
func Failure[T any](err error) Result[T] { return Err[T](err) }

// From converts a (value, error) pair into a Result. When err != nil the result
// is a failure carrying err (value is ignored). This is the bridge from the
// idiomatic Go (T, error) return shape into Result[T].
func From[T any](value T, err error) Result[T] {
	if err != nil {
		return Err[T](err)
	}
	return Ok(value)
}

// IsOk reports whether the Result is a success.
func (r Result[T]) IsOk() bool { return r.ok }

// IsErr reports whether the Result is a failure (the negation of IsOk).
func (r Result[T]) IsErr() bool { return !r.ok }

// Value returns the success value. On a failure it returns the zero value of T;
// callers MUST check [Result.IsOk] first.
func (r Result[T]) Value() T { return r.value }

// Err returns the failure error. On a success it returns nil. On a failure that
// was built with a nil error (e.g. the zero value, or Err[T](nil)) it returns a
// synthesized *DomainError with [errors.CodeInternal] so that branching on
// err != nil after a failure is always safe and meaningful.
func (r Result[T]) Err() error {
	if r.ok {
		return nil
	}
	if r.err != nil {
		return r.err
	}
	return errors.New(errors.CodeInternal, "uninitialized result")
}

// Get returns (value, ok). It is the typed destructure: ok is true only when
// the Result is a success.
func (r Result[T]) Get() (T, bool) {
	return r.value, r.ok
}

// MustGet returns the success value and panics when the Result is a failure.
// Use it only in tests or in places where a failure is a provable programmer
// error. The panic message includes the failure error.
func (r Result[T]) MustGet() T {
	if r.ok {
		return r.value
	}
	panic(fmt.Sprintf("result: MustGet on failure: %v", r.Err()))
}

// Into returns the Result as a (value, error) pair, the inverse of [From].
// On success err is nil; on failure value is the zero value of T.
func (r Result[T]) Into() (T, error) {
	if r.ok {
		return r.value, nil
	}
	return r.value, r.Err()
}

// Map applies f to the success value and returns a new success Result. On a
// failure it returns a failure Result of the new type carrying the same error.
// f is only called on success.
func Map[T, U any](r Result[T], f func(T) U) Result[U] {
	if r.ok {
		return Ok(f(r.value))
	}
	return Err[U](r.Err())
}

// MapErr applies f to the failure error and returns a new failure Result. On a
// success it returns the original success unchanged. f is only called on
// failure.
func MapErr[T any](r Result[T], f func(error) error) Result[T] {
	if !r.ok {
		return Err[T](f(r.Err()))
	}
	return r
}

// AndThen chains a fallible step: when r is a success it returns f(r.value);
// when r is a failure it propagates the failure as a Result[U]. f is only
// called on success.
func AndThen[T, U any](r Result[T], f func(T) Result[U]) Result[U] {
	if r.ok {
		return f(r.value)
	}
	return Err[U](r.Err())
}
