package common

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
)

// envelopeForTest is a local mirror of the unexported [envelope] struct so
// tests can decode the response body without relying on the package internals.
// The json tags must stay in sync with envelope.
type envelopeForTest struct {
	OK        bool             `json:"ok"`
	RequestID string           `json:"request_id"`
	Data      *json.RawMessage `json:"data,omitempty"`
	Error     *APIError        `json:"error,omitempty"`
}

// TestWriteAPIResult covers C02-F03: success and failure envelopes share one
// shape; status, content type, request id, and the stable payload are correct.
func TestWriteAPIResult(t *testing.T) {
	type greet struct {
		Msg string `json:"msg"`
	}

	t.Run("success renders data envelope and 200", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ctx := WithRequestID(context.Background(), "req-success-1")
		r := result.Ok(greet{Msg: "hello"})

		if err := WriteAPIResultContext(rec, ctx, r); err != nil {
			t.Fatalf("WriteAPIResult error: %v", err)
		}

		if got := rec.Code; got != http.StatusOK {
			t.Errorf("status = %d, want %d", got, http.StatusOK)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Errorf("content-type = %q, want application/json; charset=utf-8", ct)
		}
		if rid := rec.Header().Get(RequestIDHeader); rid != "req-success-1" {
			t.Errorf("header request id = %q, want req-success-1", rid)
		}

		var env envelopeForTest
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("unmarshal: %v (body=%s)", err, rec.Body.String())
		}
		if !env.OK {
			t.Errorf("ok = false, want true")
		}
		if env.RequestID != "req-success-1" {
			t.Errorf("envelope request_id = %q, want req-success-1", env.RequestID)
		}
		if env.Error != nil {
			t.Errorf("error field set on success: %+v", env.Error)
		}
		if env.Data == nil {
			t.Fatalf("data field nil on success")
		}
		var g greet
		if err := json.Unmarshal(*env.Data, &g); err != nil {
			t.Fatalf("unmarshal data: %v", err)
		}
		if g.Msg != "hello" {
			t.Errorf("data.msg = %q, want hello", g.Msg)
		}
	})

	t.Run("failure renders error envelope and mapped status", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ctx := WithRequestID(context.Background(), "req-fail-2")
		r := result.Err[greet](derrors.NotFound("node missing", "node.Get"))

		if err := WriteAPIResultContext(rec, ctx, r); err != nil {
			t.Fatalf("WriteAPIResult error: %v", err)
		}

		if got := rec.Code; got != http.StatusNotFound {
			t.Errorf("status = %d, want %d", got, http.StatusNotFound)
		}
		var env envelopeForTest
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("unmarshal: %v (body=%s)", err, rec.Body.String())
		}
		if env.OK {
			t.Errorf("ok = true, want false")
		}
		if env.RequestID != "req-fail-2" {
			t.Errorf("request_id = %q, want req-fail-2", env.RequestID)
		}
		if env.Data != nil {
			t.Errorf("data field set on failure: %s", string(*env.Data))
		}
		if env.Error == nil {
			t.Fatalf("error field nil on failure")
		}
		if env.Error.Code != APINotFound {
			t.Errorf("error.code = %q, want %q", env.Error.Code, APINotFound)
		}
	})

	t.Run("bad JSON error renders API_BAD_JSON and 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ctx := context.Background()
		// Simulate a handler that called DecodeJSON and got a bad-JSON error.
		req := newReq(t, `{bad`)
		decErr := DecodeJSON(req, &struct{}{})

		r := result.Err[greet](decErr)
		if err := WriteAPIResultContext(rec, ctx, r); err != nil {
			t.Fatalf("WriteAPIResult error: %v", err)
		}
		if got := rec.Code; got != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", got, http.StatusBadRequest)
		}
		var env envelopeForTest
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if env.Error == nil || env.Error.Code != APIBadJSON {
			t.Errorf("error = %+v, want code %q", env.Error, APIBadJSON)
		}
	})

	t.Run("unknown error renders INTERNAL_ERROR and 500", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ctx := context.Background()
		r := result.Err[greet](errors.New("db down"))

		if err := WriteAPIResultContext(rec, ctx, r); err != nil {
			t.Fatalf("WriteAPIResult error: %v", err)
		}
		if got := rec.Code; got != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", got, http.StatusInternalServerError)
		}
		var env envelopeForTest
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if env.Error == nil || env.Error.Code != APIInternalError {
			t.Errorf("error = %+v, want code %q", env.Error, APIInternalError)
		}
	})

	t.Run("context helper uses context request id", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ctx := WithRequestID(context.Background(), "context-id")
		r := result.Ok(42)

		if err := WriteAPIResultContext(rec, ctx, r); err != nil {
			t.Fatalf("WriteAPIResult error: %v", err)
		}
		if rid := rec.Header().Get(RequestIDHeader); rid != "context-id" {
			t.Errorf("header request id = %q, want context-id", rid)
		}
		var env envelopeForTest
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if env.RequestID != "context-id" {
			t.Errorf("envelope request_id = %q, want context-id", env.RequestID)
		}
	})

	t.Run("context helper generates id when context has none", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r := result.Ok(1)

		if err := WriteAPIResultContext(rec, context.Background(), r); err != nil {
			t.Fatalf("WriteAPIResult error: %v", err)
		}
		var env envelopeForTest
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if env.RequestID == "" {
			t.Errorf("request_id empty; want a generated non-empty id")
		}
		if rid := rec.Header().Get(RequestIDHeader); rid == "" || rid != env.RequestID {
			t.Errorf("header request id = %q, want %q", rid, env.RequestID)
		}
	})

	t.Run("context helper never emits empty id for nil or empty context value", func(t *testing.T) {
		tests := []struct {
			name string
			ctx  context.Context
		}{
			{name: "nil context", ctx: nil},
			{name: "empty context value", ctx: WithRequestID(context.Background(), "")},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				if err := WriteAPIResultContext(rec, tt.ctx, result.Ok(1)); err != nil {
					t.Fatalf("WriteAPIResultContext error: %v", err)
				}

				var env envelopeForTest
				if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
					t.Fatalf("unmarshal: %v", err)
				}
				if env.RequestID == "" {
					t.Fatal("envelope request_id is empty")
				}
				if got := rec.Header().Get(RequestIDHeader); got == "" || got != env.RequestID {
					t.Fatalf("header request id = %q, want %q", got, env.RequestID)
				}
			})
		}
	})

	t.Run("catalog entry uses two arguments and generates id", func(t *testing.T) {
		rec := httptest.NewRecorder()
		WriteAPIResult(rec, result.Ok(1))

		var env envelopeForTest
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if env.RequestID == "" {
			t.Fatal("catalog entry emitted an empty request id")
		}
		if rec.Header().Get(RequestIDHeader) != env.RequestID {
			t.Fatalf("header request id = %q, want %q", rec.Header().Get(RequestIDHeader), env.RequestID)
		}
	})
}

// TestWriteAPIResult_PrimitiveValue verifies the generic works for a non-struct
// success value (int) and the envelope is still correct.
func TestWriteAPIResult_PrimitiveValue(t *testing.T) {
	rec := httptest.NewRecorder()
	r := result.Ok(7)
	if err := WriteAPIResultContext(rec, WithRequestID(context.Background(), "p"), r); err != nil {
		t.Fatalf("WriteAPIResult error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var env envelopeForTest
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if env.Data == nil {
		t.Fatalf("data nil")
	}
	var n int
	if err := json.Unmarshal(*env.Data, &n); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	if n != 7 {
		t.Errorf("data = %d, want 7", n)
	}
}

// TestWriteAPIResult_UnmarshallableValue verifies the encoding-failure path
// stays observable: a value that cannot be marshalled to JSON yields a 500
// INTERNAL_ERROR envelope (never an empty/truncated body) and a non-nil error.
func TestWriteAPIResult_UnmarshallableValue(t *testing.T) {
	rec := httptest.NewRecorder()
	// A channel cannot be JSON-marshalled.
	r := result.Ok(make(chan int))
	err := WriteAPIResultContext(rec, WithRequestID(context.Background(), "u"), r)
	if err == nil {
		t.Fatalf("WriteAPIResult: want error for unmarshallable value, got nil")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("content-type = %q, want application/json; charset=utf-8", ct)
	}
	var env envelopeForTest
	if jerr := json.Unmarshal(rec.Body.Bytes(), &env); jerr != nil {
		t.Fatalf("body not valid JSON: %v (body=%s)", jerr, rec.Body.String())
	}
	if env.OK {
		t.Errorf("ok = true, want false")
	}
	if env.Error == nil || env.Error.Code != APIInternalError || env.Error.Message != "internal error" {
		t.Errorf("error = %+v, want code %q", env.Error, APIInternalError)
	}
}

// TestRequestIDHelpers covers the minimal request-id boundary helpers used by
// WriteAPIResult and (in the future) by a router.
func TestRequestIDHelpers(t *testing.T) {
	t.Run("WithRequestID/RequestIDFrom roundtrip", func(t *testing.T) {
		ctx := WithRequestID(context.Background(), "abc")
		if got := RequestIDFrom(ctx, "fallback"); got != "abc" {
			t.Errorf("got %q, want abc", got)
		}
	})
	t.Run("RequestIDFrom uses fallback when absent", func(t *testing.T) {
		if got := RequestIDFrom(context.Background(), "fallback"); got != "fallback" {
			t.Errorf("got %q, want fallback", got)
		}
	})
	t.Run("RequestIDFrom handles nil context", func(t *testing.T) {
		if got := RequestIDFrom(nil, "fallback"); got != "fallback" {
			t.Errorf("got %q, want fallback", got)
		}
	})
	t.Run("RequestIDFrom handles empty context value", func(t *testing.T) {
		ctx := WithRequestID(context.Background(), "")
		if got := RequestIDFrom(ctx, "fallback"); got != "fallback" {
			t.Errorf("got %q, want fallback", got)
		}
	})
	t.Run("NewRequestID is non-empty and hex-ish", func(t *testing.T) {
		id := NewRequestID()
		if len(id) != 32 {
			t.Errorf("len(id) = %d, want 32", len(id))
		}
		id2 := NewRequestID()
		if id == id2 {
			t.Errorf("two generated ids equal: %q (low randomness)", id)
		}
	})
}

type writeErrorResponseWriter struct {
	header http.Header
}

func (w *writeErrorResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *writeErrorResponseWriter) WriteHeader(int) {}

func (w *writeErrorResponseWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestWriteAPIResultContext_PropagatesWriteError(t *testing.T) {
	w := &writeErrorResponseWriter{}
	err := WriteAPIResultContext(w, context.Background(), result.Ok("value"))
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("WriteAPIResultContext error = %v, want %v", err, io.ErrClosedPipe)
	}
}
