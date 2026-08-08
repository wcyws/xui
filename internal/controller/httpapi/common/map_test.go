package common

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// TestMapDomainError covers C02-F04 for every shared domain code, a wrapped
// cause (errors.Is/As must still match through the chain), and the unknown
// fallback to INTERNAL_ERROR.
func TestMapDomainError(t *testing.T) {
	// A sentinel plain error to wrap domain errors with, proving traversal.
	base := errors.New("disk i/o failed")

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   APICode
		// wantMsgOK requires the message to equal exactly the domain message
		// (the helper preserves DomainError.Message). When false we only check
		// it is non-empty.
		wantMsgExact string
	}{
		{
			name:         "invalid argument",
			err:          derrors.Invalid("port out of range", "node.Validate"),
			wantStatus:   http.StatusBadRequest,
			wantCode:     APIInvalidArgument,
			wantMsgExact: "port out of range",
		},
		{
			name:         "not found",
			err:          derrors.NotFound("node not found", "node.Get"),
			wantStatus:   http.StatusNotFound,
			wantCode:     APINotFound,
			wantMsgExact: "node not found",
		},
		{
			name:         "conflict",
			err:          derrors.Conflict("tag already exists", "node.Apply"),
			wantStatus:   http.StatusConflict,
			wantCode:     APIConflict,
			wantMsgExact: "tag already exists",
		},
		{
			name:         "unavailable",
			err:          derrors.Unavailable("xray not ready", "xray.Dial"),
			wantStatus:   http.StatusServiceUnavailable,
			wantCode:     APIUnavailable,
			wantMsgExact: "xray not ready",
		},
		{
			name:         "internal (explicit CodeInternal)",
			err:          derrors.New(derrors.CodeInternal, "secret internal details"),
			wantStatus:   http.StatusInternalServerError,
			wantCode:     APIInternalError,
			wantMsgExact: "internal error",
		},
		{
			name:       "wrapped invalid still maps via errors.Is",
			err:        fmt.Errorf("apply: %w", derrors.Invalid("bad input", "node.Apply")),
			wantStatus: http.StatusBadRequest,
			wantCode:   APIInvalidArgument,
		},
		{
			name: "domain error wrapping a plain cause keeps its code",
			err:  derrors.Invalid("config rejected", "node.Apply").WithWrap(base),
			// Wrap() in the contracts package does not double-wrap a DomainError;
			// here we used WithWrap on an existing DomainError, so it keeps
			// CodeInvalid and the cause is reachable via Unwrap.
			wantStatus: http.StatusBadRequest,
			wantCode:   APIInvalidArgument,
		},
		{
			name:         "unknown plain error maps to INTERNAL_ERROR",
			err:          errors.New("something broke"),
			wantStatus:   http.StatusInternalServerError,
			wantCode:     APIInternalError,
			wantMsgExact: "internal error",
		},
		{
			name:         "unknown wrapped plain error maps to INTERNAL_ERROR",
			err:          fmt.Errorf("outer: %w", errors.New("inner")),
			wantStatus:   http.StatusInternalServerError,
			wantCode:     APIInternalError,
			wantMsgExact: "internal error",
		},
		{
			name:         "nil error maps to INTERNAL_ERROR (programming error at boundary)",
			err:          nil,
			wantStatus:   http.StatusInternalServerError,
			wantCode:     APIInternalError,
			wantMsgExact: "internal error",
		},
		{
			name: "domain-private unknown code maps to INTERNAL_ERROR (not leaked)",
			// A domain package may declare its own Code constant; the transport
			// layer must NOT leak that raw string and must fall back to
			// INTERNAL_ERROR per the catalog rule.
			err:          &derrors.DomainError{Code: "node.bootstrap_failed", Message: "secret bootstrap details"},
			wantStatus:   http.StatusInternalServerError,
			wantCode:     APIInternalError,
			wantMsgExact: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := MapDomainError(tt.err)
			if m.Status != tt.wantStatus {
				t.Errorf("status = %d, want %d", m.Status, tt.wantStatus)
			}
			if m.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", m.Error.Code, tt.wantCode)
			}
			if tt.wantMsgExact != "" {
				if m.Error.Message != tt.wantMsgExact {
					t.Errorf("message = %q, want %q", m.Error.Message, tt.wantMsgExact)
				}
			} else if m.Error.Message == "" {
				t.Errorf("message empty; want non-empty generic message")
			}
		})
	}
}

// TestMapDomainError_PreservesUnknownCauseMessage verifies that an unknown
// (non-domain) error does NOT have its raw cause text leaked into the wire
// message — it gets the generic INTERNAL_ERROR message instead.
func TestMapDomainError_DoesNotLeakUnknownCauseMessage(t *testing.T) {
	secret := "password=hunter2"
	m := MapDomainError(fmt.Errorf("db connect failed: %s", secret))
	if m.Error.Code != APIInternalError {
		t.Fatalf("code = %q, want %q", m.Error.Code, APIInternalError)
	}
	if m.Error.Message == secret || contains(m.Error.Message, secret) {
		t.Errorf("wire message leaked cause text: %q", m.Error.Message)
	}
	if m.Error.Message != "internal error" {
		t.Errorf("wire message = %q, want internal error", m.Error.Message)
	}
}

func TestMapDomainError_DoesNotLeakInternalOrPrivateMessage(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
	}{
		{
			name: "internal domain error",
			err:  derrors.New(derrors.CodeInternal, "password=hunter2"),
		},
		{
			name: "private domain error",
			err:  &derrors.DomainError{Code: "node.private_failure", Message: "token=super-secret"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := MapDomainError(tt.err)
			if m.Status != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500", m.Status)
			}
			if m.Error.Code != APIInternalError {
				t.Fatalf("code = %q, want %q", m.Error.Code, APIInternalError)
			}
			if m.Error.Message != "internal error" {
				t.Fatalf("message = %q, want generic internal error", m.Error.Message)
			}
			if contains(m.Error.Message, "hunter2") || contains(m.Error.Message, "super-secret") {
				t.Fatalf("message leaked secret: %q", m.Error.Message)
			}
		})
	}
}

// contains is a tiny local helper to avoid importing strings just for one
// substring check.
func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

// indexOf returns the index of sub in s, or -1. Local minimal impl so the test
// file does not add a strings import solely for the leak check above.
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
