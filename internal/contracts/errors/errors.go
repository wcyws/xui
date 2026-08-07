package errors

import (
	"errors"
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Code
// ---------------------------------------------------------------------------

// Code is the stable, machine-readable identity of a domain error. It is the
// value compared by [errors.Is] and read by error mappers (e.g. C02-F04
// MapDomainError) to decide what to surface.
//
// Codes are plain strings so that domain packages (PM01, PM05, ...) can define
// their own without importing this package's value set. To avoid collisions,
// domain-specific codes SHOULD be namespaced, e.g. "node.bootstrap_failed" or
// "xray.inbound.invalid". The generic, cross-domain codes in this package use
// short unprefixed forms.
type Code string

// Well-known generic codes shared by multiple domains. Domain packages may
// declare additional Code constants; this list is intentionally small and not
// exhaustive.
const (
	// CodeInternal signals an unexpected internal failure with no more specific
	// code. It is the default for [New] / [Errorf] when no code is given.
	CodeInternal Code = "internal"
	// CodeNotFound signals that a requested entity does not exist.
	CodeNotFound Code = "not_found"
	// CodeInvalid signals that an input or argument is invalid (validation).
	CodeInvalid Code = "invalid"
	// CodeConflict signals a state conflict, e.g. duplicate or concurrent update.
	CodeConflict Code = "conflict"
	// CodeUnavailable signals that a dependency or operation is currently
	// unavailable (often transient / retryable).
	CodeUnavailable Code = "unavailable"
)

// String returns the canonical string form of the code.
func (c Code) String() string { return string(c) }

// ---------------------------------------------------------------------------
// Sentinel errors (for errors.Is matching by code)
// ---------------------------------------------------------------------------

// The sentinel errors below allow callers to use errors.Is against a stable
// code identity without comparing strings, e.g. errors.Is(err, ErrNotFound).
// They are the canonical instances of each generic code; DomainErrors with the
// same code are considered equal to them via DomainError.Is.
var (
	// ErrInternal matches any DomainError with CodeInternal.
	ErrInternal = &DomainError{Code: CodeInternal, Message: "internal error"}
	// ErrNotFound matches any DomainError with CodeNotFound.
	ErrNotFound = &DomainError{Code: CodeNotFound, Message: "not found"}
	// ErrInvalid matches any DomainError with CodeInvalid.
	ErrInvalid = &DomainError{Code: CodeInvalid, Message: "invalid"}
	// ErrConflict matches any DomainError with CodeConflict.
	ErrConflict = &DomainError{Code: CodeConflict, Message: "conflict"}
	// ErrUnavailable matches any DomainError with CodeUnavailable.
	ErrUnavailable = &DomainError{Code: CodeUnavailable, Message: "unavailable"}
)

// ---------------------------------------------------------------------------
// DomainError
// ---------------------------------------------------------------------------

// DomainError is the structured error type returned by XUI domain code.
//
// It implements the error interface and supports the standard library error
// machinery:
//
//   - Unwrap returns the wrapped cause (if any), so errors.Is/errors.As walk
//     the underlying chain.
//   - Is returns true when compared against another *DomainError or sentinel
//     error that shares the same Code (see [DomainError.Is]).
//
// Construct with [New], [Errorf], or [Wrap]. Prefer the typed helpers
// ([NotFound], [Invalid], [Conflict], [Unavailable]) for the generic codes.
//
// Context is a slice of alternating key/value pairs ([Key], [Value]); use
// [DomainError.WithContext] or [WithContext] to populate it. Keeping it as a
// flat slice (rather than a map) preserves a stable insertion order for
// diagnostics and keeps the zero value copyable.
type DomainError struct {
	// Code is the stable machine error code; see the Code* constants. Required
	// for a well-formed DomainError; [New]/[Errorf] default it to CodeInternal.
	Code Code `json:"code"`
	// Message is a short human-readable description. Required.
	Message string `json:"message"`
	// Op optionally names the operation that failed (e.g. "node.Bootstrap").
	Op string `json:"op,omitempty"`
	// Context is an optional ordered set of diagnostic key/value pairs. It must
	// not carry secrets. Use [DomainError.WithContext] to append pairs.
	Context []KeyValue `json:"context,omitempty"`
	// Err is the optional underlying error this DomainError wraps. It is
	// returned by Unwrap so errors.Is/errors.As traverse it.
	Err error `json:"-"`
}

// KeyValue is one diagnostic key/value pair carried in [DomainError.Context].
type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Error renders the DomainError as a string. It includes the operation (when
// set), the code, the message, and — when present — the underlying error and
// the context pairs. The format is stable enough for logs and UI display and
// never panics on a nil receiver.
func (e *DomainError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	if e.Op != "" {
		b.WriteString(e.Op)
		b.WriteString(": ")
	}
	b.WriteString(string(e.Code))
	b.WriteString(": ")
	b.WriteString(e.Message)
	if len(e.Context) > 0 {
		b.WriteString(" (")
		for i, kv := range e.Context {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(kv.Key)
			b.WriteByte('=')
			b.WriteString(kv.Value)
		}
		b.WriteByte(')')
	}
	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

// Unwrap returns the wrapped underlying error, or nil when none was set. This
// makes [errors.Is] and [errors.As] walk the cause chain.
func (e *DomainError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Is reports whether the target error matches this DomainError. Matching is by
// identity of the stable Code, so errors.Is(domainErr, ErrNotFound) is true for
// any DomainError whose Code is CodeNotFound, even after wrapping.
//
// The rule is intentionally narrow to avoid recursion: when target is itself a
// *DomainError (including the package sentinels, which are *DomainError), the
// two match iff their codes are equal. For any other target type, Is returns
// false and lets errors.Is continue walking via Unwrap.
func (e *DomainError) Is(target error) bool {
	if e == nil {
		return false
	}
	// Direct type check (not errors.As) so we never recurse back into Is.
	if t, ok := target.(*DomainError); ok && t != nil {
		return e.Code == t.Code
	}
	return false
}

// WithOp returns a copy of the error with Op set to op. It is a no-op on a nil
// receiver. If Op is already set it is overwritten, since WithOp records the
// most specific (innermost) operation.
func (e *DomainError) WithOp(op string) *DomainError {
	if e == nil {
		return nil
	}
	cp := *e
	cp.Op = op
	return &cp
}

// WithContext returns a copy of the error with the given key/value pairs
// appended to Context. Existing pairs are preserved. Empty keys are skipped to
// keep Context clean. It is a no-op on a nil receiver.
func (e *DomainError) WithContext(pairs ...string) *DomainError {
	if e == nil {
		return nil
	}
	cp := *e
	cp.Context = appendKeyValuePairs(cp.Context, pairs)
	return &cp
}

// WithWrap returns a copy of the error with Err set to cause, so the resulting
// error wraps cause and errors.Is/errors.As traverse it. It is a no-op on a nil
// receiver. This is the same as [Wrap] but as a method on an existing
// DomainError (useful for typed helpers).
func (e *DomainError) WithWrap(cause error) *DomainError {
	if e == nil {
		return nil
	}
	cp := *e
	cp.Err = cause
	return &cp
}

// ---------------------------------------------------------------------------
// Constructors
// ---------------------------------------------------------------------------

// New builds a DomainError with the given code and message. If code is empty it
// defaults to [CodeInternal]. If message is empty it defaults to the code's
// string form. The returned error does not wrap any cause.
func New(code Code, message string) *DomainError {
	if code == "" {
		code = CodeInternal
	}
	if message == "" {
		message = code.String()
	}
	return &DomainError{Code: code, Message: message}
}

// Errorf builds a DomainError with CodeInternal and a message formatted like
// fmt.Sprintf. Use it for one-off internal errors; prefer [New] with an
// explicit code when the caller wants a stable machine code.
func Errorf(format string, args ...any) *DomainError {
	return &DomainError{Code: CodeInternal, Message: fmt.Sprintf(format, args...)}
}

// Wrap builds a DomainError that wraps cause, so errors.Is/errors.As traverse
// to cause. If cause is already a *DomainError, Wrap returns cause unchanged
// (a domain error is not re-wrapped to avoid losing its code). If code is empty
// it defaults to CodeInternal; if message is empty it uses cause's message.
func Wrap(cause error, code Code, message string) *DomainError {
	if cause == nil {
		return nil
	}
	// Do not double-wrap a domain error: preserve the original code/fields.
	var existing *DomainError
	if errors.As(cause, &existing) {
		return existing
	}
	if code == "" {
		code = CodeInternal
	}
	if message == "" {
		message = cause.Error()
	}
	return &DomainError{Code: code, Message: message, Err: cause}
}

// NotFound is a typed helper for [CodeNotFound]. op and pairs are optional
// operation name / context pairs (alternating key, value).
func NotFound(message string, op string, pairs ...string) *DomainError {
	if message == "" {
		message = CodeNotFound.String()
	}
	return &DomainError{Code: CodeNotFound, Message: message, Op: op, Context: appendKeyValuePairs(nil, pairs)}
}

// Invalid is a typed helper for [CodeInvalid].
func Invalid(message string, op string, pairs ...string) *DomainError {
	if message == "" {
		message = CodeInvalid.String()
	}
	return &DomainError{Code: CodeInvalid, Message: message, Op: op, Context: appendKeyValuePairs(nil, pairs)}
}

// Conflict is a typed helper for [CodeConflict].
func Conflict(message string, op string, pairs ...string) *DomainError {
	if message == "" {
		message = CodeConflict.String()
	}
	return &DomainError{Code: CodeConflict, Message: message, Op: op, Context: appendKeyValuePairs(nil, pairs)}
}

// Unavailable is a typed helper for [CodeUnavailable].
func Unavailable(message string, op string, pairs ...string) *DomainError {
	if message == "" {
		message = CodeUnavailable.String()
	}
	return &DomainError{Code: CodeUnavailable, Message: message, Op: op, Context: appendKeyValuePairs(nil, pairs)}
}

// CodeOf extracts the [Code] from err, returning ok=false when err carries no
// DomainError (including when err is nil). It traverses the wrap chain.
func CodeOf(err error) (Code, bool) {
	var de *DomainError
	if errors.As(err, &de) && de != nil {
		return de.Code, true
	}
	return "", false
}

// appendKeyValuePairs appends alternating key/value strings onto base as
// [KeyValue] pairs, skipping empty keys. It returns the resulting slice. When
// the number of pairs is odd, the trailing value is dropped with a synthesized
// sentinel value so malformed input is observable rather than silently lost.
func appendKeyValuePairs(base []KeyValue, pairs []string) []KeyValue {
	for i := 0; i+1 < len(pairs); i += 2 {
		k, v := pairs[i], pairs[i+1]
		if k == "" {
			continue
		}
		base = append(base, KeyValue{Key: k, Value: v})
	}
	if len(pairs)%2 == 1 && pairs[len(pairs)-1] != "" {
		base = append(base, KeyValue{Key: pairs[len(pairs)-1], Value: "<missing>"})
	}
	return base
}
