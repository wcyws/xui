package common

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// newReq builds an http.Request with the given body for DecodeJSON tests.
func newReq(t *testing.T, body string) *http.Request {
	t.Helper()
	r, err := http.NewRequest(http.MethodPost, "/api/v1/test", strings.NewReader(body))
	if err != nil {
		t.Fatalf("newReq: %v", err)
	}
	return r
}

// TestDecodeJSON covers the protocol contract for C02-F02: valid single value,
// empty body, malformed JSON, type mismatch, and trailing non-whitespace.
func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
		Port int    `json:"port"`
	}

	tests := []struct {
		name        string
		body        string
		wantErr     bool
		wantAPICode APICode // checked only when wantErr is true
		wantName    string  // checked on success
		wantPort    int     // checked on success
	}{
		{
			name:     "valid single object",
			body:     `{"name":"vless","port":443}`,
			wantErr:  false,
			wantName: "vless",
			wantPort: 443,
		},
		{
			name:        "empty body",
			body:        ``,
			wantErr:     true,
			wantAPICode: APIBadJSON,
		},
		{
			name:        "whitespace only body counts as empty",
			body:        "   \n\t ",
			wantErr:     true,
			wantAPICode: APIBadJSON,
		},
		{
			name:        "malformed JSON syntax",
			body:        `{"name":`,
			wantErr:     true,
			wantAPICode: APIBadJSON,
		},
		{
			name:        "type mismatch (string into int)",
			body:        `{"name":"vless","port":"not-a-number"}`,
			wantErr:     true,
			wantAPICode: APIBadJSON,
		},
		{
			name:        "trailing second value rejected",
			body:        `{"name":"a","port":1}{"name":"b","port":2}`,
			wantErr:     true,
			wantAPICode: APIBadJSON,
		},
		{
			name:        "trailing garbage after value rejected",
			body:        `{"name":"a","port":1}garbage`,
			wantErr:     true,
			wantAPICode: APIBadJSON,
		},
		{
			// Trailing whitespace IS allowed: a single value followed by only
			// whitespace must succeed.
			name:     "trailing whitespace allowed",
			body:     "{\"name\":\"a\",\"port\":1}\n  \t\n",
			wantErr:  false,
			wantName: "a",
			wantPort: 1,
		},
		// Note: "bare top-level value" (e.g. `"just-a-string"`) is only valid
		// when dst can receive that JSON type. It is covered separately below in
		// TestDecodeJSON_BareValue, not here, since this table decodes into a
		// struct and a JSON string cannot unmarshal into a struct.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var dst payload
			err := DecodeJSON(newReq(t, tt.body), &dst)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("DecodeJSON: want error, got nil")
				}
				api, _ := apiErrorOf(err)
				if api.Code != tt.wantAPICode {
					t.Errorf("DecodeJSON error code = %q, want %q (err=%v)", api.Code, tt.wantAPICode, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeJSON: unexpected error: %v", err)
			}
			if dst.Name != tt.wantName || dst.Port != tt.wantPort {
				t.Errorf("DecodeJSON decoded = %+v, want name=%q port=%d", dst, tt.wantName, tt.wantPort)
			}
		})
	}
}

// TestDecodeJSON_NilArgs guards the degenerate inputs so the function never
// panics on a nil request or nil destination.
func TestDecodeJSON_NilArgs(t *testing.T) {
	t.Run("nil request", func(t *testing.T) {
		var dst struct{ X int }
		if err := DecodeJSON(nil, &dst); err == nil {
			t.Fatalf("DecodeJSON(nil, _): want error, got nil")
		}
	})
	t.Run("nil dst", func(t *testing.T) {
		if err := DecodeJSON(newReq(t, `{}`), nil); err == nil {
			t.Fatalf("DecodeJSON(_, nil): want error, got nil")
		}
	})
}

// TestDecodeJSON_BadJSONErrorPreservesCause verifies that the stable API_BAD_JSON
// error still lets a caller reach the underlying cause via errors.As, so the
// "保留足够定位信息" requirement holds without a validation framework.
func TestDecodeJSON_BadJSONErrorPreservesCause(t *testing.T) {
	var dst struct{ N int }
	err := DecodeJSON(newReq(t, `{"n":"x"}`), &dst)
	if err == nil {
		t.Fatalf("want error, got nil")
	}
	// It must yield the stable API_BAD_JSON transport payload + 400 status.
	api, status := apiErrorOf(err)
	if api.Code != APIBadJSON {
		t.Fatalf("apiErrorOf code = %q, want %q", api.Code, APIBadJSON)
	}
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", status, http.StatusBadRequest)
	}
	// And the wrapped cause (an *json.UnmarshalTypeError) must be reachable.
	var uterr *json.UnmarshalTypeError
	if !errors.As(err, &uterr) {
		t.Errorf("errors.As for underlying type error: want true, got false (err=%v)", err)
	}
}

// TestDecodeJSON_BodyTooLarge verifies the body cap surfaces as API_BAD_JSON
// rather than reading an unbounded body.
func TestDecodeJSON_BodyTooLarge(t *testing.T) {
	// Build a body larger than MaxJSONBody. It is a single valid JSON string so
	// the only failure mode is the size cap.
	huge := `"` + strings.Repeat("a", int(MaxJSONBody)+1) + `"`
	var dst string
	err := DecodeJSON(newReq(t, huge), &dst)
	if err == nil {
		t.Fatalf("want error for oversized body, got nil")
	}
	api, _ := apiErrorOf(err)
	if api.Code != APIBadJSON {
		t.Errorf("error code = %q, want %q", api.Code, APIBadJSON)
	}
}

func TestMaxJSONBodyIsFixedAtOneMiB(t *testing.T) {
	const want int64 = 1 << 20
	if MaxJSONBody != want {
		t.Fatalf("MaxJSONBody = %d, want fixed 1 MiB (%d)", MaxJSONBody, want)
	}
}

// TestDecodeJSON_BareValue verifies that DecodeJSON accepts any single JSON
// value (object, array, string, number, bool, null) — not just objects — when
// the destination type can receive it, and still rejects a trailing second
// value. This guards the "exactly one value" rule against non-object bodies.
func TestDecodeJSON_BareValue(t *testing.T) {
	t.Run("bare string", func(t *testing.T) {
		var dst string
		if err := DecodeJSON(newReq(t, `"hello"`), &dst); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dst != "hello" {
			t.Errorf("dst = %q, want hello", dst)
		}
	})
	t.Run("bare number", func(t *testing.T) {
		var dst int
		if err := DecodeJSON(newReq(t, `42`), &dst); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dst != 42 {
			t.Errorf("dst = %d, want 42", dst)
		}
	})
	t.Run("bare array into slice", func(t *testing.T) {
		var dst []int
		if err := DecodeJSON(newReq(t, `[1,2,3]`), &dst); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(dst) != 3 || dst[0] != 1 || dst[2] != 3 {
			t.Errorf("dst = %v, want [1 2 3]", dst)
		}
	})
	t.Run("bare number then trailing value rejected", func(t *testing.T) {
		var dst int
		err := DecodeJSON(newReq(t, `1 2`), &dst)
		if err == nil {
			t.Fatalf("want error for trailing value, got nil")
		}
		api, _ := apiErrorOf(err)
		if api.Code != APIBadJSON {
			t.Errorf("code = %q, want %q", api.Code, APIBadJSON)
		}
	})
}
