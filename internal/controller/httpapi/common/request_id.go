package common

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

// RequestIDHeader is the conventional header name a future router (C02-F01) or
// any client may use to pass a request id. WriteAPIResult echoes the active
// request id back on this header so clients and logs can correlate. It is
// defined here so the producer (router/middleware) and consumer (WriteAPIResult)
// agree on one name without either depending on the other.
const RequestIDHeader = "X-Request-Id"

// requestIDKey is an unexported context key type, so no other package can
// collide with this package's request id slot in a context. The value carried
// is a plain string id.
type requestIDKey struct{}

// WithRequestID returns a copy of ctx that carries the given request id. It is
// the minimal producer side of the request id boundary: a router or a test
// injects an id into the request context, and [WriteAPIResult] reads it back
// with [RequestIDFrom]. There is no global state and no middleware framework;
// the helper exists purely so the id has a typed place to live across the call.
//
// An empty id is treated as absent by [RequestIDFrom], so callers cannot cause
// a response helper to emit an empty request id.
func WithRequestID(ctx context.Context, id string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestIDFrom returns the request id carried by ctx, or the provided fallback
// when the context carries none (or ctx is nil). The fallback lets a caller
// supply a deterministic id in tests without setting up a context, and lets a
// future router pass its own default without this package knowing it.
func RequestIDFrom(ctx context.Context, fallback string) string {
	if ctx == nil {
		return fallback
	}
	v, _ := ctx.Value(requestIDKey{}).(string)
	if v == "" {
		return fallback
	}
	return v
}

// NewRequestID returns a fresh, opaque, lowercase-hex request id. It is a
// convenience for routers/tests that do not have an incoming id to propagate;
// the format is intentionally simple (16 random bytes = 32 hex chars) and does
// not promise global uniqueness, only collision resistance for a single
// deployment's request volume. On the (very unlikely) rand failure it returns
// a fixed non-empty placeholder so the envelope always carries an id.
func NewRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000000000000000000000000000"
	}
	return hex.EncodeToString(b[:])
}
